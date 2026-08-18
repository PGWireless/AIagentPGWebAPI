package ierr

import (
	"context"

	"github.com/go-kratos/kratos/v2/middleware"
	"github.com/pinguo-icc/go-base/v2/ierr"
)

// GRPCServerMiddleware ierr.IError to status.Status
func GRPCServerMiddleware() middleware.Middleware {
	return func(handler middleware.Handler) middleware.Handler {
		return func(ctx context.Context, req interface{}) (reply interface{}, err error) {
			reply, err = handler(ctx, req)
			_, err = ierr.ToGRPCError(err)

			return reply, err
		}
	}
}

// GRPCClientMiddleware status.Status to ierr.IError
func GRPCClientMiddleware() middleware.Middleware {
	return func(handler middleware.Handler) middleware.Handler {
		return func(ctx context.Context, req interface{}) (reply interface{}, err error) {
			reply, err = handler(ctx, req)
			_, err = ierr.FromGRPCError(err)

			return reply, err
		}
	}
}
