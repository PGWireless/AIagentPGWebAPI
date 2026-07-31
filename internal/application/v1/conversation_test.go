package v1

import (
	"context"
	"testing"
	"time"

	kerr "github.com/go-kratos/kratos/v2/errors"
	conversationapi "github.com/pinguo-icc/kratos-template-bff/api/conversation"
	"github.com/pinguo-icc/kratos-template-bff/internal/infrastructure/server"
	iamapi "github.com/pinguo-icc/smart-photo-studio-iam-svc/api/v1/iam"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type fakeTenantAccessClient struct {
	iamapi.TenantIdentityAccessServiceClient
	resolved         *iamapi.ResolveTenantContextResponse
	authorized       *iamapi.AuthorizeResponse
	resolveRequest   *iamapi.ResolveTenantContextRequest
	authorizeRequest *iamapi.AuthorizeRequest
}

func (f *fakeTenantAccessClient) ResolveTenantContext(
	_ context.Context,
	request *iamapi.ResolveTenantContextRequest,
	_ ...grpc.CallOption,
) (*iamapi.ResolveTenantContextResponse, error) {
	f.resolveRequest = request
	return f.resolved, nil
}

func (f *fakeTenantAccessClient) Authorize(
	_ context.Context,
	request *iamapi.AuthorizeRequest,
	_ ...grpc.CallOption,
) (*iamapi.AuthorizeResponse, error) {
	f.authorizeRequest = request
	return f.authorized, nil
}

type fakeStudioConversationClient struct {
	conversationapi.ConversationServiceClient
	request  *conversationapi.SendMessageRequest
	metadata metadata.MD
	calls    int
}

func (f *fakeStudioConversationClient) SendMessage(
	ctx context.Context,
	request *conversationapi.SendMessageRequest,
	_ ...grpc.CallOption,
) (*conversationapi.SendMessageResponse, error) {
	f.calls++
	f.request = request
	f.metadata, _ = metadata.FromOutgoingContext(ctx)
	return &conversationapi.SendMessageResponse{
		Conversation: &conversationapi.ConversationEntity{Id: "conversation-1"},
		Record:       &conversationapi.ConversationRecordEntity{Id: "record-1"},
	}, nil
}

func TestSendMessagePassesTrustedPermissionEnvelope(t *testing.T) {
	now := time.Now()
	trustedContext := &iamapi.TrustedAccessContext{
		TenantContext: &iamapi.TenantContext{
			TenantId:  "tenant-1",
			RequestId: "request-1",
			IssuedAt:  timestamppb.New(now.Add(-time.Minute)),
			ExpiresAt: timestamppb.New(now.Add(time.Hour)),
		},
		Principal: &iamapi.PrincipalSnapshot{
			PrincipalId:     "principal-1",
			Type:            iamapi.PrincipalTypeUser,
			AuthenticatedAt: timestamppb.New(now.Add(-time.Minute)),
		},
		ActorChain: &iamapi.ActorChain{
			InitiatorPrincipalId: "principal-1",
			EffectivePrincipalId: "principal-1",
		},
		OrganizationScope: &iamapi.OrganizationScope{
			ScopeType: iamapi.ScopeTypeSelf,
			ScopeIds:  []string{"principal-1"},
		},
		Proof: "signed-proof",
	}
	decision := &iamapi.AuthorizationDecision{
		Result: iamapi.AccessEffectAllowed,
		EffectiveScope: &iamapi.OrganizationScope{
			ScopeType: iamapi.ScopeTypeSelf,
			ScopeIds:  []string{"principal-1"},
		},
		ExpiresAt: timestamppb.New(now.Add(time.Minute)),
	}
	iamClient := &fakeTenantAccessClient{
		resolved:   &iamapi.ResolveTenantContextResponse{Context: trustedContext},
		authorized: &iamapi.AuthorizeResponse{Decision: decision},
	}
	studioClient := &fakeStudioConversationClient{}
	app := &Conversation{Handler: &server.Handler{
		IAMTenantAccessClient:    iamClient,
		StudioConversationClient: studioClient,
		IAMServiceToken:          "workload-token",
	}}
	request := &SendMessageRequest{
		Content: &conversationapi.ConversationRecordContentEntity{
			ContentType: "text",
			Text:        "你好",
		},
		IdempotencyKey: "message-1",
		Permission: &SendMessagePermission{
			ActorChain: &iamapi.ActorChain{
				InitiatorPrincipalId: "principal-1",
				EffectivePrincipalId: "principal-1",
			},
			TenantSelection: &iamapi.TenantSelection{TenantId: "tenant-1"},
			RequestedScope: &iamapi.OrganizationScope{
				ScopeType: iamapi.ScopeTypeSelf,
				ScopeIds:  []string{"principal-1"},
			},
		},
	}

	response, err := app.sendMessage(
		context.Background(),
		request,
		"user-access-token",
		"request-1",
		"trace-1",
	)

	require.NoError(t, err)
	assert.Equal(t, "conversation-1", response.GetConversation().GetId())
	assert.Equal(t, "user-access-token", iamClient.resolveRequest.GetAccessToken())
	assert.Equal(t, "request-1", iamClient.resolveRequest.GetRequestId())
	assert.Equal(t, conversationRecordsResource, iamClient.authorizeRequest.GetRequest().GetResource())
	assert.Equal(t, sendConversationAction, iamClient.authorizeRequest.GetRequest().GetAction())
	require.Equal(t, 1, studioClient.calls)

	requestValues := studioClient.metadata.Get(authorizationRequestMetadataKey)
	decisionValues := studioClient.metadata.Get(authorizationDecisionMetadataKey)
	require.Len(t, requestValues, 1)
	require.Len(t, decisionValues, 1)
	forwardedRequest := new(iamapi.AuthorizeRequest)
	require.NoError(t, proto.Unmarshal([]byte(requestValues[0]), forwardedRequest))
	assert.True(t, proto.Equal(trustedContext, forwardedRequest.GetContext()))
	assert.Equal(t, conversationRecordsResource, forwardedRequest.GetRequest().GetResource())
	forwardedDecision := new(iamapi.AuthorizationDecision)
	require.NoError(t, proto.Unmarshal([]byte(decisionValues[0]), forwardedDecision))
	assert.True(t, proto.Equal(decision, forwardedDecision))
}

func TestSendMessageRejectsDeniedGatewayDecision(t *testing.T) {
	iamClient := &fakeTenantAccessClient{
		resolved: &iamapi.ResolveTenantContextResponse{
			Context: &iamapi.TrustedAccessContext{Proof: "signed-proof"},
		},
		authorized: &iamapi.AuthorizeResponse{
			Decision: &iamapi.AuthorizationDecision{
				Result:    iamapi.AccessEffectDenied,
				ExpiresAt: timestamppb.New(time.Now().Add(time.Minute)),
			},
		},
	}
	studioClient := &fakeStudioConversationClient{}
	app := &Conversation{Handler: &server.Handler{
		IAMTenantAccessClient:    iamClient,
		StudioConversationClient: studioClient,
		IAMServiceToken:          "workload-token",
	}}

	_, err := app.sendMessage(
		context.Background(),
		&SendMessageRequest{
			Content:        &conversationapi.ConversationRecordContentEntity{Text: "你好"},
			IdempotencyKey: "message-1",
			Permission: &SendMessagePermission{
				ActorChain: &iamapi.ActorChain{
					InitiatorPrincipalId: "principal-1",
					EffectivePrincipalId: "principal-1",
				},
				TenantSelection: &iamapi.TenantSelection{TenantId: "tenant-1"},
				RequestedScope: &iamapi.OrganizationScope{
					ScopeType: iamapi.ScopeTypeSelf,
					ScopeIds:  []string{"principal-1"},
				},
			},
		},
		"user-access-token",
		"request-1",
		"",
	)

	assert.True(t, kerr.IsForbidden(err))
	assert.Zero(t, studioClient.calls)
}

func TestBearerToken(t *testing.T) {
	token, err := bearerToken("Bearer user-token")
	require.NoError(t, err)
	assert.Equal(t, "user-token", token)

	_, err = bearerToken("user-token")
	assert.True(t, kerr.IsUnauthorized(err))
}
