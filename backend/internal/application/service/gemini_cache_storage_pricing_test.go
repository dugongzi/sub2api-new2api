//go:build unit

package service

import (
	"context"
	"math"
	"testing"
	"time"

	"github.com/DR-lin-eng/sub2api-no2api/internal/platform/config"
	"github.com/stretchr/testify/require"
)

func TestGeminiCacheStoragePricePerTokenHour(t *testing.T) {
	for model, want := range map[string]float64{
		"gemini-2.5-pro":                     4.5e-6,
		"models/gemini-3.8-flash":            0.5e-6,
		"gemini-3.8-flash-lite":              1e-6,
		"gemini-3.8-flash-cyber":             1e-6,
		"gemini-2.0-flash-lite-001":          1e-6,
		"gemini-3.1-pro-preview-customtools": 4.5e-6,
		"gemini-pro-latest":                  4.5e-6,
		"gemini-embedding-001":               0,
		"claude-sonnet":                      0,
	} {
		require.InDelta(t, want, builtinGeminiCacheStoragePrice(model), 1e-15, model)
	}
}

func TestGeminiCachedContentCreationStorageBounds(t *testing.T) {
	now := time.Unix(1800000000, 0)
	cfg := &config.Config{}
	svc := &GeminiCachedContentService{cfg: cfg, now: func() time.Time { return now }}
	for _, tc := range []struct {
		upstream time.Time
		seconds  int
		hours    float64
	}{
		{time.Time{}, 3600, 1e6}, {now.Add(2 * time.Hour), 3600, 1e6}, {now.Add(30 * time.Minute), 1800, 5e5}, {now.Add(-time.Minute), -60, 0},
	} {
		expires, hours := svc.CreationStorage(1e6, tc.upstream, time.Hour)
		require.Equal(t, now.Add(time.Duration(tc.seconds)*time.Second), expires)
		require.Equal(t, tc.hours, hours)
	}
	cfg.Gateway.GeminiCachedContent.StorageBillingEnabled = new(false)
	expires, hours := svc.CreationStorage(1e6, now.Add(30*time.Minute), time.Hour)
	require.Equal(t, now.Add(30*time.Minute), expires)
	require.Zero(t, hours)
	require.Zero(t, GeminiCachedContentStorageTokenHours(1e6, -time.Minute))
}

func TestGeminiCacheStorageAliasAndExtension(t *testing.T) {
	svc := &GatewayService{billingService: &BillingService{}, resolver: &ModelPricingResolver{}}
	result := &ForwardResult{CacheStorageTokenHours: 2e6, UpstreamModel: "gemini-2.5-pro", Model: "gemini-3.8-flash"}
	require.True(t, isCacheStorageOnlyResult(result))
	cost := svc.calculateRecordUsageCostWithPricing(context.Background(), result, nil, "custom-alias", 1.5, 1, time.Time{}, nil, &ResolvedPricing{Mode: BillingModePerRequest, Source: PricingSourceChannel, DefaultPerRequestPrice: 100})
	require.InDelta(t, 9, cost.CacheCreationCost, 1e-9)
	require.InDelta(t, 9, cost.TotalCost, 1e-9)
	require.InDelta(t, 13.5, cost.ActualCost, 1e-9)
	result.Usage.InputTokens = 100
	require.False(t, isCacheStorageOnlyResult(result))
	cost = svc.calculateRecordUsageCostWithPricing(context.Background(), result, nil, "custom-alias", 1.5, 1, time.Time{}, nil, &ResolvedPricing{Mode: BillingModeToken, Source: PricingSourceChannel, BasePricing: &ModelPricing{InputPricePerToken: 0.01}})
	require.InDelta(t, 1, cost.InputCost, 1e-9)
	require.InDelta(t, 9, cost.CacheCreationCost, 1e-9)
	require.InDelta(t, 10, cost.TotalCost, 1e-9)
	require.InDelta(t, 15, cost.ActualCost, 1e-9)
	result.UpstreamModel = ""
	require.InDelta(t, 1, svc.cacheStorageCost(result, "custom-alias"), 1e-9)
	for _, h := range []float64{math.NaN(), math.Inf(1), -1, 0} {
		result.CacheStorageTokenHours = h
		require.Zero(t, svc.cacheStorageCost(result, "custom-alias"))
	}
}
