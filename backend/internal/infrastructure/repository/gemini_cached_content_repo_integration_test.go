//go:build integration

package repository

import (
	"fmt"
	"testing"
	"time"

	"github.com/DR-lin-eng/sub2api-no2api/internal/application/service"
	"github.com/stretchr/testify/require"
)

func TestGeminiCachedContentConcurrentCapacity(t *testing.T) {
	r := NewGeminiCachedContentRepository(integrationDB)
	key := time.Now().UnixNano()
	defer integrationDB.Exec("DELETE FROM gemini_cached_contents WHERE api_key_id = $1", key)
	results := make(chan error, 8)
	for i := range cap(results) {
		go func() {
			results <- r.Create(t.Context(), &service.GeminiCachedContent{APIKeyID: key, PublicID: fmt.Sprintf("cap-%d-%d", key, i), ExpireTime: time.Now().Add(time.Hour)}, 2)
		}()
	}
	var successes int
	for range cap(results) {
		if err := <-results; err == nil {
			successes++
		} else {
			require.ErrorIs(t, err, service.ErrGeminiCachedContentLimit)
		}
	}
	require.Equal(t, 2, successes)
	require.ErrorIs(t, r.CheckCapacity(t.Context(), key, 2), service.ErrGeminiCachedContentLimit)
	require.NoError(t, r.CheckCapacity(t.Context(), key+1, 2))
	_, err := integrationDB.Exec("UPDATE gemini_cached_contents SET expire_time=NOW() WHERE api_key_id=$1", key)
	require.NoError(t, err)
	require.NoError(t, r.CheckCapacity(t.Context(), key, 2))
}

func TestGeminiCachedContentPatchBillsOnlyNewStorageAcrossInstances(t *testing.T) {
	ctx := t.Context()
	repoA := NewGeminiCachedContentRepository(integrationDB)
	repoB := NewGeminiCachedContentRepository(integrationDB)
	first := service.NewGeminiCachedContentService(repoA, nil, nil)
	second := service.NewGeminiCachedContentService(repoB, nil, nil)
	key := time.Now().UnixNano()
	publicID := fmt.Sprintf("renew-%d", key)
	start := time.Now().UTC().Truncate(time.Second)
	defer integrationDB.Exec("DELETE FROM gemini_cached_contents WHERE api_key_id = $1", key)
	require.NoError(t, repoA.Create(ctx, &service.GeminiCachedContent{
		APIKeyID: key, PublicID: publicID, TotalTokenCount: 1000, ExpireTime: start.Add(time.Hour),
	}, 2))
	current, err := repoA.GetForOwner(ctx, key, publicID)
	require.NoError(t, err)
	stale, err := repoB.GetForOwner(ctx, key, publicID)
	require.NoError(t, err)

	lease, err := first.BeginMutation(ctx, current)
	require.NoError(t, err)
	_, err = second.BeginMutation(ctx, stale)
	require.ErrorIs(t, err, service.ErrGeminiCachedContentMutationConflict)
	require.NoError(t, first.CommitMutation(ctx, lease, start.Add(2*time.Hour)))
	require.Equal(t, 1000.0, service.GeminiCachedContentStorageTokenHours(current.TotalTokenCount, current.ExpireTime.Sub(lease.Baseline())))

	// A late request must reload the expiry even after the first lease is gone.
	_, err = second.BeginMutation(ctx, stale)
	require.ErrorIs(t, err, service.ErrGeminiCachedContentMutationConflict)
	refreshed, err := repoB.GetForOwner(ctx, key, publicID)
	require.NoError(t, err)
	next, err := second.BeginMutation(ctx, refreshed)
	require.NoError(t, err)
	require.NoError(t, second.CommitMutation(ctx, next, start.Add(3*time.Hour)))
	require.Equal(t, 1000.0, service.GeminiCachedContentStorageTokenHours(refreshed.TotalTokenCount, refreshed.ExpireTime.Sub(next.Baseline())))
	saved, err := repoA.GetForOwner(ctx, key, publicID)
	require.NoError(t, err)
	require.True(t, saved.ExpireTime.Equal(start.Add(3*time.Hour)))
}
