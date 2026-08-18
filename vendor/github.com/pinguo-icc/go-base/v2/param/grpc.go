package param

import (
	"context"
	"encoding/base64"

	"google.golang.org/grpc/metadata"
)

// AppendRequestToGrpcMetadata append request to grpc metadata
// 注意key value 的ASCII 码是否能打印，例如中文不支持
func AppendRequestToGrpcMetadata(ctx context.Context, mData map[string]string) context.Context {
	md, ok := metadata.FromOutgoingContext(ctx)
	if !ok {
		md = metadata.New(nil)
	}
	for mDataKey, mDataVal := range mData {
		md.Set(mDataKey, mDataVal)
	}
	return metadata.NewOutgoingContext(ctx, md)
}

// GetRequestFromGrpcMetadata get request from grpc metadata
func GetRequestFromGrpcMetadata(ctx context.Context, key string) (string, bool) {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return "", false
	}
	val := md.Get(key)
	if len(val) == 0 {
		return "", false
	}
	return val[0], true
}

// IsBackendRequest 是否为后端请求
func IsBackendRequest(ctx context.Context) bool {
	source, ok := GetRequestFromGrpcMetadata(ctx, RequestKeyEnums.Backend)
	if !ok {
		return false
	}
	return source == RequestValueEnums.Backend
}

// GetBackendScopeFromGrpcMetadata 获取scope
func GetBackendScopeFromGrpcMetadata(ctx context.Context) string {
	v, _ := GetRequestFromGrpcMetadata(ctx, RequestKeyEnums.Scope)

	return v
}

// GetBackendUserFromGrpcMetadata 获取用户
func GetBackendUserFromGrpcMetadata(ctx context.Context) (uName, uEmail string) {
	uNameStr, _ := GetRequestFromGrpcMetadata(ctx, RequestKeyEnums.UserName)
	if uNameStr == "" {
		return "", ""
	}

	uNameByte, err := base64.StdEncoding.DecodeString(uNameStr)
	if err == nil {
		uName = string(uNameByte)
	}

	uEmail, _ = GetRequestFromGrpcMetadata(ctx, RequestKeyEnums.UserEmail)

	return uName, uEmail
}
