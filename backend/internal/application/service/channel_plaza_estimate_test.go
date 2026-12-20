//go:build unit

package service

import (
	"context"
	"github.com/stretchr/testify/require"
	"testing"
	"time"
)

func TestPlazaEstimateMatchesBillingAndExample(t *testing.T) {
	prices := newStubPricingServiceFromMap(map[string]*LiteLLMModelPricing{"example": {InputCostPerToken: 2e-6, OutputCostPerToken: 8e-6, CacheCreationInputTokenCost: 3e-6, CacheReadInputTokenCost: .2e-6}})
	svc := newPlazaChannelService(nil, nil, prices)
	group := &Group{ID: 1, Platform: PlatformOpenAI, RateMultiplier: 1, LongContextPricingEnabled: true}
	in := PlazaEstimateInput{GroupID: 1, Platform: PlatformOpenAI, Model: "example", InputTokens: 100000, OutputTokens: 20000}
	at := time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)
	got, err := svc.estimatePlazaUsage(context.Background(), group, in, nil, at)
	require.NoError(t, err)
	require.InDelta(t, .20, got.InputCost, 1e-12)
	require.InDelta(t, .16, got.OutputCost, 1e-12)
	require.InDelta(t, .36, got.TotalCost, 1e-12)
	require.Equal(t, at, got.PricingAt)
	in.CacheWrite1hTokens = 10
	_, err = svc.estimatePlazaUsage(context.Background(), group, in, nil, at)
	require.ErrorIs(t, err, ErrPlazaEstimateInvalid, "ordinary write fallback must not create a 1h offer")
	in.CacheWrite1hTokens = 0
	in.InputTokens = -1
	_, err = svc.estimatePlazaUsage(context.Background(), group, in, nil, at)
	require.ErrorIs(t, err, ErrPlazaEstimateInvalid)
}

func TestPlazaCacheDisplayExplicitTTL(t *testing.T) {
	prices := newStubPricingServiceFromMap(map[string]*LiteLLMModelPricing{"example": {InputCostPerToken: 2e-6, OutputCostPerToken: 8e-6, CacheCreationInputTokenCost: 3e-6}})
	svc := newPlazaChannelService(nil, nil, prices)
	for _, tc := range []struct {
		name string
		one  *float64
		want bool
	}{
		{"flat", nil, false}, {"same", floatPtr(3e-6), true}, {"free", floatPtr(0), true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			group := &Group{ID: 1, LongContextPricingEnabled: true, ModelPricing: []ChannelModelPricing{{Models: []string{"example"}, BillingMode: BillingModeToken, CacheWritePrice: floatPtr(3e-6), CacheWrite1hPrice: tc.one}}}
			group.compileModelPricingIndex()
			sched, err := svc.plazaTokenSchedule(context.Background(), NewModelPricingResolver(svc, svc.billingService), "example", group, PlatformOpenAI)
			require.NoError(t, err)
			require.Len(t, sched.Tiers, 1)
			if tc.want {
				require.NotNil(t, sched.Tiers[0].CacheWrite1h)
				require.InDelta(t, *tc.one, *sched.Tiers[0].CacheWrite1h, 1e-12)
			} else {
				require.Nil(t, sched.Tiers[0].CacheWrite1h)
			}
		})
	}
}

func TestPlazaCacheDisplayIntervalOnlyTTL(t *testing.T) {
	prices := newStubPricingServiceFromMap(map[string]*LiteLLMModelPricing{"example": {InputCostPerToken: 2e-6, OutputCostPerToken: 8e-6, CacheCreationInputTokenCost: 3e-6}})
	svc := newPlazaChannelService(nil, nil, prices)
	max := 1000
	group := &Group{ID: 1, LongContextPricingEnabled: true, ModelPricing: []ChannelModelPricing{{Models: []string{"example"}, BillingMode: BillingModeToken, CacheWritePrice: floatPtr(3e-6), Intervals: []PricingInterval{
		{MinTokens: 0, MaxTokens: &max}, {MinTokens: 1000, CacheWrite1hPrice: floatPtr(4e-6)},
	}}}}
	ch := plazaPricedChannel(1, "channel", []int64{1}, PlatformOpenAI, "example")
	ch.ModelPricing = group.ModelPricing
	ch.ModelPricing[0].Platform = PlatformOpenAI
	group.ModelPricing = nil
	group.Platform = PlatformOpenAI
	svc.repo = makeStandardRepo(ch, map[int64]string{1: PlatformOpenAI})
	sched, err := svc.plazaTokenSchedule(context.Background(), NewModelPricingResolver(svc, svc.billingService), "example", group, PlatformOpenAI)
	require.NoError(t, err)
	require.Len(t, sched.Tiers, 2)
	require.Nil(t, sched.Tiers[0].CacheWrite1h)
	require.NotNil(t, sched.Tiers[1].CacheWrite1h)
}

