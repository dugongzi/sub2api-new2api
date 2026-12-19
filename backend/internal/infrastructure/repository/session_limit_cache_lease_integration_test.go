//go:build integration

package repository

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSessionLimitLeaseReleaseOnlyByOwner(t *testing.T) {
	ctx := context.Background()
	cache := NewSessionLimitCache(testRedis(t), 5).(*sessionLimitCache)
	const accountID = int64(9101)

	allowed, created, err := cache.RegisterSessionLease(ctx, accountID, "s1", 1, time.Minute, "tok-a")
	require.NoError(t, err)
	require.True(t, allowed)
	require.True(t, created)

	allowed, _, err = cache.RegisterSessionLease(ctx, accountID, "s2", 1, time.Minute, "tok-b")
	require.NoError(t, err)
	require.False(t, allowed, "slot is full")

	released, err := cache.ReleaseSessionLease(ctx, accountID, "s1", "tok-other")
	require.NoError(t, err)
	require.False(t, released)

	released, err = cache.ReleaseSessionLease(ctx, accountID, "s1", "tok-a")
	require.NoError(t, err)
	require.True(t, released)
	released, err = cache.ReleaseSessionLease(ctx, accountID, "s1", "tok-a")
	require.NoError(t, err)
	require.False(t, released, "release is idempotent")

	allowed, created, err = cache.RegisterSessionLease(ctx, accountID, "s2", 1, time.Minute, "tok-b")
	require.NoError(t, err)
	require.True(t, allowed)
	require.True(t, created)
}

func TestSessionLimitLeaseRevokedByConcurrentRegistration(t *testing.T) {
	ctx := context.Background()
	cache := NewSessionLimitCache(testRedis(t), 5).(*sessionLimitCache)
	const accountID = int64(9102)

	_, created, err := cache.RegisterSessionLease(ctx, accountID, "shared", 2, time.Minute, "creator")
	require.NoError(t, err)
	require.True(t, created)

	// 旧路径（未启用租约的实例）注册/刷新同一会话也必须撤销创建者释放权。
	allowed, err := cache.RegisterSession(ctx, accountID, "shared", 2, time.Minute)
	require.NoError(t, err)
	require.True(t, allowed)
	released, err := cache.ReleaseSessionLease(ctx, accountID, "shared", "creator")
	require.NoError(t, err)
	require.False(t, released)
	active, err := cache.IsSessionActive(ctx, accountID, "shared")
	require.NoError(t, err)
	require.True(t, active)

	_, created, err = cache.RegisterSessionLease(ctx, accountID, "refreshed", 2, time.Minute, "creator2")
	require.NoError(t, err)
	require.True(t, created)
	require.NoError(t, cache.RefreshSession(ctx, accountID, "refreshed", time.Minute))
	released, err = cache.ReleaseSessionLease(ctx, accountID, "refreshed", "creator2")
	require.NoError(t, err)
	require.False(t, released)
}

func TestSessionLimitLeaseConcurrentSameSessionNeverClearsServedRequest(t *testing.T) {
	ctx := context.Background()
	cache := NewSessionLimitCache(testRedis(t), 5).(*sessionLimitCache)
	const accountID = int64(9103)
	const workers = 64

	var wg sync.WaitGroup
	createdCount := make(chan string, workers)
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			token := fmt.Sprintf("tok-%d", i)
			allowed, created, err := cache.RegisterSessionLease(ctx, accountID, "hot", 1, time.Minute, token)
			assert.NoError(t, err)
			assert.True(t, allowed)
			if created {
				createdCount <- token
			}
		}(i)
	}
	wg.Wait()
	close(createdCount)
	var creators []string
	for token := range createdCount {
		creators = append(creators, token)
	}
	require.Len(t, creators, 1)

	// 所有请求都“失败”并尝试释放；后续注册已撤销创建者租约，会话必须保留。
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			released, err := cache.ReleaseSessionLease(ctx, accountID, "hot", fmt.Sprintf("tok-%d", i))
			assert.NoError(t, err)
			assert.False(t, released)
		}(i)
	}
	wg.Wait()
	active, err := cache.IsSessionActive(ctx, accountID, "hot")
	require.NoError(t, err)
	require.True(t, active)
}

func TestSessionLimitLeaseExpiryCleansOwners(t *testing.T) {
	ctx := t.Context()
	rdb := testRedis(t)
	cache := NewSessionLimitCache(rdb, 5).(*sessionLimitCache)
	const accountID int64 = 9104
	for i := 0; i < 70; i++ {
		name := fmt.Sprintf("s-%d", i)
		require.NoError(t, rdb.ZAdd(ctx, sessionLimitKey(accountID), redis.Z{Score: 1, Member: name}).Err())
		require.NoError(t, rdb.HSet(ctx, sessionLimitLeaseKey(accountID), name, "stale").Err())
	}
	count, err := cache.GetActiveSessionCount(ctx, accountID)
	require.NoError(t, err)
	require.Zero(t, count)
	owners, err := rdb.HLen(ctx, sessionLimitLeaseKey(accountID)).Result()
	require.NoError(t, err)
	require.Zero(t, owners)
	allowed, created, err := cache.RegisterSessionLease(ctx, accountID, "s-1", 1, time.Minute, "new")
	require.NoError(t, err)
	require.True(t, allowed && created)
	released, err := cache.ReleaseSessionLease(ctx, accountID, "s-1", "stale")
	require.NoError(t, err)
	require.False(t, released)
	require.NoError(t, cache.UnregisterSession(ctx, accountID, "s-1"))
	released, err = cache.ReleaseSessionLease(ctx, accountID, "s-1", "new")
	require.NoError(t, err)
	require.False(t, released)
}
