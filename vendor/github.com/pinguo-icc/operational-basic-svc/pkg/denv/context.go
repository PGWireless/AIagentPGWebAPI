package denv

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/textproto"
	"strings"

	"github.com/go-kratos/kratos/v2/log"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

const PROD = "prod"

const (
	appIDKey = "x-req-appid"
	envKey   = "x-req-env"
)

// EnvAcquirement acquire appID, env from context
// got empty appID if acquire failed
type EnvAcquirement func(ctx context.Context) (appID, env string)

var DefaultEnvAcquirement EnvAcquirement = EnvFromIncomingContext

// create gRPC incoming context with appID and env
func NewEnvIncomingContext(ctx context.Context, appID, env string) context.Context {
	return metadata.NewIncomingContext(ctx,
		metadata.Pairs(
			appIDKey, appID,
			envKey, env),
	)
}

// AppendEnvToOutgoing append env info to gRPC outgoing context
func AppendEnvToOutgoing(ctx context.Context, appID, env string) context.Context {
	return metadata.AppendToOutgoingContext(ctx,
		appIDKey, appID,
		envKey, env,
	)
}

func envFromMetadataMD(md metadata.MD) (appID, env string) {
	appID = ""
	env = ""
	// 取最后一个有效的值
	for _, v := range md.Get(appIDKey) {
		if v != "" {
			appID = v
		}
	}
	// 取最后一个有效的值
	for _, v := range md.Get(envKey) {
		if v != "" {
			env = v
		}
	}
	if appID == "" {
		return
	}

	if env == "" {
		env = PROD
	}

	return
}

// EnvFromIncomingContext get env info from gRPC going context
func EnvFromOutgoingContext(ctx context.Context) (appID, env string) {
	md, ok := metadata.FromOutgoingContext(ctx)
	if !ok {
		return
	}
	return envFromMetadataMD(md)
}

// EnvFromIncomingContext get env info from gRPC incoming context
func EnvFromIncomingContext(ctx context.Context) (appID, env string) {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return
	}
	return envFromMetadataMD(md)
}

// GRPCClientInterceptor gRPC client interceptor for env info injecting
// got env info from incoming context and append to outgoing context
func GRPCClientInterceptor(ctx context.Context, method string, req, reply interface{}, cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {
	md, ok := metadata.FromIncomingContext(ctx)
	if ok {
		if appIDs := md.Get(appIDKey); len(appIDs) == 1 && appIDs[0] != "" {
			var env string
			if envs := md.Get(envKey); len(envs) == 1 {
				env = envs[0]
			}
			ctx = AppendEnvToOutgoing(ctx, appIDs[0], env)
		}
	}

	return invoker(ctx, method, req, reply, cc, opts...)
}

// HTTPFilter inject env info to request context if got from AppID from header
// header keys: Pg-Appid, Pg-Env
func HTTPFilter(h http.Handler) http.Handler {
	keyAppID := textproto.CanonicalMIMEHeaderKey("Pg-Appid")
	keyEnv := textproto.CanonicalMIMEHeaderKey("Pg-Dataenv")

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if appID := r.Header.Get(keyAppID); appID != "" {
			appID = strings.ToLower(appID)
			env := strings.ToLower(r.Header.Get(keyEnv))
			ctx := AppendEnvToOutgoing(r.Context(), appID, env)
			r = r.WithContext(ctx)
		}

		h.ServeHTTP(w, r)
	})
}

// Scope returns a scope valuer.
func Scope() log.Valuer {
	return func(ctx context.Context) interface{} {
		scope, _ := EnvFromOutgoingContext(ctx)
		if scope == "" {
			scope, _ = EnvFromIncomingContext(ctx)
		}
		return scope
	}
}

// Env returns a env valuer.
func Env() log.Valuer {
	return func(ctx context.Context) interface{} {
		_, env := EnvFromOutgoingContext(ctx)
		if env == "" {
			_, env = EnvFromIncomingContext(ctx)
		}
		return env
	}
}

const (
	// 杭州
	HangZhou = "hz"
	// 新加坡
	Singapore = "sg"
)

func HttpFilterWithCheckEnv(region string) func(h http.Handler) http.Handler {
	return func(h http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// 海外只能访问正式空间
			if region == Singapore {
				_, env := EnvFromOutgoingContext(r.Context())
				if env != "" && env != PROD {
					w.Header().Set("Content-Type", "application/json; charset=utf-8")
					w.WriteHeader(http.StatusForbidden)
					msg, _ := json.Marshal(map[string]any{
						"code":    http.StatusForbidden,
						"message": fmt.Sprintf("invalid PG-DataEnv=%s for region=%s", env, region),
					})
					w.Write(msg)
					return
				}
			}

			h.ServeHTTP(w, r)
		})
	}
}
