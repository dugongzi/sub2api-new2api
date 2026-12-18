package service

import (
	"testing"

	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/antigravity"
	"github.com/stretchr/testify/require"
)

func TestAntigravityBareGeminiVariantsRespectExplicitMappings(t *testing.T) {
	svc := &AntigravityGatewayService{}
	account := &Account{Platform: PlatformAntigravity, Credentials: map[string]any{}}
	for _, level := range []string{"low", "medium", "high"} {
		got := svc.getMappedModelForThinkingLevel(account, "gemini-3.8-flash", level)
		require.Equal(t, "gemini-3.8-flash-"+level, got)
	}
	account.Credentials["model_mapping"] = map[string]any{"gemini-3.8-flash": "custom-model"}
	require.Equal(t, "custom-model", svc.getMappedModelForThinkingLevel(account, "gemini-3.8-flash", "low"))
	account.Credentials["model_mapping"] = map[string]any{"gemini-3.8-flash": "gemini-3.8-flash"}
	require.Equal(t, "gemini-3.8-flash", svc.getMappedModelForThinkingLevel(account, "gemini-3.8-flash", "low"))
}

func TestAntigravityThinkingDepthIsConsistentAcrossProtocols(t *testing.T) {
	for _, tc := range []struct {
		native string
		claude *antigravity.ThinkingConfig
		want   string
	}{
		{`{"generationConfig":{"thinkingConfig":{"thinkingBudget":0}}}`, &antigravity.ThinkingConfig{Type: "disabled"}, "low"},
		{`{"generationConfig":{"thinkingConfig":{"thinkingBudget":1024}}}`, &antigravity.ThinkingConfig{BudgetTokens: 1024}, "low"},
		{`{"generationConfig":{"thinkingConfig":{"thinkingBudget":8192}}}`, &antigravity.ThinkingConfig{BudgetTokens: 8192}, "medium"},
		{`{"generationConfig":{"thinkingConfig":{"thinkingBudget":-1}}}`, nil, "high"},
	} {
		require.Equal(t, tc.want, geminiThinkingLevelFromBody([]byte(tc.native)))
		require.Equal(t, tc.want, geminiThinkingLevelFromClaudeThinking(tc.claude))
	}
}

// AGY Desktop / CC Switch 按教程把档位写进模型 ID（gemini-4-neon-medium、gemini-4-neon-xhigh …），
// 并在 generationConfig.thinkingConfig 里带上同档位。已带档位后缀的 ID（含 -xhigh）必须原样转发，
// 不能被当作裸名再次解析或被 body 里的 thinkingConfig 改写到其他档位。
func TestGetMappedModelKeepsSuffixedGemini4TierIDs(t *testing.T) {
	svc := &AntigravityGatewayService{}
	account := newAntigravityAccountWithMapping(map[string]string{
		"gemini-4-neon-low":       "gemini-4-neon-low",
		"gemini-4-neon-medium":    "gemini-4-neon-medium",
		"gemini-4-neon-high":      "gemini-4-neon-high",
		"gemini-4-neon-xhigh":     "gemini-4-neon-xhigh",
		"gemini-4-carbon-low":     "gemini-4-carbon-low",
		"gemini-4-carbon-medium":  "gemini-4-carbon-medium",
		"gemini-4-carbon-high":    "gemini-4-carbon-high",
		"gemini-4-hydrogen-xhigh": "gemini-4-hydrogen-xhigh",
	})

	for _, model := range []string{
		"gemini-4-neon-low", "gemini-4-neon-medium", "gemini-4-neon-high", "gemini-4-neon-xhigh",
		"gemini-4-carbon-low", "gemini-4-carbon-medium", "gemini-4-carbon-high", "gemini-4-hydrogen-xhigh",
	} {
		t.Run(model, func(t *testing.T) {
			require.True(t, hasGeminiThinkingVariantSuffix(model))
			for _, body := range []string{
				``,
				`{"generationConfig":{"thinkingConfig":{"thinkingLevel":"low"}}}`,
				`{"generationConfig":{"thinkingConfig":{"thinkingLevel":"high"}}}`,
				`{"generationConfig":{"thinkingConfig":{"thinkingBudget":-1}}}`,
			} {
				require.Equal(t, model,
					svc.getMappedModelForThinkingLevel(account, model, geminiThinkingLevelFromBody([]byte(body))))
			}
		})
	}

	t.Run("bare neon still resolves through the tier catalog", func(t *testing.T) {
		require.Equal(t, "gemini-4-neon-medium", svc.getMappedModelForThinkingLevel(account, "gemini-4-neon", "medium"))
		// 裸名解析不会因为目录里有 -xhigh 而主动升档。
		require.Equal(t, "gemini-4-neon-high", svc.getMappedModelForThinkingLevel(account, "gemini-4-neon", "high"))
	})
}

func TestTrimGeminiThinkingTierSuffix(t *testing.T) {
	tests := []struct {
		model    string
		wantBase string
		wantOK   bool
	}{
		{"gemini-4-neon-xhigh", "gemini-4-neon", true},
		{"gemini-4-neon-high", "gemini-4-neon", true},
		{"gemini-4-carbon-medium", "gemini-4-carbon", true},
		{"gemini-3.8-flash-tiered", "gemini-3.8-flash", true},
		{"Gemini-4-Neon-HIGH", "Gemini-4-Neon", true},
		{"gemini-4-neon", "gemini-4-neon", false},
		{"gemini-2.5-flash-lite", "gemini-2.5-flash-lite", false},
		{"-high", "-high", false},
	}
	for _, tt := range tests {
		t.Run(tt.model, func(t *testing.T) {
			base, ok := trimGeminiThinkingTierSuffix(tt.model)
			require.Equal(t, tt.wantOK, ok)
			require.Equal(t, tt.wantBase, base)
		})
	}
	require.True(t, geminiModelNameCarriesThinkingTier(" gemini-4-neon-xhigh "))
	require.False(t, geminiModelNameCarriesThinkingTier("gemini-4-carbon"))
}

func newAntigravityAccountWithMapping(mapping map[string]string) *Account {
	mappingAny := make(map[string]any, len(mapping))
	for k, v := range mapping {
		mappingAny[k] = v
	}
	return &Account{
		ID:       1,
		Name:     "ag",
		Platform: PlatformAntigravity,
		Credentials: map[string]any{
			"model_mapping": mappingAny,
		},
	}
}
