package v1

import (
	"context"
	"testing"
	"time"

	kerr "github.com/go-kratos/kratos/v2/errors"
	"github.com/pinguo-icc/kratos-template-bff/internal/infrastructure/server"
	iamapi "github.com/pinguo-icc/smart-photo-studio-iam-svc/api/v1/iam"
	conversationapi "github.com/pinguo-icc/smart-photo-studio-svc/api/conversation"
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
	metadata         metadata.MD
}

func (f *fakeTenantAccessClient) ResolveTenantContext(
	ctx context.Context,
	request *iamapi.ResolveTenantContextRequest,
	_ ...grpc.CallOption,
) (*iamapi.ResolveTenantContextResponse, error) {
	f.resolveRequest = request
	f.metadata, _ = metadata.FromOutgoingContext(ctx)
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
	request               *conversationapi.SendMessageRequest
	getRequest            *conversationapi.GetConversationRequest
	listRequest           *conversationapi.ListConversationsRequest
	listRecordsRequest    *conversationapi.ListConversationRecordsRequest
	uploadRequest         *conversationapi.GetUploadCredentialRequest
	metadata              metadata.MD
	calls                 int
	getCalls              int
	listCalls             int
	listConversationCalls int
	uploadCalls           int
}

func (f *fakeStudioConversationClient) GetConversation(
	ctx context.Context,
	request *conversationapi.GetConversationRequest,
	_ ...grpc.CallOption,
) (*conversationapi.GetConversationResponse, error) {
	f.getCalls++
	f.getRequest = request
	f.metadata, _ = metadata.FromOutgoingContext(ctx)
	return &conversationapi.GetConversationResponse{
		Conversation: &conversationapi.ConversationEntity{Id: "conversation-1"},
	}, nil
}

func (f *fakeStudioConversationClient) ListConversations(
	ctx context.Context,
	request *conversationapi.ListConversationsRequest,
	_ ...grpc.CallOption,
) (*conversationapi.ListConversationsResponse, error) {
	f.listCalls++
	f.listRequest = request
	f.metadata, _ = metadata.FromOutgoingContext(ctx)
	return &conversationapi.ListConversationsResponse{
		Items: []*conversationapi.ConversationEntity{{Id: "conversation-1"}},
	}, nil
}

func (f *fakeStudioConversationClient) ListConversationRecords(
	ctx context.Context,
	request *conversationapi.ListConversationRecordsRequest,
	_ ...grpc.CallOption,
) (*conversationapi.ListConversationRecordsResponse, error) {
	f.listConversationCalls++
	f.listRecordsRequest = request
	f.metadata, _ = metadata.FromOutgoingContext(ctx)
	return &conversationapi.ListConversationRecordsResponse{
		Items: []*conversationapi.ConversationRecordEntity{{Id: "record-1"}},
	}, nil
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

func (f *fakeStudioConversationClient) GetUploadCredential(
	ctx context.Context,
	request *conversationapi.GetUploadCredentialRequest,
	_ ...grpc.CallOption,
) (*conversationapi.GetUploadCredentialResponse, error) {
	f.uploadCalls++
	f.uploadRequest = request
	f.metadata, _ = metadata.FromOutgoingContext(ctx)
	return &conversationapi.GetUploadCredentialResponse{
		Uri: "uploads/example.jpg",
		Credential: &conversationapi.GetUploadCredentialResponse_PostForm{
			PostForm: &conversationapi.PostFormCredential{
				UploadToken: "upload-token",
				UpHost:      "https://oss.example.com",
				ExpireAt:    1700000000,
			},
		},
	}, nil
}

func TestListConversationsCallsStudioServiceWithListPermission(t *testing.T) {
	app, iamClient, studioClient := authorizedConversation(t)

	response, err := app.listConversations(
		context.Background(),
		&ListConversationsRequest{
			Page:     2,
			PageSize: 30,
			Status:   conversationapi.ConversationStatusArchived,
			AgentID:  " agent-1 ",
		},
		conversationRequestMetadata{
			iamAccessToken:  "user-access-token",
			actorChain:      validActorChain(),
			tenantSelection: validTenantSelection(),
			requestID:       "request-1",
			traceID:         "trace-1",
		},
	)

	require.NoError(t, err)
	assert.Equal(t, "conversation-1", response.GetItems()[0].GetId())
	require.Equal(t, 1, studioClient.listCalls)
	assert.Equal(t, int32(2), studioClient.listRequest.GetPage())
	assert.Equal(t, int32(30), studioClient.listRequest.GetPageSize())
	assert.Equal(t, conversationapi.ConversationStatusArchived, studioClient.listRequest.GetStatus())
	assert.Equal(t, "agent-1", studioClient.listRequest.GetAgentId())
	assert.Equal(t, conversationsResource, iamClient.authorizeRequest.GetRequest().GetResource())
	assert.Equal(t, listConversationAction, iamClient.authorizeRequest.GetRequest().GetAction())
	assertAuthorizationMetadata(t, studioClient.metadata, conversationsResource, listConversationAction)
}

func TestGetConversationCallsStudioServiceWithGetPermission(t *testing.T) {
	app, iamClient, studioClient := authorizedConversation(t)

	response, err := app.getConversation(
		context.Background(),
		&GetConversationRequest{ConversationID: " 507f1f77bcf86cd799439011 "},
		conversationRequestMetadata{
			iamAccessToken:  "user-access-token",
			actorChain:      validActorChain(),
			tenantSelection: validTenantSelection(),
			requestID:       "request-1",
			traceID:         "trace-1",
		},
	)

	require.NoError(t, err)
	assert.Equal(t, "conversation-1", response.GetConversation().GetId())
	require.Equal(t, 1, studioClient.getCalls)
	assert.Equal(t, "507f1f77bcf86cd799439011", studioClient.getRequest.GetConversationId())
	assert.Equal(t, conversationsResource, iamClient.authorizeRequest.GetRequest().GetResource())
	assert.Equal(t, getConversationAction, iamClient.authorizeRequest.GetRequest().GetAction())
	assertAuthorizationMetadata(t, studioClient.metadata, conversationsResource, getConversationAction)
}

func TestGetConversationRequestValidation(t *testing.T) {
	tests := []struct {
		name string
		req  *GetConversationRequest
	}{
		{name: "request is required"},
		{name: "conversation id is required", req: &GetConversationRequest{}},
		{name: "conversation id is invalid", req: &GetConversationRequest{ConversationID: "invalid"}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assert.True(t, kerr.IsBadRequest(validateGetConversationRequest(test.req)))
		})
	}
}

