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
	"sync"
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

type cancelOnFirstWriteResponseWriter struct {
	mu     sync.Mutex
	header http.Header
	body   bytes.Buffer
	cancel context.CancelFunc
	writes int
	status int
}

func (w *cancelOnFirstWriteResponseWriter) Header() http.Header {
	if w.header == nil {
		w.header = make(http.Header)
	}
	return w.header
}

func (w *cancelOnFirstWriteResponseWriter) WriteHeader(status int) {
	w.status = status
}

func (w *cancelOnFirstWriteResponseWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.writes == 0 && w.cancel != nil {
		w.cancel()
	}
	w.writes++
	return w.body.Write(p)
}

func (w *cancelOnFirstWriteResponseWriter) Flush() {}

func TestForwardAsAnthropic_InterruptedAfterClientCancel(t *testing.T) {
	_, _, body := newPreContentContext()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	writer := &cancelOnFirstWriteResponseWriter{cancel: cancel}
	c, _ := gin.CreateTestContext(writer)
	c.Request = httptest.NewRequestWithContext(ctx, http.MethodPost, "/v1/messages", bytes.NewReader(body))
	stream := preContentCreatedFrame + `data: {"type":"response.output_text.delta","delta":"partial"}` + "\n\n"
	upstream := &httpUpstreamRecorder{resp: &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{"Content-Type": {"text/event-stream"}},
		Body:       &errTailReader{data: []byte(stream), err: io.ErrUnexpectedEOF},
	}}
	svc := &OpenAIGatewayService{cfg: rawChatCompletionsTestConfig(), httpUpstream: upstream}
	_, err := svc.ForwardAsAnthropic(ctx, c, rawChatCompletionsTestAccount(), body, "", "")
	require.ErrorIs(t, err, io.ErrUnexpectedEOF)
	require.ErrorIs(t, ctx.Err(), context.Canceled)
	require.Contains(t, writer.body.String(), `"text":"partial"`)
	require.NotContains(t, writer.body.String(), "event: error")
	require.Zero(t, c.GetInt(OpsUpstreamStatusCodeKey))
	events, _ := c.Get(OpsUpstreamErrorsKey)
	require.Empty(t, events)
}
