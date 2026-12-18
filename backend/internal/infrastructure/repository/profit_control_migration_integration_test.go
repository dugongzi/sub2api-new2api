//go:build integration

package repository

import (
	"context"
	"crypto/sha256"
	"fmt"
	"testing"

	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/pgsql"
	dbmigrations "github.com/DR-lin-eng/sub2api-no2api/migrations"
	"github.com/stretchr/testify/require"
)

func TestMigration199ProfitControlInvalidationReplay(t *testing.T) {
	tx := testTx(t)
	ctx := context.Background()
	exec := func(query string, args ...any) {
		t.Helper()
		_, err := tx.ExecContext(ctx, query, args...)
		require.NoError(t, err)
	}
	var groupID, otherGroupID, userID int64
	require.NoError(t, tx.QueryRowContext(ctx, `INSERT INTO groups(name) VALUES ('w193-group') RETURNING id`).Scan(&groupID))
	require.NoError(t, tx.QueryRowContext(ctx, `INSERT INTO groups(name) VALUES ('w193-other') RETURNING id`).Scan(&otherGroupID))
	require.NoError(t, tx.QueryRowContext(ctx, `INSERT INTO users(email,password_hash) VALUES ('w193@example.test','fixture') RETURNING id`).Scan(&userID))
	exec(`INSERT INTO api_keys (user_id, group_id, name, key, deleted_at) VALUES
        ($1,$2,'active','w193-a',NULL), ($1,$2,'second','w193-b',NULL),
        ($1,$2,'deleted','w193-deleted',now()), ($1,$2,'empty','',NULL),
        ($1,$3,'other','w193-other',NULL)`, userID, groupID, otherGroupID)

	// Observe only events from this transaction, including unexpected hashes.
	var lastID int64
	require.NoError(t, tx.QueryRowContext(ctx, `SELECT coalesce(max(id),0) FROM auth_cache_invalidation_outbox`).Scan(&lastID))
	checkEvents := func(step string, expected ...string) {
		t.Helper()
		var hashes []string
		require.NoError(t, tx.QueryRowContext(ctx, `SELECT coalesce(max(id),$1), coalesce(array_agg(cache_key::text),'{}')
            FROM auth_cache_invalidation_outbox WHERE id > $1 AND xmin = pg_current_xact_id()::xid`, lastID).Scan(&lastID, pgsql.Array(&hashes)))
		require.ElementsMatch(t, expected, hashes, step)
	}
	live := []string{fmt.Sprintf("%x", sha256.Sum256([]byte("w193-a"))), fmt.Sprintf("%x", sha256.Sum256([]byte("w193-b")))}
	for _, file := range []string{"198_group_profit_control.sql", "199_group_profit_control_auth_cache_invalidation.sql"} {
		sql, err := dbmigrations.FS.ReadFile(file)
		require.NoError(t, err)
		for range 2 {
			exec(string(sql))
		}
		checkEvents(file)
	}
	for _, assignment := range []string{
		"profit_control_enabled = true", "profit_min_margin = 0.1250", "profit_safety_buffer = 0.0250",
		"rate_multiplier = 1.2500", "deleted_at = TIMESTAMPTZ '2026-01-01 00:00:00Z'", "deleted_at = NULL",
	} {
		query := "UPDATE groups SET " + assignment + " WHERE id = $1"
		exec(query, groupID)
		checkEvents(assignment, live...)
		exec(query, groupID)
		checkEvents("repeat " + assignment)
	}
	exec(`UPDATE groups SET description='cosmetic' WHERE id=$1`, groupID)
	checkEvents("cosmetic update")
}
