//go:build unit

package service

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/DR-lin-eng/sub2api-no2api/internal/platform/config"
	"github.com/stretchr/testify/require"
)

// Explicit override-file token prices are final operator rates, including zero.
// Fields absent from that patch still use the official default and peak policy.
func TestDeepseekOverrideFileTokenPrices(t *testing.T) {
	type prices struct{ input, output, cacheRead float64 }
	official := prices{1.5e-7, 6e-7, 3e-9}
	officialPeak := prices{3e-7, 1.2e-6, 6e-9}
	custom := prices{2e-6, 3e-6, 4e-7}
	fullPatch := `{"input_cost_per_token":0.000002,"output_cost_per_token":0.000003,"cache_read_input_token_cost":0.0000004}`
	cases := []struct {
		name, model, layer, patch string
		offPeak, peak             prices
	}{
		{"flash full", "deepseek-flash", "catalog", fullPatch, custom, custom},
		{"pro full", "deepseek-v4-pro", "catalog", fullPatch, custom, custom},
		{"versioned pro full", "deepseek-v4-pro-0813", "catalog", fullPatch, custom, custom},
		{"fallback full", "deepseek-flash", "fallback", fullPatch, custom, custom},
		{"custom model override only", "deepseek-custom", "override", fullPatch, custom, custom},
		{"override only", "deepseek-flash", "override", fullPatch, custom, custom},
		{"input only", "deepseek-flash", "catalog", `{"input_cost_per_token":0.000002}`, prices{2e-6, 6e-7, 3e-9}, prices{2e-6, 1.2e-6, 6e-9}},
		{"zero input", "deepseek-flash", "catalog", `{"input_cost_per_token":0}`, prices{0, 6e-7, 3e-9}, prices{0, 1.2e-6, 6e-9}},
		{"zero output", "deepseek-flash", "catalog", `{"output_cost_per_token":0}`, prices{1.5e-7, 0, 3e-9}, prices{3e-7, 0, 6e-9}},
		{"zero cache read", "deepseek-flash", "catalog", `{"cache_read_input_token_cost":0}`, prices{1.5e-7, 6e-7, 0}, prices{3e-7, 1.2e-6, 0}},
		{"metadata only", "deepseek-flash", "catalog", `{"supports_prompt_caching":true}`, official, officialPeak},
		{"null input", "deepseek-flash", "catalog", `{"input_cost_per_token":null}`, official, officialPeak},
		{"negative input", "deepseek-flash", "catalog", `{"input_cost_per_token":-0.000002}`, official, officialPeak},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			cfg := &config.Config{}
			cfg.Pricing.DataDir = dir
			cfg.Pricing.DeepSeekOffPeakDates = []string{"2026-08-25"}
			cfg.Pricing.OverrideFile = filepath.Join(dir, "overrides.json")
			require.NoError(t, os.WriteFile(cfg.Pricing.OverrideFile, []byte(`{"`+tc.model+`":`+tc.patch+`}`), 0644))
			// Deliberately stale catalog rates must still be corrected for every
			// field that the operator did not explicitly override.
			catalog := []byte(`{"` + tc.model + `":{"input_cost_per_token":0.00001,"output_cost_per_token":0.00002,"cache_read_input_token_cost":0.000001}}`)
			if tc.layer == "fallback" {
				cfg.Pricing.FallbackFile = filepath.Join(dir, "fallback.json")
				require.NoError(t, os.WriteFile(cfg.Pricing.FallbackFile, catalog, 0644))
			}
			if tc.layer != "catalog" {
				catalog = []byte(`{"other-model":{"input_cost_per_token":0.000001}}`)
			}
			svc := &PricingService{cfg: cfg}
			require.NoError(t, os.WriteFile(svc.getPricingFilePath(), catalog, 0644))
			require.NoError(t, svc.loadPricingData(svc.getPricingFilePath()))
			billing := NewBillingService(cfg, svc)
			resolver := NewModelPricingResolver(nil, billing)
			tokens := UsageTokens{InputTokens: 1000, OutputTokens: 500, CacheReadTokens: 2000}
			for _, slot := range []struct {
				name string
				at   time.Time
				want prices
			}{
				{"off peak", time.Date(2026, 8, 24, 12, 0, 0, 0, time.UTC), tc.offPeak},
				{"peak", time.Date(2026, 8, 24, 2, 0, 0, 0, time.UTC), tc.peak},
				{"holiday", time.Date(2026, 8, 25, 2, 0, 0, 0, time.UTC), tc.offPeak},
			} {
				t.Run(slot.name, func(t *testing.T) {
					cost, err := billing.CalculateCostUnified(CostInput{
						Ctx: context.Background(), Model: tc.model, Tokens: tokens, RateMultiplier: 1.25,
						Resolver: resolver, PricingAt: slot.at,
					})
					require.NoError(t, err)
					require.InDelta(t, 1000*slot.want.input, cost.InputCost, 1e-12)
					require.InDelta(t, 500*slot.want.output, cost.OutputCost, 1e-12)
					require.InDelta(t, 2000*slot.want.cacheRead, cost.CacheReadCost, 1e-12)
					want := 1000*slot.want.input + 500*slot.want.output + 2000*slot.want.cacheRead
					require.InDelta(t, want, cost.TotalCost, 1e-12)
					require.InDelta(t, want*1.25, cost.ActualCost, 1e-12)
					stats := tryModelFilePricing(billing, tc.model, tokens, "", slot.at, false)
					require.NotNil(t, stats)
					require.InDelta(t, want, *stats, 1e-12, "account statistics use the same override rates")
				})
			}
			// Catalog lookup and legacy estimates also retain the override.
			pricing, err := billing.GetModelPricing(tc.model)
			require.NoError(t, err)
			require.InDelta(t, tc.offPeak.input, pricing.InputPricePerToken, 1e-15)
			require.InDelta(t, tc.offPeak.output, pricing.OutputPricePerToken, 1e-15)
			require.InDelta(t, tc.offPeak.cacheRead, pricing.CacheReadPricePerToken, 1e-15)
			estimate, err := billing.CalculateCost(tc.model, tokens, 1)
			require.NoError(t, err)
			want := 1000*tc.offPeak.input + 500*tc.offPeak.output + 2000*tc.offPeak.cacheRead
			require.InDelta(t, want, estimate.TotalCost, 1e-12)
		})
	}
}

