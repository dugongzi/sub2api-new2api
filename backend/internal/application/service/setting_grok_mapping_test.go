package service

import (
	"testing"

	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/xai"
	"github.com/stretchr/testify/require"
)

func TestGrokTextMappingSettingsRefreshAccountDefaults(t *testing.T) {
	original := xai.RuntimeModelMappingOptions()
	t.Cleanup(func() { xai.SetRuntimeModelMappingOptions(original) })
	fallback := &Account{Platform: PlatformGrok}
	explicit := &Account{Platform: PlatformGrok, Credentials: map[string]any{
		"model_mapping": map[string]any{"gpt-*": "grok-pinned"},
	}}
	publishGrokMappingSettings(grokMappingSettings(nil))
	require.Equal(t, "grok-4.6", fallback.GetMappedModel("gpt-client"))
	require.Equal(t, "grok-pinned", explicit.GetMappedModel("gpt-client"))
	publishGrokMappingSettings(grokMappingSettings(map[string]string{
		SettingKeyGrokDefaultTextModel:           " grok-custom ",
		SettingKeyGrokCrossClientModelMapEnabled: "false",
	}))
	require.Equal(t, "grok-custom", fallback.GetMappedModel("grok-latest"))
	require.NotContains(t, fallback.GetModelMapping(), "gpt-*")
	require.Equal(t, "grok-pinned", explicit.GetMappedModel("gpt-client"))
	require.Equal(t, xai.DefaultImagineImageQualityModel, fallback.GetMappedModel("grok-imagine"))
}
