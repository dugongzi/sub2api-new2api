//go:build unit

package service

import (
	"testing"

	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/openai_compat"
	"github.com/stretchr/testify/require"
)

func routingTestAccount(platform, accountType string, credentials, extra map[string]any) *Account {
	if credentials == nil {
		credentials = map[string]any{}
	}
	credentials["api_key"] = "sk-test"
	return &Account{Platform: platform, Type: accountType, Credentials: credentials, Extra: extra}
}

// 参照 W backend/internal/service/upstream_protocol_routing_test.go TestResolveUpstreamProtocol。
// 本地偏离：W 的 "zhipu pinned responses is unsupported and stays cc" 依赖 W provider_profile
// 的端点表；L 的 shouldForwardOpenAIResponsesViaRawChatCompletions 对显式 responses 不回落，
// 该用例未移植（见 G2 报告）。
func TestResolveUpstreamProtocol(t *testing.T) {
	t.Parallel()

	const (
		cc        = APIProtocolChatCompletions
		responses = APIProtocolResponses
		anthropic = APIProtocolAnthropic
	)
	adaptive := func(platform string) *Account {
		return routingTestAccount(platform, AccountTypeAPIKey, map[string]any{"api_protocol": APIProtocolAdaptive}, nil)
	}
	pinned := func(platform, protocol string) *Account {
		return routingTestAccount(platform, AccountTypeAPIKey, map[string]any{"api_protocol": protocol}, nil)
	}
	openCode := func(mode string, credentials map[string]any) *Account {
		if credentials == nil {
			credentials = map[string]any{}
		}
		credentials["account_mode"] = mode
		return routingTestAccount(PlatformOpenCodeGo, AccountTypeAPIKey, credentials, nil)
	}
	openAIWithProbe := func(accountType string, supported any) *Account {
		extra := map[string]any{}
		if supported != nil {
			extra[openai_compat.ExtraKeyResponsesSupported] = supported
		}
		return routingTestAccount(PlatformOpenAI, accountType, nil, extra)
	}

	cases := []struct {
		name    string
		account *Account
		inbound string
		model   string
		want    string
	}{
		{"kimi adaptive anthropic inbound", adaptive(PlatformKimi), anthropic, "", anthropic},
		{"kimi adaptive cc inbound", adaptive(PlatformKimi), cc, "", cc},
		{"kimi adaptive responses inbound", adaptive(PlatformKimi), responses, "", responses},
		{"zhipu adaptive responses inbound falls back to cc", adaptive(PlatformZhipu), responses, "", cc},
		{"zhipu adaptive anthropic inbound", adaptive(PlatformZhipu), anthropic, "", anthropic},

		{"kimi pinned anthropic", pinned(PlatformKimi, anthropic), cc, "", anthropic},
		{"kimi pinned cc", pinned(PlatformKimi, cc), responses, "", cc},
		{"kimi pinned responses", pinned(PlatformKimi, responses), anthropic, "", responses},

		{"opencode go gpt", openCode(AccountModeGo, nil), anthropic, "gpt-5.6-luna", responses},
		{"opencode go minimax", openCode(AccountModeGo, nil), responses, "minimax-m3", anthropic},
		{"opencode go glm falls back to cc", openCode(AccountModeGo, nil), anthropic, "glm-5.3", cc},
		{"opencode go claude has no rule", openCode(AccountModeGo, nil), anthropic, "claude-sonnet-4", cc},
		{"opencode zen claude", openCode(AccountModeZen, nil), cc, "claude-sonnet-4", anthropic},
		{"opencode account rules override defaults", openCode(AccountModeGo, map[string]any{
			"protocol_rules": []any{map[string]any{"pattern": "glm-*", "protocol": anthropic}},
		}), cc, "glm-5.3", anthropic},
		{"opencode account rules miss falls back to cc", openCode(AccountModeGo, map[string]any{
			"protocol_rules": []any{map[string]any{"pattern": "glm-*", "protocol": anthropic}},
		}), cc, "gpt-5.6-luna", cc},
		{"opencode pinned protocol beats rules", openCode(AccountModeGo, map[string]any{"api_protocol": cc}), anthropic, "gpt-5.6-luna", cc},
		{"opencode ignores responses probe", func() *Account {
			account := openCode(AccountModeGo, nil)
			account.Extra = map[string]any{openai_compat.ExtraKeyResponsesSupported: false}
			return account
		}(), cc, "gpt-5.6-luna", responses},

		{"openai apikey unknown probe", openAIWithProbe(AccountTypeAPIKey, nil), cc, "", responses},
		{"openai apikey probe unsupported", openAIWithProbe(AccountTypeAPIKey, false), anthropic, "", cc},
		{"openai oauth ignores probe", openAIWithProbe(AccountTypeOAuth, false), cc, "", responses},
	}
	for _, tc := range cases {
		require.Equal(t, tc.want, resolveUpstreamProtocol(tc.account, tc.inbound, tc.model, nil), tc.name)
	}
}
