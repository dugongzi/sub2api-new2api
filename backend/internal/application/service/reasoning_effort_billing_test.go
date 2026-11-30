//go:build unit

package service

import (
	"math"
	"testing"
	"time"

	"github.com/DR-lin-eng/sub2api-no2api/internal/platform/config"
	"github.com/stretchr/testify/require"
)

func TestReasoningEffortBillingSameUsage(t *testing.T) {
	prices := map[string]float64{"none": 0.5, "high": 1.5, "xhigh": 2, "max": 3}
	resolved := &ResolvedPricing{Mode: BillingModeToken, Source: PricingSourceChannel, BasePricing: &ModelPricing{InputPricePerToken: 1e-6, OutputPricePerToken: 2e-6, ReasoningEffortMultipliers: prices}}
	for effort, factor := range map[string]float64{"none": 0.5, "high": 1.5, "xhigh": 2, "max": 3, "low": 1, "": 1} {
		cost, err := (&BillingService{}).CalculateCostUnified(CostInput{Model: "custom-model", Tokens: UsageTokens{InputTokens: 1000, OutputTokens: 200}, RateMultiplier: 0.8, Resolver: &ModelPricingResolver{}, Resolved: resolved, ReasoningEffort: effort})
		require.NoError(t, err)
		require.InDelta(t, 0.001*factor, cost.InputCost, 1e-12, effort)
		require.InDelta(t, 0.0004*factor, cost.OutputCost, 1e-12, effort)
		require.InDelta(t, 0.0014*factor, cost.TotalCost, 1e-12, effort)
		require.InDelta(t, 0.00112*factor, cost.ActualCost, 1e-12, effort)
	}
	for _, invalid := range []float64{0, -1, math.NaN(), math.Inf(1)} {
		require.Equal(t, 1.0, reasoningEffortBillingMultiplier("high", map[string]float64{"high": invalid}))
	}
}

// TestReasoningEffortBillingFromRequestBody 覆盖请求体 effort → 计费倍率的完整链路：
// none/minimal 不能在提取阶段被折叠为空，否则分组 {"none":0.5} 倍率会退回 1x。
func TestCalculateTokenCostForRequestWithoutResolverUsesPricingAt(t *testing.T) {
	model := "gpt-6.2-astra"
	bs := NewBillingService(&config.Config{}, &PricingService{pricingData: map[string]*LiteLLMModelPricing{
		model: {InputCostPerToken: 2e-6},
	}})
	tokens := UsageTokens{InputTokens: 1000}
	for _, tc := range []struct {
		name      string
		at        time.Time
		ultrafast float64
	}{
		{name: "before scheduled change", at: time.Date(2027, time.March, 1, 7, 59, 59, 0, time.UTC), ultrafast: 3},
		{name: "at scheduled change", at: time.Date(2027, time.March, 1, 8, 0, 0, 0, time.UTC), ultrafast: 6},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := bs.CalculateTokenCostForRequest(TokenCostRequest{
				Model: model, Tokens: tokens, RateMultiplier: 0.5, PricingAt: tc.at,
				ServiceTier: "ultrafast",
			})
			require.NoError(t, err)
			wantTotal := float64(tokens.InputTokens) * 2e-6 * tc.ultrafast
			require.InDelta(t, wantTotal, got.TotalCost, 1e-12)
			require.InDelta(t, wantTotal*0.5, got.ActualCost, 1e-12)
		})
	}
}

func TestCalculateTokenCostForRequestWithoutResolverUsesReasoningEffort(t *testing.T) {
	model := "gpt-6-astra"
	bs := newTestBillingService()
	pricing := *bs.fallbackPrices[model]
	pricing.InputPricePerToken = 2e-6
	pricing.ReasoningEffortMultipliers = map[string]float64{"high": 2}
	bs.fallbackPrices[model] = &pricing

	got, err := bs.CalculateTokenCostForRequest(TokenCostRequest{
		Model: model, Tokens: UsageTokens{InputTokens: 1000}, RateMultiplier: 0.5,
		ReasoningEffort: "high",
	})
	require.NoError(t, err)
	require.InDelta(t, 1000*2e-6*2, got.TotalCost, 1e-12)
	require.InDelta(t, 1000*2e-6*2*0.5, got.ActualCost, 1e-12)
}

func TestReasoningEffortBillingFromRequestBody(t *testing.T) {
	prices := map[string]float64{"none": 0.5, "minimal": 0.7}
	resolved := &ResolvedPricing{Mode: BillingModeToken, Source: PricingSourceChannel, BasePricing: &ModelPricing{InputPricePerToken: 1e-6, OutputPricePerToken: 2e-6, ReasoningEffortMultipliers: prices}}
	costFor := func(effort *string) float64 {
		t.Helper()
		value := ""
		if effort != nil {
			value = *effort
		}
		cost, err := (&BillingService{}).CalculateCostUnified(CostInput{Model: "gpt-5.2", Tokens: UsageTokens{InputTokens: 1000, OutputTokens: 200}, RateMultiplier: 1, Resolver: &ModelPricingResolver{}, Resolved: resolved, ReasoningEffort: value})
		require.NoError(t, err)
		return cost.TotalCost
	}
	const base = 0.0014

	none := extractOpenAIReasoningEffortFromBody([]byte(`{"model":"gpt-5.2","reasoning":{"effort":"none"}}`), "gpt-5.2")
	require.NotNil(t, none)
	require.Equal(t, "none", *none)
	require.InDelta(t, base*0.5, costFor(none), 1e-12)

	flat := extractOpenAIReasoningEffortFromBody([]byte(`{"model":"gpt-5.2","reasoning_effort":"none"}`), "gpt-5.2")
	require.NotNil(t, flat)
	require.InDelta(t, base*0.5, costFor(flat), 1e-12)

	// 透传路径按客户端原始 body 提取，minimal 走 minimal 倍率。
	minimal := extractOpenAIReasoningEffortFromBody([]byte(`{"model":"gpt-5.2","reasoning":{"effort":"minimal"}}`), "gpt-5.2")
	require.NotNil(t, minimal)
	require.Equal(t, "minimal", *minimal)
	require.InDelta(t, base*0.7, costFor(minimal), 1e-12)

	// 非透传 Responses 路径先把 minimal 改写为 none 再转发，计费从转发 body 提取，
	// 因此按上游实际执行的 none 结算（与上游 W 语义一致）。
	upstream, changed := normalizeOpenAIReasoningEffortForUpstream("minimal", "gpt-5.2")
	require.True(t, changed)
	require.Equal(t, "none", upstream)
	forwarded := extractOpenAIReasoningEffortFromBody([]byte(`{"model":"gpt-5.2","reasoning":{"effort":"`+upstream+`"}}`), "gpt-5.2")
	require.NotNil(t, forwarded)
	require.InDelta(t, base*0.5, costFor(forwarded), 1e-12)

	reqBody := map[string]any{"reasoning": map[string]any{"effort": "none"}}
	ws := extractOpenAIReasoningEffort(reqBody, "gpt-5.2")
	require.NotNil(t, ws)
	require.InDelta(t, base*0.5, costFor(ws), 1e-12)

	// 未配置对应倍率时仍按 1x。
	require.Equal(t, 1.0, reasoningEffortBillingMultiplier("none", map[string]float64{"high": 2}))
}
