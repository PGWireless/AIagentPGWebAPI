package server

import (
	"context"
	"testing"

	kerr "github.com/go-kratos/kratos/v2/errors"
	"google.golang.org/grpc/metadata"
)

func TestIAMServiceContextUsesServiceID(t *testing.T) {
	handler := &Handler{IAMServiceID: " smart-photo-studio-bff "}

	ctx, err := handler.IAMServiceContext(context.Background())
	if err != nil {
		t.Fatalf("IAMServiceContext() error = %v", err)
	}
	outgoing, _ := metadata.FromOutgoingContext(ctx)
	if got := outgoing.Get("x-pg-service-id"); len(got) != 1 || got[0] != "smart-photo-studio-bff" {
		t.Fatalf("service ID metadata = %v", got)
	}
	if got := outgoing.Get("authorization"); len(got) != 0 {
		t.Fatalf("unexpected authorization metadata = %v", got)
	}
}

func TestIAMServiceContextRejectsMissingServiceID(t *testing.T) {
	_, err := (&Handler{}).IAMServiceContext(context.Background())
	if !kerr.IsServiceUnavailable(err) {
		t.Fatalf("IAMServiceContext() error = %v", err)
	}
}
