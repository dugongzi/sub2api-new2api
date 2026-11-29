package service

import (
	"context"
	"net/http/httptest"
	"testing"

	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/ctxkey"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestBeginOpsStreamTurnAndMarkOpsStreamErrorSnapshots(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	ctx := context.WithValue(context.Background(), ctxkey.AccountID, int64(12))
	c.Request = httptest.NewRequest("GET", "/v1/responses", nil).WithContext(ctx)
	SetOpenAIClientTransport(c, OpenAIClientTransportWS)

	BeginOpsStreamTurn(c, 1)
	c.Set(OpsSkipPassthroughKey, true)
	SetOpsUpstreamModel(c, "model-one")
	SetOpsUpstreamError(c, 502, "upstream one", "detail one")
	event := &OpsUpstreamErrorEvent{UpstreamStatusCode: 502, Message: "event one"}
	event.SkipMonitoring = true
	c.Set(OpsUpstreamErrorsKey, []*OpsUpstreamErrorEvent{event, nil})
	MarkOpsStreamError(c, "upstream_error", "turn one", 502)

	BeginOpsStreamTurn(c, 2)
	require.False(t, c.GetBool(OpsSkipPassthroughKey))
	require.Empty(t, c.GetString(OpsUpstreamErrorMessageKey))
	require.Empty(t, c.GetString(OpsUpstreamErrorDetailKey))
	require.Equal(t, 0, c.GetInt(OpsUpstreamStatusCodeKey))
	resetEvents, exists := c.Get(OpsUpstreamErrorsKey)
	require.True(t, exists)
	require.Empty(t, resetEvents)
	SetOpsUpstreamModel(c, "model-two")
	SetOpsUpstreamError(c, 503, "upstream two", "detail two")
	c.Set(OpsUpstreamErrorsKey, []*OpsUpstreamErrorEvent{&OpsUpstreamErrorEvent{UpstreamStatusCode: 503, Message: "event two"}})
	MarkOpsStreamError(c, "upstream_error", "turn two", 503)
	MarkOpsStreamError(c, "api_error", "same turn duplicate", 400)

	streamErrors := GetOpsStreamErrors(c)
	require.Len(t, streamErrors, 2)
	require.Equal(t, 1, streamErrors[0].Turn)
	require.Equal(t, int64(12), streamErrors[0].AccountID)
	require.Equal(t, "model-one", streamErrors[0].UpstreamModel)
	require.Equal(t, 502, streamErrors[0].UpstreamStatus)
	require.Equal(t, "upstream one", streamErrors[0].UpstreamMessage)
	require.Equal(t, "detail one", streamErrors[0].UpstreamDetail)
	require.Equal(t, "event one", streamErrors[0].UpstreamErrors[0].Message)
	require.Equal(t, 2, streamErrors[1].Turn)
	require.Equal(t, "turn two", streamErrors[1].Message)
	require.Equal(t, "model-two", streamErrors[1].UpstreamModel)
	require.Equal(t, 503, streamErrors[1].UpstreamErrors[0].UpstreamStatusCode)
	event.Message = "mutated"
	require.Equal(t, "event one", streamErrors[0].UpstreamErrors[0].Message)
	require.Len(t, GetOpsStreamErrors(c), 2)
}

func TestMarkOpsStreamErrorRetainsLast64WebSocketTurns(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest("GET", "/v1/responses", nil)
	SetOpenAIClientTransport(c, OpenAIClientTransportWS)
	for turn := 1; turn <= 65; turn++ {
		BeginOpsStreamTurn(c, turn)
		MarkOpsStreamError(c, "upstream_error", "turn", 502)
	}
	streamErrors := GetOpsStreamErrors(c)
	require.Len(t, streamErrors, 64)
	require.Equal(t, 2, streamErrors[0].Turn)
	require.Equal(t, 65, streamErrors[63].Turn)
	last, ok := GetOpsStreamError(c)
	require.True(t, ok)
	require.Equal(t, 65, last.Turn)
}

func TestSafeUpstreamURL(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{"strips query", "https://api.anthropic.com/v1/messages?beta=true", "https://api.anthropic.com/v1/messages"},
		{"strips fragment", "https://api.openai.com/v1/responses#frag", "https://api.openai.com/v1/responses"},
		{"strips both", "https://host/path?token=secret#x", "https://host/path"},
		{"no query or fragment", "https://host/path", "https://host/path"},
		{"empty string", "", ""},
		{"whitespace only", "  ", ""},
		{"query before fragment", "https://h/p?a=1#f", "https://h/p"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, safeUpstreamURL(tt.input))
		})
	}
}
