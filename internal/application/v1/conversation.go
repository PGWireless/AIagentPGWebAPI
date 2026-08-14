package v1

import (
	"context"
	"encoding/hex"
	"strings"
	"time"
	"unicode/utf8"

	kerr "github.com/go-kratos/kratos/v2/errors"
	khttp "github.com/go-kratos/kratos/v2/transport/http"
	"github.com/google/uuid"
	iamapi "github.com/pinguo-icc/smart-photo-studio-iam-svc/api/v1/iam"
	conversationapi "github.com/pinguo-icc/smart-photo-studio-svc/api/conversation"
	"go.opentelemetry.io/otel/trace"
	"google.golang.org/grpc/metadata"
	"google.golang.org/protobuf/proto"

	"github.com/pinguo-icc/kratos-template-bff/internal/infrastructure/server"
)

const (
	conversationsResource       = "conversations"
	conversationRecordsResource = "conversationRecords"
	uploadCredentialsResource   = "uploadCredentials"
	getConversationAction       = "get"
	listConversationAction      = "list"
	sendConversationAction      = "send"
	getUploadCredentialAction   = "get"
	maxAgentIDRunes             = 128

	authorizationRequestMetadataKey  = "x-pg-authorization-request-bin"
	authorizationDecisionMetadataKey = "x-pg-authorization-decision-bin"
)

// Conversation 处理智能影楼会话相关请求。
type Conversation struct {
	*server.Handler
}

// Routes 注册会话相关路由。
func (c *Conversation) Routes(r *khttp.Router) {
	conversations := r.Group("/conversations")
	conversations.GET("/{conversationId}", server.HandlerWithInput(c.GetConversation))
	conversations.POST("/list", server.HandlerWithInput(c.ListConversations))
	conversations.POST("/messages/history", server.HandlerWithInput(c.ListConversationRecords))
	conversations.POST("/messages/send", server.HandlerWithInput(c.SendMessage))
	conversations.POST("/upload-credential", server.HandlerWithInput(c.GetUploadCredential))
}

// GetConversationRequest 是 BFF 的会话详情查询请求。
type GetConversationRequest struct {
	ConversationID string `json:"conversationId"`
}

// ListConversationsRequest 是 BFF 的会话列表查询请求。
type ListConversationsRequest struct {
	Page     int32  `json:"page"`
	PageSize int32  `json:"pageSize"`
	Status   string `json:"status"`
	AgentID  string `json:"agentId"`
}

// ListConversationRecordsRequest 是 BFF 的会话历史消息查询请求。
type ListConversationRecordsRequest struct {
	ConversationID string `json:"conversationId"`
	BeforeSequence int64  `json:"beforeSequence"`
	Limit          int32  `json:"limit"`
}

// SendMessageRequest 是 BFF 的发送消息请求，身份和权限从 Authorization 恢复。
type SendMessageRequest struct {
	ConversationID string                                           `json:"conversationId"`
	Content        *conversationapi.ConversationRecordContentEntity `json:"content"`
	IdempotencyKey string                                           `json:"idempotencyKey"`
	AgentID        string                                           `json:"agentId"`
}

// GetUploadCredentialRequest 是 BFF 的获取 OSS 上传凭证请求。
type GetUploadCredentialRequest struct {
	UploadType     string                               `json:"uploadType"`
	CredentialType conversationapi.UploadCredentialType `json:"credentialType"`
	FileName       string                               `json:"fileName"`
	Etag           string                               `json:"etag"`
	FileSize       int64                                `json:"fileSize"`
	ContentType    string                               `json:"contentType"`
}

type conversationRequestMetadata struct {
	iamAccessToken  string
	actorChain      *iamapi.ActorChain
	tenantSelection *iamapi.TenantSelection
	requestID       string
	traceID         string
}

type studioAuthorization struct {
	request       conversationRequestMetadata
	resource      string
	action        string
	deniedMessage string
}

// GetConversation 完成 IAM 上下文解析、网关预鉴权，再查询会话详情。
func (c *Conversation) GetConversation(
	ctx Context,
	req *GetConversationRequest,
) (any, error) {
	requestMetadata, err := extractConversationRequestMetadata(ctx)
	if err != nil {
		return nil, err
	}
	return c.getConversation(ctx, req, requestMetadata)
}