func TestPlazaEstimateCacheAndTimeRates(t *testing.T) {
	prices := newStubPricingServiceFromMap(map[string]*LiteLLMModelPricing{"example": {InputCostPerToken: 2e-6, OutputCostPerToken: 8e-6}})
	svc := newPlazaChannelService(nil, nil, prices)
	group := &Group{ID: 1, RateMultiplier: 2, LongContextPricingEnabled: true, ModelPricing: []ChannelModelPricing{{Models: []string{"example"}, BillingMode: BillingModeToken,
		CacheWritePrice: floatPtr(3e-6), CacheWrite1hPrice: floatPtr(6e-6), CacheReadPrice: floatPtr(.2e-6),
		TimePricing: &ChannelTimePricing{Timezone: "UTC", Periods: []ChannelTimePricingPeriod{{StartTime: "10:00", EndTime: "14:00", Multiplier: 2}}},
	}}}
	ch := plazaPricedChannel(1, "channel", []int64{1}, PlatformOpenAI, "example")
	ch.ModelPricing = group.ModelPricing
	ch.ModelPricing[0].Platform = PlatformOpenAI
	group.ModelPricing = nil
	group.Platform = PlatformOpenAI
	svc.repo = makeStandardRepo(ch, map[int64]string{1: PlatformOpenAI})
	in := PlazaEstimateInput{GroupID: 1, Model: "example", Platform: PlatformOpenAI, InputTokens: 100, OutputTokens: 20, CacheWriteTokens: 30, CacheWrite1hTokens: 40, CacheReadTokens: 50}
	userRate := .5
	got, err := svc.estimatePlazaUsage(context.Background(), group, in, &userRate, time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC))
	require.NoError(t, err)
	require.Equal(t, 220, got.ContextTokens)
	require.Equal(t, 2.0, got.TimeMultiplier)
	require.InDelta(t, (100*2e-6+20*8e-6+30*3e-6+40*6e-6+50*.2e-6)*.5*2, got.TotalCost, 1e-12)
	require.InDelta(t, got.TotalCost, got.InputCost+got.OutputCost+got.CacheWriteCost+got.CacheReadCost, 1e-12)
}

func TestPlazaNative1hWithFlatChannelPrice(t *testing.T) {
	prices := newStubPricingServiceFromMap(map[string]*LiteLLMModelPricing{"native": {InputCostPerToken: 2e-6, OutputCostPerToken: 8e-6, CacheCreationInputTokenCost: 3e-6, CacheCreationInputTokenCostAbove1hr: 6e-6}})
	svc := newPlazaChannelService(nil, nil, prices)
	ch := plazaPricedChannel(1, "channel", []int64{1}, PlatformAnthropic, "native")
	ch.ModelPricing[0].CacheWritePrice = floatPtr(4e-6)
	svc.repo = makeStandardRepo(ch, map[int64]string{1: PlatformAnthropic})
	group := &Group{ID: 1, Platform: PlatformAnthropic}
	model := PlazaModel{Name: "native", Platform: PlatformAnthropic}
	svc.fillDisplayPricing(context.Background(), &model, group)
	require.NotNil(t, model.Pricing.CacheWrite1hPrice)
	require.InDelta(t, 4e-6, *model.Pricing.CacheWrite1hPrice, 1e-12)
}

func TestPlazaEstimateUnitModes(t *testing.T) {
	for _, tc := range []struct {
		mode           BillingMode
		tier           string
		count, seconds int
		want           float64
	}{
		{BillingModeImage, "2K", 3, 0, 0.3}, {BillingModeVideo, "720p", 2, 5, 1.0}, {BillingModePerRequest, "", 4, 0, 0.4},
	} {
		t.Run(string(tc.mode), func(t *testing.T) {
			svc := newPlazaChannelService(nil, nil, newStubPricingServiceFromMap(nil))
			group := &Group{ID: 1, Platform: PlatformOpenAI, RateMultiplier: 1, ModelPricing: []ChannelModelPricing{{Models: []string{"example"}, BillingMode: tc.mode, PerRequestPrice: floatPtr(.1)}}}
			group.compileModelPricingIndex()
			in := PlazaEstimateInput{GroupID: 1, Platform: PlatformOpenAI, Model: "example", Count: tc.count, SizeTier: tc.tier, DurationSeconds: tc.seconds}
			got, err := svc.estimatePlazaUsage(context.Background(), group, in, nil, time.Now())
			require.NoError(t, err)
			require.InDelta(t, tc.want, got.TotalCost, 1e-12)
			in.Count = 0
			_, err = svc.estimatePlazaUsage(context.Background(), group, in, nil, time.Now())
			require.ErrorIs(t, err, ErrPlazaEstimateInvalid)
		})
	}
}

func TestPlazaDeepSeekOfficialTimePricing(t *testing.T) {
	const model = "deepseek-v4-pro"
	prices := newStubPricingServiceFromMap(map[string]*LiteLLMModelPricing{model: {InputCostPerToken: 2e-6, OutputCostPerToken: 8e-6}})
	svc := newPlazaChannelService(nil, nil, prices)
	group := &Group{ID: 1, Platform: PlatformOpenAI, RateMultiplier: 1}
	resolver := NewModelPricingResolver(svc, svc.billingService)
	off, err := svc.plazaTokenSchedule(context.Background(), resolver, model, group, group.Platform)
	require.NoError(t, err)
	require.Nil(t, off.TimePricing)
	svc.billingService.cfg.Pricing.DeepSeekOffPeakDates = []string{" 2026-10-01 ", "bad"}
	group.DeepSeekPeakPricingEnabled = true
	on, err := svc.plazaTokenSchedule(context.Background(), resolver, model, group, group.Platform)
	require.NoError(t, err)
	require.Equal(t, off.Tiers, on.Tiers)
	require.NotNil(t, on.TimePricing)
	require.True(t, on.TimePricing.WeekdaysOnly)
	require.Equal(t, []string{"2026-10-01"}, on.TimePricing.OffPeakDates)
	require.Equal(t, "Asia/Shanghai", on.TimePricing.Timezone)
	require.Equal(t, []TimePricingPeriod{
		{StartTime: "09:00", EndTime: "12:00", Multiplier: 2},
		{StartTime: "14:00", EndTime: "18:00", Multiplier: 2},
	}, on.TimePricing.Periods)
}