func TestListConversationRecordsCallsStudioServiceWithListPermission(t *testing.T) {
	app, iamClient, studioClient := authorizedConversation(t)

	response, err := app.listConversationRecords(
		context.Background(),
		&ListConversationRecordsRequest{
			ConversationID: "507f1f77bcf86cd799439011",
			BeforeSequence: 100,
			Limit:          25,
		},
		conversationRequestMetadata{
			iamAccessToken:  "user-access-token",
			actorChain:      validActorChain(),
			tenantSelection: validTenantSelection(),
			requestID:       "request-1",
			traceID:         "trace-1",
		},
	)

	require.NoError(t, err)
	assert.Equal(t, "record-1", response.GetItems()[0].GetId())
	require.Equal(t, 1, studioClient.listConversationCalls)
	assert.Equal(t, "507f1f77bcf86cd799439011", studioClient.listRecordsRequest.GetConversationId())
	assert.Equal(t, int64(100), studioClient.listRecordsRequest.GetBeforeSequence())
	assert.Equal(t, int32(25), studioClient.listRecordsRequest.GetLimit())
	assert.Equal(t, conversationRecordsResource, iamClient.authorizeRequest.GetRequest().GetResource())
	assert.Equal(t, listConversationAction, iamClient.authorizeRequest.GetRequest().GetAction())
	assertAuthorizationMetadata(
		t,
		studioClient.metadata,
		conversationRecordsResource,
		listConversationAction,
	)
}

