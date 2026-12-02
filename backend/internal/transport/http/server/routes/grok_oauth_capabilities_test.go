package routes

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/DR-lin-eng/sub2api-no2api/internal/application/service"
	"github.com/DR-lin-eng/sub2api-no2api/internal/transport/http/handler"
	"github.com/DR-lin-eng/sub2api-no2api/internal/transport/http/server/middleware"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestGrokOAuthCapabilities(t *testing.T) {
	gin.SetMode(gin.TestMode)
	settings := service.NewSettingService(&securitySettings{values: map[string]string{}}, nil)
	users := service.NewUserService(&securityAdminUsers{}, nil, nil, nil)
	readKey := func(scope string) string {
		t.Helper()
		_, key, err := settings.CreateAdminAPIKey(t.Context(), service.AdminAPIKeyCreateInput{Name: scope, Scopes: []string{scope}}, 1)
		require.NoError(t, err)
		return key
	}
	allowed := readKey(service.AdminAPIKeyScopeRead)
	restricted := readKey(service.AdminAPIKeyScopeSettingsRead)
	_, err := settings.AcceptAdminCompliance(t.Context(), service.AdminComplianceAcceptInput{AdminUserID: 1, Language: "zh-CN", Phrase: service.AdminComplianceAckPhraseZH})
	require.NoError(t, err)

	router := gin.New()
	next := func(c *gin.Context) { c.Next() }
	RegisterAdminRoutes(router.Group("/api/v1"), &handler.Handlers{Admin: &handler.AdminHandlers{}}, middleware.NewAdminAuthMiddleware(nil, users, settings, nil), next, next, settings, nil)

	for _, tc := range []struct {
		name, method, key string
		status            int
	}{
		{"anonymous", http.MethodGet, "", http.StatusUnauthorized},
		{"settings reader", http.MethodGet, restricted, http.StatusForbidden},
		{"admin reader", http.MethodGet, allowed, http.StatusOK},
		{"POST unregistered", http.MethodPost, allowed, http.StatusNotFound},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, "/api/v1/admin/grok/oauth/capabilities", nil)
			if tc.key != "" {
				req.Header.Set("x-api-key", tc.key)
			}
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)
			require.Equal(t, tc.status, w.Code, w.Body.String())
			if tc.status == http.StatusOK {
				require.JSONEq(t, `{"code":0,"message":"success","data":{"password_auth_enabled":false}}`, w.Body.String())
			}
		})
	}
}
