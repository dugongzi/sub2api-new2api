package config

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestValidatePluginsBounds(t *testing.T) {
	const gib = 1 << 30
	for _, tc := range []struct {
		name         string
		upload, size int64
		timeout      int
		wantField    string
	}{
		{"minimum inclusive", 1, 1, 1, ""},
		{"maximum inclusive", gib, 2 * gib, 120, ""},
		{"zero upload", 0, 1, 1, "plugins.max_upload_bytes"},
		{"negative upload", -1, 1, 1, "plugins.max_upload_bytes"},
		{"upload over limit", gib + 1, 2 * gib, 1, "plugins.max_upload_bytes"},
		{"expanded smaller than upload", 2, 1, 1, "plugins.max_uncompressed_bytes"},
		{"expanded over limit", 1, 2*gib + 1, 1, "plugins.max_uncompressed_bytes"},
		{"zero timeout", 1, 1, 0, "plugins.start_timeout_seconds"},
		{"timeout over limit", 1, 1, 121, "plugins.start_timeout_seconds"},
		{"upload checked first", 0, -1, 0, "plugins.max_upload_bytes"},
		{"expanded size checked before timeout", 2, 1, 0, "plugins.max_uncompressed_bytes"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := Config{Plugins: PluginConfig{MaxUploadBytes: tc.upload, MaxUncompressedBytes: tc.size, StartTimeoutSeconds: tc.timeout}}
			err := validatePlugins(&cfg)
			if tc.wantField == "" {
				require.NoError(t, err)
				return
			}
			require.ErrorContains(t, err, tc.wantField)
		})
	}
}

func TestLoadPluginSecurityDefaultsAndValidation(t *testing.T) {
	resetViperWithJWTSecret(t)
	t.Chdir(t.TempDir())
	for _, key := range []string{"DATA_DIR", "ALLOW_UNSIGNED", "TRUSTED_PUBLISHERS", "MAX_UPLOAD_BYTES", "MAX_UNCOMPRESSED_BYTES", "START_TIMEOUT_SECONDS"} {
		t.Setenv("PLUGINS_"+key, "")
	}
	cfg, err := Load()
	require.NoError(t, err)
	require.Empty(t, cfg.Plugins.DataDir)
	require.False(t, cfg.Plugins.AllowUnsigned)
	require.Empty(t, cfg.Plugins.TrustedPublishers)
	require.EqualValues(t, 128<<20, cfg.Plugins.MaxUploadBytes)
	require.EqualValues(t, 256<<20, cfg.Plugins.MaxUncompressedBytes)
	require.Equal(t, 15, cfg.Plugins.StartTimeoutSeconds)
	cfg.Plugins.StartTimeoutSeconds = 0
	require.ErrorContains(t, cfg.Validate(), "plugins.start_timeout_seconds")
}
