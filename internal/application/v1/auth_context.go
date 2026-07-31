package v1

import (
	"encoding/base64"
	"encoding/json"
	"strings"

	kerr "github.com/go-kratos/kratos/v2/errors"
	iamapi "github.com/pinguo-icc/smart-photo-studio-iam-svc/api/v1/iam"
)

// authorizationCredential 是登录接口签发给前端的单一 Bearer 凭证载荷。
// 各字段均由 IAM 会话或租户选择凭证约束，前端不能自行声明用户和权限。
type authorizationCredential struct {
	IAMAccessToken  string                  `json:"iamAccessToken"`
	ActorChain      *iamapi.ActorChain      `json:"actorChain"`
	TenantSelection *iamapi.TenantSelection `json:"tenantSelection"`
}

func encodeAuthorizationCredential(credential authorizationCredential) (string, error) {
	encoded, err := json.Marshal(credential)
	if err != nil {
		return "", kerr.InternalServer(
			"AUTHORIZATION_CREDENTIAL_FAILED",
			"登录凭证生成失败",
		)
	}
	return base64.RawURLEncoding.EncodeToString(encoded), nil
}

func decodeAuthorizationCredential(token string) (authorizationCredential, error) {
	payload, err := base64.RawURLEncoding.DecodeString(strings.TrimSpace(token))
	if err != nil {
		return authorizationCredential{}, invalidAuthorizationCredential()
	}
	var credential authorizationCredential
	if err := json.Unmarshal(payload, &credential); err != nil {
		return authorizationCredential{}, invalidAuthorizationCredential()
	}
	if strings.TrimSpace(credential.IAMAccessToken) == "" ||
		credential.ActorChain == nil ||
		strings.TrimSpace(credential.ActorChain.GetInitiatorPrincipalId()) == "" ||
		strings.TrimSpace(credential.ActorChain.GetEffectivePrincipalId()) == "" ||
		credential.TenantSelection == nil ||
		strings.TrimSpace(credential.TenantSelection.GetTenantId()) == "" ||
		strings.TrimSpace(credential.TenantSelection.GetProofRef()) == "" {
		return authorizationCredential{}, invalidAuthorizationCredential()
	}
	return credential, nil
}

func invalidAuthorizationCredential() error {
	return kerr.Unauthorized("INVALID_ACCESS_TOKEN", "Bearer 访问令牌无效或已损坏")
}
