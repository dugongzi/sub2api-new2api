//go:build unit

package admin

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGroupHandlerEntFieldsCreateUpdate(t *testing.T) {
	svc := &groupAdminFieldsServiceStub{}
	router := newGroupAdminFieldsRouter(svc)
	create := performGroupAdminFieldsRequest(router, http.MethodPost, "/api/v1/admin/groups", `{"name":"media","platform":"openai","video_model_prices":{"grok-imagine-video":{"480p":0.03}},"search_price_per_1k":0,"audio_realtime_price_per_min":0.25,"audio_tts_price_per_million_chars":1.5,"audio_stt_price_per_hour":2.5,"force_openai_ultrafast":true}`)
	require.Equal(t, http.StatusOK, create.Code, create.Body.String())
	require.Equal(t, map[string]map[string]float64{"grok-imagine-video": {"480p": 0.03}}, svc.createInput.VideoModelPrices)
	require.NotNil(t, svc.createInput.SearchPricePer1k)
	require.Zero(t, *svc.createInput.SearchPricePer1k)
	require.Equal(t, 0.25, *svc.createInput.AudioRealtimePricePerMin)
	require.Equal(t, 1.5, *svc.createInput.AudioTTSPricePerMillionChars)
	require.Equal(t, 2.5, *svc.createInput.AudioSTTPricePerHour)
	require.True(t, svc.createInput.ForceOpenAIUltrafast)

	update := performGroupAdminFieldsRequest(router, http.MethodPut, "/api/v1/admin/groups/17", `{"search_price_per_1k":0,"audio_realtime_price_per_min":0,"audio_tts_price_per_million_chars":0,"audio_stt_price_per_hour":0,"force_openai_ultrafast":false}`)
	require.Equal(t, http.StatusOK, update.Code, update.Body.String())
	require.NotNil(t, svc.updateInput.SearchPricePer1k)
	require.Zero(t, *svc.updateInput.SearchPricePer1k)
	require.Zero(t, *svc.updateInput.AudioRealtimePricePerMin)
	require.Zero(t, *svc.updateInput.AudioTTSPricePerMillionChars)
	require.Zero(t, *svc.updateInput.AudioSTTPricePerHour)
	require.NotNil(t, svc.updateInput.ForceOpenAIUltrafast)
	require.False(t, *svc.updateInput.ForceOpenAIUltrafast)
}
