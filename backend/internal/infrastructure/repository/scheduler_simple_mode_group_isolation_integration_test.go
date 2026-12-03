//go:build integration

package repository

import (
	"github.com/DR-lin-eng/sub2api-no2api/internal/application/service"
	"github.com/DR-lin-eng/sub2api-no2api/internal/platform/config"
	"github.com/stretchr/testify/require"
	"testing"
)

func TestSimpleModeGroupIsolationSnapshotMembership(t *testing.T) {
	tx := testEntTx(t)
	client := tx.Client()
	ctx := t.Context()
	repo := newAccountRepositoryWithSQL(client, tx, nil)
	cache := NewSchedulerCache(testRedis(t))
	bound := mustCreateGroup(t, client, &service.Group{Name: "isolation-bound"})
	foreign := mustCreateGroup(t, client, &service.Group{Name: "isolation-foreign"})
	ids := make([]int64, 0, 3)
	for _, groupID := range []int64{0, bound.ID, foreign.ID} {
		a := mustCreateAccount(t, client, &service.Account{Name: "snapshot member", Platform: service.PlatformOpenAI})
		if groupID > 0 {
			mustBindAccountToGroup(t, client, a.ID, groupID, 1)
		}
		ids = append(ids, a.ID)
	}
	for _, tc := range []struct {
		name     string
		isolated bool
		groupID  *int64
		want     []int64
	}{
		{"shared", false, &bound.ID, ids}, {"isolated-unbound-after-shared", true, nil, ids[:1]}, {"isolated-bound", true, &bound.ID, ids[1:2]},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := &config.Config{RunMode: config.RunModeSimple, SimpleMode: config.SimpleModeConfig{GroupIsolation: tc.isolated}}
			cfg.Gateway.Scheduling.DbFallbackEnabled = true
			svc := service.NewSchedulerSnapshotService(cache, nil, repo, nil, cfg)
			for range 2 {
				accounts, _, err := svc.ListSchedulableAccounts(ctx, tc.groupID, service.PlatformOpenAI, false)
				require.NoError(t, err)
				var actual []int64
				for _, account := range accounts {
					actual = append(actual, account.ID)
				}
				require.ElementsMatch(t, tc.want, actual)
			}
		})
	}
}
