package service

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"
)

func (s *OpenAIGatewayService) isOpenAIWSGeneratePrewarmEnabled() bool {
	return s != nil && s.cfg != nil && s.cfg.Gateway.OpenAIWS.PrewarmGenerateEnabled
}

func (s *OpenAIGatewayService) shouldPerformOpenAIWSGeneratePrewarm(account *Account) bool {
	return s.isOpenAIWSGeneratePrewarmEnabled() || account.IsCodexPrewarmContinuationEnabled()
}

const codexPrewarmContinuationReasoningHeader = "X-CPA-Reasoning"

type openAIWSPrewarmFirstOutputGuard struct {
	c               *gin.Context
	startedAt       time.Time
	timeout         time.Duration
	originalModel   string
	reasoningEffort string
}

func applyCodexPrewarmContinuationReasoningOverride(c *gin.Context, account *Account, reqBody map[string]any) (bool, error) {
	if c == nil || account == nil || !account.IsCodexPrewarmContinuationEnabled() ||
		!strings.EqualFold(strings.TrimSpace(c.GetHeader(codexPrewarmContinuationReasoningHeader)), "none") {
		return false, nil
	}
	if reqBody == nil {
		return false, errors.New("apply Codex prewarm continuation reasoning override: request body is nil")
	}

	reasoning, exists := reqBody["reasoning"].(map[string]any)
	if !exists {
		if raw, present := reqBody["reasoning"]; present && raw != nil {
			return false, fmt.Errorf("apply Codex prewarm continuation reasoning override: reasoning must be an object")
		}
		reasoning = make(map[string]any, 1)
		reqBody["reasoning"] = reasoning
	}
	if effort, ok := reasoning["effort"].(string); ok && effort == "none" {
		return false, nil
	}
	reasoning["effort"] = "none"
	return true, nil
}

// openAIWSPrewarmContinuationClosedReason marks a business request that
// continued from a Codex prewarm response and was closed by the upstream before
// any output. Repeating the same prewarm and continuation cannot succeed, so
// the retry loop resends the full request without prewarm instead.
const openAIWSPrewarmContinuationClosedReason = "prewarm_continuation_closed"

type openAIWSCodexPrewarmContinuationAbandonedKey struct{}

func withOpenAIWSCodexPrewarmContinuationAbandoned(ctx context.Context) context.Context {
	return context.WithValue(ctx, openAIWSCodexPrewarmContinuationAbandonedKey{}, true)
}

func openAIWSCodexPrewarmContinuationAbandoned(ctx context.Context) bool {
	if ctx == nil {
		return false
	}
	abandoned, _ := ctx.Value(openAIWSCodexPrewarmContinuationAbandonedKey{}).(bool)
	return abandoned
}

