package routes

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/DR-lin-eng/sub2api-no2api/internal/application/service"
	"github.com/stretchr/testify/require"
)

func TestSeedanceNativeRoutesAreRegisteredOnSupportedPrefixes(t *testing.T) {
	router := newGatewayRoutesTestRouter()
	registered := make(map[string]bool)
	for _, route := range router.Routes() {
		registered[route.Method+" "+route.Path] = true
	}
	for _, prefix := range []string{"/api/v3", "/v3", "/v1", ""} {
		require.True(t, registered[http.MethodPost+" "+prefix+"/contents/generations/tasks"], prefix)
		require.True(t, registered[http.MethodGet+" "+prefix+"/contents/generations/tasks/:task_id"], prefix)
		require.True(t, registered[http.MethodDelete+" "+prefix+"/contents/generations/tasks/:task_id"], prefix)
	}
}

func TestSeedanceNativeRouteGuards(t *testing.T) {
	router := newGatewayRoutesTestRouter()
	other := newGatewayRoutesTestRouter(service.PlatformGemini)
	for _, prefix := range []string{"/api/v3", "/v3", "/v1", ""} {
		path := prefix + "/contents/generations/tasks"
		t.Run(path, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(`{"model":"a","model":"b","content":[{}]}`))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)
			require.Equal(t, http.StatusBadRequest, rec.Code)
			require.Contains(t, rec.Body.String(), "duplicate model")
			for _, method := range []string{http.MethodPost, http.MethodGet, http.MethodDelete} {
				target := path
				if method != http.MethodPost {
					target += "/task-1"
				}
				rec := httptest.NewRecorder()
				other.ServeHTTP(rec, httptest.NewRequest(method, target, nil))
				require.Equal(t, http.StatusForbidden, rec.Code)
				require.Contains(t, rec.Body.String(), "Seedance requires an OpenAI or composite group")
			}
		})
	}
}
