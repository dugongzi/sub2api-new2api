package repository

import (
	"context"
	"testing"
	"time"

	dbent "github.com/DR-lin-eng/sub2api-no2api/ent"
	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/pagination"
	"github.com/stretchr/testify/require"
)

func TestRedeemHistoryEventPages(t *testing.T) {
	_, client := newAPIKeyRepoSQLite(t)
	checkRedeemHistoryEventPages(t, client)
}

func checkRedeemHistoryEventPages(t *testing.T, client *dbent.Client) {
	t.Helper()
	repo := &redeemCodeRepository{client: client}
	ctx := context.Background()
	owner := mustCreateAPIKeyRepoUser(t, ctx, client, "redeemer@test.invalid").ID
	other := mustCreateAPIKeyRepoUser(t, ctx, client, "other@test.invalid").ID
	at := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	create := func(name, kind string, userID int64, value float64) int64 {
		code, err := client.RedeemCode.Create().SetCode(name).SetType(kind).SetUsedBy(userID).SetUsedAt(at).SetValue(value).Save(ctx)
		require.NoError(t, err)
		return code.ID
	}
	shared := create("repeat", "balance", owner, 100)
	adjustment := create("adjustment", "admin_balance", owner, -3)
	create("private", "admin_balance", other, 90)
	use := func(userID int64, v float64) {
		_, err := client.RedeemCodeUsage.Create().SetRedeemCodeID(shared).SetUserID(userID).SetUsedAt(at).SetValue(v).Save(ctx)
		require.NoError(t, err)
	}
	use(owner, 10)
	use(other, 60)
	use(owner, 20)
	// At equal timestamps sort both sources by code ID, then repeated uses by event ID.
	for index, want := range []float64{-3, 20, 10} {
		codes, result, err := repo.ListByUserPaginated(ctx, owner, pagination.PaginationParams{Page: index + 1, PageSize: 1}, "")
		require.NoError(t, err)
		require.EqualValues(t, 3, result.Total)
		require.Len(t, codes, 1)
		require.Equal(t, want, codes[0].Value)
		require.Equal(t, owner, *codes[0].UsedBy)
	}
	// The shared code belongs to owner in the legacy table. Only the second user's own
	// usage and own adjustment contribute to that user's count and hydrated results.
	foreign, foreignPage, err := repo.ListByUserPaginated(ctx, other, pagination.PaginationParams{Page: 1, PageSize: 100}, "")
	require.NoError(t, err)
	require.EqualValues(t, 2, foreignPage.Total)
	require.Len(t, foreign, 2)
	require.Equal(t, float64(90), foreign[0].Value)
	require.Equal(t, float64(60), foreign[1].Value)
	for _, code := range foreign {
		require.Equal(t, other, *code.UsedBy)
	}
	codes, err := repo.ListByUser(ctx, owner, 2)
	require.NoError(t, err)
	require.Len(t, codes, 2)
	require.Equal(t, adjustment, codes[0].ID)
	require.Equal(t, shared, codes[1].ID)
	codes, result, err := repo.ListByUserPaginated(ctx, owner, pagination.PaginationParams{Page: 1, PageSize: 5}, "admin_balance")
	require.NoError(t, err)
	require.EqualValues(t, 1, result.Total)
	require.Len(t, codes, 1)
	require.Equal(t, adjustment, codes[0].ID)
	codes, result, err = repo.ListByUserPaginated(ctx, owner, pagination.PaginationParams{Page: 4, PageSize: 1}, "")
	require.NoError(t, err)
	require.Empty(t, codes)
	require.EqualValues(t, 3, result.Total)
	for i := 0; i < 30; i++ {
		use(owner, float64(i))
	}
	recent, err := repo.ListByUser(ctx, owner, 25)
	require.NoError(t, err)
	require.Len(t, recent, 25)
	require.Equal(t, adjustment, recent[0].ID)
	for i, code := range recent[1:] {
		require.Equal(t, float64(29-i), code.Value)
		require.Equal(t, owner, *code.UsedBy)
	}

	// A legacy row without a timestamp belongs after all dated events, even
	// when its code ID is greater than any other ID in this history.
	undated, err := client.RedeemCode.Create().SetCode("undated").SetType("admin_balance").SetUsedBy(owner).SetValue(8).Save(ctx)
	require.NoError(t, err)
	last, result, err := repo.ListByUserPaginated(ctx, owner, pagination.PaginationParams{Page: 34, PageSize: 1}, "")
	require.NoError(t, err)
	require.EqualValues(t, 34, result.Total)
	require.Len(t, last, 1)
	require.Equal(t, undated.ID, last[0].ID)
	require.Nil(t, last[0].UsedAt)
}
