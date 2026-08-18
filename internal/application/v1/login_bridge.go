package v1

import (
	"strings"

	ucapi "github.com/pinguo-icc/usercenter-svc/api"
)

// BuildLoginResponse bridges trusted non-SMS login flows to the existing v1
// tenant validation and IAM login-context implementation. Existing v1 HTTP
// handlers do not call this bridge.
func (a *Account) BuildLoginResponse(
	ctx Context,
	user *ucapi.UserWithToken,
	tenantID string,
) (any, error) {
	tenant, err := a.loginTenant(ctx, user.GetUserId(), strings.TrimSpace(tenantID))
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
