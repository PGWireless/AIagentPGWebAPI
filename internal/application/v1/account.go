package v1

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"strconv"
	"strings"

	kerr "github.com/go-kratos/kratos/v2/errors"
	khttp "github.com/go-kratos/kratos/v2/transport/http"
	"github.com/google/uuid"
	"github.com/pinguo-icc/go-base/v2/ipfilter"
	"github.com/pinguo-icc/kratos-template-bff/internal/infrastructure/cparam"
	"github.com/pinguo-icc/kratos-template-bff/internal/infrastructure/iambridge"
	iamapi "github.com/pinguo-icc/smart-photo-studio-iam-svc/api/v1/iam"
	ucapi "github.com/pinguo-icc/usercenter-svc/api"
	"google.golang.org/grpc/metadata"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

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

	user, err := a.UserCenterClient.GetUserByMobile(cparam.GRPCCommonParams(ctx), &ucapi.GetUserByMobileRequest{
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
	return a.UserCenterClient.SendVerifyCode(cparam.GRPCCommonParams(ctx), userCenterReq)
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

// LoginAuthorization 是前端后续请求唯一需要保存和发送的认证信息。
type LoginAuthorization struct {
	TokenType   string                 `json:"tokenType"`
	AccessToken string                 `json:"accessToken"`
	ExpiresAt   *timestamppb.Timestamp `json:"expiresAt"`
}

// LoginPermission 返回 IAM 已确认的当前主体、租户和组织范围。
type LoginPermission struct {
	ActorChain      *iamapi.ActorChain        `json:"actorChain"`
	TenantSelection *iamapi.TenantSelection   `json:"tenantSelection"`
	RequestedScope  *iamapi.OrganizationScope `json:"requestedScope"`
}

// LoginContext 聚合一次登录所需的用户、租户、认证和权限上下文。
type LoginContext struct {
	User          *ucapi.UserWithToken `json:"user"`
	Tenant        *iamapi.LoginTenant  `json:"tenant"`
	Authorization *LoginAuthorization  `json:"authorization"`
	Permission    *LoginPermission     `json:"permission"`
}

// LoginByMobileVerifyCodeResponse 以单一 loginContext 返回完整登录结果。
type LoginByMobileVerifyCodeResponse struct {
	LoginContext *LoginContext `json:"loginContext"`
}

type loginRequestMetadata struct {
	clientFingerprint string
	requestID         string
	traceID           string
}

// LoginByMobileVerifyCode 校验短信验证码，并建立已绑定租户的 IAM 登录上下文。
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
	user, err := a.UserCenterClient.MobileVerifyLogin(cparam.GRPCCommonParams(ctx), &ucapi.MobileVerifyLoginRequest{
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
	loginContext, err := a.buildLoginContext(
		ctx,
		user,
		tenant,
		extractLoginRequestMetadata(ctx),
	)
	if err != nil {
		return nil, err
	}
	return &LoginByMobileVerifyCodeResponse{
		LoginContext: loginContext,
	}, nil
}

func (a *Account) buildLoginContext(
	ctx context.Context,
	user *ucapi.UserWithToken,
	tenant *iamapi.LoginTenant,
	requestMetadata loginRequestMetadata,
) (*LoginContext, error) {
	authenticated, err := a.IAMAuthenticationClient.Authenticate(
		ctx,
		&iambridge.AuthenticateRequest{
			Credential: &iambridge.AuthenticateRequest_UserCenterToken{
				UserCenterToken: &iambridge.UserCenterTokenCredential{
					Subject: user.GetUserId(),
					Token:   user.GetToken(),
				},
			},
			ClientFingerprint: requestMetadata.clientFingerprint,
		},
	)
	if err != nil {
		return nil, err
	}
	principalID := strings.TrimSpace(authenticated.GetPrincipal().GetPrincipalId())
	if principalID == "" {
		return nil, kerr.Unauthorized("INVALID_IAM_PRINCIPAL", "IAM 登录主体无效")
	}
	userIAMContext := metadata.AppendToOutgoingContext(
		ctx,
		"authorization",
		"Bearer "+authenticated.GetAccessToken(),
	)
	selected, err := a.IAMSessionClient.SelectTenant(
		userIAMContext,
		&iamapi.SelectTenantRequest{
			AccessToken: authenticated.GetAccessToken(),
			TenantId:    tenant.GetId(),
			Source:      "session",
		},
	)
	if err != nil {
		return nil, err
	}
	actorChain := &iamapi.ActorChain{
		InitiatorPrincipalId: principalID,
		EffectivePrincipalId: principalID,
	}
	iamServiceContext, err := a.IAMServiceContext(ctx)
	if err != nil {
		return nil, err
	}
	resolved, err := a.IAMTenantAccessClient.ResolveTenantContext(
		iamServiceContext,
		&iamapi.ResolveTenantContextRequest{
			AccessToken: authenticated.GetAccessToken(),
			ActorChain:  actorChain,
			Selection:   selected.GetSelection(),
			RequestId:   requestMetadata.requestID,
			TraceId:     requestMetadata.traceID,
		},
	)
	if err != nil {
		return nil, err
	}
	if resolved.GetContext() == nil || resolved.GetContext().GetOrganizationScope() == nil {
		return nil, kerr.Unauthorized(
			"TRUSTED_ACCESS_CONTEXT_ABSENT",
			"IAM 未返回可信访问上下文",
		)
	}
	accessToken, err := encodeAuthorizationCredential(authorizationCredential{
		IAMAccessToken:  authenticated.GetAccessToken(),
		ActorChain:      actorChain,
		TenantSelection: selected.GetSelection(),
	})
	if err != nil {
		return nil, err
	}
	return &LoginContext{
		User:   sanitizedLoginUser(user),
		Tenant: tenant,
		Authorization: &LoginAuthorization{
			TokenType:   "Bearer",
			AccessToken: accessToken,
			ExpiresAt: earliestTimestamp(
				authenticated.GetAccessTokenExpiresAt(),
				selected.GetExpiresAt(),
			),
		},
		Permission: &LoginPermission{
			ActorChain:      actorChain,
			TenantSelection: selected.GetSelection(),
			RequestedScope:  resolved.GetContext().GetOrganizationScope(),
		},
	}, nil
}

func extractLoginRequestMetadata(ctx Context) loginRequestMetadata {
	requestID := strings.TrimSpace(ctx.Request().Header.Get("X-Request-Id"))
	if requestID == "" {
		requestID = uuid.NewString()
	}
	return loginRequestMetadata{
		clientFingerprint: loginClientFingerprint(ctx),
		requestID:         requestID,
		traceID:           requestTraceID(ctx),
	}
}

func sanitizedLoginUser(user *ucapi.UserWithToken) *ucapi.UserWithToken {
	if user == nil {
		return nil
	}
	safe := proto.Clone(user).(*ucapi.UserWithToken)
	safe.Token = ""
	safe.TokenExpire = 0
	safe.TokenEnd = 0
	for _, third := range safe.Third {
		if third != nil {
			third.AccessToken = ""
		}
	}
	return safe
}

func loginClientFingerprint(ctx Context) string {
	if value := strings.TrimSpace(ctx.Request().Header.Get("X-Client-Fingerprint")); value != "" {
		return value
	}
	sum := sha256.Sum256([]byte(
		ctx.Request().UserAgent() + "\x00" + ipfilter.GetIPAddress(ctx.Request()),
	))
	return hex.EncodeToString(sum[:])
}

func earliestTimestamp(
	left *timestamppb.Timestamp,
	right *timestamppb.Timestamp,
) *timestamppb.Timestamp {
	if left == nil {
		return right
	}
	if right == nil || left.AsTime().Before(right.AsTime()) {
		return left
	}
	return right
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
