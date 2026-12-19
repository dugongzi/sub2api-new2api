//go:build unit

package service

import (
	"context"
	"testing"

	"github.com/DR-lin-eng/sub2api-no2api/internal/platform/config"
	"github.com/stretchr/testify/require"
)

func TestListPlazaGroups_ShowsCNYPricesForCatalogPricedChineseModels(t *testing.T) {
	enabled := true
	billing := NewBillingService(&config.Config{}, nil)
	billing.SetCNYPricingSource(func() bool { return enabled })

	// One active channel per group, matching the scheduler lookup.
	channel := plazaPricedChannel(1, "ds", []int64{10}, PlatformDeepseek, "deepseek-v4-pro")
	channel.ModelPricing = append(channel.ModelPricing, ChannelModelPricing{Platform: PlatformDeepseek, Models: []string{"deepseek-flash"}, BillingMode: BillingModeToken})
	channels := []Channel{channel}
	groups := []Group{{ID: 10, Name: "g", Platform: PlatformDeepseek, RateMultiplier: 1}}
	svc := newPlazaChannelService(channels, groups, nil)
	svc.billingService = billing
	svc.repo.(*mockChannelRepository).getGroupPlatformsFn = func(context.Context, []int64) (map[int64]string, error) {
		return map[int64]string{10: PlatformDeepseek}, nil
	}

	models := func() map[string]PlazaModel {
		out, err := svc.ListPlazaGroups(context.Background(), PlazaListOptions{})
		require.NoError(t, err)
		require.Len(t, out, 1)
		byName := map[string]PlazaModel{}
		for _, m := range out[0].Models {
			byName[m.Name] = m
		}
		return byName
	}

	got := models()
	flash := got["deepseek-flash"]
	require.Equal(t, PlazaCurrencyCNY, flash.Currency)
	require.InDelta(t, 1e-6, *flash.Pricing.InputPrice, 1e-12)
	require.InDelta(t, 4e-6, *flash.Pricing.OutputPrice, 1e-12)
	require.NotNil(t, flash.OfficialPricing)
	require.Equal(t, PlazaCurrencyCNY, flash.OfficialPricing.Currency)

	priced := got["deepseek-v4-pro"]
	require.Empty(t, priced.Currency, "explicit channel prices keep their own unit")
	require.InDelta(t, 3e-6, *priced.Pricing.InputPrice, 1e-12)
	require.Equal(t, PlazaCurrencyCNY, priced.OfficialPricing.Currency)

	enabled = false
	got = models()
	require.Empty(t, got["deepseek-flash"].Currency)
	require.Empty(t, got["deepseek-flash"].OfficialPricing.Currency)
}
