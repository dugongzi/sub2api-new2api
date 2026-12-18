//go:build unit

package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/DR-lin-eng/sub2api-no2api/internal/application/service"
	"github.com/DR-lin-eng/sub2api-no2api/internal/platform/config"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestMediaStudioCookieAuthRequiresMarkerAndManagedKey(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, tc := range []struct {
		name, keyName, marker, bearer string
		want                          int
		lookups                       int
	}{
		{"missing marker", service.MediaStudioAPIKeyName, "", "", http.StatusUnauthorized, 0},
		{"managed cookie", service.MediaStudioAPIKeyName, "1", "", http.StatusOK, 1},
		{"ordinary cookie rejected", "Personal key", "1", "", http.StatusUnauthorized, 1},
		{"explicit key retains precedence", "Personal key", "1", "explicit-key", http.StatusOK, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			repo := &stubApiKeyRepo{getByKey: func(_ context.Context, key string) (*service.APIKey, error) {
				calls++
				if tc.bearer != "" {
					require.Equal(t, tc.bearer, key)
				} else {
					require.Equal(t, "cookie-key", key)
				}
				return &service.APIKey{ID: 17, UserID: 3, Name: tc.keyName, Key: key, Status: service.StatusActive, User: &service.User{ID: 3, Status: service.StatusActive}}, nil
			}}
			cfg := &config.Config{RunMode: config.RunModeSimple}
			svc := service.NewAPIKeyService(repo, nil, nil, nil, nil, nil, cfg)
			r := gin.New()
			r.Use(gin.HandlerFunc(NewAPIKeyAuthMiddleware(svc, nil, cfg)))
			r.POST("/v1/chat/completions", func(c *gin.Context) { c.Status(http.StatusOK) })
			req := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", nil)
			req.AddCookie(&http.Cookie{Name: MediaStudioSessionCookieName, Value: "cookie-key"})
			req.Header.Set(MediaStudioSessionHeaderName, tc.marker)
			if tc.bearer != "" {
				req.Header.Set("Authorization", "Bearer "+tc.bearer)
			}
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)
			require.Equal(t, tc.want, w.Code, w.Body.String())
			require.Equal(t, tc.lookups, calls)
		})
	}
}
