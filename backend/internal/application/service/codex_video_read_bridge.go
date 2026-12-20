package service

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/openai"
	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/openaivideo"
	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/responseheaders"
	"github.com/gin-gonic/gin"
	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"
)

func (s *OpenAIGatewayService) forwardOpenAICodexVideoRead(
	ctx context.Context,
	c *gin.Context,
	account *Account,
	body []byte,
) (*OpenAIForwardResult, error) {
	beginAccountUpstreamResponseModelObservation(c, account)
	ClearActualOpenAIUpstreamEndpoint(c)
	SetActualOpenAIUpstreamEndpoint(c, "/v1/responses")

	clearGrokResponsesClientToolMapping(c)

	clearOpenAIResponsesNamespaceNames(c)

	rememberOpenAIResponsesClientInstructions(c, body)

	startTime := time.Now()
	apiKey := getAPIKeyFromContext(c)
	if account == nil ||
		!account.SupportsOpenAIEndpointCapability(OpenAIEndpointCapabilityCodexVideoRead) ||

		!s.IsCodexVideoReadBridgeEnabled(ctx, account, apiKey) {
		return nil, s.writeOpenAIVideoLocalError(c, http.StatusUnprocessableEntity, "invalid_request_error", openaivideo.ErrUnsupported.Error(), openaivideo.ErrUnsupported)
	}
	if s.httpUpstream == nil {
		return nil, s.writeOpenAIVideoLocalError(c, http.StatusBadGateway, "upstream_error", "Video upstream client is not configured", errors.New("httpUpstream is nil"))
	}

	if err := s.openAIAccountRuntimeBlockedFailover(account); err != nil {
		return nil, err
	}
	restrictionResult := s.detectCodexClientRestriction(c, account, body)
	logCodexCLIOnlyDetection(ctx, c, account, getAPIKeyIDFromContext(c), restrictionResult, body)
	if restrictionResult.Enabled && !restrictionResult.Matched {
		MarkOpsClientBusinessLimited(c, OpsClientBusinessLimitedReasonLocalPolicyDenied)
		return nil, s.writeOpenAIVideoLocalError(
			c,
			http.StatusForbidden,
			"forbidden_error",
			CodexClientRestrictionMessage(restrictionResult),
			errors.New("codex_cli_only restriction: only codex official clients are allowed"),
		)
	}

	forwardInputModel := strings.TrimSpace(gjson.GetBytes(body, "model").String())
	clientModel := resolveOpenAIVideoClientModel(ctx, forwardInputModel)
	billingModel := account.GetMappedModel(forwardInputModel)
	upstreamModel := normalizeOpenAIModelForUpstream(account, billingModel)
	if isCodexSparkModel(upstreamModel) {
		msg := fmt.Sprintf("model %s does not support video_read", upstreamModel)
		MarkOpsClientBusinessLimited(c, OpsClientBusinessLimitedReasonLocalPolicyDenied)
		return nil, s.writeOpenAIVideoLocalError(
			c,
			http.StatusBadRequest,
			"invalid_request_error",
			msg,
			openaivideo.NewTurnError(msg),
		)
	}

	token, _, err := s.GetAccessToken(ctx, account)
	if err != nil {
		return nil, err
	}
	token = strings.TrimSpace(token)
	accountID := strings.TrimSpace(account.GetChatGPTAccountID())
	if token == "" || accountID == "" {
		return nil, s.writeOpenAIVideoLocalError(c, http.StatusUnprocessableEntity, "invalid_request_error", openaivideo.ErrUnsupported.Error(), openaivideo.ErrUnsupported)
	}

	proxyURL := ""
	if account.ProxyID != nil && account.Proxy != nil {
		proxyURL = account.Proxy.URL()
	}

	isCodexCLI := false
	if c != nil {
		isCodexCLI = openai.IsCodexOfficialClientByHeaders(c.GetHeader("User-Agent"), c.GetHeader("originator"))
	}
	if s.cfg != nil && s.cfg.Gateway.ForceCodexCLI {
		isCodexCLI = true
	}

	idleTimeout := resolveOpenAIVideoStreamIdleTimeout(s.cfg)
	drainTimeout := resolveOpenAIVideoDrainTimeout(s.cfg)
	remote := openaivideo.Remote{
		Token:                  token,
		AccountID:              accountID,
		FedRAMP:                account.IsChatGPTAccountFedRAMP(),
		HeaderTimeout:          idleTimeout,
		IdleReadTimeout:        idleTimeout,
		DisableIdleReadTimeout: s.cfg != nil && idleTimeout == 0,
		Do: func(req *http.Request) (*http.Response, error) {
			return s.doOpenAIVideoDirectHTTP(req, proxyURL, account, false)
		},
	}

	var (
		lastRespHeader      http.Header
		lastRequestID       string
		lastResponseID      string
		lastServiceTier     *string
		lastReasoningEffort *string
		consumedUsage       OpenAIUsage
		turnUsages          []OpenAITurnUsage
		fastBlockedErr      *OpenAIFastBlockedError
		validationInputErr  error
	)

	resultModel := forwardInputModel
	if resultModel == "" {
		resultModel = clientModel
	}
	buildForwardResult := func(usage OpenAIUsage, responseID string, clientDisconnect bool) *OpenAIForwardResult {
		res := &OpenAIForwardResult{
			RequestID: lastRequestID,

			ResponseHeaders:               lastRespHeader,
			ResponseID:                    responseID,
			Usage:                         usage,
			TurnUsages:                    turnUsages,
			Model:                         resultModel,
			BillingModel:                  billingModel,
			UpstreamModel:                 upstreamModel,
			UpstreamResponseModel:         observedUpstreamResponseModel(c),
			UpstreamResponseModelConflict: observedUpstreamResponseModelConflict(c),

			ServiceTier:      lastServiceTier,
			ReasoningEffort:  lastReasoningEffort,
			Stream:           false,
			OpenAIWSMode:     false,
			Duration:         time.Since(startTime),
			ClientDisconnect: clientDisconnect,
		}
		stampOpenAIResponsesUpstreamEndpoint(c, res)
		return res
	}
	partialResultOrNil := func(clientDisconnect bool) *OpenAIForwardResult {
		if !openAIUsageHasBillableTokens(consumedUsage) {
			return nil
		}
		return buildForwardResult(consumedUsage, lastResponseID, clientDisconnect)
	}
	workingLease := openaivideo.WorkingLeaseFromContext(ctx)
	if workingLease != nil {
		defer func() {
			_ = workingLease.SetTransformBytes(0)
			_ = workingLease.SetInferResponseBytes(0)
			_ = workingLease.SetTurnPayloadBytes(0)
		}()
	}
	recordTurnUsage := func(tu OpenAIUsage, requestedTier *string, observedTier string) {
		if tu.ServiceTier == nil {
			tu.ServiceTier = normalizeOpenAIServiceTier(observedTier)
		}
		// Resolve using the same credential policy as single-turn requests.
		tu.ServiceTier = s.openAISettlementTier(account, &OpenAIForwardResult{Usage: tu, ServiceTier: requestedTier})
		accumulateOpenAIUsage(&consumedUsage, tu)
		turnUsages = append(turnUsages, OpenAITurnUsage{OpenAIUsage: tu, RequestedTier: requestedTier})
	}

	finalPayload, runErr := openaivideo.Run(ctx, body, remote, func(turnBody []byte, videoTurn *openaivideo.Turn) ([]byte, error) {
		if workingLease != nil {
			_ = workingLease.SetInferResponseBytes(0)
			// Reserve overlapping JSON decode + marshal scratch capacity before
			// prepareOpenAIVideoTurnPayload duplicates turnBody into a map and back.
			transformPeak := 2*int64(len(turnBody)) + 64<<10
			if err := workingLease.SetTransformBytes(transformPeak); err != nil {
				return nil, err
			}
			defer func() { _ = workingLease.SetTransformBytes(0) }()
		}
		preparedBody, promptCacheKey, serviceTier, reasoningEffort, prepErr := s.prepareOpenAIVideoTurnPayload(ctx, c, account, turnBody, forwardInputModel, billingModel, upstreamModel, isCodexCLI)
		if prepErr != nil {
			if errors.As(prepErr, &fastBlockedErr) {
				return nil, prepErr
			}
			if !videoTurn.Uploaded() {
				validationInputErr = prepErr
			}
			return nil, prepErr
		}
		if workingLease != nil {
			// Retain the exact preparedBody charge while the outbound HTTP request runs.
			if err := workingLease.SetTransformBytes(int64(len(preparedBody))*3 + (64 << 10)); err != nil {
				return nil, err
			}
		}
		if len(turnUsages) == 0 {
			lastServiceTier = serviceTier
			lastReasoningEffort = reasoningEffort
		}

		syncOpenAIResponsesInstructionsEcho(c, preparedBody)
		upstreamReq, buildErr := s.buildUpstreamRequestWithFingerprint(ctx, c, account, preparedBody, token, false, promptCacheKey, isCodexCLI, videoStagedCodexFingerprintIDs(c))
		if buildErr != nil {
			return nil, buildErr
		}
		// Internal video_read turns are stateless non-Lite Codex requests; never
		// forward inbound Lite or turn-state headers across synthesized rounds.
		upstreamReq.Header.Del(responsesLiteHeader)
		upstreamReq.Header.Del("X-Codex-Turn-State")

		// Verify final outbound URL and identity before uploading or sending frames:
		// path suffixes, header overrides, or URL rewrites must never redirect media
		// to another endpoint, account, or host.
		if upstreamReq.URL == nil ||
			upstreamReq.URL.String() != chatgptCodexURL ||
			!strings.EqualFold(upstreamReq.Host, "chatgpt.com") ||
			upstreamReq.Header.Get("Authorization") != "Bearer "+token ||
			upstreamReq.Header.Get("ChatGPT-Account-ID") != accountID ||
			(upstreamReq.Header.Get("X-OpenAI-FedRAMP") == "true") != remote.FedRAMP {
			return nil, openaivideo.ErrUnsupported
		}

		if prepareErr := videoTurn.Prepare(ctx, preparedBody); prepareErr != nil {
			return nil, prepareErr
		}
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		// Detach the already-prepared inference turn onto a bounded billing-drain
		// context so mid-turn client disconnects still collect that turn's usage,
		// while uploads/frame reads stay bound to ctx and subsequent rounds stop.
		drainCtx, drain := WithNonStreamDisconnectDrain(upstreamReq.Context(), drainTimeout)
		defer drain.Stop()
		turnReqCtx, cancelTurnReq := context.WithCancel(DetachNonStreamUpstreamContext(drainCtx))
		defer cancelTurnReq()
		upstreamReq = upstreamReq.WithContext(turnReqCtx)

		var turnHeaderTimedOut bool
		var turnHeaderMu sync.Mutex
		var turnHeaderTimer *time.Timer
		if idleTimeout > 0 {
			turnHeaderTimer = time.AfterFunc(idleTimeout, func() {
				turnHeaderMu.Lock()
				turnHeaderTimedOut = true
				turnHeaderMu.Unlock()
				cancelTurnReq()
			})
		}

		upstreamStart := time.Now()
		resp, doErr := s.doOpenAIVideoDirectHTTP(upstreamReq, proxyURL, account, true)
		if turnHeaderTimer != nil {
			turnHeaderTimer.Stop()
		}
		SetOpsLatencyMs(c, OpsUpstreamLatencyMsKey, time.Since(upstreamStart).Milliseconds())
		if doErr != nil {
			if resp != nil && resp.Body != nil {
				_ = resp.Body.Close()
			}
			turnHeaderMu.Lock()
			timedOut := turnHeaderTimedOut
			turnHeaderMu.Unlock()
			if timedOut && ctx.Err() == nil {
				return nil, openaivideo.ErrIdleTimeout
			}
			return nil, doErr
		}
		idleRespBody := openaivideo.NewIdleTimeoutReader(resp.Body, idleTimeout, cancelTurnReq)
		defer func() { _ = idleRespBody.Close() }()
		resp.Body = idleRespBody

		finalTurnModel := strings.TrimSpace(gjson.GetBytes(preparedBody, "model").String())
		if finalTurnModel == "" {
			finalTurnModel = upstreamModel
		}
		if resp.StatusCode >= http.StatusBadRequest {
			errBody := s.readUpstreamErrorBody(resp)
			errBody = s.redactAgentIdentitySensitiveBody(turnReqCtx, account, errBody)
			if hit, code, cyberMsg := detectOpenAICyberPolicy(errBody); hit {
				MarkOpsCyberPolicy(c, CyberPolicyMark{
					Code:           code,
					Message:        cyberMsg,
					Body:           truncateString(string(errBody), 4096),
					UpstreamStatus: resp.StatusCode,
					UpstreamInTok:  consumedUsage.InputTokens,
					UpstreamOutTok: consumedUsage.OutputTokens,
				})
				SetOpsUpstreamError(c, resp.StatusCode, cyberMsg, truncateString(string(errBody), 2048))
				lastRespHeader = resp.Header.Clone()
				lastRequestID = resp.Header.Get("x-request-id")
				if ctx.Err() == nil && c != nil && c.Writer != nil && !c.Writer.Written() {
					responseheaders.WriteFilteredHeaders(c.Writer.Header(), resp.Header, s.responseHeaderFilter)
					contentType := resp.Header.Get("Content-Type")
					if contentType == "" {
						contentType = "application/json"
					}
					MarkResponseCommitted(c)
					c.Writer.Header().Set("Content-Type", contentType)
					c.Data(resp.StatusCode, contentType, errBody)
				}
				return nil, openaivideo.NewPostUploadStatusError(resp.StatusCode)
			}
			upstreamMsg := sanitizeUpstreamErrorMessage(strings.TrimSpace(extractUpstreamErrorMessage(errBody)))
			SetOpsUpstreamError(c, resp.StatusCode, upstreamMsg, "")
			appendOpsUpstreamError(c, OpsUpstreamErrorEvent{

				Platform:           account.Platform,
				AccountID:          account.ID,
				AccountName:        account.Name,
				UpstreamStatusCode: resp.StatusCode,
				UpstreamRequestID:  resp.Header.Get("x-request-id"),
				Kind:               "error",
				Message:            upstreamMsg,
			})
			_ = s.handleFailoverSideEffects(turnReqCtx, resp, account, errBody, finalTurnModel)
			return nil, openaivideo.NewPostUploadStatusError(resp.StatusCode)
		}

		rawRespBody, readErr := readOpenAIVideoTurnResponseBody(
			resp.Body,
			isEventStreamResponse(resp.Header),
			resolveOpenAIVideoTurnResponseReadLimit(s.cfg),
			workingLease,
		)
		if readErr != nil {
			if partialUsage, observedTier, ok := s.extractPartialOpenAIVideoTurnUsage(c, rawRespBody, len(turnUsages) == 0); ok {
				lastServiceTier = serviceTier
				lastReasoningEffort = reasoningEffort
				recordTurnUsage(partialUsage, serviceTier, observedTier)
			}
			return nil, readErr
		}

		if account.IsOpenAIOAuth() && !account.IsShadow() {
			if snapshot := ParseCodexRateLimitHeaders(resp.Header); snapshot != nil {
				s.updateCodexUsageSnapshot(turnReqCtx, account.ID, snapshot)
			}
		}

		if workingLease != nil && len(rawRespBody) > 0 {
			// Reserve scratch capacity for extracted terminal JSON while rawRespBody remains live.
			if err := workingLease.SetInferResponseBytes(int64(cap(rawRespBody) + len(rawRespBody))); err != nil {
				if partialUsage, observedTier, ok := s.extractPartialOpenAIVideoTurnUsage(c, rawRespBody, len(turnUsages) == 0); ok {
					lastServiceTier = serviceTier
					lastReasoningEffort = reasoningEffort
					recordTurnUsage(partialUsage, serviceTier, observedTier)
				}
				return nil, err
			}
		}
		turnJSON, turnUsage, hasTurnUsage, observedTurnTier, parseErr := s.extractOpenAIVideoTurnResponseJSON(c, resp, account, rawRespBody, finalTurnModel, &consumedUsage, len(turnUsages) == 0)
		billableTurnUsage := hasTurnUsage && openAIUsageHasBillableTokens(turnUsage)
		if billableTurnUsage {
			lastServiceTier = serviceTier
			lastReasoningEffort = reasoningEffort
			recordTurnUsage(turnUsage, serviceTier, observedTurnTier)
		}
		if parseErr != nil {
			lastRespHeader = resp.Header.Clone()
			lastRequestID = resp.Header.Get("x-request-id")
			return nil, parseErr
		}
		if billableTurnUsage || openAIVideoTurnPayloadIsUsable(turnJSON) {
			lastServiceTier = serviceTier
			lastReasoningEffort = reasoningEffort
		}
		if workingLease != nil {
			// Retain the extracted turnJSON reservation across Run()'s parsing and synthesis.
			if err := workingLease.SetInferResponseBytes(int64(len(turnJSON))); err != nil {
				return nil, err
			}
		}
		lastRespHeader = resp.Header.Clone()
		lastRequestID = resp.Header.Get("x-request-id")
		if turnRespID := strings.TrimSpace(extractOpenAIResponseIDFromJSONBytes(turnJSON)); turnRespID != "" {
			lastResponseID = turnRespID
		}
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		return turnJSON, nil
	})

	if runErr != nil {
		if ctx.Err() != nil {
			return partialResultOrNil(true), ctx.Err()
		}
		if fastBlockedErr != nil {
			if !c.Writer.Written() {
				writeOpenAIFastPolicyBlockedResponse(c, fastBlockedErr)
			}
			MarkResponseCommitted(c)
			return partialResultOrNil(false), fastBlockedErr
		}
		if validationInputErr != nil {
			if IsReasoningEffortPolicyDenied(validationInputErr) {
				if !c.Writer.Written() {
					_ = s.writeOpenAIVideoLocalError(c, http.StatusBadRequest, "invalid_request_error", validationInputErr.Error(), validationInputErr)
				}
				MarkResponseCommitted(c)
				return partialResultOrNil(false), validationInputErr
			}
			return partialResultOrNil(false), s.writeOpenAIVideoLocalError(c, http.StatusBadRequest, "invalid_request_error", validationInputErr.Error(), openaivideo.NewTurnError(validationInputErr.Error()))
		}
		if statusErr, ok := errors.AsType[openaivideo.UpstreamStatusError](runErr); ok && statusErr.BeforeUpload() {
			respHeaders := statusErr.ResponseHeaders()
			respBody := statusErr.ResponseBody()
			upstreamMsg := sanitizeUpstreamErrorMessage(strings.TrimSpace(extractUpstreamErrorMessage(respBody)))
			SetOpsUpstreamError(c, statusErr.StatusCode(), upstreamMsg, "")
			synthResp := &http.Response{
				StatusCode: statusErr.StatusCode(),
				Header:     respHeaders,
				Body:       io.NopCloser(bytes.NewReader(respBody)),
			}
			appendOpsUpstreamError(c, OpsUpstreamErrorEvent{

				Platform:           account.Platform,
				AccountID:          account.ID,
				AccountName:        account.Name,
				UpstreamStatusCode: statusErr.StatusCode(),
				UpstreamRequestID:  respHeaders.Get("x-request-id"),
				Kind:               "failover",
				Message:            upstreamMsg,
			})
			_ = s.handleFailoverSideEffects(ctx, synthResp, account, respBody, upstreamModel)
			return nil, newOpenAIUpstreamFailoverError(
				statusErr.StatusCode(),
				respHeaders,
				respBody,
				upstreamMsg,
				false,
			)
		}
		return partialResultOrNil(false), s.writeOpenAIVideoPostUploadFailure(c, runErr)
	}

	if workingLease != nil {
		_ = workingLease.SetInferResponseBytes(0)
	}
	if clientModel != "" {
		fromModel := strings.TrimSpace(gjson.GetBytes(finalPayload, "model").String())
		if fromModel == "" {
			fromModel = firstNonEmpty(upstreamModel, forwardInputModel)
		}
		if fromModel != "" && fromModel != clientModel {
			finalPayload = s.replaceModelInResponseBody(finalPayload, fromModel, clientModel)
		}
	}
	finalPayload = restoreOpenAIResponsesInstructionsEchoInResponse(c, finalPayload)
	finalPayload = ensureOpenAIResponseObjectCreatedAt(finalPayload)
	if workingLease != nil {
		if err := workingLease.SetTurnPayloadBytes(int64(len(finalPayload))); err != nil {
			return partialResultOrNil(false), s.writeOpenAIVideoPostUploadFailure(c, err)
		}
	}

	usageValue, hasFinalUsage := extractOpenAIUsageFromJSONBytes(finalPayload)
	if !hasFinalUsage && openAIUsageHasBillableTokens(consumedUsage) {
		usageValue = consumedUsage
	}
	if c != nil && c.Writer != nil {
		if lastRespHeader != nil {
			responseheaders.WriteFilteredHeaders(c.Writer.Header(), lastRespHeader, s.responseHeaderFilter)
		}
		// Ensure Content-Type is explicitly application/json after copying filtered
		// upstream headers (which may carry text/event-stream from Codex SSE).
		c.Writer.Header().Set("Content-Type", "application/json")
		c.Data(http.StatusOK, "application/json", finalPayload)
	}

	return buildForwardResult(usageValue, strings.TrimSpace(extractOpenAIResponseIDFromJSONBytes(finalPayload)), false), nil
}

