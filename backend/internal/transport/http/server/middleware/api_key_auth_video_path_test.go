package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/DR-lin-eng/sub2api-no2api/internal/application/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestIsMultimodalVideoTaskRead(t *testing.T) {
	for _, path := range []string{"/v1/videos/task_123", "/v1/videos/task_123/content", "/videos/task_123", "/videos/task_123/content"} {
		require.True(t, isMultimodalVideoTaskRead(http.MethodGet, path), path)
		require.False(t, isMultimodalVideoTaskRead(http.MethodPost, path), path)
	}
	for _, path := range []string{
		"/v1/videos", "/v1/videos/", "/v1/videos/task_123/", "/v1/videos/task_123/content/extra",
		"/v1/videos/task_123/metadata", "/v1/videos/generations", "/v1/videos/edits", "/v1/videos/extensions",
		"/v1/images/tasks/task_123",
	} {
		require.False(t, isMultimodalVideoTaskRead(http.MethodGet, path), path)
	}
}

func TestNativeVideoOwnerRequest(t *testing.T) {
	key := &service.APIKey{Group: &service.Group{Platform: service.PlatformMultimodal}}
	router := gin.New()
	for _, prefix := range []string{"/api/v3", "/v3", "/v1", ""} {
		path := prefix + "/contents/generations/tasks"
		check := func(c *gin.Context) {
			if isNativeVideoOwnerRequest(c, key) {
				c.Status(http.StatusNoContent)
				return
			}
			c.Status(http.StatusForbidden)
		}
		router.Any(path+"/:task_id", check)
		router.Any(path, check)
		for _, method := range []string{http.MethodGet, http.MethodDelete, http.MethodPost} {
			for _, suffix := range []string{"", "/owned"} {
				w := httptest.NewRecorder()
				router.ServeHTTP(w, httptest.NewRequest(method, path+suffix, nil))
				require.Equal(t, suffix != "" && method != http.MethodPost, w.Code == http.StatusNoContent, method+" "+path+suffix)
			}
		}
	}
}