// performOpenAIWSGeneratePrewarm 在 WSv2 下执行可选的 generate=false 预热。
// 全局预热默认关闭；账号级 Codex 续发开关可独立启用空业务预热。
// 失败时按可恢复错误回退到 HTTP。
func (s *OpenAIGatewayService) performOpenAIWSGeneratePrewarm(
	ctx context.Context,
	lease *openAIWSConnLease,
	decision OpenAIWSProtocolDecision,
	payload map[string]any,
	previousResponseID string,
	reqBody map[string]any,
	account *Account,
	stateStore OpenAIWSStateStore,
	groupID int64,
	firstOutputGuard *openAIWSPrewarmFirstOutputGuard,
) error {
	if s == nil {
		return nil
	}
	if lease == nil || account == nil {
		logOpenAIWSModeInfo("prewarm_skip reason=invalid_state has_lease=%v has_account=%v", lease != nil, account != nil)
		return nil
	}
	connID := strings.TrimSpace(lease.ConnID())
	codexContinuationEnabled := account.IsCodexPrewarmContinuationEnabled()
	if !s.shouldPerformOpenAIWSGeneratePrewarm(account) {
		return nil
	}
	if codexContinuationEnabled && openAIWSCodexPrewarmContinuationAbandoned(ctx) {
		logOpenAIWSModeInfo("prewarm_skip account_id=%d conn_id=%s reason=continuation_closed_before_output", account.ID, connID)
		return nil
	}
	if decision.Transport != OpenAIUpstreamTransportResponsesWebsocketV2 {
		logOpenAIWSModeInfo(
			"prewarm_skip account_id=%d conn_id=%s reason=transport_not_v2 transport=%s",
			account.ID,
			connID,
			normalizeOpenAIWSLogValue(string(decision.Transport)),
		)
		return nil
	}
	if strings.TrimSpace(previousResponseID) != "" {
		logOpenAIWSModeInfo(
			"prewarm_skip account_id=%d conn_id=%s reason=has_previous_response_id previous_response_id=%s",
			account.ID,
			connID,
			truncateOpenAIWSLogValue(previousResponseID, openAIWSIDValueMaxLen),
		)
		return nil
	}
	if lease.IsPrewarmed() && !codexContinuationEnabled {
		logOpenAIWSModeInfo("prewarm_skip account_id=%d conn_id=%s reason=already_prewarmed", account.ID, connID)
		return nil
	}
	toolContinuation := NeedsToolContinuation(reqBody)
	if codexContinuationEnabled {
		// Tool definitions and tool_choice are stable prewarm properties. Only
		// existing tool-call/output context makes this an in-progress chain that
		// must not be replaced with a fresh empty prewarm.
		toolContinuation = hasCodexPrewarmBusinessContinuation(reqBody)
	}
	if toolContinuation {
		logOpenAIWSModeInfo("prewarm_skip account_id=%d conn_id=%s reason=tool_continuation", account.ID, connID)
		return nil
	}
	rewriteRoles := false
	if codexContinuationEnabled && firstOutputGuard != nil {
		rewriteRoles = !s.codexSimulationSettingsSnapshot(ctx, firstOutputGuard.c).CodexPrewarmRoleRewriteDisabled
	}
	prewarmStart := time.Now()
	prewarmModel := strings.TrimSpace(openAIWSPayloadString(payload, "model"))
	if mapped := strings.TrimSpace(account.GetMappedModel(prewarmModel)); mapped != "" {
		prewarmModel = mapped
	}
	logOpenAIWSModeInfo("prewarm_start account_id=%d conn_id=%s", account.ID, connID)

	prewarmPayload := make(map[string]any, len(payload)+1)
	for k, v := range payload {
		prewarmPayload[k] = v
	}
	if codexContinuationEnabled {
		// Keep the stable request properties (model, instructions, tools, etc.)
		// while omitting all business input from the warmup request.
		prewarmPayload["input"] = []any{}
	}
	prewarmPayload["generate"] = false
	prewarmPayloadJSON := payloadAsJSONBytes(prewarmPayload)

	if err := lease.WriteJSONWithContextTimeout(ctx, prewarmPayload, s.openAIWSWriteTimeout()); err != nil {
		lease.MarkBroken()
		logOpenAIWSModeInfo(
			"prewarm_write_fail account_id=%d conn_id=%s cause=%s",
			account.ID,
			connID,
			truncateOpenAIWSLogValue(err.Error(), openAIWSLogValueMaxLen),
		)
		return wrapOpenAIWSFallback("prewarm_write", err)
	}
	logOpenAIWSModeInfo("prewarm_write_sent account_id=%d conn_id=%s payload_bytes=%d", account.ID, connID, len(prewarmPayloadJSON))

	prewarmResponseID := ""
	prewarmEventCount := 0
	prewarmTerminalCount := 0
	for {
		readCtx := ctx
		var cancelRead context.CancelFunc
		var firstOutputDeadline time.Time
		if firstOutputGuard != nil && firstOutputGuard.timeout > 0 {
			firstOutputDeadline = firstOutputGuard.startedAt.Add(firstOutputGuard.timeout)
			remaining := time.Until(firstOutputDeadline)
			if remaining <= 0 {
				lease.MarkBroken()
				wsProxyID, wsProxyName := opsUpstreamWSProxyAttribution(account)
				return s.newOpenAIFirstOutputTimeoutError(
					ctx, firstOutputGuard.c, account, wsProxyID, wsProxyName, firstOutputGuard.startedAt,
					firstOutputGuard.originalModel, firstOutputGuard.reasoningEffort,
					firstOutputGuard.timeout, "websocket_prewarm", lease.HandshakeHeaders(),
				)
			}
			readCtx, cancelRead = context.WithTimeout(ctx, remaining)
		}
		message, readErr := lease.ReadMessageWithContextTimeout(readCtx, s.openAIWSReadTimeout())
		if cancelRead != nil {
			cancelRead()
		}
		if readErr != nil && !firstOutputDeadline.IsZero() && ctx.Err() == nil && !time.Now().Before(firstOutputDeadline) {
			lease.MarkBroken()
			wsProxyID, wsProxyName := opsUpstreamWSProxyAttribution(account)
			return s.newOpenAIFirstOutputTimeoutError(
				ctx, firstOutputGuard.c, account, wsProxyID, wsProxyName, firstOutputGuard.startedAt,
				firstOutputGuard.originalModel, firstOutputGuard.reasoningEffort,
				firstOutputGuard.timeout, "websocket_prewarm", lease.HandshakeHeaders(),
			)
		}
		if readErr != nil {
			lease.MarkBroken()
			closeStatus, closeReason := summarizeOpenAIWSReadCloseError(readErr)
			logOpenAIWSModeInfo(
				"prewarm_read_fail account_id=%d conn_id=%s close_status=%s close_reason=%s cause=%s events=%d",
				account.ID,
				connID,
				closeStatus,
				closeReason,
				truncateOpenAIWSLogValue(readErr.Error(), openAIWSLogValueMaxLen),
				prewarmEventCount,
			)
			return wrapOpenAIWSFallback("prewarm_"+classifyOpenAIWSReadFallbackReason(readErr), readErr)
		}

		eventType, eventResponseID, response := parseOpenAIWSEventEnvelope(message)
		if eventType == "" {
			if !openAIResponsesCapacityFailure(message) {
				continue
			}
			eventType = "error"
		}
		if eventType == "error" || eventType == "response.failed" {
			if denied := openAIEventWorkspaceIPFailure(account, message, lease.HandshakeHeaders()); denied != nil {
				lease.MarkBroken()
				return denied
			}
		}
		prewarmEventCount++
		if !account.IsOpenAIOAuth() && prewarmResponseID == "" && eventResponseID != "" {
			prewarmResponseID = eventResponseID
		}
		if prewarmEventCount <= openAIWSPrewarmEventLogHead || eventType == "error" || isOpenAIWSTerminalEvent(eventType) {
			logOpenAIWSModeInfo(
				"prewarm_event account_id=%d conn_id=%s idx=%d type=%s bytes=%d",
				account.ID,
				connID,
				prewarmEventCount,
				truncateOpenAIWSLogValue(eventType, openAIWSLogValueMaxLen),
				len(message),
			)
		}

		if eventType == "error" {
			errCodeRaw, errTypeRaw, errMsgRaw := parseOpenAIWSErrorEventFields(message)
			errMsg := strings.TrimSpace(errMsgRaw)
			if errMsg == "" {
				errMsg = "OpenAI websocket prewarm error"
			}
			fallbackReason, canFallback := classifyOpenAIWSErrorEventFromRaw(errCodeRaw, errTypeRaw, errMsgRaw)
			if fallbackReason != "upgrade_required" && fallbackReason != "ws_unsupported" &&
				fallbackReason != "ws_connection_limit_reached" && fallbackReason != "previous_response_not_found" &&
				fallbackReason != "invalid_encrypted_content" {
				if failoverErr := s.handleOpenAIWSPreOutputFailure(
					ctx,
					account,
					prewarmModel,
					openAIWSErrorHTTPStatusFromRaw(errCodeRaw, errTypeRaw),
					lease.HandshakeHeaders(),
					message,
					errMsg,
				); failoverErr != nil {
					lease.MarkBroken()
					return failoverErr
				}
			}
			s.persistOpenAIWSRateLimitSignal(ctx, account, lease.HandshakeHeaders(), message, errCodeRaw, errTypeRaw, errMsgRaw, prewarmModel)
			errCode, errType, errMessage := summarizeOpenAIWSErrorEventFieldsFromRaw(errCodeRaw, errTypeRaw, errMsgRaw)
			logOpenAIWSModeInfo(
				"prewarm_error_event account_id=%d conn_id=%s idx=%d fallback_reason=%s can_fallback=%v err_code=%s err_type=%s err_message=%s",
				account.ID,
				connID,
				prewarmEventCount,
				truncateOpenAIWSLogValue(fallbackReason, openAIWSLogValueMaxLen),
				canFallback,
				errCode,
				errType,
				errMessage,
			)
			lease.MarkBroken()
			if canFallback {
				return wrapOpenAIWSFallback("prewarm_"+fallbackReason, errors.New(errMsg))
			}
			return wrapOpenAIWSFallback("prewarm_error_event", errors.New(errMsg))
		}

		if isOpenAIWSTerminalEvent(eventType) {
			if normalizeOpenAIWSTerminalEvent(eventType) == "response.failed" {
				errCodeRaw, errTypeRaw, _ := parseOpenAIWSErrorEventFields(message)
				statusCode := openAIWSPayloadStatusCode(message)
				if statusCode == 0 {
					statusCode = openAIWSErrorHTTPStatusFromRaw(errCodeRaw, errTypeRaw)
				}
				if failoverErr := s.handleOpenAIWSPreOutputFailure(
					ctx,
					account,
					prewarmModel,
					statusCode,
					lease.HandshakeHeaders(),
					message,
					extractUpstreamErrorMessage(message),
				); failoverErr != nil {
					lease.MarkBroken()
					return failoverErr
				}
			}
			if account.IsOpenAIOAuth() {
				prewarmResponseID = openAIWSCompletedParentID(eventType, response)
				if prewarmResponseID == "" || !gjson.ValidBytes(message) {
					lease.MarkBroken()
					return wrapOpenAIWSFallback("prewarm_invalid_completion", errors.New("OpenAI websocket prewarm did not return a completed response id"))
				}
			}
			prewarmTerminalCount++
			break
		}
	}

	if codexContinuationEnabled {
		if prewarmResponseID == "" {
			lease.MarkBroken()
			return wrapOpenAIWSFallback("prewarm_missing_response_id", errors.New("OpenAI websocket prewarm completed without response id"))
		}
		rewrittenUserMessages := applyCodexPrewarmContinuationPayload(payload, prewarmResponseID, rewriteRoles)
		logOpenAIWSModeInfo(
			"prewarm_business_prepared account_id=%d conn_id=%s previous_response_id=%s user_roles_rewritten=%d instructions_preserved=%v",
			account.ID,
			connID,
			truncateOpenAIWSLogValue(prewarmResponseID, openAIWSIDValueMaxLen),
			rewrittenUserMessages,
			hasNonEmptyString(payload["instructions"]),
		)
	}

	lease.MarkPrewarmed()
	if !account.IsOpenAIOAuth() && prewarmResponseID != "" && stateStore != nil {
		ttl := s.openAIWSResponseStickyTTL()
		logOpenAIWSBindResponseAccountWarn(groupID, account.ID, prewarmResponseID, stateStore.BindResponseAccount(ctx, groupID, prewarmResponseID, account.ID, ttl))
		stateStore.BindResponseConn(prewarmResponseID, lease.ConnID(), ttl)
	}
	logOpenAIWSModeInfo(
		"prewarm_done account_id=%d conn_id=%s response_id=%s events=%d terminal_events=%d duration_ms=%d",
		account.ID,
		connID,
		truncateOpenAIWSLogValue(prewarmResponseID, openAIWSIDValueMaxLen),
		prewarmEventCount,
		prewarmTerminalCount,
		time.Since(prewarmStart).Milliseconds(),
	)
	return nil
}

