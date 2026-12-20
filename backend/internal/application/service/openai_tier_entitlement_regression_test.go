//go:build unit

package service

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/ctxkey"
	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

func TestGPT62SubscriptionUltrafastInManifestAndForcedRequests(t *testing.T) {
	const fastOnly = `[{"id":"priority","name":"Fast","description":"account Fast"}]`
	const both = `[{"id":"priority","name":"Fast"},{"id":"ultrafast","name":"Ultrafast","description":"workspace grant"}]`
	for _, tc := range []struct {
		plan, model, snapshot string
		want                  bool
	}{
		{"pro", "gpt-6.2-sol", fastOnly, true},
		{"pro", "gpt-6.2-astra", fastOnly, false},
		{"chatgpt_pro", "gpt-6.2-sol", "", true},
		{"promax", "gpt-6.2-astra", fastOnly, true},
		{"promax", "gpt-6.2-sol", "", true},
		{"prolite", "gpt-6.2-sol", fastOnly, false},
		{"enterprise", "gpt-6.2-astra", both, true},
		{"edu", "gpt-6.2-sol", fastOnly, false},
		{"pro", "gpt-6.2-sol", both, true},
	} {
		t.Run(tc.plan+"/"+tc.model+"/"+tc.snapshot, func(t *testing.T) {
			account := Account{ID: 1, Platform: PlatformOpenAI, Type: AccountTypeOAuth, Credentials: map[string]any{"plan_type": tc.plan, "model_mapping": map[string]any{"public": tc.model}}}
			if tc.snapshot != "" {
				account.SetUpstreamModelMetadataSnapshot(UpstreamModelMetadataSnapshot{Models: map[string]UpstreamModelMetadata{tc.model: {ID: tc.model, CodexToolCapabilities: map[string]json.RawMessage{"service_tiers": json.RawMessage(tc.snapshot)}}}})
			}
			group := &Group{ID: 1, Platform: PlatformOpenAI, Status: StatusActive, Hydrated: true, ForceOpenAIFast: true, ForceOpenAIUltrafast: true}
			gateway := &GatewayService{accountRepo: codexModelsVisibilityAccountRepo{byGroup: map[int64][]Account{1: {account}}}}
			body, err := gateway.BuildCodexModelsManifestForGroup(context.Background(), group, "", []string{"public"})
			require.NoError(t, err)
			models := decodeCodexManifestModels(t, body)
			require.Len(t, models, 1)
			tiers := models[0]["service_tiers"].([]any)
			require.Equal(t, "priority", tiers[0].(map[string]any)["id"])
			if tc.snapshot == fastOnly {
				require.Equal(t, "account Fast", tiers[0].(map[string]any)["description"])
			}
			ctx := context.WithValue(context.Background(), ctxkey.Group, group)
			forced := openAIGroupForcedServiceTier(ctx, &account, account.GetMappedModel("public")+"-max")
			if tc.want {
				require.Len(t, tiers, 2)
				require.Equal(t, "ultrafast", tiers[1].(map[string]any)["id"])
				require.Equal(t, OpenAIFastTierUltrafast, forced)
				if tc.snapshot == both {
					require.Equal(t, "workspace grant", tiers[1].(map[string]any)["description"])
				}
			} else {
				require.Len(t, tiers, 1)
				require.Equal(t, OpenAIFastTierPriority, forced)
			}
		})
	}
}

// The frozen billing policy charges Standard for unsupported models.
// Fast overrides apply only to priority and must not leak into Ultrafast.
func TestOpenAIUltrafastGateMatchesBilling(t *testing.T) {
	svc := newTestBillingService()
	for _, tt := range []struct {
		model string
		want  float64
	}{
		{model: "gpt-6-astra", want: 6},
		{model: "gpt-6.1-sol", want: 6},
		{model: "gpt-6.1-sol-high", want: 6},
		{model: "gpt-6.1-terra", want: 1},
		{model: "gpt-6-sol", want: 1},
		{model: "gpt-5.6-sol", want: 1},
	} {
		pricing, err := svc.GetModelPricing(tt.model)
		require.NoError(t, err, tt.model)
		require.Equal(t, tt.want, configuredServiceTierMultiplier(OpenAIFastTierUltrafast, pricing), tt.model)
		require.Equal(t, tt.want == 6, openAIModelSupportsUltrafast(tt.model), tt.model)

		// 渠道自定义价格与显式 Fast 倍率都不改变 Ultrafast 倍率。
		custom, fast := 1e-6, 3.0
		channelPricing, err := svc.GetModelPricingWithChannel(tt.model, &ChannelModelPricing{
			InputPrice: &custom, OutputPrice: &custom, FastMultiplier: &fast,
		})
		require.NoError(t, err, tt.model)
		require.Equal(t, tt.want, configuredServiceTierMultiplier(OpenAIFastTierUltrafast, channelPricing), tt.model)
	}
}

func TestApplyOpenAIReasoningEffortPolicyOverLimitDeny(t *testing.T) {
	body := []byte(`{"model":"gpt-5.5","reasoning":{"effort":"xhigh"}}`)
	_, changed, err := ApplyOpenAIReasoningEffortPolicy(body, "medium", nil, ReasoningEffortOverLimitDeny)
	require.False(t, changed)
	require.True(t, IsReasoningEffortPolicyDenied(err))

	got, changed, err := ApplyOpenAIReasoningEffortPolicy(body, "medium", nil, "")
	require.NoError(t, err)
	require.True(t, changed)
	require.Equal(t, "medium", gjson.GetBytes(got, "reasoning.effort").String())

	_, _, err = ApplyOpenAIReasoningEffortPolicy([]byte(`{"reasoning":{"effort":"low"}}`), "medium", nil, ReasoningEffortOverLimitDeny)
	require.NoError(t, err)
}

func TestApplyOpenAIReasoningEffortPolicyModelScopedMappings(t *testing.T) {
	mappings, err := NormalizeReasoningEffortMappings(PlatformOpenAI, []ReasoningEffortMapping{
		{From: "high", To: "low"},
		{From: "high", To: "medium", MatchType: "prefix", Model: "gpt-5"},
		{From: "high", To: "minimal", MatchType: "prefix", Model: "gpt-5.5"},
		{From: "high", To: "xhigh", MatchType: "suffix", Model: "-codex"},
		{From: "high", To: "max", Model: "GPT-5.5-Codex"},
	})
	require.NoError(t, err)
	require.Equal(t, "exact", mappings[4].MatchType)
	cases := map[string]string{
		"gpt-5.5-codex": "max",
		"gpt-5.5":       "minimal",
		"gpt-5.4":       "medium",
		"o3-codex":      "xhigh",
		"claude":        "low",
	}
	for model, want := range cases {
		body := []byte(`{"model":"` + model + `","reasoning":{"effort":"high"}}`)
		got, _, err := ApplyOpenAIReasoningEffortPolicy(body, "", mappings, "")
		require.NoError(t, err)
		require.Equal(t, want, gjson.GetBytes(got, "reasoning.effort").String(), model)
	}
	_, err = NormalizeReasoningEffortMappings(PlatformOpenAI, []ReasoningEffortMapping{{From: "high", To: "low", MatchType: "glob", Model: "x"}})
	require.Error(t, err)
	_, err = normalizeMaxReasoningEffortOverLimitForPlatform(PlatformGemini, "deny")
	require.Error(t, err)
}
