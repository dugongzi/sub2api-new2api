//go:build unit

package handler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/DR-lin-eng/sub2api-no2api/internal/application/service"
	coderws "github.com/coder/websocket"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestGatewayChatCredentialStopDoesNotSelectAnotherAccountAndReturnsSafe503(t *testing.T) {
	gin.SetMode(gin.TestMode)
	stopErr := &service.UpstreamFailoverError{
		Stage:             service.GatewayFailureStageAccountAuth,
		Scope:             service.GatewayFailureScopeProvider,
		Reason:            service.GrokCredentialReasonProviderConfig,
		NextAccountAction: service.NextAccountStop,
		ClientStatusCode:  http.StatusTeapot,
		ClientMessage:     "invalid_client client_secret=must-not-leak",
	}
	state := NewFailoverState(3, false)
	action := state.HandleFailoverError(context.Background(), &mockTempUnscheduler{}, 71, service.PlatformGrok, 0, stopErr)

	require.Equal(t, FailoverExhausted, action)
	require.Zero(t, state.SwitchCount)
	require.Empty(t, state.FailedAccountIDs)

	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	(&GatewayHandler{}).handleCCFailoverExhausted(c, state.LastFailoverErr, false)

	require.Equal(t, http.StatusServiceUnavailable, recorder.Code)
	require.Contains(t, recorder.Body.String(), service.GrokCredentialUnavailableClientMessage)
	require.NotContains(t, recorder.Body.String(), "invalid_client")
	require.NotContains(t, recorder.Body.String(), "client_secret")
}

func TestGatewayChatAntigravityCredentialFailureReturnsActionableMessage(t *testing.T) {
	gin.SetMode(gin.TestMode)
	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)

	(&GatewayHandler{}).handleCCFailoverExhausted(c, &service.UpstreamFailoverError{
		StatusCode:        http.StatusUnauthorized,
		Stage:             service.GatewayFailureStageAccountAuth,
		Scope:             service.GatewayFailureScopeAccount,
		Reason:            service.AntigravityCredentialRejectedReason,
		NextAccountAction: service.NextAccountRetry,
		ClientStatusCode:  http.StatusBadGateway,
		ClientMessage:     service.AntigravityCredentialRejectedClientMessage,
		ResponseBody:      []byte(`{"error":{"message":"Invalid bearer token","refresh_token":"must-not-leak"}}`),
	}, false)

	require.Equal(t, http.StatusBadGateway, recorder.Code)
	require.Contains(t, recorder.Body.String(), service.AntigravityCredentialRejectedClientMessage)
	require.NotContains(t, strings.ToLower(recorder.Body.String()), "bearer")
	require.NotContains(t, strings.ToLower(recorder.Body.String()), "refresh_token")
}

func TestGatewayChatInferenceExhaustionRestoresRetryAfter(t *testing.T) {
	gin.SetMode(gin.TestMode)
	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)

	(&GatewayHandler{}).handleCCFailoverExhausted(c, &service.UpstreamFailoverError{
		StatusCode:      http.StatusTooManyRequests,
		ResponseHeaders: http.Header{"Retry-After": []string{"45"}},
	}, false)

	require.Equal(t, http.StatusTooManyRequests, recorder.Code)
	require.Equal(t, "45", recorder.Header().Get("Retry-After"))
}

func TestCredentialFailoverExhaustionReturnsFixedSafe503(t *testing.T) {
	gin.SetMode(gin.TestMode)
	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	h := &OpenAIGatewayHandler{}

	h.handleFailoverExhausted(c, &service.UpstreamFailoverError{
		Stage:             service.GatewayFailureStageAccountAuth,
		Scope:             service.GatewayFailureScopeAccount,
		Reason:            service.GrokCredentialReasonRevoked,
		NextAccountAction: service.NextAccountRetry,
		ClientStatusCode:  http.StatusTeapot,
		ClientMessage:     "invalid_grant refresh_token=must-not-leak",
	}, false)

	require.Equal(t, http.StatusServiceUnavailable, recorder.Code)
	require.Contains(t, recorder.Body.String(), service.GrokCredentialUnavailableClientMessage)
	require.NotContains(t, strings.ToLower(recorder.Body.String()), "invalid_grant")
	require.NotContains(t, strings.ToLower(recorder.Body.String()), "refresh_token")
	require.NotContains(t, recorder.Body.String(), "must-not-leak")
}

