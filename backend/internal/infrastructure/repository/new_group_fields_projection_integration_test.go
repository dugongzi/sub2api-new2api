//go:build integration

package repository

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/DR-lin-eng/sub2api-no2api/internal/application/service"
	"github.com/stretchr/testify/require"
)

func TestGetByKeyForAuthCarriesNewGroupAndUserFields(t *testing.T) {
	ctx := context.Background()
	suffix := time.Now().UnixNano()
	searchPrice := 2.75
	audioPrice := 0.125
	groupRepo := newGroupRepositoryWithSQL(integrationEntClient, integrationDB)
	group := &service.Group{
		Name: fmt.Sprintf("stage7-fields-%d", suffix), Platform: service.PlatformOpenAI, RateMultiplier: 1,
		VideoModelPrices: map[string]map[string]float64{"grok-imagine-video": {"480p": 0.2}},
		SearchPricePer1k: &searchPrice, AudioRealtimePricePerMin: &audioPrice,
		AudioTTSPricePerMillionChars: &audioPrice, AudioSTTPricePerHour: &audioPrice,
		ForceOpenAIUltrafast:      true,
		CodexModelsManifestConfig: service.GroupCodexModelsManifestConfig{Enabled: true, AccountIDs: []int64{31, 47}},
	}
	require.NoError(t, groupRepo.Create(ctx, group))
	userRepo := NewUserRepository(integrationEntClient, integrationDB)
	user := &service.User{
		Email: fmt.Sprintf("stage7-fields-%d@example.com", suffix), PasswordHash: "test-password-hash",
		Concurrency: 5, RestrictPublicGroups: true,
	}
	require.NoError(t, userRepo.Create(ctx, user))
	groupID := group.ID
	keyValue := fmt.Sprintf("sk-stage7-fields-%d", suffix)
	apiKeyRepo := NewAPIKeyRepository(integrationEntClient, integrationDB)
	key := &service.APIKey{UserID: user.ID, GroupID: &groupID, Key: keyValue, Name: "stage7-fields", Status: service.StatusActive}
	require.NoError(t, apiKeyRepo.Create(ctx, key))
	t.Cleanup(func() {
		_, err := integrationDB.ExecContext(ctx, "DELETE FROM auth_cache_invalidation_outbox WHERE cache_key = encode(sha256(convert_to($1, 'UTF8')), 'hex')", keyValue)
		require.NoError(t, err)
		_, err = integrationDB.ExecContext(ctx, "DELETE FROM api_keys WHERE id = $1", key.ID)
		require.NoError(t, err)
		_, err = integrationDB.ExecContext(ctx, "DELETE FROM users WHERE id = $1", user.ID)
		require.NoError(t, err)
		_, err = integrationDB.ExecContext(ctx, "DELETE FROM scheduler_outbox WHERE group_id = $1", group.ID)
		require.NoError(t, err)
		_, err = integrationDB.ExecContext(ctx, "DELETE FROM groups WHERE id = $1", group.ID)
		require.NoError(t, err)
	})

	got, err := apiKeyRepo.GetByKeyForAuth(ctx, keyValue)
	require.NoError(t, err)
	require.True(t, got.User.RestrictPublicGroups)
	require.NotNil(t, got.Group)
	require.Equal(t, group.VideoModelPrices, got.Group.VideoModelPrices)
	require.Equal(t, &searchPrice, got.Group.SearchPricePer1k)
	require.Equal(t, &audioPrice, got.Group.AudioRealtimePricePerMin)
	require.Equal(t, &audioPrice, got.Group.AudioTTSPricePerMillionChars)
	require.Equal(t, &audioPrice, got.Group.AudioSTTPricePerHour)
	require.True(t, got.Group.ForceOpenAIUltrafast)
	require.Equal(t, group.CodexModelsManifestConfig, got.Group.CodexModelsManifestConfig)
}
