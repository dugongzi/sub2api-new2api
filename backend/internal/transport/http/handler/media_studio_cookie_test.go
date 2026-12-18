package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestMediaStudioCookieIsHttpOnlyAndClearedAtSamePath(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "https://example.test/api/v1/media-studio/session", nil)
	setMediaStudioSessionCookie(c, "managed-secret")
	cookies := w.Result().Cookies()
	require.Len(t, cookies, 1)
	require.Equal(t, mediaStudioSessionCookieName, cookies[0].Name)
	require.Equal(t, "/v1", cookies[0].Path)
	require.True(t, cookies[0].HttpOnly)
	require.True(t, cookies[0].Secure)
	require.Equal(t, http.SameSiteLaxMode, cookies[0].SameSite)
	require.Positive(t, cookies[0].MaxAge)

	w = httptest.NewRecorder()
	c, _ = gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "https://example.test/api/v1/auth/logout", nil)
	clearMediaStudioSessionCookie(c)
	cookies = w.Result().Cookies()
	require.Len(t, cookies, 1)
	require.Equal(t, mediaStudioSessionCookieName, cookies[0].Name)
	require.Equal(t, "/v1", cookies[0].Path)
	require.Equal(t, -1, cookies[0].MaxAge)
	require.True(t, cookies[0].HttpOnly)
}
