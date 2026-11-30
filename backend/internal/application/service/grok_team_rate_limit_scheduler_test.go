//go:build unit

package service

import (
	"context"
	"testing"
	"time"

	"github.com/DR-lin-eng/sub2api-no2api/internal/platform/config"
	"github.com/stretchr/testify/require"
)

func grokSchedulerTeamAccounts(groupID int64, teamID string) []Account {
	return []Account{
		{
			ID: 52901, Platform: PlatformGrok, Type: AccountTypeOAuth,
			Status: StatusActive, Schedulable: true, Concurrency: 1, Priority: 0,
			GroupIDs:    []int64{groupID},
			Credentials: map[string]any{"team_id": teamID},
		},
		{
			ID: 52902, Platform: PlatformGrok, Type: AccountTypeOAuth,
			Status: StatusActive, Schedulable: true, Concurrency: 1, Priority: 1,
			GroupIDs:    []int64{groupID},
			Credentials: map[string]any{"team_id": teamID},
		},
		{
			ID: 52903, Platform: PlatformGrok, Type: AccountTypeOAuth,
			Status: StatusActive, Schedulable: true, Concurrency: 1, Priority: 2,
			GroupIDs:    []int64{groupID},
			Credentials: map[string]any{"team_id": "other-" + teamID},
		},
	}
}

func TestGrokTeamModelRateLimitAppliedToAdvancedSchedulerStickyAndSlots(t *testing.T) {
	resetOpenAIAdvancedSchedulerSettingCacheForTest()
	groupID := int64(52900)
	accounts := grokSchedulerTeamAccounts(groupID, "team-advanced-52900")
	now := time.Now()
	markGrokTeamModelRateLimit(&accounts[0], "grok-4.6", now.Add(5*time.Minute))
	markGrokTeamModelRateLimit(&accounts[1], "grok-4.6", now.Add(5*time.Minute))

	const sessionHash = "grok_team_model_advanced_sticky"
	cache := &schedulerTestGatewayCache{sessionBindings: map[string]int64{
		"openai:" + sessionHash: accounts[0].ID,
	}}
	acquired, released := []int64{}, []int64{}
	concurrency := schedulerTestConcurrencyCache{
		acquiredIDs: &acquired,
		releasedIDs: &released,
	}
	svc := &OpenAIGatewayService{
		accountRepo:        schedulerGroupAwareOpenAIAccountRepo{schedulerTestOpenAIAccountRepo{accounts: accounts}},
		cache:              cache,
		cfg:                &config.Config{},
		rateLimitService:   newOpenAIAdvancedSchedulerRateLimitService("true"),
		concurrencyService: NewConcurrencyService(concurrency),
	}

	selection, _, err := svc.SelectAccountWithSchedulerForCapability(
		context.Background(), &groupID, "", sessionHash, "grok-4.6", nil,
		OpenAIUpstreamTransportAny, OpenAIEndpointCapabilityChatCompletions,
		false, false, false, PlatformGrok,
	)
	require.NoError(t, err)
	require.NotNil(t, selection)
	require.NotNil(t, selection.Account)
	require.Equal(t, accounts[2].ID, selection.Account.ID, "both team siblings must be filtered before account-slot admission")
	require.Equal(t, []int64{accounts[2].ID}, acquired)
	require.Equal(t, accounts[2].ID, cache.sessionBindings["openai:"+sessionHash], "invalid sticky binding must move to the eligible account")
	require.NotNil(t, selection.ReleaseFunc)
	selection.ReleaseFunc()
	require.Equal(t, []int64{accounts[2].ID}, released, "selected slot is released exactly once")

	selection, _, err = svc.SelectAccountWithSchedulerForCapability(
		context.Background(), &groupID, "", sessionHash, "grok-4.6",
		map[int64]struct{}{accounts[2].ID: {}},
		OpenAIUpstreamTransportAny, OpenAIEndpointCapabilityChatCompletions,
		false, false, false, PlatformGrok,
	)
	require.ErrorIs(t, err, ErrNoAvailableAccounts, "failed-account exclusions must not re-admit cooled siblings")

	// The account+model free-usage soft block remains isolated to one account;
	// unlike a team 429, it must not cool sibling accounts.
	freeAccounts := grokSchedulerTeamAccounts(groupID, "team-account-block-52900")
	markGrokModelQuotaBlock(freeAccounts[0].ID, "grok-4.6", time.Now().Add(time.Hour))
	freeCache := &schedulerTestGatewayCache{sessionBindings: map[string]int64{
		"openai:" + sessionHash: freeAccounts[0].ID,
	}}
	freeSvc := &OpenAIGatewayService{
		accountRepo:        schedulerGroupAwareOpenAIAccountRepo{schedulerTestOpenAIAccountRepo{accounts: freeAccounts}},
		cache:              freeCache,
		cfg:                &config.Config{},
		rateLimitService:   newOpenAIAdvancedSchedulerRateLimitService("true"),
		concurrencyService: NewConcurrencyService(schedulerTestConcurrencyCache{}),
	}
	selection, _, err = freeSvc.SelectAccountWithSchedulerForCapability(
		context.Background(), &groupID, "", sessionHash, "grok-4.6", nil,
		OpenAIUpstreamTransportAny, OpenAIEndpointCapabilityChatCompletions,
		false, false, false, PlatformGrok,
	)
	require.NoError(t, err)
	require.NotNil(t, selection)
	require.NotNil(t, selection.Account)
	require.Equal(t, freeAccounts[1].ID, selection.Account.ID, "account+model free usage must not filter other accounts in the same team")
	if selection.ReleaseFunc != nil {
		selection.ReleaseFunc()
	}
}

func TestGrokTeamModelRateLimitAppliedToLegacySchedulerAndMappedModel(t *testing.T) {
	groupID := int64(52910)
	accounts := grokSchedulerTeamAccounts(groupID, "team-legacy-52910")
	for i := range accounts {
		accounts[i].Credentials["model_mapping"] = map[string]any{"public-grok": "grok-4.6"}
	}
	markGrokTeamModelRateLimit(&accounts[0], "grok-4.6", time.Now().Add(5*time.Minute))
	markGrokTeamModelRateLimit(&accounts[1], "grok-4.6", time.Now().Add(5*time.Minute))

	const sessionHash = "grok_team_model_legacy_sticky"
	cache := &schedulerTestGatewayCache{sessionBindings: map[string]int64{
		"openai:" + sessionHash: accounts[0].ID,
	}}
	svc := &OpenAIGatewayService{
		accountRepo:      schedulerGroupAwareOpenAIAccountRepo{schedulerTestOpenAIAccountRepo{accounts: accounts}},
		cache:            cache,
		cfg:              &config.Config{},
		rateLimitService: newOpenAIAdvancedSchedulerRateLimitService("false"),
	}

	selected, err := svc.selectAccountForModelWithExclusions(
		context.Background(), &groupID, PlatformGrok, sessionHash, "public-grok", nil,
		false, 0, OpenAIEndpointCapabilityChatCompletions, false,
	)
	require.NoError(t, err)
	require.NotNil(t, selected)
	require.Equal(t, accounts[2].ID, selected.ID, "legacy scheduler must resolve model mapping before applying team cooldown")
	require.Equal(t, accounts[2].ID, cache.sessionBindings["openai:"+sessionHash])
}
