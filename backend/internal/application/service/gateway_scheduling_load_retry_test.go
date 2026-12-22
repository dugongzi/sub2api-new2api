//go:build unit

package service

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

type selectionSlotRecorder struct {
	mockConcurrencyCache
	attempts []int64
	released []int64
}

func (r *selectionSlotRecorder) AcquireAccountSlot(_ context.Context, id int64, _ int, _ string) (bool, error) {
	r.attempts = append(r.attempts, id)
	return r.acquireResults[id], nil
}

func (r *selectionSlotRecorder) ReleaseAccountSlot(_ context.Context, id int64, _ string) error {
	r.released = append(r.released, id)
	return nil
}

func gatewayLoadFixture(count int, slots *selectionSlotRecorder) *GatewayService {
	repo := &mockAccountRepoForPlatform{accounts: make([]Account, count)}
	for i := range repo.accounts {
		repo.accounts[i] = Account{
			ID: int64(i + 1), Platform: PlatformAnthropic, Type: AccountTypeAPIKey,
			Priority: i + 1, Concurrency: 1, Status: StatusActive, Schedulable: true,
		}
	}
	cfg := testConfig()
	cfg.Gateway.Scheduling.LoadBatchEnabled = true
	return &GatewayService{
		cfg:                cfg,
		accountRepo:        repo,
		cache:              &mockGatewayCacheForPlatform{sessionBindings: map[string]int64{"held": 1}},
		concurrencyService: NewConcurrencyService(slots),
	}
}

func TestGatewayLoadSelectionRetriesWithoutReusingExcludedStickyOrBusySlots(t *testing.T) {
	slots := &selectionSlotRecorder{}
	slots.acquireResults = map[int64]bool{5: true}
	svc := gatewayLoadFixture(8, slots)
	excluded := map[int64]struct{}{1: {}, 3: {}}
	got, err := svc.SelectAccountWithLoadAwareness(t.Context(), nil, "held", "", excluded, "", 0)
	require.NoError(t, err)
	require.True(t, got.Acquired)
	require.Equal(t, int64(5), got.Account.ID)
	require.Equal(t, []int64{2, 4, 5}, slots.attempts)
	require.Equal(t, map[int64]struct{}{1: {}, 3: {}}, excluded)
	require.Empty(t, slots.released)
	got.ReleaseFunc()
	require.Equal(t, []int64{5}, slots.released)
}

func TestGatewayLoadSelectionWaitKeepsSaturatedCandidates(t *testing.T) {
	slots := &selectionSlotRecorder{}
	slots.loadMap = map[int64]*AccountLoadInfo{1: {AccountID: 1, LoadRate: 100}}
	slots.skipDefaultLoad = true
	svc := gatewayLoadFixture(6, slots)
	got, err := svc.SelectAccountWithLoadAwareness(t.Context(), nil, "", "", nil, "", 0)
	require.NoError(t, err)
	require.False(t, got.Acquired)
	require.Equal(t, []int64{2, 3, 4, 5, 6}, slots.attempts)
	require.NotNil(t, got.WaitPlan)
	require.Equal(t, int64(1), got.WaitPlan.AccountID)
	require.Empty(t, slots.released)
}

type rejectThirdSession struct{ SessionLimitCache }

func (rejectThirdSession) RegisterSession(_ context.Context, id int64, _ string, _ int, _ time.Duration) (bool, error) {
	return id != 3, nil
}

func TestGatewayLoadSelectionReleasesRejectedRetryBeforeBinding(t *testing.T) {
	slots := &selectionSlotRecorder{}
	slots.acquireResults = map[int64]bool{3: true, 4: true, 5: true}
	svc := gatewayLoadFixture(5, slots)
	svc.sessionLimitCache = rejectThirdSession{}
	repo, ok := svc.accountRepo.(*mockAccountRepoForPlatform)
	require.True(t, ok)
	accounts := repo.accounts
	for i := range accounts {
		accounts[i].Type = AccountTypeOAuth
		accounts[i].Extra = map[string]any{"max_sessions": 2}
	}
	got, err := svc.SelectAccountWithLoadAwareness(t.Context(), nil, "fresh", "", nil, "", 0)
	require.NoError(t, err)
	require.True(t, got.Acquired)
	require.Equal(t, []int64{1, 2, 3, 4}, slots.attempts)
	require.Equal(t, []int64{3}, slots.released)
	bound, err := svc.cache.GetSessionAccountID(t.Context(), 0, "fresh")
	require.NoError(t, err)
	require.Equal(t, int64(4), bound)
	got.ReleaseFunc()
	require.Equal(t, []int64{3, 4}, slots.released)
}
