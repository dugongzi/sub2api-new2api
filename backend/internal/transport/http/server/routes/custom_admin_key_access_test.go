//go:build unit

package routes

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/DR-lin-eng/sub2api-no2api/internal/application/service"
	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/pagination"
)

type scopedRouteKeys struct {
	service.ScopedAdminKeyRepository
	item *service.ScopedAdminKey
}

func (r *scopedRouteKeys) InsertScopedAdminKey(_ context.Context, item *service.ScopedAdminKey) error {
	r.item = item
	return nil
}
func (r *scopedRouteKeys) GetScopedAdminKey(context.Context, string) (*service.ScopedAdminKey, error) {
	return r.item, nil
}
func (r *scopedRouteKeys) TouchScopedAdminKey(context.Context, string, string, time.Time, string, time.Time) error {
	return nil
}

type scopedRouteUsers struct{ service.UserRepository }

type scopedRouteModelSettings struct{ service.SettingRepository }

func (*scopedRouteModelSettings) Get(context.Context, string) (*service.Setting, error) {
	return nil, service.ErrSettingNotFound
}

func (*scopedRouteUsers) GetByID(context.Context, int64) (*service.User, error) {
	return &service.User{ID: 9, Role: service.RoleAdmin, Status: service.StatusActive}, nil
}
func (*scopedRouteUsers) GetUserAvatar(context.Context, int64) (*service.UserAvatar, error) {
	return nil, nil
}

type scopedRouteAccounts struct {
	service.AdminService
	t *testing.T
}

func (*scopedRouteAccounts) GetAccount(_ context.Context, id int64) (*service.Account, error) {
	a := &service.Account{ID: id, Type: "oauth", Platform: "openai", GroupIDs: []int64{1, 2}, Credentials: map[string]any{"access_token": "绝不返回的凭证", "model_mapping": map[string]any{"custom-model": "upstream-model"}}, Extra: map[string]any{"secret": "绝不返回的扩展"}}
	if id == 2 {
		a.Type = "apikey"
	}
	if id == 3 {
		a.GroupIDs = []int64{2}
	}
	if id == 4 {
		a.Platform = "anthropic"
	}
	if id == 5 {
		a.Credentials["auth_mode"] = service.OpenAIAuthModePersonalAccessToken
	}
	if id == 6 {
		a.Credentials["auth_mode"] = service.OpenAIAuthModeAgentIdentity
		a.Credentials["agent_private_key"] = "绝不返回的代理身份私钥"
	}
	return a, nil
}
func (s *scopedRouteAccounts) ScopedAdminList(context.Context, pagination.PaginationParams, string, string, string, string, int64) ([]service.Account, int64, error) {
	s.t.Fatal("本测试中列表必须在权限准入阶段被拒绝")
	return nil, 0, nil
}
func (s *scopedRouteAccounts) ScopedAdminWrite(context.Context, int64, string, map[string]json.RawMessage, func(context.Context, *service.Account) (*service.Account, error)) (*service.Account, error) {
	s.t.Fatal("未授予写权限，不应进入写服务")
	return nil, nil
}
