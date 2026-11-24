package service

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// TestResolveOpenAIBillingServiceTier 锁定档位结算契约：上游回传的档位只能把
// 请求档位降得更便宜，不能抬高；请求档位未声明时按基础价；Codex OAuth 类凭据
// 回传 default 不可采信。
func TestResolveOpenAIBillingServiceTier(t *testing.T) {
	strPtr := func(s string) *string { return &s }
	apiKeyAccount := &Account{ID: 1, Platform: PlatformOpenAI, Type: AccountTypeAPIKey}
	oauthAccount := &Account{ID: 2, Platform: PlatformOpenAI, Type: AccountTypeOAuth}
	setupTokenAccount := &Account{ID: 3, Platform: PlatformOpenAI, Type: AccountTypeSetupToken}
	geminiAccount := &Account{ID: 4, Platform: PlatformGemini, Type: AccountTypeAPIKey}

	tests := []struct {
		name      string
		account   *Account
		requested *string
		observed  *string
		wantNil   bool
		want      string
		wantDown  bool
	}{
		{name: "api key priority answered default bills default", account: apiKeyAccount, requested: strPtr("priority"), observed: strPtr("default"), want: "default", wantDown: true},
		{name: "api key ultrafast answered default bills default", account: apiKeyAccount, requested: strPtr("ultrafast"), observed: strPtr("default"), want: "default", wantDown: true},
		{name: "api key priority answered ultrafast keeps priority", account: apiKeyAccount, requested: strPtr("priority"), observed: strPtr("ultrafast"), want: "priority"},
		{name: "api key default answered priority keeps default", account: apiKeyAccount, requested: strPtr("default"), observed: strPtr("priority"), want: "default"},
		{name: "api key flex answered default keeps flex", account: apiKeyAccount, requested: strPtr("flex"), observed: strPtr("default"), want: "flex"},
		{name: "api key same tier keeps requested", account: apiKeyAccount, requested: strPtr("priority"), observed: strPtr("priority"), want: "priority"},
		{name: "api key missing observed keeps requested", account: apiKeyAccount, requested: strPtr("priority"), observed: nil, want: "priority"},
		{name: "api key unknown observed keeps requested", account: apiKeyAccount, requested: strPtr("priority"), observed: strPtr("turbo"), want: "priority"},
		{name: "no requested tier bills base rate", account: apiKeyAccount, requested: nil, observed: strPtr("priority"), wantNil: true},
		{name: "no requested no observed yields nil", account: apiKeyAccount, requested: nil, observed: nil, wantNil: true},
		// 源仓库语义：请求档位为空按基础价（rank 1）比较，上游明确回传 flex 时降为半价。
		{name: "no requested tier answered flex bills flex", account: apiKeyAccount, requested: nil, observed: strPtr("flex"), want: "flex", wantDown: true},
		{name: "no requested tier answered default stays nil", account: apiKeyAccount, requested: nil, observed: strPtr("default"), wantNil: true},
		{name: "tier case and whitespace normalised", account: apiKeyAccount, requested: strPtr(" Priority "), observed: strPtr("DEFAULT"), want: "default", wantDown: true},
		{name: "oauth priority answered default keeps priority", account: oauthAccount, requested: strPtr("priority"), observed: strPtr("default"), want: "priority"},
		{name: "oauth ultrafast answered default keeps ultrafast", account: setupTokenAccount, requested: strPtr("ultrafast"), observed: strPtr("default"), want: "ultrafast"},
		{name: "oauth priority answered flex still downgrades", account: oauthAccount, requested: strPtr("priority"), observed: strPtr("flex"), want: "flex", wantDown: true},
		{name: "non openai account has no oauth exception", account: geminiAccount, requested: strPtr("priority"), observed: strPtr("default"), want: "default", wantDown: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := resolveOpenAIBillingServiceTier(tt.account, tt.requested, tt.observed)
			require.Equal(t, tt.wantDown, got.Downgraded)
			if tt.wantNil {
				require.Nil(t, got.Billing)
				return
			}
			require.NotNil(t, got.Billing)
			require.Equal(t, tt.want, *got.Billing)
		})
	}
}

