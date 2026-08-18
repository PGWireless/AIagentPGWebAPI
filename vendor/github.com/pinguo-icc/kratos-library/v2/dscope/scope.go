package dscope

import (
	"context"
	"strings"

	"google.golang.org/grpc/metadata"
)

func GetScopeFromIncomingContext(ctx context.Context) string {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return ""
	}

	return strings.ToLower(strings.Join(md.Get("scope"), ""))
}

func GetScopeFromOutgoingContext(ctx context.Context) string {
	md, ok := metadata.FromOutgoingContext(ctx)
	if !ok {
		return ""
	}

	return strings.ToLower(strings.Join(md.Get("scope"), ""))
}

func NewScopeIncomingContext(ctx context.Context, appID string) context.Context {
	return metadata.NewIncomingContext(ctx,
		metadata.Pairs(
			"scope", appID),
	)
}

func AppendScopeToOutgoingContext(ctx context.Context, scope string) context.Context {
	return metadata.AppendToOutgoingContext(ctx, "scope", strings.ToLower(scope))
}

const (
	MetaDataAppID = "x-req-appid"
	MetaDataEnv   = "x-req-env"
)

func EnvFromOutgoingContext(ctx context.Context) string {
	md, ok := metadata.FromOutgoingContext(ctx)
	if !ok {
		return ""
	}
	// 取最后一个有效的值
	val := ""
	for _, v := range md.Get(MetaDataEnv) {
		if v != "" {
			val = v
		}
	}
	return val
}
func EnvFromIncomingContext(ctx context.Context) string {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return ""
	}
	// 取最后一个有效的值
	val := ""
	for _, v := range md.Get(MetaDataEnv) {
		if v != "" {
			val = v
		}
	}
	return val
}

func AppIDFromOutgoingContext(ctx context.Context) string {
	md, ok := metadata.FromOutgoingContext(ctx)
	if !ok {
		return ""
	}
	// 取最后一个有效的值
	val := ""
	for _, v := range md.Get(MetaDataAppID) {
		if v != "" {
			val = v
		}
	}
	return val
}

func AppIDFromIncomingContext(ctx context.Context) string {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return ""
	}
	// 取最后一个有效的值
	val := ""
	for _, v := range md.Get(MetaDataAppID) {
		if v != "" {
			val = v
		}
	}
	return val
}

// AppendEnvToOutgoing append env info to gRPC outgoing context
func AppendEnvToOutgoing(ctx context.Context, env string) context.Context {
	return metadata.AppendToOutgoingContext(ctx,
		MetaDataEnv, env,
	)
}
func AppendAppIDToOutgoing(ctx context.Context, appID string) context.Context {
	return metadata.AppendToOutgoingContext(ctx,
		MetaDataAppID, appID,
	)
}

func AppendEnvToIncoming(ctx context.Context, env string) context.Context {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return ctx
	}
	md.Append(MetaDataEnv, env)
	return metadata.NewIncomingContext(ctx,
		md,
	)
}
func AppendAppIDToIncoming(ctx context.Context, appID string) context.Context {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return ctx
	}
	md.Append(MetaDataAppID, appID)
	return metadata.NewIncomingContext(ctx,
		md,
	)
}
