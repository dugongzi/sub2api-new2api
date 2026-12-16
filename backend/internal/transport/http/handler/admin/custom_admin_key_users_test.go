//go:build unit

package admin

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/DR-lin-eng/sub2api-no2api/internal/application/service"
	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/adminaccess"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type scopedUserResponseService struct {
	service.AdminService
	filters service.UserListFilters
}

func (*scopedUserResponseService) user() *service.User {
	return &service.User{ID: 7, Email: "user@example.com", Notes: "内部备注", Balance: 123,
		APIKeys: []service.APIKey{{Key: "内部密钥"}}, Subscriptions: []service.UserSubscription{{ID: 8, DailyUsageUSD: 10}}}
}
func (s *scopedUserResponseService) ListUsers(_ context.Context, _, _ int, filters service.UserListFilters, _, _ string) ([]service.User, int64, error) {
	s.filters = filters
	return []service.User{*s.user()}, 1, nil
}
func (s *scopedUserResponseService) GetUser(context.Context, int64) (*service.User, error) {
	return s.user(), nil
}

// W backend/internal/handler/admin/custom_admin_key_users_test.go:42-67.
func TestScopedAdminUserResponsePreservesFullAdminResponses(t *testing.T) {
	gin.SetMode(gin.TestMode)
	svc := &scopedUserResponseService{}
	h := NewUserHandler(svc, nil, nil, nil, nil, nil, nil)
	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Request = c.Request.WithContext(adminaccess.WithPrincipal(c.Request.Context(), &adminaccess.Principal{KeyID: "full", Policy: adminaccess.Policy{FullAccess: true}}))
	})
	r.GET("/users", h.List)
	r.GET("/users/:id", h.GetByID)
	for _, path := range []string{"/users", "/users?include_subscriptions=true", "/users/7"} {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		require.Equal(t, 200, w.Code)
		for _, field := range []string{`"notes":"内部备注"`, `"balance":123`, `"subscriptions":`, `"daily_usage_usd":10`, `"api_keys":`} {
			require.Contains(t, w.Body.String(), field)
		}
		if path == "/users" {
			require.Nil(t, svc.filters.IncludeSubscriptions)
		}
		if strings.Contains(path, "include_subscriptions") {
			require.NotNil(t, svc.filters.IncludeSubscriptions)
			require.True(t, *svc.filters.IncludeSubscriptions)
		}
	}
}
