package routes

import (
	"net/http"
	"testing"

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