func (c *Conversation) getConversation(
	ctx context.Context,
	req *GetConversationRequest,
	requestMetadata conversationRequestMetadata,
) (*conversationapi.GetConversationResponse, error) {
	if err := validateGetConversationRequest(req); err != nil {
		return nil, err
	}
	studioContext, err := c.authorizedStudioContext(
		ctx,
		studioAuthorization{
			request:       requestMetadata,
			resource:      conversationsResource,
			action:        getConversationAction,
			deniedMessage: "无权查询会话详情",
		},
	)
	if err != nil {
		return nil, err
	}
	return c.StudioConversationClient.GetConversation(
		studioContext,
		&conversationapi.GetConversationRequest{
			ConversationId: strings.TrimSpace(req.ConversationID),
		},
	)
}

// ListConversations 完成 IAM 上下文解析、网关预鉴权，再查询会话列表。
func (c *Conversation) ListConversations(
	ctx Context,
	req *ListConversationsRequest,
) (any, error) {
	requestMetadata, err := extractConversationRequestMetadata(ctx)
	if err != nil {
		return nil, err
	}
	return c.listConversations(ctx, req, requestMetadata)
}

func (c *Conversation) listConversations(
	ctx context.Context,
	req *ListConversationsRequest,
	requestMetadata conversationRequestMetadata,
) (*conversationapi.ListConversationsResponse, error) {
	if err := validateListConversationsRequest(req); err != nil {
		return nil, err
	}
	studioContext, err := c.authorizedStudioContext(
		ctx,
		studioAuthorization{
			request:       requestMetadata,
			resource:      conversationsResource,
			action:        listConversationAction,
			deniedMessage: "无权查询会话列表",
		},
	)
	if err != nil {
		return nil, err
	}
	return c.StudioConversationClient.ListConversations(
		studioContext,
		&conversationapi.ListConversationsRequest{
			Page:     req.Page,
			PageSize: req.PageSize,
			Status:   req.Status,
			AgentId:  strings.TrimSpace(req.AgentID),
		},
	)
}

// ListConversationRecords 完成 IAM 上下文解析、网关预鉴权，再查询历史消息。
func (c *Conversation) ListConversationRecords(
	ctx Context,
	req *ListConversationRecordsRequest,
) (any, error) {
	requestMetadata, err := extractConversationRequestMetadata(ctx)
	if err != nil {
		return nil, err
	}
	return c.listConversationRecords(ctx, req, requestMetadata)
}

func (c *Conversation) listConversationRecords(
	ctx context.Context,
	req *ListConversationRecordsRequest,
	requestMetadata conversationRequestMetadata,
) (*conversationapi.ListConversationRecordsResponse, error) {
	if err := validateListConversationRecordsRequest(req); err != nil {
		return nil, err
	}
	studioContext, err := c.authorizedStudioContext(
		ctx,
		studioAuthorization{
			request:       requestMetadata,
			resource:      conversationRecordsResource,
			action:        listConversationAction,
			deniedMessage: "无权查询会话历史消息",
		},
	)
	if err != nil {
		return nil, err
	}
	return c.StudioConversationClient.ListConversationRecords(
		studioContext,
		&conversationapi.ListConversationRecordsRequest{
			ConversationId: strings.TrimSpace(req.ConversationID),
			BeforeSequence: req.BeforeSequence,
			Limit:          req.Limit,
		},
	)
}

// SendMessage 完成 IAM 上下文解析、网关预鉴权，再调用资源服务。
func (c *Conversation) SendMessage(
	ctx Context,
	req *SendMessageRequest,
) (any, error) {
	requestMetadata, err := extractConversationRequestMetadata(ctx)
	if err != nil {
		return nil, err
	}
	return c.sendMessage(ctx, req, requestMetadata)
}

