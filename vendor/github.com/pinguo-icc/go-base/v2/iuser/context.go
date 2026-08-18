package iuser

import (
	"context"
	"encoding/base64"
	"fmt"

	"github.com/go-kratos/kratos/v2/log"
	"google.golang.org/grpc/metadata"
)

type userCtxKey struct{}

const (
	userKeyName  = "userKeyName"
	UserKeyEmail = "userKeyEmail"
)

// FromContext get user from context
func FromContext(ctx context.Context) (*User, bool) {
	user, ok := ctx.Value(userCtxKey{}).(*User)
	return user, ok
}

// WithUser store user in context
func WithUser(ctx context.Context, user *User) context.Context {
	return context.WithValue(ctx, userCtxKey{}, user)
}

func enCodeValue(v string) string {
	return base64.StdEncoding.EncodeToString([]byte(v))
}

func deCodeValue(v string) string {
	decodedBytes, _ := base64.StdEncoding.DecodeString(v)

	return string(decodedBytes)
}

// AppendUserToOutgoing append user info to gRPC outgoing context
func AppendUserToOutgoing(ctx context.Context) context.Context {
	user, ok := FromContext(ctx)
	if !ok {
		return ctx
	}

	return metadata.AppendToOutgoingContext(ctx,
		userKeyName, enCodeValue(user.Name),
		UserKeyEmail, enCodeValue(user.Email),
	)
}

// UserFromOutgoingContext get userName,email info from gRPC going context
func UserFromOutgoingContext(ctx context.Context) (name, email string) {
	md, ok := metadata.FromOutgoingContext(ctx)
	if !ok {
		return
	}
	return envFromMetadataMD(md)
}

// UserFromIncomingContext get userName,email  info from gRPC incoming context
func UserFromIncomingContext(ctx context.Context) (name, email string) {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return
	}
	return envFromMetadataMD(md)
}

func envFromMetadataMD(md metadata.MD) (name, email string) {
	uName := md.Get(userKeyName)
	if len(uName) != 1 || uName[0] == "" {
		return
	}

	name = deCodeValue(uName[0])
	uEmail := md.Get(UserKeyEmail)
	if len(uEmail) == 1 && uEmail[0] != "" {
		email = deCodeValue(uEmail[0])
	}

	return
}

func GetUserFromMata(ctx context.Context) (name, email string) {
	name, email = UserFromOutgoingContext(ctx)
	if name == "" {
		name, email = UserFromIncomingContext(ctx)
	}

	return name, email
}

func HttpUserLogValuer() log.Valuer {
	return func(ctx context.Context) interface{} {
		user, ok := FromContext(ctx)
		if !ok || user == nil {
			return "未知用户"
		}

		return fmt.Sprintf("%s(%s)", user.Name, user.Email)
	}
}
