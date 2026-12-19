package service

import (
	"context"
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

func TestOpenAIMessageOnlyCapacityShedIsRequestScoped(t *testing.T) {
	body := []byte(`{"error":{"message":"Our servers are currently overloaded. Please try again later."}}`)
	failoverErr := newOpenAIUpstreamFailoverError(
		http.StatusBadGateway,
		http.Header{"X-Request-Id": []string{"rid-message-only"}},
		body,
		"",
		false,
	)

	require.True(t, isOpenAITransientProcessingError(http.StatusBadGateway, "", body))
	require.True(t, failoverErr.RetryableOnSameAccount)
	require.Equal(t, GatewayFailureScopeRequest, failoverErr.Scope)
	require.False(t, failoverErr.ShouldReportAccountScheduleFailure())
	(&GatewayService{}).TempUnscheduleRetryableError(context.Background(), 1, failoverErr)
}

func TestOpenAIStreamMetadataAndMessageOnlyCapacityShedFailOverBeforeOutput(t *testing.T) {
	gin.SetMode(gin.TestMode)
	largeMetadata := strings.Repeat("x", openAIPassthroughPreOutputBufferLimit+1024)
	stream := strings.Join([]string{
		`data: {"type":"response.created","response":{"id":"resp_1","metadata":{"padding":"` + largeMetadata + `"}}}`,
		"",
		`data: {"type":"response.output_item.added","item":{"type":"reasoning","summary":[]}}`,
		"",
		`data: {"type":"error","error":{"type":"service_unavailable_error","message":"Our servers are currently overloaded. Please try again later."}}`,
		"",
	}, "\n")

	tests := []struct {
		name string
		run  func(*OpenAIGatewayService, *gin.Context, *http.Response, *Account) error
	}{
		{
			name: "native",
			run: func(svc *OpenAIGatewayService, c *gin.Context, resp *http.Response, account *Account) error {
				_, err := svc.handleStreamingResponse(c.Request.Context(), resp, c, account, time.Now(), "model", "model")
				return err
			},
		},
		{
			name: "passthrough",
			run: func(svc *OpenAIGatewayService, c *gin.Context, resp *http.Response, account *Account) error {
				_, err := svc.handleStreamingResponsePassthrough(c.Request.Context(), resp, c, account, time.Now(), "model", "model")
				return err
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := &OpenAIGatewayService{cfg: &config.Config{Gateway: config.GatewayConfig{MaxLineSize: defaultMaxLineSize}}}
			recorder := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(recorder)
			c.Request = httptest.NewRequest(http.MethodPost, "/v1/responses", nil)
			resp := &http.Response{
				StatusCode: http.StatusOK,
				Header:     http.Header{"X-Request-Id": []string{"rid-capacity"}},
				Body:       io.NopCloser(strings.NewReader(stream)),
			}
			account := &Account{ID: 1, Platform: PlatformOpenAI, Type: AccountTypeOAuth, Name: "capacity"}

			err := tt.run(svc, c, resp, account)
			var failoverErr *UpstreamFailoverError
			require.ErrorAs(t, err, &failoverErr)
			require.True(t, failoverErr.RetryableOnSameAccount)
			require.Equal(t, GatewayFailureScopeRequest, failoverErr.Scope)
			require.False(t, c.Writer.Written())
			require.Empty(t, recorder.Body.String())
		})
	}
}

// 真实降载序列里上游可能只推 event: error 就直接断流。该帧在 Codex 账号上会被
// 抑制并在 EOF 合成 response.failed，在 API-key 账号上则原样转发；两种情况下
// 都必须留下 stream_failed_after_output 运维记录，且保留原始错误体。
func TestOpenAIStreamBareErrorAfterOutputIsRecorded(t *testing.T) {
	gin.SetMode(gin.TestMode)
	stream := strings.Join([]string{
		"event: response.created",
		`data: {"type":"response.created","response":{"id":"resp_bare_capacity"}}`,
		"",
		"event: response.output_text.delta",
		`data: {"type":"response.output_text.delta","delta":"partial"}`,
		"",
		"event: error",
		`data: {"type":"error","error":{"type":"invalid_request_error","message":"Selected model is at capacity. Please try a different model."},"sequence_number":2}`,
		"",
	}, "\n")

	tests := []struct {
		name        string
		passthrough bool
		accountType string
	}{
		{name: "native OAuth records forwarded error", accountType: AccountTypeOAuth},
		{name: "passthrough OAuth records forwarded error", passthrough: true, accountType: AccountTypeOAuth},
		// API-key accounts do not use the Codex terminal synthesis; the bare error
		// frame is forwarded as-is and has to be recorded when it is seen.
		{name: "native API key records forwarded error", accountType: AccountTypeAPIKey},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := &OpenAIGatewayService{cfg: &config.Config{Gateway: config.GatewayConfig{MaxLineSize: defaultMaxLineSize}}}
			rec := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(rec)
			c.Request = httptest.NewRequest(http.MethodPost, "/v1/responses", nil)
			resp := &http.Response{
				StatusCode: http.StatusOK,
				Body:       io.NopCloser(strings.NewReader(stream)),
				Header:     http.Header{"X-Request-Id": []string{"rid-bare-capacity-after-output"}},
			}
			account := &Account{ID: 42, Platform: PlatformOpenAI, Type: tt.accountType, Name: "codex-account"}

			var err error
			if tt.passthrough {
				_, err = svc.handleStreamingResponsePassthrough(c.Request.Context(), resp, c, account, time.Now(), "gpt-5.6-terra", "gpt-5.6-terra")
			} else {
				_, err = svc.handleStreamingResponse(c.Request.Context(), resp, c, account, time.Now(), "gpt-5.6-terra", "gpt-5.6-terra")
			}

			require.Error(t, err)
			var failoverErr *UpstreamFailoverError
			require.False(t, errors.As(err, &failoverErr), "post-output failures must not fail over")
			body := rec.Body.String()
			require.Contains(t, body, "partial")
			// The gateway masks capacity details on the client wire and records them in Ops.
			require.Equal(t, 1, strings.Count(body, "event: response.failed"))
			require.Contains(t, body, `"code":"server_error"`)
			require.Contains(t, body, openAIReplayUnsafeTransientFailureMessage)
			require.NotContains(t, body, "event: response.completed")
			require.NotContains(t, body, "Selected model is at capacity")
			rawEvents, ok := c.Get(OpsUpstreamErrorsKey)
			require.True(t, ok)
			events, ok := rawEvents.([]*OpsUpstreamErrorEvent)
			require.True(t, ok)
			require.Len(t, events, 1, "one post-output failure must produce exactly one ops record")
			event := events[0]
			require.Equal(t, "stream_failed_after_output", event.Kind)
			require.Equal(t, "rid-bare-capacity-after-output", event.UpstreamRequestID)
			require.Equal(t, int64(42), event.AccountID)
			require.Equal(t, http.StatusBadGateway, event.UpstreamStatusCode)
			require.Contains(t, event.Message, "Selected model is at capacity")
		})
	}
}

