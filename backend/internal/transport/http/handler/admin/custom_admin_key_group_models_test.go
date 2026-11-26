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
	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/pagination"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

// scopedGroupModelsTestService 只实现受限分组模型链路需要的方法；
// 其它 AdminService 方法由内嵌 nil 接口承担，被调用即 panic（即视为越权）。
type scopedGroupModelsTestService struct {
	service.AdminService
	writes []int64
}

func (*scopedGroupModelsTestService) GetGroup(_ context.Context, id int64) (*service.Group, error) {
	if id == 99 {
		return nil, service.ErrGroupNotFound
	}
	platform := service.PlatformOpenAI
	if id == 4 {
		platform = service.PlatformAnthropic
	}
	return &service.Group{
		ID: id, Name: "模型分组", Platform: platform,
		RateMultiplier: 9, Description: "不可泄露的分组备注",
		ModelAllowlist: service.GroupModelAllowlist{Enabled: true, Models: []string{"gpt-test"}},
	}, nil
}

func (*scopedGroupModelsTestService) GetGroupModelsListCandidates(context.Context, int64, string) ([]string, error) {
	return []string{"gpt-test", "gpt-default"}, nil
}

func (s *scopedGroupModelsTestService) ScopedAdminListGroupModels(ctx context.Context, _ pagination.PaginationParams, _ bool, _, _, _ string) ([]service.Group, int64, error) {
	g, err := s.GetGroup(ctx, 2)
	if err != nil {
		return nil, 0, err
	}
	return []service.Group{*g}, 1, nil
}

func (s *scopedGroupModelsTestService) ScopedAdminUpdateGroupModels(ctx context.Context, id int64, cfg service.GroupModelAllowlist) (*service.Group, error) {
	s.writes = append(s.writes, id)
	g, err := s.GetGroup(ctx, id)
	if err == nil {
		g.ModelAllowlist = cfg
	}
	return g, err
}

func newScopedGroupModelsRouter(policy adminaccess.Policy, h *GroupHandler) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Request = c.Request.WithContext(adminaccess.WithPrincipal(c.Request.Context(), &adminaccess.Principal{Policy: policy}))
	})
	r.Use(h.ScopedAdminKeyGroupModels)
	r.GET("/api/v1/admin/groups", h.List)
	r.GET("/api/v1/admin/groups/all", h.GetAll)
	r.GET("/api/v1/admin/groups/:id", h.GetByID)
	r.GET("/api/v1/admin/groups/:id/model-allowlist-candidates", h.GetGroupModelAllowlistCandidates)
	r.PUT("/api/v1/admin/groups/:id", h.Update)
	return r
}

// 受限密钥只有 list.read 时不得看到模型白名单、描述、倍率等敏感字段。
func TestScopedAdminGroupModelsHidesSensitiveFieldsFromListOnlyPermission(t *testing.T) {
	svc := &scopedGroupModelsTestService{}
	h := NewGroupHandler(svc, nil, nil)
	r := newScopedGroupModelsRouter(adminaccess.Policy{Rules: []adminaccess.Rule{{
		Permissions: []string{"groups.list.read"}, GroupIDs: []int64{2}, Platforms: []string{service.PlatformOpenAI},
	}}}, h)

	for _, path := range []string{"/api/v1/admin/groups", "/api/v1/admin/groups/all", "/api/v1/admin/groups/2"} {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
		require.Equal(t, http.StatusOK, w.Code, path+": "+w.Body.String())
		require.NotContains(t, w.Body.String(), "不可泄露", path)
		require.NotContains(t, w.Body.String(), "model_allowlist", path)
		require.NotContains(t, w.Body.String(), "models_list_config", path)
		require.NotContains(t, w.Body.String(), "rate_multiplier", path)
	}
}

// models.read 才附加白名单；未授权分组一律 404 而非 403，避免探测存在性。
func TestScopedAdminGroupModelsGatesWhitelistByModelsRead(t *testing.T) {
	svc := &scopedGroupModelsTestService{}
	h := NewGroupHandler(svc, nil, nil)
	r := newScopedGroupModelsRouter(adminaccess.Policy{Rules: []adminaccess.Rule{{
		Permissions: []string{"groups.list.read", "groups.models.read"}, GroupIDs: []int64{2}, Platforms: []string{service.PlatformOpenAI},
	}}}, h)

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/admin/groups/2", nil))
	require.Equal(t, http.StatusOK, w.Code)
	require.Contains(t, w.Body.String(), "gpt-test")
	require.NotContains(t, w.Body.String(), "不可泄露")

	// 平台不匹配的同 ID 分组也不得读取。
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/admin/groups/4", nil))
	require.Equal(t, http.StatusNotFound, w.Code)

	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/admin/groups/3", nil))
	require.Equal(t, http.StatusNotFound, w.Code)

	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/admin/groups/99", nil))
	require.Equal(t, http.StatusNotFound, w.Code)
}

