//go:build unit

package service

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSynthesizePricingFromLiteLLM_KeepsReasoningEffortMultipliers(t *testing.T) {
	multipliers := map[string]float64{"high": 1.5, "xhigh": 2}
	lp := &LiteLLMModelPricing{
		Mode:               "chat",
		InputCostPerToken:  5e-6,
		OutputCostPerToken: 1e-5,
		OutputCostPerImage: 0.04,
	}

	for _, mode := range []BillingMode{BillingModeToken, BillingModePerRequest, BillingModeImage} {
		existing := &ChannelModelPricing{BillingMode: mode, ReasoningEffortMultipliers: multipliers}
		got := synthesizePricingFromLiteLLM(lp, existing)
		require.NotNil(t, got, mode)
		require.Equal(t, mode, got.BillingMode)
		require.Equal(t, multipliers, got.ReasoningEffortMultipliers, mode)

		got.ReasoningEffortMultipliers["high"] = 9
		require.InDelta(t, 1.5, multipliers["high"], 1e-12, "display clone must not alias channel pricing")
		multipliers["high"] = 1.5
	}

	require.Nil(t, synthesizePricingFromLiteLLM(lp, nil).ReasoningEffortMultipliers)
}

func TestPlazaPricingFromSchedule_KeepsReasoningEffortMultipliers(t *testing.T) {
	in, out := 3e-6, 1.5e-5
	sched := &ContextPricingSchedule{Tiers: []ContextPricingTier{{Input: &in, Output: &out}}}
	raw := &ChannelModelPricing{
		BillingMode:                BillingModeToken,
		ReasoningEffortMultipliers: map[string]float64{"high": 1.5},
	}

	got := plazaPricingFromSchedule(raw, sched)
	require.Equal(t, map[string]float64{"high": 1.5}, got.ReasoningEffortMultipliers)
	require.InDelta(t, 3e-6, *got.InputPrice, 1e-12)

	got.ReasoningEffortMultipliers["high"] = 9
	require.InDelta(t, 1.5, raw.ReasoningEffortMultipliers["high"], 1e-12)

	require.Nil(t, plazaPricingFromSchedule(nil, sched).ReasoningEffortMultipliers)
}
