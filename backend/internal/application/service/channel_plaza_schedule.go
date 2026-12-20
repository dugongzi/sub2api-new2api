package service

import (
	"context"
	"strings"
	"time"
)

// plazaTokenSchedule uses billing's segment boundaries and unit prices. Decide whether
// to publish the 1h field before merging tiers: equal amounts may have different TTL offers.
func (s *ChannelService) plazaTokenSchedule(ctx context.Context, resolver *ModelPricingResolver, model string, group *Group, platform string) (*ContextPricingSchedule, error) {
	if platform != "" {
		ctx = WithResolvedTargetPlatform(ctx, platform)
	}
	input := PricingInput{Model: model, Group: group}
	if group != nil {
		input.GroupID = &group.ID
	}
	resolved := resolver.Resolve(ctx, input)
	if resolved == nil {
		return nil, ErrModelPricingUnavailable
	}
	if resolved.Mode != "" && resolved.Mode != BillingModeToken {
		return nil, nil
	}
	base, _ := s.billingService.GetModelPricing(model)
	has1h := base != nil && base.SupportsCacheBreakdown && base.CacheCreation1hPrice > 0
	if group != nil {
		ch := s.GetChannelModelPricing(ctx, group.ID, model)
		if ch != nil && (ch.BillingMode == "" || ch.BillingMode == BillingModeToken) {
			has1h = has1h || ch.CacheWrite1hPrice != nil
			if !group.LongContextPricingEnabled && resolved.Source == PricingSourceChannel {
				intervals := filterValidIntervals(ch.Intervals)
				if len(intervals) > 0 {
					first := intervals[0]
					for _, iv := range intervals[1:] {
						if iv.MinTokens < first.MinTokens {
							first = iv
						}
					}
					has1h = has1h || first.CacheWrite1hPrice != nil
				}
			}
		}
		if card := group.modelPricingFor(model); card != nil {
			has1h = has1h || card.CacheWrite1hPrice != nil
		}
	}
	schedule := resolvedTimePricingSchedule(resolved)
	if group != nil && group.DeepSeekPeakPricingEnabled && isDeepSeekModel(model) &&
		(resolved.Source == PricingSourceLiteLLM || resolved.Source == PricingSourceFallback) &&
		resolved.BasePricing != nil && resolved.BasePricing.priceOverrides == (tokenPriceOverrides{}) {
		// Probe the base price independently of the current clock. The UI
		// applies the advertised schedule once, just as billing does.
		standard := *resolved
		standard.deepSeekPeakPricingDisabled = true
		resolved = &standard
		var offPeakDates []string
		if cfg := s.billingService.cfg; cfg != nil {
			for _, value := range cfg.Pricing.DeepSeekOffPeakDates {
				date := strings.TrimSpace(value)
				if _, err := time.Parse(time.DateOnly, date); err == nil {
					offPeakDates = append(offPeakDates, date)
				}
			}
		}
		schedule = &TimePricingSchedule{
			OffPeakDates: offPeakDates,
			Timezone:     "Asia/Shanghai", WeekdaysOnly: true,
			Periods: []TimePricingPeriod{
				{StartTime: "09:00", EndTime: "12:00", Multiplier: 2},
				{StartTime: "14:00", EndTime: "18:00", Multiplier: 2},
			},
		}
	}
	req := TokenCostRequest{Ctx: ctx, Model: model, Group: group, RateMultiplier: 1, Resolver: resolver, Resolved: resolved}
	probe := func(tokens UsageTokens) (*CostBreakdown, error) {
		req.Tokens = tokens
		return s.billingService.CalculateTokenCostForRequest(req)
	}
	plan := s.billingService.contextPricingBreakpoints(resolver, resolved, model)
	var tiers []ContextPricingTier
	for _, seg := range buildContextSegments(plan.bounds) {
		tier, err := probeContextTier(seg, resolved, probe)
		if err != nil {
			return nil, err
		}
		iv := FindMatchingInterval(resolved.Intervals, seg.min+1)
		if !has1h && (iv == nil || iv.CacheWrite1hPrice == nil) {
			tier.CacheWrite1h = nil
		}
		tiers = append(tiers, tier)
	}
	tiers = mergeEqualContextTiers(tiers)
	applyContextTierLabels(tiers, plan)
	return &ContextPricingSchedule{Basis: ContextPricingBasisWholeRequest, Tiers: tiers, TimePricing: schedule}, nil
}
