//go:build unit

package routes

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/DR-lin-eng/sub2api-no2api/internal/application/service"
	"github.com/DR-lin-eng/sub2api-no2api/internal/platform/config"
	"github.com/DR-lin-eng/sub2api-no2api/internal/transport/http/handler"
	"github.com/DR-lin-eng/sub2api-no2api/internal/transport/http/server/middleware"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type channelMonitorRouteSettingRepoStub struct {
	service.SettingRepository
}

func (s *channelMonitorRouteSettingRepoStub) GetMultiple(context.Context, []string) (map[string]string, error) {
	return map[string]string{
		service.SettingKeyChannelMonitorEnabled:            "true",
		service.SettingKeyChannelMonitorPublicShareEnabled: "true",
	}, nil
}

func TestChannelMonitorPublicBatchRouteLimitsRequestBody(t *testing.T) {
	gin.SetMode(gin.TestMode)
	settingService := service.NewSettingService(&channelMonitorRouteSettingRepoStub{}, &config.Config{})
	router := gin.New()
	RegisterChannelMonitorPublicRoutes(
		router.Group("/api/v1"),
		&handler.Handlers{ChannelMonitor: handler.NewChannelMonitorUserHandler(nil, settingService)},
		middleware.OptionalJWTAuthMiddleware(func(c *gin.Context) { c.Next() }),
		nil,
		nil,
	)

	body := `{"ids":[1],"padding":"` + strings.Repeat("x", int(channelMonitorPublicBatchBodyLimit)) + `"}`
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, "/api/v1/channel-status-share/status/batch", strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(recorder, request)

	require.Equal(t, http.StatusRequestEntityTooLarge, recorder.Code)
}

type publicBoardSettings struct {
	service.SettingRepository
	values map[string]string
}

func (s publicBoardSettings) GetMultiple(context.Context, []string) (map[string]string, error) {
	return s.values, nil
}

func (publicBoardSettings) GetValue(context.Context, string) (string, error) { return "20", nil }

type emptyPublicBoardRepo struct {
	service.ChannelMonitorRepository
	service.BoardSnapshotStore
}

func (emptyPublicBoardRepo) ListStatusBoardTargets(context.Context, *service.ChannelMonitorBoardCursor, int) ([]*service.ChannelMonitorBoardTarget, error) {
	return nil, nil
}

func (emptyPublicBoardRepo) BoardBindings(context.Context, []int64) (map[int64][]int64, error) {
	return nil, nil
}
func (emptyPublicBoardRepo) ListStatusBoardMonitors(context.Context, []*service.ChannelMonitorBoardTarget) (map[string][]*service.ChannelMonitorBoardMonitor, error) {
	return nil, nil
}
func (emptyPublicBoardRepo) ReadBoardCards(context.Context, int, map[string]string) (map[string]service.ChannelMonitorBoardCard, error) {
	return nil, nil
}

func TestChannelMonitorPublicBoardAccess(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, tc := range []struct {
		name, share, auth string
		userID            int64
		status            int
	}{
		{"disabled with subject", "false", "true", 42, http.StatusNotFound},
		{"login required", "true", "true", 0, http.StatusUnauthorized},
		{"authenticated", "true", "true", 42, http.StatusOK},
		{"anonymous enabled", "true", "false", 0, http.StatusOK},
	} {
		t.Run(tc.name, func(t *testing.T) {
			settings := service.NewSettingService(publicBoardSettings{values: map[string]string{
				service.SettingKeyChannelMonitorEnabled:                "true",
				service.SettingKeyChannelMonitorPublicShareEnabled:     tc.share,
				service.SettingKeyChannelMonitorPublicShareRequireAuth: tc.auth,
			}}, &config.Config{})
			router := gin.New()
			h := handler.NewChannelMonitorUserHandler(service.NewChannelMonitorService(emptyPublicBoardRepo{}, nil), settings)
			RegisterChannelMonitorPublicRoutes(router.Group("/api/v1"), &handler.Handlers{ChannelMonitor: h}, func(c *gin.Context) {
				if tc.userID > 0 {
					c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: tc.userID})
				}
				c.Next()
			}, nil, nil)
			r := httptest.NewRecorder()
			router.ServeHTTP(r, httptest.NewRequest(http.MethodGet, "/api/v1/channel-status-share/snapshot", nil))
			require.Equal(t, tc.status, r.Code)
			if tc.status == http.StatusOK {
				require.Contains(t, r.Body.String(), "items")
				require.Contains(t, r.Header().Get("Cache-Control"), "no-store")
			}
			r = httptest.NewRecorder()
			router.ServeHTTP(r, httptest.NewRequest(http.MethodGet, "/api/v1/channel-status-share/board", nil))
			require.Equal(t, tc.status, r.Code)
			if tc.status == http.StatusOK {
				require.Contains(t, r.Header().Get("Content-Type"), "text/event-stream")
				require.Contains(t, r.Body.String(), "event: done")
			} else {
				require.Contains(t, r.Header().Get("Content-Type"), "application/json")
				require.NotContains(t, r.Body.String(), "event:")
			}
		})
	}
}

func TestChannelMonitorPublicBoardRouteIsRegistered(t *testing.T) {
	gin.SetMode(gin.TestMode)
	settingService := service.NewSettingService(&channelMonitorRouteSettingRepoStub{}, &config.Config{})
	router := gin.New()
	RegisterChannelMonitorPublicRoutes(
		router.Group("/api/v1"),
		&handler.Handlers{ChannelMonitor: handler.NewChannelMonitorUserHandler(nil, settingService)},
		middleware.OptionalJWTAuthMiddleware(func(c *gin.Context) { c.Next() }),
		nil,
		nil,
	)
	paths := make(map[string]struct{})
	for _, route := range router.Routes() {
		if route.Method == http.MethodGet {
			paths[route.Path] = struct{}{}
		}
	}
	require.Contains(t, paths, "/api/v1/channel-status-share/board")
}
