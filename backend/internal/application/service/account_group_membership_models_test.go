package service

import (
	"context"
	"testing"
	"time"

	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/ctxkey"
	gocache "github.com/patrickmn/go-cache"
	"github.com/stretchr/testify/require"
)

func TestMembershipAllowsModelNarrowsOnlyTheListedGroup(t *testing.T) {
	narrowed, open := int64(1), int64(2)
	account := &Account{ID: 9, AccountGroups: []AccountGroup{
		{GroupID: narrowed, Models: []string{"gpt-5", "claude-sonnet-*"}},
		{GroupID: open},
	}}
	require.True(t, account.MembershipAllowsModel(&narrowed, "gpt-5"))
	require.True(t, account.MembershipAllowsModel(&narrowed, "CLAUDE-SONNET-4-5"), "wildcards match case-insensitively")
	require.False(t, account.MembershipAllowsModel(&narrowed, "gpt-4.1"))
	require.True(t, account.MembershipAllowsModel(&open, "gpt-4.1"), "an empty membership list inherits the account")
	require.True(t, account.MembershipAllowsModel(nil, "gpt-4.1"))
	require.True(t, account.MembershipAllowsModel(&narrowed, ""), "requests without a model are not narrowed")
}

func TestNormalizeMembershipModels(t *testing.T) {
	models, ok := NormalizeMembershipModels([]string{" gpt-5 ", "", "gpt-5", "o3"})
	require.True(t, ok)
	require.Equal(t, []string{"gpt-5", "o3"}, models)
	tooMany := make([]string, canvasMaxMembershipModels+1)
	for i := range tooMany {
		tooMany[i] = string(rune('a'+i%26)) + string(rune('0'+i/26%10)) + string(rune('A'+i/260))
	}
	_, ok = NormalizeMembershipModels(tooMany)
	require.False(t, ok)
}

func TestNormalizeMembershipModelsFoldsCaseAndTreatsStarAsInherit(t *testing.T) {
	models, ok := NormalizeMembershipModels([]string{"GPT-4o", "gpt-4o", "o3"})
	require.True(t, ok)
	require.Equal(t, []string{"GPT-4o", "o3"}, models)
	models, ok = NormalizeMembershipModels([]string{"gpt-5", "**"})
	require.True(t, ok)
	require.Empty(t, models, "a lone * pattern allows everything, which is the same as inheriting")
}

func TestDuplicateAccountGroupsKeepsMembershipModels(t *testing.T) {
	groups, ids := duplicateAccountGroups(&Account{AccountGroups: []AccountGroup{{GroupID: 3, Priority: 2, Models: []string{"claude-sonnet-*"}}}})
	require.Equal(t, []int64{3}, ids)
	require.Equal(t, []string{"claude-sonnet-*"}, groups[0].Models)
}

func TestQualityMembershipModelsSurviveTheExtraRoundTrip(t *testing.T) {
	snapshot := qualityMembershipModelsSnapshot(&Account{AccountGroups: []AccountGroup{{GroupID: 4, Models: []string{"gpt-5"}}, {GroupID: 5}}})
	require.Equal(t, map[string][]string{"4": {"gpt-5"}}, snapshot)
	require.Equal(t, map[int64][]string{4: {"gpt-5"}}, parseQualityMembershipModels(snapshot))
	// Read back from the JSON extra column the values arrive as []any.
	require.Equal(t, map[int64][]string{4: {"gpt-5"}}, parseQualityMembershipModels(map[string]any{"4": []any{"gpt-5"}, "bad": []any{"x"}}))
	require.Nil(t, qualityMembershipModelsSnapshot(&Account{AccountGroups: []AccountGroup{{GroupID: 5}}}))
}

func TestGetAvailableModelsListsConcreteMembershipEntriesBehindWildcardMappings(t *testing.T) {
	groupID := int64(94)
	repo := &modelsListAccountRepoStub{
		byGroup: map[int64][]Account{groupID: {
			{ID: 941, Platform: PlatformAnthropic, Type: AccountTypeAPIKey, Credentials: map[string]any{
				"model_mapping": map[string]any{"claude-*": "claude-sonnet-4-5"},
			}, AccountGroups: []AccountGroup{{GroupID: groupID, Models: []string{"claude-sonnet-4-5", "claude-haiku-*"}}}},
		}},
	}
	svc := &GatewayService{accountRepo: repo, modelsListCache: gocache.New(time.Minute, time.Minute), modelsListCacheTTL: time.Minute}
	require.Equal(t, []string{"claude-sonnet-4-5"}, svc.GetAvailableModels(context.Background(), &groupID, PlatformAnthropic))
}

func TestFilterCodexModelsBodyByMembership(t *testing.T) {
	group := &Group{ID: 8}
	account := &Account{AccountGroups: []AccountGroup{{GroupID: 8, Models: []string{"gpt-5.1"}}}}
	body := []byte(`{"models":[{"slug":"gpt-5.1"},{"slug":"gpt-5.4"}]}`)
	filtered, err := FilterCodexModelsBodyByMembership(body, account, group)
	require.NoError(t, err)
	require.JSONEq(t, `{"models":[{"slug":"gpt-5.1"}]}`, string(filtered))
	same, err := FilterCodexModelsBodyByMembership(body, account, &Group{ID: 9})
	require.NoError(t, err)
	require.Equal(t, body, same)
}

