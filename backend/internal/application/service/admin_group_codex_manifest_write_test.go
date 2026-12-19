//go:build unit

package service_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/DR-lin-eng/sub2api-no2api/internal/application/service"
	infraerrors "github.com/DR-lin-eng/sub2api-no2api/internal/shared/errors"
	"github.com/stretchr/testify/require"
)

type manifestWriteGroups struct {
	service.AdminGroupRepository
	stored           service.Group
	creates, updates int
}

func (r *manifestWriteGroups) GetByID(_ context.Context, id int64) (*service.Group, error) {
	if id != r.stored.ID {
		return nil, service.ErrGroupNotFound
	}
	snapshot := r.stored
	return &snapshot, nil
}
func (r *manifestWriteGroups) Create(_ context.Context, group *service.Group) error {
	r.creates++
	r.stored = *group
	return nil
}
func (r *manifestWriteGroups) Update(_ context.Context, group *service.Group) error {
	r.updates++
	r.stored = *group
	return nil
}

type manifestWriteAccounts struct {
	service.AdminAccountRepository
	members    []service.Account
	groupsRead []int64
}

func (r *manifestWriteAccounts) ListByGroup(_ context.Context, id int64) ([]service.Account, error) {
	r.groupsRead = append(r.groupsRead, id)
	return r.members, nil
}

func manifestWriteAdmin(groups *manifestWriteGroups, accounts *manifestWriteAccounts) service.AdminService {
	return service.NewAdminService(nil, groups, accounts, nil, nil, nil, nil, nil, nil, nil, nil, nil,
		nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil)
}

func TestGroupCodexManifestCreate(t *testing.T) {
	type config = service.GroupCodexModelsManifestConfig
	for _, tc := range []struct {
		name, platform string
		input, want    config
		reject         bool
	}{
		{name: "OpenAI cannot enable before membership exists", platform: service.PlatformOpenAI, input: config{Enabled: true, AccountIDs: []int64{8}}, reject: true},
		{name: "disabled keeps normalized selection", platform: service.PlatformOpenAI, input: config{FallbackToScheduler: true, AccountIDs: []int64{8, 0, 3, 8, -2}}, want: config{FallbackToScheduler: true, AccountIDs: []int64{8, 3}}},
		{name: "omitted defaults to disabled", platform: service.PlatformOpenAI},
		{name: "non OpenAI clears entire configuration", platform: service.PlatformAnthropic, input: config{Enabled: true, FallbackToScheduler: true, AccountIDs: []int64{8}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			groups, accounts := &manifestWriteGroups{}, &manifestWriteAccounts{}
			got, err := manifestWriteAdmin(groups, accounts).CreateGroup(t.Context(), &service.CreateGroupInput{Name: "manifest", Platform: tc.platform, RateMultiplier: 1, CodexModelsManifestConfig: tc.input})
			require.Empty(t, accounts.groupsRead)
			if tc.reject {
				require.Equal(t, http.StatusBadRequest, infraerrors.Code(err))
				require.Equal(t, "INVALID_CODEX_MODELS_MANIFEST_CONFIG", infraerrors.Reason(err))
				require.Nil(t, got)
				require.Zero(t, groups.creates)
				return
			}
			require.NoError(t, err)
			require.Equal(t, 1, groups.creates)
			require.Equal(t, tc.want, groups.stored.CodexModelsManifestConfig)
			require.Equal(t, tc.want, got.CodexModelsManifestConfig)
		})
	}
}

func TestGroupCodexManifestUpdate(t *testing.T) {
	type config = service.GroupCodexModelsManifestConfig
	prior := config{Enabled: true, FallbackToScheduler: true, AccountIDs: []int64{8, 3}}
	pinned := func(ids ...int64) *config { return &config{Enabled: true, AccountIDs: ids} }
	const groupID int64 = 42
	for _, tc := range []struct {
		name           string
		platform       string
		input          *config
		want           config
		lookup, reject bool
	}{
		{name: "enable with ordered unique members", input: pinned(3, -9, 8, 3, 0), want: config{Enabled: true, AccountIDs: []int64{3, 8}}, lookup: true},
		{name: "accept exactly ten members", input: pinned(10, 9, 8, 7, 6, 5, 4, 3, 2, 1), want: config{Enabled: true, AccountIDs: []int64{10, 9, 8, 7, 6, 5, 4, 3, 2, 1}}, lookup: true},
		{name: "disable and retain selection", input: &config{AccountIDs: []int64{8, 3, 8}}, want: config{AccountIDs: []int64{8, 3}}},
		{name: "explicit empty config clears selection", input: &config{}},
		{name: "omit preserves current config", want: prior},
		{name: "switch platform with config omitted", platform: service.PlatformGemini},
		{name: "non OpenAI discards explicit config", platform: service.PlatformGemini, input: &prior},
		{name: "empty after normalization", input: pinned(0, -1), reject: true},
		{name: "eleven distinct accounts", input: pinned(1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11), reject: true},
		{name: "includes a nonmember", input: pinned(8, 99), lookup: true, reject: true},
		{name: "includes an inactive member", input: pinned(8, 12), lookup: true, reject: true},
		{name: "includes a different platform member", input: pinned(8, 13), lookup: true, reject: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			groups := &manifestWriteGroups{stored: service.Group{ID: groupID, Platform: service.PlatformOpenAI, RateMultiplier: 1, CodexModelsManifestConfig: prior}}
			accounts := &manifestWriteAccounts{}
			for id := int64(1); id <= 11; id++ {
				accounts.members = append(accounts.members, service.Account{ID: id, Status: service.StatusActive, Platform: service.PlatformOpenAI})
			}
			accounts.members = append(accounts.members, service.Account{ID: 12, Status: "inactive", Platform: service.PlatformOpenAI}, service.Account{ID: 13, Status: service.StatusActive, Platform: service.PlatformGemini})
			got, err := manifestWriteAdmin(groups, accounts).UpdateGroup(t.Context(), groupID, &service.UpdateGroupInput{Name: "renamed", Platform: tc.platform, CodexModelsManifestConfig: tc.input})
			if tc.lookup {
				require.Equal(t, []int64{groupID}, accounts.groupsRead)
			} else {
				require.Empty(t, accounts.groupsRead)
			}
			if tc.reject {
				require.Equal(t, http.StatusBadRequest, infraerrors.Code(err))
				require.Equal(t, "INVALID_CODEX_MODELS_MANIFEST_CONFIG", infraerrors.Reason(err))
				require.Nil(t, got)
				require.Zero(t, groups.updates)
				require.Equal(t, prior, groups.stored.CodexModelsManifestConfig)
				return
			}
			require.NoError(t, err)
			require.Equal(t, 1, groups.updates)
			require.Equal(t, tc.want, groups.stored.CodexModelsManifestConfig)
			require.Equal(t, tc.want, got.CodexModelsManifestConfig)
		})
	}
}
