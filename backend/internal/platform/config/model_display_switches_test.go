//go:build unit

package config

import (
	"github.com/stretchr/testify/require"
	"testing"
)

func TestModelDisplaySwitches(t *testing.T) {
	for _, value := range []string{"", "false", "true"} {
		t.Run("env_"+value, func(t *testing.T) {
			resetViperWithJWTSecret(t)
			t.Chdir(t.TempDir())
			t.Setenv("GATEWAY_ANTHROPIC_LONG_CONTEXT_MODEL_ALIASES", value)
			t.Setenv("GATEWAY_CODEX_MODEL_SPECIFIC_INSTRUCTIONS", value)
			cfg, err := Load()
			require.NoError(t, err)
			require.Equal(t, value != "false", *cfg.Gateway.AnthropicLongContextModelAliases)
			require.Equal(t, value != "false", *cfg.Gateway.CodexModelSpecificInstructions)
		})
	}
}
