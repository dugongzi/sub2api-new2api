package service

import (
	"context"
	"errors"
	"fmt"
	"math"
	"time"
)

var ErrPlazaEstimateInvalid = errors.New("invalid model plaza estimate")

// PlazaEstimateInput contains disjoint token counts. No text, prices or rates are accepted.
type PlazaEstimateInput struct {
	Count               int    `json:"count" binding:"gte=0,lte=10000"`
	DurationSeconds     int    `json:"duration_seconds" binding:"gte=0,lte=15"`
	SizeTier            string `json:"size_tier" binding:"max=64"`
	GroupID             int64  `json:"group_id" binding:"required,gt=0"`
	Model               string `json:"model" binding:"required,max=256"`
	Platform            string `json:"platform" binding:"required,max=64"`
	InputTokens         int    `json:"input_tokens" binding:"gte=0,lte=10000000"`
	OutputTokens        int    `json:"output_tokens" binding:"gte=0,lte=10000000"`
	CacheReadTokens     int    `json:"cache_read_tokens" binding:"gte=0,lte=10000000"`
	CacheWriteTokens    int    `json:"cache_write_tokens" binding:"gte=0,lte=10000000"`
	CacheWrite1hTokens  int    `json:"cache_write_1h_tokens" binding:"gte=0,lte=10000000"`
	CacheWrite12hTokens int    `json:"cache_write_12h_tokens" binding:"gte=0,lte=10000000"`
}

type PlazaEstimate struct {
	Units          int         `json:"units,omitempty"`
	BillingMode    BillingMode `json:"billing_mode,omitempty"`
	InputCost      float64     `json:"input_cost"`
	OutputCost     float64     `json:"output_cost"`
	CacheWriteCost float64     `json:"cache_write_cost"`
	CacheReadCost  float64     `json:"cache_read_cost"`
	TotalCost      float64     `json:"total_cost"`
	GroupRate      float64     `json:"group_rate"`
	PeakMultiplier float64     `json:"peak_multiplier"`
	TimeMultiplier float64     `json:"time_multiplier"`
	ContextTokens  int         `json:"context_tokens"`
	ContextTier    string      `json:"context_tier"`
	PricingAt      time.Time   `json:"pricing_at"`
}

// EstimatePlazaUsage only reads group/pricing data and calls the pure billing calculator.
// The HTTP caller must first authorize the exact group/model/platform via listVisibleGroups.
func (s *ChannelService) EstimatePlazaUsage(ctx context.Context, in PlazaEstimateInput, userRate *float64, at time.Time) (*PlazaEstimate, error) {
	if s.billingService == nil || s.groupRepo == nil {
		return nil, ErrModelPricingUnavailable
	}
	group, err := s.groupRepo.GetByID(ctx, in.GroupID)
	if err != nil {
		return nil, err
	}
	if group == nil || !group.IsActive() {
		return nil, ErrModelPricingUnavailable
	}
	return s.estimatePlazaUsage(ctx, group, in, userRate, at)
}

