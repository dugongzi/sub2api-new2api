package routes

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/DR-lin-eng/sub2api-no2api/internal/application/service"
	"github.com/stretchr/testify/require"
)

func TestArkNativeVideoTaskRoutesAreRegistered(t *testing.T) {
	router := newGatewayRoutesTestRouter(service.PlatformMultimodal)
	registered := map[string]bool{}
	for _, route := range router.Routes() {
		if strings.Contains(route.Path, "/contents/generations/tasks") {
			registered[route.Method+" "+route.Path] = true
		}
	}
	for _, prefix := range []string{"", "/api/v3", "/v1", "/v3"} {
		path := prefix + "/contents/generations/tasks"
		require.True(t, registered["POST "+path])
		require.True(t, registered["GET "+path+"/:task_id"])
		require.True(t, registered["DELETE "+path+"/:task_id"])
	}
	require.Len(t, registered, 12)
}

func TestArkNativeVideoTaskRoutesRejectNonMultimodalGroups(t *testing.T) {
	for _, platform := range []string{service.PlatformAnthropic, service.PlatformGemini, service.PlatformGrok} {
		router := newGatewayRoutesTestRouter(platform)
		for _, tc := range []struct{ method, path, body string }{
			{http.MethodPost, "/api/v3/contents/generations/tasks", `{"model":"m","content":[{"type":"text","text":"x"}]}`},
			{http.MethodGet, "/v1/contents/generations/tasks/cgt-1", ""},
			{http.MethodDelete, "/api/v3/contents/generations/tasks/cgt-1", ""},
		} {
			req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)
			require.Equal(t, http.StatusForbidden, w.Code, platform+" "+tc.path)
			require.Contains(t, w.Body.String(), "Seedance requires an OpenAI or composite group")
		}
	}
}
