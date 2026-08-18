package v2

import (
	"strings"

	kerr "github.com/go-kratos/kratos/v2/errors"
	khttp "github.com/go-kratos/kratos/v2/transport/http"
	"github.com/pinguo-icc/go-base/v2/iuser"
	"github.com/pinguo-icc/kratos-template-bff/internal/infrastructure/cparam"
	"github.com/pinguo-icc/kratos-template-bff/internal/infrastructure/server"
	ucapi "github.com/pinguo-icc/usercenter-svc/api"
)

const (
	temporaryLoginCountryCode = int32(86)
)

// LoginContextBuilder creates the same application login response used by the
// existing SMS flow after a trusted UserCenter user has been obtained.
type LoginContextBuilder interface {
	BuildLoginResponse(Context, *ucapi.UserWithToken, string) (any, error)
}

// Login handles OA Cookie based application login.
type Login struct {
	*server.Handler
	LoginContextBuilder LoginContextBuilder
	MobileResolver      *EmailMobileResolver
}

type VerifySessionRequest struct {
	TenantID string `json:"tenantID"`
}

func (l *Login) Routes(r *khttp.Router) {
	r.POST(
		"/verify-session",
		server.HandlerWithInput(l.VerifySession),
		RequireOACookie,
	)
}

// VerifySession exchanges a verified OA session for the existing application
// login context. The mobile mapping is temporary until the email lookup API is
// available.
func (l *Login) VerifySession(ctx Context, req *VerifySessionRequest) (any, error) {
	oaUser, ok := iuser.FromContext(ctx)
	if !ok || oaUser == nil || strings.TrimSpace(oaUser.Email) == "" {
		return nil, errUnauthenticated
	}

	tenantID := strings.TrimSpace(req.TenantID)
	if tenantID == "" {
		return nil, kerr.BadRequest("TENANT_ID_REQUIRED", "tenantID 不能为空")
	}
	if l.LoginContextBuilder == nil {
		return nil, kerr.ServiceUnavailable(
			"LOGIN_CONTEXT_BUILDER_UNAVAILABLE",
			"登录服务暂不可用",
		)
	}
	mobile, ok := l.MobileResolver.Resolve(oaUser.Email)
	if !ok {
		return nil, kerr.Forbidden(
			"OA_EMAIL_MOBILE_NOT_CONFIGURED",
			"当前 OA 邮箱未配置手机号",
		)
	}

	user, err := l.UserCenterClient.GetUserByMobile(
		cparam.GRPCCommonParams(ctx),
		&ucapi.GetUserByMobileRequest{
			Mobile:    mobile,
			Cc:        temporaryLoginCountryCode,
			WithToken: true,
		},
	)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(user.GetEmail()) == "" {
		user.Email = strings.TrimSpace(oaUser.Email)
	}
	if strings.TrimSpace(user.GetUserId()) == "" {
		return nil, kerr.ServiceUnavailable(
			"USERCENTER_USER_UNAVAILABLE",
			"用户登录信息获取失败",
		)
	}
	if strings.TrimSpace(user.GetToken()) == "" {
		return nil, kerr.ServiceUnavailable(
			"USERCENTER_TOKEN_UNAVAILABLE",
			"用户登录凭证获取失败",
		)
	}
	return l.LoginContextBuilder.BuildLoginResponse(ctx, user, tenantID)
}
