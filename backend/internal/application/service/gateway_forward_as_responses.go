package service

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/apicompat"
	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/logger"
	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/responseheaders"
	"github.com/gin-gonic/gin"
	"github.com/tidwall/gjson"
	"go.uber.org/zap"

	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/jsonx"
)

// ForwardAsResponses accepts an OpenAI Responses API request body, converts it
// to Anthropic Messages format, forwards to the Anthropic upstream, and converts
// the response back to Responses format. This enables OpenAI Responses API
// clients to access Anthropic models through Anthropic platform groups.
//
// The method follows the same pattern as OpenAIGatewayService.ForwardAsAnthropic
// but in reverse direction: Responses → Anthropic upstream → Responses.
func (s *GatewayService) ForwardAsResponses(
	ctx context.Context,
	c *gin.Context,
	account *Account,
	body []byte,
	parsed *ParsedRequest,
) (*ForwardResult, error) {
	startTime := time.Now()
	if err := rejectGeminiAccountOnAnthropicChain(account); err != nil {
		return nil, err
	}

	// W gateway_forward_as_responses.go:40-46 normalizes legacy messages before tool adaptation.
	normalizedBody, normalized, err := normalizeOpenAIResponsesLegacyIngressWithConfig(s.cfg, body)
	if err != nil {
		return nil, err
	}
	if normalized {
		body = normalizedBody
	}

	// 1. Lower Codex client-side tools to function tools understood by Anthropic.
	adaptedBody, clientToolMapping, err := adaptResponsesClientToolsForAnthropic(body)
	if err != nil {
		return nil, fmt.Errorf("adapt responses client tools: %w", err)
	}

	// 2. Parse Responses request
	var responsesReq apicompat.ResponsesRequest
	if err := jsonx.Unmarshal(adaptedBody, &responsesReq); err != nil {
		return nil, fmt.Errorf("parse responses request: %w", err)
	}
	originalModel := responsesReq.Model
	clientStream := responsesReq.Stream

	// 3. Convert Responses → Anthropic
	mappedModel := resolveClaudeForwardModel(account, originalModel)
	responsesReq.Model = mappedModel

	anthropicReq, err := apicompat.ResponsesToAnthropicRequest(&responsesReq)
	if err != nil {
		writeResponsesError(c, http.StatusBadRequest, "invalid_request_error", err.Error())
		return nil, fmt.Errorf("convert responses to anthropic: %w", err)
	}

	// 3. Force upstream streaming (Anthropic works best with streaming)
	anthropicReq.Stream = true
	reqStream := true

	logger.L().Debug("gateway forward_as_responses: model mapping applied",
		zap.Int64("account_id", account.ID),
		zap.String("original_model", originalModel),
		zap.String("mapped_model", mappedModel),
		zap.Bool("client_stream", clientStream),
	)

	// 5. Marshal Anthropic request body
	anthropicBody, err := jsonx.Marshal(anthropicReq)
	if err != nil {
		return nil, fmt.Errorf("marshal anthropic request: %w", err)
	}

	if err := validateClaude55Request(anthropicBody, mappedModel); err != nil {
		writeResponsesError(c, http.StatusBadRequest, "invalid_request_error", err.Error())
		return nil, err
	}

	// 6. Apply Claude Code mimicry for OAuth accounts (non-Claude-Code endpoints).
	// OpenAI Responses 协议进来的请求永远不是 Claude Code 客户端，所以对 OAuth 账号
	// 必须完整执行 /v1/messages 主路径上的伪装链路（system 重写 + normalize + metadata 注入），
	// 否则会被 Anthropic 判为第三方应用并扣 extra usage。
	// 见 applyClaudeCodeOAuthMimicryToBody 的 godoc。
	isClaudeCode := false
	shouldMimicClaudeCode := account.IsOAuth() && !isClaudeCode

	if shouldMimicClaudeCode {
		anthropicBody = s.applyClaudeCodeOAuthMimicryToBody(ctx, c, account, anthropicBody, anthropicReq.System, mappedModel)
	}

	// 7. Distillation groups do not carry or synthesize any cache fields.
	if s.IsDistillationGroupRequest(c, account) {
		anthropicBody = stripDistillationCacheFields(anthropicBody)
	} else {
		anthropicBody = enforceCacheControlLimit(anthropicBody)
	}

	// 8. Get access token
	token, tokenType, err := s.GetAccessToken(ctx, account)
	if err != nil {
		return nil, fmt.Errorf("get access token: %w", err)
	}

	// 9. Get proxy URL
	proxyURL := ""
	if account.ProxyID != nil && account.Proxy != nil {
		proxyURL = account.Proxy.URL()
	}

	// 10. Build upstream request
	var upstreamReq *http.Request
	var forwardedBody []byte
	var resp *http.Response
	for retriedRotatedToken := false; ; {
		// Anthropic always streams internally. Cancellation policy follows the
		// downstream request so buffered calls honor the configured drain deadline.
		upstreamCtx, releaseUpstreamCtx := detachStreamUpstreamContext(ctx, clientStream)
		upstreamReq, forwardedBody, err = s.buildUpstreamRequest(upstreamCtx, c, account, anthropicBody, token, tokenType, mappedModel, reqStream, shouldMimicClaudeCode)
		releaseUpstreamCtx()
		if err != nil {
			return nil, fmt.Errorf("build upstream request: %w", err)
		}

		// 11. Send request
		resp, err = doAccountHTTPUpstreamWithTLS(s.httpUpstream, upstreamReq, proxyURL, account, s.tlsFPProfileService.ResolveTLSProfile(account))
		if err != nil {
			if resp != nil && resp.Body != nil {
				_ = resp.Body.Close()
			}
			return nil, s.handleUpstreamTransportError(ctx, c, account, err, OpsUpstreamErrorEvent{
				UpstreamURL: safeUpstreamURL(upstreamReq.URL.String()),
			})
		}
		if resp.StatusCode == http.StatusUnauthorized && !retriedRotatedToken {
			if rotatedToken := s.rotatedClaudeAccessToken(ctx, account, token); rotatedToken != "" {
				_ = resp.Body.Close()
				token = rotatedToken
				retriedRotatedToken = true
				continue
			}
		}
		break
	}
	defer func() { _ = resp.Body.Close() }()

	// Bill the final Anthropic effort after conversion and account normalization.
	// For example, OpenAI xhigh is forwarded as output_config.effort=max.
	reasoningEffort := NormalizeClaudeOutputEffort(gjson.GetBytes(forwardedBody, "output_config.effort").String())
	reasoningEffort = ApplyThinkingEnabledFallback(reasoningEffort, forwardedBody, mappedModel)

	// 12. Handle error response with failover
	if resp.StatusCode >= 400 {
		respBody, _ := s.readUpstreamErrorBody(resp)
		_ = resp.Body.Close()
		resp.Body = io.NopCloser(bytes.NewReader(respBody))

		upstreamMsg := strings.TrimSpace(extractUpstreamErrorMessage(respBody))
		upstreamMsg = sanitizeUpstreamErrorMessage(upstreamMsg)
		if s.rateLimitService != nil && s.rateLimitService.handleUpstreamInsufficientBalance(ctx, account, resp.StatusCode, respBody) {
			return nil, &UpstreamFailoverError{
				StatusCode:             resp.StatusCode,
				ResponseBody:           respBody,
				RetryableOnSameAccount: false,
			}
		}

		shouldDisable := false
		if s.rateLimitService != nil {
			shouldDisable = s.rateLimitService.HandleUpstreamError(ctx, account, resp.StatusCode, resp.Header, respBody, mappedModel)
		}
		if shouldDisable || s.shouldFailoverUpstreamError(resp.StatusCode) {
			appendOpsUpstreamError(c, OpsUpstreamErrorEvent{
				Platform:           account.Platform,
				AccountID:          account.ID,
				AccountName:        account.Name,
				UpstreamStatusCode: resp.StatusCode,
				UpstreamRequestID:  resp.Header.Get("x-request-id"),
				Kind:               "failover",
				Message:            upstreamMsg,
			})
			return nil, &UpstreamFailoverError{
				StatusCode:             resp.StatusCode,
				ResponseBody:           respBody,
				RetryableOnSameAccount: !shouldDisable && account.IsPoolMode() && account.IsPoolModeRetryableStatus(resp.StatusCode),
			}
		}

		// Non-failover error: keep the upstream status in Ops, but do not leak
		// upstream-only statuses or messages (for example 410 Gone from a
		// migrated base URL) to the client. Configured passthrough rules win.
		setOpsUpstreamError(c, resp.StatusCode, upstreamMsg, "")
		appendOpsUpstreamError(c, OpsUpstreamErrorEvent{
			ProxyID:            opsUpstreamProxyID(account),
			ProxyName:          opsUpstreamProxyName(account),
			Platform:           account.Platform,
			AccountID:          account.ID,
			AccountName:        account.Name,
			UpstreamStatusCode: resp.StatusCode,
			UpstreamRequestID:  resp.Header.Get("x-request-id"),
			Kind:               "http_error",
			Message:            upstreamMsg,
		})
		if status, errType, errMsg, matched := applyErrorPassthroughRule(
			c, account.Platform, resp.StatusCode, respBody,
			http.StatusBadGateway, "server_error", "Upstream request failed",
		); matched {
			writeResponsesError(c, status, errType, errMsg)
			return nil, fmt.Errorf("upstream error: %d (passthrough rule matched)", resp.StatusCode)
		}

		statusCode, message := mapCompatClientError(resp.StatusCode, upstreamMsg)
		writeResponsesError(c, statusCode, "server_error", message)
		return nil, fmt.Errorf("upstream error: %d %s", resp.StatusCode, upstreamMsg)
	}

	if resp.StatusCode >= 200 && resp.StatusCode < 300 && s.rateLimitService != nil && account.IsAnthropicOAuthOrSetupToken() {
		s.rateLimitService.UpdateSessionWindow(ctx, account, resp.Header)
	}

	// 13. Handle normal response (convert Anthropic → Responses)
	var result *ForwardResult
	var handleErr error
	if clientStream {
		writerSizeBeforeStream := c.Writer.Size()
		result, handleErr = s.handleResponsesStreamingResponse(resp, c, originalModel, mappedModel, reasoningEffort, startTime, clientToolMapping)
		var sseErr *sseStreamErrorEventError
		switch {
		case errors.As(handleErr, &sseErr):
			return nil, s.sseStreamErrorEventFailover(ctx, c, account, resp, sseErr.RawData, mappedModel, c.Writer.Size() != writerSizeBeforeStream)
		case errors.Is(handleErr, errAnthropicNativeStreamIdle) && s.rateLimitService != nil:
			s.rateLimitService.HandleStreamTimeout(ctx, account, originalModel)
		}
	} else {
		result, handleErr = s.handleResponsesBufferedStreamingResponse(resp, c, originalModel, mappedModel, reasoningEffort, startTime, clientToolMapping)
	}

	return result, handleErr
}