func hasCodexPrewarmBusinessContinuation(reqBody map[string]any) bool {
	if len(reqBody) == 0 || hasNonEmptyString(reqBody["previous_response_id"]) {
		return hasNonEmptyString(reqBody["previous_response_id"])
	}
	input, ok := reqBody["input"].([]any)
	if !ok {
		return false
	}
	var callIDs map[string]struct{}
	var outputCallIDs map[string]struct{}
	for _, item := range input {
		itemMap, ok := item.(map[string]any)
		if !ok {
			continue
		}
		itemType := strings.TrimSpace(firstNonEmptyString(itemMap["type"]))
		if itemType == "item_reference" {
			return true
		}
		if isCodexToolCallContextItemType(itemType) {
			callID := strings.TrimSpace(firstNonEmptyString(itemMap["call_id"]))
			if callID != "" {
				if callIDs == nil {
					callIDs = make(map[string]struct{})
				}
				callIDs[callID] = struct{}{}
			}
			continue
		}
		if isCodexToolCallOutputItemType(itemType) {
			callID := strings.TrimSpace(firstNonEmptyString(itemMap["call_id"]))
			if callID == "" {
				return true
			}
			if outputCallIDs == nil {
				outputCallIDs = make(map[string]struct{})
			}
			outputCallIDs[callID] = struct{}{}
		}
	}
	for callID := range outputCallIDs {
		if _, ok := callIDs[callID]; !ok {
			return true
		}
	}
	for callID := range callIDs {
		if _, ok := outputCallIDs[callID]; !ok {
			return true
		}
	}
	return false
}

