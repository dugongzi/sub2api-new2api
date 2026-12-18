package service

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/tidwall/gjson"
)

func classifyOpenAIWSAcquireError(err error) string {
	if err == nil {
		return "acquire_conn"
	}
	var dialErr *openAIWSDialError
	if errors.As(err, &dialErr) {
		switch dialErr.StatusCode {
		case 426:
			return "upgrade_required"
		case 401, 403:
			return "auth_failed"
		case 429:
			return "upstream_rate_limited"
		}
		if dialErr.StatusCode >= 500 {
			return "upstream_5xx"
		}
		return "dial_failed"
	}
	if errors.Is(err, errOpenAIWSConnQueueFull) {
		return "conn_queue_full"
	}
	if errors.Is(err, errOpenAIWSPreferredConnUnavailable) {
		return "preferred_conn_unavailable"
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return "acquire_timeout"
	}
	return "acquire_conn"
}

func isOpenAIWSRateLimitError(codeRaw, errTypeRaw, msgRaw string) bool {
	code := strings.ToLower(strings.TrimSpace(codeRaw))
	errType := strings.ToLower(strings.TrimSpace(errTypeRaw))
	msg := strings.ToLower(strings.TrimSpace(msgRaw))

	if strings.Contains(errType, "rate_limit") || strings.Contains(errType, "usage_limit") {
		return true
	}
	if strings.Contains(code, "rate_limit") || strings.Contains(code, "usage_limit") || strings.Contains(code, "insufficient_quota") {
		return true
	}
	if strings.Contains(msg, "usage limit") && strings.Contains(msg, "reached") {
		return true
	}
	if strings.Contains(msg, "rate limit") && (strings.Contains(msg, "reached") || strings.Contains(msg, "exceeded")) {
		return true
	}
	return false
}

// isOpenAIWSOverloadError is deliberately narrower than the generic 5xx
// classifier.  Codex emits this condition as either a typed error event or a
// response.failed envelope, and some compatible upstreams omit the error code
// while retaining the canonical message.  Only this explicit capacity signal
// is safe to replay before semantic output.
func isOpenAIWSOverloadError(codeRaw, errTypeRaw, msgRaw string) bool {
	code := strings.ToLower(strings.TrimSpace(codeRaw))
	errType := strings.ToLower(strings.TrimSpace(errTypeRaw))
	msg := strings.ToLower(strings.TrimSpace(msgRaw))
	switch code {
	case "server_is_overloaded", "slow_down":
		return true
	}
	if isOpenAICapacityShedMessage(msg) {
		return true
	}
	if strings.Contains(errType, "service_unavailable") ||
		strings.Contains(errType, "overload") ||
		strings.Contains(errType, "slow_down") {
		return true
	}
	return false
}

// isOpenAIWSOverloadPayload handles both WS event shapes.  A 503-only
// response.failed envelope is included because a few upstream gateways omit
// the semantic code and message entirely.
func isOpenAIWSOverloadPayload(payload []byte) bool {
	if len(payload) == 0 {
		return false
	}
	if isOpenAIUpstreamCapacityShedEvent(payload) {
		return true
	}
	if openAIWSPayloadStatusCode(payload) == http.StatusServiceUnavailable {
		return true
	}
	code := strings.TrimSpace(gjson.GetBytes(payload, "error.code").String())
	if code == "" {
		code = strings.TrimSpace(gjson.GetBytes(payload, "response.error.code").String())
	}
	errType := strings.TrimSpace(gjson.GetBytes(payload, "error.type").String())
	if errType == "" {
		errType = strings.TrimSpace(gjson.GetBytes(payload, "response.error.type").String())
	}
	msg := strings.TrimSpace(gjson.GetBytes(payload, "error.message").String())
	if msg == "" {
		msg = strings.TrimSpace(gjson.GetBytes(payload, "response.error.message").String())
	}
	return isOpenAIWSOverloadError(code, errType, msg)
}

