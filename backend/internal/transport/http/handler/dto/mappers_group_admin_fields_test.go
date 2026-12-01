//go:build unit

package dto

import (
	"encoding/json"
	"testing"

	"github.com/DR-lin-eng/sub2api-no2api/internal/application/service"
	"github.com/stretchr/testify/require"
)

func TestGroupFromServiceAdminMapsVideoModelPrices(t *testing.T) {
	prices := map[string]map[string]float64{"model-x": {"720p": 0.12}}
	got := GroupFromServiceAdmin(&service.Group{VideoModelPrices: prices})

	require.Equal(t, prices, got.VideoModelPrices)
	body, err := json.Marshal(got)
	require.NoError(t, err)
	require.Contains(t, string(body), `"video_model_prices":{"model-x":{"720p":0.12}}`)
}
