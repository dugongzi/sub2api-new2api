//go:build unit

package service

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/DR-lin-eng/sub2api-no2api/internal/platform/config"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

const workspaceIPDeniedFixture = `{"error":{"code":"workspace_ip_not_authorized","type":"authentication_error","message":"private-workspace-diagnostic"}}`
const workspaceIPFailedEvent = `{"type":"response.failed","response":{"id":"resp_ip","status":"failed","error":{"status_code":401,"code":"ip_not_authorized","message":"private-network","extra":"private-details"},"usage":{"input_tokens":17,"output_tokens":3}}}`
const workspaceIPErrorEvent = `{"type":"error","status":401,"error":{"type":"ip_not_authorized","message":"private-network","headers":{"Set-Cookie":"private-cookie"}}}`
const workspaceIPPartialEvent = `{"type":"response.output_text.delta","response_id":"resp_ip","delta":"partial"}`

func TestOpenAIOAuthWorkspaceIPStreamBoundary(t *testing.T) {
	for _, passthrough := range []bool{false, true} {
		for _, partial := range []bool{false, true} {
			for _, event := range []string{workspaceIPErrorEvent, workspaceIPFailedEvent} {
				eventType := gjson.Get(event, "type").String()
				t.Run(fmt.Sprintf("passthrough=%t/partial=%t/%s", passthrough, partial, eventType), func(t *testing.T) {
					body := "data: " + event + "\n\n"
					if partial {
						body = "data: " + workspaceIPPartialEvent + "\n\n" + body
					}
					resp := workspaceRoutingResponse(200, body)
					resp.Header.Set("Content-Type", "text/event-stream")
					resp.Header.Set("Retry-After", "11")
					rec := httptest.NewRecorder()
					c, _ := gin.CreateTestContext(rec)
					c.Request = httptest.NewRequest(http.MethodPost, "/v1/responses", nil)
					svc := &OpenAIGatewayService{cfg: rawChatCompletionsTestConfig(), toolCorrector: NewCodexToolCorrector()}
					account := workspaceRoutingTestAccount()
					var err error
					var usage *OpenAIUsage
					if passthrough {
						var result *openaiStreamingResultPassthrough
						result, err = svc.handleStreamingResponsePassthrough(t.Context(), resp, c, account, time.Now(), "model", "model")
						if result != nil {
							usage = result.usage
						}
					} else {
						var result *openaiStreamingResult
						result, err = svc.handleStreamingResponse(t.Context(), resp, c, account, time.Now(), "model", "model")
						if result != nil {
							usage = result.usage
						}
					}
					var failure *UpstreamFailoverError
					require.NotContains(t, rec.Body.String(), "private-")
					require.NotContains(t, fmt.Sprint(err), "private-")
					if !partial {
						require.ErrorAs(t, err, &failure)
						require.Equal(t, OpenAIWorkspaceIPDeniedReason, failure.Reason)
						require.Equal(t, 11*time.Second, failure.UpstreamRetryAfter)
						require.Empty(t, rec.Body.String())
						return
					}
					require.NotErrorAs(t, err, &failure)
					require.Contains(t, rec.Body.String(), "partial")
					require.Contains(t, rec.Body.String(), OpenAIWorkspaceIPDeniedMessage)
					if event == workspaceIPFailedEvent {
						require.NotNil(t, usage)
						require.Equal(t, 17, usage.InputTokens)
					}
				})
			}
		}
	}
}

