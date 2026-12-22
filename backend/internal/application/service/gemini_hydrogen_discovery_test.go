package service

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/DR-lin-eng/sub2api-no2api/internal/platform/config"
	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/gemini"
	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/geminicli"
	"github.com/stretchr/testify/require"
)

func TestGeminiHydrogenPricingAndDiscovery(t *testing.T) {
	svc := NewBillingService(&config.Config{}, nil)
	for _, model := range []string{"gemini-4-hydrogen", "models/gemini-4-hydrogen", "projects/p/locations/global/publishers/google/models/gemini-4-hydrogen"} {
		for _, tier := range []string{"", "priority"} {
			cost, err := svc.CalculateCostWithServiceTier(model, UsageTokens{InputTokens: 1000000, OutputTokens: 1000000, CacheReadTokens: 1000000}, 1, tier)
			require.NoError(t, err)
			mult := 1.0
			if tier == "priority" {
				mult = 1.8
			}
			require.InDelta(t, 1.5*mult, cost.InputCost, 1e-12)
			require.InDelta(t, 7.5*mult, cost.OutputCost, 1e-12)
			require.InDelta(t, 0.075*mult, cost.CacheReadCost, 1e-12)
		}
	}
	data, err := os.ReadFile("../../../resources/model-pricing/model_prices_and_context_window.json")
	require.NoError(t, err)
	var raw map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(data, &raw))
	require.Contains(t, raw, "gemini-4-hydrogen")
	pricing := NewPricingService(&config.Config{}, nil)
	cards, err := pricing.parsePricingData(data)
	require.NoError(t, err)
	require.Contains(t, cards, "gemini-4-hydrogen")
	found := false
	for _, model := range geminicli.DefaultModels {
		if model.ID == "gemini-4-hydrogen" {
			found = true
		}
	}
	require.True(t, found)
	require.Equal(t, "models/gemini-4-hydrogen", gemini.FallbackModel("gemini-4-hydrogen").Name)
}
