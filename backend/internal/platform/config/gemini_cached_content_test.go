//go:build unit

package config

import (
	"testing"

	"github.com/spf13/viper"
	"github.com/stretchr/testify/require"
)

func TestGeminiCachedContentConfiguration(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)
	setGatewayDefaults()
	var cfg Config
	require.NoError(t, viper.Unmarshal(&cfg))
	require.True(t, *cfg.Gateway.GeminiCachedContent.Enabled)
	require.True(t, *cfg.Gateway.GeminiCachedContent.StorageBillingEnabled)
	require.Zero(t, cfg.Gateway.GeminiCachedContent.MaxActivePerAPIKey)
	viper.Set("gateway.gemini_cached_content.enabled", false)
	viper.Set("gateway.gemini_cached_content.storage_billing_enabled", false)
	viper.Set("gateway.gemini_cached_content.max_active_per_api_key", 12)
	require.NoError(t, viper.Unmarshal(&cfg))
	require.False(t, *cfg.Gateway.GeminiCachedContent.Enabled)
	require.False(t, *cfg.Gateway.GeminiCachedContent.StorageBillingEnabled)
	require.Equal(t, 12, cfg.Gateway.GeminiCachedContent.MaxActivePerAPIKey)
	require.Equal(t, 86400, cfg.Gateway.GeminiCachedContentMaxTTLSeconds)
}
