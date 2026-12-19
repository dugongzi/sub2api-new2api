package service

import (
	"context"
	"github.com/DR-lin-eng/sub2api-no2api/internal/platform/config"
	"github.com/stretchr/testify/require"
	"testing"
)

func TestInflightReservationFixedModePreservesExemptions(t *testing.T) {
	cfg := &config.Config{}
	cfg.Billing.InflightReservation = config.InflightReservationConfig{Enabled: true, Mode: "fixed", AmountUSD: 0.8, FailClosedOnUnpriced: true}
	d := inflightEstimateDeps{cfg: cfg}
	key := &APIKey{User: &User{ID: 4}}
	req := InflightEstimateRequest{Model: "unpriced"}
	amount, ok := d.estimate(context.Background(), key, req)
	require.True(t, ok)
	require.Equal(t, 0.8, amount)
	amount, ok = d.estimate(context.Background(), key, InflightEstimateRequest{})
	require.True(t, ok)
	require.Zero(t, amount)
	key.GroupID = new(int64(2))
	key.Group = &Group{RateMultiplier: 0}
	amount, ok = d.estimate(context.Background(), key, req)
	require.True(t, ok)
	require.Zero(t, amount)
}