func TestOpenAIOAuthWorkspaceIPPassthroughWebSocket(t *testing.T) {
	for _, partial := range []bool{false, true} {
		t.Run(fmt.Sprintf("partial=%t", partial), func(t *testing.T) {
			cfg := passthroughLifecycleConfig()
			cfg.Gateway.OpenAIWS.OAuthEnabled = true
			upstream := newStagedPassthroughConn()
			svc := newPassthroughLifecycleService(cfg, upstream)
			account := workspaceRoutingTestAccount()
			account.Concurrency = 1
			account.Extra = map[string]any{"openai_oauth_responses_websockets_v2_mode": OpenAIWSIngressModePassthrough}
			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancel()
			completed := make(chan *OpenAIForwardResult, 1)
			hooks := &OpenAIWSIngressHooks{AfterTurn: func(_ int, result *OpenAIForwardResult, _ error) {
				completed <- result
			}}
			server, serverErr := startPassthroughLifecycleServer(t, ctx, svc, account, hooks)
			defer server.Close()
			client := dialPassthroughLifecycleClient(t, server)
			defer func() { _ = client.CloseNow() }()
			if !partial {
				upstream.Send(workspaceIPErrorEvent)
				select {
				case err := <-serverErr:
					var failure *UpstreamFailoverError
					require.ErrorAs(t, err, &failure)
					require.Equal(t, OpenAIWorkspaceIPDeniedReason, failure.Reason)
					require.False(t, failure.ShouldRetryNextAccount())
					require.NotContains(t, err.Error(), "private-")
				case <-ctx.Done():
					t.Fatal("denied websocket did not terminate")
				}
				return
			}
			upstream.Send(workspaceIPPartialEvent)
			_, output, err := client.Read(ctx)
			require.NoError(t, err)
			require.Contains(t, string(output), "partial")
			upstream.Send(workspaceIPFailedEvent)
			_, failure, err := client.Read(ctx)
			require.NoError(t, err)
			require.NotContains(t, string(failure), "private-")
			require.Equal(t, "resp_ip", gjson.GetBytes(failure, "response.id").Str)
			require.Equal(t, "permission_error", gjson.GetBytes(failure, "response.error.type").Str)
			select {
			case result := <-completed:
				require.NotNil(t, result)
				require.Equal(t, 17, result.Usage.InputTokens)
				require.Equal(t, 3, result.Usage.OutputTokens)
			case <-ctx.Done():
				t.Fatal("missing terminal usage")
			}
		})
	}
}

func TestOpenAIOAuthWorkspaceIPStopsRecovery(t *testing.T) {
	for _, stage := range []string{"discovery", "http", "passthrough", "handshake", "warmup", "event"} {
		for _, stream := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/stream=%t", stage, stream), func(t *testing.T) {
				events := []string{`{"type":"error","error":{"code":"validate_whitelist_failed","type":"authentication_error"}}`}
				if stage == "event" {
					events = append([]string{`{"type":"response.completed","response":{"id":"resp_warm"}}`}, events...)
				}
				svc, account, c, rec, conn := newCodexPrewarmNonStreamFixture(t, events...)
				account.Credentials["chatgpt_account_id"] = "workspace-71"
				account.Credentials["refresh_token"] = "fixture"
				account.Extra[CodexPrewarmContinuationExtraKey] = stage == "handshake" || stage == "warmup" || stage == "event"
				account.Extra["openai_passthrough"] = stage == "passthrough"
				svc.cfg.Gateway.OpenAIWS.HTTPBridgeEnabled = true
				account.Credentials["expires_at"] = time.Now().Add(time.Hour).Format(time.RFC3339)
				repo := &refreshAPIAccountRepo{account: account}
				cache := newOpenAITokenCacheStub()
				oauthClient := &tokenExpiredRecoveryOAuthClient{}
				oauthService := NewOpenAIOAuthService(nil, oauthClient)
				t.Cleanup(oauthService.Stop)
				svc.openAITokenProvider = ProvideOpenAITokenProvider(repo, cache, oauthService, NewOAuthRefreshAPI(repo, cache))
				defer func() { require.Zero(t, atomic.LoadInt32(&oauthClient.refreshCalls)) }()
				rejection := workspaceRoutingResponse(http.StatusUnauthorized, workspaceIPDeniedFixture)
				rejection.Header.Set("Retry-After", "13")
				rejection.Header.Set("Set-Cookie", "private-cookie")
				upstream := &httpUpstreamRecorder{responses: []*http.Response{rejection, workspaceRoutingCompletedResponse()}}
				svc.httpUpstream = upstream
				expectedHTTP, expectedWrites := 1, 0
				switch stage {
				case "discovery":
					svc.enableOpenAIWorkspaceRouting()
				case "handshake":
					expectedHTTP = 0
					svc.openaiWSPool.setClientDialerForTest(&openAIWSRejectDialer{
						statusCode: http.StatusUnauthorized, responseBody: []byte(workspaceIPDeniedFixture), responseHeaders: rejection.Header,
					})
				case "warmup":
					expectedHTTP, expectedWrites = 0, 1
				case "event":
					expectedHTTP, expectedWrites = 0, 2
				}
				body := []byte(fmt.Sprintf(`{"model":"gpt-5.5","stream":%t,"input":"hello"}`, stream))
				result, err := svc.Forward(t.Context(), c, account, body)
				require.Nil(t, result)
				var failure *UpstreamFailoverError
				require.ErrorAs(t, err, &failure)
				require.Equal(t, OpenAIWorkspaceIPDeniedReason, failure.Reason)
				require.Equal(t, 401, failure.StatusCode)
				require.Equal(t, 403, failure.ClientStatusCode)
				require.False(t, failure.RetryableOnSameAccount)
				require.False(t, failure.ShouldRetryNextAccount())
				require.False(t, failure.ShouldReportAccountScheduleFailure())
				require.NotContains(t, string(failure.ResponseBody), "private-")
				require.Empty(t, failure.ResponseHeaders.Get("Set-Cookie"))
				if expectedWrites == 0 {
					require.Equal(t, 13*time.Second, failure.UpstreamRetryAfter)
				}
				require.Empty(t, rec.Body.String())
				require.Len(t, upstream.requests, expectedHTTP)
				require.Len(t, conn.writes, expectedWrites)
				_, attempted := c.Get(OpsUpstreamErrorsKey)
				require.False(t, attempted)
				_, cached := svc.openAIWorkspaceRoutingCache.Load(account.ID)
				require.False(t, cached)
			})
		}
	}
}