func (c *Conversation) sendMessage(
	ctx context.Context,
	req *SendMessageRequest,
	requestMetadata conversationRequestMetadata,
) (*conversationapi.SendMessageResponse, error) {
	if err := validateSendMessageRequest(req); err != nil {
		return nil, err
	}
	studioContext, err := c.authorizedStudioContext(
		ctx,
		studioAuthorization{
			request:       requestMetadata,
			resource:      conversationRecordsResource,
			action:        sendConversationAction,
			deniedMessage: "无权发送会话消息",
		},
	)
	if err != nil {
		return nil, err
	}
	studioContext = metadata.AppendToOutgoingContext(
		studioContext,
		"authorization",
		"Bearer "+strings.TrimSpace(requestMetadata.iamAccessToken),
	)
	return c.StudioConversationClient.SendMessage(
		studioContext,
		&conversationapi.SendMessageRequest{
			ConversationId: strings.TrimSpace(req.ConversationID),
			Content:        req.Content,
			IdempotencyKey: req.IdempotencyKey,
			AgentId:        strings.TrimSpace(req.AgentID),
		},
	)
}

// GetUploadCredential 完成 IAM 上下文解析、网关预鉴权，再获取 OSS 上传凭证。
func (c *Conversation) GetUploadCredential(
	ctx Context,
	req *GetUploadCredentialRequest,
) (any, error) {
	requestMetadata, err := extractConversationRequestMetadata(ctx)
	if err != nil {
		return nil, err
	}
	return c.getUploadCredential(ctx, req, requestMetadata)
}

func (c *Conversation) getUploadCredential(
	ctx context.Context,
	req *GetUploadCredentialRequest,
	requestMetadata conversationRequestMetadata,
) (*conversationapi.GetUploadCredentialResponse, error) {
	if err := validateGetUploadCredentialRequest(req); err != nil {
		return nil, err
	}
	studioContext, err := c.authorizedStudioContext(
		ctx,
		studioAuthorization{
			request:       requestMetadata,
			resource:      uploadCredentialsResource,
			action:        getUploadCredentialAction,
			deniedMessage: "无权获取上传凭证",
		},
	)
	if err != nil {
		return nil, err
	}
	return c.StudioConversationClient.GetUploadCredential(
		studioContext,
		&conversationapi.GetUploadCredentialRequest{
			UploadType:     strings.TrimSpace(req.UploadType),
			CredentialType: req.CredentialType,
			FileName:       strings.TrimSpace(req.FileName),
			Etag:           strings.TrimSpace(req.Etag),
			FileSize:       req.FileSize,
			ContentType:    strings.TrimSpace(req.ContentType),
		},
	)
}

func (c *Conversation) authorizedStudioContext(
	ctx context.Context,
	authorization studioAuthorization,
) (context.Context, error) {
	iamContext, err := c.IAMServiceContext(ctx)
	if err != nil {
		return nil, err
	}
	resolved, err := c.IAMTenantAccessClient.ResolveTenantContext(
		iamContext,
		&iamapi.ResolveTenantContextRequest{
			ActorChain:  authorization.request.actorChain,
			Selection:   authorization.request.tenantSelection,
			RequestId:   authorization.request.requestID,
			TraceId:     authorization.request.traceID,
			AccessToken: authorization.request.iamAccessToken,
		},
	)
	if err != nil {
		return nil, err
	}
	if resolved.GetContext() == nil {
		return nil, kerr.Unauthorized(
			"TRUSTED_ACCESS_CONTEXT_ABSENT",
			"IAM 未返回可信访问上下文",
		)
	}

	authorizeRequest := &iamapi.AuthorizeRequest{
		Context: resolved.GetContext(),
		Request: &iamapi.AuthorizationRequest{
			Resource:       authorization.resource,
			Action:         authorization.action,
			RequestedScope: resolved.GetContext().GetOrganizationScope(),
		},
	}
	authorizeResponse, err := c.IAMTenantAccessClient.Authorize(iamContext, authorizeRequest)
	if err != nil {
		return nil, err
	}
	decision := authorizeResponse.GetDecision()
	if !allowedAuthorizationDecision(decision, time.Now()) {
		return nil, kerr.Forbidden("PERMISSION_DENIED", authorization.deniedMessage)
	}

	authorizationRequestBytes, err := proto.Marshal(authorizeRequest)
	if err != nil {
		return nil, kerr.InternalServer("AUTHORIZATION_ENVELOPE_FAILED", "权限上下文序列化失败")
	}
	authorizationDecisionBytes, err := proto.Marshal(decision)
	if err != nil {
		return nil, kerr.InternalServer("AUTHORIZATION_ENVELOPE_FAILED", "权限决策序列化失败")
	}
	return metadata.AppendToOutgoingContext(
		ctx,
		authorizationRequestMetadataKey,
		string(authorizationRequestBytes),
		authorizationDecisionMetadataKey,
		string(authorizationDecisionBytes),
	), nil
}

