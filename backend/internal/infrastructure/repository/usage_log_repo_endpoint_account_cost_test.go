package repository

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	_ "modernc.org/sqlite"
)

// Exercise the production SQL with distinct billed, standard and account costs.
func TestEndpointAccountCostBySource(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	db.SetMaxOpenConns(1)
	_, err = db.Exec(`CREATE TABLE usage_logs (account_id INTEGER, user_id INTEGER, inbound_endpoint TEXT, upstream_endpoint TEXT,
 total_cost REAL, actual_cost REAL, account_stats_cost REAL, account_rate_multiplier REAL, created_at DATETIME,
 input_tokens INTEGER DEFAULT 0, output_tokens INTEGER DEFAULT 0, cache_creation_tokens INTEGER DEFAULT 0, cache_read_tokens INTEGER DEFAULT 0, duration_ms INTEGER)`)
	require.NoError(t, err)
	now := time.Now().UTC()
	start, end := now.Add(-time.Hour), now.Add(time.Hour)
	_, err = db.Exec(`INSERT INTO usage_logs (account_id,user_id,inbound_endpoint,upstream_endpoint,total_cost,actual_cost,account_stats_cost,account_rate_multiplier,created_at) VALUES
 (1,2,'a','x',10,4,2,3,?), (1,2,'a','y',7,1,NULL,NULL,?), (1,2,'b','x',5,2,0,3,?), (1,2,'b','z',3,1,NULL,0,?), (9,2,'c','other',99,99,99,1,?)`, now, now, now, now, now)
	require.NoError(t, err)
	repo := &usageLogRepository{sql: db}
	ctx := context.Background()
	check := func(rows []EndpointStat, want map[string]float64) {
		t.Helper()
		got := map[string]float64{}
		for _, r := range rows {
			require.NotNil(t, r.AccountCost)
			got[r.Endpoint] = *r.AccountCost
		}
		require.Equal(t, want, got)
	}
	for _, userID := range []int64{0, 2} {
		stats, err := repo.GetStatsWithFilters(ctx, UsageLogFilters{AccountID: 1, UserID: userID})
		require.NoError(t, err)
		require.Equal(t, 13., *stats.TotalAccountCost)
		require.Equal(t, 8., stats.TotalActualCost)
		check(stats.Endpoints, map[string]float64{"a": 13, "b": 0})
		check(stats.UpstreamEndpoints, map[string]float64{"x": 6, "y": 7, "z": 0})
		check(stats.EndpointPaths, map[string]float64{"a -> x": 6, "a -> y": 7, "b -> x": 0, "b -> z": 0})
		inbound, err := repo.GetEndpointStatsWithFilters(ctx, start, end, userID, 0, 1, 0, "", nil, nil, nil)
		require.NoError(t, err)
		check(inbound, map[string]float64{"a": 13, "b": 0})
		upstream, err := repo.GetUpstreamEndpointStatsWithFilters(ctx, start, end, userID, 0, 1, 0, "", nil, nil, nil)
		require.NoError(t, err)
		check(upstream, map[string]float64{"x": 6, "y": 7, "z": 0})
		wantActual := 5.
		if userID == 0 {
			wantActual = 13
		} // L historically displays account cost on account-only endpoint reports.
		for _, rows := range [][]EndpointStat{stats.Endpoints, inbound} {
			for _, r := range rows {
				if r.Endpoint == "a" {
					require.Equal(t, wantActual, r.ActualCost)
					require.Equal(t, 17., r.Cost)
				}
			}
		}
	}
}
