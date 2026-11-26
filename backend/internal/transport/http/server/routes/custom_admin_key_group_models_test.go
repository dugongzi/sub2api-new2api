//go:build unit

package routes

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/DR-lin-eng/sub2api-no2api/internal/application/service"
	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/adminaccess"
	"github.com/DR-lin-eng/sub2api-no2api/internal/transport/http/handler"
	adminhandler "github.com/DR-lin-eng/sub2api-no2api/internal/transport/http/handler/admin"
	"github.com/DR-lin-eng/sub2api-no2api/internal/transport/http/server/middleware"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

// scopedRouteGroupModelsService 只实现受限分组模型链路需要的方法；
// 其余 AdminService 方法由内嵌 nil 接口承担，被调用即 panic（视为越权）。
type scopedRouteGroupModelsService struct {
	service.AdminService
	writes []int64
}

func (*scopedRouteGroupModelsService) GetGroup(_ context.Context, id int64) (*service.Group, error) {
	if id == 99 {
		return nil, service.ErrGroupNotFound
	}
	return &service.Group{
		ID: id, Name: "模型分组", Platform: service.PlatformOpenAI, Status: service.StatusActive,
		RateMultiplier: 9, Description: "不可泄露的分组备注",
		ModelAllowlist: service.GroupModelAllowlist{Enabled: true, Models: []string{"gpt-test"}},
	}, nil
}

func (*scopedRouteGroupModelsService) GetGroupModelsListCandidates(context.Context, int64, string) ([]string, error) {
	return []string{"gpt-test", "gpt-default"}, nil
}

func (s *scopedRouteGroupModelsService) ScopedAdminUpdateGroupModels(ctx context.Context, id int64, cfg service.GroupModelAllowlist) (*service.Group, error) {
	s.writes = append(s.writes, id)
	g, err := s.GetGroup(ctx, id)
	if err == nil {
		g.ModelAllowlist = cfg
	}
	return g, err
}

// 路由必须真正挂上受限分组模型中间件与候选接口；否则受限密钥会落到
// 可修改倍率、备注的完整分组处理器。这里同时验证接线与放行边界。
func TestScopedAdminGroupModelsRoutesMountedForRestrictedKeys(t *testing.T) {
	gin.SetMode(gin.TestMode)
	svc := &scopedRouteGroupModelsService{}
	policy := adminaccess.Policy{Rules: []adminaccess.Rule{{
		Permissions: []string{"groups.list.read", "groups.models.read", "groups.models.write"},
		GroupIDs:    []int64{2}, Platforms: []string{service.PlatformOpenAI},
	}}}
	mockAdminAuth := middleware.AdminAuthMiddleware(func(c *gin.Context) {
		c.Request = c.Request.WithContext(adminaccess.WithPrincipal(c.Request.Context(), &adminaccess.Principal{Policy: policy}))
		c.Set("auth_method", "jwt")
		c.Set(string(middleware.ContextKeyUserRole), service.RoleAdmin)
		middleware.SetAdminPermissions(c, []string{"*"})
		c.Next()
	})
	r := gin.New()
	RegisterAdminRoutes(
		r.Group("/api/v1"),
		&handler.Handlers{Admin: &handler.AdminHandlers{Group: adminhandler.NewGroupHandler(svc, nil, nil)}},
		mockAdminAuth,
		middleware.AuditLogMiddleware(func(c *gin.Context) { c.Next() }),
		middleware.StepUpAuthMiddleware(func(c *gin.Context) { c.Next() }),
		nil, nil,
	)

	registered := map[string]bool{}
	for _, route := range r.Routes() {
		registered[route.Method+" "+route.Path] = true
	}
	require.True(t, registered["GET /api/v1/admin/groups/:id/model-allowlist-candidates"], "受限候选接口必须注册")
	require.True(t, registered["GET /api/v1/admin/groups/:id/models-list-candidates"], "旧版候选接口保持兼容")

	call := func(method, path, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		return w
	}

	// 混合字段被受限入口拦下：说明没有回落到完整 Update 处理器。
	w := call(http.MethodPut, "/api/v1/admin/groups/2", `{"rate_multiplier":1,"model_allowlist":{"models":["x"]}}`)
	require.Equal(t, http.StatusBadRequest, w.Code, w.Body.String())
	require.NotContains(t, w.Body.String(), "不可泄露")

	// 未授权分组返回 404，不暴露分组是否存在。
	w = call(http.MethodPut, "/api/v1/admin/groups/3", `{"model_allowlist":{"models":["x"]}}`)
	require.Equal(t, http.StatusNotFound, w.Code, w.Body.String())

	// 授权分组正常写入，返回受限投影。
	w = call(http.MethodPut, "/api/v1/admin/groups/2", `{"model_allowlist":{"enabled":true,"models":["gpt-test"]}}`)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	require.Contains(t, w.Body.String(), "model_allowlist")
	require.NotContains(t, w.Body.String(), "不可泄露")
	require.NotContains(t, w.Body.String(), "rate_multiplier")
	require.Equal(t, []int64{2}, svc.writes)

	// 候选接口在授权分组上返回模型 ID。
	w = call(http.MethodGet, "/api/v1/admin/groups/2/model-allowlist-candidates", "")
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	require.Contains(t, w.Body.String(), "gpt-test")
}