func validateListConversationsRequest(req *ListConversationsRequest) error {
	switch {
	case req == nil:
		return kerr.BadRequest("REQUEST_REQUIRED", "请求不能为空")
	case req.Page < 0:
		return kerr.BadRequest("INVALID_PAGE", "page 不能小于 0")
	case req.PageSize < 0 || req.PageSize > 100:
		return kerr.BadRequest("INVALID_PAGE_SIZE", "pageSize 必须在 0 到 100 之间")
	case utf8.RuneCountInString(strings.TrimSpace(req.AgentID)) > maxAgentIDRunes:
		return kerr.BadRequest("INVALID_AGENT_ID", "agentId 不能超过 128 个字符")
	case req.Status != "" &&
		req.Status != conversationapi.ConversationStatusUnspecified &&
		req.Status != conversationapi.ConversationStatusActive &&
		req.Status != conversationapi.ConversationStatusArchived:
		return kerr.BadRequest("INVALID_STATUS", "status 无效")
	default:
		return nil
	}
}

func validateGetConversationRequest(req *GetConversationRequest) error {
	switch {
	case req == nil:
		return kerr.BadRequest("REQUEST_REQUIRED", "请求不能为空")
	case strings.TrimSpace(req.ConversationID) == "":
		return kerr.BadRequest("CONVERSATION_ID_REQUIRED", "conversationId 不能为空")
	case !validConversationID(strings.TrimSpace(req.ConversationID)):
		return kerr.BadRequest("INVALID_CONVERSATION_ID", "conversationId 无效")
	default:
		return nil
	}
}

func validateListConversationRecordsRequest(req *ListConversationRecordsRequest) error {
	switch {
	case req == nil:
		return kerr.BadRequest("REQUEST_REQUIRED", "请求不能为空")
	case strings.TrimSpace(req.ConversationID) == "":
		return kerr.BadRequest("CONVERSATION_ID_REQUIRED", "conversationId 不能为空")
	case !validConversationID(strings.TrimSpace(req.ConversationID)):
		return kerr.BadRequest("INVALID_CONVERSATION_ID", "conversationId 无效")
	case req.BeforeSequence < 0:
		return kerr.BadRequest("INVALID_BEFORE_SEQUENCE", "beforeSequence 不能小于 0")
	case req.Limit < 0 || req.Limit > 100:
		return kerr.BadRequest("INVALID_LIMIT", "limit 必须在 0 到 100 之间")
	default:
		return nil
	}
}

func validConversationID(conversationID string) bool {
	if len(conversationID) != 24 {
		return false
	}
	_, err := hex.DecodeString(conversationID)
	return err == nil
}

func validateSendMessageRequest(req *SendMessageRequest) error {
	switch {
	case req == nil:
		return kerr.BadRequest("REQUEST_REQUIRED", "请求不能为空")
	case req.Content == nil:
		return kerr.BadRequest("CONTENT_REQUIRED", "content 不能为空")
	case strings.TrimSpace(req.AgentID) == "":
		return kerr.BadRequest("AGENT_ID_REQUIRED", "agentId 不能为空")
	case utf8.RuneCountInString(strings.TrimSpace(req.AgentID)) > maxAgentIDRunes:
		return kerr.BadRequest("INVALID_AGENT_ID", "agentId 不能超过 128 个字符")
	case strings.TrimSpace(req.IdempotencyKey) == "":
		return kerr.BadRequest("IDEMPOTENCY_KEY_REQUIRED", "idempotencyKey 不能为空")
	case strings.TrimSpace(req.ConversationID) != "" &&
		!validConversationID(strings.TrimSpace(req.ConversationID)):
		return kerr.BadRequest("INVALID_CONVERSATION_ID", "conversationId 无效")
	default:
		return nil
	}
}