// applyCodexPrewarmContinuationPayload turns the business request into a
// continuation from the empty prewarm response. Native agent history keeps its
// structure; text-only user message roles become developer roles, while image
// messages remain user because ChatGPT Codex rejects input_image under
// developer. Top-level instructions stay in place so both WS writes retain the
// same stable fields.
func applyCodexPrewarmContinuationPayload(payload map[string]any, previousResponseID string, rewriteRoles bool) int {
	if len(payload) == 0 || strings.TrimSpace(previousResponseID) == "" {
		return 0
	}

	rewrittenUserMessages := 0
	if rewriteRoles {
		rewrittenUserMessages = rewriteCodexPrewarmContinuationUserRoles(payload)
	}

	payload["previous_response_id"] = strings.TrimSpace(previousResponseID)
	delete(payload, "generate")
	return rewrittenUserMessages
}

// rewriteCodexPrewarmContinuationUserRoles replaces rewritten items with
// copies: the payload shares its input items with the request body that later
// attempts and the HTTP fallback replay with the original roles.
func rewriteCodexPrewarmContinuationUserRoles(payload map[string]any) int {
	if len(payload) == 0 {
		return 0
	}
	switch typed := payload["input"].(type) {
	case nil:
		return 0
	case []any:
		rewritten := 0
		var copied []any
		for i, item := range typed {
			itemMap, ok := item.(map[string]any)
			if !ok || !shouldRewriteCodexPrewarmContinuationMessageRole(itemMap) {
				continue
			}
			if copied == nil {
				copied = append([]any(nil), typed...)
			}
			copied[i] = codexPrewarmContinuationDeveloperMessage(itemMap)
			rewritten++
		}
		if copied != nil {
			payload["input"] = copied
		}
		return rewritten
	case []map[string]any:
		rewritten := 0
		var copied []map[string]any
		for i, item := range typed {
			if !shouldRewriteCodexPrewarmContinuationMessageRole(item) {
				continue
			}
			if copied == nil {
				copied = append([]map[string]any(nil), typed...)
			}
			copied[i] = codexPrewarmContinuationDeveloperMessage(item)
			rewritten++
		}
		if copied != nil {
			payload["input"] = copied
		}
		return rewritten
	case map[string]any:
		if !shouldRewriteCodexPrewarmContinuationMessageRole(typed) {
			return 0
		}
		payload["input"] = codexPrewarmContinuationDeveloperMessage(typed)
		return 1
	case string:
		if typed == "" {
			payload["input"] = []any{}
			return 0
		}
		payload["input"] = []any{map[string]any{
			"type": "message",
			"role": "developer",
			"content": []any{
				map[string]any{
					"type": "input_text",
					"text": typed,
				},
			},
		}}
		return 1
	default:
		return 0
	}
}

func shouldRewriteCodexPrewarmContinuationMessageRole(item map[string]any) bool {
	if item == nil {
		return false
	}
	role, _ := item["role"].(string)
	if !strings.EqualFold(strings.TrimSpace(role), "user") {
		return false
	}
	itemType, _ := item["type"].(string)
	itemType = strings.TrimSpace(itemType)
	if itemType != "" && itemType != "message" {
		return false
	}
	return !hasOpenAIInputImageValue(item["content"])
}

func codexPrewarmContinuationDeveloperMessage(item map[string]any) map[string]any {
	copied := make(map[string]any, len(item))
	for k, v := range item {
		copied[k] = v
	}
	copied["role"] = "developer"
	return copied
}

func payloadAsJSON(payload map[string]any) string {
	return string(payloadAsJSONBytes(payload))
}

func payloadAsJSONBytes(payload map[string]any) []byte {
	if len(payload) == 0 {
		return []byte("{}")
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return []byte("{}")
	}
	return body
}

func isOpenAIWSTerminalEvent(eventType string) bool {
	switch strings.TrimSpace(eventType) {
	case "response.completed", "response.done", "response.failed", "response.incomplete", "response.cancelled", "response.canceled":
		return true
	default:
		return false
	}
}

func normalizeOpenAIWSTerminalEvent(eventType string) string {
	switch strings.TrimSpace(eventType) {
	case "response.completed":
		return "response.completed"
	case "response.done":
		return "response.done"
	case "response.failed":
		return "response.failed"
	case "response.incomplete":
		return "response.incomplete"
	case "response.cancelled", "response.canceled":
		return "response.cancelled"
	default:
		return ""
	}
}

