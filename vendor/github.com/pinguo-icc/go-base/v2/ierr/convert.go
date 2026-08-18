package ierr

import (
	"context"
	"encoding/json"
	"errors"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func FromError(err error) (*IError, bool) {
	if err == nil {
		return nil, false
	}
	var ie *IError
	if ok := errors.As(err, &ie); !ok {
		return nil, false
	}

	return ie, true
}

func FromGRPCError(err error) (bool, error) {
	if err == nil {
		return false, nil
	}
	se, ok := status.FromError(err)
	if !ok {
		return false, err
	}
	ie := new(IError)
	if umerr := json.Unmarshal([]byte(se.Message()), ie); umerr != nil {
		return false, err
	}

	return true, ie
}

func ToGRPCError(err error) (bool, error) {
	if err == nil {
		return false, nil
	}
	ie, ok := FromError(err)
	if !ok {
		return false, err
	}
	b, merr := json.Marshal(ie)
	if merr != nil {
		return false, err
	}

	return true, status.Error(codes.Code(ie.Code), string(b))
}

// GRPCServerMiddleware 转换为grpc的error
func GRPCServerMiddleware() grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req interface{},
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (resp interface{}, err error) {
		resp, err = handler(ctx, req)
		_, err = ToGRPCError(err)

		return resp, err
	}
}

// GRPCClientMiddleware 从grpc的err转换为自定义err
func GRPCClientMiddleware() grpc.UnaryClientInterceptor {
	return func(
		ctx context.Context,
		method string,
		req, reply interface{},
		cc *grpc.ClientConn,
		invoker grpc.UnaryInvoker,
		opts ...grpc.CallOption,
	) error {
		err := invoker(ctx, method, req, reply, cc, opts...)
		_, err = FromGRPCError(err)

		return err
	}
}