func validateGetUploadCredentialRequest(req *GetUploadCredentialRequest) error {
	switch {
	case req == nil:
		return kerr.BadRequest("REQUEST_REQUIRED", "请求不能为空")
	case strings.TrimSpace(req.UploadType) == "":
		return kerr.BadRequest("UPLOAD_TYPE_REQUIRED", "uploadType 不能为空")
	case strings.TrimSpace(req.Etag) == "":
		return kerr.BadRequest("ETAG_REQUIRED", "etag 不能为空")
	case !validUploadCredentialType(req.CredentialType):
		return kerr.BadRequest("INVALID_CREDENTIAL_TYPE", "credentialType 无效")
	case req.FileSize < 0:
		return kerr.BadRequest("INVALID_FILE_SIZE", "fileSize 不能小于 0")
	default:
		return nil
	}
}

func validUploadCredentialType(credentialType conversationapi.UploadCredentialType) bool {
	switch credentialType {
	case conversationapi.UploadCredentialType_UPLOAD_CREDENTIAL_TYPE_POST_FORM,
		conversationapi.UploadCredentialType_UPLOAD_CREDENTIAL_TYPE_STS,
		conversationapi.UploadCredentialType_UPLOAD_CREDENTIAL_TYPE_PRESIGNED_URL:
		return true
	default:
		return false
	}
}

func extractConversationRequestMetadata(ctx Context) (conversationRequestMetadata, error) {
	token, err := bearerToken(ctx.Request().Header.Get("Authorization"))
	if err != nil {
		return conversationRequestMetadata{}, err
	}
	credential, err := decodeAuthorizationCredential(token)
	if err != nil {
		return conversationRequestMetadata{}, err
	}
	requestID := strings.TrimSpace(ctx.Request().Header.Get("X-Request-Id"))
	if requestID == "" {
		requestID = uuid.NewString()
	}
	return conversationRequestMetadata{
		iamAccessToken:  credential.IAMAccessToken,
		actorChain:      credential.ActorChain,
		tenantSelection: credential.TenantSelection,
		requestID:       requestID,
		traceID:         requestTraceID(ctx),
	}, nil
}

func bearerToken(header string) (string, error) {
	parts := strings.Fields(header)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") ||
		strings.TrimSpace(parts[1]) == "" {
		return "", kerr.Unauthorized("AUTHORIZATION_REQUIRED", "缺少有效的 Bearer 访问令牌")
	}
	return parts[1], nil
}

func allowedAuthorizationDecision(
	decision *iamapi.AuthorizationDecision,
	now time.Time,
) bool {
	if decision == nil ||
		(decision.GetResult() != iamapi.AccessEffectAllowed &&
			decision.GetResult() != iamapi.AccessEffectMasked) ||
		!validOrganizationScope(decision.GetEffectiveScope()) ||
		decision.GetExpiresAt() == nil ||
		decision.GetExpiresAt().CheckValid() != nil {
		return false
	}
	return now.Before(decision.GetExpiresAt().AsTime())
}

func validOrganizationScope(scope *iamapi.OrganizationScope) bool {
	if scope == nil || len(scope.GetScopeIds()) == 0 {
		return false
	}
	switch scope.GetScopeType() {
	case iamapi.ScopeTypeGroup, iamapi.ScopeTypeDivision,
		iamapi.ScopeTypeStore, iamapi.ScopeTypeSelf:
	default:
		return false
	}
	for _, scopeID := range scope.GetScopeIds() {
		if strings.TrimSpace(scopeID) == "" {
			return false
		}
	}
	return true
}

func requestTraceID(ctx context.Context) string {
	spanContext := trace.SpanContextFromContext(ctx)
	if !spanContext.IsValid() {
		return ""
	}
	return spanContext.TraceID().String()
}