func openAIWSPayloadStatusCode(payload []byte) int {
	if len(payload) == 0 {
		return 0
	}
	status := int(gjson.GetBytes(payload, "response.error.status_code").Int())
	if status == 0 {
		status = int(gjson.GetBytes(payload, "response.error.status").Int())
	}
	if status == 0 {
		status = int(gjson.GetBytes(payload, "error.status_code").Int())
	}
	if status == 0 {
		status = int(gjson.GetBytes(payload, "error.status").Int())
	}
	return status
}

func openAIWSPayloadTransientStatus(payload []byte) int {
	status := openAIWSPayloadStatusCode(payload)
	if status == 0 {
		// Some upstreams only expose a semantic error code/type. Keep the
		// existing classification for those payloads below.
		return openAIWSPayloadSemanticTransientStatus(payload)
	}
	if shouldCooldownOpenAITransientUpstreamError(status, payload) {
		return status
	}
	return 0
}

func openAIWSPayloadSemanticTransientStatus(payload []byte) int {
	code := strings.ToLower(strings.TrimSpace(gjson.GetBytes(payload, "response.error.code").String()))
	errType := strings.ToLower(strings.TrimSpace(gjson.GetBytes(payload, "response.error.type").String()))
	if code == "" {
		code = strings.ToLower(strings.TrimSpace(gjson.GetBytes(payload, "error.code").String()))
	}
	if errType == "" {
		errType = strings.ToLower(strings.TrimSpace(gjson.GetBytes(payload, "error.type").String()))
	}
	switch {
	case code == "server_is_overloaded", code == "slow_down":
		return http.StatusServiceUnavailable
	case strings.Contains(code, "server_error"),
		strings.Contains(code, "internal_error"),
		strings.Contains(code, "upstream_error"),
		strings.Contains(errType, "server_error"),
		strings.Contains(errType, "internal_error"),
		strings.Contains(errType, "upstream_error"):
		return http.StatusInternalServerError
	default:
		return 0
	}
}

func shouldFailoverOpenAIWSPreOutputFailure(statusCode int, payload []byte) bool {
	return statusCode == http.StatusTooManyRequests ||
		shouldCooldownOpenAITransientUpstreamError(statusCode, payload)
}

func newOpenAIWSPreOutputFailoverError(statusCode int, headers http.Header, payload []byte, message string) *UpstreamFailoverError {
	if statusCode <= 0 {
		statusCode = http.StatusBadGateway
	}
	body := append([]byte(nil), payload...)
	if len(body) == 0 {
		errType := "upstream_error"
		if statusCode == http.StatusTooManyRequests {
			errType = "rate_limit_error"
		}
		body, _ = json.Marshal(map[string]any{
			"error": map[string]any{
				"type":    errType,
				"message": strings.TrimSpace(message),
			},
		})
	}
	return &UpstreamFailoverError{
		StatusCode:        statusCode,
		ResponseBody:      body,
		ResponseHeaders:   cloneHeader(headers),
		Scope:             GatewayFailureScopeAccount,
		NextAccountAction: NextAccountRetry,
	}
}

// handleOpenAIWSPreOutputFailure converts a retryable WS error before semantic
// output into the common account-failover contract.
func (s *OpenAIGatewayService) handleOpenAIWSPreOutputFailure(
	ctx context.Context,
	account *Account,
	canonicalModel string,
	statusCode int,
	headers http.Header,
	payload []byte,
	message string,
) *UpstreamFailoverError {
	if isOpenAIUpstreamCapacityShedEvent(payload) {
		failure := newOpenAIWSOverloadFailoverError(headers, payload, message)
		if s.handleOpenAIAccountUpstreamError(ctx, account, failure.StatusCode, headers, payload, canonicalModel) {
			failure.RetryableOnSameAccount = false
		}
		return failure
	}
	if !shouldFailoverOpenAIWSPreOutputFailure(statusCode, payload) {
		return nil
	}
	s.handleOpenAIAccountUpstreamError(ctx, account, statusCode, headers, payload, canonicalModel)
	return newOpenAIWSPreOutputFailoverError(statusCode, headers, payload, message)
}

func (s *OpenAIGatewayService) handleOpenAIWSTerminalTransientFailure(ctx context.Context, account *Account, canonicalModel string, headers http.Header, payload []byte) string {
	eventType, _, _ := parseOpenAIWSEventEnvelope(payload)
	terminalEvent := normalizeOpenAIWSTerminalEvent(eventType)
	if terminalEvent != "response.failed" {
		return terminalEvent
	}
	status := openAIWSPayloadTransientStatus(payload)
	if status != 0 {
		s.handleOpenAIAccountUpstreamError(ctx, account, status, headers, payload, canonicalModel)
	}
	return terminalEvent
}

func (s *OpenAIGatewayService) handleOpenAIWSErrorEventTransientFailure(ctx context.Context, account *Account, canonicalModel string, headers http.Header, payload []byte) {
	eventType, _, _ := parseOpenAIWSEventEnvelope(payload)
	if eventType != "error" {
		return
	}
	status := openAIWSPayloadTransientStatus(payload)
	if status != 0 {
		s.handleOpenAIAccountUpstreamError(ctx, account, status, headers, payload, canonicalModel)
	}
}

func (s *OpenAIGatewayService) handleOpenAIWSDialTransientFailure(ctx context.Context, account *Account, canonicalModel string, err error) {
	var dialErr *openAIWSDialError
	if !errors.As(err, &dialErr) || dialErr == nil || !shouldCooldownOpenAITransientUpstreamError(dialErr.StatusCode, dialErr.ResponseBody) {
		return
	}
	s.handleOpenAIAccountUpstreamError(ctx, account, dialErr.StatusCode, dialErr.ResponseHeaders, dialErr.ResponseBody, canonicalModel)
}

