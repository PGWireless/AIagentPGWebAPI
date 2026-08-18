package log

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/go-kratos/kratos/v2/errors"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/middleware"
	"github.com/go-kratos/kratos/v2/transport"
	khttp "github.com/go-kratos/kratos/v2/transport/http"
	"github.com/pinguo-icc/go-base/v2/ierr"
	"github.com/pinguo-icc/go-base/v2/ip"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func logHandler(originLogger log.Logger, server bool, fns ...Option) middleware.Middleware {
	opt := &option{
		fields:          []interface{}{},
		extractArgs:     defaultExtractArgs,
		extractError:    defaultExtractError,
		dataIntercepter: defaultDataIntercepter,
	}
	for _, fn := range fns {
		fn(opt)
	}
	logger := originLogger
	if len(opt.fields) > 0 {
		logger = log.With(originLogger, opt.fields...)
	}
	return func(handler middleware.Handler) middleware.Handler {
		return func(ctx context.Context, req interface{}) (reply interface{}, err error) {
			logFilters := HTTPLogFilterFromContext(ctx)
			if len(logFilters) > 0 {
				newFields := []interface{}{}
				for k, v := range logFilters {
					newFields = append(newFields, k, log.Valuer(func(ctx context.Context) interface{} {
						return v(ctx, req)
					}))
				}
				logFields := mergeLogFields(opt.fields, newFields...)
				logger = log.With(originLogger, logFields...)
			}
			var (
				code      int32
				reason    string
				kind      string
				operation string
				level     log.Level
				stack     string
				info      transport.Transporter
				ok        bool
				kindType  string
			)
			startTime := time.Now()
			if server {
				kindType = "server"
				info, ok = transport.FromServerContext(ctx)
			} else {
				kindType = "client"
				info, ok = transport.FromClientContext(ctx)
			}
			if ok {
				kind = info.Kind().String()
				operation = info.Operation()
			}
			reply, err = handler(ctx, req)
			level, stack = opt.extractError(err)
			if err != nil {
				var ie *ierr.IError
				if ok := errors.As(err, &ie); ok {
					// 自定义error就根据level记录日志
					code = int32(ie.SubCode)
					reason = ie.Reason
					level = log.Level(ie.Level)
				} else if se, ok := status.FromError(err); ok {
					// grpc错误记录原始code
					code = int32(se.Code())
					reason = se.Message()
				} else if se := errors.FromError(err); se != nil {
					code = se.Code
					reason = se.Reason
				}
			}
			kind, operation, reason, stack, code, level = opt.dataIntercepter(kind, operation, reason, stack, code, level)
			args := ""
			if opt.extractArgsV2 != nil {
				args = opt.extractArgsV2(ctx, req)
			} else {
				args = opt.extractArgs(req)
			}
			_ = log.WithContext(ctx, logger).Log(level,
				"kind", kindType,
				"component", kind,
				"operation", operation,
				"args", args,
				"code", code,
				"reason", reason,
				"stack", stack,
				"latency", time.Since(startTime).Seconds(),
			)
			return
		}
	}
}

func defaultDataIntercepter(k, o, r, s string, c int32, l log.Level) (kind, operation, reason, stack string, code int32, level log.Level) {
	kind = k
	operation = o
	reason = r
	stack = s
	code = c
	level = l
	return
}

// defaultExtractArgs returns the string of the req
func defaultExtractArgs(req interface{}) string {
	if stringer, ok := req.(fmt.Stringer); ok {
		return stringer.String()
	}
	return fmt.Sprintf("%+v", req)
}

var DefaultExtractArgs = defaultExtractArgs
var DefaultExtractError = defaultExtractError

type ArgsExtractor interface {
	ExtractArgs(ctx context.Context) string
}

func DefaultExtractArgsV2(ctx context.Context, req interface{}) string {
	extractor, ok := req.(ArgsExtractor)
	if ok {
		return extractor.ExtractArgs(ctx)
	}
	return defaultExtractArgs(req)
}

