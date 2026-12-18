//go:build unit

package service

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestChannelImagePriceOverrides_DefaultKeepsLegacyContract(t *testing.T) {
	catalog := func() *ModelPricing {
		return &ModelPricing{InputPricePerToken: 1e-6, ImageInputPricePerToken: 4e-6, ImageOutputPricePerToken: 40e-6}
	}
	legacy := catalog()
	applyChannelImagePriceOverrides(&ChannelModelPricing{InputPrice: testPtrFloat64(2e-6)}, legacy)
	require.Zero(t, legacy.ImageOutputPricePerToken)
	require.True(t, legacy.ImageOutputPriceExplicit)
	require.Zero(t, legacy.ImageInputPricePerToken)

	inherited := catalog()
	applyChannelImagePriceOverrides(&ChannelModelPricing{InheritCatalogImagePrices: true}, inherited)
	require.InDelta(t, 40e-6, inherited.ImageOutputPricePerToken, 1e-15)
	require.False(t, inherited.ImageOutputPriceExplicit)
	require.InDelta(t, 4e-6, inherited.ImageInputPricePerToken, 1e-15)

	explicit := catalog()
	applyChannelImagePriceOverrides(&ChannelModelPricing{InheritCatalogImagePrices: true, ImageOutputPrice: testPtrFloat64(0), ImageInputPrice: testPtrFloat64(3e-6)}, explicit)
	require.Zero(t, explicit.ImageOutputPricePerToken)
	require.True(t, explicit.ImageOutputPriceExplicit)
	require.InDelta(t, 3e-6, explicit.ImageInputPricePerToken, 1e-15)
}

func TestChannelImagePriceOverrides_IntervalHonorsOptIn(t *testing.T) {
	base := &ModelPricing{InputPricePerToken: 1e-6, ImageOutputPricePerToken: 40e-6}
	iv := &PricingInterval{InputPrice: testPtrFloat64(2e-6)}
	legacy := intervalToModelPricing(iv, base, &ChannelModelPricing{})
	require.Zero(t, legacy.ImageOutputPricePerToken)
	require.True(t, legacy.ImageOutputPriceExplicit)

	inherited := intervalToModelPricing(iv, base, &ChannelModelPricing{InheritCatalogImagePrices: true})
	require.InDelta(t, 40e-6, inherited.ImageOutputPricePerToken, 1e-15)
}

func TestGetModelPricingWithChannel_DefaultImageCostUnchanged(t *testing.T) {
	bs := newTestBillingService()
	tokens := UsageTokens{InputTokens: 1000, OutputTokens: 100, ImageOutputTokens: 500}
	channel := &ChannelModelPricing{InputPrice: testPtrFloat64(2e-6), OutputPrice: testPtrFloat64(8e-6)}
	pricing, err := bs.GetModelPricingWithChannel("claude-sonnet-4", channel)
	require.NoError(t, err)
	cost := bs.computeTokenBreakdown(pricing, tokens, 1, nil, "", false)
	require.InDelta(t, 1000*2e-6, cost.InputCost, 1e-12)
	require.Zero(t, cost.ImageOutputCost)
}
