//go:build unit

package service

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestResolveBillingServiceTier(t *testing.T) {
	tests := []struct {
		name       string
		requested  string
		observed   string
		billing    string
		downgraded bool
	}{
		{name: "openai priority served as default", requested: "priority", observed: "default", billing: "default", downgraded: true},
		{name: "anthropic fast served as standard", requested: "fast", observed: "standard", billing: "standard", downgraded: true},
		{name: "ultrafast served as priority", requested: "ultrafast", observed: "priority", billing: "priority", downgraded: true},
		{name: "ultrafast served as default", requested: "ultrafast", observed: "default", billing: "default", downgraded: true},
		{name: "ultrafast honoured", requested: "ultrafast", observed: "ultrafast", billing: "ultrafast"},
		{name: "ultrafast missing declaration", requested: "ultrafast", billing: "ultrafast"},
		{name: "response cannot upgrade to ultrafast", requested: "priority", observed: "ultrafast", billing: "priority"},
		{name: "priority honoured", requested: "priority", observed: "priority", billing: "priority"},
		{name: "no declaration keeps request", requested: "priority", observed: "", billing: "priority"},
		{name: "no request no declaration", requested: "", observed: "", billing: ""},
		{name: "response never raises the tier", requested: "", observed: "priority", billing: ""},
		{name: "flex never raised to default", requested: "flex", observed: "default", billing: "flex"},
		{name: "default echoed for untiered request", requested: "", observed: "default", billing: ""},
		{name: "unknown response tier ignored", requested: "priority", observed: "turbo", billing: "priority"},
		{name: "case and whitespace normalised", requested: " Priority ", observed: "DEFAULT", billing: "default", downgraded: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ResolveBillingServiceTier(tt.requested, tt.observed)
			require.Equal(t, tt.billing, got.Billing)
			require.Equal(t, tt.downgraded, got.Downgraded)
		})
	}
}