func TestAgentIdentityCredentialFailoverExhaustionReturnsOpenAISafe503(t *testing.T) {
	gin.SetMode(gin.TestMode)
	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	h := &OpenAIGatewayHandler{}

	h.handleFailoverExhausted(c, &service.UpstreamFailoverError{
		Stage:             service.GatewayFailureStageAccountAuth,
		Scope:             service.GatewayFailureScopeAccount,
		Reason:            service.GatewayFailureReason("openai_agent_identity_auth_failed"),
		NextAccountAction: service.NextAccountRetry,
		ClientStatusCode:  http.StatusServiceUnavailable,
		ClientMessage:     service.OpenAIAgentIdentityUnavailableClientMessage,
	}, false)

	require.Equal(t, http.StatusServiceUnavailable, recorder.Code)
	require.Contains(t, recorder.Body.String(), service.OpenAIAgentIdentityUnavailableClientMessage)
	require.NotContains(t, recorder.Body.String(), service.GrokCredentialUnavailableClientMessage)
}

func TestInferenceFailoverExhaustionRestoresRetryAfter(t *testing.T) {
	gin.SetMode(gin.TestMode)
	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	h := &OpenAIGatewayHandler{}

	h.handleFailoverExhausted(c, &service.UpstreamFailoverError{
		StatusCode:      http.StatusTooManyRequests,
		ResponseHeaders: http.Header{"Retry-After": []string{"17"}},
	}, false)

	require.Equal(t, http.StatusTooManyRequests, recorder.Code)
	require.Equal(t, "17", recorder.Header().Get("Retry-After"))
}

func TestOpenAIOAuthGatewayLimitReturnsLocal429AfterAccountFailoverExhaustion(t *testing.T) {
	gin.SetMode(gin.TestMode)
	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	h := &OpenAIGatewayHandler{}
	failoverErr := &service.UpstreamFailoverError{
		StatusCode:        http.StatusTooManyRequests,
		Scope:             service.GatewayFailureScopeAccount,
		Reason:            service.GatewayFailureReason("openai_oauth_account_rate_limit"),
		NextAccountAction: service.NextAccountRetry,
		ClientStatusCode:  http.StatusTooManyRequests,
		ClientMessage:     "OpenAI OAuth account request rate limit exceeded",
		ResponseHeaders:   http.Header{"Retry-After": []string{"3"}},
	}

	require.True(t, failoverErr.ShouldRetryNextAccount())
	require.False(t, failoverErr.ShouldReportAccountScheduleFailure())
	h.handleFailoverExhausted(c, failoverErr, false)

	require.Equal(t, http.StatusTooManyRequests, recorder.Code)
	require.Equal(t, "3", recorder.Header().Get("Retry-After"))
	require.Contains(t, recorder.Body.String(), "rate_limit_error")
}

func TestOpenAIOAuthGatewayLimitReturnsAnthropic429AfterAccountFailoverExhaustion(t *testing.T) {
	gin.SetMode(gin.TestMode)
	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	h := &OpenAIGatewayHandler{}
	failoverErr := &service.UpstreamFailoverError{
		StatusCode:        http.StatusTooManyRequests,
		Scope:             service.GatewayFailureScopeAccount,
		Reason:            service.GatewayFailureReason("openai_oauth_account_rate_limit"),
		NextAccountAction: service.NextAccountRetry,
		ClientStatusCode:  http.StatusTooManyRequests,
		ClientMessage:     "OpenAI OAuth account request rate limit exceeded",
		ResponseHeaders:   http.Header{"Retry-After": []string{"4"}},
	}

	require.True(t, failoverErr.ShouldRetryNextAccount())
	require.False(t, failoverErr.ShouldReportAccountScheduleFailure())
	h.handleAnthropicFailoverExhausted(c, failoverErr, false)

	require.Equal(t, http.StatusTooManyRequests, recorder.Code)
	require.Equal(t, "4", recorder.Header().Get("Retry-After"))
	require.Contains(t, recorder.Body.String(), "rate_limit_error")
}