func (s *ChannelService) estimatePlazaUsage(ctx context.Context, group *Group, in PlazaEstimateInput, userRate *float64, at time.Time) (*PlazaEstimate, error) {
	total := 0
	for _, n := range []int{in.InputTokens, in.OutputTokens, in.CacheReadTokens, in.CacheWriteTokens, in.CacheWrite1hTokens, in.CacheWrite12hTokens} {
		if n < 0 || n > 10000000 {
			return nil, ErrPlazaEstimateInvalid
		}
		total += n
	}
	if total > 10000000 || in.CacheWrite1hTokens > 0 && in.CacheWrite12hTokens > 0 {
		return nil, ErrPlazaEstimateInvalid
	}
	ctx = WithResolvedTargetPlatform(ctx, in.Platform)
	resolver := NewModelPricingResolver(s, s.billingService)
	resolved := resolver.Resolve(ctx, PricingInput{Model: in.Model, Group: group, GroupID: &group.ID})
	if resolved == nil {
		return nil, ErrModelPricingUnavailable
	}
	if resolved.Mode != BillingModeToken && resolved.Mode != "" {
		return s.estimatePlazaUnits(ctx, group, in, userRate, at, resolver, resolved, total)
	}
	if in.Count != 0 || in.DurationSeconds != 0 || in.SizeTier != "" {
		return nil, ErrPlazaEstimateInvalid
	}
	contextTokens := in.InputTokens + in.CacheReadTokens + in.CacheWriteTokens + in.CacheWrite1hTokens + in.CacheWrite12hTokens
	// Gate optional buckets using the same display schedule; a billing fallback is not a TTL offer.
	sched, err := s.plazaTokenSchedule(ctx, resolver, in.Model, group, in.Platform)
	if err != nil {
		return nil, err
	}
	if sched == nil || len(sched.Tiers) == 0 {
		return nil, ErrModelPricingUnavailable
	}
	var tier *ContextPricingTier
	for i := range sched.Tiers {
		t := &sched.Tiers[i]
		if (contextTokens > t.MinTokens || t.MinTokens == 0) && (t.MaxTokens == nil || contextTokens <= *t.MaxTokens) {
			tier = t
			break
		}
	}
	if tier == nil {
		return nil, ErrModelPricingUnavailable
	}
	for _, field := range []struct {
		n     int
		price *float64
	}{
		{in.InputTokens, tier.Input}, {in.OutputTokens, tier.Output}, {in.CacheReadTokens, tier.CacheRead},
		{in.CacheWriteTokens, tier.CacheWrite}, {in.CacheWrite1hTokens, tier.CacheWrite1h}, {in.CacheWrite12hTokens, tier.CacheWrite12h},
	} {
		if field.n > 0 && field.price == nil {
			return nil, fmt.Errorf("%w: token bucket is not offered", ErrPlazaEstimateInvalid)
		}
	}
	base := group.RateMultiplier
	if userRate != nil {
		base = *userRate
	}
	if math.IsNaN(base) || math.IsInf(base, 0) || base < 0 {
		return nil, ErrModelPricingUnavailable
	}
	peak := group.PeakMultiplierAt(at)
	tokens := UsageTokens{InputTokens: in.InputTokens, OutputTokens: in.OutputTokens, CacheReadTokens: in.CacheReadTokens,
		CacheCreationTokens: in.CacheWriteTokens + in.CacheWrite1hTokens + in.CacheWrite12hTokens}
	if in.CacheWrite12hTokens > 0 {
		tokens.CacheCreation30mTokens = in.CacheWriteTokens
		tokens.CacheCreation12hTokens = in.CacheWrite12hTokens
	} else if in.CacheWrite1hTokens > 0 {
		tokens.CacheCreation5mTokens = in.CacheWriteTokens
		tokens.CacheCreation1hTokens = in.CacheWrite1hTokens
	}
	cost, err := s.billingService.CalculateTokenCostForRequest(TokenCostRequest{Ctx: ctx, Model: in.Model, Group: group,
		Tokens: tokens, RateMultiplier: base * peak, PricingAt: at, Resolver: resolver, Resolved: resolved})
	if err != nil {
		return nil, err
	}
	if math.IsNaN(cost.ActualCost) || math.IsInf(cost.ActualCost, 0) {
		return nil, ErrModelPricingUnavailable
	}
	rate := base * peak
	return &PlazaEstimate{InputCost: cost.InputCost * rate, OutputCost: cost.OutputCost * rate,
		CacheWriteCost: cost.CacheCreationCost * rate, CacheReadCost: cost.CacheReadCost * rate,
		TotalCost: cost.ActualCost, GroupRate: base, PeakMultiplier: peak, TimeMultiplier: resolvedChannelTimeMultiplier(resolved, at),
		ContextTokens: contextTokens, ContextTier: tier.Label, PricingAt: at}, nil
}

