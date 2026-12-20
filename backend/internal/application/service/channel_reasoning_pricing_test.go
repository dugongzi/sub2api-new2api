//go:build unit

package service

import (
	"context"
	"math"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestValidatePricingEntries_ReasoningEffortMultipliers(t *testing.T) {
	for _, tc := range []struct {
		name        string
		multipliers map[string]float64
		valid       bool
	}{
		{"unset", nil, true},
		{"cleared", map[string]float64{}, true},
		{"all levels", map[string]float64{"none": 0.5, "minimal": 1, "low": 1.25, "medium": 1.5, "high": 2, "xhigh": 2.5, "max": 3}, true},
		{"unknown level", map[string]float64{"ultra": 2}, false},
		{"blank level", map[string]float64{"": 2}, false},
		{"noncanonical level", map[string]float64{"MAX": 2}, false},
		{"zero", map[string]float64{"high": 0}, false},
		{"upper bound", map[string]float64{"high": 1000}, true},
		{"above upper bound", map[string]float64{"high": 1000.01}, false},
		{"negative", map[string]float64{"high": -1}, false},
		{"nan", map[string]float64{"high": math.NaN()}, false},
		{"infinity", map[string]float64{"high": math.Inf(1)}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			pricing := []ChannelModelPricing{{Models: []string{"custom-model"}, ReasoningEffortMultipliers: tc.multipliers}}
			err := validatePricingEntries(pricing)
			statsErr := validateAccountStatsPricingRules([]AccountStatsPricingRule{{Pricing: pricing}})
			if tc.valid {
				require.NoError(t, err)
				require.NoError(t, statsErr)
			} else {
				require.Error(t, err)
				require.Error(t, statsErr)
			}
		})
	}
}

func TestReasoningEffortBillingMultiplier(t *testing.T) {
	m := map[string]float64{"high": 1.5, "xhigh": 2, "none": 0.5, "low": 0}
	require.Equal(t, 0.5, reasoningEffortBillingMultiplier("none", m))
	require.Equal(t, 1.5, reasoningEffortBillingMultiplier("High", m))
	require.Equal(t, 2.0, reasoningEffortBillingMultiplier("extra-high", m))
	require.Equal(t, 1.0, reasoningEffortBillingMultiplier("low", m))
	require.Equal(t, 1.0, reasoningEffortBillingMultiplier("medium", m))
	require.Equal(t, 1.0, reasoningEffortBillingMultiplier("", m))
	require.Equal(t, 1.0, reasoningEffortBillingMultiplier("high", nil))
}

func TestChannelModelPricingCloneCopiesReasoningMultipliers(t *testing.T) {
	src := ChannelModelPricing{ReasoningEffortMultipliers: map[string]float64{"high": 2}}
	cp := src.Clone()
	cp.ReasoningEffortMultipliers["high"] = 3
	require.Equal(t, 2.0, src.ReasoningEffortMultipliers["high"])
}

func TestIntervalPricingKeepsReasoningMultipliers(t *testing.T) {
	in := 1e-6
	card := &ChannelModelPricing{ReasoningEffortMultipliers: map[string]float64{"max": 3}}
	pricing := intervalToModelPricing(&PricingInterval{InputPrice: &in}, nil, card)
	card.ReasoningEffortMultipliers["max"] = 4
	require.Equal(t, 3.0, pricing.ReasoningEffortMultipliers["max"])
}

func TestCalculateCostUnified_ChannelPricingAppliesReasoningEffortMultiplier(t *testing.T) {
	groupID := int64(1)
	cs := newTestChannelServiceWithCache(t, &channelCache{
		pricingByGroupModel: map[channelModelKey]*ChannelModelPricing{
			{groupID: groupID, platform: "openai", model: "gpt-reasoning-test"}: {
				Platform:                   "openai",
				BillingMode:                BillingModeToken,
				InputPrice:                 testPtrFloat64(2e-6),
				OutputPrice:                testPtrFloat64(10e-6),
				ReasoningEffortMultipliers: map[string]float64{"xhigh": 2},
			},
		},
		channelByGroupID:        map[int64]*Channel{groupID: {ID: 1, Status: StatusActive}},
		groupPlatform:           map[int64]string{groupID: "openai"},
		wildcardByGroupPlatform: map[channelGroupPlatformKey][]*wildcardPricingEntry{},
		mappingByGroupModel:     map[channelModelKey]string{},
		wildcardMappingByGP:     map[channelGroupPlatformKey][]*wildcardMappingEntry{},
		byID:                    map[int64]*Channel{},
	})
	bs := newTestBillingService()
	resolver := NewModelPricingResolver(cs, bs)
	tokens := UsageTokens{InputTokens: 1000, OutputTokens: 500}
	calc := func(effort string) *CostBreakdown {
		cost, err := bs.CalculateCostUnified(CostInput{
			Ctx: context.Background(), Model: "gpt-reasoning-test", GroupID: &groupID,
			Tokens: tokens, RateMultiplier: 1.5, ReasoningEffort: effort, Resolver: resolver,
		})
		require.NoError(t, err)
		return cost
	}
	base := calc("")
	expected := 1000*2e-6 + 500*10e-6
	require.InDelta(t, expected, base.TotalCost, 1e-12)
	require.InDelta(t, expected*1.5, base.ActualCost, 1e-12)
	require.InDelta(t, base.TotalCost, calc("medium").TotalCost, 1e-12)
	scaled := calc("xhigh")
	require.InDelta(t, expected*2, scaled.TotalCost, 1e-12)
	require.InDelta(t, expected*2*1.5, scaled.ActualCost, 1e-12)
}