func adaptResponsesClientToolsForAnthropic(body []byte) ([]byte, apicompat.ResponsesClientToolMapping, error) {
	if !responsesClientToolsNeedAdaptation(body) {
		return body, apicompat.ResponsesClientToolMapping{}, nil
	}

	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.UseNumber()
	var requestBody map[string]any
	if err := decoder.Decode(&requestBody); err != nil {
		return body, apicompat.ResponsesClientToolMapping{}, err
	}
	additionalToolsChanged, err := liftResponsesAdditionalTools(requestBody)
	if err != nil {
		return body, apicompat.ResponsesClientToolMapping{}, err
	}

	mapping, changed, err := apicompat.AdaptResponsesClientTools(requestBody)
	if err != nil {
		return body, apicompat.ResponsesClientToolMapping{}, err
	}
	changed = changed || additionalToolsChanged
	if !changed {
		return body, mapping, nil
	}
	rebuilt, err := jsonx.Marshal(requestBody)
	if err != nil {
		return body, apicompat.ResponsesClientToolMapping{}, err
	}
	return rebuilt, mapping, nil
}

func responsesClientToolsNeedAdaptation(body []byte) bool {
	additionalToolsMarker := bytes.Contains(body, []byte(`"additional_tools"`))
	customMarker := bytes.Contains(body, []byte(`"custom"`))
	toolSearchMarker := bytes.Contains(body, []byte(`"tool_search"`))
	namespaceMarker := bytes.Contains(body, []byte(`"namespace"`))
	if !additionalToolsMarker && !customMarker && !toolSearchMarker && !namespaceMarker && !bytes.Contains(body, []byte(`\u`)) {
		return false
	}

	if additionalToolsMarker && gjsonArrayContainsResponsesToolType(gjson.GetBytes(body, "input"), "additional_tools") {
		return true
	}
	if !customMarker && !toolSearchMarker && !namespaceMarker && !bytes.Contains(body, []byte(`\u`)) {
		return false
	}
	return gjsonArrayContainsResponsesToolType(gjson.GetBytes(body, "tools"), "custom", "tool_search", "namespace")
}