func TestFailoverExhaustionRejectsSecretBearingRetryAfter(t *testing.T) {
	gin.SetMode(gin.TestMode)
	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	h := &OpenAIGatewayHandler{}

	h.handleFailoverExhausted(c, &service.UpstreamFailoverError{
		StatusCode:      http.StatusTooManyRequests,
		ResponseHeaders: http.Header{"Retry-After": []string{"refresh_token=must-not-leak"}},
	}, false)

	require.Equal(t, http.StatusTooManyRequests, recorder.Code)
	require.Empty(t, recorder.Header().Get("Retry-After"))
	require.NotContains(t, recorder.Body.String(), "must-not-leak")
}

func TestFailoverExhaustionCapsFarFutureRetryAfterDate(t *testing.T) {
	gin.SetMode(gin.TestMode)
	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	h := &OpenAIGatewayHandler{}

	h.handleFailoverExhausted(c, &service.UpstreamFailoverError{
		StatusCode: http.StatusTooManyRequests,
		ResponseHeaders: http.Header{
			"Retry-After": []string{time.Now().Add(30 * 24 * time.Hour).UTC().Format(http.TimeFormat)},
		},
	}, false)

	require.Equal(t, http.StatusTooManyRequests, recorder.Code)
	require.Equal(t, "300", recorder.Header().Get("Retry-After"),
		"absurd upstream windows must be capped instead of forwarded verbatim")
}

func TestFailoverExhaustionConvertsRetryAfterDateToSeconds(t *testing.T) {
	gin.SetMode(gin.TestMode)
	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	h := &OpenAIGatewayHandler{}
	retryAfter := time.Now().Add(time.Hour).UTC().Format(http.TimeFormat)

	h.handleFailoverExhausted(c, &service.UpstreamFailoverError{
		StatusCode:      http.StatusTooManyRequests,
		ResponseHeaders: http.Header{"Retry-After": []string{retryAfter}},
	}, false)

	require.Equal(t, http.StatusTooManyRequests, recorder.Code)
	require.Equal(t, "300", recorder.Header().Get("Retry-After"),
		"dates are converted to integer seconds and capped")
}

func TestOpsClassificationTreatsCredentialFailureAsAuthNotInference(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Set(service.OpsUpstreamStatusCodeKey, http.StatusForbidden)
	c.Set(service.OpsUpstreamErrorMessageKey, "stale inference message")
	c.Set(service.OpsUpstreamErrorDetailKey, "stale inference detail")
	c.Set(service.OpsUpstreamErrorsKey, []*service.OpsUpstreamErrorEvent{
		{Stage: string(service.GatewayFailureStageInference), UpstreamStatusCode: http.StatusForbidden, Message: "stale inference message", Detail: "stale inference detail"},
		{
			Stage:              string(service.GatewayFailureStageAccountAuth),
			Scope:              string(service.GatewayFailureScopeAccount),
			Reason:             string(service.GrokCredentialReasonRevoked),
			UpstreamStatusCode: 0,
			Message:            "Grok OAuth credentials require account action",
		},
	})

	phase, _, owner, source := classifyOpsErrorLog(c, "upstream_error", service.GrokCredentialUnavailableClientMessage, "", http.StatusServiceUnavailable)
	require.Equal(t, "account_auth", phase)
	require.Equal(t, "provider", owner)
	require.Equal(t, "gateway", source)

	entry := &service.OpsInsertErrorLogInput{}
	applyOpsUpstreamFieldsFromContext(c, entry)
	require.NotNil(t, entry.UpstreamStatusCode)
	require.Zero(t, *entry.UpstreamStatusCode)
	require.NotNil(t, entry.UpstreamErrorMessage)
	require.Equal(t, "Grok OAuth credentials require account action", *entry.UpstreamErrorMessage)
	require.Nil(t, entry.UpstreamErrorDetail)
	require.Len(t, entry.UpstreamErrors, 2)
	require.Equal(t, http.StatusForbidden, entry.UpstreamErrors[0].UpstreamStatusCode)
}

