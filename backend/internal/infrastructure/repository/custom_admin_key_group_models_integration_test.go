//go:build integration

package repository

import (
	"fmt"
	"net/http"
	"testing"
	"time"

	dbent "github.com/DR-lin-eng/sub2api-no2api/ent"
	"github.com/DR-lin-eng/sub2api-no2api/internal/application/service"
	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/adminaccess"
	infraerrors "github.com/DR-lin-eng/sub2api-no2api/internal/shared/errors"
	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/pagination"
	"github.com/stretchr/testify/require"
)

func scopedGroupModelsTestPrefix() string {
	return fmt.Sprintf("scoped-models-%d", time.Now().UnixNano())
}

func scopedGroupModelsPrincipal(policy adminaccess.Policy) *adminaccess.Principal {
	return &adminaccess.Principal{Policy: policy}
}

func createScopedTestGroup(t *testing.T, client *dbent.Client, name string) *dbent.Group {
	t.Helper()
	g, err := client.Group.Create().SetName(name).SetPlatform(service.PlatformOpenAI).SetStatus(service.StatusActive).Save(t.Context())
	require.NoError(t, err)
	return g
}

// 写入路径自行开启并提交事务，按 ID 清理测试分组及其 outbox 事件。
func cleanupScopedGroupAfterTest(t *testing.T, groupID int64) {
	t.Helper()
	t.Cleanup(func() {
		_, err := integrationDB.Exec(`DELETE FROM scheduler_outbox WHERE group_id = $1`, groupID)
		require.NoError(t, err)
		_, err = integrationDB.Exec(`DELETE FROM groups WHERE id = $1`, groupID)
		require.NoError(t, err)
	})
}

// 受限写入只落 model_allowlist：备注、倍率等敏感字段在事务内保持原值。
func TestScopedAdminUpdateGroupModelsWritesOnlyAllowlist(t *testing.T) {
	client := testEntClient(t)
	repo := newGroupRepositoryWithSQL(client, integrationDB)
	prefix := scopedGroupModelsTestPrefix()

	g, err := client.Group.Create().
		SetName(prefix).
		SetPlatform(service.PlatformOpenAI).
		SetRateMultiplier(9).
		SetDescription("不可泄露的分组备注").
		SetStatus(service.StatusActive).
		Save(t.Context())
	require.NoError(t, err)
	cleanupScopedGroupAfterTest(t, g.ID)

	ctx := adminaccess.WithPrincipal(t.Context(), scopedGroupModelsPrincipal(adminaccess.Policy{
		Rules: []adminaccess.Rule{{
			Permissions: []string{"groups.models.write"}, GroupIDs: []int64{g.ID}, Platforms: []string{service.PlatformOpenAI},
		}},
	}))

	updated, err := repo.ScopedAdminUpdateGroupModels(ctx, g.ID, service.GroupModelAllowlist{Enabled: true, Models: []string{"gpt-test"}})
	require.NoError(t, err)
	require.Equal(t, g.ID, updated.ID)
	require.Equal(t, []string{"gpt-test"}, updated.ModelAllowlist.Models)
	require.Empty(t, updated.Description, "仓储返回投影不应带出备注")
	require.Zero(t, updated.RateMultiplier, "仓储返回投影不应带出倍率")

	row, err := client.Group.Get(t.Context(), g.ID)
	require.NoError(t, err)
	require.True(t, row.ModelAllowlist.Enabled)
	require.Equal(t, []string{"gpt-test"}, service.GroupModelAllowlistFromDomain(row.ModelAllowlist).Models)
	require.Equal(t, 9.0, row.RateMultiplier, "写入白名单不得改动倍率")
	require.NotNil(t, row.Description)
	require.Equal(t, "不可泄露的分组备注", *row.Description, "写入白名单不得改动备注")

	// 分组变更必须进入调度 outbox，否则其它节点不会刷新分组缓存/调度视图。
	var outboxCount int
	require.NoError(t, integrationDB.QueryRowContext(t.Context(),
		"SELECT count(*) FROM scheduler_outbox WHERE event_type = $1 AND group_id = $2",
		service.SchedulerOutboxEventGroupChanged, g.ID).Scan(&outboxCount))
	require.EqualValues(t, 1, outboxCount)
}

// 未授权分组返回 404 语义错误，且不得写入。
func TestScopedAdminUpdateGroupModelsRejectsUnauthorizedGroup(t *testing.T) {
	client := testEntClient(t)
	repo := newGroupRepositoryWithSQL(client, integrationDB)
	prefix := scopedGroupModelsTestPrefix()

	allowed := createScopedTestGroup(t, client, prefix+"-allowed")
	cleanupScopedGroupAfterTest(t, allowed.ID)
	other := createScopedTestGroup(t, client, prefix+"-other")
	cleanupScopedGroupAfterTest(t, other.ID)
	anthropic, err := client.Group.Create().SetName(prefix + "-anthropic").
		SetPlatform(service.PlatformAnthropic).SetStatus(service.StatusActive).Save(t.Context())
	require.NoError(t, err)
	cleanupScopedGroupAfterTest(t, anthropic.ID)

	ctx := adminaccess.WithPrincipal(t.Context(), scopedGroupModelsPrincipal(adminaccess.Policy{
		Rules: []adminaccess.Rule{{
			Permissions: []string{"groups.models.write"}, GroupIDs: []int64{allowed.ID}, Platforms: []string{service.PlatformOpenAI},
		}},
	}))

	for _, target := range []int64{other.ID, anthropic.ID} {
		_, err := repo.ScopedAdminUpdateGroupModels(ctx, target, service.GroupModelAllowlist{Models: []string{"x"}})
		require.Error(t, err, "未授权分组 %d 不得写入", target)
		require.Equal(t, http.StatusNotFound, infraerrors.Code(err), "越权写入应伪装成 404，避免探测分组存在性")
	}

	row, err := client.Group.Get(t.Context(), other.ID)
	require.NoError(t, err)
	require.Empty(t, row.ModelAllowlist.Models)
}

