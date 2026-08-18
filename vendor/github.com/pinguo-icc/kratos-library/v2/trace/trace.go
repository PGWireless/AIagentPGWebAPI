package trace

import (
	"bytes"
	"context"
	"encoding/hex"
	"io"
	"net"
	"net/http"
	"time"

	khttp "github.com/go-kratos/kratos/v2/transport/http"
	"github.com/gorilla/mux"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/jaeger"
	otlpgrpc "go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	"go.opentelemetry.io/otel/sdk/resource"
	tracesdk "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.4.0"
	"go.opentelemetry.io/otel/trace"
	"go.opentelemetry.io/otel/trace/noop"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/encoding/gzip"
)

type noopTransport struct{}

func (n noopTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	rsp := &http.Response{
		Body:       io.NopCloser(bytes.NewReader([]byte{})),
		StatusCode: http.StatusOK,
	}
	return rsp, nil
}

func createExporter(traceCfg *Config) (tracesdk.SpanExporter, error) {
	if traceCfg.Jaeger != nil && traceCfg.Jaeger.Endpoint != "" {
		client := &http.Client{}
		return jaeger.New(
			jaeger.WithCollectorEndpoint(
				jaeger.WithEndpoint(traceCfg.Jaeger.Endpoint),
				jaeger.WithHTTPClient(client),
				jaeger.WithUsername(traceCfg.Jaeger.Username),
				jaeger.WithPassword(traceCfg.Jaeger.Password),
			))
	}
	return newGrpcProvider(traceCfg.AliConfig)
}

// NewTracerProvider Set global trace provider
func NewTracerProvider(traceCfg *Config) trace.TracerProvider {
	if traceCfg.Env == "" {
		traceCfg.Env = defaultCfg.Env
	}
	if traceCfg.Name == "" {
		traceCfg.Name = defaultCfg.Name
	}

	isJaegerNull := traceCfg.Jaeger == nil || traceCfg.Jaeger.Endpoint == ""
	isAliNull := traceCfg.AliConfig == nil || traceCfg.AliConfig.Endpoint == ""
	if traceCfg == nil || (isJaegerNull && isAliNull) {
		tp := noop.NewTracerProvider()
		otel.SetTracerProvider(tp)
		return tp
	}

	// Create the Jaeger exporter
	exp, err := createExporter(traceCfg)
	if err != nil {
		panic(err)
	}

	tp := tracesdk.NewTracerProvider(
		// Set the sampling rate based on the parent span to 100%
		tracesdk.WithSampler(tracesdk.ParentBased(tracesdk.TraceIDRatioBased(1.0))),
		// Always be sure to batch in production.
		tracesdk.WithBatcher(exp),
		// Record information about this application in an Resource.
		tracesdk.WithResource(resource.NewSchemaless(
			semconv.ServiceNameKey.String(traceCfg.Name),
			attribute.String("env", traceCfg.Env),
		)),
	)
	otel.SetTracerProvider(tp)
	return tp
}

func newGrpcProvider(cfg *AliConfig) (tracesdk.SpanExporter, error) {
	// 使用GRPC方式导出数据
	secureOption := otlpgrpc.WithTLSCredentials(credentials.NewClientTLSFromCert(nil, ""))
	if cfg.Insecure {
		secureOption = otlpgrpc.WithInsecure()
	}

	headers := map[string]string{}
	if cfg.Project != "" && cfg.InstanceID != "" {
		headers = map[string]string{
			slsProjectHeader:         cfg.Project,
			slsInstanceIDHeader:      cfg.InstanceID,
			slsAccessKeyIDHeader:     cfg.AccessKey,
			slsAccessKeySecretHeader: cfg.AccessSecret,
		}
	}
	if cfg.RetryConfig == nil {
		cfg.RetryConfig = &otlpgrpc.RetryConfig{
			Enabled:         true,
			InitialInterval: time.Second * 10,
		}
	}

	exp, err := otlpgrpc.New(context.Background(),
		otlpgrpc.WithEndpoint(cfg.Endpoint),
		secureOption,
		otlpgrpc.WithHeaders(headers),
		otlpgrpc.WithCompressor(gzip.Name),
		otlpgrpc.WithRetry(*cfg.RetryConfig),
	)
	return exp, err
}

// extractOrGenerateTraceID 从请求头提取 trace ID，如果不存在则生成新的
func extractOrGenerateTraceID(r *http.Request) trace.TraceID {
	// 尝试从请求头中获取 trace ID
	traceIDHeader := r.Header.Get("X-Request-Id")

	if traceIDHeader != "" {
		// 解析 trace ID
		if traceIDBytes, err := hex.DecodeString(traceIDHeader); err == nil && len(traceIDBytes) == 16 {
			var traceID trace.TraceID
			copy(traceID[:], traceIDBytes)
			if traceID.IsValid() {
				return traceID
			}
		}
	}

	// 如果没有有效的 trace ID，生成新的
	// OpenTelemetry 会自动生成，这里返回空值让其自动生成
	return trace.TraceID{}
}

// TraceServerFilter 链路跟踪服务端过滤器
// provider 链路跟踪提供者
// serverName 服务名称
func TraceServerFilter(provider trace.TracerProvider, serverName string) khttp.FilterFunc {
	tracer := provider.Tracer(serverName)
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/ping" {
				next.ServeHTTP(w, r)
				return
			}

			var pathTpl string
			if route := mux.CurrentRoute(r); route != nil {
				pathTpl, _ = route.GetPathTemplate()
			}
			if pathTpl == "" {
				pathTpl = r.URL.Path
			}

			// 提取或生成 trace ID
			customTraceID := extractOrGenerateTraceID(r)

			// 创建 span 的选项
			spanOpts := []trace.SpanStartOption{trace.WithSpanKind(trace.SpanKindServer)}

			// 如果有自定义的 trace ID，创建一个新的 span context 作为父 context
			ctx := r.Context()
			if customTraceID.IsValid() {
				// 创建一个新的 span context，包含自定义的 trace ID
				spanCtx := trace.NewSpanContext(trace.SpanContextConfig{
					TraceID:    customTraceID,
					SpanID:     trace.SpanID{}, // 会自动生成
					TraceFlags: trace.FlagsSampled,
				})
				ctx = trace.ContextWithSpanContext(ctx, spanCtx)
			}

			ctx, span := tracer.Start(ctx, pathTpl, spanOpts...)
			defer span.End()

			attr := semconv.HTTPServerAttributesFromHTTPRequest(serverName, pathTpl, r)
			host, _, err := net.SplitHostPort(r.RemoteAddr)
			if err == nil {
				if host != "" {
					attr = append(attr, semconv.NetPeerIPKey.String(host))
				}
			}

			span.SetAttributes(attr...)

			// 将 trace ID 写入响应头
			if tid := span.SpanContext().TraceID(); tid.IsValid() {
				w.Header().Set("X-Trace-Id", tid.String())
			}

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
