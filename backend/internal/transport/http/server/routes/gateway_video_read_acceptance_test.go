package routes

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/DR-lin-eng/sub2api-no2api/internal/application/service"
	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

func (h *videoRouteHarness) stageClip(t *testing.T) string {
	t.Helper()
	w := httptest.NewRecorder()
	h.router.ServeHTTP(w, buildMultipartMP4Request(t, "/v1/files", "sk-video-alice", routeTestMP4Bytes()))
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	id := gjson.Get(w.Body.String(), "id").String()
	require.NotEmpty(t, id)
	return id
}

func (h *videoRouteHarness) videoResponse(ctx context.Context, body string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(http.MethodPost, "/v1/responses", strings.NewReader(body)).WithContext(ctx)
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Authorization", "Bearer sk-video-alice")
	w := httptest.NewRecorder()
	h.router.ServeHTTP(w, request)
	return w
}

func videoServerInput(fileID string, stream bool) string {
	return fmt.Sprintf(`{"model":"gpt-5.4","stream":%t,"tools":[{"type":"video_read","execution":"server"}],"input":[{"type":"message","role":"user","content":[{"type":"input_text","text":"Verify frames."},{"type":"input_video_reference","execution":"server","file_id":%q}]}]}`, stream, fileID)
}

func TestGatewayVideoReadStagingDisabledOverridesOptIn(t *testing.T) {
	a := newOAuthVideoTestAccount(101, 1, nil)
	a.Extra = map[string]any{service.CodexVideoReadBridgeExtraKey: true}
	h := newVideoRouteHarness(t, true, service.PlatformOpenAI, []service.Account{a})
	key := h.apiKeyRepo.keys["sk-video-alice"]
	require.True(t, h.openAIGateway.IsCodexVideoReadBridgeEnabled(t.Context(), &a, key))
	h.cfg.Gateway.CodexVideoReadStagingDisabled = true
	require.False(t, h.openAIGateway.IsCodexVideoReadBridgeEnabled(t.Context(), &a, key))
	require.False(t, h.openAIGateway.IsCodexVideoReadBridgeEnabledForAPIKey(t.Context(), key))
	w := httptest.NewRecorder()
	h.router.ServeHTTP(w, buildMultipartMP4Request(t, "/v1/files", "sk-video-alice", routeTestMP4Bytes()))
	require.Equal(t, http.StatusNotFound, w.Code, w.Body.String())
	require.Empty(t, h.upstream.snapshot())
}

func TestGatewayVideoReadWrongInstanceAndColdRestart(t *testing.T) {
	node := func(t *testing.T) *videoRouteHarness {
		return newVideoRouteHarness(t, true, service.PlatformOpenAI, []service.Account{newOAuthVideoTestAccount(101, 1, nil)})
	}
	const childEnv = "SUB2API_VIDEO_TEST_STAGE_CHILD"
	const marker = "staged-file-id="
	if os.Getenv(childEnv) == "1" {
		origin := node(t)
		id := origin.stageClip(t)
		// The same credentials on another instance cannot resolve the local ID.
		other := node(t)
		missing := other.videoResponse(t.Context(), videoServerInput(id, false))
		require.Equal(t, http.StatusNotFound, missing.Code, missing.Body.String())
		require.Empty(t, other.upstream.snapshot())
		ok := origin.videoResponse(t.Context(), videoServerInput(id, false))
		require.Equal(t, http.StatusOK, ok.Code, ok.Body.String())
		require.Contains(t, ok.Body.String(), "Video verified")
		fmt.Println(marker + id)
		return
	}
	// Exit the staging process before trying the same ID in a fresh gateway.
	exe, err := os.Executable()
	require.NoError(t, err)
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, exe, "-test.run=^TestGatewayVideoReadWrongInstanceAndColdRestart$")
	cmd.Env = append(os.Environ(), childEnv+"=1")
	output, err := cmd.CombinedOutput()
	require.NoError(t, err, string(output))
	_, after, found := strings.Cut(string(output), marker)
	require.True(t, found, string(output))
	idLine, _, _ := strings.Cut(after, "\n")
	oldID := strings.TrimSpace(idLine)
	require.True(t, strings.HasPrefix(oldID, "file-"))
	fresh := node(t)
	missing := fresh.videoResponse(t.Context(), videoServerInput(oldID, false))
	require.Equal(t, http.StatusNotFound, missing.Code, missing.Body.String())
	require.Empty(t, fresh.upstream.snapshot())
	replacement := fresh.stageClip(t)
	require.NotEqual(t, oldID, replacement)
	// Hosted video accepts non-streaming requests; only its internal turns use SSE.
	bad := fresh.videoResponse(t.Context(), videoServerInput(replacement, true))
	require.Equal(t, http.StatusBadRequest, bad.Code, bad.Body.String())
	require.Empty(t, fresh.upstream.snapshot())
	w := fresh.videoResponse(t.Context(), videoServerInput(replacement, false))
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	require.Contains(t, w.Body.String(), "Video verified")

}

