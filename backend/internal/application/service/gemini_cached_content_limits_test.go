//go:build unit

package service

import (
	"context"
	"testing"

	"github.com/DR-lin-eng/sub2api-no2api/internal/platform/config"
	"github.com/stretchr/testify/require"
)

type geminiCapacityRepo struct{ GeminiCachedContentRepository }

func (geminiCapacityRepo) CheckCapacity(_ context.Context, key int64, limit int) error {
	if key == 3 && limit == 2 {
		return ErrGeminiCachedContentLimit
	}
	return nil
}

func TestGeminiCachedContentConfig(t *testing.T) {
	cfg := &config.Config{}
	s := NewGeminiCachedContentService(geminiCapacityRepo{}, nil, cfg)
	require.True(t, s.Enabled())
	require.True(t, s.StorageBillingEnabled())
	require.NoError(t, s.CheckCapacity(t.Context(), 3))
	off := false
	cfg.Gateway.GeminiCachedContent.StorageBillingEnabled = &off
	cfg.Gateway.GeminiCachedContent.MaxActivePerAPIKey = 2
	require.True(t, s.Enabled())
	require.False(t, s.StorageBillingEnabled())
	require.ErrorIs(t, s.CheckCapacity(t.Context(), 3), ErrGeminiCachedContentLimit)
	cfg.Gateway.GeminiCachedContent.Enabled = &off
	require.False(t, s.Enabled())
}
