package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// W request_log_retention_test.go:15-80. A failed read never authorizes cleanup.
func TestRequestRetentionOverrideCleanup(t *testing.T) {
	for _, tt := range []struct {
		name, raw string
		wantCalls int
	}{
		{"forever", `{"request_retention_days":0}`, 0},
		{"longer than dedup", `{"request_retention_days":730}`, 1},
		{"invalid", `{"request_retention_days":-1}`, 0},
		{"out of range", `{"request_retention_days":3651}`, 0},
		{"bad JSON", `{`, 0},
		{"disabled aggregation with legacy settings", `{"retention_days":30}`, 0},
	} {
		t.Run(tt.name, func(t *testing.T) {
			repo := &retentionCutoffRepo{}
			settings := newRuntimeSettingRepoStub()
			settings.values[SettingKeyOpsRuntimeLogConfig] = tt.raw
			svc := &DashboardAggregationService{repo: repo, settingRepo: settings}
			now := time.Date(2026, 7, 15, 12, 0, 0, 0, time.UTC)
			svc.cleanupRetention(context.Background(), now, true)
			require.Equal(t, tt.wantCalls, repo.cleanupUsageCalls)
			require.Equal(t, tt.wantCalls, repo.cleanupDedupCalls)
			if tt.wantCalls != 0 {
				require.Equal(t, GroupUsageTodayStart(now.AddDate(0, 0, -730)), repo.lastUsageCutoff)
				require.False(t, repo.dedupCutoff.After(repo.lastUsageCutoff))
			}
		})
	}
	t.Run("unavailable settings", func(t *testing.T) {
		repo := &retentionCutoffRepo{}
		settings := newRuntimeSettingRepoStub()
		settings.getValueFn = func(string) (string, error) { return "", errors.New("offline") }
		svc := &DashboardAggregationService{repo: repo, settingRepo: settings}
		svc.maybeCleanupRetention(context.Background(), time.Now())
		require.Equal(t, 0, repo.cleanupUsageCalls)
		require.Equal(t, 0, repo.cleanupDedupCalls)
		require.Nil(t, svc.lastRetentionCleanup.Load())
	})
}

type retentionCutoffRepo struct {
	dashboardAggregationRepoTestStub
	dedupCutoff time.Time
}

func (r *retentionCutoffRepo) CleanupUsageBillingDedup(ctx context.Context, cutoff time.Time) error {
	r.dedupCutoff = cutoff
	return r.dashboardAggregationRepoTestStub.CleanupUsageBillingDedup(ctx, cutoff)
}
