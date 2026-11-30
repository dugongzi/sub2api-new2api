//go:build unit

package routes

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/DR-lin-eng/sub2api-no2api/internal/application/service"
	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/adminaccess"
	"github.com/DR-lin-eng/sub2api-no2api/internal/transport/http/handler"
	adminhandler "github.com/DR-lin-eng/sub2api-no2api/internal/transport/http/handler/admin"
	"github.com/DR-lin-eng/sub2api-no2api/internal/transport/http/server/middleware"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

// scopedRouteUsersService implements only the expected user lookup. Embedding a
// nil AdminService makes any unexpected service dependency panic in this route test.
type scopedRouteUsersService struct {
	service.AdminService
	user       *service.User
	getUserIDs []int64
}

func (s *scopedRouteUsersService) GetUser(_ context.Context, id int64) (*service.User, error) {
	s.getUserIDs = append(s.getUserIDs, id)
	return s.user, nil
}

func TestScopedAdminUserReadProjectionRoute(t *testing.T) {
	gin.SetMode(gin.TestMode)

	for _, tc := range []struct {
		name             string
		permissions      []string
		wantGroupProject bool
	}{
		{name: "users.read excludes group projection", permissions: []string{"users.read"}},
		{name: "groups.read includes group projection", permissions: []string{"users.read", "groups.read"}, wantGroupProject: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			policy := adminaccess.Policy{GlobalPermissions: tc.permissions}
			svc := &scopedRouteUsersService{user: &service.User{
				ID:                   42,
				Email:                "route-user@example.test",
				Username:             "route-user",
				Role:                 service.RoleUser,
				Status:               service.StatusActive,
				AllowedGroups:        []int64{2, 7},
				GroupRates:           map[int64]float64{2: 1.25, 7: 2},
				RestrictPublicGroups: true,
			}}

			// Mirror the scoped-key route admission performed by the real admin
			// authentication middleware, then exercise the registered Gin route.
			auth := middleware.AdminAuthMiddleware(func(c *gin.Context) {
				principal := &adminaccess.Principal{Policy: policy}
				if !adminaccess.RouteAllowed(policy, c.Request.Method, c.FullPath()) {
					c.AbortWithStatus(http.StatusForbidden)
					return
				}
				c.Request = c.Request.WithContext(adminaccess.WithPrincipal(c.Request.Context(), principal))
				c.Set("auth_method", service.AuditAuthMethodAdminAPIKey)
				c.Set(string(middleware.ContextKeyUserRole), service.RoleAdmin)
				middleware.SetAdminPermissions(c, []string{"*"})
				c.Next()
			})

			router := gin.New()
			RegisterAdminRoutes(
				router.Group("/api/v1"),
				&handler.Handlers{Admin: &handler.AdminHandlers{
					User:  adminhandler.NewUserHandler(svc, nil, nil, nil, nil, nil, nil),
					Group: adminhandler.NewGroupHandler(svc, nil, nil),
				}},
				auth,
				middleware.AuditLogMiddleware(func(c *gin.Context) { c.Next() }),
				middleware.StepUpAuthMiddleware(func(c *gin.Context) { c.Next() }),
				nil,
				nil,
			)

			request := httptest.NewRequest(http.MethodGet, "/api/v1/admin/users/42", nil)
			response := httptest.NewRecorder()
			router.ServeHTTP(response, request)

			require.Equal(t, http.StatusOK, response.Code, response.Body.String())
			require.Equal(t, []int64{42}, svc.getUserIDs)

			var envelope struct {
				Data map[string]json.RawMessage `json:"data"`
			}
			require.NoError(t, json.Unmarshal(response.Body.Bytes(), &envelope))
			require.Contains(t, envelope.Data, "email")

			if !tc.wantGroupProject {
				require.NotContains(t, envelope.Data, "allowed_groups")
				require.NotContains(t, envelope.Data, "group_rates")
				require.NotContains(t, envelope.Data, "restrict_public_groups")
				return
			}

			var allowedGroups []int64
			require.NoError(t, json.Unmarshal(envelope.Data["allowed_groups"], &allowedGroups))
			require.Equal(t, []int64{2, 7}, allowedGroups)
			var restrictPublicGroups bool
			require.NoError(t, json.Unmarshal(envelope.Data["restrict_public_groups"], &restrictPublicGroups))
			require.True(t, restrictPublicGroups)
			require.Contains(t, envelope.Data, "group_rates")
		})
	}
}
