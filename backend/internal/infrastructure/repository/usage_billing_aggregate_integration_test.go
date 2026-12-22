//go:build integration

package repository

import (
	"context"
	"testing"
	"time"

	"github.com/DR-lin-eng/sub2api-no2api/internal/application/service"
	"github.com/stretchr/testify/require"
)

func TestQueuedUsageBillingAggregatesBalancesAndRollsBackMissingUser(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	tx, err := integrationDB.BeginTx(ctx, nil)
	require.NoError(t, err)
	defer func() { _ = tx.Rollback() }()
	_, err = tx.ExecContext(ctx, `
		CREATE TEMP TABLE users (
			id bigint PRIMARY KEY, balance numeric NOT NULL, deleted_at timestamptz,
			updated_at timestamptz
		) ON COMMIT DROP;
		INSERT INTO users (id, balance) VALUES (1, 10), (2, 0.5), (3, 7);
		UPDATE users SET deleted_at = NOW() WHERE id = 3;
	`)
	require.NoError(t, err)
	require.NoError(t, applyAggregatedUsageBillingEffects(ctx, tx, []*service.UsageBillingCommand{
		{UserID: 2, BalanceCost: 1.25},
		{UserID: 1, BalanceCost: 0.25},
		{UserID: 1, BalanceCost: 0.5},
	}))
	checkBalances := func() {
		t.Helper()
		var correct bool
		require.NoError(t, tx.QueryRowContext(ctx, `
			SELECT array_agg(balance ORDER BY id) = ARRAY[9.25, -0.75, 7] FROM users
		`).Scan(&correct))
		require.True(t, correct)
	}
	checkBalances()
	for _, missing := range []int64{3, 4} {
		_, err = tx.ExecContext(ctx, "SAVEPOINT before_batch")
		require.NoError(t, err)
		err = deductQueuedUsageBalances(ctx, tx, map[int64]float64{1: 2, missing: 1})
		require.ErrorIs(t, err, service.ErrUserNotFound)
		_, err = tx.ExecContext(ctx, "ROLLBACK TO SAVEPOINT before_batch")
		require.NoError(t, err)
		checkBalances()
	}
}
