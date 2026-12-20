//go:build unit

package service

import (
	"context"
	"testing"
	"time"

	"github.com/DR-lin-eng/sub2api-no2api/internal/platform/config"
	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/timezone"
	"github.com/stretchr/testify/require"
)

func newInflightEstimateTestDeps(cfg config.InflightReservationConfig) inflightEstimateDeps {
	c := &config.Config{Billing: config.BillingConfig{InflightReservation: cfg}}
	billing := NewBillingService(c, nil)
	return inflightEstimateDeps{cfg: c, billing: billing, resolver: NewModelPricingResolver(nil, billing)}
}

func inflightEstimateTestKey(rate float64) *APIKey {
	gid := int64(7)
	return &APIKey{User: &User{ID: 1}, GroupID: &gid, Group: &Group{ID: gid, RateMultiplier: rate}}
}

func TestInflightEstimateTokenUsesModelPriceAndLimits(t *testing.T) {
	d := newInflightEstimateTestDeps(config.InflightReservationConfig{DefaultMaxTokens: 1000, MaxOutputTokens: 2000, MaxInputTokens: 500})
	const model = "claude-sonnet-4-5"
	pricing, err := d.billing.GetModelPricing(model)
	require.NoError(t, err)

	got, ok := d.estimate(context.Background(), inflightEstimateTestKey(2), InflightEstimateRequest{Model: model, BodyBytes: 400})
	require.True(t, ok)
	require.InDelta(t, (100*pricing.InputPricePerToken+1000*pricing.OutputPricePerToken)*2, got, 1e-12)

	got, ok = d.estimate(context.Background(), inflightEstimateTestKey(1), InflightEstimateRequest{Model: model, BodyBytes: 1 << 20, MaxTokens: 1 << 20})
	require.True(t, ok)
	require.InDelta(t, 500*pricing.InputPricePerToken+2000*pricing.OutputPricePerToken, got, 1e-12)
}

func TestInflightEstimateSkipsFreeAndUnmeteredAndReportsUnpriced(t *testing.T) {
	d := newInflightEstimateTestDeps(config.InflightReservationConfig{})
	got, ok := d.estimate(context.Background(), inflightEstimateTestKey(0), InflightEstimateRequest{Model: "claude-sonnet-4-5"})
	require.True(t, ok)
	require.Zero(t, got)

	got, ok = d.estimate(context.Background(), inflightEstimateTestKey(1), InflightEstimateRequest{})
	require.True(t, ok)
	require.Zero(t, got)

	got, ok = d.estimate(context.Background(), inflightEstimateTestKey(1), InflightEstimateRequest{Model: "no-such-model-xyz"})
	require.False(t, ok)
	require.Zero(t, got)

	_, ok = d.estimate(context.Background(), nil, InflightEstimateRequest{Model: "claude-sonnet-4-5"})
	require.False(t, ok)
}

func TestInflightEstimateBillingModelCandidates(t *testing.T) {
	d := newInflightEstimateTestDeps(config.InflightReservationConfig{DefaultMaxTokens: 1000})
	key := inflightEstimateTestKey(1)
	want, ok := d.estimate(context.Background(), key, InflightEstimateRequest{Model: "claude-sonnet-4-5"})
	require.True(t, ok)

	d.resolveMapping = func(context.Context, int64, string) ChannelMappingResult {
		return ChannelMappingResult{MappedModel: "claude-sonnet-4-5", BillingModelSource: BillingModelSourceChannelMapped}
	}
	got, ok := d.estimate(context.Background(), key, InflightEstimateRequest{Model: "alias-without-price"})
	require.True(t, ok)
	require.InDelta(t, want, got, 1e-12)

	d.resolveMapping = func(context.Context, int64, string) ChannelMappingResult {
		return ChannelMappingResult{MappedModel: "claude-sonnet-4-5", BillingModelSource: BillingModelSourceRequested}
	}
	got, ok = d.estimate(context.Background(), key, InflightEstimateRequest{Model: "alias-without-price"})
	require.True(t, ok, "requested source falls back to the forwarded model when the alias has no price")
	require.InDelta(t, want, got, 1e-12)
}

func TestInflightEstimateImageVideoAndSearch(t *testing.T) {
	d := newInflightEstimateTestDeps(config.InflightReservationConfig{})
	key := inflightEstimateTestKey(1)
	p1, p4 := 0.02, 0.5
	key.Group.ImagePrice1K, key.Group.ImagePrice4K = &p1, &p4
	got, ok := d.estimate(context.Background(), key, InflightEstimateRequest{Model: "gpt-image-1", Kind: InflightEstimateImage, Units: 3})
	require.True(t, ok)
	require.InDelta(t, 1.5, got, 1e-9, "image estimate uses the most expensive size tier")

	v := 0.1
	key.Group.VideoPrice720P = &v
	got, ok = d.estimate(context.Background(), key, InflightEstimateRequest{Model: "some-video-model", Kind: InflightEstimateVideo, VideoResolution: "720p", VideoDurationSeconds: 10})
	require.True(t, ok)
	require.InDelta(t, 1.0, got, 1e-9)

	search := 0.25
	key.Group.WebSearchPricePerCall = &search
	got, ok = d.estimate(context.Background(), key, InflightEstimateRequest{Model: "no-such-model-xyz", Kind: InflightEstimatePerRequest, SearchCalls: 2})
	require.True(t, ok)
	require.InDelta(t, 0.5, got, 1e-9)
}

