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
	if a == nil || (a.Platform != PlatformAnthropic && !a.IsMultiProtocolAPIKey()) || a.Type != AccountTypeAPIKey {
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
	return isOllamaCloudOutboundBaseURL(baseURL)
}

// Select authentication from the same protocol base used for the outbound request.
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
