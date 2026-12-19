//go:build unit

package service

import (
	"os"
	"testing"

	"github.com/DR-lin-eng/sub2api-no2api/internal/platform/config"
	"github.com/stretchr/testify/require"
)

func TestPricingService_CorrectsDefaultCatalogMismatchesAndShipsNewModels(t *testing.T) {
	svc := NewPricingService(&config.Config{Pricing: config.PricingConfig{
		RemoteURL: "https://raw.githubusercontent.com/Wei-Shaw/model-price-repo/main/model_prices_and_context_window.json",
	}}, nil)
	data, err := svc.parsePricingData([]byte(`{
		"gpt-realtime-2": {"input_cost_per_token": 4e-6, "output_cost_per_token": 16e-6, "litellm_provider": "openai"},
		"gemini-2.5-flash-preview-tts": {"input_cost_per_token": 0.3e-6, "output_cost_per_token": 2.5e-6, "litellm_provider": "gemini"},
		"gemini-2.5-pro-preview-tts": {"input_cost_per_token": 1.25e-6, "output_cost_per_token": 10e-6, "litellm_provider": "vertex_ai-language-models"},
		"gemini-2.5-flash-native-audio-latest": {"input_cost_per_token": 0.3e-6, "output_cost_per_token": 2.5e-6, "litellm_provider": "gemini"},
		"gemini-3.1-flash-lite-image": {"input_cost_per_token": 0.3e-6, "output_cost_per_token": 2.5e-6, "litellm_provider": "vertex_ai-language-models"},
		"gemini-3.8-flash-tts": {"input_cost_per_token": 0.5e-6, "output_cost_per_token": 9e-6, "litellm_provider": "gemini"}
	}`))
	require.NoError(t, err)
	svc.correctDefaultCatalogPricing(data)

	require.InDelta(t, 24e-6, data["gpt-realtime-2"].OutputCostPerToken, 1e-15)
	require.InDelta(t, 0.5e-6, data["gemini-2.5-flash-preview-tts"].InputCostPerToken, 1e-15)
	require.InDelta(t, 10e-6, data["gemini-2.5-flash-preview-tts"].OutputCostPerToken, 1e-15)
	require.InDelta(t, 1e-6, data["gemini-2.5-pro-preview-tts"].InputCostPerToken, 1e-15)
	require.InDelta(t, 20e-6, data["gemini-2.5-pro-preview-tts"].OutputCostPerToken, 1e-15)
	require.InDelta(t, 0.5e-6, data["gemini-2.5-flash-native-audio-latest"].InputCostPerToken, 1e-15)
	require.InDelta(t, 2e-6, data["gemini-2.5-flash-native-audio-latest"].OutputCostPerToken, 1e-15)
	require.InDelta(t, 0.25e-6, data["gemini-3.1-flash-lite-image"].InputCostPerToken, 1e-15)
	require.InDelta(t, 1.5e-6, data["gemini-3.1-flash-lite-image"].OutputCostPerToken, 1e-15)
	require.InDelta(t, 1e-6, data["gemini-3.8-flash-tts"].InputCostPerToken, 1e-15)

	// Verify shipped local price catalog has all newly added models and retains retiring models for billing
	raw, err := os.ReadFile("../../../resources/model-pricing/model_prices_and_context_window.json")
	require.NoError(t, err)
	shipped, err := svc.parsePricingData(raw)
	require.NoError(t, err)
	svc.pricingData = shipped
	billing := NewBillingService(&config.Config{}, svc)

	expected := []struct {
		model              string
		in, out, cacheRead float64
	}{
		{"gpt-5.6-sol", 5e-6, 30e-6, 0.5e-6},
		{"gpt-realtime-2", 4e-6, 24e-6, 0.4e-6},
		{"gpt-realtime-2.1", 4e-6, 24e-6, 0.4e-6},
		{"gpt-realtime-2.1-mini", 0.6e-6, 2.4e-6, 0.06e-6},
		{"chat-latest", 5e-6, 30e-6, 0.5e-6},
		{"gpt-6-cyber", 20e-6, 100e-6, 2e-6},
		{"gpt-6-rosalind", 10e-6, 50e-6, 1e-6},
		{"claude-sonnet-5", 2e-6, 10e-6, 0.2e-6},
		{"claude-fable-5-1", 10e-6, 50e-6, 0.25e-6},
		{"claude-mythos-5-1", 10e-6, 50e-6, 0.25e-6},
		{"claude-fable-5", 10e-6, 50e-6, 1e-6},
		{"claude-mythos-5", 10e-6, 50e-6, 1e-6},
		{"gemini-2.5-flash-preview-tts", 0.5e-6, 10e-6, 0},
		{"gemini-2.5-pro-preview-tts", 1e-6, 20e-6, 0.125e-6},
		{"gemini-2.5-flash-native-audio", 0.5e-6, 2e-6, 0},
		{"gemini-3.1-flash-lite-image", 0.25e-6, 1.5e-6, 0},
		{"gemini-3.5-flash-lite", 0.3e-6, 2.5e-6, 0.03e-6},
		{"gemini-3.8-flash", 1.5e-6, 7.5e-6, 0.15e-6},
		{"gemini-3.6-flash", 1.5e-6, 7.5e-6, 0.15e-6},
		{"gemini-3.8-flash-tts", 1e-6, 9e-6, 0},
		{"gemini-4-live", 0.75e-6, 4.5e-6, 0},
		{"nano-banana-2.1", 0.25e-6, 1.5e-6, 0},
	}
	for _, tc := range expected {
		p, err := billing.GetModelPricing(tc.model)
		require.NoError(t, err, "model=%s", tc.model)
		require.InDelta(t, tc.in, p.InputPricePerToken, 1e-15, "model=%s input", tc.model)
		require.InDelta(t, tc.out, p.OutputPricePerToken, 1e-15, "model=%s output", tc.model)
		if tc.cacheRead > 0 {
			require.InDelta(t, tc.cacheRead, p.CacheReadPricePerToken, 1e-15, "model=%s cacheRead", tc.model)
		}
	}
	// Retiring models remain billable
	for _, legacy := range []string{"gpt-4o", "gpt-5", "o3", "claude-sonnet-4-5-20250929", "claude-opus-4-5-20251101", "gemini-4-argon", "gemini-2.5-pro", "gemini-2.5-flash"} {
		_, err := billing.GetModelPricing(legacy)
		require.NoError(t, err, "retiring model %s must stay in billing catalog", legacy)
	}
}

func TestFrozenCardStaticFallbacks(t *testing.T) {
	svc := NewBillingService(&config.Config{}, nil)
	for name, input := range map[string]float64{
		"gemini-3.7-flash":                    1.5e-6,
		"gemini-3.8-flash":                    1.5e-6,
		"gemini-3.5-flash-lite":               0.3e-6,
		"us.anthropic.claude-mythos-5-1-v1:0": 10e-6,
		"claude-sonnet-5-20261201":            2e-6,
		"openai/gpt-6-cyber":                  20e-6,
		"gpt-6-rosalind":                      10e-6,
	} {
		card, err := svc.GetModelPricing(name)
		require.NoError(t, err, name)
		require.InDelta(t, input, card.InputPricePerToken, 1e-15, name)
	}
}
