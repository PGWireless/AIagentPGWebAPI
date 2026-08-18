package iuser

import (
	"errors"
	"net/http"
)

// User user info
type User struct {
	Name  string
	Email string
	Token string
}

// AcquireUser acquire user from http request
type AcquireUser func(*http.Request) (*User, error)

var (
	// ErrUserTokenExpired acquired expired user info
	ErrUserTokenExpired = errors.New("iuser: user token is expired")

	// ErrNoUser can not find user info
	ErrNoUser = errors.New("iuser: user info not present")
)
