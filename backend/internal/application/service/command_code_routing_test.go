package service

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func commandCodeRoutingAccount(id int64) *Account {
	return &Account{
		ID:          id,
		Name:        "cc",
		Platform:    PlatformCommandCode,
		Type:        AccountTypeAPIKey,
		Status:      StatusActive,
		Concurrency: 1,
		Credentials: map[string]any{"api_key": "user_test_key"},
	}
}

// Cache 内置规则：Claude 只走 Anthropic；GPT 同时支持 Responses 与 Chat Completions
// （入站同协议直通，Anthropic 入站走首选 Responses）；其余只保证 Chat Completions。
func TestCommandCodeRoutesByModel(t *testing.T) {
	account := commandCodeRoutingAccount(1)
	require.True(t, account.routesByModel())
	require.Equal(t, APIProtocolAnthropic, resolveAccountUpstreamProtocol(account, APIProtocolResponses, "anthropic/claude-sonnet-4-6"))
	require.Equal(t, APIProtocolResponses, resolveAccountUpstreamProtocol(account, APIProtocolAnthropic, "openai/gpt-5.5"))
	require.Equal(t, APIProtocolChatCompletions, resolveAccountUpstreamProtocol(account, APIProtocolChatCompletions, "openai/gpt-5.5"))
	require.False(t, account.IsOpenCodeGo())
	require.True(t, account.IsCline() == false)

	for _, inbound := range []string{APIProtocolChatCompletions, APIProtocolResponses, APIProtocolAnthropic} {
		require.Equal(t, APIProtocolAnthropic,
			resolveAccountUpstreamProtocol(account, inbound, "claude-sonnet-4-6"), inbound)
		require.Equal(t, APIProtocolChatCompletions,
			resolveAccountUpstreamProtocol(account, inbound, "deepseek/deepseek-v4-flash"), inbound)
	}
	require.Equal(t, APIProtocolResponses,
		resolveAccountUpstreamProtocol(account, APIProtocolResponses, "gpt-5.5"))
	require.Equal(t, APIProtocolChatCompletions,
		resolveAccountUpstreamProtocol(account, APIProtocolChatCompletions, "gpt-5.5"))
	require.Equal(t, APIProtocolResponses,
		resolveAccountUpstreamProtocol(account, APIProtocolAnthropic, "gpt-5.5"))
}

func TestCommandCodePinnedProtocolWins(t *testing.T) {
	account := commandCodeRoutingAccount(2)
	account.Credentials["api_protocol"] = APIProtocolChatCompletions
	require.Equal(t, APIProtocolChatCompletions,
		resolveAccountUpstreamProtocol(account, APIProtocolAnthropic, "claude-sonnet-4-6"))
}

func TestCommandCodeAccountRulesOverrideBuiltin(t *testing.T) {
	account := commandCodeRoutingAccount(3)
	account.Credentials[openCodeGoProtocolRulesKey] = []any{
		map[string]any{"pattern": "claude-*", "protocol": APIProtocolChatCompletions},
	}
	require.Equal(t, APIProtocolChatCompletions,
		resolveAccountUpstreamProtocol(account, APIProtocolAnthropic, "claude-sonnet-4-6"))
}

func TestClineAlwaysChatCompletions(t *testing.T) {
	account := &Account{ID: 4, Platform: PlatformCline, Type: AccountTypeAPIKey}
	require.False(t, account.routesByModel())
	for _, inbound := range []string{APIProtocolChatCompletions, APIProtocolResponses, APIProtocolAnthropic} {
		require.Equal(t, APIProtocolChatCompletions,
			resolveAccountUpstreamProtocol(account, inbound, "anthropic/claude-sonnet-4-6"), inbound)
	}
}

