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