func TestOpenAIOAuthWorkspaceIPRequiresStructuredEvidence(t *testing.T) {
	account := workspaceRoutingTestAccount()
	account.Credentials["refresh_token"] = "rt"
	for _, body := range []string{
		`{"error":{"code":"ip_not_authorized"}}`, `{"error":{"type":"ip_not_authorized"}}`,
		`{"error":{"code":"validate_whitelist_failed"}}`, workspaceIPDeniedFixture,
	} {
		require.False(t, shouldRefreshOpenAIOAuth401(account, http.StatusUnauthorized, []byte(body)))
		require.Nil(t, openAIWorkspaceIPFailure(account, http.StatusForbidden, nil, []byte(body)))
	}
	for _, body := range []string{`{"error":{"message":"ip_not_authorized"}}`, `{"detail":"Unauthorized"}`, `{"error":{"type":"workspace_ip_not_authorized"}}`, workspaceIPDeniedFixture + "invalid"} {
		require.True(t, shouldRefreshOpenAIOAuth401(account, http.StatusUnauthorized, []byte(body)))
	}
	account.Type = AccountTypeAPIKey
	require.Nil(t, openAIWorkspaceIPFailure(account, 401, nil, []byte(workspaceIPDeniedFixture)))
	account.Type, account.Platform = AccountTypeOAuth, PlatformGrok
	require.Nil(t, openAIWorkspaceIPFailure(account, 401, nil, []byte(workspaceIPDeniedFixture)))
}

