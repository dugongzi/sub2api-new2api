package handler

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/DR-lin-eng/sub2api-no2api/internal/application/service"
	"github.com/DR-lin-eng/sub2api-no2api/internal/domain"
	"github.com/DR-lin-eng/sub2api-no2api/internal/platform/config"
	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/ctxkey"
	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/ip"
	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/logger"
	middleware2 "github.com/DR-lin-eng/sub2api-no2api/internal/transport/http/server/middleware"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// Messages handles Claude API compatible messages endpoint
// POST /v1/messages
func (h *GatewayHandler) Messages(c *gin.Context) {
	// 从context获取apiKey和user（ApiKeyAuth中间件已设置）
	apiKey, ok := middleware2.GetAPIKeyFromContext(c)
	if !ok {
		h.errorResponse(c, http.StatusUnauthorized, "authentication_error", "Invalid API key")
		return
	}

	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok {
		h.errorResponse(c, http.StatusInternalServerError, "api_error", "User context not found")
		return
	}
	reqLog := requestLogger(
		c,
		"handler.gateway.messages",
		zap.Int64("user_id", subject.UserID),
		zap.Int64("api_key_id", apiKey.ID),
		zap.Any("group_id", apiKey.GroupID),
	)
	defer h.maybeLogCompatibilityFallbackMetrics(reqLog)

	// 读取请求体
	body, err := readLenientJSONRequestBodyWithPrealloc(c.Request, h.cfg)
	if err != nil {
		if maxErr, ok := extractMaxBytesError(err); ok {
			h.errorResponse(c, http.StatusRequestEntityTooLarge, "invalid_request_error", buildBodyTooLargeMessage(maxErr.Limit))
			return
		}
		if handleRequestBodyReadError(c, reqLog, err) {
			return
		}
		status, message := requestBodyReadFailure(requestLogger(c, "handler.request_body"), c.Request, err)
		h.errorResponse(c, status, "invalid_request_error", message)
		return
	}

	if len(body) == 0 {
		h.errorResponse(c, http.StatusBadRequest, "invalid_request_error", "Request body is empty")
		return
	}

	setOpsRequestContext(c, "", false)

	bodyRef := service.NewRequestBodyRef(body)
	parsedReq, err := service.ParseGatewayRequest(bodyRef, domain.PlatformAnthropic)
	if err != nil {
		logRequestBodyParseFailure(reqLog, body, err)
		h.errorResponse(c, http.StatusBadRequest, "invalid_request_error", "Failed to parse request body")
		return
	}
	body = parsedReq.Body.Bytes()
	h.concurrencyHelper.SetPriorityAdmissionPendingBytes(c, int64(len(body)))
	reqModel := parsedReq.Model
	reqStream := parsedReq.Stream
	bindRequestedReasoningEffort(c, body, reqModel)
	ensureCompositeTargetPlatform(c, apiKey, reqModel)
	// 账号池没有单一目标平台，准入期判不出策略族：绑定分组策略，委派 OpenAI 网关链选中
	// openai 账号时由 ForwardAsAnthropic 应用（与 OpenAI handler Messages 同语义）。
	if service.GenericCompositePoolActive(c.Request.Context()) {
		bindOpenAIReasoningEffortPolicyForMessagesRequest(c, apiKey, body)
	}
	if policyBody, changed, err := applyAnthropicReasoningEffortPolicyForRequest(c, apiKey, body); err != nil {
		respondOpenAIReasoningEffortPolicyError(c, err, h.errorResponse)
		return
	} else if changed {
		if err := parsedReq.ReplaceBody(policyBody); err != nil {
			reqLog.Warn("gateway.reasoning_effort_policy_parse_failed", zap.Error(err))
			h.errorResponse(c, http.StatusBadRequest, "invalid_request_error", "Failed to apply reasoning effort policy")
			return
		}
		body = parsedReq.Body.Bytes()
		reqModel = parsedReq.Model
		reqStream = parsedReq.Stream
	}
	reqLog = reqLog.With(zap.String("model", reqModel), zap.Bool("stream", reqStream))

	// 解析渠道级模型映射
	channelMapping, _ := h.gatewayService.ResolveChannelMappingAndRestrict(c.Request.Context(), apiKey.GroupID, reqModel)

	// 设置 max_tokens=1 + haiku 探测请求标识到 context 中
	// 必须在 SetClaudeCodeClientContext 之前设置，因为 ClaudeCodeValidator 需要读取此标识进行绕过判断
	if isMaxTokensOneHaikuRequest(reqModel, parsedReq.MaxTokens) {
		ctx := service.WithIsMaxTokensOneHaikuRequest(c.Request.Context(), true, h.metadataBridgeEnabled())
		c.Request = c.Request.WithContext(ctx)
	}

	// 检查是否为 Claude Code 客户端，设置到 context 中（复用已解析请求，避免二次反序列化）。
	SetClaudeCodeClientContext(c, body, parsedReq)
	isClaudeCodeClient := service.IsClaudeCodeClient(c.Request.Context())

	// 版本检查：仅对 Claude Code 客户端，拒绝低于最低版本的请求
	if !h.checkClaudeCodeVersion(c) {
		return
	}

	// 在请求上下文中记录 thinking 状态，供 Antigravity 最终模型 key 推导/模型维度限流使用
	c.Request = c.Request.WithContext(service.WithThinkingEnabled(c.Request.Context(), parsedReq.ThinkingEnabled, h.metadataBridgeEnabled()))

	setOpsRequestContext(c, reqModel, reqStream)
	c.Request = c.Request.WithContext(h.gatewayService.WithImageScheduling(c.Request.Context(), reqModel))
	setOpsEndpointContext(c, "", int16(service.RequestTypeFromLegacy(reqStream, false)))
	pricingCtx, pricingAt := service.WithGatewayTokenRequestPricing(c.Request.Context())
	c.Request = c.Request.WithContext(pricingCtx)

	// 验证 model 必填
	if reqModel == "" {
		h.errorResponse(c, http.StatusBadRequest, "invalid_request_error", "model is required")
		return
	}
	if !compositeTargetPlatformResolved(c, apiKey, reqModel) {
		h.errorResponse(c, http.StatusBadRequest, "invalid_request_error", "Model is not supported by composite groups")
		return
	}
	if rejectSystemOneOnlyPlatform(c, apiKey, h.errorResponse) {
		return
	}

	if geminiImageGenerationRejected(c, apiKey, nil, reqModel, channelMapping.MappedModel) {
		h.errorResponse(c, http.StatusBadRequest, "invalid_request_error", service.ImageGenerationPermissionMessage())
		return
	}
	if decision := h.checkSecurityAudit(c, reqLog, apiKey, subject, service.ContentModerationProtocolAnthropicMessages, reqModel, body); decision != nil && !decision.AllowNextStage {
		h.anthropicSecurityAuditError(c, decision)
		return
	}

	// Track if we've started streaming (for error handling)
	streamStarted := false

	// 绑定错误透传服务，允许 service 层在非 failover 错误场景复用规则。
	if h.errorPassthroughService != nil {
		service.BindErrorPassthroughService(c, h.errorPassthroughService)
	}

	// 获取订阅信息（可能为nil）- 提前获取用于后续检查
	subscription, _ := middleware2.GetSubscriptionFromContext(c)

	// 1. 首先获取用户并发槽位
	userReleaseFunc, err := h.concurrencyHelper.AcquireUserSlotWithWait(c, subject.UserID, subject.Concurrency, reqStream, &streamStarted)
	if err != nil {
		if shouldLogConcurrencyAcquireError(err) {
			reqLog.Warn("gateway.user_slot_acquire_failed", zap.Error(err))
		}
		h.handleConcurrencyError(c, err, "user", streamStarted)
		return
	}
	// 在请求结束或 Context 取消时确保释放槽位，避免客户端断开造成泄漏
	userReleaseFunc = wrapReleaseOnDone(c.Request.Context(), userReleaseFunc)
	if userReleaseFunc != nil {
		defer userReleaseFunc()
	}

	// 2. 【新增】Wait后二次检查余额/订阅
	if err := h.billingCacheService.CheckBillingEligibility(c.Request.Context(), apiKey.User, apiKey, apiKey.Group, subscription, service.QuotaPlatform(c.Request.Context(), apiKey)); err != nil {
		reqLog.Info("gateway.billing_eligibility_check_failed", zap.Error(err))
		status, code, message, retryAfter := billingErrorDetails(err)
		if retryAfter > 0 {
			c.Header("Retry-After", strconv.Itoa(retryAfter))
		}
		h.handleStreamingAwareError(c, status, code, message, streamStarted)
		return
	}

	// 余额模式在途预留：防止并发请求在预检时看到同一份余额而集体透支。
	inflightRelease, err := reserveInflightBalance(c, h.billingCacheService, h.gatewayService, apiKey, subscription, tokenInflightEstimate(reqModel, body))
	if err != nil {
		reqLog.Info("gateway.inflight_reservation_rejected", zap.Error(err))
		status, code, message, retryAfter := billingErrorDetails(err)
		if retryAfter > 0 {
			c.Header("Retry-After", strconv.Itoa(retryAfter))
		}
		h.handleStreamingAwareError(c, status, code, message, streamStarted)
		return
	}
	defer inflightRelease()

	// 设置请求所属分组 ID（用于渠道级功能判断，如 WebSearch 模拟）
	parsedReq.GroupID = apiKey.GroupID

	// 计算粘性会话hash
	parsedReq.SessionContext = &service.SessionContext{
		ClientIP:  ip.GetClientIP(c),
		UserAgent: c.GetHeader("User-Agent"),
		APIKeyID:  apiKey.ID,
	}
	sessionHash := h.gatewayService.GenerateSessionHash(parsedReq)

	// [DEBUG-STICKY] 打印会话 hash 生成结果
	reqLog.Info("sticky.session_hash_generated",
		zap.String("session_hash", sessionHash),
		zap.String("metadata_user_id_raw", parsedReq.MetadataUserID),
	)

	// 获取平台：优先使用强制平台（/antigravity 路由），其次使用 composite 解析出的目标平台，否则使用分组平台
	platform := ""
	if forcePlatform, ok := middleware2.GetForcePlatformFromContext(c); ok {
		platform = forcePlatform
	} else if resolvedPlatform, ok := service.ResolvedTargetPlatformFromContext(c.Request.Context()); ok {
		platform = resolvedPlatform
	} else if apiKey.Group != nil {
		platform = apiKey.Group.Platform
	}
	sessionKey := sessionHash
	if platform == service.PlatformGemini && sessionHash != "" {
		sessionKey = "gemini:" + sessionHash
	}

	// 查询粘性会话绑定的账号 ID
	var sessionBoundAccountID int64
	if sessionKey != "" {
		sessionBoundAccountID, _ = h.gatewayService.GetCachedSessionAccountID(c.Request.Context(), apiKey.GroupID, sessionKey)
		// [DEBUG-STICKY] 打印粘性会话查询结果
		reqLog.Info("sticky.cache_lookup",
			zap.String("session_key", sessionKey),
			zap.Int64("bound_account_id", sessionBoundAccountID),
		)
		if sessionBoundAccountID > 0 {
			prefetchedGroupID := int64(0)
			if apiKey.GroupID != nil {
				prefetchedGroupID = *apiKey.GroupID
			}
			ctx := service.WithPrefetchedStickySession(c.Request.Context(), sessionBoundAccountID, prefetchedGroupID, h.metadataBridgeEnabled())
			c.Request = c.Request.WithContext(ctx)
		}
	} else {
		reqLog.Info("sticky.no_session_key", zap.String("session_hash", sessionHash))
	}
	// 判断是否真的绑定了粘性会话：有 sessionKey 且已经绑定到某个账号
	hasBoundSession := sessionKey != "" && sessionBoundAccountID > 0

	if platform == service.PlatformGemini {
		fs := NewFailoverState(h.maxAccountSwitchesGemini, hasBoundSession)

		// 单账号分组提前设置 SingleAccountRetry 标记，让 Service 层首次 503 就不设模型限流标记。
		// 避免单账号分组收到 503 (MODEL_CAPACITY_EXHAUSTED) 时设 29s 限流，导致后续请求连续快速失败。
		c.Request = c.Request.WithContext(h.gatewayService.WithSingleAntigravityAccountGroupProbe(c.Request.Context(), apiKey.GroupID))

		for {
			selection, err := h.gatewayService.SelectAccountWithLoadAwareness(c.Request.Context(), apiKey.GroupID, sessionKey, reqModel, fs.FailedAccountIDs, "", int64(0)) // Gemini 不使用会话限制
			if err != nil {
				if failoverClientGone(c) {
					reqLog.Info("gateway.account_select_aborted_client_disconnected", zap.Error(err))
					return
				}
				if errors.Is(err, service.ErrPriorityAdmissionUnavailable) {
					h.handleStreamingAwareError(c, http.StatusServiceUnavailable, "api_error", "Service temporarily unavailable, please retry later", streamStarted)
					return
				}
				if len(fs.FailedAccountIDs) == 0 {
					cls := classifyNoAccountErrorFromGin(c, h.gatewayService, apiKey, reqModel, reqModel, service.PlatformGemini)
					if !cls.ModelNotFound {
						markOpsRoutingCapacityLimitedIfNoAvailable(c, err)
					}
					reqLog.Warn("gateway.select_account_no_available",
						zap.String("model", reqModel),
						zap.Int64p("group_id", apiKey.GroupID),
						zap.String("platform", platform),
						zap.Bool("model_not_found", cls.ModelNotFound),
						zap.Error(err),
					)
					message := cls.Message
					if !cls.ModelNotFound {
						message = "No available accounts: " + err.Error()
					}
					h.handleStreamingAwareError(c, cls.Status, cls.ErrType, message, streamStarted)
					return
				}
				action := fs.HandleSelectionExhausted(c.Request.Context())
				switch action {
				case FailoverContinue:
					ctx := service.WithSingleAccountRetry(c.Request.Context(), true, h.metadataBridgeEnabled())
					c.Request = c.Request.WithContext(ctx)
					continue
				case FailoverCanceled:
					failoverClientGone(c)
					return
				default: // FailoverExhausted
					if fs.LastFailoverErr != nil {
						h.handleFailoverExhausted(c, fs.LastFailoverErr, service.PlatformGemini, streamStarted)
					} else {
						h.handleFailoverExhaustedSimple(c, 502, streamStarted)
					}
					return
				}
			}
			account := selection.Account
			if rejectSelectedAccountIfModerated(c, account.ID, selectionReleaseFunc(selection), h.anthropicSecurityAuditError) {
				return
			}
			setOpsSelectedAccount(c, account.ID, account.Platform)

			// 检查请求拦截（预热请求、SUGGESTION MODE等）
			if account.IsInterceptWarmupEnabled() {
				interceptType := detectInterceptType(body, reqModel, parsedReq.MaxTokens, isClaudeCodeClient)
				if interceptType != InterceptTypeNone {
					if selection.Acquired && selection.ReleaseFunc != nil {
						selection.ReleaseFunc()
					}
					if reqStream {
						sendMockInterceptStream(c, reqModel, interceptType)
					} else {
						sendMockInterceptResponse(c, reqModel, interceptType)
					}
					return
				}
			}

			// 3. 获取账号并发槽位
			accountReleaseFunc := selection.ReleaseFunc
			if !selection.Acquired {
				if selection.WaitPlan == nil {
					markOpsRoutingCapacityLimited(c)
					reqLog.Warn("gateway.select_account_no_slot_no_wait_plan",
						zap.Int64("account_id", account.ID),
						zap.String("model", reqModel),
						zap.String("platform", platform),
					)
					h.handleStreamingAwareError(c, http.StatusServiceUnavailable, "api_error", "No available accounts", streamStarted)
					return
				}
				if h.concurrencyHelper.concurrencyService.PriorityAdmissionEnabledForRequest(c.Request.Context()) {
					accountReleaseFunc, err = h.concurrencyHelper.AcquireAccountSlotWithPriorityWaitTimeout(
						c,
						account.ID,
						selection.WaitPlan.MaxConcurrency,
						selection.WaitPlan.MaxWaiting,
						selection.WaitPlan.Timeout,
						int64(len(body)),
						reqStream,
						&streamStarted,
					)
					if err != nil {
						if shouldLogConcurrencyAcquireError(err) {
							reqLog.Warn("gateway.account_slot_priority_acquire_failed", zap.Int64("account_id", account.ID), zap.Error(err))
						}
						h.handleConcurrencyError(c, err, "account", streamStarted)
						return
					}
				} else {
					accountWaitCounted := false
					canWait, err := h.concurrencyHelper.IncrementAccountWaitCount(c.Request.Context(), account.ID, selection.WaitPlan.MaxWaiting)
					if err != nil {
						reqLog.Warn("gateway.account_wait_counter_increment_failed", zap.Int64("account_id", account.ID), zap.Error(err))
					} else if !canWait {
						reqLog.Info("gateway.account_wait_queue_full",
							zap.Int64("account_id", account.ID),
							zap.Int("max_waiting", selection.WaitPlan.MaxWaiting),
						)
						h.handleStreamingAwareError(c, http.StatusTooManyRequests, "rate_limit_error", "Too many pending requests, please retry later", streamStarted)
						return
					}
					if err == nil && canWait {
						accountWaitCounted = true
					}
					releaseWait := func() {
						if accountWaitCounted {
							h.concurrencyHelper.DecrementAccountWaitCount(c.Request.Context(), account.ID)
							accountWaitCounted = false
						}
					}

					accountReleaseFunc, err = h.concurrencyHelper.AcquireAccountSlotWithWaitTimeout(
						c,
						account.ID,
						selection.WaitPlan.MaxConcurrency,
						selection.WaitPlan.Timeout,
						reqStream,
						&streamStarted,
					)
					if err != nil {
						reqLog.Warn("gateway.account_slot_acquire_failed", zap.Int64("account_id", account.ID), zap.Error(err))
						releaseWait()
						h.handleConcurrencyError(c, err, "account", streamStarted)
						return
					}
					// Slot acquired: no longer waiting in queue.
					releaseWait()
				}
				if err := h.gatewayService.EnsureAccountSchedulableAfterWait(c.Request.Context(), apiKey.GroupID, sessionKey, account); err != nil {
					if accountReleaseFunc != nil {
						accountReleaseFunc()
					}
					if errors.Is(err, service.ErrAccountSchedulingChanged) {
						reqLog.Info("gateway.account_reschedule_after_wait", zap.Int64("account_id", account.ID))
						fs.ExcludeAccount(account.ID)
						continue
					}
					reqLog.Warn("gateway.account_recheck_after_wait_failed", zap.Int64("account_id", account.ID), zap.Error(err))
					h.handleStreamingAwareError(c, http.StatusServiceUnavailable, "api_error", "Account scheduling state is unavailable", streamStarted)
					return
				}
			}
			admissionCtx := service.ContextWithSelectionProfitGate(c.Request.Context(), selection)
			latest, vetoed, reason := h.gatewayService.GatewayProfitControlVetoLatest(admissionCtx, account)
			if vetoed {
				if accountReleaseFunc != nil {
					accountReleaseFunc()
				}
				reqLog.Debug("gateway.account_slot_profit_vetoed", zap.Int64("account_id", account.ID), zap.String("reason", reason))
				if fs.RecordProfitVeto(account.ID) == FailoverExhausted {
					reqLog.Warn("gateway.profit_veto_attempts_exhausted", zap.Int("profit_veto_count", fs.ProfitVetoCount()))
					markOpsRoutingCapacityLimited(c)
					h.handleStreamingAwareError(c, http.StatusServiceUnavailable, "api_error", profitVetoExhaustedMessage, streamStarted)
					return
				}
				continue
			}
			account = latest
			selection.Account = latest
			if selection.ProfitGateActive() || !selection.Acquired {
				if err := h.gatewayService.BindStickySessionAfterProfitAdmission(admissionCtx, apiKey.GroupID, sessionKey, account.ID); err != nil {
					reqLog.Warn("gateway.bind_sticky_session_after_profit_admission_failed", zap.Int64("account_id", account.ID), zap.Error(err))
				}
			}
			// 账号槽位/等待计数需要在超时或断开时安全回收
			accountReleaseFunc = wrapReleaseOnDone(c.Request.Context(), accountReleaseFunc)

			// 转发请求 - 根据账号平台分流
			var result *service.ForwardResult
			requestCtx := c.Request.Context()
			if fs.SwitchCount > 0 {
				requestCtx = service.WithAccountSwitchCount(requestCtx, fs.SwitchCount, h.metadataBridgeEnabled())
			}
			// 记录 Forward 前已写入字节数，Forward 后若增加则说明 SSE 内容已发，禁止 failover
			writerSizeBeforeForward := c.Writer.Size()
			if account.Platform == service.PlatformAntigravity {
				result, err = h.antigravityGatewayService.ForwardGemini(
					requestCtx,
					c,
					account,
					reqModel,
					"generateContent",
					reqStream,
					body,
					hasBoundSession,
					service.WithForwardGeminiSession(derefGroupID(apiKey.GroupID), sessionKey),
				)
			} else {
				result, err = h.geminiCompatService.Forward(requestCtx, c, account, body)
			}
			if accountReleaseFunc != nil {
				accountReleaseFunc()
			}
			if err != nil {
				var failoverErr *service.UpstreamFailoverError
				if errors.As(err, &failoverErr) {
					if h.gatewayService.IsDistillationGroupRequest(c, account) {
						h.handleFailoverExhausted(c, failoverErr, account.Platform, streamStarted)
						return
					}
					// 流式内容已写入客户端，无法撤销，禁止 failover 以防止流拼接腐化
					if c.Writer.Size() != writerSizeBeforeForward {
						h.handleFailoverExhausted(c, failoverErr, service.PlatformGemini, true)
						return
					}
					action := fs.HandleFailoverError(c.Request.Context(), h.gatewayService, account.ID, account.Platform, account.GetPoolModeRetryCount(), failoverErr)
					switch action {
					case FailoverContinue:
						continue
					case FailoverExhausted:
						h.handleFailoverExhausted(c, fs.LastFailoverErr, service.PlatformGemini, streamStarted)
						return
					case FailoverCanceled:
						failoverClientGone(c)
						return
					}
				}
				upstreamErrorAlreadyCommunicated := gatewayForwardErrorAlreadyCommunicated(c, writerSizeBeforeForward, err)
				wroteFallback := false
				if !upstreamErrorAlreadyCommunicated {
					wroteFallback = h.ensureForwardErrorResponse(c, streamStarted)
				}
				forwardFailedFields := []zap.Field{
					zap.Int64("account_id", account.ID),
					zap.String("account_name", account.Name),
					zap.String("account_platform", account.Platform),
					zap.Bool("fallback_error_response_written", wroteFallback),
					zap.Bool("upstream_error_response_already_written", upstreamErrorAlreadyCommunicated),
					zap.Error(err),
				}
				if account.Proxy != nil {
					forwardFailedFields = append(forwardFailedFields,
						zap.Int64("proxy_id", account.Proxy.ID),
						zap.String("proxy_name", account.Proxy.Name),
						zap.String("proxy_host", account.Proxy.Host),
						zap.Int("proxy_port", account.Proxy.Port),
					)
				} else if account.ProxyID != nil {
					forwardFailedFields = append(forwardFailedFields, zap.Int64p("proxy_id", account.ProxyID))
				}
				reqLog.Error("gateway.forward_failed", forwardFailedFields...)
				return
			}

			// RPM 计数递增（Forward 成功后）
			// 注意：TOCTOU 竞态是已知且可接受的设计权衡，与 WindowCost 一致的 soft-limit 模式。
			// 在高并发下可能短暂超出 RPM 限制，但不会导致请求失败。
			if account.IsAnthropicOAuthOrSetupToken() && account.GetBaseRPM() > 0 {
				if err := h.gatewayService.IncrementAccountRPM(c.Request.Context(), account.ID); err != nil {
					reqLog.Warn("gateway.rpm_increment_failed", zap.Int64("account_id", account.ID), zap.Error(err))
				}
			}

			// 捕获请求信息（用于异步记录，避免在 goroutine 中访问 gin.Context）
			userAgent := c.GetHeader("User-Agent")
			clientIP := ip.GetClientIP(c)
			requestPayloadHash := service.HashUsageRequestPayload(body)
			inboundEndpoint := GetInboundEndpoint(c)
			upstreamEndpoint := GetUpstreamEndpoint(c, account.Platform)

			stampForwardRequestedReasoningEffort(result, service.NormalizeClaudeOutputEffort(parsedReq.OutputEffort))
			if result.ReasoningEffort == nil {
				result.ReasoningEffort = service.NormalizeClaudeOutputEffort(parsedReq.OutputEffort)
			}
			// 国产模型 thinking-enabled 默认 effort 填充：Kimi/GLM/MiniMax 这些不支持 effort 档位的
			// passback-required 上游，仅要 thinking 启用且 OutputEffort 未明确传递时，在 usage_log 写 "high"
			// 避免该字段长期为 NULL（详见 DefaultEffortForThinkingEnabled 文档）。
			if result.ReasoningEffort == nil && parsedReq.ThinkingEnabled {
				protocolModel := result.UpstreamModel
				if protocolModel == "" {
					protocolModel = result.Model
				}
				result.ReasoningEffort = service.DefaultEffortForThinkingEnabled(protocolModel)
			}

			// 使用量记录通过有界 worker 池提交，避免请求热路径创建无界 goroutine。
			// ForceCacheBilling 提前拍成标量，避免 worker 闭包保活 failover 状态里的响应体。
			forceCacheBilling := fs.ForceCacheBilling
			// 池请求按选中平台计量 user×platform 配额（attempt ctx 携带 resolved
			// 平台）；非池保持准入语义不变。
			quotaPlatform := service.QuotaPlatform(c.Request.Context(), apiKey)
			sessionID := service.ExtractClientSessionID(c)
			channelUsageFields := clientRequestedUsageFields(c, channelMapping, reqModel, result.UpstreamModel)
			h.submitUsageRecordTask(c.Request.Context(), func(ctx context.Context) {
				if err := h.gatewayService.RecordUsage(ctx, &service.RecordUsageInput{
					Result:             result,
					QuotaPlatform:      quotaPlatform,
					APIKey:             apiKey,
					User:               apiKey.User,
					Account:            account,
					Subscription:       subscription,
					PricingAt:          pricingAt,
					InboundEndpoint:    inboundEndpoint,
					UpstreamEndpoint:   upstreamEndpoint,
					UserAgent:          userAgent,
					IPAddress:          clientIP,
					SessionID:          sessionID,
					RequestPayloadHash: requestPayloadHash,
					ForceCacheBilling:  forceCacheBilling,
					APIKeyService:      h.apiKeyService,
					ChannelUsageFields: channelUsageFields,
				}); err != nil {
					logger.L().With(
						zap.String("component", "handler.gateway.messages"),
						zap.Int64("user_id", subject.UserID),
						zap.Int64("api_key_id", apiKey.ID),
						zap.Any("group_id", apiKey.GroupID),
						zap.String("model", reqModel),
						zap.Int64("account_id", account.ID),
					).Error("gateway.record_usage_failed", zap.Error(err))
				}
			})
			return
		}
	}

	currentAPIKey := apiKey
	currentSubscription := subscription
	var fallbackGroupID *int64
	if apiKey.Group != nil {
		fallbackGroupID = apiKey.Group.FallbackGroupIDOnInvalidRequest
	}
	fallbackUsed := false

	// composite 账号池请求状态（B1：generic Messages 循环池化）。池激活判定与
	// generic 调度器共用同一谓词（ctx 携带候选池且无 resolved 平台）；非池请求
	// poolDenials 恒为空、attempt 策略不生效，整条路径零变化。
	isPoolRequest := service.GenericCompositePoolActive(c.Request.Context())
	if isPoolRequest && h.rejectCompositePoolCyberSessionBlocked(c, apiKey, body, reqModel, cyberBlockFormatAnthropic) {
		return
	}
	poolDenials := newCompositePoolPlatformDenials()
	if isPoolRequest && !apiKey.Group.AllowMessagesDispatch {
		// 与 OpenAI handler 的 allowOpenAICompatibleMessagesDispatch 同语义：openai 账号承接
		// /v1/messages 受分组开关控制（grok / 多协议供应商豁免），关闭时整平台屏蔽 openai。
		poolDenials.deny(service.PlatformOpenAI)
		maskedCtx, ok := compositePoolSelectionRetryContext(c.Request.Context(), poolDenials)
		if !ok {
			h.errorResponse(c, http.StatusForbidden, "permission_error", "This group does not allow /v1/messages dispatch")
			return
		}
		c.Request = c.Request.WithContext(maskedCtx)
	}

	// 单账号分组提前设置 SingleAccountRetry 标记，让 Service 层首次 503 就不设模型限流标记。
	// 避免单账号分组收到 503 (MODEL_CAPACITY_EXHAUSTED) 时设 29s 限流，导致后续请求连续快速失败。
	c.Request = c.Request.WithContext(h.gatewayService.WithSingleAntigravityAccountGroupProbe(c.Request.Context(), currentAPIKey.GroupID))

	for {
		fs := NewFailoverState(h.maxAccountSwitches, hasBoundSession)
		var lastPolicyFailure compositePoolAttemptPolicyFailure
		retryWithFallback := false
		schedAPIKey := currentAPIKey
		schedChannelMapping := channelMapping
		schedReqModel := reqModel
		var admittedAccountIDs []int64

		for {
			attemptParsedReq, err := parsedReq.CloneForBody(body)
			if err != nil {
				h.errorResponse(c, http.StatusBadRequest, "invalid_request_error", "Failed to parse request body")
				return
			}

			// 选择支持该模型的账号
			reqLog.Info("sticky.selecting_account",
				zap.String("session_key", sessionKey),
				zap.Int64("sticky_bound_account_id", sessionBoundAccountID),
				zap.Bool("has_bound_session", hasBoundSession),
				zap.Int("failed_account_count", len(fs.FailedAccountIDs)),
			)
			// 池请求把业务限制 deny 过的平台按 deniedPlatforms 整平台 mask 后重选
			//（候选池 immutable，mask 只叠加在当前请求 ctx 之上）；无 deny 时
			// 返回原 ctx，非池请求不经此分支，选号 ctx 与原行为一致。
			selectCtx := c.Request.Context()
			if isPoolRequest {
				if maskedCtx, ok := compositePoolSelectionRetryContext(selectCtx, poolDenials); ok {
					selectCtx = maskedCtx
				}
			}
			selection, err := h.gatewayService.SelectAccountWithLoadAwareness(selectCtx, schedAPIKey.GroupID, sessionKey, schedReqModel, fs.FailedAccountIDs, parsedReq.MetadataUserID, subject.UserID)
			if err != nil {
				if failoverClientGone(c) {
					reqLog.Info("gateway.account_select_aborted_client_disconnected", zap.Error(err))
					return
				}
				if errors.Is(err, service.ErrPriorityAdmissionUnavailable) {
					h.handleStreamingAwareError(c, http.StatusServiceUnavailable, "api_error", "Service temporarily unavailable, please retry later", streamStarted)
					return
				}
				if len(fs.FailedAccountIDs) == 0 {
					cls := classifyNoAccountErrorFromGin(c, h.gatewayService, currentAPIKey, reqModel, reqModel, platform)
					if !cls.ModelNotFound {
						markOpsRoutingCapacityLimitedIfNoAvailable(c, err)
					}
					reqLog.Warn("gateway.select_account_no_available",
						zap.String("model", reqModel),
						zap.Int64p("group_id", currentAPIKey.GroupID),
						zap.String("platform", platform),
						zap.Bool("fallback_used", fallbackUsed),
						zap.Bool("model_not_found", cls.ModelNotFound),
						zap.Error(err),
					)
					message := cls.Message
					if !cls.ModelNotFound {
						message = "No available accounts: " + err.Error()
					}
					h.handleStreamingAwareError(c, cls.Status, cls.ErrType, message, streamStarted)
					return
				}
				action := fs.HandleSelectionExhausted(c.Request.Context())
				switch action {
				case FailoverContinue:
					ctx := service.WithSingleAccountRetry(c.Request.Context(), true, h.metadataBridgeEnabled())
					c.Request = c.Request.WithContext(ctx)
					continue
				case FailoverCanceled:
					failoverClientGone(c)
					return
				default: // FailoverExhausted
					if fs.LastFailoverErr != nil {
						h.handleFailoverExhausted(c, fs.LastFailoverErr, platform, streamStarted)
					} else if lastPolicyFailure.denied() {
						streamAwareWrite := func(cc *gin.Context, status int, code, message string) {
							h.handleStreamingAwareError(cc, status, code, message, streamStarted)
						}
						respondCompositePoolAttemptPolicyFailure(c, lastPolicyFailure, streamAwareWrite)
					} else {
						h.handleFailoverExhaustedSimple(c, 502, streamStarted)
					}
					return
				}
			}
			account := selection.Account
			if rejectSelectedAccountIfModerated(c, account.ID, selectionReleaseFunc(selection), h.anthropicSecurityAuditError) {
				return
			}
			var switchedGroup bool
			prevQuotaPlatform := service.QuotaPlatform(c.Request.Context(), currentAPIKey)
			var nextCtx context.Context
			schedAPIKey, nextCtx, schedChannelMapping, schedReqModel, isPoolRequest, poolDenials, switchedGroup = h.syncSelectionEffectiveGroup(
				c, currentAPIKey, schedAPIKey, c.Request.Context(), schedChannelMapping, reqModel, schedReqModel, isPoolRequest, poolDenials, selection)
			if switchedGroup && compositeOrPoolDispatchActive(isPoolRequest, schedAPIKey) {
				bindOpenAIReasoningEffortPolicyForMessagesRequest(c, schedAPIKey, body)
				if !schedAPIKey.Group.AllowMessagesDispatch {
					if !isPoolRequest && account.Platform == service.PlatformOpenAI {
						releaseCompositePoolSelection(selection)
						h.gatewayService.ReleaseAccountSession(context.Background(), account, sessionKey)
						h.handleStreamingAwareError(c, http.StatusForbidden, "permission_error", "This group does not allow /v1/messages dispatch", streamStarted)
						return
					}
					if isPoolRequest {
						poolDenials.deny(service.PlatformOpenAI)
					}
				}
			}
			if switchedGroup && !isPoolRequest {
				if nextQuotaPlatform := service.QuotaPlatform(nextCtx, currentAPIKey); nextQuotaPlatform != "" && nextQuotaPlatform != prevQuotaPlatform {
					if quotaErr := compositePoolAttemptQuotaError(h.billingCacheService, nextCtx, currentAPIKey, currentSubscription, nextQuotaPlatform); quotaErr != nil {
						releaseCompositePoolSelection(selection)
						h.gatewayService.ReleaseAccountSession(context.Background(), account, sessionKey)
						respondCompositePoolAttemptPolicyFailure(c, compositePoolAttemptPolicyFailure{QuotaErr: quotaErr}, func(cc *gin.Context, status int, code, message string) {
							h.handleStreamingAwareError(cc, status, code, message, streamStarted)
						})
						return
					}
				}
			}
			setOpsSelectedAccount(c, account.ID, account.Platform)

			// [DEBUG-STICKY] 打印账号选择结果
			reqLog.Info("sticky.account_selected",
				zap.Int64("selected_account_id", account.ID),
				zap.String("account_name", account.Name),
				zap.Bool("slot_acquired", selection.Acquired),
				zap.Bool("has_wait_plan", selection.WaitPlan != nil),
				zap.Int64("sticky_bound_account_id", sessionBoundAccountID),
				zap.Bool("sticky_honored", sessionBoundAccountID > 0 && sessionBoundAccountID == account.ID),
			)

			// composite 账号池 per-attempt 平台策略：对实际选中平台补做 user×platform
			// 配额预检与渠道映射/限制（准入 CheckBillingEligibility 时池没有 resolved
			// 平台、这两个维度被跳过；不得只后扣不预检）。检查为纯读，不写 RPM/计数，
			// 放在槽位获取前：deny 不占并发槽。generic 循环无 previous_response_id，
			// 无 pinned 分支；deny 记入 poolDenials 后按 masked 候选池整平台重选，
			// 候选全部被业务限制时按原语义终止，不误报 model unsupported。
			attemptPolicy := compositePoolAttemptPolicy{AttemptCtx: c.Request.Context(), Mapping: schedChannelMapping}
			isPoolAttempt := false
			if isPoolRequest && compositePoolAttemptPolicyApplies(c, schedAPIKey) {
				attemptPolicy = evaluateCompositePoolAttemptPolicyForBillingGroup(
					c.Request.Context(), h.billingCacheService, h.openAIGatewayService, currentAPIKey, schedAPIKey, currentSubscription, account, reqModel, false)
				isPoolAttempt = true
				if isPoolRequest && !schedAPIKey.Group.AllowMessagesDispatch && account.Platform == service.PlatformOpenAI {
					attemptPolicy.Failure.MessagesDispatchForbidden = true
				}
				if attemptPolicy.Failure.denied() {
					releaseCompositePoolSelection(selection)
					// 选号链可能已为该账号注册会话槽：排除前释放，镜像 profit-veto 分支。
					h.gatewayService.ReleaseAccountSession(context.Background(), account, sessionKey)
					if attemptPolicy.Failure.deniesPlatform() {
						poolDenials.deny(account.Platform)
					}
					lastPolicyFailure = attemptPolicy.Failure
					addFailedAccountID(&fs.FailedAccountIDs, account.ID)
					// 候选全部被业务限制：按 deny 原因明确终止（后续重选不再尝试）。
					if _, ok := compositePoolSelectionRetryContext(c.Request.Context(), poolDenials); !ok {
						streamAwareWrite := func(cc *gin.Context, status int, code, message string) {
							h.handleStreamingAwareError(cc, status, code, message, streamStarted)
						}
						respondCompositePoolAttemptPolicyFailure(c, attemptPolicy.Failure, streamAwareWrite)
						return
					}
					continue
				}
			}
			// 账号池选中 anthropic 账号：按单目标 anthropic 语义补齐分组推理强度策略（放在槽位获取前）。
			if isPoolRequest {
				streamAwareWrite := func(cc *gin.Context, status int, code, message string) {
					h.handleStreamingAwareError(cc, status, code, message, streamStarted)
				}
				cappedBody, changed, policyErr := applyCompositePoolAnthropicReasoningEffortPolicy(schedAPIKey, account, attemptParsedReq.Body.Bytes())
				if policyErr != nil {
					releaseCompositePoolSelection(selection)
					h.gatewayService.ReleaseAccountSession(context.Background(), account, sessionKey)
					respondOpenAIReasoningEffortPolicyError(c, policyErr, streamAwareWrite)
					return
				}
				if changed {
					if err := attemptParsedReq.ReplaceBody(cappedBody); err != nil {
						releaseCompositePoolSelection(selection)
						h.gatewayService.ReleaseAccountSession(context.Background(), account, sessionKey)
						streamAwareWrite(c, http.StatusBadRequest, "invalid_request_error", "Failed to apply reasoning effort policy")
						return
					}
				}
			}

			// 检查请求拦截（预热请求、SUGGESTION MODE等）
			if account.IsInterceptWarmupEnabled() {
				interceptType := detectInterceptType(body, reqModel, parsedReq.MaxTokens, isClaudeCodeClient)
				if interceptType != InterceptTypeNone {
					if selection.Acquired && selection.ReleaseFunc != nil {
						selection.ReleaseFunc()
					}
					if reqStream {
						sendMockInterceptStream(c, reqModel, interceptType)
					} else {
						sendMockInterceptResponse(c, reqModel, interceptType)
					}
					return
				}
			}

			// 3. 获取账号并发槽位
			accountReleaseFunc := selection.ReleaseFunc
			if !selection.Acquired {
				if selection.WaitPlan == nil {
					markOpsRoutingCapacityLimited(c)
					reqLog.Warn("gateway.select_account_no_slot_no_wait_plan",
						zap.Int64("account_id", account.ID),
						zap.String("model", reqModel),
						zap.String("platform", platform),
					)
					h.handleStreamingAwareError(c, http.StatusServiceUnavailable, "api_error", "No available accounts", streamStarted)
					return
				}
				if h.concurrencyHelper.concurrencyService.PriorityAdmissionEnabledForRequest(c.Request.Context()) {
					accountReleaseFunc, err = h.concurrencyHelper.AcquireAccountSlotWithPriorityWaitTimeout(
						c,
						account.ID,
						selection.WaitPlan.MaxConcurrency,
						selection.WaitPlan.MaxWaiting,
						selection.WaitPlan.Timeout,
						int64(len(body)),
						reqStream,
						&streamStarted,
					)
					if err != nil {
						if shouldLogConcurrencyAcquireError(err) {
							reqLog.Warn("gateway.account_slot_priority_acquire_failed", zap.Int64("account_id", account.ID), zap.Error(err))
						}
						h.handleConcurrencyError(c, err, "account", streamStarted)
						return
					}
				} else {
					accountWaitCounted := false
					canWait, err := h.concurrencyHelper.IncrementAccountWaitCount(c.Request.Context(), account.ID, selection.WaitPlan.MaxWaiting)
					if err != nil {
						reqLog.Warn("gateway.account_wait_counter_increment_failed", zap.Int64("account_id", account.ID), zap.Error(err))
					} else if !canWait {
						reqLog.Info("gateway.account_wait_queue_full",
							zap.Int64("account_id", account.ID),
							zap.Int("max_waiting", selection.WaitPlan.MaxWaiting),
						)
						h.handleStreamingAwareError(c, http.StatusTooManyRequests, "rate_limit_error", "Too many pending requests, please retry later", streamStarted)
						return
					}
					if err == nil && canWait {
						accountWaitCounted = true
					}
					releaseWait := func() {
						if accountWaitCounted {
							h.concurrencyHelper.DecrementAccountWaitCount(c.Request.Context(), account.ID)
							accountWaitCounted = false
						}
					}

					accountReleaseFunc, err = h.concurrencyHelper.AcquireAccountSlotWithWaitTimeout(
						c,
						account.ID,
						selection.WaitPlan.MaxConcurrency,
						selection.WaitPlan.Timeout,
						reqStream,
						&streamStarted,
					)
					if err != nil {
						reqLog.Warn("gateway.account_slot_acquire_failed", zap.Int64("account_id", account.ID), zap.Error(err))
						releaseWait()
						h.handleConcurrencyError(c, err, "account", streamStarted)
						return
					}
					// Slot acquired: no longer waiting in queue.
					releaseWait()
				}
				if err := h.gatewayService.EnsureAccountSchedulableAfterWait(c.Request.Context(), currentAPIKey.GroupID, sessionKey, account); err != nil {
					if accountReleaseFunc != nil {
						accountReleaseFunc()
					}
					if errors.Is(err, service.ErrAccountSchedulingChanged) {
						reqLog.Info("gateway.account_reschedule_after_wait", zap.Int64("account_id", account.ID))
						fs.ExcludeAccount(account.ID)
						continue
					}
					reqLog.Warn("gateway.account_recheck_after_wait_failed", zap.Int64("account_id", account.ID), zap.Error(err))
					h.handleStreamingAwareError(c, http.StatusServiceUnavailable, "api_error", "Account scheduling state is unavailable", streamStarted)
					return
				}
			}
			admissionCtx := service.ContextWithSelectionProfitGate(c.Request.Context(), selection)
			latest, vetoed, reason := h.gatewayService.GatewayProfitControlVetoLatest(admissionCtx, account)
			if vetoed {
				if accountReleaseFunc != nil {
					accountReleaseFunc()
				}
				reqLog.Debug("gateway.account_slot_profit_vetoed", zap.Int64("account_id", account.ID), zap.String("reason", reason))
				if fs.RecordProfitVeto(account.ID) == FailoverExhausted {
					reqLog.Warn("gateway.profit_veto_attempts_exhausted", zap.Int("profit_veto_count", fs.ProfitVetoCount()))
					markOpsRoutingCapacityLimited(c)
					h.handleStreamingAwareError(c, http.StatusServiceUnavailable, "api_error", profitVetoExhaustedMessage, streamStarted)
					return
				}
				continue
			}
			account = latest
			selection.Account = latest
			if selection.ProfitGateActive() || !selection.Acquired {
				if err := h.gatewayService.BindStickySessionAfterProfitAdmission(admissionCtx, currentAPIKey.GroupID, sessionKey, account.ID); err != nil {
					reqLog.Warn("gateway.bind_sticky_session_after_profit_admission_failed", zap.Int64("account_id", account.ID), zap.Error(err))
				}
			}
			// 账号槽位/等待计数需要在超时或断开时安全回收
			accountReleaseFunc = wrapReleaseOnDone(c.Request.Context(), accountReleaseFunc)

			// ===== 用户消息串行队列 START =====
			var queueRelease func()
			umqMode := h.getUserMsgQueueMode(account, attemptParsedReq)

			switch umqMode {
			case config.UMQModeSerialize:
				// 串行模式：获取锁 + RPM 延迟 + 释放（当前行为不变）
				baseRPM := account.GetBaseRPM()
				release, qErr := h.userMsgQueueHelper.AcquireWithWait(
					c, account.ID, baseRPM, reqStream, &streamStarted,
					h.cfg.Gateway.UserMessageQueue.WaitTimeout(),
					reqLog,
				)
				if qErr != nil {
					// fail-open: 记录 warn，不阻止请求
					reqLog.Warn("gateway.umq_acquire_failed",
						zap.Int64("account_id", account.ID),
						zap.Error(qErr),
					)
				} else {
					queueRelease = release
				}

			case config.UMQModeThrottle:
				// 软性限速：仅施加 RPM 自适应延迟，不阻塞并发
				baseRPM := account.GetBaseRPM()
				if tErr := h.userMsgQueueHelper.ThrottleWithPing(
					c, account.ID, baseRPM, reqStream, &streamStarted,
					h.cfg.Gateway.UserMessageQueue.WaitTimeout(),
					reqLog,
				); tErr != nil {
					reqLog.Warn("gateway.umq_throttle_failed",
						zap.Int64("account_id", account.ID),
						zap.Error(tErr),
					)
				}

			default:
				if umqMode != "" {
					reqLog.Warn("gateway.umq_unknown_mode",
						zap.String("mode", umqMode),
						zap.Int64("account_id", account.ID),
					)
				}
			}

			// 用 wrapReleaseOnDone 确保 context 取消时自动释放（仅 serialize 模式有 queueRelease）
			queueRelease = wrapReleaseOnDone(c.Request.Context(), queueRelease)
			// 注入回调到 ParsedRequest：使用外层 wrapper 以便提前清理 AfterFunc
			attemptParsedReq.OnUpstreamAccepted = queueRelease
			// ===== 用户消息串行队列 END =====

			// 渠道模型映射只作用于本次账号尝试，避免 failover 后污染原始 ParsedRequest。
			// 池请求按选中平台的渠道映射（attempt 策略产出，platform-scoped）派生，
			// 不用 composite 作用域的请求级映射（无 resolved 平台时跨平台行匹配不可靠）。
			attemptChannelMapping := schedChannelMapping
			if isPoolAttempt {
				attemptChannelMapping = attemptPolicy.Mapping
			}
			billingChannelMapping := resolveBillingChannelMappingForAttempt(currentAPIKey, schedAPIKey, channelMapping, attemptChannelMapping)
			if attemptChannelMapping.Mapped {
				attemptParsedReq.Model = attemptChannelMapping.MappedModel
				if err := attemptParsedReq.ReplaceBody(h.gatewayService.ReplaceModelInBody(attemptParsedReq.Body.Bytes(), attemptChannelMapping.MappedModel)); err != nil {
					h.errorResponse(c, http.StatusBadRequest, "invalid_request_error", "Failed to parse request body")
					return
				}
			}
			// Bedrock CC 兼容：清理 body 专有字段 + 过滤 anthropic-beta header，适用于所有转发路径
			if err := attemptParsedReq.ReplaceBody(h.gatewayService.ApplyBedrockCCCompat(c, attemptParsedReq.Body.Bytes(), attemptParsedReq.Model, account, apiKey.GroupID)); err != nil {
				h.errorResponse(c, http.StatusBadRequest, "invalid_request_error", "Failed to parse request body")
				return
			}
			attemptBody := attemptParsedReq.Body.Bytes()

			// 转发请求 - 根据账号平台分流
			c.Set("parsed_request", attemptParsedReq)
			var result *service.ForwardResult
			// 池委派 OpenAI 网关链时的原始结果：按 OpenAI 口径入账（见 submitDelegatedOpenAIUsage）。
			var delegatedResult *service.OpenAIForwardResult
			delegated := false
			canCrossFamilyDispatch := compositeOrPoolDispatchActive(isPoolRequest, schedAPIKey)
			requestCtx := c.Request.Context()
			if fs.SwitchCount > 0 {
				requestCtx = service.WithAccountSwitchCount(requestCtx, fs.SwitchCount, h.metadataBridgeEnabled())
			}
			if fs.ForceCacheBilling {
				requestCtx = service.WithForceCacheBilling(requestCtx)
			}
			// 池请求的 attempt 局部 ctx 携带选中平台（不写回 c.Request）：forward 内的
			// 渠道定价作用域与计费 QuotaPlatform 跟随实际平台，对齐 OpenAI 池 attempt 语义。
			if isPoolRequest {
				requestCtx = compositePoolAttemptContext(requestCtx, account)
			}
			if attemptChannelMapping.Mapped {
				// 选号按客户端模型，转发按渠道映射后的模型：模型级账号状态按选号模型记录。
				requestCtx = service.WithGatewaySchedulingModel(requestCtx, reqModel)
			}
			// 记录 Forward 前已写入字节数，Forward 后若增加则说明 SSE 内容已发，禁止 failover
			if selection.ProfitGateActive() {
				admittedAccountIDs = append(admittedAccountIDs, account.ID)
			}
			writerSizeBeforeForward := c.Writer.Size()
			if account.Platform == service.PlatformAntigravity && account.Type != service.AccountTypeAPIKey {
				result, err = h.antigravityGatewayService.Forward(requestCtx, c, account, attemptBody, hasBoundSession)
			} else if canCrossFamilyDispatch && account.Platform == service.PlatformGemini {
				// Gemini 账号经 Gemini 兼容链转换（与非池 gemini 分支同一实现）；generic
				// Forward 只能发往 Anthropic 协议上游，会把 Google 凭据发错主机。
				if h.geminiCompatService == nil {
					err = errors.New("gemini compatibility service is not configured")
				} else {
					result, err = h.geminiCompatService.Forward(requestCtx, c, account, attemptBody)
				}
			} else if canCrossFamilyDispatch && compositePoolAccountDelegatesToOpenAI(account) {
				// 纯 OpenAI 族账号（无 Anthropic 协议能力）在池激活或跨组切入 composite 时委派 OpenAI 网关的
				// /v1/messages 兼容链：Anthropic → Responses/CC 协议转换、响应写回与
				// failover 错误信封都由该链完成，错误信封已是 Anthropic 风格，不再二次包装。
				// promptCacheKey 传 ""（内部按 cache_control / metadata 会话种子兜底）；
				// defaultMappedModel 与 OpenAI handler Messages 路径同源。
				openAIResult, delegateErr := h.openAIGatewayService.ForwardAsAnthropic(
					requestCtx, c, account, attemptBody, "",
					strings.TrimSpace(resolveOpenAIMessagesDispatchMappedModelForContext(c, schedAPIKey, reqModel)))
				delegated = true
				delegatedResult = openAIResult
				result = adaptOpenAIForwardResultToForwardResult(openAIResult)
				err = delegateErr
			} else {
				result, err = h.gatewayService.Forward(requestCtx, c, account, attemptParsedReq)
			}

			// 兜底释放串行锁（正常情况已通过回调提前释放）
			if queueRelease != nil {
				queueRelease()
			}
			// 清理回调引用，防止 failover 重试时旧回调被错误调用
			attemptParsedReq.OnUpstreamAccepted = nil

			if accountReleaseFunc != nil {
				accountReleaseFunc()
			}
			if delegated {
				h.recordDelegatedCyberPolicyIfMarked(c, currentAPIKey, account, currentSubscription, reqModel, err != nil, attemptBody, clientRequestedUsageFields(c, billingChannelMapping, reqModel, ""))
			}
			submitForwardUsage := func(usageResult *service.ForwardResult) {
				if delegatedResult != nil {
					quotaPlatform := service.QuotaPlatform(requestCtx, currentAPIKey)
					h.submitDelegatedOpenAIUsage(c, delegatedOpenAIUsage{Result: delegatedResult, APIKey: currentAPIKey, Account: account, Subscription: currentSubscription, QuotaPlatform: quotaPlatform, PricingAt: pricingAt, RequestPayloadHash: service.HashUsageRequestPayload(attemptBody), ChannelUsageFields: clientRequestedUsageFields(c, billingChannelMapping, reqModel, delegatedResult.UpstreamModel), LogComponent: "handler.gateway.messages"})
					return
				}

				if usageResult == nil {
					return
				}
				userAgent := c.GetHeader("User-Agent")
				clientIP := ip.GetClientIP(c)
				requestPayloadHash := service.HashUsageRequestPayload(attemptParsedReq.Body.Bytes())
				inboundEndpoint := GetInboundEndpoint(c)
				upstreamEndpoint := GetUpstreamEndpoint(c, account.Platform)

				stampForwardRequestedReasoningEffort(usageResult, service.NormalizeClaudeOutputEffort(attemptParsedReq.OutputEffort))
				if usageResult.ReasoningEffort == nil {
					usageResult.ReasoningEffort = service.NormalizeClaudeOutputEffort(attemptParsedReq.OutputEffort)
				}
				if usageResult.ReasoningEffort == nil && attemptParsedReq.ThinkingEnabled {
					protocolModel := usageResult.UpstreamModel
					if protocolModel == "" {
						protocolModel = usageResult.Model
					}
					usageResult.ReasoningEffort = service.DefaultEffortForThinkingEnabled(protocolModel)
				}

				forceCacheBilling := fs.ForceCacheBilling
				quotaPlatform := service.QuotaPlatform(c.Request.Context(), currentAPIKey)
				if isPoolAttempt {
					quotaPlatform = service.QuotaPlatform(attemptPolicy.AttemptCtx, currentAPIKey)
				}
				sessionID := service.ExtractClientSessionID(c)
				channelUsageFields := clientRequestedUsageFields(c, billingChannelMapping, reqModel, usageResult.UpstreamModel)
				h.submitUsageRecordTask(c.Request.Context(), func(ctx context.Context) {
					if err := h.gatewayService.RecordUsage(ctx, &service.RecordUsageInput{
						Result:             usageResult,
						QuotaPlatform:      quotaPlatform,
						APIKey:             currentAPIKey,
						User:               currentAPIKey.User,
						Account:            account,
						Subscription:       currentSubscription,
						PricingAt:          pricingAt,
						InboundEndpoint:    inboundEndpoint,
						UpstreamEndpoint:   upstreamEndpoint,
						UserAgent:          userAgent,
						IPAddress:          clientIP,
						SessionID:          sessionID,
						RequestPayloadHash: requestPayloadHash,
						ForceCacheBilling:  forceCacheBilling,
						APIKeyService:      h.apiKeyService,
						ChannelUsageFields: channelUsageFields,
					}); err != nil {
						logger.L().With(
							zap.String("component", "handler.gateway.messages"),
							zap.Int64("user_id", subject.UserID),
							zap.Int64("api_key_id", currentAPIKey.ID),
							zap.Any("group_id", currentAPIKey.GroupID),
							zap.String("model", reqModel),
							zap.Int64("account_id", account.ID),
						).Error("gateway.record_usage_failed", zap.Error(err))
					}
				})
			}
			if err != nil {
				// Beta policy block: return 400 immediately, no failover
				var betaBlockedErr *service.BetaBlockedError
				if errors.As(err, &betaBlockedErr) {
					service.MarkOpsClientBusinessLimited(c, service.OpsClientBusinessLimitedReasonLocalPolicyDenied)
					h.errorResponse(c, http.StatusBadRequest, "invalid_request_error", betaBlockedErr.Message)
					return
				}

				var promptTooLongErr *service.PromptTooLongError
				if errors.As(err, &promptTooLongErr) {
					reqLog.Warn("gateway.prompt_too_long_from_antigravity",
						zap.Any("current_group_id", currentAPIKey.GroupID),
						zap.Any("fallback_group_id", fallbackGroupID),
						zap.Bool("fallback_used", fallbackUsed),
					)
					if !fallbackUsed && fallbackGroupID != nil && *fallbackGroupID > 0 {
						fallbackGroup, err := h.gatewayService.ResolveGroupByID(c.Request.Context(), *fallbackGroupID)
						if err != nil {
							reqLog.Warn("gateway.resolve_fallback_group_failed", zap.Int64("fallback_group_id", *fallbackGroupID), zap.Error(err))
							_ = h.antigravityGatewayService.WriteMappedClaudeError(c, account, promptTooLongErr.StatusCode, promptTooLongErr.RequestID, promptTooLongErr.Body)
							return
						}
						if fallbackGroup.Platform != service.PlatformAnthropic ||
							fallbackGroup.SubscriptionType == service.SubscriptionTypeSubscription ||
							fallbackGroup.FallbackGroupIDOnInvalidRequest != nil {
							reqLog.Warn("gateway.fallback_group_invalid",
								zap.Int64("fallback_group_id", fallbackGroup.ID),
								zap.String("fallback_platform", fallbackGroup.Platform),
								zap.String("fallback_subscription_type", fallbackGroup.SubscriptionType),
							)
							_ = h.antigravityGatewayService.WriteMappedClaudeError(c, account, promptTooLongErr.StatusCode, promptTooLongErr.RequestID, promptTooLongErr.Body)
							return
						}
						fallbackAPIKey := cloneAPIKeyWithGroup(apiKey, fallbackGroup)
						if err := h.billingCacheService.CheckBillingEligibility(c.Request.Context(), fallbackAPIKey.User, fallbackAPIKey, fallbackGroup, nil, service.PlatformFromAPIKey(fallbackAPIKey)); err != nil {
							status, code, message, retryAfter := billingErrorDetails(err)
							if retryAfter > 0 {
								c.Header("Retry-After", strconv.Itoa(retryAfter))
							}
							h.handleStreamingAwareError(c, status, code, message, streamStarted)
							return
						}
						// 兜底重试按"直接请求兜底分组"处理：清除强制平台与原分组的 composite 路由/池上下文，允许按兜底分组调度
						ctx := service.WithoutCompositeRouteContext(context.WithValue(c.Request.Context(), ctxkey.ForcePlatform, ""))
						c.Request = c.Request.WithContext(ctx)
						currentAPIKey = fallbackAPIKey
						currentSubscription = nil
						isPoolRequest = false
						poolDenials = newCompositePoolPlatformDenials()
						channelMapping, _ = h.gatewayService.ResolveChannelMappingAndRestrict(c.Request.Context(), currentAPIKey.GroupID, reqModel)
						fallbackUsed = true
						retryWithFallback = true
						break
					}
					_ = h.antigravityGatewayService.WriteMappedClaudeError(c, account, promptTooLongErr.StatusCode, promptTooLongErr.RequestID, promptTooLongErr.Body)
					return
				}
				var failoverErr *service.UpstreamFailoverError
				if errors.As(err, &failoverErr) {
					if h.gatewayService.IsDistillationGroupRequest(c, account) {
						h.handleFailoverExhausted(c, failoverErr, account.Platform, streamStarted)
						return
					}
					// 流式内容已写入客户端，无法撤销，禁止 failover 以防止流拼接腐化
					if c.Writer.Size() != writerSizeBeforeForward {
						h.handleFailoverExhausted(c, failoverErr, account.Platform, true)
						return
					}
					action := fs.HandleFailoverError(c.Request.Context(), h.gatewayService, account.ID, account.Platform, account.GetPoolModeRetryCount(), failoverErr)
					switch action {
					case FailoverContinue:
						continue
					case FailoverExhausted:
						h.handleFailoverExhausted(c, fs.LastFailoverErr, account.Platform, streamStarted)
						return
					case FailoverCanceled:
						failoverClientGone(c)
						return
					}
				}
				upstreamErrorAlreadyCommunicated := compositePoolDelegatedForwardErrorAlreadyCommunicated(c, delegated, writerSizeBeforeForward, err)
				wroteFallback := false
				if !upstreamErrorAlreadyCommunicated {
					wroteFallback = h.ensureForwardErrorResponse(c, streamStarted)
				}
				forwardFailedFields := []zap.Field{
					zap.Int64("account_id", account.ID),
					zap.String("account_name", account.Name),
					zap.String("account_platform", account.Platform),
					zap.Bool("fallback_error_response_written", wroteFallback),
					zap.Bool("upstream_error_response_already_written", upstreamErrorAlreadyCommunicated),
					zap.Error(err),
				}
				if account.Proxy != nil {
					forwardFailedFields = append(forwardFailedFields,
						zap.Int64("proxy_id", account.Proxy.ID),
						zap.String("proxy_name", account.Proxy.Name),
						zap.String("proxy_host", account.Proxy.Host),
						zap.Int("proxy_port", account.Proxy.Port),
					)
				} else if account.ProxyID != nil {
					forwardFailedFields = append(forwardFailedFields, zap.Int64p("proxy_id", account.ProxyID))
				}
				reqLog.Error("gateway.forward_failed", forwardFailedFields...)
				submitForwardUsage(result)
				return
			}

			// RPM 计数递增（Forward 成功后）
			// 注意：TOCTOU 竞态是已知且可接受的设计权衡，与 WindowCost 一致的 soft-limit 模式。
			// 在高并发下可能短暂超出 RPM 限制，但不会导致请求失败。
			if account.IsAnthropicOAuthOrSetupToken() && account.GetBaseRPM() > 0 {
				if err := h.gatewayService.IncrementAccountRPM(c.Request.Context(), account.ID); err != nil {
					reqLog.Warn("gateway.rpm_increment_failed", zap.Int64("account_id", account.ID), zap.Error(err))
				}
			}

			// 绑定粘性会话（成功转发后绑定/刷新）
			// - 无现有绑定（首次请求）：创建绑定
			// - 选中账号与粘性账号一致：刷新 TTL
			// - 粘性账号因负载/RPM 被跳过、选中了其他账号：不覆盖原绑定，
			//   下次请求粘性账号恢复后仍可命中
			if sessionKey != "" && (sessionBoundAccountID == 0 || sessionBoundAccountID == account.ID) {
				bindCtx, cancelBind := context.WithTimeout(context.WithoutCancel(c.Request.Context()), 5*time.Second)
				err := h.gatewayService.BindStickySessionUnlessRebound(bindCtx, currentAPIKey.GroupID, sessionKey, account.ID, admittedAccountIDs)
				cancelBind()
				if err != nil {
					reqLog.Warn("gateway.bind_sticky_session_failed", zap.Int64("account_id", account.ID), zap.Error(err))
				}
			}

			submitForwardUsage(result)
			return
		}
		if !retryWithFallback {
			return
		}
	}
}
