//go:build unit

package dto

import (
	"encoding/json"
	"testing"

	"github.com/DR-lin-eng/sub2api-no2api/internal/application/service"
	"github.com/stretchr/testify/require"
)

func TestGroupFromServiceAdminMapsEntPricingFields(t *testing.T) {
	zero := 0.0
	group := &service.Group{
		VideoModelPrices: map[string]map[string]float64{"grok-imagine-video": {"480p": 0.03}},
		SearchPricePer1k: &zero, AudioRealtimePricePerMin: &zero,
		AudioTTSPricePerMillionChars: &zero, AudioSTTPricePerHour: &zero,
		ForceOpenAIUltrafast: true,
	}
	mapped := GroupFromServiceAdmin(group)
	require.Equal(t, group.VideoModelPrices, mapped.VideoModelPrices)
	require.Zero(t, *mapped.SearchPricePer1k)
	require.Zero(t, *mapped.AudioRealtimePricePerMin)
	require.Zero(t, *mapped.AudioTtsPricePerMillionChars)
	require.Zero(t, *mapped.AudioSttPricePerHour)
	require.True(t, mapped.ForceOpenAIUltrafast)
	body, err := json.Marshal(mapped)
	require.NoError(t, err)
	require.Contains(t, string(body), `"video_model_prices"`)
	require.Contains(t, string(body), `"search_price_per_1k":0`)
	require.Contains(t, string(body), `"force_openai_ultrafast":true`)
}