// Reuse the normal Codex preparation (including group tier, GPT-6.3 limits,
// identity and tool validation), but do not inject unrelated image tools.
func (s *OpenAIGatewayService) prepareOpenAIVideoTurnPayload(
	ctx context.Context,
	c *gin.Context,
	account *Account,
	turnBody []byte,
	originalModel string,
	billingModel string,
	upstreamModel string,
	isCodexCLI bool,
) ([]byte, string, *string, *string, error) {
	working := turnBody
	if upstreamModel != "" && strings.TrimSpace(gjson.GetBytes(working, "model").String()) != upstreamModel {
		patched, err := sjson.SetBytes(working, "model", upstreamModel)
		if err != nil {
			return nil, "", nil, nil, fmt.Errorf("set video turn model: %w", err)
		}
		working = patched
	}

	normalizedGPT63, err := s.normalizeGPT63ResponsesRequest(working, upstreamModel)
	if err != nil {
		return nil, "", nil, nil, err
	}
	working = normalizedGPT63

	var decoded map[string]any
	if err := decodeOpenAIJSONUseNumber(working, &decoded); err != nil {
		return nil, "", nil, nil, fmt.Errorf("decode video turn payload: %w", err)
	}

	if reasoning, ok := decoded["reasoning"].(map[string]any); ok {
		if effort, ok := reasoning["effort"].(string); ok {
			if normalized, changed := normalizeOpenAIReasoningEffortForUpstream(effort, upstreamModel); changed {
				reasoning["effort"] = normalized
			}
		}
	}

	textFormatType := strings.TrimSpace(gjson.GetBytes(working, "text.format.type").String())
	respFormatType := strings.TrimSpace(gjson.GetBytes(working, "response_format.type").String())
	if textFormatType == "json_schema" || respFormatType == "json_schema" {
		_ = normalizeVideoResponseFormatSchemas(decoded)
	}

	opts := codexOAuthTransformOptions{IsCodexCLI: isCodexCLI, PreserveToolCallIDs: true}
	codexResult, fpIDs, prepErr := s.prepareOpenAIForwardOAuthRequest(c, account, decoded, opts)
	if prepErr != nil {
		return nil, "", nil, nil, prepErr
	}
	if codexResult.Error != nil {
		return nil, "", nil, nil, codexResult.Error
	}
	ensureOpenAIVideoReasoningInclude(decoded)
	clientPromptCacheKey, _ := decoded["prompt_cache_key"].(string)
	stageCodexFingerprintIDs(c, fpIDs)

	finalModel := upstreamModel
	if codexResult.NormalizedModel != "" {
		finalModel = codexResult.NormalizedModel
	}
	if !SupportsVerbosity(finalModel) {
		if textMap, ok := decoded["text"].(map[string]any); ok {
			delete(textMap, "verbosity")
		}
	}
	delete(decoded, "previous_response_id")

	rawTier, _ := decoded["service_tier"].(string)
	rawTier = strings.TrimSpace(rawTier)
	if forcedTier := openAIGroupForcedServiceTier(ctx, account, finalModel); forcedTier != "" {
		rawTier = forcedTier
		decoded["service_tier"] = forcedTier
	}
	if rawTier != "" {
		if normTier := normalizedOpenAIServiceTierValue(rawTier); normTier != "" {
			action, errMsg := s.evaluateOpenAIFastPolicy(ctx, account, finalModel, normTier)
			switch action {
			case BetaPolicyActionBlock:
				msg := errMsg
				if msg == "" {
					msg = fmt.Sprintf("openai service_tier=%s is not allowed for model %s", normTier, finalModel)
				}
				return nil, "", nil, nil, &OpenAIFastBlockedError{Message: msg}
			case BetaPolicyActionFilter:
				delete(decoded, "service_tier")
			case OpenAIFastPolicyActionForcePriority:
				decoded["service_tier"] = OpenAIFastTierPriority
			default:
				decoded["service_tier"] = normTier
			}
		}
	} else if s.shouldForceOpenAIFastPriorityForMissingTier(ctx, account, finalModel) {
		decoded["service_tier"] = OpenAIFastTierPriority
	}

	if input, ok := decoded["input"].([]any); ok {
		_ = sanitizeOpenAIResponsesOrphanToolOutputs(decoded, input, false)
	}

	preparedBody, err := marshalOpenAIUpstreamJSON(decoded)
	if err != nil {
		return nil, "", nil, nil, fmt.Errorf("serialize video turn payload: %w", err)
	}
	if cappedBody, changed, policyErr := enforceOpenAIGPT63PersistentCeilingFromContext(ctx, account, finalModel, preparedBody); policyErr != nil {
		return nil, "", nil, nil, policyErr
	} else if changed {
		preparedBody = cappedBody
	}

	promptCacheKey := strings.TrimSpace(clientPromptCacheKey)
	if promptCacheKey == "" {
		if currentKey, ok := decoded["prompt_cache_key"].(string); ok && currentKey != "" {
			promptCacheKey = currentKey
		} else if codexResult.PromptCacheKey != "" {
			promptCacheKey = codexResult.PromptCacheKey
		}
	}

	view := newOpenAIRequestView(preparedBody)
	serviceTier := normalizeOpenAIServiceTier(view.ServiceTier)
	reasoningEffort := extractOpenAIReasoningEffortFromView(view, finalModel, billingModel, originalModel)
	return preparedBody, promptCacheKey, serviceTier, reasoningEffort, nil
}

