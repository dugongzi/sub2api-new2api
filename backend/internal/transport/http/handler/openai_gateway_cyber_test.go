package handler

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/DR-lin-eng/sub2api-no2api/internal/application/service"
	"github.com/DR-lin-eng/sub2api-no2api/internal/modules/securityaudit"
	"github.com/DR-lin-eng/sub2api-no2api/internal/platform/config"
	"github.com/DR-lin-eng/sub2api-no2api/internal/transport/http/server/middleware"
	coderws "github.com/coder/websocket"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

// newTestGinContext builds a bare gin.Context backed by an httptest recorder.
func newTestGinContext() *gin.Context {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	return c
}

// TestRecordCyberPolicyIfMarked_NoMark verifies that when no cyber mark is set,
// the function returns immediately and does NOT set the recorded flag.
func TestRecordCyberPolicyIfMarked_NoMark(t *testing.T) {
	c := newTestGinContext()
	h := &OpenAIGatewayHandler{}

	h.recordCyberPolicyIfMarked(c, nil, nil, nil, "gpt-5", true, nil, service.ChannelUsageFields{}, "")

	// Flag must NOT be set when there was no mark.
	require.False(t, c.GetBool(cyberPolicyRecordedKey),
		"cyberPolicyRecordedKey must remain false when no cyber mark is present")
}

// TestRecordCyberPolicyIfMarked_WithMark verifies that:
//  1. When a cyber mark is present, the recorded flag is set (guard activated).
//  2. A second call is a no-op (idempotent guard).
//  3. Nil services do not panic.
func TestRecordCyberPolicyIfMarked_WithMark(t *testing.T) {
	c := newTestGinContext()
	service.MarkOpsCyberPolicy(c, service.CyberPolicyMark{
		Message:        "flagged",
		Body:           `{"error":{"code":"cyber_policy"}}`,
		UpstreamStatus: 400,
	})

	h := &OpenAIGatewayHandler{} // nil services — must not panic

	// First call: should set the flag.
	require.NotPanics(t, func() {
		h.recordCyberPolicyIfMarked(c, nil, nil, nil, "gpt-5", true, nil, service.ChannelUsageFields{}, "")
	})
	require.True(t, c.GetBool(cyberPolicyRecordedKey),
		"cyberPolicyRecordedKey must be true after first call with a mark")

	// Second call: flag already set — must be a no-op (idempotent).
	require.NotPanics(t, func() {
		h.recordCyberPolicyIfMarked(c, nil, nil, nil, "gpt-5", false, nil, service.ChannelUsageFields{}, "")
	})
	// Flag should still be true (not toggled or cleared).
	require.True(t, c.GetBool(cyberPolicyRecordedKey),
		"cyberPolicyRecordedKey must remain true after second call (guard)")
}

// TestRecordCyberPolicyIfMarked_ForwardSuccessSkipsUsageLog verifies the semantic:
// when forwardErrored=false the function still sets the guard flag (mark present),
// but the cyber usage row is NOT requested (only RecordCyberPolicyEvent fires).
// Since services are nil here we only verify the guard flag and no panic.
func TestRecordCyberPolicyIfMarked_ForwardSuccessSkipsUsageLog(t *testing.T) {
	c := newTestGinContext()
	service.MarkOpsCyberPolicy(c, service.CyberPolicyMark{
		Message:        "flagged",
		UpstreamStatus: 200,
	})

	h := &OpenAIGatewayHandler{}

	require.NotPanics(t, func() {
		h.recordCyberPolicyIfMarked(c, nil, nil, nil, "gpt-5", false /* forwardErrored=false */, nil, service.ChannelUsageFields{}, "")
	})
	require.True(t, c.GetBool(cyberPolicyRecordedKey))
}

// TestClearCyberPolicyTurnState verifies F1 at the handler level: after a turn
// is finalized, both the mark and the recorded guard are reset so the next WS
// turn detects/records independently.
func TestClearCyberPolicyTurnState(t *testing.T) {
	c := newTestGinContext()
	h := &OpenAIGatewayHandler{}

	service.MarkOpsCyberPolicy(c, service.CyberPolicyMark{Message: "turn1", UpstreamStatus: 200})
	h.recordCyberPolicyIfMarked(c, nil, nil, nil, "gpt-5", false, nil, service.ChannelUsageFields{}, "")
	require.True(t, c.GetBool(cyberPolicyRecordedKey))

	clearCyberPolicyTurnState(c)
	require.Nil(t, service.GetOpsCyberPolicy(c))
	require.False(t, c.GetBool(cyberPolicyRecordedKey))

	// turn2: a fresh cyber hit must be recordable again.
	service.MarkOpsCyberPolicy(c, service.CyberPolicyMark{Message: "turn2", UpstreamStatus: 200})
	h.recordCyberPolicyIfMarked(c, nil, nil, nil, "gpt-5", false, nil, service.ChannelUsageFields{}, "")
	require.True(t, c.GetBool(cyberPolicyRecordedKey))
	require.Equal(t, "turn2", service.GetOpsCyberPolicy(c).Message)
}

