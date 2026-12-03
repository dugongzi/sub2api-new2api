package service

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/DR-lin-eng/sub2api-no2api/internal/platform/config"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestGrokStreamIdleSSEContract(t *testing.T) {
	const delta = `data: {"type":"response.output_text.delta","delta":"hi"}` + "\n\n"
	const completed = `data: {"type":"response.completed","response":{"id":"resp_ok","status":"completed","output":[]}}` + "\n\n"
	for _, tc := range []struct {
		name, stream, code, message string
		stall, failover             bool
	}{
		{name: "completed", stream: delta + completed},
		{name: "idle before output", stall: true, failover: true},
		{name: "idle after output", stream: delta, stall: true, code: "stream_timeout", message: "Upstream response stream timed out"},
		{name: "oversized line after output", stream: delta + "data: " + strings.Repeat("x", 128*1024) + "\n", code: "response_too_large", message: "Upstream response exceeded the size limit"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			svc := &OpenAIGatewayService{cfg: &config.Config{Gateway: config.GatewayConfig{StreamDataIntervalTimeout: 1, MaxLineSize: 64 * 1024}}}
			rec := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(rec)
			c.Request = httptest.NewRequest(http.MethodPost, "/v1/responses", nil)
			body := io.NopCloser(strings.NewReader(tc.stream))
			if tc.stall {
				reader, writer := io.Pipe()
				defer func() { _ = reader.Close() }()
				defer func() { _ = writer.Close() }()
				body = reader
				if tc.stream != "" {
					go func() { _, _ = io.WriteString(writer, tc.stream) }()
				}
			}
			resp := &http.Response{StatusCode: http.StatusOK, Header: make(http.Header), Body: body}
			_, err := svc.handleStreamingResponse(c.Request.Context(), resp, c, &Account{Platform: PlatformGrok, ID: 7}, time.Now(), "m", "m")
			wire := rec.Body.String()
			if tc.failover {
				var retry *UpstreamFailoverError
				require.ErrorAs(t, err, &retry)
				require.Equal(t, http.StatusBadGateway, retry.StatusCode)
				require.True(t, retry.RetryableOnSameAccount)
				require.Equal(t, 1, retry.SameAccountRetryMax)
				require.Empty(t, wire)
				require.False(t, IsResponseCommitted(c))
				return
			}
			require.Contains(t, wire, `"delta":"hi"`)
			if tc.code == "" {
				require.NoError(t, err)
				require.Contains(t, wire, `"type":"response.completed"`)
				require.NotContains(t, wire, "event: error")
				require.NotContains(t, wire, `"type":"error"`)
				return
			}
			require.Error(t, err)
			var retry *UpstreamFailoverError
			require.False(t, errors.As(err, &retry))
			require.True(t, IsResponseCommitted(c))
			require.Equal(t, 1, strings.Count(wire, `"type":"error"`))
			_, frame, found := strings.Cut(wire, "\n\nevent: error\ndata: ")
			require.True(t, found, wire)
			require.True(t, strings.HasSuffix(frame, "\n\n"))
			require.JSONEq(t, `{"type":"error","sequence_number":0,"code":"`+tc.code+`","message":"`+tc.message+`","param":null,"error":{"type":"upstream_error","code":"`+tc.code+`","message":"`+tc.code+`"}}`, frame)
		})
	}
}
