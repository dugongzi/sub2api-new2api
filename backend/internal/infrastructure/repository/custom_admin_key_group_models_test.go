//go:build integration

package repository

import (
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/DR-lin-eng/sub2api-no2api/internal/application/service"
	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/adminaccess"
	infraerrors "github.com/DR-lin-eng/sub2api-no2api/internal/shared/errors"
	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/pagination"
	"github.com/stretchr/testify/require"
)

func TestScopedAdminUpdateGroupModelsRollsBackOnOutboxFailure(t *testing.T) {
	client := testEntClient(t)
	repo := newGroupRepositoryWithSQL(client, integrationDB)
	original := service.GroupModelAllowlist{Enabled: true, Models: []string{"existing"}}
	g, err := client.Group.Create().SetName(scopedGroupModelsTestPrefix()).SetPlatform(service.PlatformOpenAI).
		SetModelAllowlist(service.DomainGroupModelAllowlist(original)).Save(t.Context())
	require.NoError(t, err)
	t.Cleanup(func() { _, err := integrationDB.Exec(`DELETE FROM groups WHERE id=$1`, g.ID); require.NoError(t, err) })
	ctx := adminaccess.WithPrincipal(t.Context(), scopedGroupModelsPrincipal(adminaccess.Policy{
		Rules: []adminaccess.Rule{{Permissions: []string{"groups.models.write"}, GroupIDs: []int64{g.ID}, Platforms: []string{g.Platform}}},
	}))
	// 仅拒绝这个分组的 outbox 新行，让仓储内部的真实事务在第二次写入时失败。
	constraint := fmt.Sprintf("reject_model_change_%d", g.ID)
	_, err = integrationDB.ExecContext(ctx, fmt.Sprintf(`ALTER TABLE scheduler_outbox ADD CONSTRAINT %s CHECK (group_id <> %d) NOT VALID`, constraint, g.ID))
	require.NoError(t, err)
	t.Cleanup(func() {
		_, err := integrationDB.Exec(`ALTER TABLE scheduler_outbox DROP CONSTRAINT ` + constraint)
		require.NoError(t, err)
	})
	_, err = repo.ScopedAdminUpdateGroupModels(ctx, g.ID, service.GroupModelAllowlist{Models: []string{"must-rollback"}})
	require.ErrorContains(t, err, constraint)
	row, err := client.Group.Get(ctx, g.ID)
	require.NoError(t, err)
	require.Equal(t, original, service.GroupModelAllowlistFromDomain(row.ModelAllowlist))
	var count int
	require.NoError(t, integrationDB.QueryRowContext(ctx, `SELECT count(*) FROM scheduler_outbox WHERE group_id=$1`, g.ID).Scan(&count))
	require.Zero(t, count)
}

func TestScopedAdminListGroupModelsKeepsRulesPairedAcrossPages(t *testing.T) {
	tx := testEntTx(t)
	repo := newGroupRepositoryWithSQL(tx.Client(), tx)
	prefix := scopedGroupModelsTestPrefix()
	allowed := createScopedTestGroup(t, tx.Client(), prefix+"-allowed")
	wrongPlatform := createScopedTestGroup(t, tx.Client(), prefix+"-wrong-platform")
	deleted := createScopedTestGroup(t, tx.Client(), prefix+"-deleted")
	_, err := tx.Client().Group.UpdateOneID(deleted.ID).SetDeletedAt(time.Now()).Save(t.Context())
	require.NoError(t, err)
	rules := []adminaccess.Rule{
		{Permissions: []string{"groups.models.read"}, GroupIDs: []int64{allowed.ID, deleted.ID}, Platforms: []string{service.PlatformOpenAI}},
		{Permissions: []string{"groups.models.read"}, GroupIDs: []int64{wrongPlatform.ID}, Platforms: []string{service.PlatformAnthropic}},
	}
	ctx := adminaccess.WithPrincipal(t.Context(), scopedGroupModelsPrincipal(adminaccess.Policy{Rules: rules}))
	page := pagination.PaginationParams{Page: 1, PageSize: 1}
	rows, total, err := repo.ScopedAdminListGroupModels(ctx, page, false, "", "", "")
	require.NoError(t, err)
	require.EqualValues(t, 1, total)
	require.Len(t, rows, 1)
	require.Equal(t, allowed.ID, rows[0].ID)
	page.Page++
	rows, total, err = repo.ScopedAdminListGroupModels(ctx, page, false, "", "", "")
	require.NoError(t, err)
	require.EqualValues(t, 1, total)
	require.Empty(t, rows)
	rows, total, err = repo.ScopedAdminListGroupModels(ctx, page, true, "", "inactive", "")
	require.NoError(t, err)
	require.Zero(t, total)
	require.Empty(t, rows)
	writeCtx := adminaccess.WithPrincipal(t.Context(), scopedGroupModelsPrincipal(adminaccess.Policy{Rules: []adminaccess.Rule{{Permissions: []string{"groups.models.write"}, GroupIDs: []int64{allowed.ID}}}}))
	rows, total, err = repo.ScopedAdminListGroupModels(writeCtx, page, true, "", "", "")
	require.NoError(t, err)
	require.Zero(t, total)
	require.Empty(t, rows)
	_, _, err = repo.ScopedAdminListGroupModels(t.Context(), page, true, "", "", "")
	require.Equal(t, http.StatusForbidden, infraerrors.Code(err))
}

func TestScopedAdminUpdateGroupModelsRejectsMissingDeletedAndMismatchedPlatform(t *testing.T) {
	client := testEntClient(t)
	repo := newGroupRepositoryWithSQL(client, integrationDB)
	prefix := scopedGroupModelsTestPrefix()
	deleted := createScopedTestGroup(t, client, prefix+"-deleted")
	wrongPlatform := createScopedTestGroup(t, client, prefix+"-platform")
	t.Cleanup(func() {
		_, err := integrationDB.Exec(`DELETE FROM groups WHERE id IN ($1,$2)`, deleted.ID, wrongPlatform.ID)
		require.NoError(t, err)
	})
	_, err := client.Group.UpdateOneID(deleted.ID).SetDeletedAt(time.Now()).Save(t.Context())
	require.NoError(t, err)
	missing := -deleted.ID
	ctx := adminaccess.WithPrincipal(t.Context(), scopedGroupModelsPrincipal(adminaccess.Policy{Rules: []adminaccess.Rule{
		{Permissions: []string{"groups.models.write"}, GroupIDs: []int64{missing, deleted.ID}, Platforms: []string{service.PlatformOpenAI}},
		{Permissions: []string{"groups.models.write"}, GroupIDs: []int64{wrongPlatform.ID}, Platforms: []string{service.PlatformAnthropic}},
	}}))
	cfg := service.GroupModelAllowlist{Enabled: true, Models: []string{"denied"}}
	for _, id := range []int64{missing, deleted.ID, wrongPlatform.ID} {
		_, err := repo.ScopedAdminUpdateGroupModels(ctx, id, cfg)
		require.Equal(t, http.StatusNotFound, infraerrors.Code(err), "group %d", id)
	}
	_, err = repo.ScopedAdminUpdateGroupModels(t.Context(), wrongPlatform.ID, cfg)
	require.Equal(t, http.StatusForbidden, infraerrors.Code(err))
}