// TestBuildCyberSessionBlockedOpsEntry verifies the locally-rejected request is
// auditable: 403 / phase=request / type=cyber_policy_session_blocked — distinct
// from upstream cyber_policy hits, and it must NOT touch moderation/violation.
func TestBuildCyberSessionBlockedOpsEntry(t *testing.T) {
	entry := buildCyberSessionBlockedOpsEntry(cyberPolicyOpsErrorMeta{
		RequestID: "req-9", Model: "gpt-5", RequestPath: "/openai/v1/responses",
	})
	require.Equal(t, 403, entry.StatusCode)
	require.Equal(t, "cyber_policy_session_blocked", entry.ErrorType)
	require.Equal(t, "request", entry.ErrorPhase)
	require.True(t, entry.IsBusinessLimited)
	require.Equal(t, "gateway_local", entry.ErrorSource)
	require.Equal(t, "platform", entry.ErrorOwner)
	require.Empty(t, entry.ErrorBody, "no session block key → ErrorBody must be empty")

	entryWithKey := buildCyberSessionBlockedOpsEntry(cyberPolicyOpsErrorMeta{
		RequestID: "req-9", Model: "gpt-5", RequestPath: "/openai/v1/responses",
		SessionBlockKey: "abc123",
	})
	require.Equal(t, "session_block_key=abc123", entryWithKey.ErrorBody)
}

// TestRejectIfCyberSessionBlocked_FailOpen verifies fail-open paths: nil handler
// services, no explicit session signal, and (implicitly) disabled switch all
// pass the request through.
func TestRejectIfCyberSessionBlocked_FailOpen(t *testing.T) {
	c := newTestGinContext()
	c.Request = httptest.NewRequest("POST", "/openai/v1/responses", strings.NewReader(`{}`))

	h := &OpenAIGatewayHandler{}
	require.False(t, h.rejectIfCyberSessionBlocked(c, nil, []byte(`{}`), "gpt-5", cyberBlockFormatResponses), "nil apiKey → pass")

	h2 := &OpenAIGatewayHandler{gatewayService: nil}
	key := &service.APIKey{ID: 1}
	require.False(t, h2.rejectIfCyberSessionBlocked(c, key, []byte(`{}`), "gpt-5", cyberBlockFormatResponses), "nil gateway service → pass")
}

// TestRecordCyberPolicyIfMarked_BlockKeyPlumbed verifies the 6th param is
// accepted and a non-empty key with nil gateway service does not panic
// (write-side guards live in the service layer).
func TestRecordCyberPolicyIfMarked_BlockKeyPlumbed(t *testing.T) {
	c := newTestGinContext()
	service.MarkOpsCyberPolicy(c, service.CyberPolicyMark{Message: "x", UpstreamStatus: 400})
	h := &OpenAIGatewayHandler{}
	require.NotPanics(t, func() {
		h.recordCyberPolicyIfMarked(c, nil, nil, nil, "gpt-5", true, []byte("deadbeef"), service.ChannelUsageFields{}, "")
	})
}

// TestBuildCyberPolicyOpsErrorEntry_StatusCode verifies F6: the ops error log
// records the status the codex client actually received (400 non-stream / 200 stream),
// not a hardcoded 403.
func TestBuildCyberPolicyOpsErrorEntry_StatusCode(t *testing.T) {
	for _, tc := range []struct {
		name           string
		upstreamStatus int
	}{
		{"non_stream_400", 400},
		{"stream_200", 200},
		{"zero_value", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			mark := &service.CyberPolicyMark{
				Code:           "cyber_policy",
				Message:        "blocked",
				UpstreamStatus: tc.upstreamStatus,
			}
			entry := buildCyberPolicyOpsErrorEntry(cyberPolicyOpsErrorMeta{
				RequestID: "req-1", Model: "gpt-5", RequestPath: "/openai/v1/responses",
			}, mark)
			require.Equal(t, tc.upstreamStatus, entry.StatusCode)
			require.Equal(t, "cyber_policy", entry.ErrorType)
			require.Equal(t, "request", entry.ErrorPhase)
		})
	}
}

func TestAdvanceOpenAIWSCyberBlockStateDefersBlockAcrossFailover(t *testing.T) {
	failoverErr := &service.UpstreamFailoverError{StatusCode: http.StatusTooManyRequests}

	blocked, pending := advanceOpenAIWSCyberBlockState(false, false, true, failoverErr)
	require.False(t, blocked, "the replacement account must receive the current turn")
	require.True(t, pending, "the cyber hit must still block later turns")

	blocked, pending = advanceOpenAIWSCyberBlockState(blocked, pending, false, failoverErr)
	require.False(t, blocked, "additional failover attempts must remain eligible")
	require.True(t, pending)

	blocked, pending = advanceOpenAIWSCyberBlockState(blocked, pending, false, nil)
	require.True(t, blocked, "the next client turn must be blocked after failover finishes")
	require.False(t, pending)
}

