package service

import (
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/DR-lin-eng/sub2api-no2api/internal/platform/config"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestAntigravityCompatInvalidOutputAfterThinkingFailsStream(t *testing.T) {
	gin.SetMode(gin.TestMode)
	body := `data: {"response":{"responseId":"resp_bad","candidates":[{"content":{"parts":[{"thought":true,"text":"planning"}]}}]}}` + "\n\n" +
		`data: {"response":{"responseId":"resp_bad","candidates":[{"content":{"parts":[]},"finishReason":"MALFORMED_FUNCTION_CALL"}],"usageMetadata":{"promptTokenCount":8,"candidatesTokenCount":3}}}` + "\n\n"
	for _, path := range []string{"/v1/responses", "/v1/chat/completions"} {
		t.Run(path, func(t *testing.T) {
			svc := newAntigravityCompatService(config.GatewayConfig{MaxLineSize: defaultMaxLineSize}, nil)
			c, recorder := newAntigravityCompatContext(http.MethodPost, path, nil)
			resp := &http.Response{
				StatusCode: http.StatusOK,
				Header:     http.Header{"Content-Type": []string{"text/event-stream"}},
				Body:       io.NopCloser(strings.NewReader(body)),
			}

			var result *antigravityStreamResult
			var err error
			if path == "/v1/responses" {
				result, err = svc.handleResponsesStreamingFromAntigravity(c, resp, time.Now(), "gemini-3.1-pro-high")
			} else {
				result, err = svc.handleChatCompletionsStreamingFromAntigravity(c, resp, time.Now(), "gemini-3.1-pro-high", true)
			}

			require.Error(t, err)
			require.NotNil(t, result)
			require.NotNil(t, result.usage)
			require.EqualValues(t, 8, result.usage.InputTokens)
			require.EqualValues(t, 3, result.usage.OutputTokens)
			require.True(t, IsAntigravityCompatCommittedNoContent(err))
			require.True(t, IsResponseCommitted(c))
			out := recorder.Body.String()
			require.Contains(t, out, "upstream_invalid_output")
			require.NotContains(t, out, "response.completed")
			require.NotContains(t, out, "[DONE]")
		})
	}
}
