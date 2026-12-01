//go:build unit

package service

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// W backend/internal/service/gateway_usage_billing.go:1271-1298 counts split
// cache writes toward the pricing interval even when the aggregate is absent.
func TestGatewayCacheWriteSplitChoosesTokenPricingInterval(t *testing.T) {
	billing, resolver, key, model := tokenCostRequestTestFixture()
	svc := &GatewayService{billingService: billing, resolver: resolver}
	pricing := &ResolvedPricing{
		Mode: BillingModeToken, Source: PricingSourceGroup,
		BasePricing: &ModelPricing{},
		Intervals: []PricingInterval{
			{MinTokens: 0, MaxTokens: testPtrInt(1000), InputPrice: testPtrFloat64(1e-6)},
			{MinTokens: 1000, InputPrice: testPtrFloat64(3e-6)},
		},
	}
	for _, tc := range []struct {
		name                                  string
		aggregate, short, long, wantAggregate int
		wantInputCost                         float64
	}{
		{"split_only", 0, 300, 400, 700, 0.0015},
		{"explicit_total_has_priority", 400, 300, 400, 400, 0.0005},
		{"negative_bucket_is_not_usage", -1, -300, 400, 400, 0.0005},
	} {
		t.Run(tc.name, func(t *testing.T) {
			usage := ClaudeUsage{InputTokens: 500, CacheCreationInputTokens: tc.aggregate, CacheCreation5mTokens: tc.short, CacheCreation1hTokens: tc.long}
			require.Equal(t, tc.wantAggregate, usage.billingUsageTokens().CacheCreationTokens)
			cost := svc.calculateTokenCostWithPricing(context.Background(), &ForwardResult{Usage: usage}, key, model, 1.5, time.Time{}, nil, pricing)
			require.InDelta(t, tc.wantInputCost, cost.InputCost, 1e-12)
		})
	}
}
