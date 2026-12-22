//go:build integration

package repository

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestOllamaCloudPlatformConstraints(t *testing.T) {
	ctx := context.Background()
	tx, err := integrationDB.BeginTx(ctx, nil)
	require.NoError(t, err)
	defer func() { _ = tx.Rollback() }()
	var validated int
	require.NoError(t, tx.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM pg_constraint WHERE convalidated AND (conrelid, conname) IN (
			('user_platform_quotas'::regclass, 'user_platform_quotas_platform_check'),
			('composite_model_routes'::regclass, 'composite_model_routes_target_platform_check'),
			('channel_monitors'::regclass, 'channel_monitors_provider_check'),
			('channel_monitor_request_templates'::regclass, 'channel_monitor_request_templates_provider_check')
		)
	`).Scan(&validated))
	require.Equal(t, 4, validated)

	// Copy the live CHECKs without FK or sequence dependencies.
	_, err = tx.ExecContext(ctx, `
		CREATE TEMP TABLE test_quota (LIKE user_platform_quotas INCLUDING CONSTRAINTS INCLUDING DEFAULTS) ON COMMIT DROP;
		CREATE TEMP TABLE test_route (LIKE composite_model_routes INCLUDING CONSTRAINTS INCLUDING DEFAULTS) ON COMMIT DROP;
	`)
	require.NoError(t, err)
	for _, query := range []string{
		"INSERT INTO test_quota (id, user_id, platform) VALUES (1, 1, $1)",
		"INSERT INTO test_route (id, group_id, public_model, target_platform) VALUES (1, 1, 'alias', $1)",
	} {
		for _, platform := range []string{
			"anthropic", "openai", "gemini", "antigravity", "grok", "kimi", "zhipu", "deepseek",
			"minimax", "opencode_go", "typesafe", "multimodal", "command_code", "cline", "ollama_cloud",
		} {
			_, err = tx.ExecContext(ctx, query, platform)
			require.NoError(t, err, platform)
		}
		_, err = tx.ExecContext(ctx, "SAVEPOINT invalid_platform")
		require.NoError(t, err)
		_, err = tx.ExecContext(ctx, query, "unknown_platform")
		require.ErrorContains(t, err, "23514")
		_, err = tx.ExecContext(ctx, "ROLLBACK TO SAVEPOINT invalid_platform")
		require.NoError(t, err)
	}
}
