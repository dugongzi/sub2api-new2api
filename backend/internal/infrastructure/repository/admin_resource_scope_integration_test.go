//go:build integration

package repository

import (
	"testing"

	"github.com/DR-lin-eng/sub2api-no2api/internal/application/service"
	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/adminaccess"
	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/pagination"
	"github.com/stretchr/testify/require"
)

func TestAdminResourceScopeFiltersListsAndTotals(t *testing.T) {
	tx := testEntTx(t)
	client := tx.Client()
	accounts := newAccountRepositoryWithSQL(client, tx, nil)
	groups := newGroupRepositoryWithSQL(client, tx)
	prefix := scopedGroupModelsTestPrefix()
	group := func(name, platform string) int64 {
		t.Helper()
		row, err := client.Group.Create().SetName(prefix + name).SetPlatform(platform).SetStatus(service.StatusActive).Save(t.Context())
		require.NoError(t, err)
		return row.ID
	}
	in := group("-openai", service.PlatformOpenAI)
	out := group("-other", service.PlatformOpenAI)
	gemini := group("-gemini", service.PlatformGemini)
	create := func(name, platform, kind string, ids ...int64) int64 {
		t.Helper()
		row, err := client.Account.Create().SetName(prefix + name).SetPlatform(platform).SetType(kind).
			SetStatus(service.StatusActive).SetCredentials(map[string]any{"email": prefix + name + "@example.invalid"}).Save(t.Context())
		require.NoError(t, err)
		for _, id := range ids {
			_, err := client.AccountGroup.Create().SetAccountID(row.ID).SetGroupID(id).Save(t.Context())
			require.NoError(t, err)
		}
		return row.ID
	}
	oauth := create("-oauth", service.PlatformOpenAI, service.AccountTypeOAuth, in)
	shared := create("-shared", service.PlatformOpenAI, service.AccountTypeOAuth, in, out)
	key := create("-key", service.PlatformOpenAI, service.AccountTypeAPIKey, in)
	other := create("-other", service.PlatformOpenAI, service.AccountTypeOAuth, out)
	ungrouped := create("-ungrouped", service.PlatformOpenAI, service.AccountTypeOAuth)
	gem := create("-gemini", service.PlatformGemini, service.AccountTypeOAuth, gemini)

	read := adminaccess.Rule{
		Permissions: []string{"accounts.read"}, Platforms: []string{service.PlatformOpenAI},
		GroupIDs: []int64{in}, AccountTypes: []string{service.AccountTypeOAuth},
	}
	keyRead := read
	keyRead.AccountTypes = []string{service.AccountTypeAPIKey}
	gemRead := read
	gemRead.GroupIDs = []int64{gemini}
	gemRead.Platforms = []string{service.PlatformGemini}
	all := adminaccess.Rule{
		Permissions: []string{"accounts.read"}, AllGroups: true,
		AccountTypes: []string{service.AccountTypeOAuth, service.AccountTypeAPIKey},
	}
	unbound := adminaccess.Rule{Permissions: []string{"accounts.read"}, IncludeUngrouped: true, AccountTypes: all.AccountTypes}
	for _, tc := range []struct {
		name    string
		rules   []adminaccess.Rule
		groupID int64
		want    []int64
	}{
		{"shared visible once", []adminaccess.Rule{read, read}, 0, []int64{oauth, shared}},
		{"shared cannot expose other group filter", []adminaccess.Rule{read}, out, nil},
		{"group and account type must match one rule", []adminaccess.Rule{keyRead, gemRead}, 0, []int64{key, gem}},
		{"all groups excludes ungrouped", []adminaccess.Rule{all}, 0, []int64{oauth, shared, key, other, gem}},
		{"ungrouped only", []adminaccess.Rule{unbound}, 0, []int64{ungrouped}},
		{"ungrouped filter cannot broaden scope", []adminaccess.Rule{all}, service.AccountListGroupUngrouped, nil},
		{"explicit union", []adminaccess.Rule{all, unbound}, 0, []int64{oauth, shared, key, other, ungrouped, gem}},
		{"missing type grant", []adminaccess.Rule{{Permissions: []string{"accounts.read"}, AllGroups: true}}, 0, nil},
		{"empty policy", nil, 0, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			policy := adminaccess.Policy{Rules: tc.rules}
			ctx := adminaccess.WithPrincipal(t.Context(), &adminaccess.Principal{Policy: policy})
			var ids []int64
			for page := 1; page <= len(tc.want)+1; page++ {
				rows, total, err := accounts.ScopedAdminList(ctx, pagination.PaginationParams{Page: page, PageSize: 1}, "", "", "", prefix, tc.groupID)
				require.NoError(t, err)
				require.EqualValues(t, len(tc.want), total)
				require.LessOrEqual(t, len(rows), 1)
				for _, row := range rows {
					require.Empty(t, row.Credentials, "identity is a separate permission")
					ids = append(ids, row.ID)
					if row.ID == shared && tc.groupID == 0 && len(tc.rules) > 0 && !tc.rules[0].AllGroups {
						resource := adminaccess.Account{ID: row.ID, Platform: row.Platform, Type: row.Type, GroupIDs: row.GroupIDs}
						require.True(t, policy.AllowsGroup("accounts.read", resource, in))
						require.False(t, policy.AllowsGroup("accounts.read", resource, out))
					}
				}
			}
			require.Equal(t, tc.want, ids)
		})
	}
	page := pagination.PaginationParams{Page: 1, PageSize: 1}
	_, _, err := accounts.ScopedAdminList(t.Context(), page, "", "", "", prefix, 0)
	require.Error(t, err)
	_, _, err = groups.ScopedAdminListGroupModels(t.Context(), page, false, "", "", prefix)
	require.Error(t, err)

	list := []string{"groups.list.read"}
	for _, tc := range []struct {
		name  string
		rules []adminaccess.Rule
		want  []int64
	}{
		{"group and platform intersection", []adminaccess.Rule{{Permissions: list, GroupIDs: []int64{in, gemini}, Platforms: []string{service.PlatformOpenAI}}}, []int64{in}},
		{"gemini groups", []adminaccess.Rule{{Permissions: list, AllGroups: true, Platforms: []string{service.PlatformGemini}}}, []int64{gemini}},
		{"all groups", []adminaccess.Rule{{Permissions: list, AllGroups: true}}, []int64{in, out, gemini}},
		{"ungrouped grants no group", []adminaccess.Rule{{Permissions: list, IncludeUngrouped: true}}, nil},
		{"account access grants no group list", []adminaccess.Rule{all}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := adminaccess.WithPrincipal(t.Context(), &adminaccess.Principal{Policy: adminaccess.Policy{Rules: tc.rules}})
			for _, unpaged := range []bool{false, true} {
				rows, total, err := groups.ScopedAdminListGroupModels(ctx, page, unpaged, "", service.StatusActive, prefix)
				require.NoError(t, err)
				require.EqualValues(t, len(tc.want), total)
				want := tc.want
				if !unpaged && len(want) > 1 {
					want = want[:1]
				}
				var ids []int64
				for _, row := range rows {
					ids = append(ids, row.ID)
				}
				require.Equal(t, want, ids)
			}
		})
	}
}
