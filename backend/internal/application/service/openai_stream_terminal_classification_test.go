package service

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

// 上游把账号/工作区/组织不可用写成结构化 code；这是凭据状态故障，
// 必须与请求级 403 区分开。自由文本（可能回显用户输入）不作为依据。
func TestOpenAIUpstreamAccessStateClassification(t *testing.T) {
	tests := []struct {
		name string
		body string
		want bool
	}{
		{"workspace_code", `{"detail":{"code":"deactivated_workspace"}}`, true},
		{"disabled_account_message", `{"error":{"message":"Your account is disabled"}}`, false},
		{"suspended_workspace_message", `{"response":{"error":{"message":"This workspace has been suspended"}}}`, false},
		{"deactivated_organization_message", `{"detail":{"message":"The organization is deactivated"}}`, false},
		{"scalar_detail", `{"detail":"This workspace has been disabled"}`, false},
		{"suspended_org_code", `{"error":{"code":"org_suspended"}}`, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body := []byte(tt.body)
			require.Equal(t, tt.want, isOpenAIUpstreamAccessStateError("", body))
			if !tt.want {
				return
			}
			require.True(t, (&OpenAIGatewayService{}).shouldFailoverOpenAIUpstreamResponse(http.StatusForbidden, "", body))
			require.True(t, shouldFailoverOpenAIPassthroughResponse(&Account{Type: AccountTypeOAuth}, http.StatusForbidden, body))

			err := newOpenAIUpstreamFailoverError(http.StatusForbidden, nil, body, "", true)
			require.True(t, err.IsCredentialFailure())
			require.Equal(t, GatewayFailureScopeAccount, err.Scope)
			require.Equal(t, OpenAIUpstreamAccessStateReason, err.Reason)
			require.Equal(t, NextAccountRetry, err.NextAccountAction)
			require.False(t, err.RetryableOnSameAccount)
			require.Equal(t, http.StatusBadGateway, err.ClientStatusCode)
			require.Equal(t, openAIUpstreamAccessUnavailableClientMessage, err.ClientMessage)
		})
	}
}

func TestOpenAIUpstreamAccessStateIgnoresEchoedJSON(t *testing.T) {
	body := []byte(`{"error":{"code":"invalid_request_error","message":"Invalid input"},"echo":{"prompt":"my account is disabled"}}`)
	require.False(t, isOpenAIUpstreamAccessStateError("", body))
	require.False(t, shouldFailoverOpenAIPassthroughResponse(&Account{Type: AccountTypeOAuth}, http.StatusBadRequest, body))
}

func TestOpenAIHTTPAccessStateDoesNotTrustBadRequestMessage(t *testing.T) {
	body := []byte(`{"error":{"type":"invalid_request_error","code":"unknown_parameter","message":"Unknown parameter: account disabled"}}`)
	svc := &OpenAIGatewayService{}

	require.False(t, isOpenAIUpstreamAccessStateError("", body), "free-form stream messages are not durable account evidence")
	require.False(t, isOpenAIHTTPUpstreamAccessStateError(http.StatusBadRequest, "", body))
	require.False(t, svc.shouldFailoverOpenAIUpstreamResponse(http.StatusBadRequest, "", body))
	require.False(t, shouldFailoverOpenAIPassthroughResponse(&Account{Type: AccountTypeOAuth}, http.StatusBadRequest, body))

	err := newOpenAIUpstreamFailoverError(http.StatusBadRequest, nil, body, "", false)
	require.False(t, err.IsCredentialFailure())
}

func TestOpenAIStreamSemanticStatusPreservedAcrossTerminalShapes(t *testing.T) {
	tests := []struct {
		name         string
		body         string
		status       int
		wantFailover bool
	}{
		{"unauthorized", `{"type":"error","error":{"type":"authentication_error","code":"invalid_api_key","message":"unauthorized"}}`, http.StatusUnauthorized, true},
		{"forbidden", `{"type":"response.failed","response":{"error":{"type":"permission_error","message":"forbidden"}}}`, http.StatusForbidden, false},
		{"rate_limit", `{"error":{"type":"rate_limit_error","code":"rate_limit_exceeded","message":"slow down"}}`, http.StatusTooManyRequests, true},
		{"overload_529", `{"type":"error","error":{"status_code":529,"code":"overloaded","message":"overloaded"}}`, 529, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			payload := []byte(tt.body)
			message := extractOpenAISSEErrorMessage(payload)
			require.Equal(t, tt.status, openAIStreamFailureStatus(payload, message))
			require.Equal(t, tt.wantFailover, openAIStreamErrorEventShouldFailover(payload, message))
		})
	}
}

