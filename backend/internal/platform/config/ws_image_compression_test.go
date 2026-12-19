//go:build unit

package config

import (
	"github.com/stretchr/testify/require"
	"testing"
)

func TestWSImageCompressionDefaultsAndValidation(t *testing.T) {
	resetViperWithJWTSecret(t)
	t.Chdir(t.TempDir())
	cfg, err := Load()
	require.NoError(t, err)
	images := &cfg.Gateway.OpenAIWS.ImageCompression
	require.False(t, images.Enabled)
	require.True(t, images.APIKeyEnabled)
	require.Equal(t, "shadow", images.Mode)
	require.Equal(t, []int{85, 78, 70}, images.QualityLadder)
	images.Enabled = true
	require.NoError(t, validateGatewayOpenAIWebSocket(cfg))
	images.Mode = "invalid"
	require.ErrorContains(t, validateGatewayOpenAIWebSocket(cfg), "image_compression.mode")
	images.Mode = "adaptive"
	images.QualityLadder = []int{101}
	require.ErrorContains(t, validateGatewayOpenAIWebSocket(cfg), "quality_ladder")
}
