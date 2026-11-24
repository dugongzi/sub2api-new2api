package migrations

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCommandCodeClinePlatformMigrationOnlyWidensChecks(t *testing.T) {
	content, err := FS.ReadFile("273_add_command_code_cline_platforms.sql")
	require.NoError(t, err)
	sql := strings.Join(strings.Fields(string(content)), " ")

	for _, constraint := range []string{
		"user_platform_quotas_platform_check",
		"composite_model_routes_target_platform_check",
	} {
		require.Contains(t, sql, constraint)
	}
	require.Contains(t, sql, "'command_code'")
	require.Contains(t, sql, "'cline'")
	// 渠道监控枚举本轮不放宽，避免前后端能力不一致。
	require.NotContains(t, sql, "channel_monitors_provider_check")
	require.NotContains(t, strings.ToUpper(sql), "DROP TABLE")
	require.NotContains(t, strings.ToUpper(sql), "DROP COLUMN")
	require.NotContains(t, strings.ToUpper(sql), "UPDATE ")
}