// Media gateway cost helpers apply model cards, group overrides and channel tiers in settlement order.
func (s *ChannelService) estimatePlazaUnits(ctx context.Context, group *Group, in PlazaEstimateInput, userRate *float64, at time.Time, resolver *ModelPricingResolver, resolved *ResolvedPricing, tokenCount int) (*PlazaEstimate, error) {
	if in.Count < 1 || in.Count > 10000 || (tokenCount != 0 && (resolved.Mode != BillingModePerRequest || tokenCount != in.InputTokens)) {
		return nil, ErrPlazaEstimateInvalid
	}
	if resolved.Mode != BillingModeVideo && in.DurationSeconds != 0 {
		return nil, ErrPlazaEstimateInvalid
	}
	rate := group.RateMultiplier
	if userRate != nil {
		rate = *userRate
	}
	key := &APIKey{GroupID: &group.ID, Group: group}
	media := OpenAIGatewayService{resolver: resolver, billingService: s.billingService, channelService: s}
	units := in.Count
	peak := 1.0
	var cost *CostBreakdown
	var err error
	switch resolved.Mode {
	case BillingModeImage:
		if _, ok := ClassifyImageBillingTier(in.SizeTier); !ok {
			return nil, ErrPlazaEstimateInvalid
		}
		rate = resolveImageRateMultiplier(key, rate)
		cost, err = media.calculateOpenAIImageCost(ctx, in.Model, key, &OpenAIForwardResult{ImageCount: in.Count, ImageSize: in.SizeTier}, rate)
	case BillingModeVideo:
		if _, ok := LookupVideoBillingResolution(in.SizeTier); !ok || in.DurationSeconds < 1 || NormalizeVideoBillingDurationSecondsOrDefault(in.DurationSeconds) != in.DurationSeconds {
			return nil, ErrPlazaEstimateInvalid
		}
		units *= in.DurationSeconds
		rate = resolveVideoRateMultiplier(key, rate)
		cost, err = media.calculateOpenAIVideoCost(ctx, in.Model, key, &OpenAIForwardResult{VideoCount: in.Count, VideoDurationSeconds: in.DurationSeconds, VideoResolution: in.SizeTier}, rate)
	case BillingModePerRequest:
		// Unlabelled context-dependent request tiers need real input usage; do not quote a guessed tier.
		if len(resolved.RequestTiers) > 0 && !requestTiersHaveLabels(resolved.RequestTiers) {
			if in.SizeTier != "" || resolver.GetRequestTierPriceByContext(resolved, in.InputTokens) == 0 && resolved.DefaultPerRequestPrice == 0 {
				return nil, ErrModelPricingUnavailable
			}
		} else if len(resolved.RequestTiers) > 0 {
			matched := false
			for _, tier := range resolved.RequestTiers {
				if tier.TierLabel != "" && tier.TierLabel == in.SizeTier && tier.PerRequestPrice != nil {
					matched = true
					break
				}
			}
			if !matched {
				return nil, ErrPlazaEstimateInvalid
			}
		} else if in.SizeTier != "" || resolved.channelPricing == nil || resolved.channelPricing.PerRequestPrice == nil {
			return nil, ErrPlazaEstimateInvalid
		}
		if _, video := LookupVideoBillingResolution(in.SizeTier); video && IsMultimodal(group.Platform) {
			rate = resolveVideoRateMultiplier(key, rate)
		} else {
			peak = group.PeakMultiplierAt(at)
		}
		cost, err = s.billingService.CalculateCostUnified(CostInput{Ctx: ctx, Group: group, GroupID: &group.ID, Model: in.Model, Resolver: resolver, Resolved: resolved, RateMultiplier: rate * peak, Tokens: UsageTokens{InputTokens: in.InputTokens}, RequestCount: in.Count, SizeTier: in.SizeTier, PricingAt: at})
	default:
		return nil, ErrPlazaEstimateInvalid
	}
	if err != nil || cost == nil || math.IsNaN(cost.ActualCost) || math.IsInf(cost.ActualCost, 0) {
		return nil, ErrModelPricingUnavailable
	}
	return &PlazaEstimate{Units: units, BillingMode: resolved.Mode, TotalCost: cost.ActualCost, GroupRate: rate, PeakMultiplier: peak, TimeMultiplier: 1, ContextTier: in.SizeTier, PricingAt: at}, nil
}
