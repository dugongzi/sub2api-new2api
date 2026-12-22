package service

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/logger"
	"github.com/gin-gonic/gin"
)

type preparedResponsesHTTP struct {
	body, canonicalImageIntentBody, lineageEntryBody                     []byte
	reqModel, originalModel, upstreamModel, billingModel, requestedModel string
	imageBillingModel, imageSizeTier, imageInputSize                     string
	lineageSessionHash, token, promptCacheKey                            string
	distillation, reqStream, isCodexCLI                                  bool
	startTime                                                            time.Time
	requestView                                                          openAIRequestView
	fingerprintIDs                                                       *codexFingerprintIDs
	lineageGroupID                                                       int64
	reqBody                                                              map[string]any
}

func (s *OpenAIGatewayService) forwardPreparedResponsesHTTP(ctx context.Context, c *gin.Context, account *Account, in preparedResponsesHTTP) (*OpenAIForwardResult, error) {
	body, canonicalImageIntentBody, lineageEntryBody := in.body, in.canonicalImageIntentBody, in.lineageEntryBody
	reqModel, originalModel, upstreamModel, billingModel, requestedModel := in.reqModel, in.originalModel, in.upstreamModel, in.billingModel, in.requestedModel
	imageBillingModel, imageSizeTier, imageInputSize := in.imageBillingModel, in.imageSizeTier, in.imageInputSize
	lineageSessionHash, token, promptCacheKey := in.lineageSessionHash, in.token, in.promptCacheKey
	distillation, reqStream, isCodexCLI := in.distillation, in.reqStream, in.isCodexCLI
	startTime := in.startTime
	requestView := in.requestView
	fingerprintIDs := in.fingerprintIDs
	lineageGroupID := in.lineageGroupID
	reqBody := in.reqBody
	reasoningEffort := extractOpenAIReasoningEffortFromView(requestView, upstreamModel, billingModel, originalModel)
	// 国产模型默认 effort 补充：此处 reqModel 已被 mapping 重写为 billingModel。
	reasoningEffort = ApplyThinkingEnabledFallback(reasoningEffort, body, reqModel)
	reasoningEffortValue := ""
	if reasoningEffort != nil {
		reasoningEffortValue = *reasoningEffort
	}
	firstOutputTimeout := time.Duration(0)
	if reqStream && account.Platform == PlatformOpenAI {
		firstOutputTimeout = s.openAIFirstOutputTimeoutWithContext(ctx, reasoningEffortValue)
	}

	connectionResetRetryUsed := false
	httpInvalidEncryptedContentRetryTried := false
	agentTaskRecoveryTried := false
	openAIAuthRecoveryTried := false
	tlsRecovery := openAITLSHandshakeRecovery{}
	rejectedFieldRetryState := newOpenAIResponsesRejectedFieldRetryState(body)
	// W openai_gateway_forward.go:1059：compact 模型 fallback 同账号仅重试一次。
	compactModelFallbackRetried := false
	for {
		// Build upstream request
		upstreamCtx, releaseUpstreamCtx := detachOpenAIUpstreamContext(ctx, account)
		var headerGuard *openAIFirstOutputHeaderGuard
		if firstOutputTimeout > 0 {
			upstreamCtx, headerGuard = newOpenAIFirstOutputHeaderGuard(
				upstreamCtx, releaseUpstreamCtx, startTime.Add(firstOutputTimeout),
			)
		}
		syncOpenAIResponsesInstructionsEchoRaw(c, requestView.HasInstructions, requestView.InstructionsRaw)
		upstreamReq, err := s.buildUpstreamRequestWithFingerprint(upstreamCtx, c, account, body, token, reqStream, promptCacheKey, isCodexCLI, fingerprintIDs)
		if headerGuard == nil {
			releaseUpstreamCtx()
		}
		if err != nil {
			if headerGuard != nil {
				headerGuard.close()
			}
			return nil, err
		}

		// Get proxy URL
		proxyURL := ""
		if account.ProxyID != nil && account.Proxy != nil {
			proxyURL = account.Proxy.URL()
		}

		// Send request
		attemptOutputSizeBefore := OpenAICompactKeepaliveAdjustedWrittenSize(c)
		upstreamReq = tlsRecovery.trace(upstreamReq)
		upstreamStart := time.Now()
		resp, err := s.doOpenAIResponsesWithCompressionRecovery(ctx, c, upstreamReq, proxyURL, account, reqStream, canonicalImageIntentBody, nil)
		if IsOpenAIDispatchStopped(err) {
			if headerGuard != nil {
				headerGuard.close()
			}
			if resp != nil && resp.Body != nil {
				_ = resp.Body.Close()
			}
			return nil, err
		}
		SetOpsLatencyMs(c, OpsUpstreamLatencyMsKey, time.Since(upstreamStart).Milliseconds())
		if headerGuard != nil && headerGuard.stopHeaderWait() {
			if resp != nil && resp.Body != nil {
				_ = resp.Body.Close()
			}
			headerGuard.close()
			return nil, s.newOpenAIFirstOutputTimeoutError(
				ctx, c, account, opsUpstreamProxyID(account), opsUpstreamProxyName(account),
				startTime, originalModel, reasoningEffortValue,
				firstOutputTimeout, "response_headers", nil,
			)
		}
		if err != nil {
			if resp != nil && resp.Body != nil {
				_ = resp.Body.Close()
			}
			if headerGuard != nil {
				headerGuard.close()
			}
			if retry, retryErr := tlsRecovery.retry(ctx, c, account, err); retryErr != nil {
				return nil, retryErr
			} else if retry {
				continue
			}
			if !connectionResetRetryUsed && !openAIUpstreamRequestMayHaveReachedUpstreamViaPlugin(err) && openAIUpstreamResetRetryAllowed(c, upstreamReq, ctx, attemptOutputSizeBefore, isOpenAIUpstreamConnectionResetError(err)) && openAIPassthroughRequestReplaySafe(c, reqModel, body, canonicalImageIntentBody, false) {
				connectionResetRetryUsed = true
				continue
			}
			// Transport-level failure (proxy/DNS/TCP/TLS — no HTTP response). Convert to
			// a failover so the handler switches to a healthy account, and temporarily
			// unschedule the account on durable faults (e.g. rejected proxy credentials).
			return nil, s.handleOpenAIUpstreamTransportError(ctx, c, account, err, false)
		}
		if headerGuard != nil {
			resp.Body = &openAIRequestContextReadCloser{ReadCloser: resp.Body, cleanup: headerGuard.close}
		}

		// Handle error response
		if resp.StatusCode >= 400 {
			respBody := s.readUpstreamErrorBody(resp)
			_ = resp.Body.Close()
			resp.Body = io.NopCloser(bytes.NewReader(respBody))

			if failure := openAIWorkspaceIPFailure(account, resp.StatusCode, resp.Header, respBody); failure != nil {
				return nil, failure
			}
			if resp.StatusCode >= 500 && openAIHTTPToolResultRetry(c, account, respBody) {
				return nil, s.toolResultFailover(ctx, c, account, resp.Header, respBody, upstreamModel)
			}
			upstreamMsg := strings.TrimSpace(extractUpstreamErrorMessage(respBody))
			upstreamMsg = sanitizeUpstreamErrorMessage(upstreamMsg)
			upstreamCode := extractUpstreamErrorCode(respBody)
			if !openAIAuthRecoveryTried && s.openAITokenProvider != nil &&
				shouldRefreshOpenAIOAuth401(account, resp.StatusCode, respBody) {
				openAIAuthRecoveryTried = true
				if refreshedToken, refreshErr := s.tryRefreshOpenAIRequestToken(ctx, c, account, "http"); refreshErr != nil {
					return nil, refreshErr
				} else if refreshedToken != "" {
					_ = resp.Body.Close()
					token = refreshedToken
					reqBody = nil
					continue
				}
			}
			if distillation {
				return s.handleErrorResponse(ctx, resp, c, account, body, billingModel)
			}
			if !agentTaskRecoveryTried && s.isAgentIdentityAccount(ctx, account) && isAgentIdentityTaskInvalidHTTPResponse(resp.StatusCode, respBody) {
				agentTaskRecoveryTried = true
				expectedTaskID := account.GetCredential("task_id")
				if err := s.recoverAgentIdentityTask(ctx, account, expectedTaskID); err != nil {
					return nil, fmt.Errorf("agent identity task recovery failed: %w", err)
				}
				continue
			}
			respBody = s.redactAgentIdentitySensitiveBody(ctx, account, respBody)
			resp.Body = io.NopCloser(bytes.NewReader(respBody))
			invalidEncryptedContentError := upstreamCode == "invalid_encrypted_content" ||
				(upstreamCode == "thinking_signature_invalid" &&
					strings.Contains(upstreamMsg, "The encrypted content") &&
					strings.Contains(upstreamMsg, "could not be verified") &&
					strings.Contains(upstreamMsg, "could not be decrypted or parsed"))
			if resp.StatusCode == http.StatusBadRequest && invalidEncryptedContentError {
				s.markCodexContinuationExternalOnInvalidEncryptedContent(ctx, c)
			}
			if !codexContinuationRecoveryForbidden(c) && !httpInvalidEncryptedContentRetryTried && resp.StatusCode == http.StatusBadRequest && invalidEncryptedContentError {
				decoded := reqBody
				var decodeErr error
				if decoded == nil {
					decoded, decodeErr = requestView.Decode(c)
				}
				if decodeErr != nil {
					return nil, decodeErr
				}
				// W openai_gateway_forward.go:1149。
				invalidDigests := collectOpenAIEncryptedContentDigestsRaw(lineageEntryBody)
				if trimOpenAIEncryptedReasoningItems(decoded) {
					body, err = marshalOpenAIUpstreamJSON(decoded)
					if err != nil {
						return nil, fmt.Errorf("serialize invalid_encrypted_content retry body: %w", err)
					}
					requestView = newOpenAIRequestView(body)
					// W openai_gateway_forward.go:1155-1160。
					if len(invalidDigests) > 0 {
						if lineageSessionHash == "" {
							lineageSessionHash = s.GenerateSessionHash(c, lineageEntryBody)
						}
						s.markOpenAIWSInvalidEncryptedContentLineage(lineageGroupID, lineageSessionHash, invalidDigests)
					}
					httpInvalidEncryptedContentRetryTried = true
					rejectedFieldRetryState.remember(body)
					logger.LegacyPrintf("service.openai_gateway", "[OpenAI] Retrying non-WSv2 request once after invalid_encrypted_content (account: %s)", account.Name)
					continue
				}
				logger.LegacyPrintf("service.openai_gateway", "[OpenAI] Skip non-WSv2 invalid_encrypted_content retry because encrypted reasoning items are missing (account: %s)", account.Name)
			}
			if retryBody, reason, changed, retryErr := normalizeOpenAIResponsesRejectedFieldRetryBody(resp.StatusCode, body, respBody); retryErr != nil {
				return nil, fmt.Errorf("normalize rejected Responses field retry body: %w", retryErr)
			} else if changed && rejectedFieldRetryState.Allow(retryBody) {
				body = retryBody
				requestView = newOpenAIRequestView(body)
				reqBody = nil
				logger.LegacyPrintf("service.openai_gateway", "[OpenAI] Retrying non-WSv2 request after %s (account: %s)", reason, account.Name)
				continue
			}
			// 逐字移植自 W openai_gateway_forward.go:1177-1194：显式 compact 请求遇到模型不可用 / 上下文窗口错误时，
			// 在写出任何下游响应前以 fallback 模型同账号重试一次。
			if retryBody, fallbackModel, retry := s.prepareOpenAICompactFallbackRetry(
				c, account, requestedModel, body, resp.StatusCode, upstreamMsg, respBody, compactModelFallbackRetried,
			); retry {
				s.appendOpenAICompactFallbackRetryOps(c, account, resp, respBody, upstreamMsg, false)
				fromModel := requestView.Model
				body = retryBody
				requestView = newOpenAIRequestView(body)
				reqBody = nil
				upstreamModel = fallbackModel
				compactModelFallbackRetried = true
				SetOpsUpstreamModel(c, fallbackModel)
				logger.LegacyPrintf(
					"service.openai_gateway",
					"[OpenAI] Retrying explicit compact request once with fallback model (account: %s, from: %s, to: %s, upstream_code: %s)",
					account.Name, fromModel, fallbackModel, upstreamCode,
				)
				continue
			}
			if s.shouldFailoverOpenAIUpstreamResponse(resp.StatusCode, upstreamMsg, respBody) {
				upstreamDetail := ""
				if s.cfg != nil && s.cfg.Gateway.LogUpstreamErrorBody {
					maxBytes := s.cfg.Gateway.LogUpstreamErrorBodyMaxBytes
					if maxBytes <= 0 {
						maxBytes = 2048
					}
					upstreamDetail = truncateString(string(respBody), maxBytes)
				}
				appendOpsUpstreamError(c, OpsUpstreamErrorEvent{
					// 移植自 W openai_gateway_forward.go:1209-1210：ops 事件携带账号的代理归属（compact fallback 测试依赖）。
					ProxyID:            opsUpstreamProxyID(account),
					ProxyName:          opsUpstreamProxyName(account),
					Platform:           account.Platform,
					AccountID:          account.ID,
					AccountName:        account.Name,
					UpstreamStatusCode: resp.StatusCode,
					UpstreamRequestID:  resp.Header.Get("x-request-id"),
					Kind:               "failover",
					Message:            upstreamMsg,
					Detail:             upstreamDetail,
				})

				shouldDisable := s.handleFailoverSideEffects(ctx, resp, account, respBody, upstreamModel)
				return nil, newOpenAIUpstreamFailoverErrorForAccount(account,
					resp.StatusCode,
					resp.Header,
					respBody,
					upstreamMsg,
					!shouldDisable && account.IsPoolMode() && (account.IsPoolModeRetryableStatus(resp.StatusCode) || isOpenAITransientProcessingError(resp.StatusCode, upstreamMsg, respBody)),
				)
			}
			return s.handleErrorResponse(ctx, resp, c, account, body, billingModel)
		}
		defer func() { _ = resp.Body.Close() }()

		serviceTier := normalizeOpenAIServiceTier(requestView.ServiceTier)
		// 上游接受后只保留计费需要的标量，避免响应处理期间继续保活完整 input/tools map。
		reqBody = nil

		// Handle normal response
		var usage *OpenAIUsage
		var firstTokenMs *int
		responseID := ""
		imageCount := 0
		searchCount := 0
		var imageOutputSizes []string
		var responseErr error
		if reqStream {
			// client tool 映射存在时，先在字节流层还原 custom / tool_search 事件，
			// 后续解析、TTFT 与写出都基于还原后的帧。
			if mapping, ok := openAIResponsesClientToolMapping(c); ok && isEventStreamResponse(resp.Header) {
				maxLineSize := defaultMaxLineSize
				if s.cfg != nil && s.cfg.Gateway.MaxLineSize > 0 {
					maxLineSize = s.cfg.Gateway.MaxLineSize
				}
				resp.Body = newGrokResponsesClientToolStreamBody(resp.Body, mapping, maxLineSize, s.cfg)
			}
			// Keep the replay decision with this request so a body-read timeout
			// from the experimental client cannot be mistaken for a downstream
			// disconnect or replay an unsafe tool request.
			replayModel, replayBody, replayCanonical := reqModel, body, canonicalImageIntentBody
			setOpenAIStreamReplaySafeLazy(c, func() bool {
				return openAIPassthroughRequestReplaySafe(c, replayModel, replayBody, replayCanonical, false)
			})
			streamResult, streamErr := s.handleStreamingResponseWithReasoning(ctx, resp, c, account, startTime, originalModel, upstreamModel, reasoningEffortValue)
			var resetErr *UpstreamFailoverError
			if !connectionResetRetryUsed && errors.As(streamErr, &resetErr) && openAIStreamReplaySafe(c) && openAIUpstreamResetRetryAllowed(c, upstreamReq, ctx, attemptOutputSizeBefore, resetErr.ConnectionResetBeforeOutput) {
				connectionResetRetryUsed = true
				_ = resp.Body.Close()
				continue
			}
			responseErr = streamErr
			if streamResult != nil {
				usage = streamResult.usage
				firstTokenMs = streamResult.firstTokenMs
				responseID = strings.TrimSpace(streamResult.responseID)
				imageCount = streamResult.imageCount
				imageOutputSizes = streamResult.imageOutputSizes
				searchCount = streamResult.searchCount
			}
		} else {
			nonStreamResult, nonStreamErr := s.handleNonStreamingResponse(ctx, resp, c, account, originalModel, upstreamModel)
			responseErr = nonStreamErr
			if nonStreamResult != nil {
				usage = nonStreamResult.usage
				responseID = strings.TrimSpace(nonStreamResult.responseID)
				imageCount = nonStreamResult.imageCount
				imageOutputSizes = nonStreamResult.imageOutputSizes
				searchCount = nonStreamResult.searchCount
			}
		}
		if responseErr != nil {
			// 移植自 W openai_gateway_forward.go:1252-1312：流式/非流式处理器在客户端输出前识别到 compact 模型失败时
			// 返回 openAICompactFallbackSignal；这里同账号单次 fallback 重试，否则按标准错误路径收口。
			// 偏差：L 把流式与非流式错误合并到 responseErr，故两条分支在同一处判断 reqStream。
			if signal, ok := asOpenAICompactFallbackSignal(responseErr); ok {
				if retryBody, fallbackModel, retry := s.prepareOpenAICompactFallbackRetry(
					c, account, requestedModel, body, http.StatusBadRequest, signal.message, signal.payload, compactModelFallbackRetried,
				); retry {
					s.appendOpenAICompactFallbackRetryOps(c, account, resp, signal.payload, signal.message, false)
					_ = resp.Body.Close()
					body = retryBody
					requestView = newOpenAIRequestView(body)
					upstreamModel = fallbackModel
					compactModelFallbackRetried = true
					SetOpsUpstreamModel(c, fallbackModel)
					continue
				}
				if reqStream {
					if resp.Body != nil {
						_ = resp.Body.Close()
					}
					compactResp, compactBody := openAICompactFallbackErrorResponse(resp, signal)
					if s.shouldFailoverOpenAIUpstreamResponse(compactResp.StatusCode, signal.message, compactBody) {
						appendOpsUpstreamError(c, OpsUpstreamErrorEvent{
							ProxyID:            opsUpstreamProxyID(account),
							ProxyName:          opsUpstreamProxyName(account),
							Platform:           account.Platform,
							AccountID:          account.ID,
							AccountName:        account.Name,
							UpstreamStatusCode: compactResp.StatusCode,
							UpstreamRequestID:  compactResp.Header.Get("x-request-id"),
							Kind:               "failover",
							Message:            signal.message,
						})
						shouldDisable := s.handleFailoverSideEffects(ctx, compactResp, account, compactBody, upstreamModel)
						// 偏差：W 使用 s.newOpenAIAccountFailoverError(account, ...)；L 无该符号，沿用本函数既有的
						// newOpenAIUpstreamFailoverError（同参数去掉 account / shouldDisable）。
						return nil, newOpenAIUpstreamFailoverErrorForAccount(account,
							compactResp.StatusCode, compactResp.Header, compactBody, signal.message,
							!shouldDisable && account.IsPoolMode() && (account.IsPoolModeRetryableStatus(compactResp.StatusCode) || isOpenAITransientProcessingError(compactResp.StatusCode, signal.message, compactBody)),
						)
					}
					return s.handleErrorResponse(ctx, compactResp, c, account, body, billingModel)
				}
				// W openai_gateway_forward.go:1312：非流式未重试时直接返回原错误。
				return nil, responseErr
			}
			if retry, retryErr := s.retryOpenAIHTTP200Failure(ctx, c, account, body, canonicalImageIntentBody, usage, responseErr); retryErr != nil {
				return nil, retryErr
			} else if retry {
				_ = resp.Body.Close()
				continue
			}
			return nil, responseErr
		}
		s.completeOpenAIHTTPResponse(ctx, c, account, resp.Header, responseID)

		if usage == nil {
			usage = &OpenAIUsage{}
		}

		forwardResult := &OpenAIForwardResult{
			RequestID:                     resp.Header.Get("x-request-id"),
			UpstreamHeaders:               resp.Header,
			ResponseID:                    responseID,
			Usage:                         *usage,
			Model:                         originalModel,
			BillingModel:                  billingModel,
			UpstreamModel:                 upstreamModel,
			UpstreamResponseModel:         observedUpstreamResponseModel(c),
			UpstreamResponseModelConflict: observedUpstreamResponseModelConflict(c),
			ServiceTier:                   serviceTier,
			ReasoningEffort:               reasoningEffort,
			Stream:                        reqStream,
			OpenAIWSMode:                  false,
			Duration:                      time.Since(startTime),
			FirstTokenMs:                  firstTokenMs,
			OpenAITiming:                  observedOpenAITiming(c),
		}
		if imageCount > 0 {
			forwardResult.ImageCount = imageCount
			forwardResult.ImageSize = imageSizeTier
			forwardResult.ImageInputSize = imageInputSize
			forwardResult.ImageOutputSizes = imageOutputSizes
			forwardResult.BillingModel = imageBillingModel
		}
		// Grok-native web_search / x_search / tool_search tool invocations (per-1k pricing).
		// Token cost still applies separately when usage is present; search is additive only
		// when search_price_per_1k is configured (nil price → $0 from CalculateSearchCost).
		if searchCount > 0 && account != nil && account.IsGrok() {
			forwardResult.SearchCount = searchCount
		}
		return forwardResult, nil
	}
}