func TestDeepseekOverrideFileReloadRestoresOfficialPolicy(t *testing.T) {
	svc, file, cache := newOverridePricingService(t)
	writeOverridePricingFile(t, cache, `{"deepseek-flash":{"input_cost_per_token":0.00001,"output_cost_per_token":0.00002}}`)
	writeOverridePricingFile(t, file, `{"deepseek-flash":{"input_cost_per_token":0.000002,"output_cost_per_token":0.000003,"cache_read_input_token_cost":0}}`)
	require.NoError(t, svc.loadPricingData(cache))
	billing := NewBillingService(svc.cfg, svc)
	resolver := NewModelPricingResolver(nil, billing)
	check := func(wantInput, wantOutput, wantCacheRead float64) {
		t.Helper()
		cost, err := billing.CalculateCostUnified(CostInput{Ctx: context.Background(), Model: "deepseek-flash",
			Tokens: UsageTokens{InputTokens: 1000, OutputTokens: 500, CacheReadTokens: 2000}, RateMultiplier: 1,
			Resolver: resolver, PricingAt: time.Date(2026, 8, 24, 2, 0, 0, 0, time.UTC)})
		require.NoError(t, err)
		require.InDelta(t, wantInput, cost.InputCost, 1e-12)
		require.InDelta(t, wantOutput, cost.OutputCost, 1e-12)
		require.InDelta(t, wantCacheRead, cost.CacheReadCost, 1e-12)
	}
	check(0.002, 0.0015, 0)
	require.NoError(t, os.WriteFile(svc.cfg.Pricing.OverrideFile, []byte(`{"deepseek-flash":{"output_cost_per_token":0}}`), 0644))
	svc.reloadIfCustomFilesChanged()
	check(0.0003, 0, 0.000012)
	require.NoError(t, os.Remove(svc.cfg.Pricing.OverrideFile))
	svc.reloadIfCustomFilesChanged()
	check(0.0003, 0.0006, 0.000012)
}

func TestCNYOverrideFilePartialAtPeak(t *testing.T) {
	svc, file, cache := newOverridePricingService(t)
	writeOverridePricingFile(t, file, `{"deepseek-flash":{"input_cost_per_token":0.000003,"output_cost_per_token":null,"cache_read_input_token_cost":0}}`)
	require.NoError(t, svc.loadPricingData(cache))
	billing := NewBillingService(svc.cfg, svc)
	billing.SetCNYPricingSource(func() bool { return true })
	cost, err := billing.CalculateCostUnified(CostInput{Ctx: t.Context(), Model: "deepseek-flash",
		Tokens: UsageTokens{InputTokens: 1000, OutputTokens: 500, CacheReadTokens: 2000}, RateMultiplier: 1,
		Resolver: NewModelPricingResolver(nil, billing), PricingAt: time.Date(2026, 8, 24, 2, 0, 0, 0, time.UTC)})
	require.NoError(t, err)
	require.InDelta(t, 0.003, cost.InputCost, 1e-12)
	require.InDelta(t, 0.004, cost.OutputCost, 1e-12)
	require.Zero(t, cost.CacheReadCost)
}

type delayedCNYSettingRepo struct {
	SettingRepository
	started chan struct{}
	resume  chan struct{}
}

func (r *delayedCNYSettingRepo) GetValue(ctx context.Context, key string) (string, error) {
	close(r.started)
	select {
	case <-r.resume:
		return "true", nil
	case <-ctx.Done():
		return "", ctx.Err()
	}
}

func TestCNYPricingSaveDuringRepositoryRead(t *testing.T) {
	repo := &delayedCNYSettingRepo{started: make(chan struct{}), resume: make(chan struct{})}
	svc := &SettingService{settingRepo: repo}
	result := make(chan bool, 1)
	go func() { result <- svc.IsCNModelCNYPricingEnabled() }()
	select {
	case <-repo.started:
	case <-time.After(5 * time.Second):
		t.Fatal("refresh did not start")
	}
	svc.PublishCNYPricing(false)
	close(repo.resume)
	require.False(t, <-result)
	require.False(t, svc.IsCNModelCNYPricingEnabled())
}
