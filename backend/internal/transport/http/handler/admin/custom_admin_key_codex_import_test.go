//go:build unit

package admin

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/DR-lin-eng/sub2api-no2api/internal/application/service"
	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/adminaccess"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

// scopedCodexRouteTestService 只实现受限导入链路；其余 AdminService 方法由内嵌 nil
// 接口承担，一旦受限请求落到完整处理器（CreateAccount/UpdateAccount）即 panic。
type scopedCodexRouteTestService struct {
	service.AdminService
	candidates []service.Account
	created    []*service.CreateAccountInput
	updated    []int64
}

func (s *scopedCodexRouteTestService) ScopedAdminCodexCandidates(context.Context, service.ScopedCodexIdentity) ([]service.Account, error) {
	return s.candidates, nil
}

func (s *scopedCodexRouteTestService) ScopedAdminCreateCodex(_ context.Context, input *service.CreateAccountInput) (*service.Account, error) {
	s.created = append(s.created, input)
	return &service.Account{ID: 555, GroupIDs: input.GroupIDs}, nil
}

func (s *scopedCodexRouteTestService) ScopedAdminUpdateCodex(_ context.Context, id int64, _ *service.UpdateAccountInput, prepare func(*service.Account, *service.UpdateAccountInput) error) (*service.Account, error) {
	s.updated = append(s.updated, id)
	current := &service.Account{ID: id, Credentials: map[string]any{"access_token": "old-access", "refresh_token": "rt-0"}}
	safe := &service.UpdateAccountInput{}
	if err := prepare(current, safe); err != nil {
		return nil, err
	}
	return &service.Account{ID: id}, nil
}

func newScopedCodexRoute(api service.AdminService, policy adminaccess.Policy) *gin.Engine {
	gin.SetMode(gin.TestMode)
	h := &AccountHandler{adminService: api}
	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Request = c.Request.WithContext(adminaccess.WithPrincipal(c.Request.Context(), &adminaccess.Principal{KeyID: "k1", Policy: policy}))
	})
	r.POST("/api/v1/admin/accounts/import/codex-session", h.ScopedAdminKeyAccounts)
	return r
}

func scopedCodexRoutePolicy() adminaccess.Policy {
	return adminaccess.Policy{Rules: []adminaccess.Rule{{
		Permissions: []string{"accounts.create", "accounts.credentials", "accounts.schedule"},
		GroupIDs:    []int64{1}, AccountTypes: []string{service.AccountTypeOAuth}, Platforms: []string{service.PlatformOpenAI},
	}}}
}

func postScopedCodexImport(t *testing.T, r *gin.Engine, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/accounts/import/codex-session", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

const scopedCodexSessionBody = `{"content":"{\"tokens\":{\"access_token\":\"old-access\",\"refresh_token\":\"rt-1\"}}","group_ids":[1]}`

// 受限密钥必须走独立导入器；落到完整处理器意味着可以往任意分组写账号。
func TestScopedCodexImportUsesScopedServiceNotFullHandler(t *testing.T) {
	svc := &scopedCodexRouteTestService{}
	r := newScopedCodexRoute(svc, scopedCodexRoutePolicy())

	w := postScopedCodexImport(t, r, strings.Replace(scopedCodexSessionBody, `"group_ids":[1]`, `"group_ids":[1],"update_existing":false`, 1))
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	require.Len(t, svc.created, 1, "必须调用受限创建")
	require.Equal(t, []int64{1}, svc.created[0].GroupIDs)
	require.Contains(t, w.Body.String(), `"action":"created"`)
	require.Contains(t, w.Body.String(), `"account_id":555`)
}

// 命中已有账号时只回操作结果，不得回显候选账号的任何凭证或名称。
func TestScopedCodexImportUpdateDoesNotLeakCandidates(t *testing.T) {
	svc := &scopedCodexRouteTestService{candidates: []service.Account{{
		ID: 7, Name: "不可泄露的候选账号",
		Credentials: map[string]any{"access_token": "old-access", "refresh_token": "rt-0", "email": "leak@example.com"},
	}}}
	r := newScopedCodexRoute(svc, scopedCodexRoutePolicy())

	w := postScopedCodexImport(t, r, scopedCodexSessionBody)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	require.Equal(t, []int64{7}, svc.updated)
	require.Contains(t, w.Body.String(), `"action":"updated"`)
	require.NotContains(t, w.Body.String(), "不可泄露")
	require.NotContains(t, w.Body.String(), "leak@example.com")
	require.NotContains(t, w.Body.String(), "rt-0")
}

// 分组必须显式给出，也不能靠 confirm_mixed_channel_risk 跳过风险检查。
func TestScopedCodexImportRejectsMissingGroupsAndSkippedChecks(t *testing.T) {
	svc := &scopedCodexRouteTestService{}
	r := newScopedCodexRoute(svc, scopedCodexRoutePolicy())

	for _, body := range []string{
		`{"content":""}`,  // 缺少 group_ids
		`{"content":"","group_ids":[1]}`,
		`{"content":"","group_ids":[1],"confirm_mixed_channel_risk":true}`,
		`{"content":"","group_ids":[1],"credential_extras":{"unknown":"x"}}`,
		`{"content":"","group_ids":[1],"extra":{"quota_used":1}}`,
		`{"content":"","group_ids":[1],"proxy_mode":"bogus"}`,
		`{"content":"","group_ids":[1],"concurrency":-1}`,
	} {
		w := postScopedCodexImport(t, r, body)
		require.Equal(t, http.StatusBadRequest, w.Code, body+": "+w.Body.String())
	}
	require.Empty(t, svc.created)
	require.Empty(t, svc.updated)
}
