//go:build unit

package config

import (
	"testing"

	"github.com/spf13/viper"
	"github.com/stretchr/testify/require"
)

func TestSimpleModeGroupSeeding(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)
	setRuntimeDefaults()
	var cfg Config
	require.NoError(t, viper.Unmarshal(&cfg))
	require.True(t, cfg.SimpleMode.AutoCreateDefaultGroups)
	viper.Set("simple_mode.auto_create_default_groups", false)
	require.NoError(t, viper.Unmarshal(&cfg))
	require.False(t, cfg.SimpleMode.AutoCreateDefaultGroups)
}