func TestApplyForwardServiceTierBillingResolutionOnlyRewritesDowngrades(t *testing.T) {
	t.Run("relay switched to official endpoint honors default", func(t *testing.T) {
		account := &Account{
			Platform:    PlatformOpenAI,
			Type:        AccountTypeAPIKey,
			Credentials: map[string]any{"base_url": "https://relay.example/v1"},
			Extra:       map[string]any{OpenAIIgnoreDefaultServiceTierDowngradeExtraKey: true},
		}
		require.Equal(t, "priority", ResolveOpenAIServiceTierBilling(account, "priority", "default").Billing)
		for _, baseURL := range []string{"", "https://api.openai.com", "https://API.OPENAI.COM.:443/v1", "not a url", "ftp://relay.example"} {
			account.Credentials["base_url"] = baseURL
			resolution := ResolveOpenAIServiceTierBilling(account, "priority", "default")
			require.True(t, resolution.Downgraded, baseURL)
			require.Equal(t, "default", resolution.Billing, baseURL)
		}
	})

	t.Run("openai apikey opt-in keeps outbound priority and ultrafast despite default echo", func(t *testing.T) {
		for _, tc := range []struct {
			name      string
			requested string
			observed  string
		}{
			{name: "priority", requested: "priority", observed: "default"},
			{name: "fast", requested: "fast", observed: "default"},
			{name: "ultrafast", requested: "ultrafast", observed: "default"},
			{name: "uppercase and whitespace default", requested: "priority", observed: " DEFAULT "},
		} {
			t.Run(tc.name, func(t *testing.T) {
				requested := tc.requested
				result := &OpenAIForwardResult{ServiceTier: &requested, Usage: OpenAIUsage{ServiceTier: tierObservedPointer(tc.observed)}}
				account := &Account{
					Platform:    PlatformOpenAI,
					Type:        AccountTypeAPIKey,
					Credentials: map[string]any{"base_url": "https://relay.example/v1"},
					Extra:       map[string]any{OpenAIIgnoreDefaultServiceTierDowngradeExtraKey: true},
				}
				resolution := ApplyOpenAIServiceTierBillingResolution(account, result)
				require.False(t, resolution.Downgraded)
				require.Equal(t, normalizeBillingServiceTier(tc.requested), resolution.Requested)
				require.Equal(t, "default", resolution.Observed)
				require.Equal(t, normalizeBillingServiceTier(tc.requested), resolution.Billing)
				require.Same(t, &requested, result.ServiceTier)
			})
		}
	})

	t.Run("openai apikey opt-in still accepts explicit cheaper downgrades", func(t *testing.T) {
		cases := []struct {
			name      string
			requested string
			observed  string
			want      string
		}{
			{name: "priority to flex", requested: "priority", observed: "flex", want: "flex"},
			{name: "ultrafast to priority", requested: "ultrafast", observed: "priority", want: "priority"},
			{name: "ultrafast to flex", requested: "ultrafast", observed: "flex", want: "flex"},
			{name: "priority to standard", requested: "priority", observed: "standard", want: "standard"},
		}
		account := &Account{
			Platform:    PlatformOpenAI,
			Type:        AccountTypeAPIKey,
			Credentials: map[string]any{"base_url": "https://relay.example/v1"},
			Extra:       map[string]any{OpenAIIgnoreDefaultServiceTierDowngradeExtraKey: true},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				requested := tc.requested
				result := &OpenAIForwardResult{ServiceTier: &requested, Usage: OpenAIUsage{ServiceTier: tierObservedPointer(tc.observed)}}
				resolution := ApplyOpenAIServiceTierBillingResolution(account, result)
				require.True(t, resolution.Downgraded)
				require.Equal(t, tc.want, resolution.Billing)
				require.Equal(t, tc.want, *result.ServiceTier)
			})
		}
	})

	t.Run("openai apikey opt-in never promotes untiered or flex requests", func(t *testing.T) {
		account := &Account{
			Platform:    PlatformOpenAI,
			Type:        AccountTypeAPIKey,
			Credentials: map[string]any{"base_url": "https://relay.example/v1"},
			Extra:       map[string]any{OpenAIIgnoreDefaultServiceTierDowngradeExtraKey: true},
		}
		untiered := &OpenAIForwardResult{Usage: OpenAIUsage{ServiceTier: tierObservedPointer("priority")}}
		res := ApplyOpenAIServiceTierBillingResolution(account, untiered)
		require.False(t, res.Downgraded)
		require.Empty(t, res.Billing)
		require.Nil(t, untiered.ServiceTier)

		flex := "flex"
		flexResult := &OpenAIForwardResult{ServiceTier: &flex, Usage: OpenAIUsage{ServiceTier: tierObservedPointer("default")}}
		flexRes := ApplyOpenAIServiceTierBillingResolution(account, flexResult)
		require.False(t, flexRes.Downgraded)
		require.Equal(t, "flex", flexRes.Billing)
		require.Same(t, &flex, flexResult.ServiceTier)
	})

	t.Run("openai apikey disabled or malformed opt-in still downgrades default echo", func(t *testing.T) {
		for _, extra := range []map[string]any{
			nil,
			{},
			{OpenAIIgnoreDefaultServiceTierDowngradeExtraKey: false},
			{OpenAIIgnoreDefaultServiceTierDowngradeExtraKey: "true"},
		} {
			requested := "ultrafast"
			result := &OpenAIForwardResult{ServiceTier: &requested, Usage: OpenAIUsage{ServiceTier: tierObservedPointer("default")}}
			resolution := ApplyOpenAIServiceTierBillingResolution(
				&Account{Platform: PlatformOpenAI, Type: AccountTypeAPIKey, Credentials: map[string]any{"base_url": "https://relay.example/v1"}, Extra: extra},
				result,
			)
			require.True(t, resolution.Downgraded)
			require.Equal(t, "default", resolution.Billing)
			require.Equal(t, "default", *result.ServiceTier)
		}
	})

	t.Run("non-openai apikey ignores openai default-downgrade flag", func(t *testing.T) {
		requested := "priority"
		result := &OpenAIForwardResult{ServiceTier: &requested, Usage: OpenAIUsage{ServiceTier: tierObservedPointer("default")}}
		resolution := ApplyOpenAIServiceTierBillingResolution(
			&Account{
				Platform: PlatformGrok,
				Type:     AccountTypeAPIKey,
				Extra:    map[string]any{OpenAIIgnoreDefaultServiceTierDowngradeExtraKey: true},
			},
			result,
		)
		require.True(t, resolution.Downgraded)
		require.Equal(t, "default", resolution.Billing)
		require.Equal(t, "default", *result.ServiceTier)
	})

	t.Run("anthropic standard speed rewrites fast", func(t *testing.T) {
		requested := "fast"
		result := &ForwardResult{ServiceTier: &requested, UpstreamResponseServiceTier: "standard"}
		resolution := ApplyForwardServiceTierBillingResolution(result)
		require.True(t, resolution.Downgraded)
		require.NotNil(t, result.ServiceTier)
		require.Equal(t, "standard", *result.ServiceTier)
	})

	t.Run("honoured fast tier keeps pointer", func(t *testing.T) {
		requested := "fast"
		result := &ForwardResult{ServiceTier: &requested, UpstreamResponseServiceTier: "fast"}
		require.False(t, ApplyForwardServiceTierBillingResolution(result).Downgraded)
		require.Same(t, &requested, result.ServiceTier)
	})

	t.Run("missing declaration keeps request", func(t *testing.T) {
		requested := "fast"
		result := &ForwardResult{ServiceTier: &requested}
		require.False(t, ApplyForwardServiceTierBillingResolution(result).Downgraded)
		require.Same(t, &requested, result.ServiceTier)
	})

	t.Run("untiered request never gets promoted", func(t *testing.T) {
		result := &ForwardResult{UpstreamResponseServiceTier: "fast"}
		require.False(t, ApplyForwardServiceTierBillingResolution(result).Downgraded)
		require.Nil(t, result.ServiceTier)
	})

	t.Run("nil result is ignored", func(t *testing.T) {
		require.False(t, ApplyForwardServiceTierBillingResolution(nil).Downgraded)
	})
}

