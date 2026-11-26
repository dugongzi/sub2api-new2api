//go:build integration

package repository

import (
	"context"
	"testing"

	"github.com/DR-lin-eng/sub2api-no2api/internal/application/service"
	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/pagination"
	"github.com/stretchr/testify/require"
)

// TestDeleteCascadeIfEmpty_EmptyGroupDeletes 覆盖 simple 模式下的「仅允许删除空分组」。
func TestDeleteCascadeIfEmpty_EmptyGroupDeletes(t *testing.T) {
	ctx := context.Background()
	entClient := testEntClient(t)
	groupRepo := newGroupRepositoryWithSQL(entClient, integrationDB)

	group := mustCreateGroup(t, entClient, &service.Group{Name: uniqueTestValue(t, "guarded-empty")})
	t.Cleanup(func() {
		_, _ = integrationDB.ExecContext(context.Background(), "DELETE FROM groups WHERE id = $1", group.ID)
	})

	_, err := groupRepo.DeleteCascadeIfEmpty(ctx, group.ID)
	require.NoError(t, err)

	_, err = groupRepo.GetByID(ctx, group.ID)
	require.ErrorIs(t, err, service.ErrGroupNotFound)
}

// TestDeleteCascadeIfEmpty_RejectsGroupWithLiveAccount 证明守卫在存在活跃账号时
// 返回 ErrGroupNotEmpty，且分组与绑定关系原样保留。
func TestDeleteCascadeIfEmpty_RejectsGroupWithLiveAccount(t *testing.T) {
	ctx := context.Background()
	entClient := testEntClient(t)
	groupRepo := newGroupRepositoryWithSQL(entClient, integrationDB)

	group := mustCreateGroup(t, entClient, &service.Group{Name: uniqueTestValue(t, "guarded-nonempty")})
	account := mustCreateAccount(t, entClient, &service.Account{Name: uniqueTestValue(t, "guarded-account"), Platform: service.PlatformAnthropic})
	mustBindAccountToGroup(t, entClient, account.ID, group.ID, 1)
	t.Cleanup(func() {
		_, _ = integrationDB.ExecContext(context.Background(), "DELETE FROM account_groups WHERE group_id = $1", group.ID)
		_, _ = integrationDB.ExecContext(context.Background(), "DELETE FROM accounts WHERE id = $1", account.ID)
		_, _ = integrationDB.ExecContext(context.Background(), "DELETE FROM groups WHERE id = $1", group.ID)
	})

	_, err := groupRepo.DeleteCascadeIfEmpty(ctx, group.ID)
	require.ErrorIs(t, err, service.ErrGroupNotEmpty)

	// 分组未被软删除，绑定仍在。
	_, err = groupRepo.GetByID(ctx, group.ID)
	require.NoError(t, err)
	var bindings int
	require.NoError(t, integrationDB.QueryRowContext(ctx,
		"SELECT COUNT(*) FROM account_groups WHERE group_id = $1", group.ID).Scan(&bindings))
	require.Equal(t, 1, bindings)
}

// TestDeleteCascadeIfEmpty_IgnoresSoftDeletedAccount 证明 EXISTS 只看
// deleted_at IS NULL 的账号：只剩软删账号的分组可按「空」删除。
func TestDeleteCascadeIfEmpty_IgnoresSoftDeletedAccount(t *testing.T) {
	ctx := context.Background()
	entClient := testEntClient(t)
	groupRepo := newGroupRepositoryWithSQL(entClient, integrationDB)

	group := mustCreateGroup(t, entClient, &service.Group{Name: uniqueTestValue(t, "guarded-softdeleted")})
	account := mustCreateAccount(t, entClient, &service.Account{Name: uniqueTestValue(t, "softdeleted-account"), Platform: service.PlatformAnthropic})
	mustBindAccountToGroup(t, entClient, account.ID, group.ID, 1)
	t.Cleanup(func() {
		_, _ = integrationDB.ExecContext(context.Background(), "DELETE FROM account_groups WHERE group_id = $1", group.ID)
		_, _ = integrationDB.ExecContext(context.Background(), "DELETE FROM accounts WHERE id = $1", account.ID)
		_, _ = integrationDB.ExecContext(context.Background(), "DELETE FROM groups WHERE id = $1", group.ID)
	})

	_, err := integrationDB.ExecContext(ctx, "UPDATE accounts SET deleted_at = NOW() WHERE id = $1", account.ID)
	require.NoError(t, err)

	_, err = groupRepo.DeleteCascadeIfEmpty(ctx, group.ID)
	require.NoError(t, err)

	_, err = groupRepo.GetByID(ctx, group.ID)
	require.ErrorIs(t, err, service.ErrGroupNotFound)
}

// TestListBindableWithFilters_ExcludesCompositeFromItemsAndTotal 证明数据库侧过滤
// composite 后，分页 total 与可见集合一致（simple 模式专用）。
func TestListBindableWithFilters_ExcludesCompositeFromItemsAndTotal(t *testing.T) {
	ctx := context.Background()
	entClient := testEntClient(t)
	groupRepo := newGroupRepositoryWithSQL(entClient, integrationDB)

	suffix := uniqueTestValue(t, "bindable")
	concrete := mustCreateGroup(t, entClient, &service.Group{Name: suffix + "-concrete", Platform: service.PlatformAnthropic})
	composite := mustCreateGroup(t, entClient, &service.Group{Name: suffix + "-composite", Platform: service.PlatformComposite})
	t.Cleanup(func() {
		_, _ = integrationDB.ExecContext(context.Background(), "DELETE FROM groups WHERE id IN ($1, $2)", concrete.ID, composite.ID)
	})

	params := pagination.PaginationParams{Page: 1, PageSize: 50}
	plainItems, plainTotal, err := groupRepo.ListWithFilters(ctx, params, "", "", suffix, nil)
	require.NoError(t, err)
	require.EqualValues(t, 2, plainTotal.Total, "未过滤时两类分组都在")
	require.Len(t, plainItems, 2)

	bindableItems, bindableTotal, err := groupRepo.ListBindableWithFilters(ctx, params, "", "", suffix, nil)
	require.NoError(t, err)
	require.EqualValues(t, 1, bindableTotal.Total, "total 必须与可见集合一致")
	require.Len(t, bindableItems, 1)
	require.Equal(t, concrete.ID, bindableItems[0].ID)
	for _, item := range bindableItems {
		require.NotEqual(t, service.PlatformComposite, item.Platform)
	}
}
