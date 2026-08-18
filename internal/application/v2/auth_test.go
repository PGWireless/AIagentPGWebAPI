package v2

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	khttp "github.com/go-kratos/kratos/v2/transport/http"
	"github.com/pinguo-icc/go-base/v2/crypt"
	"github.com/pinguo-icc/go-base/v2/iuser"
)

func addValidOACookie(request *http.Request) {
	addValidOACookieForEmail(request, "cookie@example.com")
}

func addValidOACookieForEmail(request *http.Request, email string) {
	cookieValue := crypt.PinguoEncrypt(fmt.Sprintf(
		`{"Name":"Cookie User","mail":%q,"Timestamp":%d}`,
		email,
		time.Now().Unix(),
	), "SLb%SynTR460YM!x")
	request.AddCookie(&http.Cookie{Name: oaCookieName, Value: cookieValue})
}

func TestRequireOACookieRejectsMissingCookie(t *testing.T) {
	handler := RequireOACookie(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Fatal("next handler must not run")
	}))

	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/v2/example", nil))

	if response.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusUnauthorized)
	}
}

func TestRequireOACookieStoresVerifiedUser(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/v2/example", nil)
	addValidOACookie(request)

	called := false
	handler := RequireOACookie(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		called = true
		user, ok := iuser.FromContext(r.Context())
		if !ok || user.Name != "Cookie User" || user.Email != "cookie@example.com" {
			t.Fatalf("verified user = %#v, exists = %v", user, ok)
		}
	}))

	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)

	if !called {
		t.Fatal("next handler was not called")
	}
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
}

func TestSessionIncludesConfiguredMobile(t *testing.T) {
	server := khttp.NewServer()
	(&Auth{MobileResolver: testEmailMobileResolver()}).Routes(server.Route("/v2/auth"))

	request := httptest.NewRequest(http.MethodGet, "/v2/auth/session", nil)
	addValidOACookie(request)
	response := httptest.NewRecorder()
	server.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", response.Code, response.Body.String())
	}
	var got CurrentSessionResponse
	if err := json.NewDecoder(response.Body).Decode(&got); err != nil {
		t.Fatalf("decode session response: %v", err)
	}
	if got.User.ID != "cookie@example.com" ||
		got.User.Name != "Cookie User" ||
		got.User.Email != "cookie@example.com" ||
		got.User.Mobile != "18008008005" {
		t.Fatalf("session user = %#v", got.User)
	}
}

func TestSessionRejectsEmailWithoutMobileMapping(t *testing.T) {
	server := khttp.NewServer()
	(&Auth{MobileResolver: testEmailMobileResolver()}).Routes(server.Route("/v2/auth"))

	request := httptest.NewRequest(http.MethodGet, "/v2/auth/session", nil)
	addValidOACookieForEmail(request, "unknown@example.com")
	response := httptest.NewRecorder()
	server.ServeHTTP(response, request)

	if response.Code != http.StatusForbidden {
		t.Fatalf("status = %d, body = %s", response.Code, response.Body.String())
	}
}

func TestExpireOACookie(t *testing.T) {
	tests := []struct {
		name       string
		secure     bool
		wantSecure bool
	}{
		{name: "http local development", secure: false, wantSecure: false},
		{name: "https production", secure: true, wantSecure: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response := httptest.NewRecorder()
			expireOACookie(response, tt.secure)

			cookies := response.Result().Cookies()
			if len(cookies) != 1 {
				t.Fatalf("cookies count = %d, want 1", len(cookies))
			}
			cookie := cookies[0]
			if cookie.Name != oaCookieName || cookie.Value != "" {
				t.Fatalf("cookie identity/value = %q/%q", cookie.Name, cookie.Value)
			}
			if cookie.Domain != strings.TrimPrefix(oaCookieDomain, ".") || cookie.Path != oaCookiePath {
				t.Fatalf("cookie scope = domain %q path %q", cookie.Domain, cookie.Path)
			}
			if cookie.MaxAge != -1 || !cookie.Expires.Before(time.Now()) {
				t.Fatalf("cookie is not expired: MaxAge=%d Expires=%s", cookie.MaxAge, cookie.Expires)
			}
			if !cookie.HttpOnly || cookie.SameSite != http.SameSiteLaxMode {
				t.Fatalf("cookie security attributes = %#v", cookie)
			}
			if cookie.Secure != tt.wantSecure {
				t.Fatalf("cookie Secure = %v, want %v", cookie.Secure, tt.wantSecure)
			}

			header := response.Header().Get("Set-Cookie")
			for _, part := range []string{
				"c360_oa_user_info=",
				"Path=/",
				"Domain=pinguo.cn",
				"Expires=Thu, 01 Jan 1970 00:00:00 GMT",
				"Max-Age=0",
			} {
				if !strings.Contains(header, part) {
					t.Fatalf("Set-Cookie %q does not contain %q", header, part)
				}
			}
		})
	}
}

func TestRequestIsHTTPS(t *testing.T) {
	request := httptest.NewRequest(http.MethodPost, "http://turing-vision-local.pinguo.cn/v2/auth/logout", nil)
	if requestIsHTTPS(request) {
		t.Fatal("plain HTTP request reported as HTTPS")
	}

	request.Header.Set("X-Forwarded-Proto", "https")
	if !requestIsHTTPS(request) {
		t.Fatal("proxied HTTPS request was not detected")
	}
}