func gjsonArrayContainsResponsesToolType(items gjson.Result, types ...string) bool {
	if !items.IsArray() {
		return false
	}
	found := false
	items.ForEach(func(_, item gjson.Result) bool {
		itemType := strings.TrimSpace(item.Get("type").String())
		for _, candidate := range types {
			if itemType == candidate {
				found = true
				return false
			}
		}
		return true
	})
	return found
}

func liftResponsesAdditionalTools(requestBody map[string]any) (bool, error) {
	input, ok := requestBody["input"].([]any)
	if !ok {
		return false, nil
	}

	tools, _ := requestBody["tools"].([]any)
	kept := make([]any, 0, len(input))
	changed := false
	for _, raw := range input {
		item, ok := raw.(map[string]any)
		if !ok || strings.TrimSpace(fmt.Sprint(item["type"])) != "additional_tools" {
			kept = append(kept, raw)
			continue
		}
		additional, ok := item["tools"].([]any)
		if !ok {
			return false, fmt.Errorf("additional_tools.tools must be an array")
		}
		tools = append(tools, additional...)
		changed = true
	}
	if !changed {
		return false, nil
	}
	requestBody["tools"] = tools
	requestBody["input"] = kept
	return true, nil
}

// ExtractResponsesReasoningEffortFromBody reads Responses API reasoning.effort
// and normalizes it for usage logging.
func ExtractResponsesReasoningEffortFromBody(body []byte, modelCandidates ...string) *string {
	raw := strings.TrimSpace(gjson.GetBytes(body, "reasoning.effort").String())
	if raw == "" {
		return nil
	}
	model := firstNonEmpty(modelCandidates...)
	if model == "" {
		model = strings.TrimSpace(gjson.GetBytes(body, "model").String())
	}
	normalized := normalizeOpenAIReasoningEffortForModel(raw, model)
	if normalized == "" {
		return nil
	}
	return &normalized
}

