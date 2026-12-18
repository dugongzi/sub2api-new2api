//go:build integration

package repository

import (
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
)

type TotpCacheSuite struct{ IntegrationRedisSuite }

func (s *TotpCacheSuite) TestConsumeVerifyAttemptIsAtomicAndBounded() {
	cache, ok := NewTotpCache(s.rdb).(*TotpCache)
	require.True(s.T(), ok)
	const workers = 32
	counts := make(chan int, workers)
	errs := make(chan error, workers)
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			count, err := cache.ConsumeVerifyAttempt(s.ctx, 8801)
			if err != nil {
				errs <- err
				return
			}
			counts <- count
		}()
	}
	wg.Wait()
	close(counts)
	close(errs)
	for err := range errs {
		require.NoError(s.T(), err)
	}
	seen := map[int]bool{}
	for count := range counts {
		seen[count] = true
	}
	require.Len(s.T(), seen, workers)
	for i := 1; i <= workers; i++ {
		require.True(s.T(), seen[i])
	}
	ttl, err := s.rdb.TTL(s.ctx, totpAttemptsKeyPrefix+"8801").Result()
	require.NoError(s.T(), err)
	require.Greater(s.T(), ttl, time.Duration(0))
}

func TestTotpCacheSuite(t *testing.T) { suite.Run(t, new(TotpCacheSuite)) }
