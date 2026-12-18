package service

import (
	"context"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/tidwall/gjson"
)

// Use the original failure frame for account policy. The HTTP 200 headers
// describe a successful stream and cannot establish an in-band 429 reset.
func (s *OpenAIGatewayService) applyCompatStreamTerminalAccountError(c *gin.Context, account *Account, payload []byte, model string) bool {
	var state videoStreamRuleState
	return state.apply(s, c, account, payload, model)
}

func (r *videoStreamRuleState) apply(s *OpenAIGatewayService, c *gin.Context, account *Account, payload []byte, model string) bool {
	if r != nil && r.handled {
		return r.blocked
	}
	if s == nil || s.rateLimitService == nil || account == nil || len(payload) == 0 || !gjson.ValidBytes(payload) ||
		isOpenAIUpstreamCapacityShedEvent(payload) || videoWorkspaceIPEvent(account, payload) {
		return false
	}
	if _, policy := openAIUpstreamPolicyErrorDetails(payload); policy {
		return false
	}
	status := videoStreamUpstreamErrorStatus(payload)
	code := openAIStreamFailedEventErrorCode(payload)
	if code == "" && gjson.GetBytes(payload, "type").Str == "error" {
		code = strings.ToLower(strings.TrimSpace(gjson.GetBytes(payload, "code").Str))
	}
	if status == 0 {
		switch code {
		case "invalid_api_key", "token_invalidated", "token_revoked", "invalid_token", "authentication_error":
			status = http.StatusUnauthorized
		case "rate_limit_exceeded", "usage_limit_reached":
			status = http.StatusTooManyRequests
		}
	}
	model = strings.TrimSpace(model)
	if model == "" {
		model = firstNonEmptyString(gjson.GetBytes(payload, "model").Str, gjson.GetBytes(payload, "response.model").Str)
	}
	// Ordinary permission denials are request-scoped. Only structured account
	// or credential failures may reach the built-in account policy.
	builtin := status == http.StatusUnauthorized || status == http.StatusTooManyRequests || status == 529 ||
		(status == http.StatusForbidden && (isOpenAIUpstreamAccessStateCode(code) || code == "invalid_api_key" || code == "token_revoked"))
	if !builtin && !account.IsTempUnschedulableEnabled() {
		return false
	}
	if status == 0 {
		status = openAIStreamFailedEventSemanticStatus(payload, extractOpenAISSEErrorMessage(payload))
	}
	if !account.ShouldHandleErrorCode(status) {
		return false
	}
	body := openAICapacityShedRuleBody(payload)
	if len(body) == 0 {
		return false
	}
	ctx := context.Background()
	if c != nil && c.Request != nil {
		ctx = c.Request.Context()
	}
	var blocked bool
	if account.IsTempUnschedulableEnabled() && tempUnschedRulesApply(account, status, body, model) {
		stateCtx, cancel := openAIAccountStateContext(ctx)
		blocked = s.rateLimitService.tryTempUnschedulable(stateCtx, account, status, body, model)
		cancel()
	}
	if !blocked && builtin && s.rateLimitService.accountRepo != nil {
		blocked = s.handleOpenAIAccountUpstreamError(ctx, account, status, nil, body, model)
	}
	if r != nil {
		r.handled, r.blocked = blocked || builtin, blocked
	}
	return blocked
}

func videoStreamUpstreamErrorStatus(payload []byte) int {
	for _, path := range [...]string{"response.error.status_code", "response.error.status", "error.status_code", "error.status", "status_code", "status"} {
		if status := int(gjson.GetBytes(payload, path).Int()); status >= 400 && status <= 599 {
			return status
		}
	}
	return 0
}

// An upstream may send error followed by response.failed for one failure.
// Keep the result on this attempt, never on the reused Gin context.
type videoStreamRuleState struct {
	handled bool
	blocked bool
}

// Avoid mutating credentials for workspace network policy failures.
func videoWorkspaceIPEvent(account *Account, payload []byte) bool {
	if account == nil || !account.IsOpenAIOAuth() {
		return false
	}
	for _, path := range []string{"response.error.code", "error.code", "code"} {
		if strings.EqualFold(gjson.GetBytes(payload, path).String(), "ip_not_authorized") {
			return true
		}
	}
	return false
}