func bufferedAnthropicUsage(usage ClaudeUsage) apicompat.AnthropicUsage {
	result := apicompat.AnthropicUsage{
		InputTokens:                     usage.InputTokens,
		OutputTokens:                    usage.OutputTokens,
		CacheCreationInputTokens:        usage.CacheCreationInputTokens,
		CacheCreationInputTokensPresent: true,
		CacheReadInputTokens:            usage.CacheReadInputTokens,
	}
	if usage.ReasoningTokens != nil {
		result.OutputTokensDetails = &apicompat.AnthropicOutputTokensDetails{ThinkingTokens: *usage.ReasoningTokens}
	}
	return result
}

func mergeAnthropicUsage(dst *ClaudeUsage, src apicompat.AnthropicUsage) {
	if dst == nil {
		return
	}

	cacheReadTokens := max(src.CacheReadInputTokens, 0)
	hasCacheReadTokens := src.CacheReadInputTokensPresent || src.CacheReadInputTokens != 0
	if cacheReadTokens == 0 && (src.CachedTokensPresent || src.CachedTokens != 0) {
		cacheReadTokens = max(src.CachedTokens, 0)
		hasCacheReadTokens = true
	}
	if cacheReadTokens == 0 && src.PromptTokensDetails != nil && (src.PromptTokensDetails.CachedTokensPresent || src.PromptTokensDetails.CachedTokens != 0) {
		cacheReadTokens = max(src.PromptTokensDetails.CachedTokens, 0)
		hasCacheReadTokens = true
	}
	if cacheReadTokens == 0 && src.PromptCacheHitTokens != nil {
		cacheReadTokens = max(*src.PromptCacheHitTokens, 0)
		hasCacheReadTokens = true
	}
	mergeAnthropicCacheCreationUsage(dst, src)

	// Some Anthropic-compatible providers retain OpenAI-style prompt/cache
	// fields. Prefer those authoritative totals or hit/miss buckets over the
	// overloaded input_tokens field. This covers Kimi's changing stream
	// semantics as well as GLM/DeepSeek cache aliases.
	if src.PromptTokens <= 0 && src.PromptCacheHitTokens == nil && src.PromptCacheMissTokens == nil && !dst.promptTotalPresent {
		// Without an authoritative prompt total or miss bucket, input_tokens is
		// provider-specific: it may already be the uncached bucket, or it may be
		// a total from an earlier event. Do not infer a subtraction merely because
		// a later event contains cache buckets; that would corrupt providers whose
		// stream uses independent input and cache fields.
		if src.InputTokens > 0 {
			dst.InputTokens = src.InputTokens
		}
	}
	if hasCacheReadTokens && (cacheReadTokens > 0 || dst.CacheReadInputTokens <= 0) {
		dst.CacheReadInputTokens = cacheReadTokens
	}
	normalizeAnthropicPromptTotal(dst, src.PromptTokens, src.PromptCacheMissTokens)
	if src.OutputTokens > 0 {
		dst.OutputTokens = src.OutputTokens
	}
	if src.OutputTokensDetails != nil {
		dst.ReasoningTokens = &src.OutputTokensDetails.ThinkingTokens
	}
}

func normalizeAnthropicPromptTotal(usage *ClaudeUsage, promptTokens int, promptCacheMissTokens *int) {
	if promptCacheMissTokens != nil {
		usage.promptTotalPresent = false
		usage.InputTokens = max(*promptCacheMissTokens, 0)
		return
	}
	if promptTokens > 0 {
		usage.promptTotalTokens = promptTokens
		usage.promptTotalPresent = true
	}
	if usage.promptTotalPresent {
		usage.InputTokens = max(usage.promptTotalTokens-usage.CacheReadInputTokens-usage.CacheCreationInputTokens, 0)
	}
}

func mergeAnthropicCacheCreationUsage(dst *ClaudeUsage, src apicompat.AnthropicUsage) {
	if src.HasCacheCreationInputTokens() && (src.CacheCreationInputTokens > 0 || dst.CacheCreationInputTokens <= 0) {
		dst.CacheCreationInputTokens = max(src.CacheCreationInputTokens, 0)
		dst.cacheCreationInputTokensPresent = true
		dst.cacheCreationInputTokensFromDetails = false
	}
	// Some stream deltas carry two default zeros. Keep prior TTL attribution
	// for that pair, while allowing a single explicit zero to correct a bucket.
	if ttl := src.CacheCreation; ttl != nil && ttl.Ephemeral5mInputTokens != nil && ttl.Ephemeral1hInputTokens != nil &&
		*ttl.Ephemeral5mInputTokens == 0 && *ttl.Ephemeral1hInputTokens == 0 {
		return
	}
	if src.CacheCreation != nil {
		if src.CacheCreation.Ephemeral5mInputTokens != nil {
			dst.CacheCreation5mTokens = max(*src.CacheCreation.Ephemeral5mInputTokens, 0)
		}
		if src.CacheCreation.Ephemeral1hInputTokens != nil {
			dst.CacheCreation1hTokens = max(*src.CacheCreation.Ephemeral1hInputTokens, 0)
		}
		if (!dst.cacheCreationInputTokensPresent || dst.cacheCreationInputTokensFromDetails || dst.CacheCreationInputTokens <= 0) && (src.CacheCreation.Ephemeral5mInputTokens != nil || src.CacheCreation.Ephemeral1hInputTokens != nil) {
			dst.CacheCreationInputTokens = dst.CacheCreation5mTokens + dst.CacheCreation1hTokens
			dst.cacheCreationInputTokensFromDetails = true
		}
	}
}