// 不少 OpenAI 兼容上游在流内错误对象里用 status 而不是 status_code 报告状态码。
// 只认 status_code 会把它们降级成通用 502，账号健康与 failover 判定随之失效。
func TestOpenAIStreamSemanticStatusHonorsErrorStatusAlias(t *testing.T) {
	tests := []struct {
		name         string
		body         string
		status       int
		wantFailover bool
	}{
		{
			name:         "response.error.status unauthorized",
			body:         `{"type":"response.failed","response":{"error":{"code":"server_error","status":401,"message":"upstream rejected the key"}}}`,
			status:       http.StatusUnauthorized,
			wantFailover: true,
		},
		{
			name:         "error.status rate limited",
			body:         `{"type":"error","error":{"code":"server_error","status":429,"message":"upstream is busy"}}`,
			status:       http.StatusTooManyRequests,
			wantFailover: true,
		},
		{
			name:         "error.status overloaded",
			body:         `{"type":"error","error":{"code":"server_error","status":529,"message":"upstream is overloaded"}}`,
			status:       529,
			wantFailover: true,
		},
		{
			name:   "response.error.status forbidden without account signal",
			body:   `{"type":"response.failed","response":{"error":{"code":"server_error","status":403,"message":"request was rejected"}}}`,
			status: http.StatusForbidden,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			payload := []byte(tt.body)
			message := extractOpenAISSEErrorMessage(payload)
			require.Equal(t, tt.status, openAIStreamFailureStatus(payload, message))
			require.Equal(t, tt.wantFailover, openAIStreamErrorEventShouldFailover(payload, message))
			require.Equal(t, tt.wantFailover, openAIStreamFailedEventShouldFailover(payload, message))
		})
	}
}

func TestOpenAIStreamCredentialAuthFailureHonorsErrorStatusAlias(t *testing.T) {
	require.True(t, openAIStreamCredentialAuthFailure([]byte(`{"type":"error","error":{"code":"server_error","status":401,"message":"credential rejected"}}`)))
	require.True(t, openAIStreamCredentialAuthFailure([]byte(`{"type":"response.failed","response":{"error":{"code":"server_error","status":401,"message":"credential rejected"}}}`)))
	require.False(t, openAIStreamCredentialAuthFailure([]byte(`{"type":"response.failed","response":{"error":{"code":"server_error","status":500,"message":"transient upstream failure"}}}`)))
}

// 上游把 status 报成 5xx 时仍然是通用上游故障：既不改账号状态，也不冒充认证/限流。
func TestOpenAIStreamErrorStatusAliasKeepsGeneric5xxUnclassified(t *testing.T) {
	payload := []byte(`{"type":"response.failed","response":{"error":{"code":"server_error","status":500,"type":"server_error","message":"rv_shape_invalid: temporary response validation failure"}}}`)
	message := extractOpenAISSEErrorMessage(payload)

	require.Equal(t, http.StatusBadGateway, openAIStreamFailureStatus(payload, message))
	require.False(t, openAIStreamCredentialAuthFailure(payload))
	require.True(t, openAIStreamFailedEventShouldFailover(payload, message))
}

func TestOpenAIStreamBareErrorUsesSemanticFailover(t *testing.T) {
	payload := []byte(`{"error":{"type":"rate_limit_error","code":"rate_limit_exceeded","message":"slow down"}}`)
	require.True(t, openAIStreamErrorEventShouldFailover(payload, "slow down"))
}

func TestOpenAIStream403FailoverRequiresStructuredAccountCredentialSignal(t *testing.T) {
	tests := []struct {
		name    string
		payload string
		want    bool
	}{
		{
			name:    "ordinary permission error",
			payload: `{"type":"response.failed","response":{"error":{"type":"permission_error","code":"forbidden","message":"access denied for this request"}}}`,
		},
		{
			name:    "explicit 403 request status",
			payload: `{"type":"error","error":{"type":"permission_error","code":"forbidden","status_code":403,"message":"forbidden content"}}`,
		},
		{
			name:    "structured access state",
			payload: `{"type":"response.failed","response":{"error":{"code":"workspace_suspended","message":"workspace is suspended"}}}`,
			want:    true,
		},
		{
			name:    "explicit credential auth code",
			payload: `{"type":"error","error":{"type":"permission_error","code":"invalid_api_key","status_code":403,"message":"credential rejected"}}`,
			want:    true,
		},
		{
			name:    "explicit authentication type",
			payload: `{"type":"error","error":{"type":"authentication_error","status_code":403,"message":"credential rejected"}}`,
			want:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			payload := []byte(tt.payload)
			message := extractOpenAISSEErrorMessage(payload)
			require.Equal(t, http.StatusForbidden, openAIStreamFailureStatus(payload, message))
			require.Equal(t, tt.want, openAIStreamFailedEventShouldFailover(payload, message))
			require.Equal(t, tt.want, openAIStreamErrorEventShouldFailover(payload, message))
		})
	}
}