// newOpenAIWSOverloadFailoverError keeps the original event body and
// handshake headers.  The HTTP handler can therefore run its normal bounded
// account loop and, when exhausted, return the upstream's useful diagnostics
// instead of a synthetic generic 502.
func newOpenAIWSOverloadFailoverError(headers http.Header, payload []byte, message string) *UpstreamFailoverError {
	status := openAIWSPayloadStatusCode(payload)
	if status < http.StatusInternalServerError || status > 599 {
		status = http.StatusServiceUnavailable
	}
	err := newOpenAIUpstreamFailoverError(
		status,
		headers,
		append([]byte(nil), payload...),
		message,
		false,
	)
	// A status-only envelope is still request-scoped capacity shedding even
	// though the generic constructor cannot identify it from the body alone.
	if err.Scope != GatewayFailureScopeRequest {
		err.SameAccountRetryDelay = openAIRequestScopedRetryDelay(headers, payload)
	}
	err.Scope = GatewayFailureScopeRequest
	err.OpenAICapacityShed = true
	err.UpstreamRetryAfter = openAIRequestScopedUpstreamRetryDelay(headers, payload)
	err.RetryableOnSameAccount = err.UpstreamRetryAfter <= openAIRequestScopedRetryMaxDelay
	return err
}

func isOpenAIWSRateLimitsPreamble(eventType string) bool {
	eventType = strings.ToLower(strings.TrimSpace(eventType))
	return eventType == "codex.rate_limits" ||
		eventType == "rate_limits" ||
		strings.HasPrefix(eventType, "rate_limits.") ||
		eventType == "response.rate_limits" ||
		strings.HasPrefix(eventType, "response.rate_limits.")
}

func (s *OpenAIGatewayService) persistOpenAIWSRateLimitSignal(ctx context.Context, account *Account, headers http.Header, responseBody []byte, codeRaw, errTypeRaw, msgRaw string, canonicalModel ...string) {
	if s == nil || s.rateLimitService == nil || account == nil || account.Platform != PlatformOpenAI {
		return
	}
	if !isOpenAIWSRateLimitError(codeRaw, errTypeRaw, msgRaw) {
		return
	}
	model := firstNonEmpty(canonicalModel...)
	if model == "" {
		model = firstNonEmpty(gjson.GetBytes(responseBody, "model").String(), gjson.GetBytes(responseBody, "response.model").String())
	}
	// 非空 responseBody 表示已建立连接后收到的语义错误事件；握手响应头
	// 可能只是成功连接时的全局快照，不能用于普通模型的 429 账号级限流。
	// 实际拨号 HTTP 429 使用 nil responseBody，必须保留响应头。
	if len(responseBody) > 0 {
		headers = openAIWSSemantic429Headers(account, model, headers)
	}
	s.handleOpenAIAccountUpstreamError(ctx, account, http.StatusTooManyRequests, headers, responseBody, model)
}

// openAIWSSemantic429Headers 只在 OAuth/SetupToken 的 Spark 配额场景保留外层
// 响应头（用于读取明确的 5h/7d reset）；普通模型的流式 429 不能继承握手时的
// 全局 quota 快照。
func openAIWSSemantic429Headers(account *Account, model string, headers http.Header) http.Header {
	if isCodexSparkModel(model) && isOpenAIOAuthAccount(account) {
		return headers
	}
	return nil
}

func classifyOpenAIWSErrorEventFromRaw(codeRaw, errTypeRaw, msgRaw string) (string, bool) {
	code := strings.ToLower(strings.TrimSpace(codeRaw))
	errType := strings.ToLower(strings.TrimSpace(errTypeRaw))
	msg := strings.ToLower(strings.TrimSpace(msgRaw))

	switch code {
	case "upgrade_required":
		return "upgrade_required", true
	case "websocket_not_supported", "websocket_unsupported":
		return "ws_unsupported", true
	case "websocket_connection_limit_reached":
		return "ws_connection_limit_reached", true
	case "invalid_encrypted_content":
		return "invalid_encrypted_content", true
	case "previous_response_not_found":
		return "previous_response_not_found", true
	}
	if isOpenAIWSOverloadError(codeRaw, errTypeRaw, msgRaw) {
		return "upstream_overloaded", true
	}
	if isOpenAIWSRateLimitError(codeRaw, errTypeRaw, msgRaw) {
		return "upstream_rate_limited", false
	}
	if strings.Contains(msg, "upgrade required") || strings.Contains(msg, "status 426") {
		return "upgrade_required", true
	}
	if strings.Contains(errType, "upgrade") {
		return "upgrade_required", true
	}
	if strings.Contains(msg, "websocket") && strings.Contains(msg, "unsupported") {
		return "ws_unsupported", true
	}
	if strings.Contains(msg, "connection limit") && strings.Contains(msg, "websocket") {
		return "ws_connection_limit_reached", true
	}
	if strings.Contains(msg, "invalid_encrypted_content") ||
		(strings.Contains(msg, "encrypted content") && strings.Contains(msg, "could not be verified")) {
		return "invalid_encrypted_content", true
	}
	if strings.Contains(msg, "previous_response_not_found") ||
		(strings.Contains(msg, "previous response") && strings.Contains(msg, "not found")) {
		return "previous_response_not_found", true
	}
	if strings.EqualFold(strings.TrimSpace(msgRaw), openAIGenericUpstreamFailureMessage) &&
		(errType == "" ||
			errType == "upstream_error" ||
			errType == "server_error" ||
			errType == "api_error" ||
			code == "upstream_error") {
		// Compatible WS upstreams may emit the same generic envelope used by the
		// HTTP transport sentinel. It is replay-safe before downstream output.
		return "upstream_error_event", true
	}
	if strings.Contains(errType, "server_error") || strings.Contains(code, "server_error") {
		return "upstream_error_event", true
	}
	return "event_error", false
}

