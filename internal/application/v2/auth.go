package v2

import (
	"net/http"
	"strings"
	"time"

	kerr "github.com/go-kratos/kratos/v2/errors"
	khttp "github.com/go-kratos/kratos/v2/transport/http"
	"github.com/pinguo-icc/go-base/v2/iuser"
	"github.com/pinguo-icc/kratos-template-bff/internal/infrastructure/server"
)

const (
	oaCookieName   = "c360_oa_user_info"
	oaCookieDomain = ".pinguo.cn"
	oaCookiePath   = "/"
)

// Auth exposes OA Cookie session operations for the new v2 API surface.
type Auth struct {
	MobileResolver *EmailMobileResolver
}

// Routes registers the public v2 authentication endpoints.
func (a *Auth) Routes(r *khttp.Router) {
	r.GET("/session", server.HandlerFunc(a.Session), RequireOACookie)
	r.POST("/logout", a.Logout)
}

// Session returns the current user after RequireOACookie verifies the OA Cookie.
func (a *Auth) Session(ctx Context) (any, error) {
	user, ok := iuser.FromContext(ctx)
	if !ok || user == nil {
		return nil, errUnauthenticated
	}
	mobile, ok := a.MobileResolver.Resolve(user.Email)
	if !ok {
		return nil, kerr.Forbidden(
			"OA_EMAIL_MOBILE_NOT_CONFIGURED",
			"当前 OA 邮箱未配置手机号",
		)
	}
	return CurrentSessionResponse{
		User: CurrentUser{
			ID:     user.Email,
			Name:   user.Name,
			Email:  user.Email,
			Mobile: mobile,
		},
	}, nil
}

// Logout expires the OA Cookie. It is intentionally idempotent and does not
// require a valid session.
func (a *Auth) Logout(ctx khttp.Context) error {
	expireOACookie(ctx.Response(), requestIsHTTPS(ctx.Request()))
	ctx.Response().WriteHeader(http.StatusNoContent)
	return nil
}

func requestIsHTTPS(r *http.Request) bool {
	if r.TLS != nil {
		return true
	}
	return strings.EqualFold(strings.TrimSpace(r.Header.Get("X-Forwarded-Proto")), "https")
}

func expireOACookie(w http.ResponseWriter, secure bool) {
	http.SetCookie(w, &http.Cookie{
		Name:     oaCookieName,
		Value:    "",
		Path:     oaCookiePath,
		Domain:   oaCookieDomain,
		Expires:  time.Unix(0, 0).UTC(),
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteLaxMode,
	})
}

// CurrentSessionResponse exposes verified OA identity plus the server-owned
// mobile mapping used by the temporary login flow.
type CurrentSessionResponse struct {
	User CurrentUser `json:"user"`
}

type CurrentUser struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Email  string `json:"email"`
	Mobile string `json:"mobile"`
}
