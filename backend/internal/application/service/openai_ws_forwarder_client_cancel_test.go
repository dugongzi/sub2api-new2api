package service

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/DR-lin-eng/sub2api-no2api/internal/platform/config"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type wsCancelOnWrite struct {
	*httptest.ResponseRecorder
	cancel context.CancelFunc
}

func (w *wsCancelOnWrite) Write(p []byte) (int, error) {
	w.cancel()
	return w.ResponseRecorder.Write(p)
}

func wsDrainService(t *testing.T, conn *openAIWSCaptureConn) (*OpenAIGatewayService, *openAIWSCaptureDialer, *Account) {
	t.Helper()
	cfg := &config.Config{}
	ws := &cfg.Gateway.OpenAIWS
	ws.Enabled, ws.APIKeyEnabled, ws.ResponsesWebsocketsV2 = true, true, true
	ws.MaxConnsPerAccount, ws.MaxIdlePerAccount, ws.QueueLimitPerConn = 1, 1, 8
	ws.DialTimeoutSeconds, ws.ReadTimeoutSeconds, ws.WriteTimeoutSeconds = 3, 5, 3
	dialer := &openAIWSCaptureDialer{conn: conn}
	pool := newOpenAIWSConnPool(cfg)
	pool.setClientDialerForTest(dialer)
	t.Cleanup(pool.Close)
	svc := &OpenAIGatewayService{
		cfg: cfg, httpUpstream: &httpUpstreamRecorder{}, cache: &stubGatewayCache{},
		openaiWSResolver: NewOpenAIWSProtocolResolver(cfg), toolCorrector: NewCodexToolCorrector(), openaiWSPool: pool,
	}
	account := &Account{
		ID: 9101, Name: "ws-client-disconnect", Platform: PlatformOpenAI, Type: AccountTypeAPIKey,
		Status: StatusActive, Schedulable: true, Concurrency: 1,
		Credentials: map[string]any{"api_key": "sk-test"},
		Extra:       map[string]any{"responses_websockets_v2_enabled": true},
	}
	return svc, dialer, account
}

func TestForwardOpenAIWSV2_ClientCancellationAfterWrite(t *testing.T) {
	for _, terminal := range []bool{true, false} {
		ctx, cancel := context.WithCancel(t.Context())
		writer := &wsCancelOnWrite{ResponseRecorder: httptest.NewRecorder(), cancel: cancel}
		c, _ := gin.CreateTestContext(writer)
		c.Request = httptest.NewRequestWithContext(ctx, http.MethodPost, "/v1/responses", nil)
		conn := &openAIWSCaptureConn{events: [][]byte{
			[]byte(`{"type":"response.created","response":{"id":"resp_cancel_1","model":"gpt-5.5"}}`),
			[]byte(`{"type":"response.output_text.delta","delta":"partial"}`),
		}}
		if terminal {
			conn.events = append(conn.events, []byte(`{"type":"response.completed","response":{"id":"resp_cancel_1","model":"gpt-5.5","usage":{"input_tokens":3,"output_tokens":5}}}`))
		}
		svc, dialer, account := wsDrainService(t, conn)
		result, err := svc.Forward(ctx, c, account, []byte(`{"model":"gpt-5.5","stream":true,"input":"hello"}`))
		cancel()
		require.NotNil(t, result)
		require.True(t, result.ClientDisconnect)
		require.Equal(t, "resp_cancel_1", result.RequestID)
		require.Equal(t, 1, dialer.DialCount())
		require.NotContains(t, writer.Body.String(), "response.failed")
		require.NotContains(t, writer.Body.String(), "response.completed")
		if terminal {
			require.NoError(t, err)
			require.Equal(t, 3, result.Usage.InputTokens)
			require.Equal(t, 5, result.Usage.OutputTokens)
		} else {
			require.ErrorIs(t, err, context.Canceled)
			var failover *UpstreamFailoverError
			require.False(t, errors.As(err, &failover))
		}
	}
}