func TestForwardAsAnthropic_UpstreamRequestDrainsAfterDispatch(t *testing.T) {

	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	reqCtx, cancel := context.WithCancel(context.Background())
	body := []byte(`{"model":"gpt-5.4","max_tokens":16,"messages":[{"role":"user","content":"hello"}],"stream":false}`)
	c.Request = httptest.NewRequest(http.MethodPost, "/v1/messages", bytes.NewReader(body)).WithContext(reqCtx)
	c.Request.Header.Set("Content-Type", "application/json")
	defer cancel()

	upstreamBody := strings.Join([]string{
		`data: {"type":"response.completed","response":{"id":"resp_1","object":"response","model":"gpt-5.4","status":"completed","output":[{"type":"message","id":"msg_1","role":"assistant","status":"completed","content":[{"type":"output_text","text":"ok"}]}],"usage":{"input_tokens":5,"output_tokens":2,"total_tokens":7}}}`,
		"",
		"data: [DONE]",
		"",
	}, "\n")
	upstream := &httpUpstreamRecorder{resp: &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{"Content-Type": []string{"text/event-stream"}, "x-request-id": []string{"rid_ctx"}},
		Body:       io.NopCloser(strings.NewReader(upstreamBody)),
	}}

	svc := &OpenAIGatewayService{httpUpstream: upstream}
	account := &Account{
		ID:          1,
		Name:        "openai-oauth",
		Platform:    PlatformOpenAI,
		Type:        AccountTypeOAuth,
		Concurrency: 1,
		Credentials: map[string]any{
			"access_token":       "oauth-token",
			"chatgpt_account_id": "chatgpt-acc",
		},
	}

	upstream.onDo = cancel
	result, err := svc.ForwardAsAnthropic(reqCtx, c, account, body, "", "gpt-5.1")
	require.NoError(t, err)
	require.NotNil(t, result)
	require.ErrorIs(t, reqCtx.Err(), context.Canceled)
	require.Equal(t, 5, result.Usage.InputTokens)
	require.Equal(t, 2, result.Usage.OutputTokens)
	require.NotNil(t, upstream.lastReq)
	require.NoError(t, upstream.lastReq.Context().Err())
}

func TestForwardAsChatCompletions_UpstreamRequestDrainsAfterDispatch(t *testing.T) {

	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	reqCtx, cancel := context.WithCancel(context.Background())
	body := []byte(`{"model":"gpt-5.4","messages":[{"role":"user","content":"hello"}],"stream":false}`)
	c.Request = httptest.NewRequest(http.MethodPost, "/v1/chat/completions", bytes.NewReader(body)).WithContext(reqCtx)
	c.Request.Header.Set("Content-Type", "application/json")
	defer cancel()

	upstreamBody := strings.Join([]string{
		`data: {"type":"response.completed","response":{"id":"resp_1","object":"response","model":"gpt-5.4","status":"completed","output":[{"type":"message","id":"msg_1","role":"assistant","status":"completed","content":[{"type":"output_text","text":"ok"}]}],"usage":{"input_tokens":5,"output_tokens":2,"total_tokens":7}}}`,
		"",
		"data: [DONE]",
		"",
	}, "\n")
	upstream := &httpUpstreamRecorder{resp: &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{"Content-Type": []string{"text/event-stream"}, "x-request-id": []string{"rid_chat_ctx"}},
		Body:       io.NopCloser(strings.NewReader(upstreamBody)),
	}}

	svc := &OpenAIGatewayService{httpUpstream: upstream}
	account := &Account{
		ID:          1,
		Name:        "openai-oauth",
		Platform:    PlatformOpenAI,
		Type:        AccountTypeOAuth,
		Concurrency: 1,
		Credentials: map[string]any{
			"access_token":       "oauth-token",
			"chatgpt_account_id": "chatgpt-acc",
		},
	}

	upstream.onDo = cancel
	result, err := svc.ForwardAsChatCompletions(reqCtx, c, account, body, "", "gpt-5.1")
	require.NoError(t, err)
	require.NotNil(t, result)
	require.ErrorIs(t, reqCtx.Err(), context.Canceled)
	require.Equal(t, 5, result.Usage.InputTokens)
	require.Equal(t, 2, result.Usage.OutputTokens)
	require.NotNil(t, upstream.lastReq)
	require.NoError(t, upstream.lastReq.Context().Err())
}

