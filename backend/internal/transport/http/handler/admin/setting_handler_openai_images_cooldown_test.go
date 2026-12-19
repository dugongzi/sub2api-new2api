//go:build unit

package admin

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/DR-lin-eng/sub2api-no2api/internal/application/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestOpenAIImagesOAuthUnavailableCooldownHandler(t *testing.T) {
	handler, repo := newPanelSettingHandlerTest()
	repo.values = map[string]string{}
	request := func(method, body string) *httptest.ResponseRecorder {
		recorder := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(recorder)
		c.Request = httptest.NewRequest(method, "/api/v1/admin/settings/openai-images-oauth-unavailable-cooldown", bytes.NewBufferString(body))
		c.Request.Header.Set("Content-Type", "application/json")
		if method == http.MethodGet {
			handler.GetOpenAIImagesOAuthUnavailableCooldownSettings(c)
		} else {
			handler.UpdateOpenAIImagesOAuthUnavailableCooldownSettings(c)
		}
		return recorder
	}
	require.Equal(t, http.StatusOK, request(http.MethodPut, `{"cooldown_minutes":8}`).Code)
	for _, invalid := range []string{`{}`, `{"cooldown_minutes":121}`, `{"cooldown_minutes":2.5}`} {
		require.Equal(t, http.StatusBadRequest, request(http.MethodPut, invalid).Code)
	}
	require.JSONEq(t, `{"cooldown_minutes":8}`, repo.values[service.SettingKeyOpenAIImagesOAuthUnavailableCooldownSettings])
	got := request(http.MethodGet, "")
	require.Equal(t, http.StatusOK, got.Code)
	require.Contains(t, got.Body.String(), `"cooldown_minutes":8`)
}
