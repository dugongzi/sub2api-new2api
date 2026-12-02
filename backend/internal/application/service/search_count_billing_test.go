//go:build unit

package service

import (
	"context"
	"testing"
	"time"

	"github.com/DR-lin-eng/sub2api-no2api/internal/platform/config"
	"github.com/stretchr/testify/require"
)

func searchCountBillingTestFixture() (*BillingService, *ModelPricingResolver, *APIKey, string) {
	const model = "search-count-billing-test"
	inputPrice := 2e-6
	searchPricePer1k := 4.0
	billing := NewBillingService(&config.Config{}, nil)
	group := &Group{
		ID:               77,
		Platform:         PlatformOpenAI,
		SearchPricePer1k: &searchPricePer1k,
		ModelPricing: []ChannelModelPricing{{
			Models:      []string{model},
			BillingMode: BillingModeToken,
			InputPrice:  &inputPrice,
		}},
	}
	group.compileModelPricingIndex()
	return billing, NewModelPricingResolver(nil, billing), &APIKey{ID: 7, GroupID: &group.ID, Group: group}, model
}

func TestGatewaySearchCountSurchargeStreamAndNonStream(t *testing.T) {
	for _, stream := range []bool{false, true} {
		t.Run(map[bool]string{false: "non-stream", true: "stream"}[stream], func(t *testing.T) {
			billing, resolver, apiKey, model := searchCountBillingTestFixture()
			svc := &GatewayService{billingService: billing, resolver: resolver}
			cost := svc.calculateRecordUsageCost(context.Background(), &ForwardResult{
				Model: model, Stream: stream, SearchCount: 3, Usage: ClaudeUsage{InputTokens: 1_000_000},
			}, apiKey, model, 1.5, 1, nil)

			require.NotNil(t, cost)
			require.InDelta(t, 2.012, cost.TotalCost, 1e-12)
			require.InDelta(t, 3.018, cost.ActualCost, 1e-12)
		})
	}
}

func TestGatewaySearchCountOnlyAddsSurcharge(t *testing.T) {
	billing, resolver, apiKey, model := searchCountBillingTestFixture()
	svc := &GatewayService{billingService: billing, resolver: resolver}
	cost := svc.calculateRecordUsageCost(context.Background(), &ForwardResult{
		Model: model, SearchCount: 3,
	}, apiKey, model, 1.5, 1, nil)

	require.NotNil(t, cost)
	require.InDelta(t, 0.012, cost.TotalCost, 1e-12)
	require.InDelta(t, 0.018, cost.ActualCost, 1e-12)
}

func TestOpenAISearchCountSurchargeStreamAndNonStream(t *testing.T) {
	for _, stream := range []bool{false, true} {
		t.Run(map[bool]string{false: "non-stream", true: "stream"}[stream], func(t *testing.T) {
			billing, resolver, apiKey, model := searchCountBillingTestFixture()
			svc := &OpenAIGatewayService{billingService: billing, resolver: resolver}
			resolution, err := svc.calculateOpenAIRecordUsageCostWithResolution(
				context.Background(), &OpenAIForwardResult{Model: model, Stream: stream, SearchCount: 3}, apiKey, []string{model},
				1.5, 1, 1, 2.5, time.Time{}, UsageTokens{InputTokens: 1_000_000}, "", true, false,
			)

			require.NoError(t, err)
			require.NotNil(t, resolution.Cost)
			require.InDelta(t, 2.012, resolution.Cost.TotalCost, 1e-12)
			require.InDelta(t, 3.03, resolution.Cost.ActualCost, 1e-12)
			require.Equal(t, model, resolution.BillingModel)
		})
	}
}

func TestOpenAISearchCountOnlyWithoutBillingModel(t *testing.T) {
	billing, resolver, apiKey, _ := searchCountBillingTestFixture()
	svc := &OpenAIGatewayService{billingService: billing, resolver: resolver}
	resolution, err := svc.calculateOpenAIRecordUsageCostWithResolution(
		context.Background(), &OpenAIForwardResult{SearchCount: 3}, apiKey, nil,
		1.5, 1, 1, 2.5, time.Time{}, UsageTokens{}, "", true, false,
	)

	require.NoError(t, err)
	require.NotNil(t, resolution.Cost)
	require.InDelta(t, 0.012, resolution.Cost.TotalCost, 1e-12)
	require.InDelta(t, 0.03, resolution.Cost.ActualCost, 1e-12)
	require.Empty(t, resolution.BillingModel)
}

func TestOpenAISearchSurchargeDoesNotMaskTokenPricingError(t *testing.T) {
	billing := NewBillingService(&config.Config{}, nil)
	searchPricePer1k := 4.0
	group := &Group{ID: 88, Platform: PlatformOpenAI, SearchPricePer1k: &searchPricePer1k}
	apiKey := &APIKey{ID: 8, GroupID: &group.ID, Group: group}
	svc := &OpenAIGatewayService{billingService: billing}

	_, err := svc.calculateOpenAIRecordUsageCostWithResolution(
		context.Background(), &OpenAIForwardResult{SearchCount: 3}, apiKey, []string{"unpriced-search-surcharge-model"},
		1, 1, 1, 1, time.Time{}, UsageTokens{InputTokens: 1_000_000}, "", true, false,
	)

	require.ErrorIs(t, err, ErrModelPricingUnavailable)
}

func TestStandaloneSearchBillingRates(t *testing.T) {
	billing, resolver, key, model := searchCountBillingTestFixture()
	svc := &OpenAIGatewayService{billingService: billing, resolver: resolver}
	alphaRate := 0.13
	key.Group.WebSearchPricePerCall = &alphaRate
	zero := 0.0
	for _, tc := range []struct {
		name   string
		per1k  *float64
		result OpenAIForwardResult
		want   float64
	}{
		{"configured Grok rate", key.Group.SearchPricePer1k, OpenAIForwardResult{GrokStandaloneSearch: true}, 0.004},
		{"free Grok search", &zero, OpenAIForwardResult{GrokStandaloneSearch: true}, 0},
		{"default Grok rate", nil, OpenAIForwardResult{GrokStandaloneSearch: true}, 0.005},
		{"Codex alpha rate", &zero, OpenAIForwardResult{WebSearchCalls: 1}, alphaRate},
	} {
		t.Run(tc.name, func(t *testing.T) {
			key.Group.SearchPricePer1k = tc.per1k
			// Standalone calls retain token usage for reporting and bill one search.
			resolution, err := svc.calculateOpenAIRecordUsageCostWithResolution(context.Background(), &tc.result, key, []string{model},
				1, 1, 1, 2.5, time.Time{}, UsageTokens{InputTokens: 1_000_000}, "", true, false)
			require.NoError(t, err)
			require.NotNil(t, resolution.Cost)
			require.InDelta(t, tc.want, resolution.Cost.TotalCost, 1e-12)
			require.InDelta(t, tc.want*2.5, resolution.Cost.ActualCost, 1e-12)
		})
	}
}
