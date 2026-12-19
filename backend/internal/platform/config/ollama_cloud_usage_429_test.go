//go:build unit

package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestLoadOllamaCloudUsage429Cooldown(t *testing.T) {
	for _, testCase := range []struct {
		name    string
		yaml    string
		env     string
		enabled bool
	}{
		{name: "default"},
		{name: "env_true", env: "true", enabled: true},
		{name: "env_false", env: "false"},
		{name: "yaml_true", yaml: "true", enabled: true},
		{name: "env_overrides_yaml", yaml: "true", env: "false"},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			resetViperWithJWTSecret(t)
			t.Chdir(t.TempDir())
			t.Setenv("GATEWAY_OLLAMA_CLOUD_USAGE_429_COOLDOWN", testCase.env)
			if testCase.yaml != "" {
				configPath := filepath.Join(t.TempDir(), "config.yaml")
				require.NoError(t, os.WriteFile(configPath, []byte("gateway:\n  ollama_cloud_usage_429_cooldown: "+testCase.yaml+"\n"), 0600))
				t.Setenv("CONFIG_FILE", configPath)
			}
			cfg, err := Load()
			require.NoError(t, err)
			require.Equal(t, testCase.enabled, cfg.Gateway.OllamaCloudUsage429Cooldown)
		})
	}
}
