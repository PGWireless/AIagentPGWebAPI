// Package cparam forwards HTTP common parameters to downstream gRPC services.
package cparam

import (
	"context"
	"encoding/json"

	baseparam "github.com/pinguo-icc/go-base/v2/param"
	"google.golang.org/grpc/metadata"
)

const commonParamsMetadataKey = "x-req-cparams"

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
