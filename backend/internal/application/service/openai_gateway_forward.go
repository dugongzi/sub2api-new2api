package service

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/tidwall/gjson"

	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/apicompat"
	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/logger"
	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/openai"
	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/openaivideo"
	"github.com/gin-gonic/gin"
	"github.com/tidwall/sjson"
)

// Forward forwards request to OpenAI API
func (s *OpenAIGatewayService) Forward(ctx context.Context, c *gin.Context, account *Account, body []byte) (*OpenAIForwardResult, error) {
	setOpenAIHTTPToolResultRetry(c, account, body)
	if c != nil {
		defer c.Set(openAIToolResultRetryKey, nil)
	}
	if openaivideo.File(ctx) != nil {
		return s.forwardOpenAICodexVideoRead(ctx, c, account, body)
	}
	if account != nil && account.UsesNativeCNResponses() && gjson.GetBytes(body, "conversation").Type != gjson.Null {
		err := &openAIResponsesStatelessFieldError{field: "conversation"}
		respondOpenAIStatelessFieldError(c, err)
		return nil, err
	}
	rememberOpenAIResponsesClientInstructions(c, body)
	distillation := s.IsDistillationGroupRequest(c, account)
	if distillation {
		body = stripDistillationCacheFields(body)
	}
	integrityOriginalBody := s.captureOpenAIRequestIntegritySnapshot(ctx, account, body)
	body = s.normalizeOpenAIRequestTimezone(ctx, account, body, "http")
	ctx = s.withOpenAIStreamRuntimeSettingsForRequest(ctx, c)
	beginAccountUpstreamResponseModelObservation(c, account)
	beginOpenAITimingObservation(c)
	ClearActualOpenAIUpstreamEndpoint(c)
	if shouldForwardOpenAIResponsesViaRawChatCompletions(account) || shouldForwardDeepSeekCompatViaChatCompletions(c, account, body) {
		SetActualOpenAIUpstreamEndpoint(c, "/v1/chat/completions")
	}
	if account.IsOpenAI() {
		requested := gjson.GetBytes(body, "model").String()
		compact := isOpenAIResponsesCompactPath(c) && !shouldForwardOpenAIResponsesViaRawChatCompletions(account)
		model := resolveOpenAIAccountUpstreamModelForRequest(account, requested, compact)
		if compact {
			if fallback := s.resolveOpenAICompactFallbackModel(account, requested); fallback != "" {
				model = fallback
			}
		}
		normalized, err := s.normalizeGPT63ResponsesRequest(body, model)
		if err != nil {
			if StopOpenAICompactSSEKeepaliveCommitted(c) || (c.Writer.Written() && strings.HasPrefix(c.Writer.Header().Get("Content-Type"), "text/event-stream")) {
				MarkResponseCommitted(c)
				writeOpenAICompactSSEFailureMessage(c, http.StatusBadRequest, "invalid_request_error", err.Error())
			} else {
				writeOpenAIResponsesFallbackError(c, http.StatusBadRequest, "invalid_request_error", err.Error())
			}
			return nil, err
		}
		body = normalized
	}
	clearGrokResponsesClientToolMapping(c)
	clearOpenAIResponsesClientToolMapping(c)
	clearOpenAIResponsesNamespaceNames(c)
	setCodexToolNameReverse(c, nil) // 参照 W openai_gateway_forward.go:36
	startTime := time.Now()
	if normalizedBody, _, changed := apicompat.NormalizeCodexTaskBootstrap(body); changed {
		body = normalizedBody
	}
	// 固定渠道映射后的请求级 canonical body；账号 normalize/strip 不得改写跨 failover hint。
	canonicalImageIntentBody := body
	body, _, err := sanitizeOpenAIResponsesToolSchemasForPlatform(body, account.Platform)
	if err != nil {
		return nil, err
	}
	if err := s.openAIAccountRuntimeBlockedFailover(account); err != nil {
		return nil, err
	}

	restrictionResult := s.detectCodexClientRestriction(c, account, body)
	apiKeyID := getAPIKeyIDFromContext(c)
	// 移植自 W openai_gateway_forward.go:50。

	logCodexCLIOnlyDetection(ctx, c, account, apiKeyID, restrictionResult, body)
	if restrictionResult.Enabled && !restrictionResult.Matched {
		MarkOpsClientBusinessLimited(c, OpsClientBusinessLimitedReasonLocalPolicyDenied)
		c.JSON(http.StatusForbidden, gin.H{
			"error": gin.H{
				"type":    "forbidden_error",
				"message": CodexClientRestrictionMessage(restrictionResult),
			},
		})
		return nil, errors.New("codex_cli_only restriction: only codex official clients are allowed")
	}

	// 移植自 W openai_gateway_forward.go:70-76：legacy Responses 入参在进入 HTTP 转发前归一化。
	bodyValidated := isOpenAIRequestBodyJSONValidated(c)
	legacyIngressBody, legacyIngressChanged, legacyIngressErr := normalizeOpenAIResponsesLegacyIngressValidated(s.cfg, body, bodyValidated)
	if legacyIngressErr != nil {
		return nil, legacyIngressErr
	}
	if legacyIngressChanged {
		body = legacyIngressBody
	}
	normalizedBody, normalized, err := normalizeOpenAICodexCompactReasoningEffortForAccount(c, account, body)
	if err != nil {
		return nil, err
	}
	if normalized {
		body = normalizedBody
	}
	responsesLite := account.IsOpenAI() && isOpenAIResponsesLiteHeader(c.GetHeader(responsesLiteHeader))
	if responsesLite {
		body, err = normalizeOpenAIForwardLiteRequest(c, account, body)
		if err != nil {
			return nil, err
		}
	}
	wsDecision := s.getOpenAIWSProtocolResolver().Resolve(account)
	// Normal accounts keep the client/upstream protocol boundary. The explicit
	// Codex continuation bundle is the sole opt-in HTTP -> upstream WSv2 bridge:
	// Codex clients normally enter through POST /v1/responses, while the empty
	// prewarm and its business continuation must share one upstream connection.
	if !account.IsCodexPrewarmContinuationEnabled() {
		wsDecision = resolveOpenAIWSDecisionByClientTransport(wsDecision, GetOpenAIClientTransport(c))
	}
	// Keep an account on HTTP SSE briefly after a compatible WS handshake
	// fallback so every request does not pay another rejected upgrade.
	if wsDecision.Transport == OpenAIUpstreamTransportResponsesWebsocketV2 && s.isOpenAIWSFallbackCooling(account.ID) {
		wsDecision = openAIWSHTTPDecision("ws_fallback_cooling")
	}
	var wsExecutionScope string
	if wsDecision.Transport == OpenAIUpstreamTransportResponsesWebsocketV2 {
		wsExecutionScope, _ = resolveOpenAIWSExecutionScope(c, body, apiKeyID)
	}
	// The explicit continuation bundle owns the upstream transport. Keep the
	// stored passthrough setting intact so disabling the bundle restores it.
	passthroughEnabled := account.IsOpenAIPassthroughEnabled() && !account.IsCodexPrewarmContinuationEnabled()
	compactPath := isOpenAIResponsesCompactPath(c)
	if shouldFlattenOpenAIResponsesNamespaces(account, wsDecision.Transport, passthroughEnabled, compactPath) {
		body, err = flattenOpenAIResponsesNamespaces(c, body)
		if err != nil {
			setOpsUpstreamError(c, http.StatusBadRequest, err.Error(), "")
			c.JSON(http.StatusBadRequest, gin.H{"error": gin.H{
				"type": "invalid_request_error", "message": err.Error(), "param": "tools",
			}})
			return nil, err
		}
	}
	if shouldStripOpenAIResponsesInputNamespaces(account, wsDecision.Transport, passthroughEnabled) &&
		(bytes.Contains(body, []byte(`"namespace"`)) || JSONMayEscapePlainASCII(body)) {
		keepToolCallNamespaces := shouldKeepOpenAIResponsesToolCallNamespaces(
			account, wsDecision.Transport, passthroughEnabled, compactPath, body,
		)
		keepExternalMessageNamespaces := shouldKeepOpenAIResponsesExternalMessageNamespaces(
			account, wsDecision.Transport, passthroughEnabled, compactPath,
		)
		body, err = stripOpenAIResponsesInputNamespacesWithOptions(body, openAIResponsesInputNamespaceStripOptions{
			keepToolCallNamespaces:        keepToolCallNamespaces,
			keepExternalMessageNamespaces: keepExternalMessageNamespaces,
		})
		if err != nil {
			setOpsUpstreamError(c, http.StatusBadRequest, err.Error(), "")
			c.JSON(http.StatusBadRequest, gin.H{"error": gin.H{
				"type": "invalid_request_error", "message": err.Error(), "param": "input",
			}})
			return nil, err
		}
	}
	// Standard OAuth requests are sanitized during their existing decoded input
	// pass below. API-key and passthrough requests need the raw adapter here.
	if account.IsOpenAI() && (!account.IsOpenAIOAuth() || passthroughEnabled) {
		body, _, err = sanitizeOpenAIResponsesInputIDs(body, account.IsOpenAIOAuth())
		if err != nil {
			return nil, err
		}
	}
	// CN 原生 Responses 需要在请求侧把 custom / tool_search 客户端工具改写成上游
	// 可接受形态，并在响应侧还原（W 同名条件：native CN + APIKey）。OpenAI 平台
	// 透传刻意保留客户端原生 custom 工具（本地 compat 层支持），不在此降级。
	if !compactPath && account.Type == AccountTypeAPIKey && account.UsesNativeCNResponses() &&
		needsOpenAIResponsesClientToolAdaptation(body) {
		adaptedBody, mapping, adaptErr := adaptOpenAIResponsesClientTools(body)
		if adaptErr != nil {
			return nil, adaptErr
		}
		body = adaptedBody
		setOpenAIResponsesClientToolMapping(c, mapping)
	}

	originalBody := body
	requestView := newOpenAIRequestView(body)
	rememberOpenCodeInboundSessionFromView(c, requestView)
	reqModel, reqStream, promptCacheKey := requestView.Model, requestView.Stream, requestView.PromptCacheKey
	originalModel := reqModel
	// Claude Code-compatible clients can carry a stable metadata session while
	// omitting the Responses prompt_cache_key. For OAuth accounts, materialize
	// one namespaced key before the identity/turn-state snapshot is staged. This
	// keeps account selection, Codex session headers, and upstream cache routing
	// on the same conversation signal without forcing keys on arbitrary API-key
	// gateways.
	cacheKeyModel := account.GetMappedModel(reqModel)
	if cacheKeyModel == "" {
		cacheKeyModel = reqModel
	}
	if promptCacheKey == "" && account.IsOpenAIOAuth() && !compactPath && shouldAutoInjectPromptCacheKeyForCompat(cacheKeyModel) {
		if derivedKey := deriveClaudeCodeOpenAIPromptCacheKey(body); derivedKey != "" {
			if updatedBody, setErr := sjson.SetBytes(body, "prompt_cache_key", derivedKey); setErr == nil {
				body = updatedBody
				originalBody = updatedBody
				requestView = newOpenAIRequestView(updatedBody)
				promptCacheKey = derivedKey
			}
		}
	}
	stageOpenAICompatTurnStateKey(c, account, body)
	// The account switch selects Excel/Basispoints for ordinary Responses
	// requests. Unsupported hosted tools fail explicitly in the bridge rather
	// than silently switching this account back to the native endpoint.
	if !compactPath && account.IsExcelBPSEnabled() {
		return s.forwardExcelBPS(ctx, c, account, body, startTime)
	}
	if !compactPath {
		if imageModel, forced := account.forcedOpenAIResponsesImageModel(reqModel); forced {
			logger.LegacyPrintf(
				"service.openai_gateway",
				"[OpenAI] Forced image-only Responses request onto Images API account_id=%d request_model=%s upstream_model=%s",
				account.ID,
				reqModel,
				imageModel,
			)
			return s.ForwardOpenAIResponsesViaImagesAPI(ctx, c, account, body, originalModel, imageModel, startTime)
		}
	}

	if account.Platform == PlatformGrok {
		return s.forwardGrokResponses(ctx, c, account, body, originalModel, reqStream, startTime)
	}
	mapped := ""
	if account.routesByModel() {
		mapped = normalizeOpenAIModelForUpstream(account, resolveOpenAIForwardModel(account, originalModel, ""))
		if account.IsOpenCodeGo() && IsOpenCodeUnsupportedModel(mapped) {
			return nil, writeOpenCodeUnsupportedModelError(c, false, mapped)
		}
	}
	switch s.resolveUpstreamProtocolFor(ctx, account, APIProtocolResponses, mapped) {
	case APIProtocolAnthropic:
		return s.forwardResponsesViaNativeAnthropic(ctx, c, account, body, "")
	case APIProtocolChatCompletions:
		return s.forwardResponsesViaRawChatCompletions(ctx, c, account, body, startTime)
	}
	if !account.routesByModel() && !account.IsCline() && shouldForwardDeepSeekCompatViaChatCompletions(c, account, body) {
		return s.forwardResponsesViaRawChatCompletions(ctx, c, account, body, startTime)
	}

	compatMessagesBridge := isOpenAICompatMessagesBridgePromptCacheKey(requestView.PromptCacheKey) ||
		bytes.Contains(body, []byte(openAICompatClaudeCodeTodoGuardMarker))
	setOpenAICompatMessagesBridgeContext(c, compatMessagesBridge)

	isCodexCLI := openai.IsCodexOfficialClientByHeaders(c.GetHeader("User-Agent"), c.GetHeader("originator")) || (s.cfg != nil && s.cfg.Gateway.ForceCodexCLI)
	codexImageGenerationExplicitToolPolicy := codexImageGenerationExplicitToolPolicyAllow
	if isCodexCLI {
		codexImageGenerationExplicitToolPolicy = account.CodexImageGenerationExplicitToolPolicy()
	}
	if c != nil {
		c.Set("openai_ws_transport_decision", string(wsDecision.Transport))
		c.Set("openai_ws_transport_reason", wsDecision.Reason)
	}
	if wsDecision.Transport == OpenAIUpstreamTransportResponsesWebsocketV2 {
		logOpenAIWSModeDebug(
			"selected account_id=%d account_type=%s transport=%s reason=%s model=%s stream=%v",
			account.ID,
			account.Type,
			normalizeOpenAIWSLogValue(string(wsDecision.Transport)),
			normalizeOpenAIWSLogValue(wsDecision.Reason),
			reqModel,
			reqStream,
		)
	}
	// 当前仅支持 WSv2；WSv1 命中时直接返回错误，避免出现“配置可开但行为不确定”。
	if wsDecision.Transport == OpenAIUpstreamTransportResponsesWebsocket {
		if c != nil {
			MarkOpsClientBusinessLimited(c, OpsClientBusinessLimitedReasonLocalFeatureGate)
			c.JSON(http.StatusBadRequest, gin.H{
				"error": gin.H{
					"type":    "invalid_request_error",
					"message": "OpenAI WSv1 is temporarily unsupported. Please enable responses_websockets_v2.",
				},
			})
		}
		return nil, errors.New("openai ws v1 is temporarily unsupported; use ws v2")
	}
	if passthroughEnabled {
		attemptImageIntentInvalidated := false
		if isCodexCLI && codexImageGenerationExplicitToolPolicy == codexImageGenerationExplicitToolPolicyStrip {
			strippedBody, changed, stripErr := stripOpenAIImageGenerationToolsFromRawPayload(body)
			if stripErr != nil {
				return nil, stripErr
			}
			if changed {
				body = strippedBody
				originalBody = strippedBody
				attemptImageIntentInvalidated = true
				logger.LegacyPrintf("service.openai_gateway", "[OpenAI] Stripped /responses image_generation tool for Codex client by account policy")
			}
		}
		s.observeOpenAIRequestIntegrity(ctx, c, account, integrityOriginalBody, body, "http_passthrough")
		// 透传分支只需要轻量提取字段，避免热路径全量 Unmarshal。
		mappedModel := account.GetMappedModel(reqModel)
		reasoningEffort := extractOpenAIReasoningEffortFromView(requestView, mappedModel)
		// 国产模型默认 effort 补充：也要用 mappedModel 判定是否是 passback-required 上游。
		reasoningEffort = ApplyThinkingEnabledFallback(reasoningEffort, body, mappedModel)
		return s.forwardOpenAIPassthrough(
			ctx,
			c,
			account,
			originalBody,
			canonicalImageIntentBody,
			reqModel,
			attemptImageIntentInvalidated,
			reasoningEffort,
			reqStream,
			startTime,
		)
	}

	bodyModified := false
	var reqBody map[string]any
	var fingerprintIDs *codexFingerprintIDs
	ensureReqBody := func() (map[string]any, error) {
		if requestView.HasPatches() {
			patchedBody, patchErr := requestView.ApplyPatches()
			if patchErr != nil {
				return nil, patchErr
			}
			body = patchedBody
			requestView = newOpenAIRequestView(body)
			reqBody = nil
			bodyModified = false
		}
		if reqBody != nil {
			return reqBody, nil
		}
		decoded, decodeErr := requestView.Decode(c)
		if decodeErr != nil {
			return nil, decodeErr
		}
		reqBody = decoded
		return reqBody, nil
	}
	markPatchSet := func(path string, value any) {
		bodyModified = true
		if requestView.patchesDisabled {
			if reqBody != nil {
				setOpenAIRequestMapPath(reqBody, path, value)
			}
			return
		}
		requestView.MarkPatchSet(path, value)
	}
	markPatchDelete := func(path string) {
		bodyModified = true
		if requestView.patchesDisabled {
			if reqBody != nil {
				deleteOpenAIRequestMapPath(reqBody, path)
			}
			return
		}
		requestView.MarkPatchDelete(path)
	}
	disablePatch := func() {
		requestView.DisablePatches()
	}
	markDecodedModified := func() {
		bodyModified = true
		disablePatch()
	}

	apiKey := getAPIKeyFromContext(c)
	imageGenerationAllowed := GroupAllowsImageGeneration(nil)
	if apiKey != nil {
		imageGenerationAllowed = GroupAllowsImageGeneration(apiKey.Group)
	}
	codexImageGenerationBridgeEnabled := isCodexCLI &&
		!isOpenAIResponsesLiteHeader(c.GetHeader(responsesLiteHeader)) &&
		imageGenerationAllowed &&
		codexImageGenerationExplicitToolPolicy != codexImageGenerationExplicitToolPolicyStrip &&
		s.isCodexImageGenerationBridgeEnabled(ctx, account, apiKey)
	var imageIntent bool
	canonicalImageIntent := resolveOpenAIImageIntentHint(c, reqModel, canonicalImageIntentBody, IsImageGenerationIntent)
	if isCodexCLI && codexImageGenerationExplicitToolPolicy == codexImageGenerationExplicitToolPolicyStrip {
		decoded, decodeErr := ensureReqBody()
		if decodeErr != nil {
			return nil, decodeErr
		}
		if stripOpenAIImageGenerationTools(decoded) {
			markDecodedModified()
			logger.LegacyPrintf("service.openai_gateway", "[OpenAI] Stripped /responses image_generation tool for Codex client by account policy")
		}
		imageIntent = IsImageGenerationIntentMap(openAIResponsesEndpoint, reqModel, decoded)
	} else {
		imageIntent = canonicalImageIntent
	}
	if imageIntent && !imageGenerationAllowed {
		MarkOpsClientBusinessLimited(c, OpsClientBusinessLimitedReasonLocalFeatureGate)
		c.JSON(http.StatusForbidden, gin.H{"error": gin.H{"type": "permission_error", "message": ImageGenerationPermissionMessage()}})
		return nil, errors.New("image generation disabled for group")
	}

	// W openai_gateway_forward.go:405 requestedModel := reqModel；compact 同账号单次重试按客户端模型解析 fallback。
	requestedModel := reqModel
	billingModel := account.GetMappedModel(reqModel)
	if billingModel != reqModel {
		logger.LegacyPrintf("service.openai_gateway", "[OpenAI] Model mapping applied: %s -> %s (account: %s, isCodexCLI: %v)", reqModel, billingModel, account.Name, isCodexCLI)
		reqModel = billingModel
		markPatchSet("model", billingModel)
	}
	upstreamModel := billingModel
	isCompactRequest := isOpenAIResponsesCompactPath(c)
	compactMapped := false
	if isCompactRequest {
		compactMappedModel := resolveOpenAICompactForwardModel(account, billingModel)
		// W openai_gateway_forward.go:407-410：账号无 compact 规则时使用进程级 gateway.openai_compact_model。
		// 偏差：L 保留既有 resolveOpenAICompactForwardModel（按 billingModel 匹配账号规则）优先，
		// 仅在其未改写模型时补 W 的全局 fallback，避免改变 L 既有账号映射语义。
		if compactMappedModel == billingModel {
			if globalCompactModel := s.resolveOpenAICompactFallbackModel(account, billingModel); globalCompactModel != "" {
				compactMappedModel = globalCompactModel
			}
		}
		if compactMappedModel != "" && compactMappedModel != billingModel {
			compactMapped = true
			upstreamModel = compactMappedModel
			reqModel = compactMappedModel
			markPatchSet("model", compactMappedModel)
			logger.LegacyPrintf("service.openai_gateway", "[OpenAI] Compact model mapping applied: %s -> %s (account: %s, isCodexCLI: %v)", billingModel, compactMappedModel, account.Name, isCodexCLI)
		}
	}
	if !compactMapped {
		modelForNormalize := reqModel
		if modelForNormalize == "" {
			modelForNormalize = requestView.Model
		}
		upstreamModel = normalizeOpenAIModelForUpstream(account, modelForNormalize)
		if upstreamModel != "" && upstreamModel != modelForNormalize {
			logger.LegacyPrintf("service.openai_gateway", "[OpenAI] Upstream model resolved: %s -> %s (account: %s, type: %s, isCodexCLI: %v)", modelForNormalize, upstreamModel, account.Name, account.Type, isCodexCLI)
			reqModel = upstreamModel
			markPatchSet("model", upstreamModel)
		}
	}
	if err := s.validateOpenAICompatEffort(body, upstreamModel); err != nil {
		setOpsUpstreamError(c, http.StatusBadRequest, err.Error(), "")
		c.JSON(http.StatusBadRequest, gin.H{"error": gin.H{"type": "invalid_request_error", "message": err.Error()}})
		return nil, err
	}
	// Choose the prompt after alias resolution.
	preserveCodexPrefix := false
	if account.IsOpenAIOAuth() && !compatMessagesBridge {
		decoded, decodeErr := ensureReqBody()
		if decodeErr != nil {
			return nil, decodeErr
		}
		existing, _ := decoded["instructions"].(string)
		trimmed := strings.TrimSpace(existing)
		validInstructions := codexInstructionsFieldAbsentOrString(decoded)
		preserveCodexPrefix = trimmed == "" && isCodexCLI && !isCompactRequest && validInstructions &&
			!usesCacheableCodexDeveloperPrefix(upstreamModel) && GetOpenAIClientTransport(c) == OpenAIClientTransportHTTP &&
			hasCodexDeveloperPrefix(decoded["input"])
		if !preserveCodexPrefix && (trimmed == "" || trimmed == strings.TrimSpace(openai.DefaultInstructions)) {
			if validInstructions && usesCacheableCodexDeveloperPrefix(upstreamModel) && !isCompactRequest {
				if applyCacheableCodexDefault(decoded, upstreamModel) {
					markDecodedModified()
				}
			} else {
				decoded["instructions"] = defaultCodexSynthInstructions(upstreamModel)
				markDecodedModified()
			}
		}
	}
	// Older Kimi catalogs advertised none. Let K3.1 choose its default when a Responses client echoes it.
	if isKimiK31Model(upstreamModel) {
		if requestView.ReasoningEffort == "none" {
			markPatchDelete("reasoning.effort")
		}
		if requestView.ReasoningEffortTop == "none" {
			markPatchDelete("reasoning_effort")
		}
	}
	if rawEffort := requestView.ReasoningEffort; rawEffort != "" {
		if normalizedEffort, changed := normalizeOpenAIReasoningEffortForUpstream(rawEffort, upstreamModel); changed {
			markPatchSet("reasoning.effort", normalizedEffort)
			logger.LegacyPrintf("service.openai_gateway", "[OpenAI] Normalized reasoning.effort: %s -> %s (model: %s, account: %s)", rawEffort, normalizedEffort, upstreamModel, account.Name)
		}
	}

	imageIntent = imageIntent || IsImageGenerationIntent(openAIResponsesEndpoint, reqModel, nil) || isOpenAIImageGenerationModel(upstreamModel)
	if imageIntent && !imageGenerationAllowed {
		MarkOpsClientBusinessLimited(c, OpsClientBusinessLimitedReasonLocalFeatureGate)
		c.JSON(http.StatusForbidden, gin.H{"error": gin.H{"type": "permission_error", "message": ImageGenerationPermissionMessage()}})
		return nil, errors.New("image generation disabled for group")
	}

	// /responses/compact 是会话压缩请求：上游不接受 tool_choice（400 unknown_parameter），
	// 注入 image_generation 工具也没有意义，整块豁免。
	if imageGenerationAllowed && !isCompactRequest && (codexImageGenerationBridgeEnabled || isOpenAIImageGenerationModel(requestView.Model) || openAIRequestBodyImageGenerationToolNeedsNormalization(body) || isOpenAIImageGenerationModel(upstreamModel)) {
		decoded, decodeErr := ensureReqBody()
		if decodeErr != nil {
			return nil, decodeErr
		}
		if codexImageGenerationBridgeEnabled && ensureOpenAIResponsesImageGenerationTool(decoded) {
			markDecodedModified()
			logger.LegacyPrintf("service.openai_gateway", "[OpenAI] Injected /responses image_generation tool for Codex client")
		}
		if codexImageGenerationBridgeEnabled && ensureOpenAIResponsesImageGenerationToolChoiceAuto(decoded) {
			markDecodedModified()
			logger.LegacyPrintf("service.openai_gateway", "[OpenAI] Set /responses image_generation tool_choice=auto for Codex client")
		}
		if normalizeOpenAIResponsesImageGenerationTools(decoded) {
			markDecodedModified()
			logger.LegacyPrintf("service.openai_gateway", "[OpenAI] Normalized /responses image_generation tool payload")
		}
		if normalizeOpenAIResponsesImageOnlyModel(decoded) {
			markDecodedModified()
			if model, ok := decoded["model"].(string); ok {
				upstreamModel = strings.TrimSpace(model)
			}
			logger.LegacyPrintf("service.openai_gateway", "[OpenAI] Normalized /responses image-only model request inbound_model=%s image_model=%s upstream_model=%s", requestView.Model, billingModel, upstreamModel)
		}
		if err := validateOpenAIResponsesImageModel(decoded, upstreamModel); err != nil {
			setOpsUpstreamError(c, http.StatusBadRequest, err.Error(), "")
			c.JSON(http.StatusBadRequest, gin.H{"error": gin.H{"type": "invalid_request_error", "message": err.Error(), "param": "model"}})
			return nil, err
		}
		if hasOpenAIImageGenerationTool(decoded) {
			imageIntent = true
			logger.LegacyPrintf("service.openai_gateway", "[OpenAI] /responses image_generation request inbound_model=%s mapped_model=%s account_type=%s", requestView.Model, upstreamModel, account.Type)
		}
		if codexImageGenerationBridgeEnabled && applyCodexImageGenerationBridgeInstructions(decoded) {
			markDecodedModified()
			logger.LegacyPrintf("service.openai_gateway", "[OpenAI] Added Codex image_generation bridge instructions")
		}
	} else if imageGenerationAllowed && imageIntent && openAIRequestBodyHasImageGenerationDeclaration(body) {
		// 完整 image_generation tool 只做 raw 计费读取，校验/桥接/旧字段迁移命中时才展开大 input map。
		logger.LegacyPrintf("service.openai_gateway", "[OpenAI] /responses image_generation request inbound_model=%s mapped_model=%s account_type=%s", requestView.Model, upstreamModel, account.Type)
	}

	if isCodexSparkModel(upstreamModel) && openAIRequestBodyMayContainImageInput(body) {
		decoded, decodeErr := ensureReqBody()
		if decodeErr != nil {
			return nil, decodeErr
		}
		if err := validateCodexSparkInput(decoded, upstreamModel); err != nil {
			setOpsUpstreamError(c, http.StatusBadRequest, err.Error(), "")
			c.JSON(http.StatusBadRequest, gin.H{"error": gin.H{"type": "invalid_request_error", "message": err.Error(), "param": "input"}})
			return nil, err
		}
	}

	// gpt-5.3-codex-spark also rejects the image_generation tool (HTTP 400,
	// param=tools). Strip it here so both APIKey and OAuth /responses paths are
	// covered regardless of the image-generation feature gate.
	if isCodexSparkModel(upstreamModel) && openAIRequestBodyHasImageGenerationDeclaration(body) {
		decoded, decodeErr := ensureReqBody()
		if decodeErr != nil {
			return nil, decodeErr
		}
		if stripCodexSparkImageGenerationTools(decoded) {
			markDecodedModified()
		}
	}

	if account.Type == AccountTypeOAuth {
		decoded, decodeErr := ensureReqBody()
		if decodeErr != nil {
			return nil, decodeErr
		}
		opts := codexForwardOAuthOptions(isCodexCLI, isCompactRequest, responsesLite, compatMessagesBridge, preserveCodexPrefix, wsDecision.Transport)
		opts.OmitPromotedSystemMessagesFromInput = omitPromotedResponsesSystemText(requestView.TextFormatType, decoded)
		codexResult, preparedIDs, prepareErr := s.prepareOpenAIForwardOAuthRequest(c, account, decoded, opts)
		if prepareErr != nil {
			return nil, prepareErr
		}
		// 参照 W openai_gateway_forward.go:554-558。
		if codexResult.Error != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": gin.H{"type": "invalid_request_error", "message": codexResult.Error.Error()}})
			return nil, codexResult.Error
		}
		setCodexToolNameReverse(c, codexResult.ToolNameReverse)
		fingerprintIDs = preparedIDs
		if codexResult.Modified {
			markDecodedModified()
		}
		if codexResult.NormalizedModel != "" {
			upstreamModel = codexResult.NormalizedModel
		}
		if codexResult.PromptCacheKey != "" {
			promptCacheKey = codexResult.PromptCacheKey
		}
		if fingerprintIDs != nil && fingerprintIDs.fullSimulation {
			promptCacheKey = fingerprintIDs.promptCacheKey
		}
	}
	if !SupportsVerbosity(upstreamModel) && requestView.HasTextVerbosity {
		markPatchDelete("text.verbosity")
	}

	if !isCodexCLI {
		maxOutputTokens := requestView.MaxOutputTokens
		if maxOutputTokens.Exists() {
			switch account.Platform {
			case PlatformOpenAI, PlatformDeepseek, PlatformOllamaCloud:
				// Preserve Responses-native output limits unless the selected upstream
				// explicitly rejects the field in the bounded HTTP retry loop below.
				// Ollama Cloud over-cap values are clamped after this switch.
			case PlatformAnthropic:
				decoded, decodeErr := ensureReqBody()
				if decodeErr != nil {
					return nil, decodeErr
				}
				delete(decoded, "max_output_tokens")
				if _, hasMaxTokens := decoded["max_tokens"]; !hasMaxTokens {
					decoded["max_tokens"] = maxOutputTokens.Value()
				}
				markDecodedModified()
			case PlatformGemini:
				markPatchDelete("max_output_tokens")
			default:
				markPatchDelete("max_output_tokens")
			}
		}
		// /v1/responses 的规范输出上限字段是 max_output_tokens；部分客户端仍按
		// Chat Completions 习惯发送 max_tokens，兼容 Responses 上游会拒绝该字段（#4417）。
		// 仅对 OpenAI 平台归一化：Anthropic 合法使用 max_tokens，其 max_output_tokens
		// 反向转换已在上方 switch 中处理。
		if account.Platform == PlatformOpenAI {
			if maxTokens := requestView.MaxTokens; maxTokens.Exists() {
				// OAuth preparation has already removed unsupported output limits.
				if account.Type != AccountTypeOAuth && !maxOutputTokens.Exists() {
					markPatchSet("max_output_tokens", maxTokens.Value())
				}
				markPatchDelete("max_tokens")
			}
		}
		if requestView.HasMaxCompletionTokens && (account.Type == AccountTypeAPIKey || account.Platform != PlatformOpenAI) {
			markPatchDelete("max_completion_tokens")
		}
		if requestView.HasPromptCacheRetention {
			markPatchDelete("prompt_cache_retention")
		}
		if requestView.HasSafetyIdentifier {
			markPatchDelete("safety_identifier")
		}
		if requestView.HasPromptCacheOptions {
			markPatchDelete("prompt_cache_options")
		}
	}
	// Ollama Cloud（实际 Responses 上游为 ollama.com）输出上限 clamp：对 Codex 与
	// 非 Codex 客户端一律执行（真实 Codex 客户端同样会带超限 max_output_tokens 被
	// ollama.com 以 400 拒绝）。在 `!isCodexCLI` 归一化块之后独立调用：非 Codex 时
	// 位于平台字段归一化之后，不跳过原有平台 switch（patch 按追加顺序应用，set 在
	// 先前的 delete/set 之后生效）；Codex 请求不做归一化，直接按 body 现值判定。
	// 生效值来自 max_tokens（无 max_output_tokens 的非 openai 平台）时，
	// markPatchDelete("max_tokens") 与第 601 行一样按追加顺序在 set 之后应用。
	if clampedCap, ok, sourceField := ollamaCloudResponsesMaxOutputTokensClamp(account, upstreamModel, body); ok {
		markPatchSet("max_output_tokens", clampedCap)
		if sourceField == "max_tokens" {
			markPatchDelete("max_tokens")
		}
	}
	if codexContinuationRequiresExactConnection(c) && wsDecision.Transport != OpenAIUpstreamTransportResponsesWebsocketV2 {
		return nil, newCodexContinuationTerminalError(
			"Codex incremental continuation requires its original upstream WebSocket connection",
			nil,
		)
	}
	if wsDecision.Transport != OpenAIUpstreamTransportResponsesWebsocketV2 &&
		requestView.HasPreviousResponseID && !codexContinuationRecoveryForbidden(c) {
		markPatchDelete("previous_response_id")
	}
	dropPreviousResponseID := wsDecision.Transport != OpenAIUpstreamTransportResponsesWebsocketV2 && !codexContinuationRecoveryForbidden(c)
	needsOrphanCleanup := openAIResponsesInputMayNeedOrphanCleanup(body)
	// The precheck intentionally skips bodies that still carry a continuation
	// anchor. When this HTTP path is about to remove that anchor, inspect the
	// input anyway so orphan outputs do not survive the final rewrite.
	if !needsOrphanCleanup && dropPreviousResponseID && requestView.Input.IsArray() {
		needsOrphanCleanup = true
	}
	if account.IsOpenAIOAuthLike() && needsOrphanCleanup {
		decoded, decodeErr := ensureReqBody()
		if decodeErr != nil {
			return nil, decodeErr
		}
		hasPreviousResponseID := strings.TrimSpace(firstNonEmptyString(decoded["previous_response_id"])) != ""
		// The patch above is delayed until all request rewrites are applied. If
		// this HTTP path will drop the continuation anchor, orphan outputs must
		// be evaluated against that final shape rather than the raw input.
		if dropPreviousResponseID {
			hasPreviousResponseID = false
		}
		if input, ok := decoded["input"].([]any); ok && sanitizeOpenAIResponsesOrphanToolOutputs(
			decoded,
			input,
			hasPreviousResponseID,
		) {
			markDecodedModified()
		}
	}
	// 移植自 W openai_gateway_forward.go:728-736：输入文本截断（no-op shell 与 W 一致）。
	if reqBody != nil || openAIResponsesInputMayNeedTruncation(body) {
		decoded, decodeErr := ensureReqBody()
		if decodeErr != nil {
			return nil, decodeErr
		}
		if truncateOpenAIResponsesInputText(decoded) {
			markDecodedModified()
		}
	}
	if openAIRequestBodyMayContainEmptyBase64InputImage(body) {
		decoded, decodeErr := ensureReqBody()
		if decodeErr != nil {
			return nil, decodeErr
		}
		if sanitizeEmptyBase64InputImagesInOpenAIRequestBodyMap(decoded) {
			markDecodedModified()
		}
	}

	rawTier := requestView.ServiceTier
	if forcedTier := openAIGroupForcedServiceTier(ctx, account, upstreamModel); forcedTier != "" {
		rawTier = forcedTier
		if requestView.ServiceTier != forcedTier {
			markPatchSet("service_tier", forcedTier)
		}
	}
	if rawTier != "" {
		if normTier := normalizedOpenAIServiceTierValue(rawTier); normTier != "" {
			action, errMsg := s.evaluateOpenAIFastPolicy(ctx, account, upstreamModel, normTier)
			switch action {
			case BetaPolicyActionBlock:
				msg := errMsg
				if msg == "" {
					msg = fmt.Sprintf("openai service_tier=%s is not allowed for model %s", normTier, upstreamModel)
				}
				blocked := &OpenAIFastBlockedError{Message: msg}
				writeOpenAIFastPolicyBlockedResponse(c, blocked)
				return nil, blocked
			case BetaPolicyActionFilter:
				markPatchDelete("service_tier")
			case OpenAIFastPolicyActionForcePriority:
				if rawTier != OpenAIFastTierPriority {
					markPatchSet("service_tier", OpenAIFastTierPriority)
				}
			default:
				if normTier != rawTier {
					markPatchSet("service_tier", normTier)
				}
			}
		}
	} else if s.shouldForceOpenAIFastPriorityForMissingTier(ctx, account, upstreamModel) {
		markPatchSet("service_tier", OpenAIFastTierPriority)
	}

	if bodyModified {
		if requestView.HasPatches() {
			if patchedBody, patchErr := requestView.ApplyPatches(); patchErr == nil {
				body = patchedBody
				requestView = newOpenAIRequestView(body)
				reqBody = nil
				bodyModified = false
			}
		}
		if bodyModified {
			decoded, decodeErr := ensureReqBody()
			if decodeErr != nil {
				return nil, decodeErr
			}
			var marshalErr error
			body, marshalErr = marshalOpenAIUpstreamJSON(decoded)
			if marshalErr != nil {
				return nil, fmt.Errorf("serialize request body: %w", marshalErr)
			}
			requestView = newOpenAIRequestView(body)
		}
	}
	if cappedBody, changed, policyErr := enforceOpenAIGPT63PersistentCeilingFromContext(ctx, account, upstreamModel, body); policyErr != nil {
		if IsReasoningEffortPolicyDenied(policyErr) {
			writeOpenAIReasoningEffortPolicyDeniedResponse(c, policyErr)
		}
		return nil, policyErr
	} else if changed {
		body = cappedBody
		requestView = newOpenAIRequestView(body)
		reqBody = nil
	}
	// Run after orphan-output filtering and all request-map rebuilds so a
	// compaction trigger cannot remain ahead of surviving history items.
	if normalizedBody, changed, normalizeErr := normalizeCompactionTriggerInputOrderValidated(body, bodyValidated); normalizeErr != nil {
		return nil, fmt.Errorf("normalize compaction trigger order: %w", normalizeErr)
	} else if changed {
		body = normalizedBody
		requestView = newOpenAIRequestView(body)
		reqBody = nil
	}
	s.observeOpenAIRequestIntegrity(ctx, c, account, integrityOriginalBody, body, "http")
	// 逐字移植自 W openai_gateway_forward.go:764-782：
	// 剥离本会话已被上游判定失效的加密项（invalid_encrypted_content lineage），
	// 阻断同一失效密文随客户端历史在每一轮重复触发"被拒→剥离→重试/重连"。
	// lineage 会话键统一按进场形态的 body 派生：后续重试可能改写 body，
	// 延迟计算会与下一请求的进场键漂移。
	// 偏差：L 在请求完整性观测之后执行，确保观测的是客户端改写后的进场 body，与 W 的位置（body 归一化完成后）等价。
	lineageGroupID := getOpenAIGroupIDFromContext(c)
	lineageEntryBody := body
	lineageSessionHash := ""
	if stateStore := s.getOpenAIWSStateStore(); stateStore != nil && stateStore.HasAnySessionInvalidEncryptedContent() {
		lineageSessionHash = s.GenerateSessionHash(c, body)
		if invalidDigests := stateStore.GetSessionInvalidEncryptedContentDigests(lineageGroupID, lineageSessionHash); len(invalidDigests) > 0 {
			strippedBody, strippedCount := s.stripSessionInvalidEncryptedContentLogged(
				body, invalidDigests, "invalid_encrypted_lineage_strip", account.ID, 0,
			)
			if strippedCount > 0 {
				body = strippedBody
				requestView = newOpenAIRequestView(body)
				reqBody = nil
			}
		}
	}
	imageBillingModel := ""
	imageSizeTier := ""
	imageInputSize := ""
	if imageIntent {
		var imageCfg OpenAIResponsesImageBillingConfig
		var imageCfgErr error
		if reqBody != nil {
			imageCfg, imageCfgErr = resolveOpenAIResponsesImageBillingConfigDetailed(reqBody, billingModel)
		} else {
			imageCfg, imageCfgErr = resolveOpenAIResponsesImageBillingConfigDetailedFromBody(body, billingModel)
		}
		if imageCfgErr != nil {
			setOpsUpstreamError(c, http.StatusBadRequest, imageCfgErr.Error(), "")
			c.JSON(http.StatusBadRequest, gin.H{"error": gin.H{"type": "invalid_request_error", "message": imageCfgErr.Error(), "param": "size"}})
			return nil, imageCfgErr
		}
		imageBillingModel = imageCfg.Model
		imageSizeTier = imageCfg.SizeTier
		imageInputSize = imageCfg.InputSize
	}

	defer s.startOpenAIResponsePreparationKeepalive(ctx, c, account, reqStream)()
	token, _, err := s.GetAccessToken(ctx, account)
	if err != nil {
		return nil, err
	}

	wsPreparedBody, wsDecision := s.prepareWSRouting(ctx, c, account, wsDecision, body, canonicalImageIntentBody)
	// Keep reconnects bounded; size failures may recover once through HTTP.
	if wsDecision.Transport == OpenAIUpstreamTransportResponsesWebsocketV2 {
		// WS 分支需要结构化 payload 与重连恢复，命中后再触发 full-map decode。
		if len(wsPreparedBody) < len(body) {
			body = wsPreparedBody
			requestView = newOpenAIRequestView(body)
			reqBody = nil
		}
		wsReqBody, err := ensureReqBody()
		if err != nil {
			return nil, err
		}
		_, hasPreviousResponseID := wsReqBody["previous_response_id"]
		logOpenAIWSModeDebug(
			"forward_start account_id=%d account_type=%s model=%s stream=%v has_previous_response_id=%v",
			account.ID,
			account.Type,
			upstreamModel,
			reqStream,
			hasPreviousResponseID,
		)
		maxAttempts := openAIWSReconnectRetryLimit + 1
		wsAttempts := 0
		var wsResult *OpenAIForwardResult
		var wsErr error
		wsLastFailureReason := ""
		agentTaskRecoveryTried := false
		wsPrevResponseRecoveryTried := false
		wsInvalidEncryptedContentRecoveryTried := false
		wsAuthRecoveryTried := false
		recoverPrevResponseNotFound := func(attempt int) bool {
			if codexContinuationRecoveryForbidden(c) {
				return false
			}
			if wsPrevResponseRecoveryTried {
				return false
			}
			previousResponseID := openAIWSPayloadString(wsReqBody, "previous_response_id")
			if previousResponseID == "" {
				logOpenAIWSModeInfo(
					"reconnect_prev_response_recovery_skip account_id=%d attempt=%d reason=missing_previous_response_id previous_response_id_present=false",
					account.ID,
					attempt,
				)
				return false
			}
			if HasFunctionCallOutput(wsReqBody) {
				logOpenAIWSModeInfo(
					"reconnect_prev_response_recovery_skip account_id=%d attempt=%d reason=has_function_call_output previous_response_id_present=true",
					account.ID,
					attempt,
				)
				return false
			}
			delete(wsReqBody, "previous_response_id")
			wsPrevResponseRecoveryTried = true
			logOpenAIWSModeInfo(
				"reconnect_prev_response_recovery account_id=%d attempt=%d action=drop_previous_response_id retry=1 previous_response_id=%s previous_response_id_kind=%s",
				account.ID,
				attempt,
				truncateOpenAIWSLogValue(previousResponseID, openAIWSIDValueMaxLen),
				normalizeOpenAIWSLogValue(ClassifyOpenAIPreviousResponseIDKind(previousResponseID)),
			)
			return true
		}
		recoverInvalidEncryptedContent := func(attempt int) bool {
			if codexContinuationRecoveryForbidden(c) {
				return false
			}
			if wsInvalidEncryptedContentRecoveryTried {
				return false
			}
			// W openai_gateway_forward.go:871-874：写入 lineage 后，同一失效密文在后续 turn 进场时被预剥离，
			// 不再重复触发上游拒绝与重连。摘要取自进场形态的 body。
			invalidDigests := collectOpenAIEncryptedContentDigestsRaw(lineageEntryBody)
			removedReasoningItems := trimOpenAIEncryptedReasoningItems(wsReqBody)
			if !removedReasoningItems {
				logOpenAIWSModeInfo(
					"reconnect_invalid_encrypted_content_recovery_skip account_id=%d attempt=%d reason=missing_encrypted_reasoning_items",
					account.ID,
					attempt,
				)
				return false
			}
			// W openai_gateway_forward.go:884-889。
			if len(invalidDigests) > 0 {
				if lineageSessionHash == "" {
					lineageSessionHash = s.GenerateSessionHash(c, lineageEntryBody)
				}
				s.markOpenAIWSInvalidEncryptedContentLineage(lineageGroupID, lineageSessionHash, invalidDigests)
			}
			previousResponseID := openAIWSPayloadString(wsReqBody, "previous_response_id")
			hasFunctionCallOutput := HasFunctionCallOutput(wsReqBody)
			if previousResponseID != "" && !hasFunctionCallOutput {
				delete(wsReqBody, "previous_response_id")
			}
			wsInvalidEncryptedContentRecoveryTried = true
			logOpenAIWSModeInfo(
				"reconnect_invalid_encrypted_content_recovery account_id=%d attempt=%d action=drop_encrypted_reasoning_items retry=1 previous_response_id_present=%v previous_response_id=%s previous_response_id_kind=%s has_function_call_output=%v dropped_previous_response_id=%v",
				account.ID,
				attempt,
				previousResponseID != "",
				truncateOpenAIWSLogValue(previousResponseID, openAIWSIDValueMaxLen),
				normalizeOpenAIWSLogValue(ClassifyOpenAIPreviousResponseIDKind(previousResponseID)),
				hasFunctionCallOutput,
				previousResponseID != "" && !hasFunctionCallOutput,
			)
			return true
		}
		retryBudget := s.openAIWSRetryTotalBudget()
		retryStartedAt := time.Now()
	wsRetryLoop:
		for attempt := 1; attempt <= maxAttempts; attempt++ {
			wsAttempts = attempt
			wsResult, wsErr = s.forwardOpenAIWSV2(
				ctx,
				c,
				account,
				wsReqBody,
				token,
				wsDecision,
				isCodexCLI,
				reqStream,
				originalModel,
				upstreamModel,
				startTime,
				attempt,
				wsLastFailureReason,
				&agentTaskRecoveryTried,
				fingerprintIDs,
				!wsAuthRecoveryTried,
				wsExecutionScope,
			)
			if wsErr == nil || (wsResult != nil && wsResult.ClientDisconnect) {
				break
			}
			var denied *UpstreamFailoverError
			if errors.As(wsErr, &denied) && denied.Reason == OpenAIWorkspaceIPDeniedReason {
				return nil, denied
			}
			var wsAuthRecovered *openAIWSAuthRecoveredError
			if errors.As(wsErr, &wsAuthRecovered) {
				wsAuthRecoveryTried = true
				token, _, err = s.GetAccessToken(ctx, account)
				if err != nil {
					return nil, err
				}
				continue
			}
			if !wsAuthRecoveryTried && s.openAITokenProvider != nil && isOpenAIWSDialAuthRecoveryCandidate(wsErr, account) {
				wsAuthRecoveryTried = true
				if refreshedToken, refreshErr := s.tryRefreshOpenAIRequestToken(ctx, c, account, "ws_handshake"); refreshErr != nil {
					return nil, refreshErr
				} else if refreshedToken != "" {
					token = refreshedToken
					continue
				}
			}
			var wsFailoverErr *UpstreamFailoverError
			if errors.As(wsErr, &wsFailoverErr) && (wsFailoverErr.SafeToFailoverAfterWrite || isOpenAIOAuthPrincipalChangedError(wsErr)) {
				return nil, wsFailoverErr
			}
			if c != nil && c.Writer != nil && c.Writer.Written() {
				break
			}
			var continuationTerminal *CodexContinuationTerminalError
			if errors.As(wsErr, &continuationTerminal) {
				return nil, continuationTerminal
			}
			var taskRecoveredErr *agentIdentityTaskRecoveredError
			if errors.As(wsErr, &taskRecoveredErr) {
				continue
			}

			reason, retryable := classifyOpenAIWSReconnectReason(wsErr)
			if reason == "invalid_encrypted_content" {
				s.markCodexContinuationExternalOnInvalidEncryptedContent(ctx, c)
			}
			if codexContinuationRecoveryForbidden(c) {
				return nil, newCodexContinuationTerminalError(
					"Codex incremental continuation lost its required upstream connection",
					wsErr,
				)
			}
			if reason != "" {
				wsLastFailureReason = reason
			}
			if reason == openAIWSPrewarmContinuationClosedReason {
				// The upstream accepted the prewarm and closed its continuation.
				// Resend the full request without prewarm on the next attempt.
				ctx = withOpenAIWSCodexPrewarmContinuationAbandoned(ctx)
			}
			// previous_response_not_found 说明续链锚点不可用：
			// 对非 function_call_output 场景，允许一次“去掉 previous_response_id 后重放”。
			if reason == "previous_response_not_found" && recoverPrevResponseNotFound(attempt) {
				continue
			}
			if reason == "invalid_encrypted_content" && recoverInvalidEncryptedContent(attempt) {
				continue
			}
			if retryable && attempt < maxAttempts {
				backoff := s.openAIWSRetryBackoff(attempt)
				if retryBudget > 0 && time.Since(retryStartedAt)+backoff > retryBudget {
					s.recordOpenAIWSRetryExhausted()
					logOpenAIWSModeInfo(
						"reconnect_budget_exhausted account_id=%d attempts=%d max_retries=%d reason=%s elapsed_ms=%d budget_ms=%d",
						account.ID,
						attempt,
						openAIWSReconnectRetryLimit,
						normalizeOpenAIWSLogValue(reason),
						time.Since(retryStartedAt).Milliseconds(),
						retryBudget.Milliseconds(),
					)
					break
				}
				s.recordOpenAIWSRetryAttempt(backoff)
				logOpenAIWSModeInfo(
					"reconnect_retry account_id=%d retry=%d max_retries=%d reason=%s backoff_ms=%d",
					account.ID,
					attempt,
					openAIWSReconnectRetryLimit,
					normalizeOpenAIWSLogValue(reason),
					backoff.Milliseconds(),
				)
				if backoff > 0 {
					timer := time.NewTimer(backoff)
					select {
					case <-ctx.Done():
						if !timer.Stop() {
							<-timer.C
						}
						wsErr = wrapOpenAIWSFallback("retry_backoff_canceled", ctx.Err())
						break wsRetryLoop
					case <-timer.C:
					}
				}
				continue
			}
			if retryable {
				s.recordOpenAIWSRetryExhausted()
				logOpenAIWSModeInfo(
					"reconnect_exhausted account_id=%d attempts=%d max_retries=%d reason=%s",
					account.ID,
					attempt,
					openAIWSReconnectRetryLimit,
					normalizeOpenAIWSLogValue(reason),
				)
			} else if reason != "" {
				s.recordOpenAIWSNonRetryableFastFallback()
				logOpenAIWSModeInfo(
					"reconnect_stop account_id=%d attempt=%d reason=%s",
					account.ID,
					attempt,
					normalizeOpenAIWSLogValue(reason),
				)
			}
			break
		}
		if wsErr == nil || (wsResult != nil && wsResult.ClientDisconnect) {
			wsResult.UpstreamModel = upstreamModel
			if wsResult.BillingModel == "" {
				wsResult.BillingModel = billingModel
			}
			if wsResult.ImageCount > 0 {
				wsResult.ImageSize = imageSizeTier
				wsResult.ImageInputSize = imageInputSize
				wsResult.BillingModel = imageBillingModel
			}
			if wsErr != nil {
				return wsResult, wsErr
			}
			s.clearOpenAIWSFallbackCooling(account.ID)
			firstTokenMs := int64(0)
			hasFirstTokenMs := wsResult != nil && wsResult.FirstTokenMs != nil
			if hasFirstTokenMs {
				firstTokenMs = int64(*wsResult.FirstTokenMs)
			}
			requestID := ""
			if wsResult != nil {
				requestID = strings.TrimSpace(wsResult.RequestID)
			}
			logOpenAIWSModeDebug(
				"forward_succeeded account_id=%d request_id=%s stream=%v has_first_token_ms=%v first_token_ms=%d ws_attempts=%d",
				account.ID,
				requestID,
				reqStream,
				hasFirstTokenMs,
				firstTokenMs,
				wsAttempts,
			)
			return wsResult, nil
		}
		// Keepalive comments may already have committed HTTP 200, but they are not
		// semantic output and must not prevent a replay-safe WS-to-HTTP fallback.
		canReplayThroughHTTP := !openAIStreamClientOutputStarted(c, false)

		if canReplayThroughHTTP && !codexContinuationRecoveryForbidden(c) && s.prepareOpenAIWSHTTPFallback(ctx, c, account, wsErr, body, canonicalImageIntentBody) {
			wsDecision = openAIWSHTTPDecision("ws_fallback_http_sse")
			// Discard prewarm mutations; HTTP must replay the immutable full body.
			reqBody = nil
			requestView = newOpenAIRequestView(body)
		} else {
			if canReplayThroughHTTP {
				if _, retryable := classifyOpenAIWSReconnectReason(wsErr); retryable {
					return nil, s.newOpenAIWSReconnectFailoverError(c, account, wsErr)
				}
			}
			if authFailover := s.newOpenAIWSDialAuthFailover(ctx, account, upstreamModel, wsErr); authFailover != nil {
				return nil, authFailover
			}
			s.writeOpenAIWSFallbackErrorResponse(c, account, wsErr)
			return nil, wsErr
		}
	}

	return s.forwardPreparedResponsesHTTP(ctx, c, account, preparedResponsesHTTP{
		body:                     body,
		canonicalImageIntentBody: canonicalImageIntentBody,
		lineageEntryBody:         lineageEntryBody,
		reqModel:                 reqModel,
		originalModel:            originalModel,
		upstreamModel:            upstreamModel,
		billingModel:             billingModel,
		requestedModel:           requestedModel,
		imageBillingModel:        imageBillingModel,
		imageSizeTier:            imageSizeTier,
		imageInputSize:           imageInputSize,
		lineageSessionHash:       lineageSessionHash,
		token:                    token,
		promptCacheKey:           promptCacheKey,
		distillation:             distillation,
		reqStream:                reqStream,
		isCodexCLI:               isCodexCLI,
		startTime:                startTime,
		requestView:              requestView,
		fingerprintIDs:           fingerprintIDs,
		lineageGroupID:           lineageGroupID,
		reqBody:                  reqBody,
	})
}
