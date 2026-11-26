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