// defaultExtractError returns the string of the error
func defaultExtractError(err error) (log.Level, string) {
	if err == nil {
		return log.LevelInfo, ""
	}
	if s, ok := status.FromError(err); ok && s != nil && s.Code() == codes.Canceled {
		return log.LevelWarn, fmt.Sprintf("%+v", err)
	}
	return log.LevelError, fmt.Sprintf("%+v", err)
}

type Option func(o *option)
type option struct {
	fields          []interface{}
	extractArgs     func(req interface{}) string
	extractArgsV2   func(ctx context.Context, req interface{}) string
	extractError    func(err error) (log.Level, string)
	dataIntercepter func(k, o, r, s string, c int32, l log.Level) (kind, operation, reason, stack string, code int32, level log.Level)
}

func WithCustomExtractArgs(fn func(ctx context.Context, req interface{}) string) Option {
	return func(o *option) {
		o.extractArgsV2 = fn
	}
}

func WithExtractArgsV2() Option {
	return func(o *option) {
		o.extractArgsV2 = DefaultExtractArgsV2
	}
}
func WithExtractArgs(fn func(req interface{}) string) Option {
	return func(o *option) {
		o.extractArgs = fn
	}
}
func WithExtractError(fn func(err error) (log.Level, string)) Option {
	return func(o *option) {
		o.extractError = fn
	}
}
func WithDataIntercepter(fn func(k, o, r, s string, c int32, l log.Level) (kind, operation, reason, stack string, code int32, level log.Level)) Option {
	return func(o *option) {
		o.dataIntercepter = fn
	}
}

func mergeLogFields(oldFields []interface{}, newFields ...interface{}) []interface{} {
	existingFields := make(map[interface{}]int)
	allFields := append(oldFields, newFields...)
	mergedFields := make([]interface{}, 0, len(allFields))
	for i := 0; i < len(allFields)-1; i = i + 2 {
		key := allFields[i]
		value := allFields[i+1]
		if index, ok := existingFields[key]; !ok {
			mergedFields = append(mergedFields, key, value)
			existingFields[key] = i
		} else {
			mergedFields[index+1] = value
		}
	}
	return mergedFields
}

func WithFields(fields ...interface{}) Option {
	kvs := []interface{}{}
	for i := 0; i < len(fields)-1; i = i + 2 {
		key := fields[i]
		value := fields[i+1]
		kvs = append(kvs, key, value)
	}
	return func(o *option) {
		o.fields = mergeLogFields(o.fields, kvs...)
	}
}

// Server is an server logging middleware.
func ServerMiddleware(logger log.Logger, fns ...Option) middleware.Middleware {
	fns = append([]Option{
		WithExtractArgsV2(),
	}, fns...)
	return logHandler(logger, true, fns...)
}

// Client is an client logging middleware.
func ClientMiddleware(logger log.Logger, fns ...Option) middleware.Middleware {
	fns = append([]Option{
		WithExtractArgsV2(),
	}, fns...)
	return logHandler(logger, false, fns...)
}

// http server log config
type HTTPServerLogConfig struct {
	NotRequestBody    bool     // 不记录请求body
	AddHeaderKeys     []string // 需要额外记录的header
	NotOpenHeaderKeys []string // 非公开header值的header
}