func isOpenAIWSDialTokenExpired(err error) bool {
	var dialErr *openAIWSDialError
	if !errors.As(err, &dialErr) || dialErr == nil || dialErr.StatusCode != http.StatusUnauthorized {
		return false
	}
	return extractUpstreamErrorCode(dialErr.ResponseBody) == "token_expired"
}

func isOpenAIWSTokenExpiredEvent(payload []byte) bool {
	return extractUpstreamErrorCode(payload) == "token_expired"
}

func isOpenAIWSTokenEvent(eventType string) bool {
	eventType = strings.TrimSpace(eventType)
	return strings.HasSuffix(eventType, ".delta") ||
		eventType == "response.output_text.done" ||
		eventType == "response.function_call_arguments.done"
}

func replaceOpenAIWSMessageModel(message []byte, fromModel, toModel string) []byte {
	if len(message) == 0 {
		return message
	}
	if strings.TrimSpace(fromModel) == "" || strings.TrimSpace(toModel) == "" || fromModel == toModel {
		return message
	}
	if !bytes.Contains(message, []byte(`"model"`)) || !bytes.Contains(message, []byte(fromModel)) {
		return message
	}
	modelValues := gjson.GetManyBytes(message, "model", "response.model")
	replaceModel := modelValues[0].Exists() && modelValues[0].Str == fromModel
	replaceResponseModel := modelValues[1].Exists() && modelValues[1].Str == fromModel
	if !replaceModel && !replaceResponseModel {
		return message
	}
	updated := message
	if replaceModel {
		if next, err := sjson.SetBytes(updated, "model", toModel); err == nil {
			updated = next
		}
	}
	if replaceResponseModel {
		if next, err := sjson.SetBytes(updated, "response.model", toModel); err == nil {
			updated = next
		}
	}
	return updated
}

func populateOpenAIUsageFromResponseJSON(body []byte, usage *OpenAIUsage) {
	if usage == nil || len(body) == 0 {
		return
	}
	if parsed, ok := extractOpenAIUsageFromJSONBytes(body); ok {
		*usage = parsed
	}
}

func getOpenAIGroupIDFromContext(c *gin.Context) int64 {
	if c == nil {
		return 0
	}
	value, exists := c.Get("api_key")
	if !exists {
		return 0
	}
	apiKey, ok := value.(*APIKey)
	if !ok || apiKey == nil || apiKey.GroupID == nil {
		return 0
	}
	return *apiKey.GroupID
}

// SelectAccountByPreviousResponseID 按 previous_response_id 命中账号粘连。
// 未命中或账号不可用时返回 (nil, nil)，由调用方继续走常规调度。
func (s *OpenAIGatewayService) SelectAccountByPreviousResponseID(
	ctx context.Context,
	groupID *int64,
	previousResponseID string,
	requestedModel string,
	excludedIDs map[int64]struct{},
	requireCompact bool,
) (*AccountSelectionResult, error) {
	return s.selectAccountByPreviousResponseIDForCapability(ctx, groupID, previousResponseID, requestedModel, excludedIDs, "", requireCompact)
}

func (s *OpenAIGatewayService) selectAccountByPreviousResponseIDForCapability(
	ctx context.Context,
	groupID *int64,
	previousResponseID string,
	requestedModel string,
	excludedIDs map[int64]struct{},
	requiredCapability OpenAIEndpointCapability,
	requireCompact bool,
) (*AccountSelectionResult, error) {
	if s == nil {
		return nil, nil
	}
	accountID, account, responseID, store := s.resolveAccountByPreviousResponseIDForCapability(ctx, groupID, previousResponseID, requestedModel, excludedIDs, requiredCapability, requireCompact)
	if accountID <= 0 || account == nil || store == nil {
		return nil, nil
	}

	if vetoed, _ := openAIImageSizeVetoReason(withOpenAIImageSizeStickyAccount(ctx, accountID), account); vetoed {
		return nil, nil
	}

	result, acquireErr := s.tryAcquireAccountSlot(ctx, accountID, account.Concurrency)
	if errors.Is(acquireErr, ErrPriorityAdmissionUnavailable) {
		return nil, acquireErr
	}
	if acquireErr == nil && result.Acquired {
		logOpenAIWSBindResponseAccountWarn(
			derefGroupID(groupID),
			accountID,
			responseID,
			store.BindResponseAccount(ctx, derefGroupID(groupID), responseID, accountID, s.openAIWSResponseStickyTTL()),
		)
		return &AccountSelectionResult{
			Account:     account,
			Acquired:    true,
			ReleaseFunc: result.ReleaseFunc,
		}, nil
	}

	cfg := s.schedulingConfig()
	if s.concurrencyService != nil {
		return &AccountSelectionResult{
			Account: account,
			WaitPlan: &AccountWaitPlan{
				AccountID:      accountID,
				MaxConcurrency: account.Concurrency,
				Timeout:        cfg.StickySessionWaitTimeout,
				MaxWaiting:     cfg.StickySessionMaxWaiting,
			},
		}, nil
	}
	return nil, nil
}

