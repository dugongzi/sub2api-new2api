//go:build unit

package config

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestUpstreamTCPDeadPeerDefaultsAndValidation(t *testing.T) {
	resetViperWithJWTSecret(t)
	cfg, err := Load()
	require.NoError(t, err)
	dp := &cfg.Gateway.UpstreamTCPDeadPeer
	require.NotNil(t, dp.Enabled)
	require.True(t, *dp.Enabled)
	require.Equal(t, []int{15, 5, 3}, []int{dp.IdleSeconds, dp.IntervalSeconds, dp.Count})
	for _, v := range [][3]int{{0, 5, 3}, {601, 5, 3}, {15, 0, 3}, {15, 121, 3}, {15, 5, 0}, {15, 5, 21}} {
		dp.IdleSeconds, dp.IntervalSeconds, dp.Count = v[0], v[1], v[2]
		require.ErrorContains(t, validateGatewayTransport(cfg), "gateway.upstream_tcp_dead_peer")
	}
	dp.IdleSeconds, dp.IntervalSeconds, dp.Count = 600, 120, 20
	require.NoError(t, validateGatewayTransport(cfg))
}

func TestUpstreamTCPDeadPeerExplicitOff(t *testing.T) {
	resetViperWithJWTSecret(t)
	t.Setenv("GATEWAY_UPSTREAM_TCP_DEAD_PEER_ENABLED", "false")
	t.Setenv("GATEWAY_UPSTREAM_TCP_DEAD_PEER_IDLE_SECONDS", "0")
	cfg, err := Load()
	require.NoError(t, err)
	require.NotNil(t, cfg.Gateway.UpstreamTCPDeadPeer.Enabled)
	require.False(t, *cfg.Gateway.UpstreamTCPDeadPeer.Enabled)
	require.Zero(t, cfg.Gateway.UpstreamTCPDeadPeer.IdleSeconds)
}
