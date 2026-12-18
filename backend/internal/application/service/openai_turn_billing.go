package service

import (
	"context"
	"time"
)

// Keep the billable tier on every turn. Free Fast changes only the customer
// calculation and never mutates the result retained for cost or retries.
type OpenAITurnUsage struct {
	OpenAIUsage
	RequestedTier *string
}

func (s *OpenAIGatewayService) openAISettlementTier(account *Account, result *OpenAIForwardResult) *string {
	return resolveOpenAIBillingServiceTier(account, result.ServiceTier, result.Usage.ServiceTier).Billing
}

func standardFastTurns(result *OpenAIForwardResult, key *APIKey, account *Account, tier string) (*OpenAIForwardResult, bool) {
	if len(result.TurnUsages) == 0 {
		return result, groupBillsOpenAIFastAtStandard(key, account, tier)
	}
	var standard *OpenAIForwardResult
	for i, t := range result.TurnUsages {
		if t.ServiceTier == nil || !groupBillsOpenAIFastAtStandard(key, account, *t.ServiceTier) {
			continue
		}
		if standard == nil {
			v := *result
			v.TurnUsages = append([]OpenAITurnUsage(nil), result.TurnUsages...)
			standard = &v
		}
		standard.TurnUsages[i].ServiceTier = nil
	}
	return standard, standard != nil
}

func (s *OpenAIGatewayService) calculateResultTokenCost(
	ctx context.Context, result *OpenAIForwardResult, key *APIKey, model string, multiplier float64, pricingAt time.Time, image *float64, tokens UsageTokens, tier, effort string, longEnabled, exempt bool, resolved *ResolvedPricing,
) (*CostBreakdown, *ResolvedPricing, error) {
	if result == nil || len(result.TurnUsages) == 0 {
		return s.calculateOpenAIRecordUsageTokenCost(ctx, key, model, multiplier, pricingAt, image, tokens, tier, effort, longEnabled, exempt, resolved)
	}
	if resolved == nil && s.resolver != nil && key != nil && key.Group != nil {
		resolved = s.resolver.Resolve(ctx, PricingInput{Model: model, GroupID: &key.Group.ID, Group: key.Group})
	}
	// Per-request prices are applied once using the largest input window.
	once := resolved != nil && resolved.Mode != "" && resolved.Mode != BillingModeToken
	var total CostBreakdown
	largest := -1
	for _, turn := range result.TurnUsages {
		current := turn.billingUsageTokens()
		served := ""
		if turn.ServiceTier != nil {
			served = *turn.ServiceTier
		}
		if once {
			if n := current.InputTokens + current.CacheCreationTokens + current.CacheReadTokens; n > largest {
				tokens, tier, largest = current, served, n
			}
			continue
		}
		cost, _, err := s.calculateOpenAIRecordUsageTokenCost(ctx, key, model, multiplier, pricingAt, image, current, served, effort, longEnabled, exempt, resolved)
		if err != nil {
			return nil, resolved, err
		}
		total.InputCost += cost.InputCost
		total.ImageInputCost += cost.ImageInputCost
		total.OutputCost += cost.OutputCost
		total.ImageOutputCost += cost.ImageOutputCost
		total.CacheCreationCost += cost.CacheCreationCost
		total.CacheReadCost += cost.CacheReadCost
		total.TotalCost += cost.TotalCost
		total.ActualCost += cost.ActualCost
		total.LongContextBillingApplied = total.LongContextBillingApplied || cost.LongContextBillingApplied
		total.BillingMode = cost.BillingMode
	}
	if once {
		return s.calculateOpenAIRecordUsageTokenCost(ctx, key, model, multiplier, pricingAt, image, tokens, tier, effort, longEnabled, exempt, resolved)
	}
	return &total, resolved, nil
}
