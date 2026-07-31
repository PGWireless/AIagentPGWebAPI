package v1

import (
	"context"
	"strings"
	"time"

	kerr "github.com/go-kratos/kratos/v2/errors"
	khttp "github.com/go-kratos/kratos/v2/transport/http"
	"github.com/google/uuid"
	conversationapi "github.com/pinguo-icc/kratos-template-bff/api/conversation"
	"github.com/pinguo-icc/kratos-template-bff/internal/infrastructure/server"
	iamapi "github.com/pinguo-icc/smart-photo-studio-iam-svc/api/v1/iam"
	"go.opentelemetry.io/otel/trace"
	"google.golang.org/grpc/metadata"
	"google.golang.org/protobuf/proto"
)

const (
	conversationRecordsResource = "conversationRecords"
	sendConversationAction      = "send"

	authorizationRequestMetadataKey  = "x-pg-authorization-request-bin"
	authorizationDecisionMetadataKey = "x-pg-authorization-decision-bin"
)

// Conversation 处理智能影楼会话相关请求。
type Conversation struct {
	*server.Handler
}

// Routes 注册会话消息路由。
func (c *Conversation) Routes(r *khttp.Router) {
	conversations := r.Group("/conversations")
	conversations.POST("/messages/send", server.HandlerWithInput(c.SendMessage))
	// 保留需求中的历史拼写，便于存量调用方平滑迁移。
	conversations.POST("/sendmssage", server.HandlerWithInput(c.SendMessage))
}

// SendMessageRequest 是 BFF 的发送消息请求，permission 由调用方显式传入。
type SendMessageRequest struct {
	ConversationID string                                           `json:"conversationId"`
	Title          string                                           `json:"title"`
	Content        *conversationapi.ConversationRecordContentEntity `json:"content"`
	IdempotencyKey string                                           `json:"idempotencyKey"`
	Permission     *SendMessagePermission                           `json:"permission"`
}

// SendMessagePermission 是 IAM 解析租户上下文和计算权限所需的参数。
type SendMessagePermission struct {
	ActorChain      *iamapi.ActorChain        `json:"actorChain"`
	TenantSelection *iamapi.TenantSelection   `json:"tenantSelection"`
	RequestedScope  *iamapi.OrganizationScope `json:"requestedScope"`
	ApprovalGrantID string                    `json:"approvalGrantId"`
}

// SendMessage 完成 IAM 上下文解析、网关预鉴权，再调用资源服务。
func (c *Conversation) SendMessage(
	ctx Context,
	req *SendMessageRequest,
) (any, error) {
	accessToken, err := bearerToken(ctx.Request().Header.Get("Authorization"))
	if err != nil {
		return nil, err
	}
	requestID := strings.TrimSpace(ctx.Request().Header.Get("X-Request-Id"))
	if requestID == "" {
		requestID = uuid.NewString()
	}
	return c.sendMessage(ctx, req, accessToken, requestID, requestTraceID(ctx))
}

func (c *Conversation) sendMessage(
	ctx context.Context,
	req *SendMessageRequest,
	accessToken string,
	requestID string,
	traceID string,
) (*conversationapi.SendMessageResponse, error) {
	if err := validateSendMessageRequest(req); err != nil {
		return nil, err
	}
	if strings.TrimSpace(c.IAMServiceToken) == "" {
		return nil, kerr.ServiceUnavailable(
			"IAM_SERVICE_CREDENTIAL_UNAVAILABLE",
			"IAM 服务凭证未配置",
		)
	}

	iamContext := metadata.AppendToOutgoingContext(
		ctx,
		"authorization",
		"Bearer "+strings.TrimSpace(c.IAMServiceToken),
	)
	resolved, err := c.IAMTenantAccessClient.ResolveTenantContext(
		iamContext,
		&iamapi.ResolveTenantContextRequest{
			ActorChain:  req.Permission.ActorChain,
			Selection:   req.Permission.TenantSelection,
			RequestId:   requestID,
			TraceId:     traceID,
			AccessToken: accessToken,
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
			Resource:        conversationRecordsResource,
			Action:          sendConversationAction,
			RequestedScope:  req.Permission.RequestedScope,
			ApprovalGrantId: strings.TrimSpace(req.Permission.ApprovalGrantID),
		},
	}
	authorizeResponse, err := c.IAMTenantAccessClient.Authorize(iamContext, authorizeRequest)
	if err != nil {
		return nil, err
	}
	decision := authorizeResponse.GetDecision()
	if !allowedAuthorizationDecision(decision, time.Now()) {
		return nil, kerr.Forbidden("PERMISSION_DENIED", "无权发送会话消息")
	}

	authorizationRequestBytes, err := proto.Marshal(authorizeRequest)
	if err != nil {
		return nil, kerr.InternalServer("AUTHORIZATION_ENVELOPE_FAILED", "权限上下文序列化失败")
	}
	authorizationDecisionBytes, err := proto.Marshal(decision)
	if err != nil {
		return nil, kerr.InternalServer("AUTHORIZATION_ENVELOPE_FAILED", "权限决策序列化失败")
	}
	studioContext := metadata.AppendToOutgoingContext(
		ctx,
		authorizationRequestMetadataKey,
		string(authorizationRequestBytes),
		authorizationDecisionMetadataKey,
		string(authorizationDecisionBytes),
	)
	return c.StudioConversationClient.SendMessage(
		studioContext,
		&conversationapi.SendMessageRequest{
			ConversationId: req.ConversationID,
			Title:          req.Title,
			Content:        req.Content,
			IdempotencyKey: req.IdempotencyKey,
		},
	)
}

func validateSendMessageRequest(req *SendMessageRequest) error {
	switch {
	case req == nil:
		return kerr.BadRequest("REQUEST_REQUIRED", "请求不能为空")
	case req.Content == nil:
		return kerr.BadRequest("CONTENT_REQUIRED", "content 不能为空")
	case strings.TrimSpace(req.IdempotencyKey) == "":
		return kerr.BadRequest("IDEMPOTENCY_KEY_REQUIRED", "idempotencyKey 不能为空")
	case req.Permission == nil:
		return kerr.BadRequest("PERMISSION_REQUIRED", "permission 不能为空")
	case req.Permission.ActorChain == nil:
		return kerr.BadRequest("ACTOR_CHAIN_REQUIRED", "permission.actorChain 不能为空")
	case strings.TrimSpace(req.Permission.ActorChain.GetInitiatorPrincipalId()) == "",
		strings.TrimSpace(req.Permission.ActorChain.GetEffectivePrincipalId()) == "":
		return kerr.BadRequest("INVALID_ACTOR_CHAIN", "permission.actorChain 主体不能为空")
	case req.Permission.TenantSelection == nil:
		return kerr.BadRequest("TENANT_SELECTION_REQUIRED", "permission.tenantSelection 不能为空")
	case strings.TrimSpace(req.Permission.TenantSelection.GetTenantId()) == "":
		return kerr.BadRequest("TENANT_ID_REQUIRED", "permission.tenantSelection.tenantId 不能为空")
	case req.Permission.RequestedScope == nil:
		return kerr.BadRequest("REQUESTED_SCOPE_REQUIRED", "permission.requestedScope 不能为空")
	case !validOrganizationScope(req.Permission.RequestedScope):
		return kerr.BadRequest("INVALID_REQUESTED_SCOPE", "permission.requestedScope 无效")
	default:
		return nil
	}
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
