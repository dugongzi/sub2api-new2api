package dto

import (
	"encoding/json"
	ac "github.com/DR-lin-eng/sub2api-no2api/internal/modules/activitycenter"
	"github.com/stretchr/testify/require"
	"testing"
)

func TestPublicActivityPoolRechargeThreshold(t *testing.T) {
	raw := sanitizePublicActivityCampaignConfigJSON(`{"lottery":{"pools":[{"id":"vip","minimum":"125.00000001","can_draw":true,"prizes":[{"id":"none","prize_type":"none","weight":1}]}]}}`)
	var cfg ac.ActivityConfig
	require.NoError(t, json.Unmarshal([]byte(raw), &cfg))
	require.Equal(t, "125.00000001", cfg.Lottery.Pools[0].Minimum)
}