// TestAnthropicFastModeGating 锁定 speed=fast 只有在真正会跑 fast 的模型与承载上
// 才标记为可计费档位：宁可漏收也不能对没跑 fast 的请求多收 2x。
func TestAnthropicFastModeGating(t *testing.T) {
	anthropic := &Account{Platform: PlatformAnthropic, Type: AccountTypeOAuth}

	for _, model := range []string{
		"claude-opus-5",
		"claude-opus-5-20260101",
		"claude-opus-4-8",
		"claude-opus-4.8",
		"claude-fable-5-2",
		"claude-mythos-5-2",
	} {
		require.NotNil(t, anthropicSpeedServiceTier(anthropic, "fast", model), model)
	}

	for _, tc := range []struct {
		name    string
		account *Account
		speed   string
		model   string
	}{
		{name: "standard speed", account: anthropic, speed: "standard", model: "claude-opus-5"},
		{name: "empty speed", account: anthropic, speed: "", model: "claude-opus-5"},
		{name: "non anthropic platform", account: &Account{Platform: PlatformOpenAI}, speed: "fast", model: "claude-opus-5"},
		{name: "nil account", account: nil, speed: "fast", model: "claude-opus-5"},
		{name: "bedrock account", account: &Account{Platform: PlatformAnthropic, Type: AccountTypeBedrock}, speed: "fast", model: "claude-opus-5"},
		{name: "unsupported sonnet", account: anthropic, speed: "fast", model: "claude-sonnet-4-5"},
		{name: "unsupported opus 4-5", account: anthropic, speed: "fast", model: "claude-opus-4-5"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			require.Nil(t, anthropicSpeedServiceTier(tc.account, tc.speed, tc.model))
		})
	}

	t.Run("anthropicSpeedModel prefers upstream model", func(t *testing.T) {
		require.Equal(t, "upstream", anthropicSpeedModel(&ParsedRequest{Model: "requested"}, &ForwardResult{UpstreamModel: "upstream"}))
		require.Equal(t, "requested", anthropicSpeedModel(&ParsedRequest{Model: "requested"}, &ForwardResult{}))
		require.Empty(t, anthropicSpeedModel(nil, &ForwardResult{}))
	})
}

func tierObservedPointer(s string) *string { return &s }

// Upstream #8639: native speed=fast on Fable/Mythos 5.2 bills at 2x Standard.
func TestClaude52FastTierBilling(t *testing.T) {
	svc := newTestBillingService()
	tokens := UsageTokens{
		InputTokens: 1_000_000, OutputTokens: 1_000_000, CacheReadTokens: 1_000_000,
		CacheCreationTokens: 2_000_000, CacheCreation5mTokens: 1_000_000, CacheCreation1hTokens: 1_000_000,
	}
	for _, model := range []string{"claude-fable-5-2", "claude-mythos-5-2", "claude-fable-5-2-20261109"} {
		for tier, multiplier := range map[string]float64{"": 1, "fast": 2} {
			cost, err := svc.CalculateCostWithServiceTier(model, tokens, 1, tier)
			require.NoError(t, err)
			require.InDelta(t, 8*multiplier, cost.InputCost, 1e-10)
			require.InDelta(t, 40*multiplier, cost.OutputCost, 1e-10)
			require.InDelta(t, 26*multiplier, cost.CacheCreationCost, 1e-10)
			require.InDelta(t, .2*multiplier, cost.CacheReadCost, 1e-10)
		}
	}
}
