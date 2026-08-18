package conversation

const (
	// ConversationStatusUnspecified 表示未指定会话状态。
	ConversationStatusUnspecified = "unspecified"
	// ConversationStatusActive 表示会话处于活跃状态。
	ConversationStatusActive = "active"
	// ConversationStatusArchived 表示会话已归档。
	ConversationStatusArchived = "archived"
)

const (
	// ConversationRecordTypeUnspecified 表示未指定会话记录类型。
	ConversationRecordTypeUnspecified = "unspecified"
	// ConversationRecordTypeMessage 表示普通消息记录。
	ConversationRecordTypeMessage = "message"
	// ConversationRecordTypeSystem 表示系统记录。
	ConversationRecordTypeSystem = "system"
	// ConversationRecordTypeStatus 表示状态变更记录。
	ConversationRecordTypeStatus = "status"
)

const (
	// ConversationSenderTypeUnspecified 表示未指定发送者类型。
	ConversationSenderTypeUnspecified = "unspecified"
	// ConversationSenderTypeUser 表示用户发送者。
	ConversationSenderTypeUser = "user"
	// ConversationSenderTypeAgent 表示智能体发送者。
	ConversationSenderTypeAgent = "agent"
	// ConversationSenderTypeSystem 表示系统发送者。
	ConversationSenderTypeSystem = "system"
)

const (
	// ConversationPrincipalTypeUnspecified 表示未指定参与方类型。
	ConversationPrincipalTypeUnspecified = "unspecified"
	// ConversationPrincipalTypeUser 表示用户参与方。
	ConversationPrincipalTypeUser = "user"
	// ConversationPrincipalTypeSystem 表示系统参与方。
	ConversationPrincipalTypeSystem = "system"
	// ConversationPrincipalTypeWorkload 表示工作负载参与方。
	ConversationPrincipalTypeWorkload = "workload"
)

const (
	// ConversationContentTypeUnspecified 表示未指定消息内容类型。
	ConversationContentTypeUnspecified = "unspecified"
	// ConversationContentTypeText 表示纯文本消息。
	ConversationContentTypeText = "text"
	// ConversationContentTypeImage 表示图片消息。
	ConversationContentTypeImage = "image"
	// ConversationContentTypeFile 表示文件消息。
	ConversationContentTypeFile = "file"
	// ConversationContentTypeMixed 表示混合内容消息。
	ConversationContentTypeMixed = "mixed"
)
