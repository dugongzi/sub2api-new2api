//go:build unit

package service

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

type grokVideoBillingCacheStub struct {
	GatewayCache
	payload []byte
	claimed bool
}

func (c *grokVideoBillingCacheStub) SetGrokVideoPendingBilling(_ context.Context, _ string, payload []byte, _ time.Duration) error {
	c.payload = append([]byte(nil), payload...)
	return nil
}

func (c *grokVideoBillingCacheStub) GetGrokVideoPendingBilling(context.Context, string) ([]byte, error) {
	return append([]byte(nil), c.payload...), nil
}

func (c *grokVideoBillingCacheStub) DeleteGrokVideoPendingBilling(context.Context, string) error {
	c.payload = nil
	return nil
}

func (c *grokVideoBillingCacheStub) ClaimGrokVideoBilled(context.Context, string, time.Duration) (bool, error) {
	if c.claimed {
		return false, nil
	}
	c.claimed = true
	return true, nil
}

func (c *grokVideoBillingCacheStub) ReleaseGrokVideoBilled(context.Context, string) error {
	c.claimed = false
	return nil
}

func TestGrokVideoPendingBillingStoreClaimReleaseAndStableID(t *testing.T) {
	ctx := context.Background()
	cache := &grokVideoBillingCacheStub{}
	svc := &OpenAIGatewayService{cache: cache}
	pending := GrokVideoPendingBilling{
		Model: " seedance-model ", BillingModel: " bill-model ",
		UpstreamModel: " upstream-model ", OriginalModel: " original-model ",
	}
	require.NoError(t, svc.StoreGrokVideoPendingBilling(ctx, "seedance:task-1", 7, 9, pending))
	require.NoError(t, json.Unmarshal(cache.payload, &pending))
	require.Equal(t, "seedance-model", pending.Model)
	require.Equal(t, "bill-model", pending.BillingModel)
	require.NotEmpty(t, pending.CreatedAt)
	require.WithinDuration(t, time.Now(), mustParseRFC3339Nano(t, pending.CreatedAt), time.Second)

	loaded, err := svc.LoadGrokVideoPendingBilling(ctx, "seedance:task-1", 7, 9)
	require.NoError(t, err)
	require.Equal(t, &pending, loaded)
	claimed, err := svc.ClaimGrokVideoBilling(ctx, "seedance:task-1", 7, 9)
	require.NoError(t, err)
	require.True(t, claimed)
	claimed, err = svc.ClaimGrokVideoBilling(ctx, "seedance:task-1", 7, 9)
	require.NoError(t, err)
	require.False(t, claimed)
	require.NoError(t, svc.ReleaseGrokVideoBilling(ctx, "seedance:task-1", 7, 9))
	claimed, err = svc.ClaimGrokVideoBilling(ctx, "seedance:task-1", 7, 9)
	require.NoError(t, err)
	require.True(t, claimed)

	require.Equal(t, "grok-video:seedance:task-1", StableGrokVideoBillingRequestID(" seedance:task-1 "))
	require.Equal(t, "grok-video:seedance:task-1", StableGrokVideoBillingRequestID("grok-video:seedance:task-1"))
	require.Empty(t, StableGrokVideoBillingRequestID("  "))
}

func TestGrokVideoPendingBillingDiscardRemovesSnapshot(t *testing.T) {
	ctx := context.Background()
	cache := &grokVideoBillingCacheStub{}
	svc := &OpenAIGatewayService{cache: cache}
	require.NoError(t, svc.StoreGrokVideoPendingBilling(ctx, "seedance:terminal", 7, 9, GrokVideoPendingBilling{Model: "seedance"}))
	require.NoError(t, svc.DiscardGrokVideoPendingBilling(ctx, "seedance:terminal", 7, 9))
	loaded, err := svc.LoadGrokVideoPendingBilling(ctx, "seedance:terminal", 7, 9)
	require.NoError(t, err)
	require.Nil(t, loaded)
}

func TestGrokVideoPendingBillingRedisLossIsNormalMiss(t *testing.T) {
	ctx := context.Background()
	cache := &grokVideoBillingCacheStub{}
	svc := &OpenAIGatewayService{cache: cache}
	pending, err := svc.LoadGrokVideoPendingBilling(ctx, "seedance:lost", 7, 9)
	require.NoError(t, err)
	require.Nil(t, pending, "lost Redis snapshot must fail closed instead of billing from partial status fields")
}

func mustParseRFC3339Nano(t *testing.T, value string) time.Time {
	t.Helper()
	parsed, err := time.Parse(time.RFC3339Nano, value)
	require.NoError(t, err)
	return parsed
}
