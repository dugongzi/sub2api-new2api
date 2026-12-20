package service

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/openai"
	"github.com/tidwall/gjson"

	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/apicompat"
	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/logger"
	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/responseheaders"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/jsonx"
)

const OpenAIResponsesToolsUnsupportedReason GatewayFailureReason = "openai_responses_tools_unsupported"

// forwardResponsesViaRawChatCompletions serves /v1/responses clients through an
// upstream that only supports /v1/chat/completions.
func (s *OpenAIGatewayService) forwardResponsesViaRawChatCompletions(
	ctx context.Context,
	c *gin.Context,
	account *Account,
	body []byte,
	startTime time.Time,
) (result *OpenAIForwardResult, forwardErr error) {
	beginUpstreamResponseModelObservation(c)
	defer func() { applyChatFallbackObservation(c, result) }()

	var responsesReq apicompat.ResponsesRequest
	if err := jsonx.Unmarshal(body, &responsesReq); err != nil {
		writeOpenAIResponsesFallbackError(c, http.StatusBadRequest, "invalid_request_error", "Failed to parse request body")
		return nil, fmt.Errorf("parse responses request: %w", err)
	}
	requestedStream := responsesReq.Stream
	deepSeekCompact := isOpenAINativeCompactionV2(c) &&
		HasCompactionTriggerInInput(body) &&
		isDeepSeekSemanticsChatUpstream(account, account.GetMappedModel(responsesReq.Model))
	compactRequest, hasCompatCompactionItem := inspectCompatCompactionInput(body)
	compactClientStream := compactRequest && requestedStream
	if deepSeekCompact {
		rewrittenBody, err := buildDeepSeekCompactChatBody(body)
		if err != nil {
			writeOpenAIResponsesFallbackError(c, http.StatusBadRequest, "invalid_request_error", err.Error())
			return nil, fmt.Errorf("build deepseek compact chat body: %w", err)
		}
		body = rewrittenBody
		compactRequest = true
		compactClientStream = requestedStream
		if err := jsonx.Unmarshal(body, &responsesReq); err != nil {
			writeOpenAIResponsesFallbackError(c, http.StatusBadRequest, "invalid_request_error", "Failed to parse rewritten request body")
			return nil, fmt.Errorf("parse rewritten responses request: %w", err)
		}
	} else if hasCompatCompactionItem {
		rewrittenBody, err := rewriteCompatCompactRequestBody(body)
		if err != nil {
			writeOpenAIResponsesFallbackError(c, http.StatusBadRequest, "invalid_request_error", err.Error())
			return nil, fmt.Errorf("rewrite compact-compatible request: %w", err)
		}
		body = rewrittenBody
		if err := jsonx.Unmarshal(body, &responsesReq); err != nil {
			writeOpenAIResponsesFallbackError(c, http.StatusBadRequest, "invalid_request_error", "Failed to parse rewritten request body")
			return nil, fmt.Errorf("parse rewritten responses request: %w", err)
		}
	}
	originalModel := strings.TrimSpace(responsesReq.Model)
	if originalModel == "" {
		writeOpenAIResponsesFallbackError(c, http.StatusBadRequest, "invalid_request_error", "model is required")
		return nil, fmt.Errorf("missing model in request")
	}

	clientStream := responsesReq.Stream
	serviceTier := extractOpenAIServiceTierFromBody(body)
	// custom 工具（如 codex 的 exec）降级为 function 工具转发，回程需按名字还原为
	// custom_tool_call 项，先记下名字集合；tool_search 工具同理，回程还原为
	// tool_search_call 项；namespace 子工具（如 MCP 工具）摊平转发，回程按映射还原
	// 为带 namespace 字段的 function_call 项。
	effectiveTools, err := apicompat.EffectiveResponsesTools(&responsesReq)
	if err != nil {
		writeOpenAIResponsesFallbackError(c, http.StatusBadRequest, "invalid_request_error", err.Error())
		return nil, fmt.Errorf("resolve responses tools: %w", err)
	}
	billingModel := resolveOpenAIForwardModel(account, originalModel, "")
	upstreamModel := normalizeOpenAIModelForUpstream(account, billingModel)
	if cappedBody, changed, policyErr := enforceOpenAIGPT63PersistentCeilingFromContext(ctx, account, upstreamModel, body); policyErr != nil {
		if IsReasoningEffortPolicyDenied(policyErr) {
			writeOpenAIReasoningEffortPolicyDeniedResponse(c, policyErr)
		}
		return nil, policyErr
	} else if changed {
		body = cappedBody
		if responsesReq.Reasoning != nil {
			responsesReq.Reasoning.Effort = gjson.GetBytes(body, "reasoning.effort").String()
		}
	}
	if err := s.validateOpenAICompatEffort(body, upstreamModel); err != nil {
		writeOpenAIResponsesFallbackError(c, http.StatusBadRequest, "invalid_request_error", err.Error())
		return nil, err
	}
	if requiresResponsesForToolCalls(upstreamModel) && len(effectiveTools) > 0 {
		err := fmt.Errorf("%s requires Responses for tool calls; this account only supports Chat Completions", normalizeKnownOpenAICodexModel(upstreamModel))
		// A managed gateway can select another account. Do not commit an error or
		// attempt a lossy Chat conversion before the existing failover loop runs.
		// Direct/single-account callers have no selector and keep their JSON 400.
		if s.accountRepo != nil {
			return nil, &UpstreamFailoverError{
				StatusCode:        http.StatusBadRequest,
				Stage:             GatewayFailureStageRequestCompatibility,
				Scope:             GatewayFailureScopeRequest,
				Reason:            OpenAIResponsesToolsUnsupportedReason,
				NextAccountAction: NextAccountRetry,
				ClientStatusCode:  http.StatusBadRequest,
				ClientMessage:     err.Error(),
			}
		}
		writeOpenAIResponsesFallbackError(c, http.StatusBadRequest, "invalid_request_error", err.Error())
		return nil, err
	}
	customTools := apicompat.CustomToolNames(effectiveTools)
	toolSearch := apicompat.HasToolSearchTool(effectiveTools)
	namespaceTools := apicompat.NamespaceToolNames(effectiveTools)

	chatReq, err := apicompat.ResponsesToChatCompletionsRequest(&responsesReq)
	if err != nil {
		writeOpenAIResponsesFallbackError(c, http.StatusBadRequest, "invalid_request_error", err.Error())
		return nil, fmt.Errorf("convert responses to chat completions: %w", err)
	}

	chatReq.Model = upstreamModel
	if openai.GPT63ModelID(upstreamModel) != "" || openai.GPT62ModelID(upstreamModel) != "" {
		chatReq.Temperature = nil
		chatReq.TopP = nil
	}
	if clientStream {
		chatReq.StreamOptions = &apicompat.ChatStreamOptions{IncludeUsage: true}
	}

	chatBody, err := jsonx.Marshal(chatReq)
	if err != nil {
		return nil, fmt.Errorf("marshal chat completions fallback request: %w", err)
	}
	chatBody = stripDeepSeekUnsupportedChatResponseFormat(account, chatBody)
	// /v1/responses 降级到 raw CC 的出站与 forwardAsRawChatCompletions 共用同一个
	// 独立 Ollama Cloud token 钩子；chatReq.Model 已是模型映射后的 upstreamModel。
	// reasoning 归一化与 raw 路径同序：先归一化 request（历史 assistant 消息的
	// reasoning_content → reasoning）再 clamp max_tokens。
	chatBody = applyRawChatCompletionsReasoningCompatRequest(account, upstreamModel, chatBody)
	chatBody = clampOllamaCloudUpstreamMaxTokens(account, chatBody)
	reasoningEffort := extractOpenAIReasoningEffortFromBody(chatBody, upstreamModel, billingModel, originalModel)
	// 国产模型默认 effort 补充：需要 mappedModel 判定，推迟到 billingModel 算出之后。
	reasoningEffort = ApplyThinkingEnabledFallback(reasoningEffort, body, billingModel)
	chatBody, err = s.applyOpenAIFastPolicyToBody(ctx, account, upstreamModel, chatBody)
	if err != nil {
		var blocked *OpenAIFastBlockedError
		if errors.As(err, &blocked) {
			writeOpenAIFastPolicyBlockedResponse(c, blocked)
		}
		return nil, err
	}
	if serviceTier == nil {
		serviceTier = extractOpenAIServiceTierFromBody(chatBody)
	}

	logger.L().Debug("openai responses: forwarding via raw chat completions",
		zap.Int64("account_id", account.ID),
		zap.String("original_model", originalModel),
		zap.String("billing_model", billingModel),
		zap.String("upstream_model", upstreamModel),
		zap.Bool("stream", clientStream),
	)

	// Build and send upstream request via the shared CC pipeline
	apiKey, targetURL, err := s.resolveCCFallbackTarget(account)
	if err != nil {
		return nil, err
	}
	// DeepSeek native compaction uses the local Chat bridge. Retry once only
	// when this account explicitly maps the fallback and no output was sent.
	var resp *http.Response
	for attempt := 0; ; attempt++ {
		resp, err = s.sendCCUpstreamRequest(ctx, c, account, targetURL, chatBody, clientStream, apiKey, account.GetOpenAIUserAgent(), "")
		if err != nil {
			return nil, err
		}
		if !deepSeekCompact || attempt != 0 || ctx.Err() != nil || (resp.StatusCode != http.StatusBadRequest && resp.StatusCode != http.StatusNotFound) {
			break
		}
		fallback := s.resolveOpenAICompactFallbackModel(account, originalModel)
		if fallback == "" || strings.EqualFold(fallback, upstreamModel) {
			break
		}
		errorBody, message := s.readOpenAIUpstreamError(resp)
		if !isOpenAICompactModelFailure(resp.StatusCode, message, errorBody) || ctx.Err() != nil {
			break
		}
		s.appendOpenAICompactFallbackRetryOps(c, account, resp, errorBody, message, false)
		_ = resp.Body.Close()
		upstreamModel = fallback
		chatBody = ReplaceModelInBody(chatBody, fallback)
		SetOpsUpstreamModel(c, fallback)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode >= 400 {
		respBody, upstreamMsg := s.readOpenAIUpstreamError(resp)
		if foErr := s.failoverOpenAIUpstreamHTTPError(ctx, c, account, resp, respBody, upstreamMsg, upstreamModel); foErr != nil {
			return nil, foErr
		}
		return s.handleErrorResponse(ctx, resp, c, account, chatBody, billingModel)
	}

	if compactRequest {
		return s.bufferCompatCompactAsResponses(account, c, resp, originalModel, compactClientStream, billingModel, upstreamModel, reasoningEffort, serviceTier, startTime, deepSeekCompact)
	}
	if clientStream {
		return s.streamChatCompletionsAsResponses(c, resp, account, originalModel, customTools, toolSearch, namespaceTools, billingModel, upstreamModel, reasoningEffort, serviceTier, startTime, account.IsCodexThinkingTagNormalizationEnabled())
	}
	return s.bufferChatCompletionsAsResponses(c, resp, account, originalModel, customTools, toolSearch, namespaceTools, billingModel, upstreamModel, reasoningEffort, serviceTier, startTime, account.IsCodexThinkingTagNormalizationEnabled())
}

func (s *OpenAIGatewayService) bufferCompatCompactAsResponses(
	account *Account,
	c *gin.Context,
	resp *http.Response,
	originalModel string,
	clientWantsStream bool,
	billingModel string,
	upstreamModel string,
	reasoningEffort *string,
	serviceTier *string,
	startTime time.Time,
	deepSeekCompact bool,
) (*OpenAIForwardResult, error) {
	requestID := resp.Header.Get("x-request-id")
	ccResp, usage, err := s.readCCUpstreamJSONResponse(c, resp, account, upstreamModel, writeOpenAIResponsesFallbackError)
	if err != nil {
		return nil, err
	}
	if requestID == "" {
		requestID = ccResp.ID
	}

	var compactResp *apicompat.ResponsesResponse
	if deepSeekCompact {
		converted := apicompat.ChatCompletionsResponseToResponsesWithOptions(ccResp, originalModel, nil, false, nil, apicompat.ChatCompletionsResponsesBridgeOptions{})
		summary := compactSummaryTextFromResponses(converted.Output)
		if summary == "" && len(ccResp.Choices) > 0 {
			summary = strings.TrimSpace(chatMessagePlainText(ccResp.Choices[0].Message.Content))
		}
		if summary == "" {
			writeOpenAIResponsesFallbackError(c, http.StatusBadGateway, "upstream_error", "compact response carries no summary text")
			return nil, fmt.Errorf("build deepseek compact response: summary is empty")
		}
		compactResp = buildDeepSeekCompactResponse(converted, summary)
		compactResp.Model = originalModel
	} else {
		compactResp, err = buildCompatCompactResponse(ccResp, originalModel)
		if err != nil {
			writeOpenAIResponsesFallbackError(c, http.StatusBadGateway, "upstream_error", err.Error())
			return nil, fmt.Errorf("build compact response: %w", err)
		}
	}
	encoded, err := jsonx.Marshal(compactResp)
	if err != nil {
		return nil, fmt.Errorf("encode compact response: %w", err)
	}

	if s.responseHeaderFilter != nil {
		responseheaders.WriteFilteredHeaders(c.Writer.Header(), resp.Header, s.responseHeaderFilter)
	}
	if clientWantsStream {
		payload, ok := buildOpenAICompactSSEPayload(encoded)
		if !ok {
			writeOpenAIResponsesFallbackError(c, http.StatusBadGateway, "upstream_error", "Failed to build compact stream payload")
			return nil, fmt.Errorf("build compact SSE payload")
		}
		header := c.Writer.Header()
		header.Set("Content-Type", "text/event-stream")
		header.Set("Cache-Control", "no-cache")
		header.Set("Connection", "keep-alive")
		header.Set("X-Accel-Buffering", "no")
		c.Writer.WriteHeader(http.StatusOK)
		_, _ = c.Writer.Write(payload)
		c.Writer.Flush()
	} else {
		c.Data(http.StatusOK, "application/json", encoded)
	}

	return &OpenAIForwardResult{
		RequestID:       requestID,
		UpstreamHeaders: resp.Header,
		Usage:           usage,
		Model:           originalModel,
		BillingModel:    billingModel,
		UpstreamModel:   upstreamModel,
		ReasoningEffort: reasoningEffort,
		ServiceTier:     serviceTier,
		Stream:          clientWantsStream,
		Duration:        time.Since(startTime),
	}, nil
}

func (s *OpenAIGatewayService) bufferChatCompletionsAsResponses(
	c *gin.Context,
	resp *http.Response,
	account *Account,
	originalModel string,
	customTools map[string]bool,
	toolSearch bool,
	namespaceTools map[string]apicompat.NamespacedToolName,
	billingModel string,
	upstreamModel string,
	reasoningEffort *string,
	serviceTier *string,
	startTime time.Time,
	normalizeLiteralThinking bool,
) (*OpenAIForwardResult, error) {
	requestID := resp.Header.Get("x-request-id")
	ccResp, usage, err := s.readCCUpstreamJSONResponse(c, resp, account, upstreamModel, writeOpenAIResponsesFallbackError)
	if err != nil {
		return nil, err
	}
	responsesResp := apicompat.ChatCompletionsResponseToResponsesWithOptions(ccResp, originalModel, customTools, toolSearch, namespaceTools, apicompat.ChatCompletionsResponsesBridgeOptions{NormalizeLiteralThinking: normalizeLiteralThinking})

	if s.responseHeaderFilter != nil {
		responseheaders.WriteFilteredHeaders(c.Writer.Header(), resp.Header, s.responseHeaderFilter)
	}
	c.JSON(http.StatusOK, responsesResp)

	return &OpenAIForwardResult{
		RequestID:       requestID,
		UpstreamHeaders: resp.Header,
		Usage:           usage,
		Model:           originalModel,
		BillingModel:    billingModel,
		UpstreamModel:   upstreamModel,
		ReasoningEffort: reasoningEffort,
		ServiceTier:     serviceTier,
		Stream:          false,
		Duration:        time.Since(startTime),
	}, nil
}

func (s *OpenAIGatewayService) streamChatCompletionsAsResponses(
	c *gin.Context,
	resp *http.Response,
	account *Account,
	originalModel string,
	customTools map[string]bool,
	toolSearch bool,
	namespaceTools map[string]apicompat.NamespacedToolName,
	billingModel string,
	upstreamModel string,
	reasoningEffort *string,
	serviceTier *string,
	startTime time.Time,
	normalizeLiteralThinking bool,
) (*OpenAIForwardResult, error) {
	requestID := resp.Header.Get("x-request-id")
	writeStreamHeaders := s.newStreamHeaderWriter(c, resp.Header)

	state := apicompat.NewChatCompletionsToResponsesStreamStateWithOptions(originalModel, apicompat.ChatCompletionsResponsesBridgeOptions{NormalizeLiteralThinking: normalizeLiteralThinking})
	state.CustomTools = customTools
	state.ToolSearchDeclared = toolSearch
	state.NamespaceTools = namespaceTools
	clientDisconnected := false

	writeEvents := func(events []apicompat.ResponsesStreamEvent) {
		if clientDisconnected || len(events) == 0 {
			return
		}
		writeStreamHeaders()
		for _, event := range events {
			sse, err := apicompat.ResponsesEventToSSE(event)
			if err != nil {
				logger.L().Warn("openai responses chat fallback: failed to marshal stream event",
					zap.Error(err),
					zap.String("request_id", requestID),
				)
				continue
			}
			if _, err := fmt.Fprint(c.Writer, sse); err != nil {
				clientDisconnected = true
				logger.L().Debug("openai responses chat fallback: client disconnected, continuing to drain upstream for billing",
					zap.Error(err),
					zap.String("request_id", requestID),
				)
				return
			}
		}
		c.Writer.Flush()
	}

	scan := s.scanCCStream(account, upstreamModel, resp, "openai responses chat fallback", requestID, startTime, func(chunk *apicompat.ChatCompletionsChunk) {
		writeEvents(apicompat.ChatCompletionsChunkToResponsesEvents(chunk, state))
	})

	c.Set(upstreamResponseModelObserverContextKey, &scan.observation)
	if scan.PolicyPayload != nil {
		markOpenAICyberPolicyEvent(c, scan.PolicyPayload, http.StatusOK, &scan.Usage)
		policyErr, _ := writeOpenAIUpstreamPolicyErrorForEndpoint(c, http.StatusOK, scan.PolicyPayload)
		return &OpenAIForwardResult{
			RequestID: requestID, UpstreamHeaders: resp.Header, Usage: scan.Usage, Model: originalModel,
			BillingModel: billingModel, UpstreamModel: upstreamModel, Stream: true,
			Duration: time.Since(startTime), FirstTokenMs: scan.FirstTokenMs,
		}, policyErr
	}

	if scan.Err != nil {
		return &OpenAIForwardResult{
			RequestID:       requestID,
			UpstreamHeaders: resp.Header,
			Usage:           scan.Usage,
			Model:           originalModel,
			BillingModel:    billingModel,
			UpstreamModel:   upstreamModel,
			ReasoningEffort: reasoningEffort,
			ServiceTier:     serviceTier,
			Stream:          true,
			Duration:        time.Since(startTime),
			FirstTokenMs:    scan.FirstTokenMs,
		}, fmt.Errorf("stream usage incomplete: %w", scan.Err)
	}
	if err := state.ValidateToolCallArguments(); err != nil {
		return &OpenAIForwardResult{
			RequestID:       requestID,
			UpstreamHeaders: resp.Header,
			Usage:           scan.Usage,
			Model:           originalModel,
			BillingModel:    billingModel,
			UpstreamModel:   upstreamModel,
			ReasoningEffort: reasoningEffort,
			ServiceTier:     serviceTier,
			Stream:          true,
			Duration:        time.Since(startTime),
			FirstTokenMs:    scan.FirstTokenMs,
		}, fmt.Errorf("invalid tool call arguments from upstream: %w", err)
	}

	writeEvents(apicompat.FinalizeChatCompletionsResponsesStream(state))
	if !clientDisconnected {
		writeStreamHeaders()
		if _, err := fmt.Fprint(c.Writer, "data: [DONE]\n\n"); err != nil {
			clientDisconnected = true
		}
		if !clientDisconnected {
			c.Writer.Flush()
		}
	}
	if !scan.SawDone {
		logCCStreamMissingDoneSentinel("openai responses chat fallback", requestID)
	}

	return &OpenAIForwardResult{
		RequestID:       requestID,
		UpstreamHeaders: resp.Header,
		Usage:           scan.Usage,
		Model:           originalModel,
		BillingModel:    billingModel,
		UpstreamModel:   upstreamModel,
		ReasoningEffort: reasoningEffort,
		ServiceTier:     serviceTier,
		Stream:          true,
		Duration:        time.Since(startTime),
		FirstTokenMs:    scan.FirstTokenMs,
	}, nil
}

func chatChunkStartsResponsesOutput(chunk *apicompat.ChatCompletionsChunk) bool {
	if chunk == nil {
		return false
	}
	for _, choice := range chunk.Choices {
		if choice.Delta.Content != nil || choice.Delta.ReasoningContent != nil || len(choice.Delta.ToolCalls) > 0 {
			return true
		}
	}
	return false
}