func ensureOpenAIVideoReasoningInclude(reqBody map[string]any) {
	if reqBody == nil {
		return
	}
	const encrypted = "reasoning.encrypted_content"
	switch existing := reqBody["include"].(type) {
	case nil:
		reqBody["include"] = []any{encrypted}
	case []any:
		for _, v := range existing {
			if s, ok := v.(string); ok && s == encrypted {
				return
			}
		}
		reqBody["include"] = append(existing, encrypted)
	case []string:
		for _, s := range existing {
			if s == encrypted {
				return
			}
		}
		out := make([]any, 0, len(existing)+1)
		for _, s := range existing {
			out = append(out, s)
		}
		out = append(out, encrypted)
		reqBody["include"] = out
	}
}

func (s *OpenAIGatewayService) doOpenAIVideoDirectHTTP(req *http.Request, proxyURL string, account *Account, inference bool) (*http.Response, error) {
	ctx := WithHTTPUpstreamRedirectsDisabled(req.Context())
	ctx = WithHTTPUpstreamProfile(ctx, openAIHTTPUpstreamProfile(ctx, account, false))
	req = req.WithContext(ctx)
	var resp *http.Response
	var err error
	if inference {
		resp, err = s.doAccountHTTPUpstream(req, proxyURL, account)
	} else {
		// Blob uploads have their own signed URL. Never project OAuth headers
		// or device credentials onto that separate destination.
		if req.Method == http.MethodPut {
			ctx = WithHTTPUpstreamPublicUpload(WithHTTPUpstreamPublicDestination(ctx))
		}
		ctx = WithHTTPUpstreamTLSProfile(ctx, s.resolveTLSProfile(account))
		resp, err = doAccountHTTPUpstream(s.httpUpstream, req.WithContext(ctx), proxyURL, account)
	}
	if err != nil {
		return nil, err
	}
	if resp.StatusCode >= 300 && resp.StatusCode < 400 {
		_ = resp.Body.Close()
		return nil, fmt.Errorf("unexpected redirect status %d", resp.StatusCode)
	}
	return resp, nil
}

func videoStagedCodexFingerprintIDs(c *gin.Context) *codexFingerprintIDs {
	if c == nil {
		return nil
	}
	raw, _ := c.Get(codexFingerprintIDsContextKey)
	ids, _ := raw.(*codexFingerprintIDs)
	return ids
}