func TestOpenAIGatewayService_OAuthPassthrough_UpstreamRequestDrainsAfterDispatch(t *testing.T) {

	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	reqCtx, cancel := context.WithCancel(context.Background())
	c.Request = httptest.NewRequest(http.MethodPost, "/v1/responses", bytes.NewReader(nil)).WithContext(reqCtx)
	c.Request.Header.Set("User-Agent", "codex_cli_rs/0.1.0")
	defer cancel()

	originalBody := []byte(`{"model":"gpt-5.2","stream":true,"store":true,"instructions":"local-test-instructions","input":[{"type":"text","text":"hi"}]}`)
	upstream := &httpUpstreamRecorder{resp: &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{"Content-Type": []string{"text/event-stream"}, "x-request-id": []string{"rid_passthrough_ctx"}},
		Body: io.NopCloser(strings.NewReader(strings.Join([]string{
			`data: {"type":"response.completed","response":{"usage":{"input_tokens":2,"output_tokens":1}}}`,
			"",
			"data: [DONE]",
			"",
		}, "\n"))),
	}}

	svc := &OpenAIGatewayService{
		cfg:          &config.Config{Gateway: config.GatewayConfig{ForceCodexCLI: false}},
		httpUpstream: upstream,
	}
	account := &Account{
		ID:             123,
		Name:           "acc",
		Platform:       PlatformOpenAI,
		Type:           AccountTypeOAuth,
		Concurrency:    1,
		Credentials:    map[string]any{"access_token": "oauth-token", "chatgpt_account_id": "chatgpt-acc"},
		Extra:          map[string]any{"openai_passthrough": true, "openai_oauth_responses_websockets_v2_mode": OpenAIWSIngressModeOff},
		Status:         StatusActive,
		Schedulable:    true,
		RateMultiplier: f64p(1),
	}

	upstream.onDo = cancel
	result, err := svc.Forward(reqCtx, c, account, originalBody)
	require.NoError(t, err)
	require.NotNil(t, result)
	require.ErrorIs(t, reqCtx.Err(), context.Canceled)
	require.Equal(t, 2, result.Usage.InputTokens)
	require.NotNil(t, upstream.lastReq)
	require.NoError(t, upstream.lastReq.Context().Err())
}

func TestOpenAIGatewayService_OAuthLegacy_UpstreamRequestDrainsAfterDispatch(t *testing.T) {

	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	reqCtx, cancel := context.WithCancel(context.Background())
	c.Request = httptest.NewRequest(http.MethodPost, "/v1/responses", bytes.NewReader(nil)).WithContext(reqCtx)
	c.Request.Header.Set("User-Agent", "codex_cli_rs/0.1.0")
	defer cancel()

	originalBody := []byte(`{"model":"gpt-5.2","stream":false,"store":true,"input":[{"type":"text","text":"hi"}]}`)
	upstream := &httpUpstreamRecorder{resp: &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{"Content-Type": []string{"text/event-stream"}, "x-request-id": []string{"rid_legacy_ctx"}},
		Body: io.NopCloser(strings.NewReader(strings.Join([]string{
			`data: {"type":"response.completed","response":{"usage":{"input_tokens":1,"output_tokens":1}}}`,
			"",
			"data: [DONE]",
			"",
		}, "\n"))),
	}}

	svc := &OpenAIGatewayService{
		cfg:          &config.Config{Gateway: config.GatewayConfig{ForceCodexCLI: false}},
		httpUpstream: upstream,
	}
	account := &Account{
		ID:             123,
		Name:           "acc",
		Platform:       PlatformOpenAI,
		Type:           AccountTypeOAuth,
		Concurrency:    1,
		Credentials:    map[string]any{"access_token": "oauth-token", "chatgpt_account_id": "chatgpt-acc"},
		Extra:          map[string]any{"openai_passthrough": false, "openai_oauth_responses_websockets_v2_mode": OpenAIWSIngressModeOff},
		Status:         StatusActive,
		Schedulable:    true,
		RateMultiplier: f64p(1),
	}

	upstream.onDo = cancel
	result, err := svc.Forward(reqCtx, c, account, originalBody)
	require.NoError(t, err)
	require.NotNil(t, result)
	require.ErrorIs(t, reqCtx.Err(), context.Canceled)
	require.Equal(t, 1, result.Usage.InputTokens)
	require.NotNil(t, upstream.lastReq)
	require.NoError(t, upstream.lastReq.Context().Err())
}

