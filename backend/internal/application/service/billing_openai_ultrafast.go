package service

import (
	"time"

	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/openai"
	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/timezone"
)

// The official Ultrafast card is 6x Standard for Astra and GPT-6.1 Sol.
// Attach the policy to a copy so dynamic/channel price snapshots stay immutable.
// Other models keep their existing behavior until an official card is available.
func applyOpenAIUltrafastPricingPolicy(model string, pricing *ModelPricing) *ModelPricing {
	if pricing == nil || (!isOpenAIGPT6AstraModel(model) && !isOpenAIGPT61SolModel(model)) {
		return pricing
	}
	cloned := *pricing
	cloned.UltrafastCostMultiplier = 6
	return &cloned
}

// openAIUltrafastMultiplier is ported from billing_service.go at W.
func openAIUltrafastMultiplier(model string, at time.Time) float64 {
	if at.IsZero() {
		at = timezone.Now()
	}
	if openai.GPT62ModelID(model) != "" && at.Before(time.Date(2027, time.March, 1, 8, 0, 0, 0, time.UTC)) {
		return 3
	}
	return 6
}

// openAIModelSupportsUltrafast mirrors W backend/internal/service/openai_gateway_request_body.go:2266-2273.
func openAIModelSupportsUltrafast(model string) bool {
	normalized := normalizeKnownOpenAICodexModel(model)
	return isOpenAIGPT6AstraModel(normalized) || normalized == "gpt-6.1-sol" || normalized == "gpt-6.2-sol" || normalized == "gpt-6.2-astra"
}
