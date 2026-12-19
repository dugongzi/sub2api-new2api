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
	require.True(t, cfg.Pricing.DeriveLongContextFromCatalog)

	viper.Set("pricing.override_file", "custom-prices.json")
	viper.Set("pricing.derive_long_context_from_catalog", false)
	require.NoError(t, viper.Unmarshal(&cfg))
	require.Equal(t, "custom-prices.json", cfg.Pricing.OverrideFile)
	require.False(t, cfg.Pricing.DeriveLongContextFromCatalog)
}
