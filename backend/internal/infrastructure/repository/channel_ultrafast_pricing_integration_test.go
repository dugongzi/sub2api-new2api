//go:build integration

package repository

import (
	"context"
	"database/sql"
	"testing"

	"github.com/DR-lin-eng/sub2api-no2api/internal/application/service"
	dbmigrations "github.com/DR-lin-eng/sub2api-no2api/migrations"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestChannelUltrafastPricingMigrationPreservesExistingCards(t *testing.T) {
	ctx := context.Background()
	tx := testTx(t)
	// Shadow the live table on this connection so the historical schema
	// fixture never takes an exclusive DDL lock on a shared pricing table.
	_, err := tx.ExecContext(ctx, `CREATE TEMP TABLE channel_model_pricing (
		id BIGSERIAL PRIMARY KEY, models JSONB, fast_multiplier NUMERIC(12,6)
	) ON COMMIT DROP`)
	require.NoError(t, err)
	var pricingID int64
	require.NoError(t, tx.QueryRowContext(ctx, `INSERT INTO channel_model_pricing (models, fast_multiplier) VALUES ('["gpt-6-astra"]', 2.5) RETURNING id`).Scan(&pricingID))
	migration, err := dbmigrations.FS.ReadFile("296_channel_pricing_ultrafast_multiplier.sql")
	require.NoError(t, err)
	for range 2 {
		_, err = tx.ExecContext(ctx, string(migration))
		require.NoError(t, err)
		var ultrafast sql.NullFloat64
		var fast float64
		require.NoError(t, tx.QueryRowContext(ctx, `SELECT ultrafast_multiplier, fast_multiplier FROM channel_model_pricing WHERE id = $1`, pricingID).Scan(&ultrafast, &fast))
		require.False(t, ultrafast.Valid)
		require.Equal(t, 2.5, fast)
	}
	_, err = tx.ExecContext(ctx, `UPDATE channel_model_pricing SET ultrafast_multiplier = 1.25 WHERE id = $1`, pricingID)
	require.NoError(t, err)
	_, err = tx.ExecContext(ctx, string(migration))
	require.NoError(t, err)
	var configured float64
	require.NoError(t, tx.QueryRowContext(ctx, `SELECT ultrafast_multiplier FROM channel_model_pricing WHERE id = $1`, pricingID).Scan(&configured))
	require.Equal(t, 1.25, configured)
}

func TestChannelUltrafastPricingCreateUpdateReplace(t *testing.T) {
	ctx := context.Background()
	repo := &channelRepository{db: integrationDB}
	var channelID int64
	require.NoError(t, integrationDB.QueryRowContext(ctx, `INSERT INTO channels (name) VALUES ($1) RETURNING id`, "ultrafast-"+uuid.NewString()).Scan(&channelID))
	t.Cleanup(func() {
		_, err := integrationDB.ExecContext(context.Background(), `DELETE FROM channels WHERE id = $1`, channelID)
		require.NoError(t, err)
	})
	multiplier := 3.0
	pricing := service.ChannelModelPricing{
		ChannelID: channelID, Platform: service.PlatformOpenAI, Models: []string{"gpt-6-astra"},
		UltrafastMultiplier: &multiplier,
	}
	require.NoError(t, repo.CreateModelPricing(ctx, &pricing))
	assertStored := func(want *float64) {
		t.Helper()
		listed, err := repo.ListModelPricing(ctx, channelID)
		require.NoError(t, err)
		require.Len(t, listed, 1)
		require.Equal(t, want, listed[0].UltrafastMultiplier)
		batch, err := repo.batchLoadModelPricing(ctx, []int64{channelID})
		require.NoError(t, err)
		require.Len(t, batch[channelID], 1)
		require.Equal(t, want, batch[channelID][0].UltrafastMultiplier)
	}
	assertStored(&multiplier)
	multiplier = 1.25
	require.NoError(t, repo.UpdateModelPricing(ctx, &pricing))
	assertStored(&multiplier)
	pricing.UltrafastMultiplier = nil
	require.NoError(t, repo.UpdateModelPricing(ctx, &pricing))
	assertStored(nil)
	var stored sql.NullFloat64
	require.NoError(t, integrationDB.QueryRowContext(ctx, `SELECT ultrafast_multiplier FROM channel_model_pricing WHERE id = $1`, pricing.ID).Scan(&stored))
	require.False(t, stored.Valid)

	multiplier = 1
	pricing.UltrafastMultiplier = &multiplier
	require.NoError(t, repo.ReplaceModelPricing(ctx, channelID, []service.ChannelModelPricing{pricing}))
	assertStored(&multiplier)
	for _, invalid := range []float64{0, -1} {
		err := repo.ReplaceModelPricing(ctx, channelID, []service.ChannelModelPricing{{
			Platform: service.PlatformOpenAI, Models: []string{"invalid"}, UltrafastMultiplier: &invalid,
		}})
		require.Error(t, err)
		assertStored(&multiplier) // A rejected replacement must preserve the old card.
	}
}