// 流内 403 常常是请求级权限拒绝：终态副作用不得据此封禁账号。
func TestOpenAIStreamTerminal403GatesAccountSideEffects(t *testing.T) {
	svc := &OpenAIGatewayService{}
	account := &Account{ID: 918, Platform: PlatformOpenAI, Type: AccountTypeOAuth}

	requestScoped := []byte(`{"type":"error","error":{"type":"permission_error","code":"forbidden","status_code":403,"message":"access denied for this request"}}`)
	status, disabled := svc.handleOpenAIStreamTerminalAccountSideEffects(nil, account, requestScoped, "access denied", nil)
	require.Equal(t, http.StatusForbidden, status)
	require.False(t, disabled)

	credential := []byte(`{"type":"response.failed","response":{"error":{"code":"workspace_suspended","message":"workspace is suspended"}}}`)
	status, _ = svc.handleOpenAIStreamTerminalAccountSideEffects(nil, account, credential, "workspace is suspended", nil)
	require.Equal(t, http.StatusForbidden, status)
}

// 容量降载只对 OpenAI 平台账号做终态副作用；其它平台只保留语义状态码。
func TestOpenAIStreamTerminalCapacityShedSkipsNonOpenAIPlatform(t *testing.T) {
	svc := &OpenAIGatewayService{}
	payload := []byte(`{"type":"response.failed","response":{"error":{"code":"server_is_overloaded","message":"Our servers are currently overloaded. Please try again later."}}}`)

	status, disabled := svc.handleOpenAIStreamTerminalAccountSideEffects(
		nil, &Account{ID: 1, Platform: PlatformGrok, Type: AccountTypeOAuth}, payload, "overloaded", nil,
	)
	require.Equal(t, http.StatusServiceUnavailable, status)
	require.False(t, disabled)
}

// 流式容量降载耗尽时，必须保留上游可执行的重载消息与请求级作用域。
func TestOpenAIStreamFailoverCarriesCapacityClientMessage(t *testing.T) {
	svc := &OpenAIGatewayService{}
	account := &Account{ID: 42, Platform: PlatformOpenAI, Type: AccountTypeAPIKey}
	payload := []byte(`{"type":"response.failed","response":{"error":{"code":"server_is_overloaded","message":"Our servers are currently overloaded. Please try again later."}}}`)

	err := svc.newOpenAIStreamFailoverError(nil, account, true, "rid", payload, "overloaded", nil)

	require.Equal(t, http.StatusServiceUnavailable, err.StatusCode)
	require.Equal(t, http.StatusServiceUnavailable, err.ClientStatusCode)
	require.Contains(t, err.ClientMessage, "overloaded")
	require.NotContains(t, err.ClientMessage, "server_is_overloaded")
	require.Equal(t, GatewayFailureScopeRequest, err.Scope)
	require.True(t, err.IsOpenAICapacityShed())
	require.NotNil(t, err.StreamFailedFrame)
	require.Equal(t, PlatformOpenAI, err.StreamFailedFrame.Platform)
	require.Equal(t, payload, err.StreamFailedFrame.Payload)
}

// 非类型化的流失败仍沿用通用信封，避免内部 payload 泄漏给客户端。
func TestOpenAIStreamFailoverUsesGenericEnvelopeForUnclassifiedFailure(t *testing.T) {
	svc := &OpenAIGatewayService{}
	account := &Account{ID: 43, Platform: PlatformOpenAI, Type: AccountTypeAPIKey}
	payload := []byte(`{"type":"response.failed","response":{"error":{"code":"server_error","message":"unexpected internal marker"}}}`)

	err := svc.newOpenAIStreamFailoverError(nil, account, true, "rid", payload, "failed", nil)

	require.Equal(t, http.StatusBadGateway, err.StatusCode)
	require.NotContains(t, string(err.ResponseBody), "unexpected internal marker")
	require.NotNil(t, err.StreamFailedFrame, "帧必须保留，供耗尽后透传规则匹配")
}

func TestApplyOpenAIStreamFailedFrameRuleRequiresFrame(t *testing.T) {
	status, errType, msg, ok := ApplyOpenAIStreamFailedFrameRule(nil, nil)
	require.False(t, ok)
	require.Zero(t, status)
	require.Empty(t, errType)
	require.Empty(t, msg)

	status, _, _, ok = ApplyOpenAIStreamFailedFrameRule(nil, &UpstreamFailoverError{})
	require.False(t, ok)
	require.Zero(t, status)
}
