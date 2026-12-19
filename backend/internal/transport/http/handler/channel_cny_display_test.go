//go:build unit

package handler

import (
	"github.com/DR-lin-eng/sub2api-no2api/internal/application/service"
	"github.com/stretchr/testify/require"
	"testing"
)

func TestCNYDisplayContracts(t *testing.T) {
	g := service.PlazaGroup{Models: []service.PlazaModel{{Name: "kimi-k3", Platform: service.PlatformKimi, Currency: "CNY", OfficialPricing: &service.PlazaOfficialPricing{Currency: "CNY"}}}}
	full := toModelPlazaGroupDTO(&g, nil)
	require.Equal(t, "CNY", full.Models[0].Currency)
	require.Equal(t, "CNY", full.Models[0].OfficialPricing.Currency)
	compact := buildCompactModelPlazaResponse("", []service.PlazaGroup{g}, nil, "")
	require.Equal(t, "CNY", compact.Groups[0].Models[0].Currency)
	require.Len(t, compact.OfficialCatalog, 1)
	for _, price := range compact.OfficialCatalog {
		require.Equal(t, "CNY", price.Currency)
	}
	available := toUserSupportedModels([]service.SupportedModel{{Name: "kimi-k3", Platform: service.PlatformKimi, Currency: "CNY"}}, nil)
	require.Equal(t, "CNY", available[0].Currency)
}
