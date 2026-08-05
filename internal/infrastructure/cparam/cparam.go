// Package cparam forwards HTTP common parameters to downstream gRPC services.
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

const commonParamsMetadataKey = "x-req-cparams"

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

// GRPCCommonParams adds the request common parameters to outgoing gRPC metadata.
func GRPCCommonParams(ctx context.Context) context.Context {
	cp := baseparam.FromContext(ctx)
	if cp == nil {
		cp = &baseparam.CommonParam{}
	}

	encoded, err := json.Marshal(cp)
	if err != nil {
		encoded = []byte("{}")
	}

	md, _ := metadata.FromOutgoingContext(ctx)
	md = md.Copy()
	md.Set(commonParamsMetadataKey, string(encoded))
	return metadata.NewOutgoingContext(ctx, md)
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