func classifyOpenAIWSErrorEvent(message []byte) (string, bool) {
	if len(message) == 0 {
		return "event_error", false
	}
	return classifyOpenAIWSErrorEventFromRaw(parseOpenAIWSErrorEventFields(message))
}

func openAIWSErrorHTTPStatusFromRaw(codeRaw, errTypeRaw string) int {
	code := strings.ToLower(strings.TrimSpace(codeRaw))
	errType := strings.ToLower(strings.TrimSpace(errTypeRaw))
	switch {
	case strings.Contains(errType, "invalid_request"),
		strings.Contains(code, "invalid_request"),
		strings.Contains(code, "bad_request"),
		code == "invalid_encrypted_content",
		code == "previous_response_not_found":
		return http.StatusBadRequest
	case strings.Contains(errType, "authentication"),
		strings.Contains(code, "invalid_api_key"),
		strings.Contains(code, "unauthorized"):
		return http.StatusUnauthorized
	case strings.Contains(errType, "permission"),
		strings.Contains(code, "forbidden"):
		return http.StatusForbidden
	case isOpenAIWSOverloadError(codeRaw, errTypeRaw, ""):
		return http.StatusServiceUnavailable
	case isOpenAIWSRateLimitError(codeRaw, errTypeRaw, ""):
		return http.StatusTooManyRequests
	default:
		return http.StatusBadGateway
	}
}

func openAIWSErrorHTTPStatus(message []byte) int {
	if len(message) == 0 {
		return http.StatusBadGateway
	}
	if isOpenAIWSOverloadPayload(message) {
		return http.StatusServiceUnavailable
	}
	codeRaw, errTypeRaw, _ := parseOpenAIWSErrorEventFields(message)
	return openAIWSErrorHTTPStatusFromRaw(codeRaw, errTypeRaw)
}

func (s *OpenAIGatewayService) openAIWSFallbackCooldown() time.Duration {
	if s == nil || s.cfg == nil {
		return 30 * time.Second
	}
	seconds := s.cfg.Gateway.OpenAIWS.FallbackCooldownSeconds
	if seconds <= 0 {
		return 0
	}
	return time.Duration(seconds) * time.Second
}

func (s *OpenAIGatewayService) isOpenAIWSFallbackCooling(accountID int64) bool {
	if s == nil || accountID <= 0 {
		return false
	}
	cooldown := s.openAIWSFallbackCooldown()
	if cooldown <= 0 {
		return false
	}
	rawUntil, ok := s.openaiWSFallbackUntil.Load(accountID)
	if !ok || rawUntil == nil {
		return false
	}
	until, ok := rawUntil.(time.Time)
	if !ok || until.IsZero() {
		s.openaiWSFallbackUntil.Delete(accountID)
		return false
	}
	if time.Now().Before(until) {
		return true
	}
	s.openaiWSFallbackUntil.Delete(accountID)
	return false
}

func (s *OpenAIGatewayService) markOpenAIWSFallbackCooling(accountID int64, _ string) {
	if s == nil || accountID <= 0 {
		return
	}
	cooldown := s.openAIWSFallbackCooldown()
	if cooldown <= 0 {
		return
	}
	s.openaiWSFallbackUntil.Store(accountID, time.Now().Add(cooldown))
}

func (s *OpenAIGatewayService) clearOpenAIWSFallbackCooling(accountID int64) {
	if s == nil || accountID <= 0 {
		return
	}
	s.openaiWSFallbackUntil.Delete(accountID)
}
