//go:build unit

package service

import (
	"context"
	"testing"
	"time"

	"github.com/DR-lin-eng/sub2api-no2api/internal/platform/config"
	"github.com/stretchr/testify/require"
)

func TestGatewaySelectAccountForModelWithExclusions_QuotaFilteredSticky(t *testing.T) {
	const groupID int64 = 889340
	const session = "grok-quota-filtered-sticky"
	const model = "grok-4.6"
	group := &Group{ID: groupID, Platform: PlatformGrok, Status: StatusActive, RequirePrivacySet: true}
	accounts := grokSchedulerTeamAccounts(groupID, session)[:2]
	for i := range accounts {
		accounts[i].ID = groupID + int64(i)
		accounts[i].AccountGroups = []AccountGroup{{GroupID: groupID}}
	}
	accounts[0].Credentials["plan_type"] = "free"
	accounts[1].Credentials["plan_type"] = "pro"
	cfg := &config.Config{}
	cfg.Gateway.Grok.FreeQuotaSoftGateEnabled = true
	cfg.Gateway.Grok.FreeQuotaTokenLimit = 100
	cfg.Gateway.Grok.FreeQuotaSoftGatePercent = 95
	cfg.Gateway.Grok.FreeQuotaWindowHours = 24
	gatewayGrokFreeQuotaGateCache.Store(accounts[0].ID, grokFreeQuotaGateCacheEntry{checkedAt: time.Now(), known: true, tokens: 95})
	t.Cleanup(func() { gatewayGrokFreeQuotaGateCache.Delete(accounts[0].ID) })
	for _, tc := range []struct {
		name     string
		excluded map[int64]struct{}
	}{
		{name: "falls back to healthy account"},
		{name: "no candidates", excluded: map[int64]struct{}{accounts[1].ID: {}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cache := &schedulerTestGatewayCache{sessionBindings: map[string]int64{session: accounts[0].ID}}
			svc := &GatewayService{
				cfg: cfg, cache: cache, usageLogRepo: &grokQuotaUsageLogRepo{},
				groupRepo:   &mockGroupRepoForGateway{groups: map[int64]*Group{groupID: group}},
				accountRepo: schedulerGroupAwareOpenAIAccountRepo{schedulerTestOpenAIAccountRepo{accounts: accounts}},
			}
			selected, err := svc.SelectAccountForModelWithExclusions(context.Background(), &group.ID, session, model, tc.excluded)
			if tc.excluded != nil {
				require.ErrorIs(t, err, ErrNoAvailableAccounts)
				require.Nil(t, selected)
				return
			}
			require.NoError(t, err)
			require.NotNil(t, selected)
			require.Equal(t, accounts[1].ID, selected.ID)
			require.Equal(t, selected.ID, cache.sessionBindings[session])
		})
	}
}
