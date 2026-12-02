package routes

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/DR-lin-eng/sub2api-no2api/internal/application/service"
	"github.com/DR-lin-eng/sub2api-no2api/internal/platform/config"
	"github.com/DR-lin-eng/sub2api-no2api/internal/transport/http/handler"
	"github.com/DR-lin-eng/sub2api-no2api/internal/transport/http/server/middleware"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestGatewayModelCollectionDispatch(t *testing.T) {
	r := gin.New()
	h := &handler.Handlers{Gateway: &handler.GatewayHandler{}, OpenAIGateway: &handler.OpenAIGatewayHandler{}}
	RegisterGatewayRoutes(r, h, func(c *gin.Context) {
		if c.GetHeader("Authorization") == "" {
			c.AbortWithStatus(http.StatusUnauthorized)
			return
		}
		group := &service.Group{ID: 1, Platform: service.PlatformAnthropic}
		key := &service.APIKey{GroupID: &group.ID, Group: group}
		if c.GetHeader("Authorization") == "multi" {
			key.GroupBindings = make([]service.APIKeyGroupBinding, 2)
		}
		c.Set(string(middleware.ContextKeyAPIKey), key)
		c.Next()
	}, nil, nil, nil, nil, nil, &config.Config{})
	for _, path := range []string{"/models", "/v1/models"} {
		for _, tc := range []struct {
			suffix, key string
			status      int
			contains    string
		}{
			{"?client_version=1", "", 401, ""},
			{"?client_version=1", "single", 404, "Codex models manifest is only available"},
			{"?client_version=1", "multi", 200, `"data":[]`},
			{"", "multi", 200, `"data":[]`},
			{"/invisible?client_version=1", "multi", 404, "model_not_found"},
		} {
			t.Run(path+tc.suffix+tc.key, func(t *testing.T) {
				req := httptest.NewRequest("GET", path+tc.suffix, nil)
				req.Header.Set("Authorization", tc.key)
				rec := httptest.NewRecorder()
				r.ServeHTTP(rec, req)
				require.Equal(t, tc.status, rec.Code, rec.Body.String())
				require.Contains(t, rec.Body.String(), tc.contains)
			})
		}
	}
}
