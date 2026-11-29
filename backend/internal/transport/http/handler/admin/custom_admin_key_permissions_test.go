//go:build unit

package admin

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/DR-lin-eng/sub2api-no2api/internal/application/service"
	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/adminaccess"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type permissionsProxyService struct {
	service.AdminService
	proxy *service.Proxy
}

func (s *permissionsProxyService) GetProxy(context.Context, int64) (*service.Proxy, error) {
	return s.proxy, nil
}

func TestScopedAdminPermissionsRefreshRejectsUnavailableProxyBeforeNetwork(t *testing.T) {
	gin.SetMode(gin.TestMode)
	expired := time.Now().Add(-time.Hour)
	for _, proxy := range []*service.Proxy{nil, {Status: "inactive"}, {Status: "active", ExpiresAt: &expired}} {
		h := &OpenAIOAuthHandler{adminService: &permissionsProxyService{proxy: proxy}}
		r := gin.New()
		r.Use(func(c *gin.Context) {
			c.Request = c.Request.WithContext(adminaccess.WithPrincipal(c.Request.Context(), &adminaccess.Principal{Policy: adminaccess.Policy{GlobalPermissions: []string{"openai.tokens.refresh"}}}))
		})
		r.POST("/api/v1/admin/openai/refresh-token", h.RefreshToken)
		req := httptest.NewRequest("POST", "/api/v1/admin/openai/refresh-token", strings.NewReader(`{"refresh_token":"TEST_SECRET","proxy_id":14}`))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		require.Equal(t, 400, w.Code)
		require.NotContains(t, w.Body.String(), "SECRET")
	}
}

func TestScopedAdminPermissionRefreshRejectsMissingGlobalGrant(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, policy := range []adminaccess.Policy{{}, {Rules: []adminaccess.Rule{{Permissions: []string{"accounts.refresh"}, AllGroups: true, AccountTypes: []string{"oauth"}}}}} {
		h := &OpenAIOAuthHandler{}
		r := gin.New()
		r.Use(func(c *gin.Context) {
			c.Request = c.Request.WithContext(adminaccess.WithPrincipal(c.Request.Context(), &adminaccess.Principal{Policy: policy}))
		})
		r.POST("/api/v1/admin/openai/refresh-token", h.RefreshToken)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest("POST", "/api/v1/admin/openai/refresh-token", strings.NewReader(`{"refresh_token":"SECRET"}`)))
		require.Equal(t, 403, w.Code)
		require.NotContains(t, w.Body.String(), "SECRET")
	}
}
