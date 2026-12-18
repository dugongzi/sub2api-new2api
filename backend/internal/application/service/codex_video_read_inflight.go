package service

import (
	"context"
	"math"
	"strings"
	"time"

	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/openai"
	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/openaivideo"
)

func videoSatAddInt(a, b int) int {
	if a <= 0 {
		return b
	}
	if b <= 0 {
		return a
	}
	if a > math.MaxInt-b {
		return math.MaxInt
	}
	return a + b
}
func videoSatMulInt(a, b int) int {
	if a <= 0 || b <= 0 {
		return 0
	}
	if a > math.MaxInt/b {
		return math.MaxInt
	}
	return a * b
}

// estimateVideoTurns prices each replay separately, using one frozen pricing instant
// and one resolved price card for all rounds.
func (d inflightEstimateDeps) estimateVideoTurns(ctx context.Context, apiKey *APIKey, model string, req InflightEstimateRequest, resolved *ResolvedPricing, inputTokens, outputTokens int, textRate float64, pricingAt time.Time) float64 {
	const defaultInflightMultiTurnMaxInputTokens = 200000
	if pricingAt.IsZero() {
		pricingAt = time.Now()
	}
	engine := d.billing
	resolver := d.resolver
	effectiveTier := ""
	switch normalizeBillingServiceTier(req.ServiceTier) {
	case "ultrafast":
		effectiveTier = "ultrafast"
	case "priority", "fast":
		if apiKey == nil || apiKey.Group == nil || !apiKey.Group.FreeOpenAIFast {
			effectiveTier = "priority"
		}
	}
	if (req.Turns > 1 || req.ExtraTurnBodyBytes > 0) && apiKey != nil && apiKey.Group != nil {
		if apiKey.Group.ForceOpenAIUltrafast && (isOpenAIGPT6AstraModel(model) || isOpenAIGPT61SolModel(model) || openai.GPT62ModelID(model) != "") {
			effectiveTier = "ultrafast"
		} else if effectiveTier == "" && apiKey.Group.ForceOpenAIFast && !apiKey.Group.FreeOpenAIFast {
			effectiveTier = "priority"
		}
	}
	tokenCostForTurn := func(inTok, outTok int) float64 {
		var baseCost float64
		var pricing *ModelPricing
		if resolved != nil && (resolved.Mode == BillingModeToken || resolved.Mode == "") && d.resolver != nil {
			pricing = d.resolver.GetIntervalPricing(resolved, inTok)
		}
		if pricing == nil && d.billing != nil {
			pricing, _ = d.billing.GetModelPricing(model)
		}
		if pricing != nil {
			baseCost = (float64(inTok)*pricing.InputPricePerToken + float64(outTok)*pricing.OutputPricePerToken) * textRate * resolvedChannelTimeMultiplier(resolved, pricingAt)
		}
		if engine != nil && (resolved != nil || resolver == nil) {
			best := baseCost
			evalEffort := func(effort string) {
				costInput := CostInput{
					Ctx:             ctx,
					Model:           model,
					Tokens:          UsageTokens{InputTokens: inTok, OutputTokens: outTok},
					RequestCount:    1,
					RateMultiplier:  textRate,
					PricingAt:       pricingAt,
					ServiceTier:     effectiveTier,
					ReasoningEffort: effort,
					Resolver:        resolver,
					Resolved:        resolved,
				}
				if apiKey != nil && apiKey.Group != nil {
					costInput.GroupID = &apiKey.Group.ID
					costInput.Group = apiKey.Group
				}
				if b, err := engine.CalculateCostUnified(costInput); err == nil && b != nil && validCost(b.ActualCost) && b.ActualCost > best {
					best = b.ActualCost
				}
			}
			evalEffort(req.ReasoningEffort)
			if strings.EqualFold(req.ReasoningEffort, "max") {
				evalEffort("xhigh")
			}
			return best
		}
		return baseCost
	}
	turns := min(max(req.Turns, 1), openaivideo.MaxInferenceTurns)
	extra := req.ExtraTurnBodyBytes
	if extra < 0 {
		extra = 0
	}
	extraTokens := min(extra/inflightInputBytesPerTokenEstimate, defaultInflightMultiTurnMaxInputTokens)
	var sum float64
	for turn := 0; turn < turns; turn++ {
		if turn > 0 {
			replayTokens := videoSatMulInt(turn, outputTokens)
			tIn := videoSatAddInt(inputTokens, videoSatAddInt(extraTokens, replayTokens))
			sum += tokenCostForTurn(tIn, outputTokens)
			continue
		}
		sum += tokenCostForTurn(inputTokens, outputTokens)
	}
	return sum
}