func TestClearCyberPolicyAttemptStatePreservesRecordedGuardDuringFailover(t *testing.T) {
	c := newTestGinContext()
	h := &OpenAIGatewayHandler{}

	service.MarkOpsCyberPolicy(c, service.CyberPolicyMark{Message: "account-a", UpstreamStatus: http.StatusOK})
	h.recordCyberPolicyIfMarked(c, nil, nil, nil, "gpt-5", true, nil, service.ChannelUsageFields{}, "")
	require.True(t, c.GetBool(cyberPolicyRecordedKey))

	clearCyberPolicyAttemptState(c, false)
	require.Nil(t, service.GetOpsCyberPolicy(c))
	require.True(t, c.GetBool(cyberPolicyRecordedKey), "the same logical turn must not record again after failover")

	service.MarkOpsCyberPolicy(c, service.CyberPolicyMark{Message: "account-b", UpstreamStatus: http.StatusOK})
	h.recordCyberPolicyIfMarked(c, nil, nil, nil, "gpt-5", true, nil, service.ChannelUsageFields{}, "")
	require.Equal(t, "account-b", service.GetOpsCyberPolicy(c).Message)
	require.True(t, c.GetBool(cyberPolicyRecordedKey))

	clearCyberPolicyAttemptState(c, true)
	require.Nil(t, service.GetOpsCyberPolicy(c))
	require.False(t, c.GetBool(cyberPolicyRecordedKey), "a completed logical turn must reset the guard")
}

type cyberAllowlistGatewayCache struct {
	mu       sync.Mutex
	blocked  map[string]bool
	lengths  map[int64][]int
	scopes   map[string]bool
	setCalls int
}

var _ service.GatewayCache = (*cyberAllowlistGatewayCache)(nil)
var _ service.CyberSessionBlockStore = (*cyberAllowlistGatewayCache)(nil)

func (c *cyberAllowlistGatewayCache) GetSessionAccountID(context.Context, int64, string) (int64, error) {
	return 0, nil
}
func (c *cyberAllowlistGatewayCache) SetSessionAccountID(context.Context, int64, string, int64, time.Duration) error {
	return nil
}
func (c *cyberAllowlistGatewayCache) RefreshSessionTTL(context.Context, int64, string, time.Duration) error {
	return nil
}
func (c *cyberAllowlistGatewayCache) DeleteSessionAccountID(context.Context, int64, string) error {
	return nil
}
func (c *cyberAllowlistGatewayCache) block(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.blocked[key] = true
}
func (c *cyberAllowlistGatewayCache) isBlocked(key string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.blocked[key]
}
func (c *cyberAllowlistGatewayCache) writeCount() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.setCalls
}
func (c *cyberAllowlistGatewayCache) SetCyberSessionBlocked(_ context.Context, key string, _ time.Duration) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.blocked == nil {
		c.blocked = make(map[string]bool)
	}
	c.setCalls++
	c.blocked[key] = true
	return nil
}
func (c *cyberAllowlistGatewayCache) SetCyberSessionBlockPlan(_ context.Context, block service.CyberSessionBlock, _ time.Duration) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.blocked == nil {
		c.blocked = make(map[string]bool)
	}
	for _, key := range block.Keys {
		if key == "" {
			continue
		}
		c.setCalls++
		c.blocked[key] = true
	}
	if block.ScopeKey != "" {
		if c.scopes == nil {
			c.scopes = make(map[string]bool)
		}
		c.scopes[block.ScopeKey] = true
		if c.lengths == nil {
			c.lengths = make(map[int64][]int)
		}
		c.lengths[block.APIKeyID] = append(c.lengths[block.APIKeyID], block.TranscriptLengths...)
	}
	return nil
}
func (c *cyberAllowlistGatewayCache) CyberSessionTranscriptLengths(_ context.Context, apiKeyID int64, scopeKey string) ([]int, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.scopes[scopeKey] {
		return nil, nil
	}
	return append([]int(nil), c.lengths[apiKeyID]...), nil
}
func (c *cyberAllowlistGatewayCache) FindCyberSessionBlocked(_ context.Context, keys []string) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, key := range keys {
		if c.blocked[key] {
			return key, nil
		}
	}
	return "", nil
}
func (c *cyberAllowlistGatewayCache) IsCyberSessionBlocked(_ context.Context, key string) (bool, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.blocked[key], nil
}

