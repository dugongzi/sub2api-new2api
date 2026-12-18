//go:build unit

package service

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/DR-lin-eng/sub2api-no2api/internal/platform/config"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

const (
	preContentCreatedFrame = `data: {"type":"response.created","response":{"id":"resp_pre","object":"response","model":"gpt-5.4","status":"in_progress","output":[]}}` + "\n\n"
)

func newPreContentContext() (*httptest.ResponseRecorder, *gin.Context, []byte) {
	gin.SetMode(gin.TestMode)
	body := []byte(`{"model":"gpt-5.4","max_tokens":32,"messages":[{"role":"user","content":"hello"}],"stream":true}`)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest(http.MethodPost, "/v1/messages", bytes.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")
	return rec, c, body
}

func forwardPreContent(t *testing.T, cfg *config.Config, header http.Header, upstreamBody io.ReadCloser) (*httptest.ResponseRecorder, *gin.Context, error) {
	t.Helper()
	rec, c, body := newPreContentContext()
	if header == nil {
		header = http.Header{}
	}
	header.Set("Content-Type", "text/event-stream")
	upstream := &httpUpstreamRecorder{resp: &http.Response{StatusCode: http.StatusOK, Header: header, Body: upstreamBody}}
	svc := &OpenAIGatewayService{cfg: cfg, httpUpstream: upstream}
	_, err := svc.ForwardAsAnthropic(context.Background(), c, rawChatCompletionsTestAccount(), body, "", "")
	return rec, c, err
}

func TestForwardAsAnthropic_InterruptedAfterContent(t *testing.T) {
	const partial = preContentCreatedFrame + `data: {"type":"response.output_text.delta","delta":"partial"}` + "\n\n"
	for _, tc := range []struct {
		name, tail string
		readErr    error
		keepalive  int
	}{
		{"eof", "", io.EOF, 0},
		{"eof_with_keepalive", "", io.EOF, 15},
		{"done_without_terminal", "data: [DONE]\n\n", io.EOF, 0},
		{"done_with_keepalive", "data: [DONE]\n\n", io.EOF, 15},
		{"read_error", "", io.ErrUnexpectedEOF, 0},
		{"read_error_with_keepalive", "", io.ErrUnexpectedEOF, 15},
		{"upstream_canceled", "", context.Canceled, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := rawChatCompletionsTestConfig()
			cfg.Gateway.StreamKeepaliveInterval = tc.keepalive
			rec, _, err := forwardPreContent(t, cfg, nil, &errTailReader{data: []byte(partial + tc.tail), err: tc.readErr})
			if tc.readErr == io.EOF {
				require.ErrorContains(t, err, "missing terminal event")
			} else {
				require.ErrorIs(t, err, tc.readErr)
			}
			var failoverErr *UpstreamFailoverError
			require.False(t, errors.As(err, &failoverErr))
			require.Equal(t, http.StatusOK, rec.Code)
			before, last, ok := strings.Cut(rec.Body.String(), "\n\nevent: error\ndata: ")
			require.True(t, ok)
			require.Contains(t, before, `"text":"partial"`)
			require.NotContains(t, before, "event: message_stop")
			require.True(t, strings.HasSuffix(last, "\n\n"))
			require.JSONEq(t, `{"type":"error","error":{"type":"api_error","message":"Upstream stream interrupted"}}`, last)
		})
	}
}
