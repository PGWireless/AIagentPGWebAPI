package v1

const (
	// PrincipalTypeUser 表示由用户发起访问。
	PrincipalTypeUser = "user"
	// PrincipalTypeSystem 表示由系统内部身份发起访问。
	PrincipalTypeSystem = "system"
	// PrincipalTypeWorkload 表示由工作负载身份发起访问。
	PrincipalTypeWorkload = "workload"

	// ScopeTypeGroup 表示集团级组织范围。
	ScopeTypeGroup = "group"
	// ScopeTypeDivision 表示事业部级组织范围。
	ScopeTypeDivision = "division"
	// ScopeTypeStore 表示门店级组织范围。
	ScopeTypeStore = "store"
	// ScopeTypeSelf 表示仅限主体自身的范围。
	ScopeTypeSelf = "self"

	// AccessEffectAllowed 表示允许访问。
	AccessEffectAllowed = "allowed"
	// AccessEffectMasked 表示允许访问，但需要对字段进行脱敏。
	AccessEffectMasked = "masked"
	// AccessEffectDenied 表示拒绝访问。
	AccessEffectDenied = "denied"
	// AccessEffectApprovalRequired 表示访问前需要完成审批。
	AccessEffectApprovalRequired = "approvalRequired"

	// ApprovalStatusPending 表示审批请求正在等待处理。
	ApprovalStatusPending = "pending"
	// ApprovalStatusApproved 表示审批请求已通过。
	ApprovalStatusApproved = "approved"
	// ApprovalStatusRejected 表示审批请求已拒绝。
	ApprovalStatusRejected = "rejected"
	// ApprovalStatusExpired 表示审批请求已过期。
	ApprovalStatusExpired = "expired"

	// GrantStatusActive 表示审批授权凭证可直接使用。
	GrantStatusActive = "active"
	// GrantStatusReserved 表示审批授权凭证已被预留。
	GrantStatusReserved = "reserved"
	// GrantStatusConsumed 表示审批授权凭证已耗尽可用次数。
	GrantStatusConsumed = "consumed"
	// GrantStatusRevoked 表示审批授权凭证已撤销。
	GrantStatusRevoked = "revoked"
	// GrantStatusExpired 表示审批授权凭证已过期。
	GrantStatusExpired = "expired"

	// CommandIntentStatusPendingApproval 表示命令正在等待审批。
	CommandIntentStatusPendingApproval = "pendingApproval"
	// CommandIntentStatusReady 表示命令已具备执行许可。
	CommandIntentStatusReady = "ready"
	// CommandIntentStatusExecuting 表示命令许可已被预留。
	CommandIntentStatusExecuting = "executing"
	// CommandIntentStatusSucceeded 表示命令执行结果已确认成功。
	CommandIntentStatusSucceeded = "succeeded"
	// CommandIntentStatusFailed 表示命令执行结果已确认失败。
	CommandIntentStatusFailed = "failed"
	// CommandIntentStatusCancelled 表示命令已取消。
	CommandIntentStatusCancelled = "cancelled"

	// ApprovalDecisionApprove 表示审批通过。
	ApprovalDecisionApprove = "approve"
	// ApprovalDecisionReject 表示审批拒绝。
	ApprovalDecisionReject = "reject"
)