func TestGatewayVideoReadClientNativeJSONAndSSE(t *testing.T) {
	for _, stream := range []bool{false, true} {
		t.Run(fmt.Sprintf("stream=%t", stream), func(t *testing.T) {
			account := newOAuthVideoTestAccount(102, 1, nil)
			account.Type = service.AccountTypeAPIKey
			account.Credentials = map[string]any{"api_key": "test-upstream-key"}
			h := newVideoRouteHarness(t, false, service.PlatformOpenAI, []service.Account{newOAuthVideoTestAccount(101, 1, nil), account})
			h.cfg.Gateway.CodexVideoReadStagingDisabled = true
			const reply = `{"id":"resp_client","object":"response","status":"completed","model":"gpt-5.4","output":[{"type":"message","role":"assistant","content":[{"type":"output_text","text":"clip reviewed"}]}],"usage":{"input_tokens":12,"output_tokens":3}}`
			h.upstream.customReply = func(_ int64, _ *http.Request, _ []byte) *http.Response {
				payload, contentType := reply, "application/json"
				if stream {
					payload = "event: response.completed\ndata: " + `{"type":"response.completed","response":` + reply + "}\n\n"
					contentType = "text/event-stream"
				}
				return &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": {contentType}}, Body: io.NopCloser(strings.NewReader(payload))}
			}
			body := fmt.Sprintf(`{"model":"gpt-5.4","stream":%t,"tools":[{"type":"video_read","execution":"client"}],"input":[{"type":"message","role":"user","content":[{"type":"input_video_reference","execution":"client","video_id":"clip"}]},{"type":"video_read_call_output","execution":"client","call_id":"call_1","output":{"frames":[{"timestamp_seconds":0,"image_url":"data:image/jpeg;base64,AA=="}]}}]}`, stream)
			bad := h.videoResponse(t.Context(), strings.Replace(body, "video_id", "file_id", 1))
			require.Equal(t, http.StatusBadRequest, bad.Code, bad.Body.String())
			const frame = `{"timestamp_seconds":0,"image_url":"data:image/jpeg;base64,AA=="}`
			oversized := strings.Replace(body, frame, strings.Repeat(frame+",", 64)+frame, 1)
			bad = h.videoResponse(t.Context(), oversized)
			require.Equal(t, http.StatusBadRequest, bad.Code, bad.Body.String())
			require.Contains(t, bad.Body.String(), "64")
			require.Empty(t, h.upstream.snapshot())
			w := h.videoResponse(t.Context(), body)
			require.Equal(t, http.StatusOK, w.Code, w.Body.String())
			calls := h.upstream.snapshot()
			require.Len(t, calls, 1)
			require.Equal(t, int64(102), calls[0].accountID)
			require.True(t, strings.HasSuffix(calls[0].url, "/responses"))
			require.Equal(t, "clip", gjson.GetBytes(calls[0].body, "input.0.content.0.video_id").String())
			require.Equal(t, "data:image/jpeg;base64,AA==", gjson.GetBytes(calls[0].body, "input.1.output.frames.0.image_url").String())
			if stream {
				require.Contains(t, w.Header().Get("Content-Type"), "text/event-stream")
				require.Contains(t, w.Body.String(), "response.completed")
			} else {
				require.Equal(t, "resp_client", gjson.Get(w.Body.String(), "id").String())
			}
			require.Contains(t, w.Body.String(), "clip reviewed")
		})
	}
}

type videoRouteLedger struct {
	service.UsageBillingRepository
	mu      sync.Mutex
	balance float64
	charges []service.UsageBillingCommand
}

