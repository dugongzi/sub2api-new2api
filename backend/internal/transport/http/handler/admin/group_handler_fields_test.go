//go:build unit

package admin

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/DR-lin-eng/sub2api-no2api/internal/application/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type groupAdminFieldsServiceStub struct {
	service.AdminService
	createInput *service.CreateGroupInput
	updateInput *service.UpdateGroupInput
}

func (s *groupAdminFieldsServiceStub) CreateGroup(_ context.Context, input *service.CreateGroupInput) (*service.Group, error) {
	s.createInput = input
	return &service.Group{ID: 17, Name: input.Name, Platform: input.Platform}, nil
}

func (s *groupAdminFieldsServiceStub) UpdateGroup(_ context.Context, id int64, input *service.UpdateGroupInput) (*service.Group, error) {
	s.updateInput = input
	return &service.Group{ID: id, Name: input.Name, Platform: input.Platform}, nil
}

func newGroupAdminFieldsRouter(svc service.AdminService) *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	handler := NewGroupHandler(svc, nil, nil)
	router.POST("/api/v1/admin/groups", handler.Create)
	router.PUT("/api/v1/admin/groups/:id", handler.Update)
	return router
}

func performGroupAdminFieldsRequest(router http.Handler, method, path, body string) *httptest.ResponseRecorder {
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(method, path, strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(recorder, request)
	return recorder
}

func TestGroupHandlerVideoModelPricesCreateAndUpdateSemantics(t *testing.T) {
	svc := &groupAdminFieldsServiceStub{}
	router := newGroupAdminFieldsRouter(svc)

	create := performGroupAdminFieldsRequest(router, http.MethodPost, "/api/v1/admin/groups",
		`{"name":"video","platform":"grok","video_model_prices":{"model-x":{"720p":0.12}}}`)
	require.Equal(t, http.StatusOK, create.Code, create.Body.String())
	require.Equal(t, map[string]map[string]float64{"model-x": {"720p": 0.12}}, svc.createInput.VideoModelPrices)

	update := performGroupAdminFieldsRequest(router, http.MethodPut, "/api/v1/admin/groups/17",
		`{"video_model_prices":{}}`)
	require.Equal(t, http.StatusOK, update.Code, update.Body.String())
	require.NotNil(t, svc.updateInput.VideoModelPrices)
	require.Empty(t, svc.updateInput.VideoModelPrices)

	for _, body := range []string{`{}`, `{"video_model_prices":null}`} {
		recorder := performGroupAdminFieldsRequest(router, http.MethodPut, "/api/v1/admin/groups/17", body)
		require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())
		require.Nil(t, svc.updateInput.VideoModelPrices, "body %s should leave the map unchanged", body)
	}
}
