package activitycenter

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestInflationQuota(t *testing.T) {
	q := InflationQuota{Step: "100", Grant: 1, Codes: true, BonusCap: "0"}
	require.True(t, q.valid())
	row := InflationStats{Principal: "350", Adjustment: "0", During: "0"}
	q.calculate(&row, false)
	require.EqualValues(t, 3, row.Available)
	require.Equal(t, "50", row.Remaining)
	row.Principal = "430"
	row.During = "80"
	row.Used = 2
	q.calculate(&row, false)
	require.EqualValues(t, 2, row.Available)
	require.Equal(t, "70", row.Remaining)
	q.Freeze = true
	q.calculate(&row, false)
	require.EqualValues(t, 1, row.Available)
	q.Grant = 3
	q.Limit = 7
	q.calculate(&row, true)
	require.EqualValues(t, 5, row.Expired)
	require.Zero(t, row.Available)
	q.Step = "0"
	require.False(t, q.valid())
	q.Step = "0.01"
	q.Limit = 0
	q.Freeze = false
	row.Principal = "0.02999999"
	q.calculate(&row, false)
	require.EqualValues(t, 6, row.Earned)
	require.Equal(t, "0.00000001", row.Remaining)
}
func TestInflationPoolMinimum(t *testing.T) {
	repo := newFakeCampaignRepo()
	s := NewService(repo)
	ctx := context.Background()
	c := &Campaign{ID: 1, Type: CampaignTypeLottery, Status: CampaignStatusActive, ConfigJSON: `{"lottery":{"pools":[{"id":"p","minimum":"100.00000001","prizes":[{"id":"none","label":"None","weight":1,"prize_type":"none"}]}]}}`}
	for _, v := range []string{"100", "100.00000001"} {
		c.Recharge.Total = v
		require.True(t, filterCampaignPoolsForUser(c, []int64{1}))
		cfg, err := parseActivityConfig(c.ConfigJSON)
		require.NoError(t, err)
		require.Equal(t, v != "100", cfg.Lottery.Pools[0].CanDraw)
	}
	_, err := s.selectLotteryPool(ctx, c, "p", 1, time.Now())
	require.ErrorIs(t, err, ErrCampaignNotEligible)
}