// 候选模型：分组 ID 必须属于授权范围且平台一致；ID 0 需要独立的默认模型读取权限。
func TestScopedAdminGroupModelsCandidatesRequireMatchingScope(t *testing.T) {
	svc := &scopedGroupModelsTestService{}
	h := NewGroupHandler(svc, nil, nil)
	r := newScopedGroupModelsRouter(adminaccess.Policy{Rules: []adminaccess.Rule{{
		Permissions: []string{"groups.list.read", "groups.models.read"}, GroupIDs: []int64{2, 4}, Platforms: []string{service.PlatformOpenAI},
	}}}, h)

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/admin/groups/2/model-allowlist-candidates", nil))
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	require.Contains(t, w.Body.String(), "gpt-test")

	// 平台与分组不一致。
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/admin/groups/2/model-allowlist-candidates?platform=anthropic", nil))
	require.Equal(t, http.StatusBadRequest, w.Code)

	// 未授权分组。
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/admin/groups/3/model-allowlist-candidates", nil))
	require.Equal(t, http.StatusNotFound, w.Code)

	// 默认目录需要 models.defaults.read，此处未授予。
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/admin/groups/0/model-allowlist-candidates", nil))
	require.Equal(t, http.StatusForbidden, w.Code)
}

// 白名单写入只接受单独提交 model_allowlist，任何其它字段都不得穿透。
func TestScopedAdminGroupModelsRejectsMixedOrUnauthorizedWrites(t *testing.T) {
	svc := &scopedGroupModelsTestService{}
	h := NewGroupHandler(svc, nil, nil)
	r := newScopedGroupModelsRouter(adminaccess.Policy{Rules: []adminaccess.Rule{{
		Permissions: []string{"groups.list.read", "groups.models.read", "groups.models.write"}, GroupIDs: []int64{2}, Platforms: []string{service.PlatformOpenAI},
	}}}, h)

	for _, tc := range []struct {
		path, body string
		want       int
	}{
		{"/api/v1/admin/groups/2", `{"rate_multiplier":1,"model_allowlist":{"models":["x"]}}`, http.StatusBadRequest},
		{"/api/v1/admin/groups/2", `{"status":"inactive"}`, http.StatusBadRequest},
		{"/api/v1/admin/groups/2", `{"model_allowlist":{},"models_list_config":{}}`, http.StatusBadRequest},
		{"/api/v1/admin/groups/2", `{"model_allowlist":{"foo":true}}`, http.StatusBadRequest},
		{"/api/v1/admin/groups/2", `{"model_allowlist":null}`, http.StatusBadRequest},
		{"/api/v1/admin/groups/3", `{"model_allowlist":{"models":["x"]}}`, http.StatusNotFound},
	} {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPut, tc.path, strings.NewReader(tc.body))
		req.Header.Set("Content-Type", "application/json")
		r.ServeHTTP(w, req)
		require.Equal(t, tc.want, w.Code, tc.path+" "+tc.body+": "+w.Body.String())
		require.NotContains(t, w.Body.String(), "不可泄露")
	}
	require.Empty(t, svc.writes, "被拒绝的写入不得落库")
}

// 正常路径只写 model_allowlist 一个字段，返回也只用受限投影。
func TestScopedAdminGroupModelsWritesOnlyAllowlist(t *testing.T) {
	svc := &scopedGroupModelsTestService{}
	h := NewGroupHandler(svc, nil, nil)
	r := newScopedGroupModelsRouter(adminaccess.Policy{Rules: []adminaccess.Rule{{
		Permissions: []string{"groups.models.write"}, GroupIDs: []int64{2}, Platforms: []string{service.PlatformOpenAI},
	}}}, h)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPut, "/api/v1/admin/groups/2", strings.NewReader(`{"model_allowlist":{"enabled":true,"models":["gpt-test"]}}`))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	require.Equal(t, []int64{2}, svc.writes)
	require.Contains(t, w.Body.String(), "model_allowlist")
	require.NotContains(t, w.Body.String(), "不可泄露")
	require.NotContains(t, w.Body.String(), "rate_multiplier")
}
