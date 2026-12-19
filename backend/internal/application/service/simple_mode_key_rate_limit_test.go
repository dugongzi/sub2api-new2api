package service

import (
	"context"
	"testing"
	"time"

	"github.com/DR-lin-eng/sub2api-no2api/internal/platform/config"
	"github.com/stretchr/testify/require"
)

type simpleModeRateLimitLoaderStub struct{ data *APIKeyRateLimitData }

func (s simpleModeRateLimitLoaderStub) GetRateLimitData(context.Context, int64) (*APIKeyRateLimitData, error) {
	return s.data, nil
}

func simpleModeKeyWindowConfig(enabled bool) *config.Config {
	cfg := &config.Config{RunMode: config.RunModeSimple}
	cfg.SimpleMode.KeyRateLimitEnabled = enabled
	return cfg
}

func TestSimpleModeKeyRateLimitEligibility(t *testing.T) {
	now := time.Now()
	loader := simpleModeRateLimitLoaderStub{data: &APIKeyRateLimitData{Usage5h: 10, Window5hStart: &now, Window1dStart: &now, Window7dStart: &now}}
	limited := &APIKey{ID: 1, RateLimit5h: 5}

	enabled := &BillingCacheService{cfg: simpleModeKeyWindowConfig(true), apiKeyRateLimitLoader: loader}
	require.ErrorIs(t, enabled.CheckBillingEligibility(context.Background(), &User{ID: 1}, limited, nil, nil, ""), ErrAPIKeyRateLimit5hExceeded)
	require.NoError(t, enabled.CheckBillingEligibility(context.Background(), &User{ID: 1}, &APIKey{ID: 2}, nil, nil, ""), "keys without windows skip the check")

	disabled := &BillingCacheService{cfg: simpleModeKeyWindowConfig(false), apiKeyRateLimitLoader: loader}
	require.NoError(t, disabled.CheckBillingEligibility(context.Background(), &User{ID: 1}, limited, nil, nil, ""), "default simple mode skips all billing checks")
}

func TestSimpleModeKeyRateLimitOnlyCommandSkipsOtherBalances(t *testing.T) {
	sub := &UserSubscription{ID: 4}
	cmd := buildUsageBillingCommand("req-simple", nil, &postUsageBillingParams{
		Cost:                       &CostBreakdown{TotalCost: 2, ActualCost: 3},
		User:                       &User{ID: 7},
		APIKey:                     &APIKey{ID: 13, Quota: 100, RateLimit1d: 10},
		Account:                    &Account{ID: 9, Platform: PlatformGemini, Type: AccountTypeServiceAccount, Extra: map[string]any{"quota_limit": 100.0}},
		Subscription:               sub,
		AccountRateMultiplier:      1,
		SimpleModeKeyRateLimitOnly: true,
	})
	require.NotNil(t, cmd)
	require.InDelta(t, 3.0, cmd.APIKeyRateLimitCost, 1e-9)
	require.Zero(t, cmd.BalanceCost)
	require.Zero(t, cmd.SubscriptionCost)
	require.Nil(t, cmd.SubscriptionID)
	require.Zero(t, cmd.APIKeyQuotaCost)
	require.Zero(t, cmd.AccountQuotaCost)
}

func TestSimpleModeKeyRateLimitOnlyNeverUsesLegacyFallback(t *testing.T) {
	billed, err := applyUsageBilling(context.Background(), "req-simple", nil, &postUsageBillingParams{
		Cost:                       &CostBreakdown{ActualCost: 1},
		User:                       &User{ID: 1},
		APIKey:                     &APIKey{ID: 2, RateLimit5h: 5},
		Account:                    &Account{ID: 3},
		SimpleModeKeyRateLimitOnly: true,
	}, &billingDeps{}, nil)
	require.False(t, billed)
	require.ErrorIs(t, err, ErrSimpleModeKeyRateLimitBillingUnavailable)
}

func TestSimpleModeKeyRateLimitOnlyRequiresOptInAndWindows(t *testing.T) {
	require.True(t, simpleModeKeyRateLimitOnly(simpleModeKeyWindowConfig(true), &APIKey{RateLimit7d: 1}))
	require.False(t, simpleModeKeyRateLimitOnly(simpleModeKeyWindowConfig(true), &APIKey{}))
	require.False(t, simpleModeKeyRateLimitOnly(simpleModeKeyWindowConfig(false), &APIKey{RateLimit7d: 1}))
	standard := &config.Config{RunMode: config.RunModeStandard}
	standard.SimpleMode.KeyRateLimitEnabled = true
	require.False(t, simpleModeKeyRateLimitOnly(standard, &APIKey{RateLimit7d: 1}))
}

func TestOpenAIGatewayServiceRecordUsage_SimpleModeKeyWindowOnly(t *testing.T) {
	usageRepo := &openAIRecordUsageLogRepoStub{inserted: true}
	userRepo := &openAIRecordUsageUserRepoStub{}
	subRepo := &openAIRecordUsageSubRepoStub{}
	svc := newOpenAIRecordUsageServiceForTest(usageRepo, userRepo, subRepo, nil)
	svc.cfg.RunMode = config.RunModeSimple
	svc.cfg.SimpleMode.KeyRateLimitEnabled = true
	billing := &openAIRecordUsageBillingRepoStub{}
	svc.usageBillingRepo = billing

	err := svc.RecordUsage(context.Background(), &OpenAIRecordUsageInput{
		Result: &OpenAIForwardResult{
			RequestID: "resp_simple_mode",
			Usage:     OpenAIUsage{InputTokens: 10, OutputTokens: 5},
			Model:     "gpt-5.1",
			Duration:  time.Second,
		},
		APIKey:  &APIKey{ID: 1000, RateLimit7d: 5, Quota: 50},
		User:    &User{ID: 2000},
		Account: &Account{ID: 3000},
	})

	require.NoError(t, err)
	require.Equal(t, 1, usageRepo.calls)
	require.Equal(t, 1, billing.calls)
	require.Positive(t, billing.lastCmd.APIKeyRateLimitCost)
	require.Zero(t, billing.lastCmd.APIKeyQuotaCost)
	require.Zero(t, billing.lastCmd.BalanceCost)
	require.Zero(t, billing.lastCmd.SubscriptionCost)
	require.Zero(t, billing.lastCmd.UserPlatformQuotaCost)
	require.Equal(t, 0, userRepo.deductCalls)
	require.Equal(t, 0, subRepo.incrementCalls)
}
