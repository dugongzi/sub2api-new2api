//go:build unit

package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

type groupRPMCache struct {
	RPMCache
	counts map[int64]int
	ids    []int64
}

func (c *groupRPMCache) GetRPMBatch(_ context.Context, ids []int64) (map[int64]int, error) {
	c.ids = ids
	return c.counts, nil
}

func newGatewayLimitFixture(tb testing.TB, accounts []Account) (*GatewayService, *groupRPMCache) {
	tb.Helper()
	cache := newSchedulerV2CacheStub()
	cache.state = SchedulerEngineState{
		Engine: SchedulerEngineV2, Status: SchedulerEngineStatusActive,
		CandidateLimit: len(accounts), ScanLimit: len(accounts),
	}
	bucket := SchedulerBucket{Platform: PlatformAnthropic, Mode: SchedulerModeMixed}
	token, err := cache.CaptureBucketWriteToken(tb.Context(), bucket)
	require.NoError(tb, err)
	require.NoError(tb, cache.SetCandidateIndex(tb.Context(), bucket, token, accounts))
	rpm := &groupRPMCache{counts: map[int64]int{1: 50, 2: 0, 3: 0}}
	return &GatewayService{
		cfg:               testConfig(),
		schedulerSnapshot: NewSchedulerSnapshotService(cache, nil, nil, nil, nil),
		sessionLimitCache: &sessionLimitCacheHotpathStub{batchData: map[int64]float64{1: 0, 2: 200, 3: 0}},
		usageLogRepo:      &usageLogWindowBatchRepoStub{},
		rpmCache:          rpm,
	}, rpm
}

func TestGatewayCandidatePageChecksBothLimits(t *testing.T) {
	var accounts []Account
	for _, id := range []int64{1, 2, 3, 4} {
		account := schedulerScenarioAccount(id, PlatformAnthropic, AccountTypeOAuth, int(id), nil)
		account.Extra = map[string]any{"window_cost_limit": 100.0, "base_rpm": 10}
		accounts = append(accounts, account)
	}
	accounts[2].Type = AccountTypeSetupToken
	accounts[3].Type = AccountTypeAPIKey
	svc, rpm := newGatewayLimitFixture(t, accounts)
	ctx := svc.withGatewaySchedulerCandidateFilter(t.Context(), PlatformAnthropic, true, "")
	got, _, err := svc.listSchedulableAccounts(ctx, nil, PlatformAnthropic, false)
	require.NoError(t, err)
	require.Equal(t, []int64{1, 2, 3}, rpm.ids)
	require.Len(t, got, 2)
	require.Equal(t, int64(3), got[0].ID)
	require.Equal(t, int64(4), got[1].ID)
}
