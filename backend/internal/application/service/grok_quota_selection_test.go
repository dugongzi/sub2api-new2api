//go:build unit

package service

import (
	"context"
	"net/http"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/DR-lin-eng/sub2api-no2api/internal/platform/config"
	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/usagestats"
	"github.com/stretchr/testify/require"
)

func TestGrokFreeQuotaRefreshPublishesBeforeNextSelection(t *testing.T) {
	for _, queryFails := range []bool{false, true} {
		name := "over_limit"
		if queryFails {
			name = "query_failure"
		}
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				cfg := &config.Config{}
				cfg.Gateway.Grok.FreeQuotaSoftGateEnabled = true
				cfg.Gateway.Grok.FreeQuotaTokenLimit = 100
				cfg.Gateway.Grok.FreeQuotaSoftGatePercent = 95
				cfg.Gateway.Grok.FreeQuotaWindowHours = 24
				usage := &grokQuotaUsageLogRepo{stats: &usagestats.AccountStats{Tokens: 95}}
				if queryFails {
					usage.err = context.DeadlineExceeded
				}
				cache := &sync.Map{}
				defer freeQuotaRefreshInFlight.Delete(cache)
				accounts := []Account{{ID: 1, Platform: PlatformGrok, Type: AccountTypeOAuth, Credentials: map[string]any{"plan_type": "free"}}}
				selectAccounts := func() []Account {
					return filterGrokFreeQuotaAccountsCore(context.Background(), cfg, usage, cache, accounts)
				}
				require.Equal(t, accounts, selectAccounts(), "a cache miss fails open")
				// Both cache publication and deferred refresh cleanup finish before the next selection.
				synctest.Wait()
				if queryFails {
					require.Equal(t, accounts, selectAccounts())
				} else {
					require.Empty(t, selectAccounts())
				}
				synctest.Wait()
				require.Equal(t, 1, usage.calls)
			})
		})
	}
}

func TestGrokRollingQuotaSelection(t *testing.T) {
	ctx := context.Background()
	group := int64(889300)
	accounts := grokSchedulerTeamAccounts(group, "rolling-quota")[:2]
	for i := range accounts {
		accounts[i].ID = group + int64(i)
		accounts[i].Credentials["plan_type"] = "free"
	}
	accounts[1].Credentials["plan_type"] = "pro"
	repo := schedulerGroupAwareOpenAIAccountRepo{schedulerTestOpenAIAccountRepo{accounts: accounts}}
	cfg := &config.Config{}
	cfg.Gateway.Grok.FreeQuotaSoftGateEnabled = true
	cfg.Gateway.Grok.FreeQuotaTokenLimit = 100
	cfg.Gateway.Grok.FreeQuotaSoftGatePercent = 95
	cfg.Gateway.Grok.FreeQuotaWindowHours = 24
	entry := grokFreeQuotaGateCacheEntry{checkedAt: time.Now(), known: true, tokens: 95}
	usage := &grokQuotaUsageLogRepo{}
	t.Run("gateway", func(t *testing.T) {
		gatewayGrokFreeQuotaGateCache.Store(group, entry)
		defer gatewayGrokFreeQuotaGateCache.Delete(group)
		svc := &GatewayService{cfg: cfg, accountRepo: repo, usageLogRepo: usage}
		list, _, err := svc.listSchedulableAccounts(ctx, &group, PlatformGrok, true)
		require.NoError(t, err)
		require.Len(t, list, 1)
		require.Equal(t, accounts[1].ID, list[0].ID)
		sticky, err := svc.getSchedulableAccount(ctx, group)
		require.NoError(t, err)
		require.Nil(t, sticky)
	})
	for _, advanced := range []string{"true", "false"} {
		t.Run("advanced_"+advanced, func(t *testing.T) {
			resetOpenAIAdvancedSchedulerSettingCacheForTest()
			openaiGrokFreeQuotaGateCache.Store(group, entry)
			defer openaiGrokFreeQuotaGateCache.Delete(group)
			const hash = "rolling-quota-recheck"
			cache := &schedulerTestGatewayCache{sessionBindings: map[string]int64{"openai:" + hash: group}}
			acquired, released := []int64{}, []int64{}
			svc := &OpenAIGatewayService{cfg: cfg, accountRepo: repo, usageLogRepo: usage, cache: cache, rateLimitService: newOpenAIAdvancedSchedulerRateLimitService(advanced), concurrencyService: NewConcurrencyService(schedulerTestConcurrencyCache{acquiredIDs: &acquired, releasedIDs: &released})}
			selectAccount := func(excluded map[int64]struct{}) (*AccountSelectionResult, error) {
				r, _, err := svc.SelectAccountWithSchedulerForCapability(ctx, &group, "", hash, "grok-4.6", excluded, OpenAIUpstreamTransportAny, OpenAIEndpointCapabilityChatCompletions, false, false, false, PlatformGrok)
				return r, err
			}
			r, err := selectAccount(nil)
			require.NoError(t, err)
			require.Equal(t, accounts[1].ID, r.Account.ID)
			require.Equal(t, []int64{accounts[1].ID}, acquired)
			require.NotNil(t, r.ReleaseFunc)
			r.ReleaseFunc()
			require.Equal(t, acquired, released)
			_, err = selectAccount(map[int64]struct{}{accounts[1].ID: {}})
			require.ErrorIs(t, err, ErrNoAvailableAccounts)
		})
	}
}