// 连接测试与转发共用端点拼接：按模型分流的平台，Anthropic 基址带不带 /v1 都拼出同一目标。
func TestCommandCodeAnthropicTargetURL(t *testing.T) {
	svc := &OpenAIGatewayService{}

	account := commandCodeRoutingAccount(6)
	require.Equal(t, DefaultCommandCodeAnthropicBaseURL, account.GetAnthropicProtocolBaseURL())
	target, err := svc.nativeAnthropicTargetURL(account)
	require.NoError(t, err)
	require.Equal(t, "https://api.commandcode.ai/provider/v1/messages", target)

	withVersion := commandCodeRoutingAccount(7)
	withVersion.Credentials["api_base_urls"] = map[string]any{
		APIProtocolAnthropic: "https://api.commandcode.ai/provider/v1",
	}
	target, err = svc.nativeAnthropicTargetURL(withVersion)
	require.NoError(t, err)
	require.Equal(t, "https://api.commandcode.ai/provider/v1/messages", target)
}

func TestCommandCodeAndClineDefaultBaseURLs(t *testing.T) {
	cc := commandCodeRoutingAccount(8)
	require.Equal(t, DefaultCommandCodeBaseURL, cc.GetCNProtocolBaseURL(APIProtocolChatCompletions))
	require.Equal(t, DefaultCommandCodeBaseURL, cc.GetCNProtocolBaseURL(APIProtocolResponses))
	require.Equal(t, DefaultCommandCodeAnthropicBaseURL, cc.GetCNProtocolBaseURL(APIProtocolAnthropic))

	clineAccount := &Account{ID: 9, Platform: PlatformCline, Type: AccountTypeAPIKey}
	require.Equal(t, DefaultClineBaseURL, clineAccount.GetCNProtocolBaseURL(APIProtocolChatCompletions))
}

func TestNonMultiProtocolAccountReturnsEmpty(t *testing.T) {
	for _, platform := range []string{PlatformKimi, PlatformZhipu, PlatformDeepseek, PlatformMiniMax} {
		account := &Account{ID: 5, Platform: platform}
		require.Empty(t, resolveAccountUpstreamProtocol(account, APIProtocolResponses, "any-model"), platform)
	}
	require.Empty(t, resolveAccountUpstreamProtocol(nil, APIProtocolResponses, "any-model"))
}

// OpenCode 回归：接入 Command Code 后原有按模型分流结果不变。
func TestOpenCodeGoRoutingUnchanged(t *testing.T) {
	goAccount := &Account{Platform: PlatformOpenCodeGo}
	require.True(t, goAccount.routesByModel())
	require.Equal(t, APIProtocolResponses, resolveAccountUpstreamProtocol(goAccount, APIProtocolChatCompletions, "grok-4.6"))
	require.Equal(t, APIProtocolAnthropic, resolveAccountUpstreamProtocol(goAccount, APIProtocolChatCompletions, "qwen3.8-max"))
	require.Equal(t, APIProtocolChatCompletions, resolveAccountUpstreamProtocol(goAccount, APIProtocolChatCompletions, "glm-5.3"))

	zen := &Account{Platform: PlatformOpenCodeGo, Credentials: map[string]any{"account_mode": AccountModeZen}}
	require.Equal(t, APIProtocolAnthropic, resolveAccountUpstreamProtocol(zen, APIProtocolChatCompletions, "claude-opus-4-6"))
}

// 账号配置的 protocols 集合参与“入站同协议直通”，并原样落回 credentials。
func TestProtocolRulesProtocolsRoundTrip(t *testing.T) {
	credentials := map[string]any{
		openCodeGoProtocolRulesKey: []any{
			map[string]any{
				"pattern":   "gpt-*",
				"protocol":  APIProtocolResponses,
				"protocols": []any{APIProtocolResponses, APIProtocolChatCompletions},
			},
		},
	}
	require.NoError(t, NormalizeOpenCodeGoProtocolRulesCredentials(credentials))

	rules, err := parseOpenCodeGoProtocolRules(credentials[openCodeGoProtocolRulesKey])
	require.NoError(t, err)
	require.Len(t, rules, 1)
	require.Equal(t, []string{APIProtocolResponses, APIProtocolChatCompletions}, rules[0].Protocols)

	account := &Account{Platform: PlatformCommandCode, Credentials: credentials}
	require.Equal(t, APIProtocolChatCompletions,
		resolveAccountUpstreamProtocol(account, APIProtocolChatCompletions, "gpt-5.5"))
	require.Equal(t, APIProtocolResponses,
		resolveAccountUpstreamProtocol(account, APIProtocolResponses, "gpt-5.5"))
}