// 列表只在授权范围内过滤，且仅对 models.read 命中的行加载白名单。
func TestScopedAdminListGroupModelsScopesAndLoadsAllowlistOnlyWhenAuthorized(t *testing.T) {
	tx := testEntTx(t)
	client := tx.Client()
	repo := newGroupRepositoryWithSQL(client, tx)
	prefix := scopedGroupModelsTestPrefix()

	withModels, err := client.Group.Create().SetName(prefix + "-alpha").
		SetPlatform(service.PlatformOpenAI).SetStatus(service.StatusActive).
		SetModelAllowlist(service.DomainGroupModelAllowlist(service.GroupModelAllowlist{Enabled: true, Models: []string{"gpt-test"}})).
		SetDescription("不可泄露的分组备注").SetRateMultiplier(9).Save(t.Context())
	require.NoError(t, err)
	listOnly := createScopedTestGroup(t, client, prefix+"-beta")
	outOfScope := createScopedTestGroup(t, client, prefix+"-gamma")
	otherPlatform, err := client.Group.Create().SetName(prefix + "-delta").
		SetPlatform(service.PlatformAnthropic).SetStatus(service.StatusActive).Save(t.Context())
	require.NoError(t, err)

	ctx := adminaccess.WithPrincipal(t.Context(), scopedGroupModelsPrincipal(adminaccess.Policy{
		Rules: []adminaccess.Rule{
			{Permissions: []string{"groups.list.read"}, GroupIDs: []int64{withModels.ID, listOnly.ID}, Platforms: []string{service.PlatformOpenAI}},
			{Permissions: []string{"groups.models.read"}, GroupIDs: []int64{withModels.ID}, Platforms: []string{service.PlatformOpenAI}},
		},
	}))

	groups, total, err := repo.ScopedAdminListGroupModels(ctx, pagination.PaginationParams{Page: 1, PageSize: 50}, false, "", "", "")
	require.NoError(t, err)
	require.EqualValues(t, 2, total, "总数只统计授权分组")
	require.Len(t, groups, 2)

	byID := make(map[int64]service.Group, len(groups))
	for _, g := range groups {
		byID[g.ID] = g
		require.Empty(t, g.Description, "受限列表不得返回备注")
		require.Zero(t, g.RateMultiplier, "受限列表不得返回倍率")
	}
	require.Contains(t, byID, withModels.ID)
	require.Contains(t, byID, listOnly.ID)
	require.NotContains(t, byID, outOfScope.ID)
	require.NotContains(t, byID, otherPlatform.ID)
	require.Equal(t, []string{"gpt-test"}, byID[withModels.ID].ModelAllowlist.Models, "models.read 命中才加载白名单")
	require.Empty(t, byID[listOnly.ID].ModelAllowlist.Models, "仅 list.read 的分组不带白名单")

	// 平台过滤在授权范围内继续生效。
	groups, total, err = repo.ScopedAdminListGroupModels(ctx, pagination.PaginationParams{Page: 1, PageSize: 50}, false, service.PlatformAnthropic, "", "")
	require.NoError(t, err)
	require.EqualValues(t, 0, total)
	require.Empty(t, groups)

	// 搜索按名称子串过滤，且不会越过授权边界。
	groups, total, err = repo.ScopedAdminListGroupModels(ctx, pagination.PaginationParams{Page: 1, PageSize: 50}, false, "", "", "gamma")
	require.NoError(t, err)
	require.EqualValues(t, 0, total)
	require.Empty(t, groups)
}

// 无任何分组规则时直接返回空集，不回落到全表。
func TestScopedAdminListGroupModelsWithoutRulesReturnsEmpty(t *testing.T) {
	tx := testEntTx(t)
	client := tx.Client()
	repo := newGroupRepositoryWithSQL(client, tx)
	createScopedTestGroup(t, client, scopedGroupModelsTestPrefix())

	ctx := adminaccess.WithPrincipal(t.Context(), scopedGroupModelsPrincipal(adminaccess.Policy{}))
	groups, total, err := repo.ScopedAdminListGroupModels(ctx, pagination.PaginationParams{Page: 1, PageSize: 50}, false, "", "", "")
	require.NoError(t, err)
	require.EqualValues(t, 0, total)
	require.Empty(t, groups)
}
