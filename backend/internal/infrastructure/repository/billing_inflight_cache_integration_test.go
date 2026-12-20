//go:build integration

package repository

import (
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/DR-lin-eng/sub2api-no2api/internal/application/service"
	"github.com/stretchr/testify/require"
)

func TestBillingInflightReservationConcurrentNoOverdraft(t *testing.T) {
	cache := &billingCache{rdb: testRedis(t)}
	var admitted atomic.Int32
	var wg sync.WaitGroup
	for i := range 64 {
		wg.Go(func() {
			ok, _, err := cache.ReserveInflightBalanceBounded(t.Context(), 1, fmt.Sprint(i), 1, 10, time.Minute, 256)
			if err != nil {
				t.Errorf("reserve: %v", err)
			} else if ok {
				admitted.Add(1)
			}
		})
	}
	wg.Wait()
	require.EqualValues(t, 10, admitted.Load())
	ok, sum, err := cache.ReserveInflightBalance(t.Context(), 1, "probe", 1, 10, time.Minute)
	require.NoError(t, err)
	require.False(t, ok)
	require.InDelta(t, 10, sum, 1e-9)
}

func TestBillingInflightReservationReleaseAndGrace(t *testing.T) {
	cache := &billingCache{rdb: testRedis(t)}
	ctx := t.Context()
	reserve := func(id string) bool {
		ok, _, err := cache.ReserveInflightBalance(ctx, 2, id, 3, 5, time.Minute)
		require.NoError(t, err)
		return ok
	}
	require.True(t, reserve("a"))
	require.False(t, reserve("b"))
	for range 2 {
		require.NoError(t, cache.ReleaseInflightBalance(ctx, 2, "a"))
	}
	require.True(t, reserve("b"))
	require.NoError(t, cache.ReleaseInflightBalanceWithGrace(ctx, 2, "b", 300*time.Millisecond))
	require.NoError(t, cache.ReleaseInflightBalanceWithGrace(ctx, 2, "b", time.Minute))
	require.False(t, reserve("c"))
	require.Eventually(t, func() bool {
		ok, _, err := cache.ReserveInflightBalance(ctx, 2, "c", 3, 5, time.Minute)
		return err == nil && ok
	}, 3*time.Second, 25*time.Millisecond)
}

func TestBillingInflightReservationBoundedAndExpires(t *testing.T) {
	cache := &billingCache{rdb: testRedis(t)}
	ctx := t.Context()
	for i := range 4 {
		ok, _, err := cache.ReserveInflightBalanceBounded(ctx, 3, fmt.Sprint(i), 0.01, 1000, time.Second, 4)
		require.NoError(t, err)
		require.True(t, ok)
	}
	_, _, err := cache.ReserveInflightBalanceBounded(ctx, 3, "overflow", 0.01, 1000, time.Second, 4)
	require.ErrorIs(t, err, service.ErrInflightReservationLimit)
	require.Eventually(t, func() bool {
		ok, _, err := cache.ReserveInflightBalanceBounded(ctx, 3, "next", 0.01, 1000, time.Second, 4)
		return err == nil && ok
	}, 4*time.Second, 50*time.Millisecond)
}

func TestBillingInflightReservationMixedTTL(t *testing.T) {
	cache := &billingCache{rdb: testRedis(t)}
	ctx := t.Context()
	for id, ttl := range []time.Duration{time.Minute, time.Second} {
		ok, _, err := cache.ReserveInflightBalance(ctx, 4, fmt.Sprint(id), 3, 7, ttl)
		require.NoError(t, err)
		require.True(t, ok)
		_, err = cache.ReserveInflightScope(ctx, "key:4", fmt.Sprint(id), 3, ttl)
		require.NoError(t, err)
	}
	z, h := billingInflightKeys(4)
	sz, sh := billingInflightScopeKeys("key:4")
	for _, key := range []string{z, h, sz, sh} {
		ttl, err := cache.rdb.PTTL(ctx, key).Result()
		require.NoError(t, err)
		require.Greater(t, ttl, 30*time.Second)
	}
}

func BenchmarkBillingInflightReservation(b *testing.B) {
	if integrationRedis == nil {
		b.Skip("integration Redis unavailable")
	}
	cache := &billingCache{rdb: integrationRedis}
	ctx := b.Context()
	userID := time.Now().UnixNano()
	b.ReportAllocs()
	for b.Loop() {
		ok, _, err := cache.ReserveInflightBalanceBounded(ctx, userID, "benchmark", 0.01, 1e9, time.Minute, 256)
		if err != nil || !ok {
			b.Fatalf("reserve: allowed=%t err=%v", ok, err)
		}
		if err := cache.ReleaseInflightBalance(ctx, userID, "benchmark"); err != nil {
			b.Fatal(err)
		}
	}
}