func TestConversationListRequestValidation(t *testing.T) {
	tests := []struct {
		name string
		err  error
	}{
		{
			name: "invalid status",
			err: validateListConversationsRequest(&ListConversationsRequest{
				Status:  "deleted",
				AgentID: "agent-1",
			}),
		},
		{
			name: "page size exceeds limit",
			err: validateListConversationsRequest(&ListConversationsRequest{
				PageSize: 101,
				AgentID:  "agent-1",
			}),
		},
		{
			name: "agent id is required for conversation list",
			err:  validateListConversationsRequest(&ListConversationsRequest{}),
		},
		{
			name: "invalid conversation id",
			err: validateListConversationRecordsRequest(&ListConversationRecordsRequest{
				ConversationID: "invalid",
			}),
		},
		{
			name: "negative cursor",
			err: validateListConversationRecordsRequest(&ListConversationRecordsRequest{
				ConversationID: "507f1f77bcf86cd799439011",
				BeforeSequence: -1,
			}),
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assert.True(t, kerr.IsBadRequest(test.err))
		})
	}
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
		IAMServiceID:             "smart-photo-studio-bff",
	}}
	request := &SendMessageRequest{
		ConversationID: " 507f1f77bcf86cd799439011 ",
		Content: &conversationapi.ConversationRecordContentEntity{
			ContentType: "text",
			Text:        "你好",
		},
		IdempotencyKey: "message-1",
		AgentID:        " agent-1 ",
	}

	response, err := app.sendMessage(
		context.Background(),
		request,
		conversationRequestMetadata{
			iamAccessToken:  "user-access-token",
			actorChain:      validActorChain(),
			tenantSelection: validTenantSelection(),
			requestID:       "request-1",
			traceID:         "trace-1",
		},
	)

	require.NoError(t, err)
	assert.Equal(t, "conversation-1", response.GetConversation().GetId())
	assert.Equal(t, "user-access-token", iamClient.resolveRequest.GetAccessToken())
	assert.Equal(t, "request-1", iamClient.resolveRequest.GetRequestId())
	assert.Equal(t, []string{"smart-photo-studio-bff"}, iamClient.metadata.Get("x-pg-service-id"))
	assert.Empty(t, iamClient.metadata.Get("authorization"))
	assert.Equal(t, conversationRecordsResource, iamClient.authorizeRequest.GetRequest().GetResource())
	assert.Equal(t, sendConversationAction, iamClient.authorizeRequest.GetRequest().GetAction())
	require.Equal(t, 1, studioClient.calls)
	assert.Equal(t, "agent-1", studioClient.request.GetAgentId())
	assert.Equal(t, "507f1f77bcf86cd799439011", studioClient.request.GetConversationId())

	requestValues := studioClient.metadata.Get(authorizationRequestMetadataKey)
	decisionValues := studioClient.metadata.Get(authorizationDecisionMetadataKey)
	assert.Equal(t, []string{"Bearer user-access-token"}, studioClient.metadata.Get("authorization"))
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
		IAMServiceID:             "smart-photo-studio-bff",
	}}

	_, err := app.sendMessage(
		context.Background(),
		&SendMessageRequest{
			Content:        &conversationapi.ConversationRecordContentEntity{Text: "你好"},
			IdempotencyKey: "message-1",
			AgentID:        "agent-1",
		},
		conversationRequestMetadata{
			iamAccessToken:  "user-access-token",
			actorChain:      validActorChain(),
			tenantSelection: validTenantSelection(),
			requestID:       "request-1",
		},
	)

	assert.True(t, kerr.IsForbidden(err))
	assert.Zero(t, studioClient.calls)
}

func TestSendMessageRequiresAgentID(t *testing.T) {
	err := validateSendMessageRequest(&SendMessageRequest{
		Content:        &conversationapi.ConversationRecordContentEntity{Text: "你好"},
		IdempotencyKey: "message-1",
	})

	assert.True(t, kerr.IsBadRequest(err))
}

func TestSendMessageRejectsInvalidConversationID(t *testing.T) {
	err := validateSendMessageRequest(&SendMessageRequest{
		ConversationID: "invalid",
		Content:        &conversationapi.ConversationRecordContentEntity{Text: "你好"},
		IdempotencyKey: "message-1",
		AgentID:        "agent-1",
	})

	assert.True(t, kerr.IsBadRequest(err))
}

func TestBearerToken(t *testing.T) {
	token, err := bearerToken("Bearer user-token")
	require.NoError(t, err)
	assert.Equal(t, "user-token", token)

	_, err = bearerToken("user-token")
	assert.True(t, kerr.IsUnauthorized(err))
}

func TestGetUploadCredentialAuthorizesAndForwards(t *testing.T) {
	app, iamClient, studioClient := authorizedConversation(t)

	response, err := app.getUploadCredential(
		context.Background(),
		&GetUploadCredentialRequest{
			UploadType:     " conversation-image ",
			CredentialType: conversationapi.UploadCredentialType_UPLOAD_CREDENTIAL_TYPE_POST_FORM,
			FileName:       " example.jpg ",
			Etag:           " etag-1 ",
			FileSize:       1024,
			ContentType:    " image/jpeg ",
		},
		conversationRequestMetadata{
			iamAccessToken:  "user-access-token",
			actorChain:      validActorChain(),
			tenantSelection: validTenantSelection(),
			requestID:       "request-1",
			traceID:         "trace-1",
		},
	)

	require.NoError(t, err)
	assert.Equal(t, "uploads/example.jpg", response.GetUri())
	assert.Equal(t, "upload-token", response.GetPostForm().GetUploadToken())
	require.Equal(t, 1, studioClient.uploadCalls)
	assert.Equal(t, "conversation-image", studioClient.uploadRequest.GetUploadType())
	assert.Equal(
		t,
		conversationapi.UploadCredentialType_UPLOAD_CREDENTIAL_TYPE_POST_FORM,
		studioClient.uploadRequest.GetCredentialType(),
	)
	assert.Equal(t, "example.jpg", studioClient.uploadRequest.GetFileName())
	assert.Equal(t, "etag-1", studioClient.uploadRequest.GetEtag())
	assert.Equal(t, int64(1024), studioClient.uploadRequest.GetFileSize())
	assert.Equal(t, "image/jpeg", studioClient.uploadRequest.GetContentType())
	// 验证 IAM 授权检查被调用，且 resource/action 正确
	require.NotNil(t, iamClient.authorizeRequest)
	assert.Equal(t, "uploadCredentials", iamClient.authorizeRequest.GetRequest().GetResource())
	assert.Equal(t, "get", iamClient.authorizeRequest.GetRequest().GetAction())
	// 验证授权信封已注入下游 metadata
	assert.NotEmpty(t, studioClient.metadata.Get("x-pg-authorization-request-bin"))
	assert.NotEmpty(t, studioClient.metadata.Get("x-pg-authorization-decision-bin"))
}

