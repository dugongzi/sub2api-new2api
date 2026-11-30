package service

import (
	"net/http"
	"strings"
)

const (
	anthropicAPIKeyAuthSchemeExtraKey = "anthropic_apikey_auth_scheme"

	AnthropicAPIKeyAuthSchemeXAPIKey             = "x_api_key"
	AnthropicAPIKeyAuthSchemeAuthorizationBearer = "authorization_bearer"
)

// GetAnthropicAPIKeyAuthScheme returns the upstream authentication scheme for
// Anthropic API-key accounts. Missing or invalid values keep the historical
// x-api-key behavior.
func (a *Account) GetAnthropicAPIKeyAuthScheme() string {
	if a == nil || a.Platform != PlatformAnthropic || a.Type != AccountTypeAPIKey {
		return AnthropicAPIKeyAuthSchemeXAPIKey
	}

	switch strings.TrimSpace(a.GetExtraString(anthropicAPIKeyAuthSchemeExtraKey)) {
	case AnthropicAPIKeyAuthSchemeAuthorizationBearer:
		return AnthropicAPIKeyAuthSchemeAuthorizationBearer
	default:
		return AnthropicAPIKeyAuthSchemeXAPIKey
	}
}

// isOllamaCloudAnthropicAuthBaseURL 逐字移植自 W backend/internal/service/anthropic_apikey_auth.go:41-43。
func isOllamaCloudAnthropicAuthBaseURL(baseURL string) bool {
	return isOllamaCloudBaseURL(strings.TrimRight(strings.TrimSpace(baseURL), "/"))
}

// setAnthropicAPIKeyAuthHeader 的 Ollama Cloud 强制 Bearer 分支移植自 W
// backend/internal/service/anthropic_apikey_auth.go:51-55。
// 偏差：W 将 baseURL 改为必填参数并在 7 个网关调用点传入；L 保留可变参数，
// 既有 6 个网关调用点未传 baseURL（行为不变，W 调用点改造不在 G4 范围），
// 仅 G4 的自适应连接测试传入。
func setAnthropicAPIKeyAuthHeader(header http.Header, account *Account, token string, baseURL ...string) {
	if len(baseURL) > 0 && account.Type == AccountTypeAPIKey && isOllamaCloudAnthropicAuthBaseURL(baseURL[0]) {
		header.Set("Authorization", "Bearer "+token)
		return
	}
	if account.GetAnthropicAPIKeyAuthScheme() == AnthropicAPIKeyAuthSchemeAuthorizationBearer {
		header.Set("Authorization", "Bearer "+token)
		return
	}
	header.Set("x-api-key", token)
}
