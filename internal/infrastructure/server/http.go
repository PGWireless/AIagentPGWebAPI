package server

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/go-kratos/kratos/v2/encoding"
	"github.com/go-kratos/kratos/v2/encoding/json"
	kerr "github.com/go-kratos/kratos/v2/errors"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/middleware/recovery"
	khttp "github.com/go-kratos/kratos/v2/transport/http"
	"github.com/gorilla/handlers"
	"github.com/pinguo-icc/go-base/v2/ierr"
	"github.com/pinguo-icc/go-base/v2/param"
	klog "github.com/pinguo-icc/kratos-library/v2/log"
	"github.com/pinguo-icc/operational-basic-svc/pkg/denv"
	"go.opentelemetry.io/otel/trace"

	"github.com/pinguo-icc/kratos-template-bff/internal/infrastructure/conf"
	"github.com/pinguo-icc/kratos-template-bff/internal/infrastructure/render"
)

type Register interface {
	RouteRegister(*khttp.Router)
}

// New new a bm server.
func NewHttpServer(
	config *conf.HTTP,
	cfgApp *conf.App,
	logger log.Logger,
	provider trace.TracerProvider,
	r Register,
	logConf *klog.HTTPServerLogConfig,
) (*khttp.Server, func()) {

	var opts = []khttp.ServerOption{
		khttp.Logger(logger),
		khttp.Address(config.Address),
		khttp.Timeout(config.Timeout),
		khttp.Middleware(
			recovery.Recovery(),
			klog.ServerHTTPMiddleware(logger, logConf),
		),
		khttp.ErrorEncoder(buildErrorEncoder(logger)),
		khttp.Filter(
			commonHeaders(cfgApp),
			cors(),
			traceFilter(provider),
			denv.HTTPFilter,
			param.HTTPFilter(),
		),
	}

	svc := khttp.NewServer(opts...)
	route := svc.Route("/")
	registerRouter(route)
	r.RouteRegister(route)

	cancelFn := func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		svc.Shutdown(ctx)
	}

	return svc, cancelFn
}

func commonHeaders(cfgApp *conf.App) khttp.FilterFunc {
	env := "prod"
	if cfgApp.Env == "dev" || cfgApp.Env == "qa" {
		env = cfgApp.Env
	}
	headers := map[string]string{
		"Pg-Appid":        "smartPhotoStudio",
		"Pg-Appversion":   "0.0.1",
		"Pg-Channel":      "AppleStore",
		"Pg-Dataenv":      env,
		"Pg-Eid":          "0BE06AC4-D7E5-4F1C-B733-F6180466AE60",
		"Pg-Encb":         "0",
		"Pg-Ench":         "0",
		"Pg-Initstamp":    "1785833867",
		"Pg-Language":     "zh",
		"Pg-Locale":       "zh",
		"Pg-Model":        "iPhone13",
		"Pg-Network":      "WIFI",
		"Pg-Osversion":    "15.6.1",
		"Pg-Platform":     "iOS",
		"Pg-Region":       "cn",
		"Pg-Screensize":   "1920*1080",
		"Pg-Time":         "1785833867",
		"Pg-Upgradestamp": "1635400194",
		"Pg-Utcoffset":    "28800",
	}
	return func(handler http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			for k, v := range headers {
				r.Header.Set(k, v)
			}
			handler.ServeHTTP(w, r)
		})
	}
}

func cors() khttp.FilterFunc {
	return handlers.CORS(
		handlers.AllowedOriginValidator(func(s string) bool {
			return strings.Contains(s, "camera360.com")
		}),
		handlers.AllowedMethods([]string{"GET", "POST", "HEAD", "PUT", "PATCH", "DELETE"}),
		handlers.AllowCredentials(),
		handlers.AllowedHeaders([]string{
			"DNT", "X-CustomHeader", "Keep-Alive", "User-Agent", "X-Requested-With", "If-Modified-Since", "Cache-Control", "Content-Type", "Authorization",
		}),
	)
}

var errCodec = encoding.GetCodec(json.Name)

func buildErrorEncoder(logger log.Logger) khttp.EncodeErrorFunc {
	return func(w http.ResponseWriter, r *http.Request, err error) {
		var httpCode int
		resp := new(render.ErrorJSON)
		if ie, ok := ierr.FromError(err); ok {
			resp.Code = ie.SubCode
			resp.Message = ie.Message
			httpCode = ie.Code
		} else {
			se := kerr.FromError(err)
			resp.Code = int(se.Code)
			resp.Message = se.Message
			httpCode = int(se.Code)
		}
		body, merr := errCodec.Marshal(resp)
		if merr != nil {
			w.WriteHeader(http.StatusInternalServerError)
			log.WithContext(r.Context(), logger).Log(log.LevelError, "b_err", err, "e_err", merr)
			return
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		if httpCode >= 1000 {
			httpCode = ierr.CustomizeCode
		}
		w.WriteHeader(int(httpCode))
		wlen, werr := w.Write(body)
		log.WithContext(r.Context(), logger).Log(log.LevelWarn, "b_err", err, "w_len", wlen, "w_err", werr)
	}
}
