package repository

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
)

func TestGatewayCacheGrokVideoPendingBillingLifecycle(t *testing.T) {
	server := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: server.Addr()})
	t.Cleanup(func() { _ = client.Close() })
	cache := &gatewayCache{rdb: client}
	ctx := context.Background()
	key := "7:9:seedance:task-1"
	payload := []byte(`{"model":"seedance"}`)

	require.NoError(t, cache.SetGrokVideoPendingBilling(ctx, key, payload, time.Hour))
	got, err := cache.GetGrokVideoPendingBilling(ctx, key)
	require.NoError(t, err)
	require.Equal(t, payload, got)
	require.Equal(t, time.Hour, server.TTL(grokVideoPendingBillingPrefix+key))

	var accepted atomic.Int32
	var wg sync.WaitGroup
	for i := 0; i < 24; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			claimed, claimErr := cache.ClaimGrokVideoBilled(ctx, key, 48*time.Hour)
			if claimErr != nil {
				t.Errorf("claim pending video billing: %v", claimErr)
				return
			}
			if claimed {
				accepted.Add(1)
			}
		}()
	}
	wg.Wait()
	require.EqualValues(t, 1, accepted.Load(), "concurrent completion polls may claim billing once")
	require.Equal(t, 48*time.Hour, server.TTL(grokVideoBilledPrefix+key))

	require.NoError(t, cache.ReleaseGrokVideoBilled(ctx, key))
	claimed, err := cache.ClaimGrokVideoBilled(ctx, key, time.Minute)
	require.NoError(t, err)
	require.True(t, claimed, "failed usage recording must allow later retry")
	require.NoError(t, cache.DeleteGrokVideoPendingBilling(ctx, key))
	got, err = cache.GetGrokVideoPendingBilling(ctx, key)
	require.NoError(t, err)
	require.Nil(t, got)

	server.FastForward(49 * time.Hour)
	got, err = cache.GetGrokVideoPendingBilling(ctx, key)
	require.NoError(t, err)
	require.Nil(t, got, "expired/lost pending data is a cache miss")
	claimed, err = cache.ClaimGrokVideoBilled(ctx, key, time.Minute)
	require.NoError(t, err)
	require.True(t, claimed)
}

func TestGatewayCacheGrokVideoPendingBillingRejectsInvalidInputs(t *testing.T) {
	cache := &gatewayCache{}
	ctx := context.Background()
	require.Error(t, cache.SetGrokVideoPendingBilling(ctx, "key", []byte("{}"), time.Minute))
	require.Error(t, cache.SetGrokVideoPendingBilling(ctx, " ", []byte("{}"), time.Minute))
	require.Error(t, cache.SetGrokVideoPendingBilling(ctx, "key", nil, time.Minute))
	_, err := cache.GetGrokVideoPendingBilling(ctx, "key")
	require.Error(t, err)
	_, err = cache.ClaimGrokVideoBilled(ctx, "key", time.Minute)
	require.Error(t, err)
	require.Error(t, cache.ReleaseGrokVideoBilled(ctx, "key"))
	_, err = cache.GetGrokVideoPendingBilling(ctx, " ")
	require.Error(t, err)
	_, err = cache.ClaimGrokVideoBilled(ctx, " ", time.Minute)
	require.Error(t, err)
	require.Error(t, cache.ReleaseGrokVideoBilled(ctx, " "))
}
