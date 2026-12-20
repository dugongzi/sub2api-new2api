//go:build integration

package repository

import (
	"testing"
	"time"

	"github.com/DR-lin-eng/sub2api-no2api/internal/application/service"
	"github.com/stretchr/testify/require"
)

func TestMigratedMediaStudioKeyGroupSelection(t *testing.T) {
	ctx := t.Context()
	client := integrationEntClient
	owner := mustCreateUser(t, client, &service.User{Email: "studio-claim@example.invalid"})
	other := mustCreateUser(t, client, &service.User{Email: "studio-other@example.invalid"})
	group := func(name string, exclusive bool) int64 {
		return mustCreateGroup(t, client, &service.Group{Name: name, Platform: service.PlatformOpenAI, IsExclusive: exclusive}).ID
	}
	firstGroup, secondGroup, private := group("claim-first", false), group("claim-second", false), group("claim-private", true)
	t.Cleanup(func() {
		_, _ = integrationDB.Exec("DELETE FROM api_keys WHERE user_id IN ($1,$2)", owner.ID, other.ID)
		_, _ = integrationDB.Exec("DELETE FROM groups WHERE id IN ($1,$2,$3)", firstGroup, secondGroup, private)
		_, _ = integrationDB.Exec("DELETE FROM users WHERE id IN ($1,$2)", owner.ID, other.ID)
	})
	seed := func(userID int64, label string, mark bool, expires *time.Time, used float64) int64 {
		key := mustCreateApiKey(t, client, &service.APIKey{
			Name: service.MediaStudioAPIKeyName, Key: "fixture-studio-" + label, UserID: userID,
			Status: "inactive", ExpiresAt: expires, Quota: 10, QuotaUsed: used,
		})
		if mark {
			_, err := integrationDB.ExecContext(ctx, "INSERT INTO site_migration_studio_rebinds(api_key_id) VALUES ($1)", key.ID)
			require.NoError(t, err)
		}
		return key.ID
	}
	past := time.Now().Add(-time.Hour)
	seed(other.ID, "other", true, nil, 0)
	seed(owner.ID, "disabled", false, nil, 0)
	seed(owner.ID, "expired", true, &past, 0)
	seed(owner.ID, "exhausted", true, nil, 10)
	first := seed(owner.ID, "first", true, nil, 3)
	second := seed(owner.ID, "second", true, nil, 0)
	keys := NewAPIKeyRepository(client, integrationDB)
	groups := NewGroupRepository(client, integrationDB)
	newStudio := func() *service.MediaStudioService {
		api := service.NewAPIKeyService(keys, NewUserRepository(client, integrationDB), groups, NewUserSubscriptionRepository(client), nil, nil, nil)
		return service.NewMediaStudioService(nil, groups, api, nil, nil)
	}
	studio := newStudio()
	_, err := studio.EnsureAPIKey(ctx, owner.ID, "chat", private)
	require.ErrorIs(t, err, service.ErrMediaStudioGroupUnavailable)

	// Separate service instances cannot rely on the same process-local mutex.
	type result struct {
		key *service.APIKey
		err error
	}
	results := make(chan result, 2)
	for _, node := range []*service.MediaStudioService{studio, newStudio()} {
		go func() {
			key, err := node.EnsureAPIKey(ctx, owner.ID, "chat", firstGroup)
			results <- result{key, err}
		}()
	}
	one, two := <-results, <-results
	for _, r := range []result{one, two} {
		require.NoError(t, r.err)
		require.NotNil(t, r.key)
		require.Equal(t, first, r.key.ID)
		require.Equal(t, firstGroup, *r.key.GroupID)
		require.Equal(t, service.StatusActive, r.key.Status)
		require.Equal(t, 3.0, r.key.QuotaUsed)
	}
	next, err := studio.EnsureAPIKey(ctx, owner.ID, "chat", secondGroup)
	require.NoError(t, err)
	require.Equal(t, second, next.ID)
	again, err := studio.EnsureAPIKey(ctx, owner.ID, "chat", firstGroup)
	require.NoError(t, err)
	require.Equal(t, first, again.ID)
	var total, active, pending int
	err = integrationDB.QueryRowContext(ctx, `
		SELECT count(*), count(*) FILTER (WHERE k.status='active' AND k.group_id IS NOT NULL
			AND k.group_bindings=jsonb_build_array(jsonb_build_object('group_id',k.group_id))),
			count(m.api_key_id)
		FROM api_keys k LEFT JOIN site_migration_studio_rebinds m ON m.api_key_id=k.id
		WHERE k.user_id IN ($1,$2)`, owner.ID, other.ID).Scan(&total, &active, &pending)
	require.NoError(t, err)
	require.Equal(t, 6, total)
	require.Equal(t, 2, active)
	require.Equal(t, 3, pending)
}