func syncAnthropicResponsesUsage(state *apicompat.AnthropicEventToResponsesState, usage ClaudeUsage) {
	state.InputTokens = usage.InputTokens
	state.OutputTokens = usage.OutputTokens
	state.CacheReadInputTokens = usage.CacheReadInputTokens
	state.CacheCreationInputTokens = usage.CacheCreationInputTokens
}

// Keep the downstream stream in step with the cumulative billable counters,
// including cache-only updates where the upstream omitted prompt_tokens.
func normalizeAnthropicEventUsageForResponses(event *apicompat.AnthropicStreamEvent, usage ClaudeUsage) {
	if event.Message != nil {
		event.Message.Usage = bufferedAnthropicUsage(usage)
	}
	if event.Usage != nil {
		*event.Usage = bufferedAnthropicUsage(usage)
	}
}

// handleResponsesBufferedStreamingResponse reads all Anthropic SSE events from
// the upstream streaming response, assembles them into a complete Anthropic
// response, converts to Responses API JSON format, and writes it to the client.
func (s *GatewayService) handleResponsesBufferedStreamingResponse(
	resp *http.Response,
	c *gin.Context,
	originalModel string,
	mappedModel string,
	reasoningEffort *string,
	startTime time.Time,
	clientToolMapping apicompat.ResponsesClientToolMapping,
) (*ForwardResult, error) {
	observer := beginUpstreamResponseModelObservation(c)
	requestID := resp.Header.Get("x-request-id")

	scanner := bufio.NewScanner(resp.Body)
	maxLineSize := defaultMaxLineSize
	if s.cfg != nil && s.cfg.Gateway.MaxLineSize > 0 {
		maxLineSize = s.cfg.Gateway.MaxLineSize
	}
	scanner.Buffer(make([]byte, 0, 64*1024), maxLineSize)
	// Ported from W backend/internal/service/gateway_forward_as_responses.go:460.
	scanner.Split(newBoundedSSESplit(s.cfg, maxLineSize, nil))

	// Accumulate the final Anthropic response from streaming events
	var finalResp *apicompat.AnthropicResponse
	var thinkingCollector apicompat.AnthropicSignedThinkingCollector
	preserveSignedThinking := isClaude55SignedThinkingModel(mappedModel)
	var usage ClaudeUsage
	// Ported from W backend/internal/service/gateway_forward_as_responses.go:465.
	streamStatus := &anthropicCompatStream{body: resp.Body}

	for scanner.Scan() {
		line := scanner.Text()
		eventType, ok := extractOpenAISSEEventLine(line)
		if !ok {
			continue
		}

		// Read the data line
		if !scanner.Scan() {
			break
		}
		payload, ok := extractOpenAISSEDataLine(scanner.Text())
		if !ok {
			continue
		}

		var event apicompat.AnthropicStreamEvent
		if err := jsonx.Unmarshal([]byte(payload), &event); err != nil {
			logger.L().Warn("forward_as_responses buffered: failed to parse event",
				zap.Error(err),
				zap.String("request_id", requestID),
				zap.String("event_type", eventType),
			)
			continue
		}

		// message_start carries the initial response structure
		observer.ObserveAnthropic([]byte(payload))
		// Ported from W backend/internal/service/gateway_forward_as_responses.go:495-498. Deviation: L's
		// anthropicCompatStream.observe takes []byte (W passes string).
		streamStatus.observe(&event, []byte(payload))
		if streamStatus.upstreamErrType != "" {
			break
		}
		if event.Type == "message_start" && event.Message != nil {
			finalResp = event.Message
			mergeAnthropicUsage(&usage, event.Message.Usage)
		}

		// message_delta carries final usage and stop_reason
		if event.Type == "message_delta" {
			if event.Usage != nil {
				mergeAnthropicUsage(&usage, *event.Usage)
			}
			if event.Delta != nil && event.Delta.StopReason != "" && finalResp != nil {
				finalResp.StopReason = apicompat.AnthropicStopReasonPtr(event.Delta.StopReason)
			}
		}

		// Accumulate content blocks
		if event.Type == "content_block_start" && event.ContentBlock != nil && finalResp != nil {
			finalResp.Content = append(finalResp.Content, *event.ContentBlock)
			if preserveSignedThinking {
				thinkingCollector.Start(len(finalResp.Content)-1, *event.ContentBlock)
			}
		}
		if event.Type == "content_block_delta" && event.Delta != nil && finalResp != nil && event.Index != nil {
			idx := *event.Index
			if idx >= 0 && idx < len(finalResp.Content) {
				switch event.Delta.Type {
				case "text_delta":
					finalResp.Content[idx].Text += event.Delta.Text
				case "thinking_delta", "signature_delta":
					if preserveSignedThinking {
						thinkingCollector.Delta(idx, event.Delta)
					} else if event.Delta.Type == "thinking_delta" {
						finalResp.Content[idx].Thinking += event.Delta.Thinking
					}
				case "input_json_delta":
					finalResp.Content[idx].Input = appendRawJSON(finalResp.Content[idx].Input, event.Delta.PartialJSON)
				}
			}
		}
	}

	if err := scanner.Err(); err != nil {
		if !errors.Is(err, context.Canceled) && !errors.Is(err, context.DeadlineExceeded) {
			logger.L().Warn("forward_as_responses buffered: read error",
				zap.Error(err),
				zap.String("request_id", requestID),
			)
		}
	}

	// Ported from W backend/internal/service/gateway_forward_as_responses.go:546-556: transport failures,
	// upstream error events and missing terminal events never finalize success;
	// observed usage is still returned for settlement.
	streamStatus.readErr = scanner.Err()
	if failure := streamStatus.failure(); failure != nil {
		_ = resp.Body.Close()
		writeResponsesError(c, http.StatusBadGateway, "server_error", failure.message)
		return &ForwardResult{
			UpstreamResponseModel:         observer.Model(),
			UpstreamResponseModelConflict: observer.Conflict(),
			UpstreamResponseServiceTier:   observer.ServiceTier(),
			RequestID:                     requestID, UpstreamHeaders: resp.Header, Usage: usage,
			Model: originalModel, UpstreamModel: mappedModel, ReasoningEffort: reasoningEffort,
			Duration: time.Since(startTime),
		}, failure.err
	}

	if finalResp == nil {
		writeResponsesError(c, http.StatusBadGateway, "server_error", "Upstream stream ended without a response")
		return nil, fmt.Errorf("upstream stream ended without response")
	}

	// Update usage from accumulated delta
	finalResp.Usage = bufferedAnthropicUsage(usage)

	// Convert to Responses format
	if isClaude55SignedThinkingModel(mappedModel) {
		finalResp.Model = mappedModel
	}
	var thinkingReplayError *apicompat.ResponsesError
	if preserveSignedThinking {
		thinkingReplayError = thinkingCollector.Apply(finalResp)
	}
	responsesResp := apicompat.AnthropicToResponsesResponse(finalResp)
	if thinkingReplayError != nil {
		responsesResp.Status = "failed"
		responsesResp.Error = thinkingReplayError
	}
	responsesResp.Model = originalModel // Use original model name

	if s.responseHeaderFilter != nil {
		responseheaders.WriteFilteredHeaders(c.Writer.Header(), resp.Header, s.responseHeaderFilter)
	}
	// 非流式响应必须是 application/json。上游被强制流式后会返回
	// Content-Type: text/event-stream，经 WriteFilteredHeaders 透传后会污染
	// 响应头；而 c.Data/c.JSON 走 Gin 的 writeContentType（仅当头不存在时才设置），
	// 无法覆盖已存在的 SSE 头。这里显式 Set 强制改回 JSON，避免下游中间层
	// （如 new-api）按 Content-Type 误判为流式。
	c.Writer.Header().Set("Content-Type", "application/json; charset=utf-8")
	if respBytes, err := jsonx.Marshal(responsesResp); err == nil {
		respBytes = reverseToolNamesIfPresent(c, respBytes)
		if !clientToolMapping.Empty() {
			respBytes, _, err = apicompat.RestoreResponsesClientToolPayload(respBytes, clientToolMapping)
			if err != nil {
				return nil, fmt.Errorf("restore responses client tools: %w", err)
			}
		}
		c.Data(http.StatusOK, "application/json; charset=utf-8", respBytes)
	} else {
		c.JSON(http.StatusOK, responsesResp)
	}

	return &ForwardResult{
		UpstreamResponseModel:         observer.Model(),
		UpstreamResponseModelConflict: observer.Conflict(),
		UpstreamResponseServiceTier:   observer.ServiceTier(),
		RequestID:                     requestID,
		UpstreamHeaders:               resp.Header,
		Usage:                         usage,
		Model:                         originalModel,
		UpstreamModel:                 mappedModel,
		ReasoningEffort:               reasoningEffort,
		Stream:                        false,
		Duration:                      time.Since(startTime),
	}, nil
}

