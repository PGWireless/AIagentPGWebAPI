package cparam

import (
	"context"
	"encoding/json"
	"testing"

	baseparam "github.com/pinguo-icc/go-base/v2/param"
	"google.golang.org/grpc/metadata"
)

func TestGRPCCommonParams(t *testing.T) {
	t.Parallel()

	ctx := baseparam.Store(context.Background(), &baseparam.CommonParam{
		AppID:   "idphoto",
		DataEnv: "qa",
	})
	ctx = metadata.AppendToOutgoingContext(ctx, "authorization", "Bearer token")

	outgoing := GRPCCommonParams(ctx)
	md, ok := metadata.FromOutgoingContext(outgoing)
	if !ok {
		t.Fatal("outgoing metadata is missing")
	}
	if got := md.Get("authorization"); len(got) != 1 || got[0] != "Bearer token" {
		t.Fatalf("authorization metadata = %v", got)
	}

	values := md.Get(commonParamsMetadataKey)
	if len(values) != 1 {
		t.Fatalf("%s metadata = %v", commonParamsMetadataKey, values)
	}
	var got baseparam.CommonParam
	if err := json.Unmarshal([]byte(values[0]), &got); err != nil {
		t.Fatalf("unmarshal common params: %v", err)
	}
	if got.AppID != "idphoto" || got.DataEnv != "qa" {
		t.Fatalf("common params = %#v", got)
	}
}