func newCyberAllowlistHandler(t *testing.T, allowlist string) (*OpenAIGatewayHandler, *cyberAllowlistGatewayCache, *contentModerationHandlerSettingRepo) {
	t.Helper()
	cfg := &config.Config{}
	settingRepo := &contentModerationHandlerSettingRepo{values: map[string]string{
		service.SettingKeyCyberSessionBlockEnabled:    "true",
		service.SettingKeyCyberSessionBlockTTLSeconds: "60",
		service.SettingKeyCyberPolicyUserAllowlist:    allowlist,
		service.SettingKeyRiskControlEnabled:          "true",
	}}
	settings := service.NewSettingService(settingRepo, cfg)
	cache := &cyberAllowlistGatewayCache{blocked: make(map[string]bool)}
	gateway := service.NewOpenAIGatewayService(
		nil, nil, nil, nil, nil, nil, cache, cfg, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, settings, nil,
	)
	return &OpenAIGatewayHandler{gatewayService: gateway}, cache, settingRepo
}

func TestCyberAllowlistHTTPStreamingAndNonStreamingKeepUpstreamCyberResponsesUnblocked(t *testing.T) {
	for _, stream := range []bool{false, true} {
		t.Run(map[bool]string{false: "nonstream", true: "stream"}[stream], func(t *testing.T) {
			h, cache, settingRepo := newCyberAllowlistHandler(t, "12")
			moderationRepo := &contentModerationHandlerTestRepo{}
			h.contentModerationService = service.NewContentModerationService(settingRepo, moderationRepo, nil, nil, nil, nil, nil)
			streamValue := "false"
			if stream {
				streamValue = "true"
			}
			body := []byte(`{"prompt_cache_key":"trusted-http","stream":` + streamValue + `}`)
			apiKey := &service.APIKey{ID: 1, UserID: 12, User: &service.User{ID: 12, Email: "trusted@example.test"}}
			writer := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(writer)
			c.Request = httptest.NewRequest(http.MethodPost, "/openai/v1/responses", strings.NewReader(string(body)))
			c.Set(opsStreamKey, stream)
			key := service.CyberSessionBlockKey(apiKey.ID, c, body)
			cache.block(key) // Existing local block must not reject this allowlisted user.

			require.False(t, h.rejectIfCyberSessionBlocked(c, apiKey, body, "gpt-5.1", cyberBlockFormatResponses))
			service.MarkOpsCyberPolicy(c, service.CyberPolicyMark{
				Message: "upstream cyber policy", Body: `{"error":{"code":"cyber_policy"}}`, UpstreamStatus: http.StatusBadRequest,
			})
			h.recordCyberPolicyIfMarked(c, apiKey, nil, nil, "gpt-5.1", false, body, service.ChannelUsageFields{}, "")
			require.Eventually(t, func() bool {
				logs := moderationRepo.logSnapshot()
				return len(logs) == 1 && logs[0].Mode == service.ContentModerationModeCyberLogOnly
			}, 2*time.Second, 10*time.Millisecond)
			require.Never(t, func() bool { return cache.writeCount() > 0 }, 100*time.Millisecond, 5*time.Millisecond, "allowlisted HTTP %v must not add a local block", stream)
			require.True(t, cache.isBlocked(key), "do not erase a previously existing entry; bypass only affects enforcement")
		})
	}
}

func TestCyberAllowlistNonAllowlistedHTTPStillBlocksAndRecordsLocalCyberBlock(t *testing.T) {
	for _, stream := range []bool{false, true} {
		t.Run(map[bool]string{false: "nonstream", true: "stream"}[stream], func(t *testing.T) {
			h, cache, settingRepo := newCyberAllowlistHandler(t, "12")
			moderationRepo := &contentModerationHandlerTestRepo{}
			h.contentModerationService = service.NewContentModerationService(settingRepo, moderationRepo, nil, nil, nil, nil, nil)
			body := []byte(fmt.Sprintf(`{"messages":[{"role":"user","content":"setup"},{"role":"assistant","content":"ready"},{"role":"user","content":"trigger"}],"stream":%v}`, stream))
			apiKey := &service.APIKey{ID: 2, UserID: 34, User: &service.User{ID: 34, Email: "ordinary@example.test"}}
			writer := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(writer)
			c.Request = httptest.NewRequest(http.MethodPost, "/openai/v1/responses", strings.NewReader(string(body)))
			c.Request.RemoteAddr = "203.0.113.19:12345"
			c.Request.Header.Set("User-Agent", "cyber-transcript-test/1")
			c.Set(opsStreamKey, stream)

			service.MarkOpsCyberPolicy(c, service.CyberPolicyMark{
				Message: "upstream cyber policy", Body: `{"error":{"code":"cyber_policy"}}`, UpstreamStatus: http.StatusBadRequest,
			})
			h.recordCyberPolicyIfMarked(c, apiKey, nil, nil, "gpt-5.1", false, body, service.ChannelUsageFields{}, "")
			block := buildCyberSessionBlock(apiKey.ID, c, body)
			require.Len(t, block.TranscriptLengths, 2)
			require.Eventually(t, func() bool { return cache.writeCount() >= len(block.Keys) }, 2*time.Second, 10*time.Millisecond)
			require.Equal(t, len(block.Keys), cache.writeCount())
			require.Eventually(t, func() bool { return len(moderationRepo.logSnapshot()) == 1 }, 2*time.Second, 10*time.Millisecond)
			require.Equal(t, "post_upstream", moderationRepo.logSnapshot()[0].Mode)

			// A later request with appended history and revised latest turn matches the
			// exact recorded pre-latest-user prefix, never a coarse length-only block.
			secondWriter := httptest.NewRecorder()
			second, _ := gin.CreateTestContext(secondWriter)
			second.Request = httptest.NewRequest(http.MethodPost, "/openai/v1/responses", strings.NewReader(string(body)))
			second.Request.RemoteAddr = "203.0.113.19:12346"
			second.Request.Header.Set("User-Agent", "cyber-transcript-test/1")
			continuation := []byte(fmt.Sprintf(`{"messages":[{"role":"user","content":"setup"},{"role":"assistant","content":"ready"},{"role":"user","content":"revised prompt"},{"role":"assistant","content":"blocked"},{"role":"user","content":"continue"}],"stream":%v}`, stream))
			require.True(t, h.rejectIfCyberSessionBlocked(second, apiKey, continuation, "gpt-5.1", cyberBlockFormatResponses))
			require.Equal(t, http.StatusForbidden, secondWriter.Code)
		})
	}
}

