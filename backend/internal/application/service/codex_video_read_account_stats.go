package service

import (
	"context"
	"strings"
	"time"
)

func applyAccountStatsCostWithTurns(ctx context.Context, turns []OpenAITurnUsage, log *UsageLog, cs *ChannelService, bs *BillingService, accountID, groupID int64, model, requested string, tokens UsageTokens, total float64, pricingAt time.Time, longEnabled bool) {
	if len(turns) == 0 {
		applyAccountStatsCost(ctx, log, cs, bs, accountID, groupID, model, requested, tokens, total, pricingAt, longEnabled)
		return
	}
	if model == "" {
		model = requested
	}
	if cs == nil || model == "" || log == nil {
		return
	}
	ch, err := cs.GetChannelForGroup(ctx, groupID)
	if err != nil || ch == nil {
		return
	}
	platform := cs.GetGroupPlatform(ctx, groupID)
	var sum float64
	for _, rule := range ch.AccountStatsPricingRules {
		if !matchAccountStatsRule(&rule, accountID, groupID) {
			continue
		}
		price := findPricingForModel(rule.Pricing, platform, strings.ToLower(model))
		if price == nil {
			continue
		}
		if price.BillingMode == BillingModePerRequest || price.BillingMode == BillingModeVideo || price.BillingMode == BillingModeImage {
			if cost := calculatePerRequestStatsCost(price, 1); cost != nil {
				sum = *cost
			}
		} else {
			for _, turn := range turns {
				if cost := calculateTokenStatsCost(price, turn.billingUsageTokens()); cost != nil {
					sum += *cost
				}
			}
		}
		if sum > 0 {
			if log.ReasoningEffort != nil {
				sum *= reasoningEffortBillingMultiplier(*log.ReasoningEffort, price.ReasoningEffortMultipliers)
			}
			log.AccountStatsCost = &sum
			return
		}
		break
	}
	if ch.ApplyPricingToAccountStats {
		sum = total
	} else if bs != nil {
		for _, turn := range turns {
			tier := ""
			if turn.ServiceTier != nil {
				tier = *turn.ServiceTier
			}
			if cost := tryModelFilePricing(bs, model, turn.billingUsageTokens(), tier, pricingAt, longEnabled); cost != nil {
				sum += *cost
			}
		}
	}
	if sum > 0 {
		log.AccountStatsCost = &sum
	}
}