func TestForwardOpenAIWSV2_ClientCancellationDuringRead(t *testing.T) {
	for _, tc := range []struct {
		name  string
		body  string
		frame string
		delay time.Duration
	}{
		{"first output timeout", `{"model":"gpt-5.5","stream":true,"input":"hi"}`, `{"type":"response.completed","response":{"id":"resp_cancel_2","usage":{"input_tokens":7,"output_tokens":2}}}`, 1300 * time.Millisecond},
		{"failed", `{"model":"gpt-5.5","stream":true,"input":"hi"}`, `{"type":"response.failed","response":{"id":"resp_cancel_2","status":"failed","error":{"type":"server_error","message":"Upstream request failed"},"usage":{"input_tokens":7,"output_tokens":2}}}`, 0},
		{"non-stream", `{"model":"gpt-5.5","stream":false,"input":"hi"}`, `{"type":"response.completed","response":{"id":"resp_cancel_2","usage":{"input_tokens":7,"output_tokens":2}}}`, 0},
		{"partial image", `{"model":"gpt-5.4","stream":false,"input":"draw","tools":[{"type":"image_generation","model":"gpt-image-2","size":"1024x1024"}],"tool_choice":{"type":"image_generation"}}`, `{"type":"response.output_item.done","item":{"id":"ig_1","type":"image_generation_call","status":"completed","result":"final-image"}}`, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			rec := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(rec)
			c.Request = httptest.NewRequestWithContext(ctx, http.MethodPost, "/v1/responses", nil)
			groupID := int64(1010)
			c.Set("api_key", &APIKey{GroupID: &groupID, Group: &Group{ID: groupID, AllowImageGeneration: true}})
			started, release := make(chan struct{}), make(chan struct{})
			conn := &openAIWSCaptureConn{
				events:      [][]byte{[]byte(`{"type":"response.created","response":{"id":"resp_cancel_2"}}`), []byte(tc.frame)},
				readWaiting: []chan struct{}{nil, started},
				readGates:   []<-chan struct{}{nil, release},
				readDelays:  []time.Duration{0, tc.delay},
			}
			svc, dialer, account := wsDrainService(t, conn)
			svc.cfg.Gateway.OpenAIFirstOutputTimeoutSeconds = 1
			go func() {
				select {
				case <-started:
					cancel()
				case <-ctx.Done():
				}
				close(release)
			}()
			result, err := svc.Forward(ctx, c, account, []byte(tc.body))
			require.NotNil(t, result)
			require.True(t, result.ClientDisconnect)
			require.Empty(t, rec.Body.String())
			require.Equal(t, 1, dialer.DialCount())
			if tc.name == "partial image" {
				require.ErrorIs(t, err, context.Canceled)
				require.Equal(t, 1, result.ImageCount)
				require.Equal(t, "1K", result.ImageSize)
				require.Equal(t, "gpt-image-2", result.BillingModel)
				return
			}
			require.NoError(t, err)
			require.Equal(t, 7, result.Usage.InputTokens)
			require.Equal(t, 2, result.Usage.OutputTokens)
			if tc.name == "failed" {
				require.Equal(t, "response.failed", result.UpstreamTerminalEvent)
				require.False(t, result.SucceededForScheduling())
			}
		})
	}
}

func TestOpenAIWSUsageDrainBound(t *testing.T) {
	parent, cancel := context.WithCancel(t.Context())
	drain := newOpenAIWSUsageDrain(parent, 80*time.Millisecond)
	defer drain.close()
	start := time.Now()
	cancel()
	require.NoError(t, drain.ctx.Err())
	select {
	case <-drain.ctx.Done():
		require.GreaterOrEqual(t, time.Since(start), 80*time.Millisecond)
	case <-time.After(2 * time.Second):
		t.Fatal("in-flight read did not terminate within drain budget")
	}
	deadline, stop := context.WithTimeout(t.Context(), 20*time.Millisecond)
	defer stop()
	limited := newOpenAIWSUsageDrain(deadline, time.Second)
	defer limited.close()
	<-limited.ctx.Done()
	require.ErrorIs(t, limited.ctx.Err(), context.DeadlineExceeded)
}
