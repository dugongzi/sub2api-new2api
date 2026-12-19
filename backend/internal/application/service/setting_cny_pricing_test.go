//go:build unit

package service

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCNYPricingRefreshCannotOverwriteSavedValue(t *testing.T) {
	svc := &SettingService{}
	gen := svc.cnyPricingGen.Load()
	svc.PublishCNYPricing(false)
	require.False(t, svc.StoreCNYPricingIfCurrent(gen, true))
	require.False(t, svc.cnyPricingCache.Load().value)
}

func TestCNYPricingProviderSwitch(t *testing.T) {
	repo := newCodexSimulationSettingRepo()
	settings := &SettingService{settingRepo: repo}
	billing := ProvideBillingService(nil, nil, settings)
	require.NotNil(t, billing.CNYOfficialPricing("kimi-k2.7-code"))
	require.NotNil(t, billing.CNYOfficialPricing("kimi-k2.7-code"))
	require.Equal(t, 1, repo.gets)
	settings.PublishCNYPricing(false)
	require.Nil(t, billing.CNYOfficialPricing("kimi-k2.7-code"))
	settings.PublishCNYPricing(true)
	require.NotNil(t, billing.CNYOfficialPricing("kimi-k2.7-code"))
	repo.values[SettingKeyCNModelCNYPricingEnabled] = "false"
	restarted := &SettingService{settingRepo: repo}
	require.False(t, restarted.IsCNModelCNYPricingEnabled())
}
