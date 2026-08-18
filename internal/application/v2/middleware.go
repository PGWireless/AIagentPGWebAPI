package v2

import (
	"encoding/json"
	"net/http"

	"github.com/pinguo-icc/go-base/v2/iuser"
)

var errUnauthenticated = &authenticationError{
	Code:    http.StatusUnauthorized,
	Message: "未登录或登录已过期",
}

type authenticationError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func (e *authenticationError) Error() string {
	return e.Message
}

// RequireOACookie verifies the OA Cookie and stores only the verified user in
// the request context. Cookie data and decoded token values are never logged.
func RequireOACookie(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, err := iuser.AcquireUserFromCookie(r)
		if err != nil || user == nil || user.Email == "" {
			writeUnauthenticated(w)
			return
		}
		next.ServeHTTP(w, r.WithContext(iuser.WithUser(r.Context(), user)))
	})
}

func writeUnauthenticated(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusUnauthorized)
	_ = json.NewEncoder(w).Encode(errUnauthenticated)
}
