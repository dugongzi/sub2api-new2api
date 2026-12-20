//go:build unit

package service

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

func TestGeminiThinkingConfigMapsCompatibilityEffort(t *testing.T) {
	body := applyGeminiCompatThinkingConfig(
		[]byte(`{"contents":[]}`),
		[]byte(`{"thinking":{"type":"adaptive"},"output_config":{"effort":"high"}}`),
		"gemini-3.1-flash",
		true,
	)
	require.Equal(t, "high", gjson.GetBytes(body, "generationConfig.thinkingConfig.thinkingLevel").String())
	require.True(t, gjson.GetBytes(body, "generationConfig.thinkingConfig.includeThoughts").Bool())

	disabled := applyGeminiCompatThinkingConfig(
		[]byte(`{"contents":[]}`),
		[]byte(`{"thinking":{"type":"disabled"}}`),
		"gemini-2.5-flash",
		true,
	)
	require.Equal(t, int64(0), gjson.GetBytes(disabled, "generationConfig.thinkingConfig.thinkingBudget").Int())
	require.False(t, gjson.GetBytes(disabled, "generationConfig.thinkingConfig.includeThoughts").Bool())
}

func TestGeminiThinkingDropsHistoryAndKeepsDeltaSemantics(t *testing.T) {
	body := dropClaudeHistoryThinkingBlocks([]byte(`{"messages":[{"role":"assistant","content":[{"type":"thinking","thinking":"private"},{"type":"text","text":"visible"}]}]}`))
	require.Equal(t, "visible", gjson.GetBytes(body, "messages.0.content.0.text").String())
	require.False(t, gjson.GetBytes(body, "messages.0.content.0.thinking").Exists())

	var state geminiTextDelta
	state.next("hello")
	delta := state.next("hello world")
	require.Equal(t, " world", delta)
	require.Equal(t, "hello world", state.seen.String())
	require.Equal(t, "high", *extractGeminiReasoningEffortFromBody([]byte(`{"generationConfig":{"thinkingConfig":{"thinkingLevel":"high"}}}`)))
}

// 依据 W backend/internal/service/gemini_reasoning_effort.go:9-32（328db26f4）补测：
// 仅显式 thinkingLevel 定义计费档位；camelCase/snake_case 两种写法均识别；预算或缺省档位返回 nil。
func TestExtractGeminiReasoningEffortFromBody_ExplicitLevelOnly(t *testing.T) {
	cases := map[string]struct {
		body string
		want string
	}{
		"camel high":               {body: `{"generationConfig":{"thinkingConfig":{"thinkingLevel":"high"}}}`, want: "high"},
		"snake config":             {body: `{"generation_config":{"thinking_config":{"thinking_level":"low"}}}`, want: "low"},
		"camel config snake level": {body: `{"generationConfig":{"thinkingConfig":{"thinking_level":"medium"}}}`, want: "medium"},
		"minimal trimmed upper":    {body: `{"generationConfig":{"thinkingConfig":{"thinkingLevel":"  MINIMAL "}}}`, want: "minimal"},
		"budget only":              {body: `{"generationConfig":{"thinkingConfig":{"thinkingBudget":8192}}}`},
		"unknown level":            {body: `{"generationConfig":{"thinkingConfig":{"thinkingLevel":"xhigh"}}}`},
		"no generation config":     {body: `{"contents":[]}`},
		"invalid json":             {body: `{`},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			got := extractGeminiReasoningEffortFromBody([]byte(tc.body))
			if tc.want == "" {
				require.Nil(t, got)
				return
			}
			require.NotNil(t, got)
			require.Equal(t, tc.want, *got)
		})
	}
}

func TestGeminiCarbonThinkingConfig(t *testing.T) {
	for _, tc := range []struct {
		name, model, claudeBody, wantLevel string
		wantNoConfig                       bool
	}{
		{name: "carbon low", model: "gemini-4-carbon", claudeBody: `{"output_config":{"effort":"low"}}`, wantLevel: "low"},
		{name: "carbon medium", model: "models/gemini-4-carbon", claudeBody: `{"output_config":{"effort":"medium"}}`, wantLevel: "medium"},
		{name: "carbon high", model: "gemini-4-carbon", claudeBody: `{"output_config":{"effort":"high"}}`, wantLevel: "high"},
		{name: "carbon medium budget", model: "gemini-4-carbon", claudeBody: `{"thinking":{"type":"enabled","budget_tokens":4096}}`, wantLevel: "medium"},
		{name: "carbon cannot disable thinking", model: "gemini-4-carbon", claudeBody: `{"thinking":{"type":"disabled"}}`, wantLevel: "low"},
		{name: "carbon preserves upstream default", model: "gemini-4-carbon", claudeBody: `{}`, wantNoConfig: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body := applyGeminiCompatThinkingConfig([]byte(`{}`), []byte(tc.claudeBody), tc.model, false)
			config := gjson.GetBytes(body, "generationConfig.thinkingConfig")
			require.Equal(t, !tc.wantNoConfig, config.Exists())
			require.Equal(t, tc.wantLevel, config.Get("thinkingLevel").String())
			require.False(t, config.Get("thinkingBudget").Exists())
		})
	}
}
