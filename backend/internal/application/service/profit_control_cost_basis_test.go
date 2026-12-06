package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestProfitControlAccountCostPrefersTheUpstreamRate(t *testing.T) {
	accountRate := 0.5
	probe := map[string]any{"status": "ok", "data": map[string]any{"resolved_rate_multiplier": 0.9}}
	account := func(extra map[string]any) *Account {
		return &Account{ID: 1, RateMultiplier: &accountRate, Extra: extra}
	}
	cases := []struct {
		name           string
		extra          map[string]any
		useAccountRate bool
		rate           float64
		source         string
	}{
		{"manual rate beats probed rate", map[string]any{UpstreamBillingProbeExtraKey: probe, UpstreamBillingManualRateExtraKey: 0.7}, false, 0.7, ProfitCostSourceManual},
		{"manual rate beats account-rate group setting", map[string]any{UpstreamBillingProbeExtraKey: probe, UpstreamBillingManualRateExtraKey: 0.7}, true, 0.7, ProfitCostSourceManual},
		{"probed rate when no manual rate is set", map[string]any{UpstreamBillingProbeExtraKey: probe}, false, 0.9, ProfitCostSourceProbe},
		{"zero is a valid manual rate", map[string]any{UpstreamBillingProbeExtraKey: probe, UpstreamBillingManualRateExtraKey: 0.0}, true, 0, ProfitCostSourceManual},
		{"manual rate when probing is unsupported", map[string]any{UpstreamBillingProbeExtraKey: map[string]any{"status": "unsupported"}, UpstreamBillingManualRateExtraKey: 0.7}, false, 0.7, ProfitCostSourceManual},
		{"account rate when the upstream rate is unknown", nil, false, 0.5, ProfitCostSourceAccount},
		{"group opts into the account rate", map[string]any{UpstreamBillingProbeExtraKey: probe}, true, 0.5, ProfitCostSourceAccount},
	}
	for _, tc := range cases {
		rate, source, ok := ProfitControlAccountCost(account(tc.extra), tc.useAccountRate)
		require.True(t, ok, tc.name)
		require.Equal(t, tc.rate, rate, tc.name)
		require.Equal(t, tc.source, source, tc.name)
	}
	_, _, ok := ProfitControlAccountCost(&Account{}, true)
	require.False(t, ok, "a missing account rate is invalid")
}

func TestProfitControlVetoUsesTheGroupCostBasis(t *testing.T) {
	accountRate := 0.5
	account := &Account{ID: 1, RateMultiplier: &accountRate, Extra: map[string]any{
		UpstreamBillingProbeExtraKey: map[string]any{"status": "ok", "data": map[string]any{"resolved_rate_multiplier": 0.9}},
	}}
	veto := func(useAccountRate bool) bool {
		ctx := context.WithValue(context.Background(), profitControlGateCtxKey{}, &profitControlGate{groupID: 1, threshold: 0.8, useAccountRate: useAccountRate})
		vetoed, _ := profitControlVetoReason(ctx, account)
		return vetoed
	}
	require.True(t, veto(false), "the upstream rate 0.9 is over the 0.8 threshold")
	require.False(t, veto(true), "the account rate 0.5 is under it")
	account.Extra[UpstreamBillingManualRateExtraKey] = 0.7
	require.False(t, veto(false), "the manual rate 0.7 overrides the probed rate")
	require.False(t, veto(true), "the manual rate 0.7 overrides the account-rate group setting")
}