func TestGetUploadCredentialDeniedByIAM(t *testing.T) {
	app, iamClient, studioClient := authorizedConversation(t)
	iamClient.authorized.Decision.Result = iamapi.AccessEffectDenied

	_, err := app.getUploadCredential(
		context.Background(),
		&GetUploadCredentialRequest{
			UploadType:     "conversation-image",
			CredentialType: conversationapi.UploadCredentialType_UPLOAD_CREDENTIAL_TYPE_POST_FORM,
			Etag:           "etag-1",
		},
		conversationRequestMetadata{
			iamAccessToken:  "user-access-token",
			actorChain:      validActorChain(),
			tenantSelection: validTenantSelection(),
			requestID:       "request-1",
		},
	)

	assert.True(t, kerr.IsForbidden(err))
	assert.Zero(t, studioClient.uploadCalls)
}

func TestGetUploadCredentialRequestValidation(t *testing.T) {
	tests := []struct {
		name string
		req  *GetUploadCredentialRequest
	}{
		{name: "request is required"},
		{name: "upload type is required", req: &GetUploadCredentialRequest{
			CredentialType: conversationapi.UploadCredentialType_UPLOAD_CREDENTIAL_TYPE_POST_FORM,
		}},
		{name: "etag is required", req: &GetUploadCredentialRequest{
			UploadType:     "conversation-image",
			CredentialType: conversationapi.UploadCredentialType_UPLOAD_CREDENTIAL_TYPE_POST_FORM,
		}},
		{name: "credential type is invalid", req: &GetUploadCredentialRequest{
			UploadType: "conversation-image",
			Etag:       "etag-1",
		}},
		{name: "file size is negative", req: &GetUploadCredentialRequest{
			UploadType:     "conversation-image",
			CredentialType: conversationapi.UploadCredentialType_UPLOAD_CREDENTIAL_TYPE_STS,
			Etag:           "etag-1",
			FileSize:       -1,
		}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assert.True(t, kerr.IsBadRequest(validateGetUploadCredentialRequest(test.req)))
		})
	}
}

func authorizedConversation(
	t *testing.T,
) (*Conversation, *fakeTenantAccessClient, *fakeStudioConversationClient) {
	t.Helper()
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
		ActorChain: validActorChain(),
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
		IAMServiceID:             "smart-photo-studio-bff",
	}}
	return app, iamClient, studioClient
}

func validActorChain() *iamapi.ActorChain {
	return &iamapi.ActorChain{
		InitiatorPrincipalId: "principal-1",
		EffectivePrincipalId: "principal-1",
	}
}

func validTenantSelection() *iamapi.TenantSelection {
	return &iamapi.TenantSelection{
		TenantId: "tenant-1",
		Source:   "session",
		ProofRef: "tenant-proof",
	}
}

func assertAuthorizationMetadata(
	t *testing.T,
	outgoingMetadata metadata.MD,
	resource string,
	action string,
) {
	t.Helper()
	requestValues := outgoingMetadata.Get(authorizationRequestMetadataKey)
	decisionValues := outgoingMetadata.Get(authorizationDecisionMetadataKey)
	require.Len(t, requestValues, 1)
	require.Len(t, decisionValues, 1)

	forwardedRequest := new(iamapi.AuthorizeRequest)
	require.NoError(t, proto.Unmarshal([]byte(requestValues[0]), forwardedRequest))
	assert.Equal(t, resource, forwardedRequest.GetRequest().GetResource())
	assert.Equal(t, action, forwardedRequest.GetRequest().GetAction())

	forwardedDecision := new(iamapi.AuthorizationDecision)
	require.NoError(t, proto.Unmarshal([]byte(decisionValues[0]), forwardedDecision))
	assert.Equal(t, iamapi.AccessEffectAllowed, forwardedDecision.GetResult())
}
