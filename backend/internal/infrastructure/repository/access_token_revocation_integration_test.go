//go:build integration

package repository

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
)

type accessRevocationSuite struct{ IntegrationRedisSuite }

func TestAccessRevocation(t *testing.T) { suite.Run(t, new(accessRevocationSuite)) }

func (s *accessRevocationSuite) TestMarkerIsScopedAndExpires() {
	cache, ok := NewRefreshTokenCache(s.rdb).(*refreshTokenCache)
	require.True(s.T(), ok)
	before := time.Now().Add(-time.Minute)
	require.NoError(s.T(), cache.RevokeAllAccessTokens(s.ctx, 401, time.Hour))
	for _, tc := range []struct {
		userID  int64
		issued  time.Time
		revoked bool
	}{{401, before, true}, {402, before, false}, {401, time.Now().Add(time.Second), false}} {
		revoked, err := cache.IsAccessTokenRevokedAfter(s.ctx, tc.userID, tc.issued)
		require.NoError(s.T(), err)
		require.Equal(s.T(), tc.revoked, revoked)
	}
	ttl, err := s.rdb.TTL(s.ctx, accessTokenRevokedKey(401)).Result()
	require.NoError(s.T(), err)
	require.Positive(s.T(), ttl)
	require.LessOrEqual(s.T(), ttl, time.Hour)
}