// handleResponsesStreamingResponse reads Anthropic SSE events from upstream,
// converts each to Responses SSE events, and writes them to the client.
func (s *GatewayService) handleResponsesStreamingResponse(
	resp *http.Response,
	c *gin.Context,
	originalModel string,
	mappedModel string,
	reasoningEffort *string,
	startTime time.Time,
	clientToolMapping apicompat.ResponsesClientToolMapping,
) (*ForwardResult, error) {
	observer := beginUpstreamResponseModelObservation(c)
	requestID := resp.Header.Get("x-request-id")

	if s.responseHeaderFilter != nil {
		responseheaders.WriteFilteredHeaders(c.Writer.Header(), resp.Header, s.responseHeaderFilter)
	}
	c.Writer.Header().Set("Content-Type", "text/event-stream")
	c.Writer.Header().Set("Cache-Control", "no-cache")
	c.Writer.Header().Set("Connection", "keep-alive")
	c.Writer.Header().Set("X-Accel-Buffering", "no")
	c.Writer.WriteHeader(http.StatusOK)

	state := apicompat.NewAnthropicEventToResponsesState()
	state.Model = originalModel
	state.PreserveThinkingSignatures = isClaude55SignedThinkingModel(mappedModel)
	var clientToolRestorer *apicompat.ResponsesClientToolStreamRestorer
	if !clientToolMapping.Empty() {
		clientToolRestorer = apicompat.NewResponsesClientToolStreamRestorer(clientToolMapping)
	}
	var usage ClaudeUsage
	var firstTokenMs *int
	firstChunk := true
	writerSizeBeforeStream := c.Writer.Size()
	toolNameRestorer := newToolNameStreamRestorer(toolNameRewriteFromContext(c))

	stream := newAnthropicCompatStream(s.cfg, c, resp, "forward_as_responses", requestID)
	defer stream.stop()

	resultWithUsage := func() *ForwardResult {
		return &ForwardResult{
			UpstreamResponseModel:         observer.Model(),
			UpstreamResponseModelConflict: observer.Conflict(),
			UpstreamResponseServiceTier:   observer.ServiceTier(),
			RequestID:                     requestID,
			UpstreamHeaders:               resp.Header,
			Usage:                         usage,
			Model:                         originalModel,
			UpstreamModel:                 mappedModel,
			ReasoningEffort:               reasoningEffort,
			Stream:                        true,
			Duration:                      time.Since(startTime),
			FirstTokenMs:                  firstTokenMs,
			ClientDisconnect:              stream.clientDisconnected,
		}
	}

	writeEvent := func(evt apicompat.ResponsesStreamEvent) bool {
		if clientToolRestorer == nil {
			sse, err := apicompat.ResponsesEventToSSE(evt)
			if err != nil {
				logger.L().Warn("forward_as_responses stream: failed to marshal event",
					zap.Error(err),
					zap.String("request_id", requestID),
				)
				return false
			}
			if _, err := io.WriteString(c.Writer, reverseToolNamesIfPresentString(c, sse)); err != nil {
				logger.L().Info("forward_as_responses stream: client disconnected",
					zap.String("request_id", requestID),
				)
				return true
			}
			return false
		}

		payload, err := jsonx.Marshal(evt)
		if err != nil {
			logger.L().Warn("forward_as_responses stream: failed to marshal event",
				zap.Error(err),
				zap.String("request_id", requestID),
			)
			return false
		}
		payload = reverseToolNamesIfPresent(c, payload)
		payloads, _, err := clientToolRestorer.RestoreEvent(payload)
		if err != nil {
			logger.L().Warn("forward_as_responses stream: failed to restore client tools",
				zap.Error(err),
				zap.String("request_id", requestID),
			)
			return false
		}
		for _, restored := range payloads {
			eventType := gjson.GetBytes(restored, "type").String()
			if _, err := fmt.Fprintf(c.Writer, "event: %s\ndata: %s\n\n", eventType, restored); err != nil {
				logger.L().Info("forward_as_responses stream: client disconnected",
					zap.String("request_id", requestID),
				)
				return true
			}
		}
		return false
	}

	// processEvent handles a single parsed Anthropic SSE event.
	processEvent := func(event *apicompat.AnthropicStreamEvent) {
		if firstChunk {
			firstChunk = false
			ms := int(time.Since(startTime).Milliseconds())
			firstTokenMs = &ms
		}

		// Extract usage from message_delta
		if event.Type == "message_delta" && event.Usage != nil {
			mergeAnthropicUsage(&usage, *event.Usage)
		}
		// Also capture usage from message_start
		if event.Type == "message_start" && event.Message != nil {
			mergeAnthropicUsage(&usage, event.Message.Usage)
		}
		if stream.clientDisconnected {
			return
		}

		// Convert to Responses events
		syncAnthropicResponsesUsage(state, usage)
		normalizeAnthropicEventUsageForResponses(event, usage)
		events := apicompat.AnthropicEventToResponsesEvents(event, state)
		for _, evt := range events {
			if writeEvent(evt) {
				stream.markClientDisconnected()
				return
			}
		}
		if len(events) > 0 {
			c.Writer.Flush()
		}
	}

	finalizeStream := func() (*ForwardResult, error) {
		if failure := stream.failure(); failure != nil {
			return finishAnthropicCompatStreamFailure(c, writerSizeBeforeStream, failure, resultWithUsage(), func() {
				writeAnthropicCompatResponsesStreamFailure(c, state, clientToolRestorer, failure)
			})
		}
		if stream.clientDisconnected {
			return resultWithUsage(), nil
		}
		if finalEvents := apicompat.FinalizeAnthropicResponsesStream(state); len(finalEvents) > 0 {
			for _, evt := range finalEvents {
				if writeEvent(evt) {
					stream.markClientDisconnected()
					return resultWithUsage(), nil
				}
			}
			c.Writer.Flush()
		}
		return resultWithUsage(), nil
	}

	// Read Anthropic SSE events
	for {
		line, ok := stream.nextLine()
		if !ok {
			break
		}
		eventField, ok := extractAnthropicCompatSSEField(line, "event")
		eventType := strings.TrimSpace(string(eventField))
		if !ok {
			continue
		}

		// Read data line
		dataLine, ok := stream.nextLine()
		if !ok {
			break
		}
		payload, ok := extractAnthropicCompatSSEField(dataLine, "data")
		if !ok {
			continue
		}

		var restored [2][]byte
		n := 1
		if toolNameRestorer == nil {
			restored[0] = payload
		} else {
			n = toolNameRestorer.restoreInto(payload, &restored)
		}
		for _, payload := range restored[:n] {
			var event apicompat.AnthropicStreamEvent
			if err := jsonx.Unmarshal(payload, &event); err != nil {
				logger.L().Warn("forward_as_responses stream: failed to parse event",
					zap.Error(err),
					zap.String("request_id", requestID),
					zap.String("event_type", eventType),
				)
				continue
			}

			stream.observe(&event, payload)
			observer.ObserveAnthropic([]byte(payload))
			if stream.upstreamErrType != "" {
				break
			}
			processEvent(&event)
		}
		if stream.upstreamErrType != "" {
			break
		}
	}
	flushToolNameCarry(c, c.Writer.Size() != writerSizeBeforeStream, toolNameRestorer, processEvent)

	return finalizeStream()
}