func TestReserveInflightAmountAppliesCap(t *testing.T) {
	cache := &inflightReservationCacheStub{balance: 100, entries: map[string]float64{}}
	svc := newInflightReservationTestService(cache, config.InflightReservationConfig{Enabled: true, Mode: config.InflightReservationModeModel, MaxReservationUSD: 2})
	release, err := svc.ReserveInflightBalance(context.Background(), &User{ID: 1}, nil, nil, 50)
	require.NoError(t, err)
	require.Len(t, cache.entries, 1)
	for _, v := range cache.entries {
		require.InDelta(t, 2.0, v, 1e-12)
	}
	release()
	require.Empty(t, cache.entries)

	_, err = svc.ReserveInflightBalance(context.Background(), &User{ID: 1}, nil, nil, 0)
	require.NoError(t, err)
	require.Empty(t, cache.entries, "zero estimate does not reserve")
}

func TestInflightEstimateSearchPriceUnits(t *testing.T) {
	d := newInflightEstimateTestDeps(config.InflightReservationConfig{DefaultMaxTokens: 100})
	key := inflightEstimateTestKey(2)
	web, perThousand := 0.25, 10.0
	key.Group.WebSearchPricePerCall = &web
	key.Group.SearchPricePer1k = &perThousand
	req := InflightEstimateRequest{Model: "gpt-5.4", Kind: InflightEstimateToken}
	baseline, ok := d.estimate(t.Context(), key, req)
	require.Positive(t, baseline)
	require.True(t, ok)
	req.SearchCalls = 1
	alpha, ok := d.estimate(t.Context(), key, req)
	require.True(t, ok)
	require.InDelta(t, 0.50, alpha, 1e-12)
	req.Kind = InflightEstimatePerRequest
	req.GrokStandaloneSearch = true
	grok, ok := d.estimate(t.Context(), key, req)
	require.True(t, ok)
	require.InDelta(t, 0.02, grok, 1e-12)
	perThousand = 0
	grok, ok = d.estimate(t.Context(), key, req)
	require.True(t, ok)
	require.Zero(t, grok)
	d.cfg.Billing.InflightReservation = config.InflightReservationConfig{Mode: config.InflightReservationModeFixed, AmountUSD: 0.7}
	fixed, ok := d.estimate(t.Context(), key, req)
	require.True(t, ok)
	require.Equal(t, 0.7, fixed)
}

func TestInflightEstimateStandaloneSearchIgnoresPeakAndUsesKeyRate(t *testing.T) {
	d := newInflightEstimateTestDeps(config.InflightReservationConfig{FailClosedOnUnpriced: true})
	key := inflightEstimateTestKey(2)
	key.UserID = key.User.ID
	key.GroupBindings = []APIKeyGroupBinding{{BillingRateKnown: true, EffectiveRateMultiplier: 1.5}}
	key.GroupBindings[0].GroupID = *key.GroupID
	d.userGroupRate = func(context.Context, int64, int64, float64) float64 {
		t.Fatal("frozen key rate must take precedence over a live lookup")
		return 0
	}
	web, perThousand := 0.25, 10.0
	g := key.Group
	g.WebSearchPricePerCall = &web
	g.SearchPricePer1k = &perThousand
	g.SubscriptionType = SubscriptionTypeSubscription
	g.PeakRateEnabled = true
	g.PeakStart, g.PeakEnd = "08:00", "12:00"
	at := time.Date(2026, 12, 14, 10, 0, 0, 0, timezone.Location())
	ctx := context.WithValue(t.Context(), tokenRequestPricingAtCtxKey{}, at)
	for _, peak := range []float64{0, 0.4, 3} {
		g.PeakRateMultiplier = peak
		require.Equal(t, peak, g.PeakMultiplierAt(inflightPricingAt(ctx)))
		req := InflightEstimateRequest{Model: "gpt-5.4", BodyBytes: 1024, MaxTokens: 8192, SearchCalls: 1}
		amount, ok := d.estimate(ctx, key, req)
		require.True(t, ok)
		require.InDelta(t, 0.375, amount, 1e-12)
		req.GrokStandaloneSearch = true
		req.Kind = InflightEstimatePerRequest
		amount, ok = d.estimate(ctx, key, req)
		require.True(t, ok)
		require.InDelta(t, 0.015, amount, 1e-12)
	}
	web = 0
	amount, ok := d.estimate(ctx, key, InflightEstimateRequest{Model: "gpt-5.4", SearchCalls: 1})
	require.True(t, ok)
	require.Zero(t, amount)
}