func TestGrokRollingHeaderThreshold(t *testing.T) {
	ctx := context.Background()
	repo := &grokQuotaAccountRepo{}
	rl, pauses := newRateLimitServiceForThresholdTest(t, `{"grok":90}`)
	t.Cleanup(resetAccountSchedulingThresholdsCache)
	svc := &OpenAIGatewayService{accountRepo: repo, rateLimitService: rl}
	account := &Account{ID: 889320, Platform: PlatformGrok, Type: AccountTypeOAuth, Status: StatusActive, Schedulable: true, Credentials: map[string]any{"team_id": "rolling-header"}}
	hdr := http.Header{}
	hdr.Set("X-Ratelimit-Limit-Requests", "100")
	hdr.Set("X-Ratelimit-Remaining-Requests", "5")
	hdr.Set("X-Ratelimit-Reset-Requests", time.Now().Add(time.Hour).UTC().Format(time.RFC3339))
	svc.updateGrokUsageFromResponse(ctx, account, hdr, http.StatusOK)
	account.Extra = repo.updates[account.ID]
	decision := EvaluateAccountSchedulingThreshold(account, map[string]int{PlatformGrok: 90}, time.Now())
	require.True(t, decision.ShouldPause)
	require.InDelta(t, 95, decision.UsedPercent, .001)
	require.WithinDuration(t, time.Now().Add(time.Hour), *decision.Until, 3*time.Second)
	require.Equal(t, 1, pauses.tempCalls)
}

func TestGrokUpstreamModelQuotaDoesNotCoolTeam(t *testing.T) {
	repo := &grokQuotaAccountRepo{}
	svc := &OpenAIGatewayService{accountRepo: repo}
	account := &Account{ID: 889321, Platform: PlatformGrok, Type: AccountTypeOAuth, Credentials: map[string]any{"team_id": "scoped-quota"}}
	model := "grok-4.6"
	ctx := withGrokTeamRateLimitModel(context.Background(), model)
	svc.handleGrokAccountUpstreamError(ctx, account, http.StatusTooManyRequests, http.Header{"Retry-After": []string{"3600"}}, []byte(`{"error":{"code":"subscription:free-usage-exhausted","message":"Used all the included free usage for model grok-4.6"}}`))
	require.True(t, isGrokModelQuotaBlocked(account.ID, model, time.Now()))
	require.False(t, isGrokModelQuotaBlocked(account.ID, "grok-4.5", time.Now()))
	require.False(t, isGrokTeamModelRateLimited(account, model, time.Now()))
	require.Zero(t, repo.rateLimitedCalls)
	require.Zero(t, repo.tempUnschedCalls)
}

func TestGrokWaitQuotaRevalidation(t *testing.T) {
	ctx := context.Background()
	account := &Account{ID: 889340, Platform: PlatformGrok, Type: AccountTypeOAuth, Credentials: map[string]any{"plan_type": "free"}}
	cfg := &config.Config{}
	cfg.Gateway.Grok.FreeQuotaSoftGateEnabled = true
	cfg.Gateway.Grok.FreeQuotaTokenLimit = 100
	cfg.Gateway.Grok.FreeQuotaSoftGatePercent = 95
	cfg.Gateway.Grok.FreeQuotaWindowHours = 24
	repo := &waitRevalidationStateRepo{state: AccountSchedulingState{Exists: true, Schedulable: true}}
	usage := &grokQuotaUsageLogRepo{}
	for _, openai := range []bool{false, true} {
		name := "gateway"
		stickyKey := "session"
		observations := &gatewayGrokFreeQuotaGateCache
		if openai {
			name = "openai"
			stickyKey = "openai:session"
			observations = &openaiGrokFreeQuotaGateCache
		}
		t.Run(name, func(t *testing.T) {
			defer observations.Delete(account.ID)
			sticky := &stubGatewayCache{sessionBindings: map[string]int64{stickyKey: account.ID}}
			check := (&GatewayService{cfg: cfg, accountRepo: repo, usageLogRepo: usage, cache: sticky}).EnsureAccountSchedulableAfterWait
			if openai {
				check = (&OpenAIGatewayService{cfg: cfg, accountRepo: repo, usageLogRepo: usage, cache: sticky}).EnsureAccountSchedulableAfterWait
			}
			for _, tokens := range []int64{94, 95} {
				observations.Store(account.ID, grokFreeQuotaGateCacheEntry{checkedAt: time.Now(), known: true, tokens: tokens})
				err := check(ctx, nil, "session", account)
				if tokens < 95 {
					require.NoError(t, err)
					require.Equal(t, account.ID, sticky.sessionBindings[stickyKey])
				} else {
					require.ErrorIs(t, err, ErrAccountSchedulingChanged)
					require.NotContains(t, sticky.sessionBindings, stickyKey)
				}
			}
			require.Zero(t, repo.fullReadCalls)
		})
	}
}
