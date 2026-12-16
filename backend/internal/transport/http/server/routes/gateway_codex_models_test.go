package routes

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/DR-lin-eng/sub2api-no2api/internal/application/service"
	"github.com/DR-lin-eng/sub2api-no2api/internal/platform/config"
	"github.com/DR-lin-eng/sub2api-no2api/internal/transport/http/handler"
	"github.com/DR-lin-eng/sub2api-no2api/internal/transport/http/server/middleware"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

type localCatalogRouteRepo struct{ service.AccountRepository }

func (localCatalogRouteRepo) ListSchedulableByGroupID(_ context.Context, _ int64) ([]service.Account, error) {
	return []service.Account{{Platform: service.PlatformGemini, Credentials: map[string]any{"model_mapping": map[string]any{"visible": "visible", "hidden": "hidden"}}}}, nil
}
func (r localCatalogRouteRepo) ListModelAvailabilityCandidates(ctx context.Context, id *int64, _ []string, _ bool) ([]service.Account, error) {
	return r.ListSchedulableByGroupID(ctx, *id)
}

func TestGatewayRoutesModelsPathsUseAuthenticatedCatalog(t *testing.T) {
	repo := localCatalogRouteRepo{}
	svc := service.NewGatewayService(
		repo, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil,
		nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil,
	)
	cfg := &config.Config{}
	h := &handler.Handlers{Gateway: handler.NewGatewayHandler(svc, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, cfg, nil), OpenAIGateway: &handler.OpenAIGatewayHandler{}}
	g := &service.Group{ID: 1, Platform: service.PlatformGemini, Status: service.StatusActive, ModelAllowlist: service.GroupModelAllowlist{Enabled: true, Models: []string{"visible"}}}
	router := gin.New()
	RegisterGatewayRoutes(router, h, func(c *gin.Context) {
		c.Set(string(middleware.ContextKeyAPIKey), &service.APIKey{UserID: 7, User: &service.User{ID: 7}, GroupID: &g.ID, Group: g})
		c.Next()
	}, nil, nil, nil, nil, nil, cfg)
	for _, tc := range []struct{ path, field string }{
		{"/v1/models", "data.0.id"}, {"/models", "data.0.id"},
		{"/v1/models?format=codex", "models.0.slug"}, {"/v1/models?client_version=1", "models.0.slug"}, {"/models?client_version=1", "models.0.slug"}, {"/backend-api/codex/models", "models.0.slug"},
	} {
		t.Run(tc.path, func(t *testing.T) {
			w := httptest.NewRecorder()
			router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, tc.path, nil))
			require.Equal(t, http.StatusOK, w.Code)
			require.Equal(t, "visible", gjson.GetBytes(w.Body.Bytes(), tc.field).String())
			require.NotContains(t, w.Body.String(), "hidden")
		})
	}
}