// TestOpenAIGatewayServiceRecordUsage_DoesNotUpgradeBillingTier 证明上游回传更高
// 档位不会抬高账单：请求 default、上游回 priority 时仍按基础价结算。
func TestOpenAIGatewayServiceRecordUsage_DoesNotUpgradeBillingTier(t *testing.T) {
	usageRepo := &openAIRecordUsageLogRepoStub{inserted: true}
	svc := newOpenAIRecordUsageServiceForTest(usageRepo, &openAIRecordUsageUserRepoStub{}, &openAIRecordUsageSubRepoStub{}, nil)
	requested := "default"
	observed := "priority"

	err := svc.RecordUsage(context.Background(), &OpenAIRecordUsageInput{
		Result: &OpenAIForwardResult{
			RequestID:   "resp_no_tier_upgrade",
			ServiceTier: &requested,
			Usage: OpenAIUsage{
				InputTokens:  100,
				OutputTokens: 50,
				ServiceTier:  &observed,
			},
			Model:    "gpt-5.4",
			Duration: time.Second,
		},
		APIKey:  &APIKey{ID: 1016},
		User:    &User{ID: 2016},
		Account: &Account{ID: 3016, Platform: PlatformOpenAI, Type: AccountTypeAPIKey},
	})

	require.NoError(t, err)
	require.NotNil(t, usageRepo.lastLog)
	require.NotNil(t, usageRepo.lastLog.ServiceTier)
	require.Equal(t, "default", *usageRepo.lastLog.ServiceTier)

	baseCost, calcErr := svc.billingService.CalculateCost("gpt-5.4", UsageTokens{InputTokens: 100, OutputTokens: 50}, 1.0)
	require.NoError(t, calcErr)
	require.InDelta(t, baseCost.TotalCost, usageRepo.lastLog.TotalCost, 1e-10)
}

// TestOpenAIGatewayServiceRecordUsage_OAuthKeepsRequestedPriority 证明 Codex OAuth
// 凭据回传 default 时仍按请求的 priority 结算，避免把真实 Fast 轮次误降档。
func TestOpenAIGatewayServiceRecordUsage_OAuthKeepsRequestedPriority(t *testing.T) {
	usageRepo := &openAIRecordUsageLogRepoStub{inserted: true}
	svc := newOpenAIRecordUsageServiceForTest(usageRepo, &openAIRecordUsageUserRepoStub{}, &openAIRecordUsageSubRepoStub{}, nil)
	requested := "priority"
	observed := "default"

	err := svc.RecordUsage(context.Background(), &OpenAIRecordUsageInput{
		Result: &OpenAIForwardResult{
			RequestID:   "resp_oauth_keeps_priority",
			ServiceTier: &requested,
			Usage: OpenAIUsage{
				InputTokens:  100,
				OutputTokens: 50,
				ServiceTier:  &observed,
			},
			Model:    "gpt-5.4",
			Duration: time.Second,
		},
		APIKey:  &APIKey{ID: 1017},
		User:    &User{ID: 2017},
		Account: &Account{ID: 3017, Platform: PlatformOpenAI, Type: AccountTypeOAuth},
	})

	require.NoError(t, err)
	require.NotNil(t, usageRepo.lastLog)
	require.NotNil(t, usageRepo.lastLog.ServiceTier)
	require.Equal(t, "priority", *usageRepo.lastLog.ServiceTier)

	baseCost, calcErr := svc.billingService.CalculateCost("gpt-5.4", UsageTokens{InputTokens: 100, OutputTokens: 50}, 1.0)
	require.NoError(t, calcErr)
	require.InDelta(t, baseCost.TotalCost*2, usageRepo.lastLog.TotalCost, 1e-10)
}
