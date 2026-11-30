package routes

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/DR-lin-eng/sub2api-no2api/internal/transport/http/handler"
	adminhandler "github.com/DR-lin-eng/sub2api-no2api/internal/transport/http/handler/admin"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestSubscriptionBulkActionRouteIsRegistered(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	handlers := &handler.Handlers{Admin: &handler.AdminHandlers{
		Subscription: adminhandler.NewSubscriptionHandler(nil),
	}}
	registerSubscriptionRoutes(router.Group("/api/v1/admin"), handlers)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/subscriptions/bulk-action", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	// The route is reached; the handler then rejects the empty body.
	require.NotEqual(t, http.StatusNotFound, rec.Code)
}
