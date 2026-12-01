//go:build integration

package repository

import (
	"testing"

	dbmigrations "github.com/DR-lin-eng/sub2api-no2api/migrations"
	"github.com/stretchr/testify/require"
)

func TestGeminiImageGroupsMigrationReplay(t *testing.T) {
	tx := testTx(t)
	ctx := t.Context()
	// Shadow the real groups table, so RowsAffected measures only the fixture.
	_, err := tx.ExecContext(ctx, `CREATE TEMP TABLE groups (LIKE public.groups INCLUDING DEFAULTS) ON COMMIT DROP`)
	require.NoError(t, err)
	_, err = tx.ExecContext(ctx, `INSERT INTO groups (name, platform, allow_image_generation)
		SELECT platform || enabled::text, platform, enabled
		FROM unnest(ARRAY['gemini','antigravity','composite','openai']) AS platform
		CROSS JOIN (VALUES (false), (true)) AS flags(enabled)`)
	require.NoError(t, err)

	migration, err := dbmigrations.FS.ReadFile("250_enable_gemini_image_generation_groups.sql")
	require.NoError(t, err)
	for _, wantAffected := range []int64{2, 0} {
		result, err := tx.ExecContext(ctx, string(migration))
		require.NoError(t, err)
		affected, err := result.RowsAffected()
		require.NoError(t, err)
		require.Equal(t, wantAffected, affected)
		var correctRows int
		err = tx.QueryRowContext(ctx, `SELECT count(*) FROM groups WHERE allow_image_generation =
			(platform IN ('gemini','antigravity') OR name = platform || 'true')`).Scan(&correctRows)
		require.NoError(t, err)
		require.Equal(t, 8, correctRows)
	}
}
