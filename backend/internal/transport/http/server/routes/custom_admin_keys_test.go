//go:build unit

package routes

import (
	"net/http/httptest"
	"testing"

	"github.com/DR-lin-eng/sub2api-no2api/internal/application/service"
	"github.com/DR-lin-eng/sub2api-no2api/internal/transport/http/handler"
	adminhandler "github.com/DR-lin-eng/sub2api-no2api/internal/transport/http/handler/admin"
	"github.com/DR-lin-eng/sub2api-no2api/internal/transport/http/server/middleware"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestScopedAdminKeyManagementRoutesRequireStepUp(t *testing.T) {
	gin.SetMode(gin.TestMode)
	// 认证中间件在本地链路之后还挂着权限组中间件（上游没有这一层），
	// 因此这里必须显式给出管理员角色，断言才能聚焦在 stepUp 二次验证本身。
	mockAdminAuth := middleware.AdminAuthMiddleware(func(c *gin.Context) {
		c.Set("auth_method", "jwt")
		c.Set(string(middleware.ContextKeyUserRole), service.RoleAdmin)
		c.Next()
	})
	r := gin.New()
	stepUp := middleware.StepUpAuthMiddleware(func(c *gin.Context) { c.AbortWithStatusJSON(403, gin.H{"reason": "STEP_UP_REQUIRED"}) })
	RegisterAdminRoutes(r.Group("/api/v1"), &handler.Handlers{Admin: &handler.AdminHandlers{Setting: adminhandler.NewSettingHandler(nil, nil, nil, nil, nil, nil, nil)}}, mockAdminAuth, middleware.AuditLogMiddleware(func(c *gin.Context) { c.Next() }), stepUp, nil, nil)
	for _, test := range []struct{ method, path string }{
		{"POST", "/api/v1/admin/settings/admin-api-key/regenerate"},
		{"DELETE", "/api/v1/admin/settings/admin-api-key"},
		{"POST", "/api/v1/admin/settings/admin-api-keys"},
		{"PUT", "/api/v1/admin/settings/admin-api-keys/key-1"},
		{"POST", "/api/v1/admin/settings/admin-api-keys/key-1/rotate"},
		{"DELETE", "/api/v1/admin/settings/admin-api-keys/key-1"},
		{"DELETE", "/api/v1/admin/settings/admin-api-keys/key-1/record"},
	} {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(test.method, test.path, nil))
		require.Equal(t, 403, w.Code, test.method+" "+test.path)
		require.Contains(t, w.Body.String(), "STEP_UP_REQUIRED")
	}
}
