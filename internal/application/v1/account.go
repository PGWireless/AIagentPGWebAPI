package v1

import (
	"context"
	"strconv"
	"strings"

	kerr "github.com/go-kratos/kratos/v2/errors"
	khttp "github.com/go-kratos/kratos/v2/transport/http"
	"github.com/pinguo-icc/go-base/v2/ipfilter"
	iamapi "github.com/pinguo-icc/smart-photo-studio-iam-svc/api/v1/iam"
	ucapi "github.com/pinguo-icc/usercenter-svc/api"

	"github.com/pinguo-icc/kratos-template-bff/internal/infrastructure/server"
)

const (
	defaultCountryCode = 86
	loginScene         = "login"
)

// Account 处理账号登录相关请求。
type Account struct {
	*server.Handler
}

// Routes 注册账号公开路由。
func (a *Account) Routes(r *khttp.Router) {
	account := r.Group("/account")
	account.POST("/mobile/verify-code/send", server.HandlerWithInput(a.SendMobileVerifyCode))
	account.GET("/login/tenants", server.HandlerFunc(a.ListLoginTenants))
	account.POST("/login/verify-code", server.HandlerWithInput(a.LoginByMobileVerifyCode))
}

// ListLoginTenants 根据手机号查询用户可用于登录的租户。
func (a *Account) ListLoginTenants(ctx Context) (any, error) {
	return a.listLoginTenantsByMobile(ctx, ctx.Query().Get("mobile"))
}

func (a *Account) listLoginTenantsByMobile(
	ctx context.Context,
	mobile string,
) (*iamapi.ListLoginTenantsResponse, error) {
	mobile = strings.TrimSpace(mobile)
	if mobile == "" {
		return nil, kerr.BadRequest("MOBILE_REQUIRED", "mobile 不能为空")
	}

	user, err := a.UserCenterClient.GetUserByMobile(ctx, &ucapi.GetUserByMobileRequest{
		Mobile: mobile,
		Cc:     defaultCountryCode,
	})
	if err != nil {
		return nil, err
	}
	return a.listLoginTenants(ctx, user.GetUserId())
}

// SendMobileVerifyCodeRequest 是发送手机验证码的请求参数。
type SendMobileVerifyCodeRequest struct {
	Mobile  string `json:"mobile"`
	CC      string `json:"cc"`
	Type    string `json:"type"`
	IsVoice string `json:"isVoice"`
}

// SendMobileVerifyCode 通过 usercenter-svc 发送登录验证码。
func (a *Account) SendMobileVerifyCode(
	ctx Context,
	req *SendMobileVerifyCodeRequest,
) (any, error) {
	userCenterReq, err := req.toUserCenterRequest()
	if err != nil {
		return nil, err
	}
	return a.UserCenterClient.SendVerifyCode(ctx, userCenterReq)
}

func (r *SendMobileVerifyCodeRequest) toUserCenterRequest() (*ucapi.SendVerifyCodeRequest, error) {
	mobile := strings.TrimSpace(r.Mobile)
	if mobile == "" {
		return nil, kerr.BadRequest("MOBILE_REQUIRED", "mobile 不能为空")
	}

	cc, err := parseOptionalInt32(r.CC, defaultCountryCode, 1, "cc")
	if err != nil {
		return nil, err
	}
	isVoice, err := parseOptionalInt32(r.IsVoice, 0, 0, "isVoice")
	if err != nil {
		return nil, err
	}
	if isVoice != 0 && isVoice != 1 {
		return nil, kerr.BadRequest("INVALID_IS_VOICE", "isVoice 只能为 0 或 1")
	}

	scene := strings.TrimSpace(r.Type)
	if scene == "" {
		scene = loginScene
	}
	if scene != loginScene && scene != "login_resend" {
		return nil, kerr.BadRequest("INVALID_VERIFY_CODE_TYPE", "type 只能为 login 或 login_resend")
	}

	return &ucapi.SendVerifyCodeRequest{
		Mobile:  mobile,
		Cc:      cc,
		Scene:   scene,
		IsVoice: isVoice,
	}, nil
}

