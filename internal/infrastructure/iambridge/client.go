package iambridge

import (
	"context"

	"google.golang.org/grpc"
)

const authenticateFullMethod = "/iam.v1.AuthenticationService/Authenticate"

// AuthenticationClient 是 BFF 使用的最小 IAM 认证客户端边界。
type AuthenticationClient interface {
	Authenticate(
		ctx context.Context,
		in *AuthenticateRequest,
		opts ...grpc.CallOption,
	) (*AuthenticateResponse, error)
}

type authenticationClient struct {
	connection grpc.ClientConnInterface
}

// NewAuthenticationClient 创建与 IAM AuthenticationService 线协议兼容的客户端。
func NewAuthenticationClient(connection grpc.ClientConnInterface) AuthenticationClient {
	return &authenticationClient{connection: connection}
}

func (c *authenticationClient) Authenticate(
	ctx context.Context,
	in *AuthenticateRequest,
	opts ...grpc.CallOption,
) (*AuthenticateResponse, error) {
	out := new(AuthenticateResponse)
	if err := c.connection.Invoke(ctx, authenticateFullMethod, in, out, opts...); err != nil {
		return nil, err
	}
	return out, nil
}