// Apply every call without deduplication so a second settlement is observable.
func (l *videoRouteLedger) Apply(_ context.Context, cmd *service.UsageBillingCommand) (*service.UsageBillingApplyResult, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.charges = append(l.charges, *cmd)
	l.balance -= cmd.BalanceCost
	return &service.UsageBillingApplyResult{Applied: true, Deferred: true}, nil
}

func TestGatewayVideoReadDisconnectSettlesOnceAndReleases(t *testing.T) {
	ledger := &videoRouteLedger{balance: 50}
	h := newVideoRouteHarness(t, true, service.PlatformOpenAI, []service.Account{newOAuthVideoTestAccount(101, 1, nil)}, videoRouteOptions{usageBilling: ledger})
	h.cfg.Billing.InflightReservation.Enabled = true
	h.cfg.Billing.InflightReservation.DefaultMaxTokens = 8192
	h.cfg.Billing.InflightReservation.MaxInputTokens = 200000
	h.cfg.Billing.InflightReservation.MaxOutputTokens = 128000
	id := h.stageClip(t)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	started := make(chan struct{}, 1)
	finish := make(chan struct{})
	var once sync.Once
	unblock := func() { once.Do(func() { close(finish) }) }
	defer unblock()
	h.upstream.customReply = func(_ int64, req *http.Request, _ []byte) *http.Response {
		if !strings.Contains(req.URL.Path, "/codex/responses") {
			return nil
		}
		reader, writer := io.Pipe()
		go func() {
			defer func() { _ = writer.Close() }()
			if _, err := io.WriteString(writer, "data: {\"type\":\"response.created\"}\n\n"); err != nil {
				return
			}
			select {
			case started <- struct{}{}:
			case <-req.Context().Done():
				return
			}
			select {
			case <-finish:
			case <-req.Context().Done():
				return
			}
			_, _ = io.WriteString(writer, "data: "+`{"type":"response.completed","response":{"id":"resp_drained","object":"response","status":"completed","model":"gpt-5.4","output":[{"id":"fc_1","type":"function_call","call_id":"call_1","name":"video_read","arguments":"{\"start\":0,\"end\":1,\"fps\":1}"}],"usage":{"input_tokens":210,"output_tokens":25,"total_tokens":235}}}`+"\n\n")
		}()
		return &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": {"text/event-stream"}}, Body: reader}
	}
	done := make(chan struct{})
	go func() { defer close(done); h.videoResponse(ctx, videoServerInput(id, false)) }()
	select {
	case <-started:
	case <-done:
		t.Fatal("handler exited before first inference")
	case <-time.After(5 * time.Second):
		t.Fatal("inference did not start")
	}
	h.billingRaw.mu.Lock()
	reserved, n := h.billingRaw.lastReserved, len(h.billingRaw.inflight[901])
	h.billingRaw.mu.Unlock()
	require.Positive(t, reserved)
	require.Equal(t, 1, n)
	cancel()
	unblock()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("handler did not finish after disconnect")
	}
	require.Eventually(t, func() bool {
		h.billingRaw.mu.Lock()
		defer h.billingRaw.mu.Unlock()
		return len(h.billingRaw.inflight[901]) == 0
	}, 3*time.Second, 10*time.Millisecond)
	h.billingRaw.mu.Lock()
	releases := h.billingRaw.releases
	h.billingRaw.mu.Unlock()
	require.Equal(t, 1, releases)
	h.concurrencyRaw.mu.Lock()
	slots := len(h.concurrencyRaw.userSlots[901])
	h.concurrencyRaw.mu.Unlock()
	require.Zero(t, slots)
	calls := 0
	for _, call := range h.upstream.snapshot() {
		require.NotContains(t, call.url, "/ps/mcp")
		if strings.Contains(call.url, "/codex/responses") {
			calls++
		}
	}
	require.Equal(t, 1, calls)
	ledger.mu.Lock()
	defer ledger.mu.Unlock()
	require.Len(t, ledger.charges, 1)
	charge := ledger.charges[0]
	require.NotEmpty(t, charge.RequestID)
	require.Equal(t, int64(901), charge.UserID)
	require.Equal(t, int64(801), charge.APIKeyID)
	require.Equal(t, int64(101), charge.AccountID)
	require.Equal(t, 210, charge.InputTokens)
	require.Equal(t, 25, charge.OutputTokens)
	require.InDelta(t, 210*2.5e-6+25*15e-6, charge.BalanceCost, 1e-12)
	require.InDelta(t, 50-charge.BalanceCost, ledger.balance, 1e-12)
}