// Server is an http server logging middleware.
func ServerHTTPMiddleware(logger log.Logger, conf *HTTPServerLogConfig, fns ...Option) middleware.Middleware {
	if conf == nil {
		conf = &HTTPServerLogConfig{
			NotRequestBody:    false,
			AddHeaderKeys:     []string{},
			NotOpenHeaderKeys: []string{},
		}
	}
	addhkeys := map[string]struct{}{}
	for _, key := range conf.AddHeaderKeys {
		addhkeys[strings.ToLower(key)] = struct{}{}
	}
	notopenhkeys := map[string]struct{}{}
	for _, key := range conf.NotOpenHeaderKeys {
		notopenhkeys[strings.ToLower(key)] = struct{}{}
	}
	fields := []interface{}{
		"ip",
		log.Valuer(func(ctx context.Context) interface{} {
			if c, ok := ctx.(khttp.Context); ok {
				return ip.GetHttpRequestClientIP(c.Request())
			}
			return ""
		}),
		"method",
		log.Valuer(func(ctx context.Context) interface{} {
			if c, ok := ctx.(khttp.Context); ok {
				return c.Request().Method
			}
			return ""
		}),
		"path",
		log.Valuer(func(ctx context.Context) interface{} {
			if c, ok := ctx.(khttp.Context); ok {
				return c.Request().URL.Path
			}
			return ""
		}),
		"query",
		log.Valuer(func(ctx context.Context) interface{} {
			if c, ok := ctx.(khttp.Context); ok {
				qs := []string{}
				query := c.Request().URL.Query()
				for key := range query {
					for _, value := range query[key] {
						qs = append(qs, key+"="+value)
					}
				}

				return strings.Join(qs, "&")
			}

			return ""
		}),
		"header",
		log.Valuer(func(ctx context.Context) interface{} {
			if c, ok := ctx.(khttp.Context); ok {
				ps := []string{}
				header := c.Request().Header
				for key := range header {
					lkey := strings.ToLower(key)
					_, add := addhkeys[lkey]
					if !strings.HasPrefix(lkey, "pg-") && !add {
						continue
					}
					_, notopen := notopenhkeys[lkey]
					notpgkey := strings.TrimPrefix(lkey, "pg-")
					for _, value := range header[key] {
						if value != "" && notopen {
							value = "***"
						}
						ps = append(ps, notpgkey+"="+value)
					}
				}

				return strings.Join(ps, "&")
			}
			return ""
		}),
	}
	if !conf.NotRequestBody {
		fields = append(fields,
			"req_body",
			log.Valuer(func(ctx context.Context) interface{} {
				if c, ok := ctx.(khttp.Context); ok {
					bb, err := io.ReadAll(c.Request().Body)
					if err != nil {
						return err.Error()
					}
					return string(bb)
				}
				return ""
			}))
	}
	fns = append([]Option{WithFields(fields...)}, fns...)
	return logHandler(logger, false, fns...)
}

type httpLogFilterKey struct{}

type httpLogFilter func(ctx context.Context, req interface{}) interface{}

func HTTPLogFilterFromContext(ctx context.Context) map[string]httpLogFilter {
	if ctx == nil {
		return nil
	}
	if v := ctx.Value(httpLogFilterKey{}); v != nil {
		return v.(map[string]httpLogFilter)
	}
	return nil
}

func ContextWithHTTPLogFilter(ctx context.Context, filters map[string]httpLogFilter) context.Context {
	return context.WithValue(ctx, httpLogFilterKey{}, filters)
}

func WithCustomServerHTTPLogFilter(key string, fn httpLogFilter) khttp.FilterFunc {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			filters := HTTPLogFilterFromContext(r.Context())
			if filters == nil {
				filters = map[string]httpLogFilter{}
			}
			filters[strings.ToLower(key)] = fn
			nCtx := ContextWithHTTPLogFilter(r.Context(), filters)
			next.ServeHTTP(w, r.WithContext(nCtx))
		})
	}
}

func HTTPBodyMaskLogFilter() khttp.FilterFunc {
	return WithCustomServerHTTPLogFilter("req_body", httpBodyMaskFilter)
}

func httpBodyMaskFilter(ctx context.Context, req interface{}) interface{} {
	extractor, ok := req.(ArgsExtractor)
	if ok {
		return extractor.ExtractArgs(ctx)
	}
	hr, _ := khttp.RequestFromServerContext(ctx)
	if hr != nil {
		return fmt.Sprintf("***(%d)", hr.ContentLength)
	}
	return ""
}
