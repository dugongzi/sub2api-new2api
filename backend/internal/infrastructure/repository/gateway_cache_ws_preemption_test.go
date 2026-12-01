package repository

import (
	"context"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
)

func TestGatewayCacheOpenAIResponsesSessionWindowClaimAndCompareAndDelete(t *testing.T) {
	server := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: server.Addr()})
	t.Cleanup(func() { _ = client.Close() })
	cache := &gatewayCache{rdb: client}
	ctx := context.Background()

	previous, err := cache.ClaimOpenAIResponsesSessionWindow(ctx, 7, "scope-a", []byte("owner-a"), time.Hour)
	require.NoError(t, err)
	require.Empty(t, previous)

	previous, err = cache.ClaimOpenAIResponsesSessionWindow(ctx, 7, "scope-a", []byte("owner-b"), time.Hour)
	require.NoError(t, err)
	require.Equal(t, []byte("owner-a"), previous)

	deleted, err := cache.CompareAndDeleteOpenAIResponsesSessionWindow(ctx, 7, "scope-a", []byte("owner-a"))
	require.NoError(t, err)
	require.False(t, deleted, "stale cleanup must not delete the replacement owner")

	refreshed, err := cache.CompareAndRefreshOpenAIResponsesSessionWindow(ctx, 7, "scope-a", []byte("owner-b"), 2*time.Hour)
	require.NoError(t, err)
	require.True(t, refreshed)
	require.Equal(t, 2*time.Hour, server.TTL(buildOpenAIResponsesSessionWindowKey(7, "scope-a")))

	deleted, err = cache.CompareAndDeleteOpenAIResponsesSessionWindow(ctx, 7, "scope-a", []byte("owner-b"))
	require.NoError(t, err)
	require.True(t, deleted)
	require.False(t, server.Exists(buildOpenAIResponsesSessionWindowKey(7, "scope-a")))
}

func TestGatewayCacheOpenAIResponsesSessionWindowCompareAndRefreshRejectsStaleOwner(t *testing.T) {
	server := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: server.Addr()})
	t.Cleanup(func() { _ = client.Close() })
	cache := &gatewayCache{rdb: client}
	ctx := context.Background()

	_, err := cache.ClaimOpenAIResponsesSessionWindow(ctx, 7, "scope-b", []byte("owner-a"), time.Hour)
	require.NoError(t, err)
	refreshed, err := cache.CompareAndRefreshOpenAIResponsesSessionWindow(ctx, 7, "scope-b", []byte("owner-b"), 2*time.Hour)
	require.NoError(t, err)
	require.False(t, refreshed)
	require.Equal(t, time.Hour, server.TTL(buildOpenAIResponsesSessionWindowKey(7, "scope-b")))
}