func TestOpenAIWorkspaceIPDenialNeverDeletesOrDisablesCredentials(t *testing.T) {
	for _, enabled := range []bool{false, true} {
		repo := &rateLimitAccountRepoStub{deleteIDs: []int64{900}, deleteApplied: true}
		invalidator := &tokenCacheInvalidatorRecorder{}
		svc := NewRateLimitService(repo, nil, &config.Config{}, nil, nil)
		svc.SetSettingService(oauth401AutoDeleteSettingService(t, enabled))
		svc.SetTokenCacheInvalidator(invalidator)
		account := &Account{ID: 900, Platform: PlatformOpenAI, Type: AccountTypeOAuth, Status: StatusActive, Schedulable: true}
		body := []byte(`{"error":{"code":"workspace_ip_not_authorized","message":"access denied"}}`)
		ctx := withOAuth401CleanupAttemptState(t.Context())
		require.False(t, svc.tryAutoDeleteOAuthAccountOnAuthError(ctx, account, 401, body))
		require.False(t, svc.HandleUpstreamError(ctx, account, 401, nil, body))
		require.Zero(t, repo.deleteCalls)
		require.Zero(t, repo.tempCalls)
		require.Zero(t, repo.setErrorCalls)
		require.Empty(t, invalidator.accounts)
		require.True(t, account.Schedulable)
		if enabled {
			require.True(t, svc.tryAutoDeleteOAuthAccountOnAuthError(ctx, account, 401, []byte(`{"error":{"code":"token_revoked"}}`)))
			require.Equal(t, 1, repo.deleteCalls)
		}
	}
}

func TestOpenAIRefreshWorkspaceDenialDoesNotTripProvider(t *testing.T) {
	for _, reason := range []string{"OPENAI_OAUTH_TOKEN_REFRESH_FAILED", "OPENAI_SIWC_TOKEN_FAILED"} {
		repo := &tokenRefreshAccountRepo{}
		cfg := &config.Config{TokenRefresh: config.TokenRefreshConfig{MaxRetries: 3}}
		service := NewTokenRefreshService(repo, nil, nil, nil, nil, nil, nil, cfg, nil)
		account := &Account{ID: 12, Platform: PlatformOpenAI, Type: AccountTypeOAuth}
		denied := OpenAIAuthenticatedError(502, reason, "refresh failed", 401, nil, []byte(`{"error":{"code":"workspace_ip_not_authorized"}}`))
		refresher := &tokenRefresherStub{err: denied}
		got := service.refreshWithRetry(t.Context(), account, refresher, refresher, time.Hour)
		require.ErrorIs(t, got, denied)
		require.Equal(t, 1, refresher.calls)
		require.Zero(t, repo.setErrorCalls)
		require.Zero(t, repo.setTempUnschedCalls)
		state := &tokenRefreshProviderState{service: service}
		for range service.providerFailureThreshold() + 1 {
			state.recordResult(got)
		}
		require.False(t, state.isTripped())
		for _, status := range []int{429, 503} {
			for _, code := range []string{"invalid_grant", "invalid_client"} {
				temporary := OpenAIAuthenticatedError(502, reason, "refresh failed", status, nil, []byte(`{"error":"`+code+`"}`))
				require.False(t, isNonRetryableRefreshError(temporary))
				require.False(t, isSharedProviderRefreshError(temporary))
			}
		}
	}
}

func TestOpenAIRefreshRespectsRetryAfterWithoutDisablingAccount(t *testing.T) {
	for _, hint := range []string{"2", "120"} {
		t.Run(hint, func(t *testing.T) {
			repo := &tokenRefreshAccountRepo{}
			cfg := &config.Config{TokenRefresh: config.TokenRefreshConfig{MaxRetries: 3}}
			service := NewTokenRefreshService(repo, nil, nil, nil, nil, nil, nil, cfg, nil)
			account := &Account{ID: 12, Platform: PlatformOpenAI, Type: AccountTypeOAuth}
			err := OpenAIAuthenticatedError(502, "OPENAI_OAUTH_TOKEN_REFRESH_FAILED", "token refresh failed", 429, http.Header{"Retry-After": {hint}}, nil)
			refresher := &tokenRefresherStub{err: err}
			ctx, cancel := context.WithTimeout(t.Context(), 150*time.Millisecond)
			defer cancel()
			got := service.refreshWithRetry(ctx, account, refresher, refresher, time.Hour)
			if hint == "2" {
				require.ErrorIs(t, got, context.DeadlineExceeded)
			} else {
				require.ErrorIs(t, got, err)
			}
			require.Equal(t, 1, refresher.calls)
			require.Zero(t, repo.setErrorCalls)
			require.Zero(t, repo.updateCalls)
		})
	}
}