func TestCyberAllowlistedWebSocketForwardsPolicyEventAndContinuesNextTurn(t *testing.T) {
	gin.SetMode(gin.TestMode)
	upstreamRequests := make(chan []byte, 2)
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := coderws.Accept(w, r, nil)
		if err != nil {
			return
		}
		defer func() { _ = conn.CloseNow() }()
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()
		responses := []string{
			`{"type":"response.failed","response":{"id":"resp_cyber","model":"gpt-5.1","error":{"code":"cyber_policy","message":"blocked by upstream"}}}`,
			`{"type":"response.completed","response":{"id":"resp_ok","model":"gpt-5.1","usage":{"input_tokens":1,"output_tokens":1}}}`,
		}
		for _, response := range responses {
			_, payload, readErr := conn.Read(ctx)
			if readErr != nil {
				return
			}
			upstreamRequests <- append([]byte(nil), payload...)
			if writeErr := conn.Write(ctx, coderws.MessageText, []byte(response)); writeErr != nil {
				return
			}
		}
		_, _, _ = conn.Read(ctx)
	}))
	defer upstream.Close()

	const userID int64 = 12
	const apiKeyID int64 = 301
	const wsSession = "allowlisted-ws-session"
	cfg := &config.Config{}
	cfg.RunMode = config.RunModeSimple
	cfg.Default.RateMultiplier = 1
	cfg.Security.URLAllowlist.Enabled = false
	cfg.Security.URLAllowlist.AllowInsecureHTTP = true
	cfg.Gateway.OpenAIWS.Enabled = true
	cfg.Gateway.OpenAIWS.APIKeyEnabled = true
	cfg.Gateway.OpenAIWS.ResponsesWebsocketsV2 = true
	cfg.Gateway.OpenAIWS.ModeRouterV2Enabled = true
	cfg.Gateway.OpenAIWS.DialTimeoutSeconds = 3
	cfg.Gateway.OpenAIWS.ReadTimeoutSeconds = 3
	cfg.Gateway.OpenAIWS.WriteTimeoutSeconds = 3

	settingRepo := &contentModerationHandlerSettingRepo{values: map[string]string{
		service.SettingKeyCyberSessionBlockEnabled:    "true",
		service.SettingKeyCyberSessionBlockTTLSeconds: "60",
		service.SettingKeyCyberPolicyUserAllowlist:    "12",
		service.SettingKeyRiskControlEnabled:          "true",
	}}
	settings := service.NewSettingService(settingRepo, cfg)
	blockCache := &cyberAllowlistGatewayCache{blocked: make(map[string]bool)}
	preblockedCtx, _ := gin.CreateTestContext(httptest.NewRecorder())
	preblockedCtx.Request = httptest.NewRequest(http.MethodGet, "/openai/v1/responses", nil)
	preblockedCtx.Request.Header.Set("session_id", wsSession)
	preblockedCtx.Request.Header.Set("User-Agent", "risk-allowlist-test/1")
	blockCache.block(service.CyberSessionBlockKey(apiKeyID, preblockedCtx, nil))

	groupID := int64(401)
	account := service.Account{
		ID: 901, Name: "cyber-allowlist-ws-upstream", Platform: service.PlatformOpenAI,
		Type: service.AccountTypeAPIKey, Status: service.StatusActive, Schedulable: true,
		Concurrency: 1,
		Credentials: map[string]any{"api_key": "sk-test", "base_url": upstream.URL},
		Extra: map[string]any{
			"openai_apikey_responses_websockets_v2_enabled": true,
			"openai_apikey_responses_websockets_v2_mode":    service.OpenAIWSIngressModePassthrough,
		},
	}
	accountRepo := &openAIWSUsageHandlerAccountRepoStub{account: account}
	usageRepo := &openAIWSUsageHandlerUsageLogRepoStub{created: make(chan *service.UsageLog, 2)}
	billingCache := service.NewBillingCacheService(nil, nil, nil, nil, nil, nil, cfg, nil)
	gateway := service.NewOpenAIGatewayService(
		accountRepo, usageRepo, nil, nil, nil, nil, blockCache, cfg, nil, nil,
		service.NewBillingService(cfg, nil), nil, billingCache, nil,
		&service.DeferredService{}, nil, nil, nil, nil, nil, settings, nil,
	)
	concurrencyCache := &concurrencyCacheMock{
		acquireUserSlotFn:    func(context.Context, int64, int, string) (bool, error) { return true, nil },
		acquireAccountSlotFn: func(context.Context, int64, int, string) (bool, error) { return true, nil },
	}
	moderationRepo := &contentModerationHandlerTestRepo{}
	h := &OpenAIGatewayHandler{
		gatewayService: gateway, billingCacheService: billingCache,
		apiKeyService:            &service.APIKeyService{},
		concurrencyHelper:        NewConcurrencyHelper(service.NewConcurrencyService(concurrencyCache), SSEPingFormatNone, time.Second),
		contentModerationService: service.NewContentModerationService(settingRepo, moderationRepo, nil, nil, nil, nil, nil),
		cfg:                      cfg,
	}
	apiKey := &service.APIKey{
		ID: apiKeyID, UserID: userID, GroupID: &groupID,
		User:  &service.User{ID: userID, Status: service.StatusActive},
		Group: &service.Group{ID: groupID, Platform: service.PlatformOpenAI, Status: service.StatusActive},
	}
	handlerDone := make(chan struct{})
	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set(string(middleware.ContextKeyAPIKey), apiKey)
		c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: userID, Concurrency: 1})
		c.Next()
	})
	router.GET("/openai/v1/responses", func(c *gin.Context) {
		h.ResponsesWebSocket(c)
		close(handlerDone)
	})
	httpServer := httptest.NewServer(router)
	defer httpServer.Close()

	dialCtx, cancelDial := context.WithTimeout(context.Background(), 5*time.Second)
	client, _, err := coderws.Dial(dialCtx, "ws"+strings.TrimPrefix(httpServer.URL, "http")+"/openai/v1/responses", &coderws.DialOptions{
		HTTPHeader: http.Header{"Session_id": []string{wsSession}, "User-Agent": []string{"risk-allowlist-test/1"}},
	})
	cancelDial()
	require.NoError(t, err)
	defer func() { _ = client.CloseNow() }()

	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	firstTurn := []byte(`{"type":"response.create","model":"gpt-5.1","prompt_cache_key":"turn-one","input":"first"}`)
	require.NoError(t, client.Write(ctx, coderws.MessageText, firstTurn))
	_, event, err := client.Read(ctx)
	require.NoError(t, err)
	require.Equal(t, "cyber_policy", gjson.GetBytes(event, "response.error.code").String())
	require.Eventually(t, func() bool {
		logs := moderationRepo.logSnapshot()
		return len(logs) == 1 && logs[0].Mode == service.ContentModerationModeCyberLogOnly
	}, 3*time.Second, 10*time.Millisecond)
	require.Equal(t, 0, blockCache.writeCount(), "allowlisted upstream cyber_policy must not add session blocks")
	require.True(t, blockCache.isBlocked(service.CyberSessionBlockKey(apiKeyID, preblockedCtx, nil)), "allowlisted handshake must bypass, not erase, existing blocks")

	secondTurn := []byte(`{"type":"response.create","model":"gpt-5.1","prompt_cache_key":"turn-two","input":"second"}`)
	require.NoError(t, client.Write(ctx, coderws.MessageText, secondTurn))
	_, event, err = client.Read(ctx)
	require.NoError(t, err)
	require.Equal(t, "response.completed", gjson.GetBytes(event, "type").String())
	for i := 0; i < 2; i++ {
		select {
		case <-upstreamRequests:
		case <-ctx.Done():
			t.Fatal("upstream did not receive both WebSocket turns")
		}
	}
	_ = client.Close(coderws.StatusNormalClosure, "done")
	select {
	case <-handlerDone:
	case <-ctx.Done():
		t.Fatal("WebSocket handler did not exit")
	}
}

