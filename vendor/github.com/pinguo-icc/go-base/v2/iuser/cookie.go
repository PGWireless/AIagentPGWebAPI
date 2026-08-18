package iuser

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"time"

	"github.com/pinguo-icc/go-base/v2/crypt"
)

const (
	cookieName        = "c360_oa_user_info"
	cookieDecryptSalt = "SLb%SynTR460YM!x"
	cookieValidDays   = 30
)

// AcquireUserFromCookie acquire user info from cookie
//  `ErrNoUser` returned if cookie info not preset
//  `ErrUserTokenExpired` returned if cookie expired
func AcquireUserFromCookie(r *http.Request) (*User, error) {
	return AcquireUserFromCookieName(r, cookieName, cookieDecryptSalt, cookieValidDays)
}

func AcquireUserFromCookieName(r *http.Request, name, salt string, validDays int) (*User, error) {
	info, err := r.Cookie(name)
	if errors.Is(err, http.ErrNoCookie) {
		return nil, ErrNoUser
	}

	unescapeInfo, err := url.QueryUnescape(info.Value)
	if err != nil {
		return nil, err
	}

	decryptedInfo := crypt.PinguoDecrypt(unescapeInfo, salt)
	if len(decryptedInfo) == 0 {
		return nil, errors.New("iuser: decrypt user from cookie failed")
	}

	user := new(cookieUserInfo)
	if err := json.Unmarshal([]byte(decryptedInfo), user); err != nil {
		return nil, err
	}

	if time.Unix(user.Timestamp, 0).AddDate(0, 0, validDays).Before(time.Now()) {
		return nil, ErrUserTokenExpired
	}

	return &User{
		Name:  user.Name,
		Email: user.Email,
	}, nil
}

type cookieUserInfo struct {
	Name      string
	Email     string `json:"mail"`
	Timestamp int64
	Token     string
}
