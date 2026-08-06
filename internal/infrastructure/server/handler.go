package server

import (
	"context"
	"net/http"
	"reflect"
	"strings"
	"time"

	kerr "github.com/go-kratos/kratos/v2/errors"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/middleware"
	"github.com/go-kratos/kratos/v2/middleware/tracing"
	"github.com/go-kratos/kratos/v2/selector/wrr"
	"github.com/go-kratos/kratos/v2/transport"
	kgrpc "github.com/go-kratos/kratos/v2/transport/grpc"
	khttp "github.com/go-kratos/kratos/v2/transport/http"
	"github.com/pinguo-icc/go-base/v2/iuser"
	kierr "github.com/pinguo-icc/kratos-library/v2/ierr"
	klog "github.com/pinguo-icc/kratos-library/v2/log"
	opmapi "github.com/pinguo-icc/operational-materials-v2-svc/api"
	iamapi "github.com/pinguo-icc/smart-photo-studio-iam-svc/api/v1/iam"
	agentapi "github.com/pinguo-icc/smart-photo-studio-svc/api/agent"
	conversationapi "github.com/pinguo-icc/smart-photo-studio-svc/api/conversation"
	ucapi "github.com/pinguo-icc/usercenter-svc/api"
	"go.opentelemetry.io/otel/trace"
	"google.golang.org/grpc"

	"google.golang.org/grpc/metadata"

	"github.com/pinguo-icc/kratos-template-bff/internal/infrastructure/conf"
	"github.com/pinguo-icc/kratos-template-bff/internal/infrastructure/cparam"
	"github.com/pinguo-icc/kratos-template-bff/internal/infrastructure/iambridge"
	"github.com/pinguo-icc/kratos-template-bff/internal/infrastructure/render"
)

type Handler struct {
	UserCenterClient         ucapi.UserCenterClient
	IAMMembershipClient      iamapi.MembershipAdministrationServiceClient
	IAMAuthenticationClient  iambridge.AuthenticationClient
	IAMSessionClient         iamapi.AuthenticationServiceClient
	IAMTenantAccessClient    iamapi.TenantIdentityAccessServiceClient
	StudioConversationClient conversationapi.ConversationServiceClient
	StudioAgentClient        agentapi.AgentServiceClient
	MaterialPositionsClient  opmapi.MaterialPositionsClient
	MaterialServiceClient    opmapi.MaterialServiceClient
	IAMServiceID             string
}

func grpcConnection(
	grpcServer string,
	logger log.Logger,
	provider trace.TracerProvider,
	logOptions ...klog.Option,
) (*grpc.ClientConn, error) {
	retryPolicy := `{
		"LB":"` + wrr.Name + `",
		"MethodConfig": [{
		  "Name":[{"Service":""}],
		  "RetryPolicy": {
			  "MaxAttempts": 5,
			  "InitialBackoff": ".01s",
			  "MaxBackoff": ".01s", 
			  "BackoffMultiplier": 1.0,
			  "RetryableStatusCodes": [ "UNAVAILABLE" ]
		  }
		}],
		"HealthCheckConfig": {"ServiceName": "grpc.health.v1.Health"}
		}`
	middlewares := []middleware.Middleware{
		tracing.Client(tracing.WithTracerProvider(provider)),
		klog.ClientMiddleware(logger, logOptions...),
		kierr.GRPCClientMiddleware(), // 顺序要求，需要先将 grpc 错误转换为自定义错误再记录日志。
	}
	clientOpts := []kgrpc.ClientOption{
		kgrpc.WithEndpoint(grpcServer),
		kgrpc.WithTimeout(time.Second * 30),
		kgrpc.WithOptions(
			grpc.WithDefaultServiceConfig(retryPolicy),
			grpc.WithBackoffMaxDelay(time.Second),
		),
		kgrpc.WithMiddleware(middlewares...),
	}
	conn, err := kgrpc.DialInsecure(
		context.TODO(),
		clientOpts...,
	)
	return conn, err
}

func NewHandler(c *conf.Params, logger log.Logger, traceProvider trace.TracerProvider) (h *Handler, cancel func(), err error) {
	userCenterConn, err := grpcConnection(c.UserCenterSvcAddr, logger, traceProvider)
	if err != nil {
		return
	}
	iamConn, err := grpcConnection(
		c.IAMSvcAddr,
		logger,
		traceProvider,
		klog.WithCustomExtractArgs(func(context.Context, interface{}) string {
			return ""
		}),
	)
	if err != nil {
		userCenterConn.Close()
		return
	}
	studioConn, err := grpcConnection(c.SmartPhotoStudioSvcAddr, logger, traceProvider)
	if err != nil {
		userCenterConn.Close()
		iamConn.Close()
		return
	}

	opsMaterialConn, err := grpcConnection(c.OpsMaterialSvcAddr, logger, traceProvider)
	if err != nil {
		userCenterConn.Close()
		iamConn.Close()
		studioConn.Close()
		return
	}

	h = &Handler{
		UserCenterClient:         ucapi.NewUserCenterClient(userCenterConn),
		IAMMembershipClient:      iamapi.NewMembershipAdministrationServiceClient(iamConn),
		IAMAuthenticationClient:  iambridge.NewAuthenticationClient(iamConn),
		IAMSessionClient:         iamapi.NewAuthenticationServiceClient(iamConn),
		IAMTenantAccessClient:    iamapi.NewTenantIdentityAccessServiceClient(iamConn),
		StudioConversationClient: conversationapi.NewConversationServiceClient(studioConn),
		StudioAgentClient:        agentapi.NewAgentServiceClient(studioConn),
		MaterialPositionsClient:  opmapi.NewMaterialPositionsClient(opsMaterialConn),
		MaterialServiceClient:    opmapi.NewMaterialServiceClient(opsMaterialConn),
		IAMServiceID:             c.IAMServiceID,
	}

	cancel = func() {
		userCenterConn.Close()
		iamConn.Close()
		studioConn.Close()
	}

	return
}
func GRPCCommonParams(next http.Handler) http.Handler {
	return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		mCtx := cparam.GRPCCommonParams(r.Context())

		next.ServeHTTP(rw, r.WithContext(mCtx))
	})
}