// LoginByMobileVerifyCodeRequest 是手机验证码登录请求。
type LoginByMobileVerifyCodeRequest struct {
	Mobile     string `json:"mobile"`
	CC         string `json:"cc"`
	VerifyCode string `json:"verifyCode"`
	TenantID   string `json:"tenantID"`
}

// LoginByMobileVerifyCodeResponse 返回 usercenter 登录信息和已选租户。
type LoginByMobileVerifyCodeResponse struct {
	User   *ucapi.UserWithToken `json:"user"`
	Tenant *iamapi.LoginTenant  `json:"tenant"`
}

// LoginByMobileVerifyCode 校验短信验证码，并确认用户可登录指定租户。
func (a *Account) LoginByMobileVerifyCode(
	ctx Context,
	req *LoginByMobileVerifyCodeRequest,
) (any, error) {
	if err := req.validate(); err != nil {
		return nil, err
	}

	cc, err := parseOptionalInt32(req.CC, defaultCountryCode, 1, "cc")
	if err != nil {
		return nil, err
	}
	user, err := a.UserCenterClient.MobileVerifyLogin(ctx, &ucapi.MobileVerifyLoginRequest{
		Mobile:     strings.TrimSpace(req.Mobile),
		Cc:         cc,
		VerifyCode: strings.TrimSpace(req.VerifyCode),
		ExtraParam: &ucapi.LoginExtraParams{
			Ip: ipfilter.GetIPAddress(ctx.Request()),
		},
	})
	if err != nil {
		return nil, err
	}

	tenant, err := a.loginTenant(ctx, user.GetUserId(), strings.TrimSpace(req.TenantID))
	if err != nil {
		return nil, err
	}
	return &LoginByMobileVerifyCodeResponse{
		User:   user,
		Tenant: tenant,
	}, nil
}

func (r *LoginByMobileVerifyCodeRequest) validate() error {
	switch {
	case strings.TrimSpace(r.Mobile) == "":
		return kerr.BadRequest("MOBILE_REQUIRED", "mobile 不能为空")
	case strings.TrimSpace(r.VerifyCode) == "":
		return kerr.BadRequest("VERIFY_CODE_REQUIRED", "verifyCode 不能为空")
	case strings.TrimSpace(r.TenantID) == "":
		return kerr.BadRequest("TENANT_ID_REQUIRED", "tenantID 不能为空")
	default:
		return nil
	}
}

func (a *Account) loginTenant(
	ctx context.Context,
	userID string,
	tenantID string,
) (*iamapi.LoginTenant, error) {
	resp, err := a.listLoginTenants(ctx, userID)
	if err != nil {
		return nil, err
	}
	for _, tenant := range resp.GetTenants() {
		if tenant != nil && tenant.GetId() == tenantID {
			return tenant, nil
		}
	}
	return nil, kerr.Forbidden("TENANT_ACCESS_DENIED", "无权访问该租户")
}

func (a *Account) listLoginTenants(
	ctx context.Context,
	userID string,
) (*iamapi.ListLoginTenantsResponse, error) {
	if strings.TrimSpace(userID) == "" {
		return nil, kerr.Unauthorized("INVALID_LOGIN_USER", "登录用户信息无效")
	}

	return a.IAMMembershipClient.ListLoginTenants(ctx, &iamapi.ListLoginTenantsRequest{
		UserId: userID,
	})
}

func parseOptionalInt32(
	value string,
	defaultValue int32,
	minValue int32,
	field string,
) (int32, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return defaultValue, nil
	}
	parsed, err := strconv.ParseInt(value, 10, 32)
	if err != nil || parsed < int64(minValue) {
		requirement := "必须为非负整数"
		if minValue > 0 {
			requirement = "必须为正整数"
		}
		return 0, kerr.BadRequest(
			"INVALID_"+strings.ToUpper(field),
			field+" "+requirement,
		)
	}
	return int32(parsed), nil
}
