package cparam

import (
	"context"
	"encoding/json"

	"github.com/pinguo-icc/go-base/v2/ierr"
	baseparam "github.com/pinguo-icc/go-base/v2/param"
	"github.com/pinguo-icc/operational-basic-svc/pkg/previewparam"
	"google.golang.org/grpc/metadata"

	"github.com/pinguo-icc/kratos-template-bff/internal/infrastructure/conf"
)

type Params = baseparam.CommonParam

// GetPrefetch 获取预取数据时间 这里可能会mock
func GetPrefetch(cp *Params) int32 {
	var v int32 = 72

	customParam := previewparam.CustomParamFromJson(cp.MockCustomParam)
	if customParam != nil && customParam.Prefetch > 0 {
		v = customParam.Prefetch
	}

	return v
}

// GRPCCommonParams grpc传输请求公共参数
func GRPCCommonParams(ctx context.Context) context.Context {
	cp := baseparam.FromContext(ctx)
	md, ok := metadata.FromOutgoingContext(ctx)
	if ok {
		md.Delete("x-req-cparams")
	}

	if cp.DataEnv == "" {
		cp.DataEnv = conf.AppEnv
	}

	pb, err := json.Marshal(cp)
	if err == nil {
		nctx := metadata.NewOutgoingContext(ctx, md)

		return metadata.AppendToOutgoingContext(nctx, "x-req-cparams", string(pb))
	}

	return metadata.AppendToOutgoingContext(ctx, "x-req-cparams", "{}")
}

func FromContext(ctx context.Context) *Params {
	cp := baseparam.FromContext(ctx)
	if cp == nil {
		return nil
	}

	return cp
}

// ValidateCommonParams 验证公共参数，本项目所有接口是不会走签名验证的，需要判断一些必要参数
func ValidateCommonParams(cp *Params, cfg *conf.SupportScopeEnvs) error {
	if cp == nil {
		return ierr.InvalidArgument("parse common params failed", "解析公共请求参数发生错误")
	}

	return nil
}