// IAMServiceContext 为可信系统调用附加仅用于标识调用方的服务 ID。
func (h *Handler) IAMServiceContext(ctx context.Context) (context.Context, error) {
	serviceID := strings.TrimSpace(h.IAMServiceID)
	if serviceID == "" {
		return nil, kerr.ServiceUnavailable(
			"IAM_SERVICE_ID_UNAVAILABLE",
			"IAM 服务标识未配置",
		)
	}
	return metadata.AppendToOutgoingContext(ctx, "x-pg-service-id", serviceID), nil
}

func HandlerFunc(handler interface{}) khttp.HandlerFunc {
	setSpanToRsp := func(ctx khttp.Context) {
		span := trace.SpanFromContext(ctx)
		if span != nil {
			ctx.Response().Header().Set("Trace-Id", span.SpanContext().TraceID().String())
		}
	}
	// 使日志中的 operation 字段为请求 path
	trySetOperation := func(ctx context.Context) {
		if tr, ok := transport.FromServerContext(ctx); ok {
			if tr, ok := tr.(khttp.Transporter); ok {
				khttp.SetOperation(ctx, tr.PathTemplate())
			}
		}
	}

	if fn, ok := handler.(func(*RequestContext) (any, error)); ok {
		return func(ctx khttp.Context) error {
			trySetOperation(ctx)

			next := ctx.Middleware(func(ctx2 context.Context, _ any) (any, error) {
				sCtx := khttpWithContext(ctx, ctx2)
				setSpanToRsp(sCtx)

				return fn(sCtx)
			})
			res, err := next(ctx, nil)
			if err != nil {
				return err
			}
			return render.RenderJSON(ctx, res)
		}
	}
	if fn, ok := handler.(func(*RequestContext) error); ok {
		return func(ctx khttp.Context) error {
			trySetOperation(ctx)

			next := ctx.Middleware(func(ctx2 context.Context, _ any) (any, error) {
				sCtx := khttpWithContext(ctx, ctx2)
				setSpanToRsp(sCtx)
				err := fn(sCtx)
				return nil, err
			})

			_, err := next(ctx, nil)
			return err
		}
	}

	panic("invalid handler")
}

// LoginRequired http filter for backend system
func LoginRequired(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, err := iuser.AcquireUserFromCookie(r)
		if err != nil {
			render.LoginRequired(w)
			return
		}

		ctx := iuser.WithUser(r.Context(), user)
		r = r.WithContext(ctx)

		next.ServeHTTP(w, r)
	})
}

func HandlerWithInput[T any](handler func(*RequestContext, *T) (any, error)) khttp.HandlerFunc {
	fn := func(ctx *RequestContext) (any, error) {
		var in T
		if err := injectRequestParams(ctx, &in); err != nil {
			return nil, err
		}
		return handler(ctx, &in)
	}
	return HandlerFunc(fn)
}

func HandlerWithCall[IN, OUT any](rpcCall func(context.Context, *IN, ...grpc.CallOption) (*OUT, error), fn ...func(*RequestContext, *IN)) khttp.HandlerFunc {
	handler := func(ctx *RequestContext) (any, error) {
		var in IN
		if err := injectRequestParams(ctx, &in); err != nil {
			return nil, err
		}
		for _, v := range fn {
			v(ctx, &in)
		}
		return rpcCall(ctx, &in)
	}
	return HandlerFunc(handler)
}

func injectRequestParams(ctx *RequestContext, in any) error {
	if ctx.Request().ContentLength > 0 {
		if err := ctx.Bind(&in); err != nil {
			return kerr.BadRequest(err.Error(), "请求参数解析失败")
		}
	}
	if err := ctx.BindVars(&in); err != nil {
		return kerr.BadRequest(err.Error(), "请求参数解析失败")
	}

	rv := reflect.ValueOf(in).Elem()

	// scope
	if scope := rv.FieldByName("Scope"); scope.IsValid() {
		scope.SetString(ctx.Request().Header.Get("X-Pg-Scope"))
	}

	// editor
	if user, ok := iuser.FromContext(ctx); ok {
		if creator := rv.FieldByName("Creator"); creator.IsValid() && creator.Kind() == reflect.String {
			creator.SetString(user.Name)
		}
		if editor := rv.FieldByName("Editor"); editor.IsValid() && editor.Kind() == reflect.String {
			editor.SetString(user.Name)
		}
	}
	return nil
}
