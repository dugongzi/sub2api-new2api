//go:build unit

package service

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
)

type plazaVisibilityUserRepo struct {
	UserRepository
	restricted bool
}

func (r plazaVisibilityUserRepo) GetByID(context.Context, int64) (*User, error) {
	return &User{RestrictPublicGroups: r.restricted, AllowedGroups: []int64{1, 2}}, nil
}

type plazaVisibilitySubRepo struct {
	UserSubscriptionRepository
	err error
}

func (r plazaVisibilitySubRepo) ListActiveByUserID(context.Context, int64) ([]UserSubscription, error) {
	return []UserSubscription{{GroupID: 2}, {GroupID: 3}}, r.err
}
func TestPlazaVisibilityIncludesActiveSubscriptionsAndPreservesExplicitGrants(t *testing.T) {
	for _, restricted := range []bool{true, false} {
		s := &APIKeyService{userRepo: plazaVisibilityUserRepo{restricted: restricted}, userSubRepo: plazaVisibilitySubRepo{}}
		got, flag, err := s.GetUserGroupVisibility(context.Background(), 1)
		require.NoError(t, err)
		require.Equal(t, restricted, flag)
		require.Equal(t, map[int64]struct{}{1: {}, 2: {}, 3: {}}, got)
		s.userSubRepo = plazaVisibilitySubRepo{err: errors.New("db unavailable")}
		got, _, err = s.GetUserGroupVisibility(context.Background(), 1)
		require.Error(t, err)
		require.Nil(t, got)
	}
}
