package service

import (
	"context"
	"testing"

	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/adminaccess"
	infraerrors "github.com/DR-lin-eng/sub2api-no2api/internal/shared/errors"
	"github.com/stretchr/testify/require"
)

type adminAccountPlacementGroupRepo struct {
	GroupRepository
	groups []Group
}

func (r adminAccountPlacementGroupRepo) ListActiveByPlatform(ctx context.Context, platform string) ([]Group, error) {
	var visible []Group
	for _, group := range r.groups {
		if group.Platform == platform {
			visible = append(visible, group)
		}
	}
	return visible, nil
}

type adminAccountPlacementRepo struct {
	AccountRepository
	created bool
	groups  []int64
}

func (r *adminAccountPlacementRepo) Create(_ context.Context, account *Account) error {
	r.created = true
	account.ID = 1
	return nil
}

func (r *adminAccountPlacementRepo) BindGroups(_ context.Context, _ int64, groupIDs []int64) error {
	r.groups = groupIDs
	return nil
}

func TestCreateAccountAuthorizesEffectiveGroups(t *testing.T) {
	const defaultGroupID = 7
	ungrouped := &adminaccess.Policy{Rules: []adminaccess.Rule{{IncludeUngrouped: true}}}
	separateRules := &adminaccess.Policy{Rules: []adminaccess.Rule{
		{IncludeUngrouped: true, AccountTypes: []string{AccountTypeAPIKey}},
		{GroupIDs: []int64{defaultGroupID}, AccountTypes: []string{AccountTypeOAuth}},
	}}
	for _, tt := range []struct {
		name   string
		policy *adminaccess.Policy
		groups []int64
		skip   bool
		deny   bool
		want   []int64
	}{
		{name: "default group visible only for another account type", policy: separateRules, deny: true},
		{name: "explicit placement outside the scope", policy: ungrouped, groups: []int64{defaultGroupID}, deny: true},
		{name: "unauthorized implicit default", policy: ungrouped, deny: true},
		{name: "ungrouped placement with auto bind disabled", policy: separateRules, skip: true},
		{name: "authorized explicit group", policy: &adminaccess.Policy{Rules: []adminaccess.Rule{{GroupIDs: []int64{8}}}}, groups: []int64{8}, want: []int64{8}},
		{name: "one rule covers the implicit default", policy: &adminaccess.Policy{Rules: []adminaccess.Rule{{IncludeUngrouped: true, GroupIDs: []int64{defaultGroupID}}}}, want: []int64{defaultGroupID}},
		{name: "cannot combine separate rules", policy: &adminaccess.Policy{Rules: []adminaccess.Rule{{GroupIDs: []int64{7}}, {GroupIDs: []int64{8}}}}, groups: []int64{7, 8}, deny: true},
		{name: "all groups excludes invalid ID", policy: &adminaccess.Policy{Rules: []adminaccess.Rule{{AllGroups: true}}}, groups: []int64{7, 0}, deny: true},
		{name: "one rule covers both groups", policy: &adminaccess.Policy{Rules: []adminaccess.Rule{{GroupIDs: []int64{7, 8}}}}, groups: []int64{7, 8}, want: []int64{7, 8}},
		{name: "full access", policy: &adminaccess.Policy{FullAccess: true}, want: []int64{defaultGroupID}},
		{name: "unrestricted default", want: []int64{defaultGroupID}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			repo := &adminAccountPlacementRepo{}
			svc := &adminServiceImpl{
				accountRepo: repo,
				groupRepo:   adminAccountPlacementGroupRepo{groups: []Group{{ID: defaultGroupID, Name: "openai-default", Platform: PlatformOpenAI}}},
			}
			ctx := context.Background()
			if tt.policy != nil {
				for i := range tt.policy.Rules {
					r := &tt.policy.Rules[i]
					r.Permissions = []string{"accounts.create"}
					if len(r.AccountTypes) == 0 {
						r.AccountTypes = []string{AccountTypeAPIKey}
					}
				}
				ctx = adminaccess.WithPrincipal(ctx, &adminaccess.Principal{Policy: *tt.policy})
			}
			_, err := svc.CreateAccount(ctx, &CreateAccountInput{
				Name: "account", Platform: PlatformOpenAI, Type: AccountTypeAPIKey,
				Credentials: map[string]any{"api_key": "fixture"}, GroupIDs: tt.groups,
				SkipDefaultGroupBind: tt.skip, SkipMixedChannelCheck: true,
			})
			if tt.deny {
				require.Equal(t, "SCOPED_ACCOUNT_FORBIDDEN", infraerrors.Reason(err))
				require.False(t, repo.created)
				return
			}
			require.NoError(t, err)
			require.True(t, repo.created)
			require.Equal(t, tt.want, repo.groups)
		})
	}
}