func (s *OpenAIGatewayService) ResolveAccountIDByPreviousResponseIDForScheduler(
	ctx context.Context,
	groupID *int64,
	previousResponseID string,
	requestedModel string,
	excludedIDs map[int64]struct{},
	requiredCapability OpenAIEndpointCapability,
	requireCompact bool,
) int64 {
	accountID, _, _, _ := s.resolveAccountByPreviousResponseIDForCapability(ctx, groupID, previousResponseID, requestedModel, excludedIDs, requiredCapability, requireCompact)
	return accountID
}

// OpenAIWSPreviousResponseAffinityTracked reports whether a continuation needs
// a native WSv2 owner. HTTP bridges can rebuild movable turns from local input.
func (s *OpenAIGatewayService) OpenAIWSPreviousResponseAffinityTracked(account *Account) bool {
	return s != nil && account != nil && s.getOpenAIWSProtocolResolver().Resolve(account).Transport == OpenAIUpstreamTransportResponsesWebsocketV2
}

// openAICompositePoolHTTPResponsesOwner 报告账号是否可作为 composite account_pool
// 请求的 native HTTP Responses previous_response_id 归属账号。判定口径（已核对
// 实际方法而非名称推论）：池上下文 + OpenAI 兼容族（IsOpenAICompatible = 7 族
// 全集 openai/grok/kimi/zhipu/deepseek/minimax/opencode_go，含 grok——
// IsMultiProtocolAPIKeyProvider 不含 grok，不可用）+ APIKey 类型。
// 这些平台的 HTTP Responses 归属本就经 bindHTTPResponseAccount 写入同一 store；
// 本次请求池外成员与 OpenAI 平台同权——resolve 放行、由 scheduler.Select 的池
// 成员/claims/组复检拒绝并保留绑定，避免绑定仅因非 OpenAI 被误删。
// OAuth/SetupToken 续链状态属 WSv2 session，不在此列；WS 入口不写 active pool
// ctx、单平台无池，范围天然受限。required capability 等门在后续原位校验。
func openAICompositePoolHTTPResponsesOwner(ctx context.Context, account *Account) bool {
	return openAICompositePoolActive(ctx) && account != nil &&
		account.Type == AccountTypeAPIKey && account.IsOpenAICompatible()
}

func (s *OpenAIGatewayService) resolveAccountByPreviousResponseIDForCapability(
	ctx context.Context,
	groupID *int64,
	previousResponseID string,
	requestedModel string,
	excludedIDs map[int64]struct{},
	requiredCapability OpenAIEndpointCapability,
	requireCompact bool,
) (int64, *Account, string, OpenAIWSStateStore) {
	if s == nil {
		return 0, nil, "", nil
	}
	responseID := strings.TrimSpace(previousResponseID)
	if responseID == "" {
		return 0, nil, "", nil
	}
	store := s.getOpenAIWSStateStore()
	if store == nil {
		return 0, nil, "", nil
	}

	accountID, err := store.GetResponseAccount(ctx, derefGroupID(groupID), responseID)
	if err != nil || accountID <= 0 {
		return 0, nil, "", nil
	}
	if excludedIDs != nil {
		if _, excluded := excludedIDs[accountID]; excluded {
			return 0, nil, "", nil
		}
	}

	// composite 账号池要求续链必须命中归属账号（handler 池守卫），删除绑定即永久断链：
	// 池上下文中只在归属账号永久不可用时删除（previousResponseOwnerPermanentlyUnusable），
	// 限流、过载、临时不可调度、运行时熔断、调度阈值门等瞬态与配额暂停、利润否决同语义，
	// 只跳过本次复用、保留绑定。非池请求保持原语义：瞬态即删除，会话改锚到新账号。
	keepOnTransient := openAICompositePoolActive(ctx)
	dropTransient := func() {
		if !keepOnTransient {
			_ = store.DeleteResponseAccount(ctx, derefGroupID(groupID), responseID)
		}
	}
	account, err := s.getSchedulableAccount(ctx, accountID)
	if err != nil || account == nil {
		if errors.Is(err, ErrAccountNotFound) || !keepOnTransient {
			_ = store.DeleteResponseAccount(ctx, derefGroupID(groupID), responseID)
		}
		return 0, nil, "", nil
	}
	validOwner := func(owner *Account) bool {
		// A non-pool request cannot consume or invalidate a compatible pool owner's binding.
		if !keepOnTransient && owner != nil && !owner.IsOpenAI() && owner.Type == AccountTypeAPIKey && owner.IsOpenAICompatible() {
			return false
		}
		if previousResponseOwnerPermanentlyUnusable(ctx, owner) {
			_ = store.DeleteResponseAccount(ctx, derefGroupID(groupID), responseID)
			return false
		}
		if !codexContinuationSchedulingMatches(ctx, owner) || ((keepOnTransient || s.cfg.SimpleModeGroupIsolationEnabled()) && !openAIStickyAccountMatchesGroup(owner, groupID)) {
			return false
		}
		if !openAICompositePoolHTTPResponsesOwner(ctx, owner) && s.getOpenAIWSProtocolResolver().Resolve(owner).Transport != OpenAIUpstreamTransportResponsesWebsocketV2 {
			return false
		}
		if shouldClearStickySessionWithContext(ctx, owner, requestedModel) || !owner.IsSchedulableWithContext(ctx) {
			dropTransient()
			return false
		}
		return true
	}
	if !validOwner(account) {
		return 0, nil, "", nil
	}
	if !parentHealthyForShadow(account, s.parentAccountLookup(ctx)) {
		_ = store.DeleteResponseAccount(ctx, derefGroupID(groupID), responseID)
		return 0, nil, "", nil
	}
	if requestedModel != "" && !supportsOpenAIRequestModel(account, requestedModel, openAIRequestModelForSupport(ctx, requestedModel), requireCompact) {
		return 0, nil, "", nil
	}
	if !account.MembershipAllowsModel(groupID, requestedModel) {
		return 0, nil, "", nil
	}
	if !account.SupportsOpenAIEndpointCapability(requiredCapability) {
		return 0, nil, "", nil
	}
	// Quota auto-pause must also gate the previous_response_id sticky path; otherwise an
	// account over its 5h/7d threshold keeps serving the same response chain even though
	// normal scheduling skips it. Pause is transient, so fall through to normal scheduling
	// without deleting the binding (the window may reset before the next turn).
	if paused, _ := shouldAutoPauseOpenAIAccountByQuota(ctx, account); paused {
		return 0, nil, "", nil
	}
	if s.isOpenAIAccountRequestRuntimeBlocked(account, requestedModel) {
		dropTransient()
		return 0, nil, "", nil
	}
	if s.schedulerSnapshot != nil && s.accountRepo != nil {
		latest, latestErr := s.accountRepo.GetByID(ctx, account.ID)
		if errors.Is(latestErr, ErrAccountNotFound) {
			_ = store.DeleteResponseAccount(ctx, derefGroupID(groupID), responseID)
			return 0, nil, "", nil
		}
		if latestErr != nil || latest == nil || !validOwner(latest) {
			return 0, nil, "", nil
		}
		if !parentHealthyForShadow(latest, s.parentAccountLookup(ctx)) {
			_ = store.DeleteResponseAccount(ctx, derefGroupID(groupID), responseID)
			return 0, nil, "", nil
		}
		if requestedModel != "" && !supportsOpenAIRequestModel(latest, requestedModel, openAIRequestModelForSupport(ctx, requestedModel), requireCompact) {
			return 0, nil, "", nil
		}
		if !latest.MembershipAllowsModel(groupID, requestedModel) {
			return 0, nil, "", nil
		}
		if !latest.SupportsOpenAIEndpointCapability(requiredCapability) {
			return 0, nil, "", nil
		}
		if paused, _ := shouldAutoPauseOpenAIAccountByQuota(ctx, latest); paused {
			return 0, nil, "", nil
		}
		if s.isOpenAIAccountRequestRuntimeBlocked(latest, requestedModel) {
			dropTransient()
			return 0, nil, "", nil
		}
		account = latest
	}
	if requireCompact && openAICompactSupportTier(account) == 0 {
		_ = store.DeleteResponseAccount(ctx, derefGroupID(groupID), responseID)
		return 0, nil, "", nil
	}
	return accountID, account, responseID, store
}

