package config

import (
	"github.com/stretchr/testify/require"
	"math"
	"testing"
)

func TestInflightReservationConfiguration(t *testing.T) {
	cfg := &Config{}
	for _, bad := range []InflightReservationConfig{{Mode: "unknown"}, {MaxPerUser: -1}, {ReleaseGraceSeconds: -1}, {AmountUSD: -1}, {AmountUSD: math.NaN()}, {MaxReservationUSD: math.Inf(1)}} {
		cfg.Billing.InflightReservation = bad
		require.ErrorContains(t, validateBilling(cfg), "billing.inflight_reservation")
	}
	for _, mode := range []string{"", "fixed", "model"} {
		cfg.Billing.InflightReservation = InflightReservationConfig{Mode: mode, AmountUSD: 0.7, Enabled: true}
		require.NoError(t, validateBilling(cfg))
	}
}