func TestProxyOpenAIWSHTTPBridgeTurnStagesMetadataBeforeMessageOnlyCapacityShed(t *testing.T) {
	gin.SetMode(gin.TestMode)
	body := strings.Join([]string{
		`data: {"type":"response.created","response":{"id":"resp_shed"}}`,
		"",
		`data: {"type":"response.in_progress","response":{"id":"resp_shed"}}`,
		"",
		`data: {"type":"response.failed","response":{"id":"resp_shed","status":"failed","error":{"message":"Our servers are currently overloaded. Please try again later."}}}`,
		"",
	}, "\n")
	upstream := &httpUpstreamRecorder{resp: &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{"X-Request-Id": []string{"rid-ws-capacity"}},
		Body:       io.NopCloser(strings.NewReader(body)),
	}}
	svc := &OpenAIGatewayService{cfg: &config.Config{}, httpUpstream: upstream}
	account := &Account{ID: 2, Platform: PlatformOpenAI, Type: AccountTypeOAuth, Concurrency: 1}
	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	c.Request = httptest.NewRequest(http.MethodGet, "/v1/responses", nil)
	payload := []byte(`{"type":"response.create","model":"gpt-5","input":"hi"}`)
	var writes [][]byte

	result, err := svc.proxyOpenAIWSHTTPBridgeTurn(
		context.Background(), c, account, "sk-test", payload, len(payload),
		"gpt-5", "", "", "", "", 1,
		func(message []byte) error {
			writes = append(writes, append([]byte(nil), message...))
			return nil
		},
	)

	require.Nil(t, result)
	var failoverErr *UpstreamFailoverError
	require.True(t, errors.As(err, &failoverErr))
	require.True(t, failoverErr.RetryableOnSameAccount)
	require.Equal(t, GatewayFailureScopeRequest, failoverErr.Scope)
	require.Empty(t, writes)
}