// previousResponseOwnerPermanentlyUnusable 报告续链归属账号是否已永久不能继续该响应链
// （停用、关闭调度、已过期、平台不符），此时删除绑定；其余不可用状态均为瞬态。
func previousResponseOwnerPermanentlyUnusable(ctx context.Context, account *Account) bool {
	if account == nil || !account.IsActive() || (!account.Schedulable && !ImageIndependentSchedulingFromContext(ctx)) {
		return true
	}
	if account.AutoPauseOnExpired && account.ExpiresAt != nil && !time.Now().Before(*account.ExpiresAt) {
		return true
	}
	return !account.IsOpenAI() && !openAICompositePoolHTTPResponsesOwner(ctx, account)
}

// HasPreviousResponseBinding 报告 previous_response_id 是否仍绑定到某个账号（不校验
// 账号当前是否可用）。供 composite 池守卫区分「归属账号暂时不可用」与「无归属」。
func (s *OpenAIGatewayService) HasPreviousResponseBinding(ctx context.Context, groupID *int64, previousResponseID string) bool {
	responseID := strings.TrimSpace(previousResponseID)
	if s == nil || responseID == "" {
		return false
	}
	store := s.getOpenAIWSStateStore()
	if store == nil {
		return false
	}
	accountID, err := store.GetResponseAccount(ctx, derefGroupID(groupID), responseID)
	return err == nil && accountID > 0
}

// Only successful terminal responses can become OAuth continuation parents.
// Earlier IDs remain available for diagnostics and usage accounting.
func openAIWSCompletedParentID(eventType string, response gjson.Result) string {
	if eventType != "response.completed" && eventType != "response.done" {
		return ""
	}
	if status := response.Get("status"); status.Exists() && status.String() != "completed" &&
		(eventType != "response.done" || status.String() != "done") {
		return ""
	}
	if response.Get("error").Type != gjson.Null {
		return ""
	}
	id := response.Get("id")
	if id.Type != gjson.String {
		return ""
	}
	return strings.Clone(strings.TrimSpace(id.Str))
}

func openAIWSContinuationID(account *Account, result *OpenAIForwardResult) string {
	if account.IsOpenAIOAuth() {
		if result.ClientDisconnect || !result.SucceededForScheduling() {
			return ""
		}
		return result.ResponseID
	}
	return strings.TrimSpace(result.RequestID)
}

func (s *OpenAIGatewayService) classifyWSContinuationRetry(ctx context.Context, c *gin.Context, wsErr error) (string, bool, error) {
	reason, retryable := classifyOpenAIWSReconnectReason(wsErr)
	if reason == "invalid_encrypted_content" {
		s.markCodexContinuationExternalOnInvalidEncryptedContent(ctx, c)
	}
	if codexContinuationRecoveryForbidden(c) {
		return "", false, newCodexContinuationTerminalError(
			"Codex incremental continuation lost its required upstream connection",
			wsErr,
		)
	}
	return reason, retryable, nil
}