func TestOpsRecoveredCredentialFailoverUsesAccountAuthAttribution(t *testing.T) {
	setupOpsErrorLogTestQueue(t, 2)
	gin.SetMode(gin.TestMode)
	ops := service.NewOpsService(nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil)
	router := gin.New()
	router.Use(OpsErrorLoggerMiddleware(ops))
	router.GET("/openai/v1/responses", func(c *gin.Context) {
		c.Set(service.OpsUpstreamErrorsKey, []*service.OpsUpstreamErrorEvent{
			{Stage: string(service.GatewayFailureStageInference), UpstreamStatusCode: http.StatusForbidden, Message: "earlier inference failure"},
			{
				Stage: string(service.GatewayFailureStageAccountAuth), Scope: string(service.GatewayFailureScopeAccount),
				Reason: string(service.GrokCredentialReasonRevoked), Message: "Grok OAuth credentials require account action",
			},
		})
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/openai/v1/responses", nil))

	require.Equal(t, http.StatusOK, recorder.Code)
	require.Equal(t, int64(1), OpsErrorLogQueueLength())
	job := <-opsErrorLogQueue
	require.Equal(t, http.StatusOK, job.entry.StatusCode)
	require.Equal(t, "account_auth", job.entry.ErrorPhase)
	require.Equal(t, "provider", job.entry.ErrorOwner)
	require.Equal(t, "gateway", job.entry.ErrorSource)
	require.Contains(t, job.entry.ErrorMessage, "Recovered account authentication failure")
	require.NotContains(t, job.entry.ErrorMessage, "403")
	require.NotContains(t, job.entry.ErrorMessage, "earlier inference failure")
	require.NotNil(t, job.entry.UpstreamStatusCode)
	require.Zero(t, *job.entry.UpstreamStatusCode)
	require.Nil(t, job.entry.UpstreamErrors)
	require.NotNil(t, job.entry.UpstreamErrorsJSON)
	events, err := service.ParseOpsUpstreamErrors(*job.entry.UpstreamErrorsJSON)
	require.NoError(t, err)
	require.Len(t, events, 2)
	require.Equal(t, http.StatusForbidden, events[0].UpstreamStatusCode)
}

func TestOpenAIWebSocketCredentialFailoverExhaustionRecordsFilteredOpsFailure(t *testing.T) {
	setupOpsErrorLogTestQueue(t, 2)
	gin.SetMode(gin.TestMode)
	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	c.Request = httptest.NewRequest(http.MethodGet, "/v1/responses", nil)
	service.SetOpenAIClientTransport(c, service.OpenAIClientTransportWS)
	service.BeginOpsStreamTurn(c, 1)
	c.Set(service.OpsUpstreamStatusCodeKey, 0)
	c.Set(service.OpsUpstreamErrorMessageKey, "Grok OAuth credentials require account action")
	c.Set(service.OpsUpstreamErrorsKey, []*service.OpsUpstreamErrorEvent{
		{Stage: string(service.GatewayFailureStageInference), UpstreamStatusCode: http.StatusForbidden, Message: "visible inference retry"},
		{Stage: string(service.GatewayFailureStageInference), UpstreamStatusCode: http.StatusBadGateway, Message: "hidden retry secret", SkipMonitoring: true},
		{Stage: string(service.GatewayFailureStageAccountAuth), Message: "Grok OAuth credentials require account action"},
	})

	closeOpenAIWSFailoverExhausted(c, nil, &service.UpstreamFailoverError{
		Stage:             service.GatewayFailureStageAccountAuth,
		Scope:             service.GatewayFailureScopeAccount,
		Reason:            service.GrokCredentialReasonRevoked,
		NextAccountAction: service.NextAccountRetry,
		ClientMessage:     "invalid_grant refresh_token=must-not-leak",
	})

	require.Equal(t, http.StatusOK, recorder.Code)
	ops := service.NewOpsService(nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil)
	logOpsStreamError(c, ops, http.StatusSwitchingProtocols)

	require.Equal(t, int64(1), OpsErrorLogQueueLength())
	job := <-opsErrorLogQueue
	require.Equal(t, http.StatusServiceUnavailable, job.entry.StatusCode)
	require.Equal(t, "account_auth", job.entry.ErrorPhase)
	require.Equal(t, "provider", job.entry.ErrorOwner)
	require.Equal(t, "gateway", job.entry.ErrorSource)
	require.Contains(t, job.entry.ErrorMessage, service.GrokCredentialUnavailableClientMessage)
	require.NotContains(t, job.entry.ErrorMessage, "invalid_grant")
	require.NotNil(t, job.entry.UpstreamStatusCode)
	require.Zero(t, *job.entry.UpstreamStatusCode)
	require.NotNil(t, job.entry.UpstreamErrorsJSON)
	events, err := service.ParseOpsUpstreamErrors(*job.entry.UpstreamErrorsJSON)
	require.NoError(t, err)
	require.Len(t, events, 2)
	require.Equal(t, "visible inference retry", events[0].Message)
	require.Equal(t, "Grok OAuth credentials require account action", events[1].Message)
}

func TestOpenAIWebSocketCredentialFailoverExhaustionSendsCloseAndQueuesOpsFailure(t *testing.T) {
	setupOpsErrorLogTestQueue(t, 2)
	gin.SetMode(gin.TestMode)
	const requestID = "ws-credential-exhausted-request"
	ops := service.NewOpsService(nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil)
	router := gin.New()
	router.Use(OpsErrorLoggerMiddleware(ops))
	router.GET("/v1/responses", func(c *gin.Context) {
		c.Header("X-Request-Id", requestID)
		conn, err := coderws.Accept(c.Writer, c.Request, nil)
		if err != nil {
			return
		}
		defer func() { _ = conn.CloseNow() }()

		service.SetOpenAIClientTransport(c, service.OpenAIClientTransportWS)
		service.BeginOpsStreamTurn(c, 1)
		c.Set(service.OpsUpstreamStatusCodeKey, 0)
		c.Set(service.OpsUpstreamErrorMessageKey, "Grok OAuth credentials require account action")
		c.Set(service.OpsUpstreamErrorsKey, []*service.OpsUpstreamErrorEvent{
			{Stage: string(service.GatewayFailureStageInference), UpstreamStatusCode: http.StatusForbidden, Message: "visible inference retry"},
			{Stage: string(service.GatewayFailureStageInference), UpstreamStatusCode: http.StatusBadGateway, Message: "hidden retry secret", SkipMonitoring: true},
			{Stage: string(service.GatewayFailureStageAccountAuth), Message: "Grok OAuth credentials require account action"},
		})
		closeOpenAIWSFailoverExhausted(c, conn, &service.UpstreamFailoverError{
			Stage:             service.GatewayFailureStageAccountAuth,
			Scope:             service.GatewayFailureScopeAccount,
			Reason:            service.GrokCredentialReasonRevoked,
			NextAccountAction: service.NextAccountRetry,
			ClientMessage:     "invalid_grant refresh_token=must-not-leak",
		})
	})

	server := httptest.NewServer(router)
	defer server.Close()

	dialCtx, cancelDial := context.WithTimeout(context.Background(), 3*time.Second)
	conn, response, err := coderws.Dial(dialCtx, "ws"+strings.TrimPrefix(server.URL, "http")+"/v1/responses", nil)
	cancelDial()
	require.NoError(t, err)
	defer func() { _ = conn.CloseNow() }()
	require.Equal(t, http.StatusSwitchingProtocols, response.StatusCode)

	readCtx, cancelRead := context.WithTimeout(context.Background(), 3*time.Second)
	_, _, readErr := conn.Read(readCtx)
	cancelRead()
	var closeErr coderws.CloseError
	require.ErrorAs(t, readErr, &closeErr)
	require.Equal(t, coderws.StatusTryAgainLater, closeErr.Code)
	require.Equal(t, service.GrokCredentialUnavailableClientMessage, closeErr.Reason)
	require.NotContains(t, closeErr.Reason, "invalid_grant")
	require.NotContains(t, closeErr.Reason, "refresh_token")
	require.NotContains(t, closeErr.Reason, "must-not-leak")

	var job opsErrorLogJob
	select {
	case job = <-opsErrorLogQueue:
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for Ops error log entry")
	}
	require.Equal(t, requestID, job.entry.RequestID)
	require.Equal(t, http.StatusServiceUnavailable, job.entry.StatusCode)
	require.Equal(t, "account_auth", job.entry.ErrorPhase)
	require.Equal(t, "provider", job.entry.ErrorOwner)
	require.Equal(t, "gateway", job.entry.ErrorSource)
	require.Contains(t, job.entry.ErrorMessage, service.GrokCredentialUnavailableClientMessage)
	require.NotContains(t, job.entry.ErrorMessage, "invalid_grant")
	require.NotNil(t, job.entry.UpstreamStatusCode)
	require.Zero(t, *job.entry.UpstreamStatusCode)
	require.NotNil(t, job.entry.UpstreamErrorsJSON)
	events, err := service.ParseOpsUpstreamErrors(*job.entry.UpstreamErrorsJSON)
	require.NoError(t, err)
	require.Len(t, events, 2)
	require.Equal(t, "visible inference retry", events[0].Message)
	require.Equal(t, "Grok OAuth credentials require account action", events[1].Message)
}

func TestFailoverExhaustionUsesBodyRetryAfterMs(t *testing.T) {
	gin.SetMode(gin.TestMode)
	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	h := &OpenAIGatewayHandler{}

	h.handleFailoverExhausted(c, &service.UpstreamFailoverError{
		StatusCode:   http.StatusTooManyRequests,
		ResponseBody: []byte(`{"error":{"headers":{"retry-after-ms":"1500"}}}`),
	}, false)

	require.Equal(t, http.StatusTooManyRequests, recorder.Code)
	require.Equal(t, "2", recorder.Header().Get("Retry-After"),
		"body-provided millisecond hints are converted to whole seconds")
}

func TestFailoverExhaustionCapacityShedOmitsRetryAfter(t *testing.T) {
	gin.SetMode(gin.TestMode)
	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	h := &OpenAIGatewayHandler{}

	h.handleFailoverExhausted(c, &service.UpstreamFailoverError{
		StatusCode:      http.StatusTooManyRequests,
		Scope:           service.GatewayFailureScopeRequest,
		ResponseHeaders: http.Header{"Retry-After": []string{"480"}},
		ResponseBody: []byte(`{"error":{"type":"server_error","code":"server_is_overloaded",` +
			`"message":"Our servers are currently overloaded. Please try again later."}}`),
	}, false)

	require.NotEmpty(t, recorder.Body.String())
	require.Empty(t, recorder.Header().Get("Retry-After"),
		"capacity-shed windows must not be forwarded; clients would sleep through a transient blip")
}

func TestCapacityRetryKeepaliveAndExhaustion(t *testing.T) {
	for _, stream := range []bool{false, true} {
		rec := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(rec)
		c.Request = httptest.NewRequest(http.MethodPost, "/v1/responses", nil)
		if stream {
			stop := service.StartOpenAICapacityRetryKeepalive(c, time.Hour)
			require.Contains(t, rec.Body.String(), ": keepalive")
			require.Equal(t, -1, service.OpenAICompactKeepaliveAdjustedWrittenSize(c))
			defer stop()
		}
		h := &OpenAIGatewayHandler{}
		h.handleFailoverExhausted(c, &service.UpstreamFailoverError{StatusCode: 429, Scope: service.GatewayFailureScopeRequest, OpenAICapacityShed: true, PreserveUpstreamResponse: true, ResponseHeaders: http.Header{"Retry-After": {"450"}}, ResponseBody: []byte(`{"error":{"message":"private capacity detail"}}`)}, false)
		require.Empty(t, rec.Header().Get("Retry-After"))
		require.NotContains(t, rec.Body.String(), "private capacity detail")
		if stream {
			require.Equal(t, 200, rec.Code)
			require.Contains(t, rec.Body.String(), "response.failed")
		} else {
			require.Equal(t, 503, rec.Code)
			require.Contains(t, rec.Body.String(), "server_error")
		}
	}
}

func TestCapacityRetryDoesNotRestartAfterContent(t *testing.T) {
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest(http.MethodPost, "/v1/responses", nil)
	_, err := c.Writer.WriteString("data: partial")
	require.NoError(t, err)
	before := c.Writer
	stop := service.StartOpenAICapacityRetryKeepalive(c, time.Hour)
	defer stop()
	require.Same(t, before, c.Writer)
	require.Equal(t, "data: partial", rec.Body.String())
}