func TestCyberTranscriptWebSocketHitWritesPrefixAndBlocksLaterConnection(t *testing.T) {
	gin.SetMode(gin.TestMode)
	var upstreamRequests atomic.Int32
	secondFrame := make(chan bool, 1)
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		upstreamRequests.Add(1)
		conn, err := coderws.Accept(w, r, nil)
		if err != nil {
			return
		}
		defer func() { _ = conn.CloseNow() }()
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()
		if _, _, err := conn.Read(ctx); err != nil {
			return
		}
		_ = conn.Write(ctx, coderws.MessageText, []byte(`{"type":"response.failed","response":{"id":"resp_cyber","model":"gpt-5.1","error":{"code":"cyber_policy","message":"blocked by upstream"}}}`))
		_, _, err = conn.Read(ctx)
		secondFrame <- err == nil
	}))
	defer upstream.Close()

	const userID int64 = 12
	const apiKeyID int64 = 302
	const userAgent = "cyber-transcript-ws-test/1"
	cfg := &config.Config{}
	cfg.RunMode = config.RunModeSimple
	cfg.Default.RateMultiplier = 1
	cfg.Security.URLAllowlist.Enabled = false
	cfg.Security.URLAllowlist.AllowInsecureHTTP = true
	cfg.Gateway.OpenAIWS.Enabled = true
	cfg.Gateway.OpenAIWS.APIKeyEnabled = true
	cfg.Gateway.OpenAIWS.ResponsesWebsocketsV2 = true
	cfg.Gateway.OpenAIWS.ModeRouterV2Enabled = true
	cfg.Gateway.OpenAIWS.DialTimeoutSeconds = 3
	cfg.Gateway.OpenAIWS.ReadTimeoutSeconds = 3
	cfg.Gateway.OpenAIWS.WriteTimeoutSeconds = 3

	settingRepo := &contentModerationHandlerSettingRepo{values: map[string]string{
		service.SettingKeyCyberSessionBlockEnabled:    "true",
		service.SettingKeyCyberSessionBlockTTLSeconds: "60",
		service.SettingKeyCyberPolicyUserAllowlist:    "",
		service.SettingKeyRiskControlEnabled:          "true",
	}}
	settings := service.NewSettingService(settingRepo, cfg)
	blockCache := &cyberAllowlistGatewayCache{blocked: make(map[string]bool)}
	groupID := int64(402)
	account := service.Account{
		ID: 902, Name: "cyber-transcript-ws-upstream", Platform: service.PlatformOpenAI,
		Type: service.AccountTypeAPIKey, Status: service.StatusActive, Schedulable: true, Concurrency: 1,
		Credentials: map[string]any{"api_key": "sk-test", "base_url": upstream.URL},
		Extra: map[string]any{
			"openai_apikey_responses_websockets_v2_enabled": true,
			"openai_apikey_responses_websockets_v2_mode":    service.OpenAIWSIngressModePassthrough,
		},
	}
	accountRepo := &openAIWSUsageHandlerAccountRepoStub{account: account}
	usageRepo := &openAIWSUsageHandlerUsageLogRepoStub{created: make(chan *service.UsageLog, 1)}
	billingCache := service.NewBillingCacheService(nil, nil, nil, nil, nil, nil, cfg, nil)
	gateway := service.NewOpenAIGatewayService(
		accountRepo, usageRepo, nil, nil, nil, nil, blockCache, cfg, nil, nil,
		service.NewBillingService(cfg, nil), nil, billingCache, nil,
		&service.DeferredService{}, nil, nil, nil, nil, nil, settings, nil,
	)
	concurrencyCache := &concurrencyCacheMock{
		acquireUserSlotFn:    func(context.Context, int64, int, string) (bool, error) { return true, nil },
		acquireAccountSlotFn: func(context.Context, int64, int, string) (bool, error) { return true, nil },
	}
	moderationRepo := &contentModerationHandlerTestRepo{}
	audit := &turnCountingEngine{mode: securityaudit.ModeBlocking}
	h := &OpenAIGatewayHandler{
		securityAuditCoordinator: securityaudit.NewCoordinator(nil, audit),
		gatewayService:           gateway, billingCacheService: billingCache,
		apiKeyService:            &service.APIKeyService{},
		concurrencyHelper:        NewConcurrencyHelper(service.NewConcurrencyService(concurrencyCache), SSEPingFormatNone, time.Second),
		contentModerationService: service.NewContentModerationService(settingRepo, moderationRepo, nil, nil, nil, nil, nil),
		cfg:                      cfg,
	}
	apiKey := &service.APIKey{
		ID: apiKeyID, UserID: userID, GroupID: &groupID,
		User:  &service.User{ID: userID, Status: service.StatusActive},
		Group: &service.Group{ID: groupID, Platform: service.PlatformOpenAI, Status: service.StatusActive},
	}
	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set(string(middleware.ContextKeyAPIKey), apiKey)
		c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: userID, Concurrency: 1})
		c.Next()
	})
	activeHandlers := make(chan struct{}, 2)
	router.GET("/openai/v1/responses", func(c *gin.Context) {
		defer func() { activeHandlers <- struct{}{} }()
		h.ResponsesWebSocket(c)
	})
	httpServer := httptest.NewServer(router)
	defer httpServer.Close()

	dial := func() *coderws.Conn {
		dialCtx, cancelDial := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancelDial()
		conn, _, err := coderws.Dial(dialCtx, "ws"+strings.TrimPrefix(httpServer.URL, "http")+"/openai/v1/responses", &coderws.DialOptions{
			HTTPHeader: http.Header{"User-Agent": []string{userAgent}},
		})
		require.NoError(t, err)
		return conn
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	first := dial()
	hit := []byte(`{"type":"response.create","model":"gpt-5.1","input":[{"role":"user","content":"setup"},{"role":"assistant","content":"ready"},{"role":"user","content":"trigger"}]}`)
	require.NoError(t, first.Write(ctx, coderws.MessageText, hit))
	_, event, err := first.Read(ctx)
	require.NoError(t, err)
	require.Equal(t, "cyber_policy", gjson.GetBytes(event, "response.error.code").String())
	require.Eventually(t, func() bool { return blockCache.writeCount() >= 2 }, 3*time.Second, 10*time.Millisecond)
	require.Eventually(t, func() bool { return len(moderationRepo.logSnapshot()) == 1 }, 3*time.Second, 10*time.Millisecond)
	t.Run("blocked next turn closes before security audit", func(t *testing.T) {
		require.EqualValues(t, 1, audit.evaluates.Load(), "first turn must exercise the audit callback")
		require.NoError(t, first.Write(ctx, coderws.MessageText, []byte(`{"type":"response.create","model":"gpt-5.1","input":"second turn"}`)))
		_, _, err := first.Read(ctx)
		require.Error(t, err)
		require.NoError(t, ctx.Err(), "timed out waiting for the blocked connection to close")
		select {
		case forwarded := <-secondFrame:
			require.False(t, forwarded, "blocked turn reached the upstream")
		case <-ctx.Done():
			t.Fatal("upstream did not observe the connection closing")
		}
		require.EqualValues(t, 1, audit.evaluates.Load(), "blocked turn reached the audit callback")
	})
	_ = first.CloseNow()

	second := dial()
	continuation := []byte(`{"type":"response.create","model":"gpt-5.1","input":[{"role":"user","content":"setup"},{"role":"assistant","content":"ready"},{"role":"user","content":"revised trigger"},{"role":"assistant","content":"blocked"},{"role":"user","content":"continue"}]}`)
	require.NoError(t, second.Write(ctx, coderws.MessageText, continuation))
	_, event, err = second.Read(ctx)
	require.NoError(t, err)
	require.Equal(t, "session_blocked_by_cyber_policy", gjson.GetBytes(event, "error.code").String())
	closeCtx, closeCancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer closeCancel()
	_, _, closeErr := second.Read(closeCtx)
	require.Error(t, closeErr)
	require.Equal(t, coderws.StatusPolicyViolation, coderws.CloseStatus(closeErr))
	_ = second.CloseNow()
	for i := 0; i < 2; i++ {
		select {
		case <-activeHandlers:
		case <-ctx.Done():
			t.Fatal("WebSocket handlers did not exit")
		}
	}
	require.EqualValues(t, 1, upstreamRequests.Load(), "transcript continuation must be rejected before a second upstream connection")
}

