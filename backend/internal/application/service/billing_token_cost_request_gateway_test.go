//go:build unit

package service

import (
	"context"
	"testing"
	"time"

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

func TestOpenAITokenCostRequestMainPathStreamAndNonStream(t *testing.T) {
	for _, stream := range []bool{false, true} {
		t.Run(map[bool]string{false: "non-stream", true: "stream"}[stream], func(t *testing.T) {
			billing, resolver, apiKey, model := tokenCostRequestTestFixture()
			svc := &OpenAIGatewayService{billingService: billing, resolver: resolver}
			cost, _, err := svc.calculateOpenAIRecordUsageTokenCost(
				context.Background(), apiKey, model, 1.5, time.Time{}, nil,
				UsageTokens{InputTokens: 1_000_000}, "", "", true, false, nil,
			)
			require.NoError(t, err)
			require.InDelta(t, 2, cost.TotalCost, 1e-12)
			require.InDelta(t, 3, cost.ActualCost, 1e-12)
		})
	}
}