func TestCanvasValidateMembershipModelsOperation(t *testing.T) {
	versions := map[int64]string{1: "v1"}
	valid := CanvasChanges{Versions: versions, Operations: []CanvasOperation{{Type: "models", GroupID: 1, AccountID: 2, Models: []string{"gpt-5"}}}}
	require.NoError(t, valid.Validate())
	clear := CanvasChanges{Versions: versions, Operations: []CanvasOperation{{Type: "models", GroupID: 1, AccountID: 2, Models: []string{}}}}
	require.NoError(t, clear.Validate(), "an empty list clears the narrowing")
	for name, op := range map[string]CanvasOperation{
		"no account":       {Type: "models", GroupID: 1, Models: []string{"gpt-5"}},
		"with account ids": {Type: "models", GroupID: 1, AccountID: 2, AccountIDs: []int64{2}},
		"add with models":  {Type: "add", GroupID: 1, AccountID: 2, Models: []string{"gpt-5"}},
		"reorder models":   {Type: "reorder", GroupID: 1, AccountIDs: []int64{2}, Models: []string{"gpt-5"}},
	} {
		require.ErrorIs(t, CanvasChanges{Versions: versions, Operations: []CanvasOperation{op}}.Validate(), ErrCanvasInvalid, name)
	}
}

func TestMembershipModelsGateSchedulingPredicates(t *testing.T) {
	groupID := int64(7)
	group := &Group{ID: groupID, Platform: PlatformOpenAI, Status: StatusActive}
	ctx := context.WithValue(context.Background(), ctxkey.Group, group)
	account := &Account{ID: 1, Platform: PlatformOpenAI, Type: AccountTypeAPIKey, Status: StatusActive, Schedulable: true,
		AccountGroups: []AccountGroup{{GroupID: groupID, Models: []string{"gpt-5*"}}}}
	require.True(t, membershipAllowsModelInContext(ctx, account, "gpt-5.5"))
	require.False(t, membershipAllowsModelInContext(ctx, account, "gpt-4.1"))
	require.True(t, membershipAllowsModelInContext(context.Background(), account, "gpt-4.1"), "no scheduling group, no narrowing")

	gateway := &GatewayService{}
	require.True(t, gateway.isModelSupportedByAccountWithContext(ctx, account, "gpt-5.5"))
	require.False(t, gateway.isModelSupportedByAccountWithContext(ctx, account, "gpt-4.1"))

	scheduler := &defaultOpenAIAccountScheduler{}
	ok, reason := scheduler.isAccountRequestCompatibleReason(context.Background(), account, OpenAIAccountScheduleRequest{GroupID: &groupID, RequestedModel: "gpt-4.1"})
	require.False(t, ok)
	require.Equal(t, "membership_model_not_allowed", reason)
	ok, _ = scheduler.isAccountRequestCompatibleReason(context.Background(), account, OpenAIAccountScheduleRequest{GroupID: &groupID, RequestedModel: "gpt-5.5"})
	require.True(t, ok)
}

func TestGetAvailableModelsNarrowsByMembershipModels(t *testing.T) {
	groupID := int64(93)
	repo := &modelsListAccountRepoStub{
		byGroup: map[int64][]Account{groupID: {
			{ID: 931, Platform: PlatformOpenAI, Type: AccountTypeAPIKey, Credentials: map[string]any{
				"model_mapping": map[string]any{"gpt-5.5": "gpt-5.5", "gpt-4.1": "gpt-4.1"},
			}, AccountGroups: []AccountGroup{{GroupID: groupID, Models: []string{"gpt-5*"}}}},
			{ID: 932, Platform: PlatformOpenAI, Type: AccountTypeAPIKey,
				AccountGroups: []AccountGroup{{GroupID: groupID, Models: []string{"o3", "o4-*"}}}},
		}},
	}
	svc := &GatewayService{
		accountRepo:        repo,
		modelsListCache:    gocache.New(time.Minute, time.Minute),
		modelsListCacheTTL: time.Minute,
	}
	require.Equal(t, []string{"gpt-5.5", "o3"}, svc.GetAvailableModels(context.Background(), &groupID, PlatformOpenAI))
}

func TestFilterModelsBodyByMembership(t *testing.T) {
	body := []byte(`{"object":"list","data":[{"id":"gpt-5.5"},{"id":"gpt-4.1"}]}`)
	same, err := filterModelsBodyByMembership(body, GroupModelAllowlist{}, false)
	require.NoError(t, err)
	require.Equal(t, body, same)
	filtered, err := filterModelsBodyByMembership(body, GroupModelAllowlist{Enabled: true, Models: []string{"gpt-5*"}}, false)
	require.NoError(t, err)
	require.JSONEq(t, `{"object":"list","data":[{"id":"gpt-5.5"}]}`, string(filtered))
}