func TestCyberAllowlistWSHandshakeAndTurnStateRemainOpen(t *testing.T) {
	h, cache, settingRepo := newCyberAllowlistHandler(t, "12")
	moderationRepo := &contentModerationHandlerTestRepo{}
	h.contentModerationService = service.NewContentModerationService(settingRepo, moderationRepo, nil, nil, nil, nil, nil)
	apiKey := &service.APIKey{ID: 3, UserID: 12, User: &service.User{ID: 12, Email: "trusted@example.test"}}
	ctx, _ := gin.CreateTestContext(httptest.NewRecorder())
	ctx.Request = httptest.NewRequest(http.MethodGet, "/openai/v1/responses", nil)
	ctx.Request.Header.Set("session_id", "trusted-ws")
	key := service.CyberSessionBlockKey(apiKey.ID, ctx, nil)
	cache.block(key)

	require.Empty(t, h.findBlockedCyberSessionForAPIKey(ctx, apiKey, nil))
	service.MarkOpsCyberPolicy(ctx, service.CyberPolicyMark{
		Message: "upstream cyber policy", Body: `{"response":{"error":{"code":"cyber_policy"}}}`, UpstreamStatus: http.StatusOK,
	})
	h.recordCyberPolicyIfMarked(ctx, apiKey, nil, nil, "gpt-5.1", false, nil, service.ChannelUsageFields{}, "")
	require.Eventually(t, func() bool {
		logs := moderationRepo.logSnapshot()
		return len(logs) == 1 && logs[0].Mode == service.ContentModerationModeCyberLogOnly
	}, 2*time.Second, 10*time.Millisecond)
	require.Never(t, func() bool { return cache.writeCount() > 0 }, 100*time.Millisecond, 5*time.Millisecond, "allowlisted WS hit must not write a session block")
	cyberMarked := service.GetOpsCyberPolicy(ctx) != nil
	require.True(t, cyberMarked)
	blocked, pending := advanceOpenAIWSCyberBlockState(false, false, cyberMarked && !h.cyberPolicyLogOnly(ctx, apiKey), nil)
	require.False(t, blocked)
	require.False(t, pending)
}