// appendRawJSON appends a JSON fragment string to existing raw JSON.
func appendRawJSON(existing json.RawMessage, fragment string) json.RawMessage {
	if len(existing) == 0 || isEmptyJSONObjectPlaceholder(existing) {
		return json.RawMessage(fragment)
	}
	return json.RawMessage(string(existing) + fragment)
}

func isEmptyJSONObjectPlaceholder(existing json.RawMessage) bool {
	if len(existing) > 64 {
		return false
	}
	trimmed := bytes.TrimSpace(existing)
	if len(trimmed) < 2 || trimmed[0] != '{' || trimmed[len(trimmed)-1] != '}' {
		return false
	}
	for _, value := range trimmed[1 : len(trimmed)-1] {
		switch value {
		case ' ', '\t', '\r', '\n':
		default:
			return false
		}
	}
	return true
}

// writeResponsesError writes an error response in OpenAI Responses API format.
func writeResponsesError(c *gin.Context, statusCode int, code, message string) {
	MarkResponseCommitted(c)
	c.JSON(statusCode, gin.H{
		"error": gin.H{
			"code":    code,
			"message": message,
		},
	})
}

// mapUpstreamStatusCode maps upstream HTTP status codes to appropriate client-facing codes.
func mapUpstreamStatusCode(code int) int {
	if code >= 500 {
		return http.StatusBadGateway
	}
	return code
}

