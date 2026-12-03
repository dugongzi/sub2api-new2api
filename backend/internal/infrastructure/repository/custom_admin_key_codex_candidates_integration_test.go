//go:build integration

package repository

import (
	"testing"

	"github.com/DR-lin-eng/sub2api-no2api/internal/application/service"
	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/adminaccess"
	"github.com/stretchr/testify/require"
)

// 受限导入候选必须同时受分组、账户类型和平台约束，且只回身份字段。
func TestScopedAdminCodexCandidatesRespectGroupTypeAndPlatformScope(t *testing.T) {
	tx := testEntTx(t)
	client := tx.Client()
	repo := newAccountRepositoryWithSQL(client, tx, nil)
	prefix := scopedGroupModelsTestPrefix()

	inGroup, err := client.Group.Create().SetName(prefix + "-in").SetPlatform(service.PlatformOpenAI).SetStatus(service.StatusActive).Save(t.Context())
	require.NoError(t, err)
	otherGroup, err := client.Group.Create().SetName(prefix + "-out").SetPlatform(service.PlatformOpenAI).SetStatus(service.StatusActive).Save(t.Context())
	require.NoError(t, err)

	credentials := func(token string) map[string]any {
		return map[string]any{
			"access_token": token, "refresh_token": "rt-" + token,
			"chatgpt_account_id": "acct-" + token, "chatgpt_user_id": "user-" + token,
			"email": token + "@example.com",
		}
	}
	createAccount := func(name, platform, kind string, creds map[string]any, groups ...int64) {
		a, err := client.Account.Create().SetName(name).SetPlatform(platform).SetType(kind).
			SetStatus(service.StatusActive).SetCredentials(creds).Save(t.Context())
		require.NoError(t, err)
		for _, g := range groups {
			_, err := client.AccountGroup.Create().SetAccountID(a.ID).SetGroupID(g).Save(t.Context())
			require.NoError(t, err)
		}
	}

	createAccount(prefix+"-target", service.PlatformOpenAI, service.AccountTypeOAuth, credentials("shared"), inGroup.ID)
	createAccount(prefix+"-other-group", service.PlatformOpenAI, service.AccountTypeOAuth, credentials("shared"), otherGroup.ID)
	createAccount(prefix+"-apikey", service.PlatformOpenAI, service.AccountTypeAPIKey, credentials("shared"), inGroup.ID)
	createAccount(prefix+"-other-platform", service.PlatformAnthropic, service.AccountTypeOAuth, credentials("shared"), inGroup.ID)

	ctx := adminaccess.WithPrincipal(t.Context(), &adminaccess.Principal{Policy: adminaccess.Policy{
		Rules: []adminaccess.Rule{{
			Permissions: []string{"accounts.credentials"}, GroupIDs: []int64{inGroup.ID},
			AccountTypes: []string{service.AccountTypeOAuth}, Platforms: []string{service.PlatformOpenAI},
		}},
	}})

	candidates, err := repo.ScopedAdminCodexCandidates(ctx, service.ScopedCodexIdentity{AccessToken: "shared"})
	require.NoError(t, err)
	require.Len(t, candidates, 1, "只有授权分组内的 openai oauth 账户可命中")
	require.Equal(t, "acct-shared", candidates[0].Credentials["chatgpt_account_id"])
	require.Equal(t, "user-shared", candidates[0].Credentials["chatgpt_user_id"])
	require.NotContains(t, candidates[0].Credentials, "refresh_token", "候选不得回传刷新令牌")

	// 无 accounts.credentials 规则时直接返回空集，不回落全表。
	empty, err := repo.ScopedAdminCodexCandidates(
		adminaccess.WithPrincipal(t.Context(), &adminaccess.Principal{Policy: adminaccess.Policy{}}),
		service.ScopedCodexIdentity{AccessToken: "shared"},
	)
	require.NoError(t, err)
	require.Empty(t, empty)

	// 不在授权分组内的令牌不命中。
	miss, err := repo.ScopedAdminCodexCandidates(ctx, service.ScopedCodexIdentity{AccessToken: "no-such-token"})
	require.NoError(t, err)
	require.Empty(t, miss)
}
