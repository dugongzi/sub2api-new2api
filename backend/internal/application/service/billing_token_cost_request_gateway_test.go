//go:build unit

package service

import (
	"context"
	"testing"

	"github.com/DR-lin-eng/sub2api-no2api/internal/platform/config"
	"github.com/stretchr/testify/require"
)

func tokenCostRequestTestFixture() (*BillingService, *ModelPricingResolver, *APIKey, string) {
	model := "f1-token-cost-test"
	price := 2e-6
	billing := NewBillingService(&config.Config{}, nil)
	group := &Group{ID: 77, Platform: PlatformOpenAI, ModelPricing: []ChannelModelPricing{{
		Models: []string{model}, BillingMode: BillingModeToken, InputPrice: &price,
	}}}
	group.compileModelPricingIndex()
	return billing, NewModelPricingResolver(nil, billing), &APIKey{GroupID: &group.ID, Group: group}, model
}

func TestGatewayTokenCostRequestMainPathStreamAndNonStream(t *testing.T) {
	for _, stream := range []bool{false, true} {
		t.Run(map[bool]string{false: "non-stream", true: "stream"}[stream], func(t *testing.T) {
			billing, resolver, apiKey, model := tokenCostRequestTestFixture()
			svc := &GatewayService{billingService: billing, resolver: resolver}
			cost := svc.calculateRecordUsageCost(context.Background(), &ForwardResult{
				Model: model, Stream: stream, Usage: ClaudeUsage{InputTokens: 1_000_000},
			}, apiKey, model, 1.5, 1, nil)
			require.InDelta(t, 2, cost.TotalCost, 1e-12)
			require.InDelta(t, 3, cost.ActualCost, 1e-12)
		})
	}
}

// W backend/internal/service/gateway_usage_billing.go:1288-1323 routes Gemini
// token settlement through the catalog-backed request calculator. The old L
// request-only Gemini threshold is intentionally replaced by the W catalog rule.
func TestGatewayGeminiTokenCostRequestUsesCatalogLongContextPolicy(t *testing.T) {
	billing := NewBillingService(&config.Config{}, nil)
	resolver := NewModelPricingResolver(nil, billing)
	group := &Group{ID: 78, Platform: PlatformGemini, LongContextPricingEnabled: true}
	apiKey := &APIKey{ID: 8, GroupID: &group.ID, Group: group}
	model := "gemini-3.1-pro"
	tokens := UsageTokens{InputTokens: 210_000, OutputTokens: 100}

	legacy, err := billing.CalculateCostWithLongContext(model, tokens, 1.5, 200_000, 2)
	require.NoError(t, err)
	require.InDelta(t, 0.4212, legacy.TotalCost, 1e-12)
	require.InDelta(t, 0.6618, legacy.ActualCost, 1e-12)

	for _, stream := range []bool{false, true} {
		t.Run(map[bool]string{false: "non-stream", true: "stream"}[stream], func(t *testing.T) {
			svc := &GatewayService{billingService: billing, resolver: resolver}
			cost := svc.calculateRecordUsageCost(context.Background(), &ForwardResult{
				Model: model, Stream: stream,
				Usage: ClaudeUsage{InputTokens: tokens.InputTokens, OutputTokens: tokens.OutputTokens},
			}, apiKey, model, 1.5, 1, &recordUsageOpts{LongContextThreshold: 200_000, LongContextMultiplier: 2})
			require.InDelta(t, 0.4212, cost.TotalCost, 1e-12)
			require.InDelta(t, 0.6318, cost.ActualCost, 1e-12)
			require.False(t, cost.LongContextBillingApplied)
			svc.cfg = &config.Config{}
			svc.cfg.Pricing.GeminiLegacyMarginalLongContext = true
			opts := svc.legacyLongContextOpts(&RecordUsageLongContextInput{LongContextThreshold: 200_000, LongContextMultiplier: 2})
			result := &ForwardResult{Model: model, Stream: stream, Usage: ClaudeUsage{InputTokens: tokens.InputTokens, OutputTokens: tokens.OutputTokens}}
			marginal := svc.calculateRecordUsageCost(context.Background(), result, apiKey, model, 1.5, 1, opts)
			require.InDelta(t, legacy.ActualCost, marginal.ActualCost, 1e-12)
			disabledGroup := &Group{ID: 79, Platform: PlatformGemini}
			disabled := svc.calculateRecordUsageCost(context.Background(), result, &APIKey{GroupID: &disabledGroup.ID, Group: disabledGroup}, model, 1.5, 1, opts)
			require.InDelta(t, cost.ActualCost, disabled.ActualCost, 1e-12)
		})
	}
}