func mapCompatClientError(statusCode int, upstreamMessage string) (int, string) {
	switch statusCode {
	case http.StatusBadRequest, http.StatusNotFound,
		http.StatusRequestEntityTooLarge, http.StatusUnprocessableEntity:
		return statusCode, upstreamMessage
	default:
		return http.StatusBadGateway, "Upstream request failed"
	}
}

func mergeRawAnthropicUsage(node gjson.Result, usage *ClaudeUsage) {
	if !node.IsObject() {
		return
	}
	// Keep raw Messages usage field-tolerant: one malformed or string-valued
	// counter must not discard the other billable counters in the snapshot.
	snapshot := apicompat.AnthropicUsage{
		InputTokens:              int(node.Get("input_tokens").Int()),
		OutputTokens:             int(node.Get("output_tokens").Int()),
		CacheCreationInputTokens: int(node.Get("cache_creation_input_tokens").Int()),
		CacheReadInputTokens:     int(node.Get("cache_read_input_tokens").Int()),
		PromptTokens:             int(node.Get("prompt_tokens").Int()),
		CachedTokens:             int(node.Get("cached_tokens").Int()),
	}
	if ttl := node.Get("cache_creation"); ttl.IsObject() {
		snapshot.CacheCreation = &apicompat.AnthropicCacheCreation{}
		if short := ttl.Get("ephemeral_5m_input_tokens"); short.Exists() && short.Type != gjson.Null {
			count := int(short.Int())
			snapshot.CacheCreation.Ephemeral5mInputTokens = &count
		}
		if long := ttl.Get("ephemeral_1h_input_tokens"); long.Exists() && long.Type != gjson.Null {
			count := int(long.Int())
			snapshot.CacheCreation.Ephemeral1hInputTokens = &count
		}
	}
	if aggregate := node.Get("cache_creation_input_tokens"); aggregate.Exists() && aggregate.Type != gjson.Null {
		snapshot.CacheCreationInputTokensPresent = true
	}
	if cached := node.Get("prompt_tokens_details.cached_tokens"); cached.Exists() && cached.Type != gjson.Null {
		snapshot.PromptTokensDetails = &apicompat.AnthropicPromptTokensDetails{CachedTokens: int(cached.Int())}
	}
	if hit := node.Get("prompt_cache_hit_tokens"); hit.Exists() && hit.Type != gjson.Null {
		snapshot.PromptCacheHitTokens = new(int(hit.Int()))
	}
	if miss := node.Get("prompt_cache_miss_tokens"); miss.Exists() && miss.Type != gjson.Null {
		snapshot.PromptCacheMissTokens = new(int(miss.Int()))
	}
	mergeAnthropicUsage(usage, snapshot)
}
