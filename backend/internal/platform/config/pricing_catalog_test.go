//go:build unit

package config

import (
	"testing"

	"github.com/spf13/viper"
	"github.com/stretchr/testify/require"
)

func TestPricingCatalogOptions(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)
	setOperationsDefaults()
	var cfg Config
	require.NoError(t, viper.Unmarshal(&cfg))
	require.Empty(t, cfg.Pricing.OverrideFile)
	require.Empty(t, cfg.Pricing.DeepSeekOffPeakDates)
	require.True(t, cfg.Pricing.DeriveLongContextFromCatalog)
	require.False(t, cfg.Pricing.GeminiLegacyMarginalLongContext)
	require.Equal(t, 1.1, cfg.Pricing.VertexMultiRegionPriceMultiplier)
	viper.Set("pricing.gemini_legacy_marginal_long_context", true)
	viper.Set("pricing.vertex_multi_region_price_multiplier", 1.0)

	viper.Set("pricing.deepseek_off_peak_dates", []string{"2026-10-01"})
	viper.Set("pricing.override_file", "custom-prices.json")
	viper.Set("pricing.derive_long_context_from_catalog", false)
	require.NoError(t, viper.Unmarshal(&cfg))
	require.Equal(t, "custom-prices.json", cfg.Pricing.OverrideFile)
	require.False(t, cfg.Pricing.DeriveLongContextFromCatalog)
	require.True(t, cfg.Pricing.GeminiLegacyMarginalLongContext)
	require.Equal(t, 1.0, cfg.Pricing.VertexMultiRegionPriceMultiplier)
	require.Equal(t, []string{"2026-10-01"}, cfg.Pricing.DeepSeekOffPeakDates)
}
