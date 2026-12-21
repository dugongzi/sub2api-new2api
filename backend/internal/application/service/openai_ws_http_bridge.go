package service

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/DR-lin-eng/sub2api-no2api/internal/platform/config"
	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/openaitiming"
	"github.com/gin-gonic/gin"
	"github.com/tidwall/gjson"
)

const (
	openAIWSClientReadLimitBytesDefault     int64 = 64 * 1024 * 1024
	openAIWSHTTPBridgeThresholdBytesDefault int64 = 15 * 1024 * 1024
	openAIWSHTTPBridgeErrorBodyLimitBytes         = 64 * 1024
	openAIWSAccountFailoverReplayMaxItems         = 512
	openAIWSAccountFailoverReplayMaxBytes         = 2 * 1024 * 1024
)

// ResolveOpenAIWSClientFirstMessageTimeout returns the effective client ingress deadline.
func ResolveOpenAIWSClientFirstMessageTimeout(cfg *config.Config) time.Duration {
	seconds := config.DefaultOpenAIWSClientFirstMessageTimeoutSeconds
	if cfg != nil && cfg.Gateway.OpenAIWS.ClientFirstMessageTimeoutSeconds > 0 {
		seconds = cfg.Gateway.OpenAIWS.ClientFirstMessageTimeoutSeconds
	}
	return time.Duration(seconds) * time.Second
}

func ResolveOpenAIWSClientReadLimitBytes(cfg *config.Config) int64 {
	if cfg == nil || cfg.Gateway.OpenAIWS.ClientReadLimitBytes <= 0 {
		return openAIWSClientReadLimitBytesDefault
	}
	return cfg.Gateway.OpenAIWS.ClientReadLimitBytes
}

func (s *OpenAIGatewayService) openAIWSHTTPBridgeEnabled() bool {
	return s != nil && s.cfg != nil && s.cfg.Gateway.OpenAIWS.HTTPBridgeEnabled
}

func (s *OpenAIGatewayService) shouldBridgeOpenAIWSHTTP(account *Account, payload []byte, previousResponseID string) bool {
	if account != nil && account.Platform == PlatformGrok {
		return true
	}
	if strings.TrimSpace(previousResponseID) != "" {
		return false
	}
	return s.shouldRouteOpenAIWSHTTPPayload(account, payload) && openAIWSHTTPFullInputBody(payload)
}

func (s *OpenAIGatewayService) shouldBridgeOpenAIWSPassthroughFirstMessage(account *Account, payload []byte) bool {
	if account != nil && account.Platform == PlatformGrok {
		return true
	}
	if !s.shouldRouteOpenAIWSHTTPPayload(account, payload) {
		return false
	}
	if !json.Valid(payload) {
		return false
	}

	i := skipOpenAIWSJSONSpace(payload, 0)
	if i >= len(payload) || payload[i] != '{' {
		return false
	}
	i++
	eventType := "response.create"
	previousResponseID := ""
	typeSeen, previousResponseIDSeen := false, false
	for {
		i = skipOpenAIWSJSONSpace(payload, i)
		if i >= len(payload) || payload[i] == '}' {
			break
		}
		keyStart := i
		keyEnd := scanOpenAIWSJSONString(payload, keyStart)
		i = skipOpenAIWSJSONSpace(payload, keyEnd)
		if i >= len(payload) || payload[i] != ':' {
			return false
		}
		i = skipOpenAIWSJSONSpace(payload, i+1)
		valueStart := i
		i = skipOpenAIWSJSONValue(payload, i)

		key := ""
		if keyEnd-keyStart <= 128 {
			_ = json.Unmarshal(payload[keyStart:keyEnd], &key)
		}
		switch key {
		case "type":
			if typeSeen {
				return false
			}
			typeSeen = true
			var value *string
			if err := json.Unmarshal(payload[valueStart:i], &value); err != nil {
				return false
			}
			if value == nil || strings.TrimSpace(*value) == "" {
				eventType = "response.create"
			} else {
				eventType = strings.TrimSpace(*value)
			}
		case "previous_response_id":
			if previousResponseIDSeen {
				return false
			}
			previousResponseIDSeen = true
			var value *string
			if err := json.Unmarshal(payload[valueStart:i], &value); err != nil {
				return false
			}
			if value != nil {
				previousResponseID = strings.TrimSpace(*value)
			}
		}
		i = skipOpenAIWSJSONSpace(payload, i)
		if i < len(payload) && payload[i] == ',' {
			i++
		}
	}
	return eventType == "response.create" && previousResponseID == "" && openAIWSHTTPFullInputBody(payload)
}

func skipOpenAIWSJSONSpace(payload []byte, i int) int {
	for i < len(payload) {
		switch payload[i] {
		case ' ', '\t', '\r', '\n':
			i++
		default:
			return i
		}
	}
	return i
}

func scanOpenAIWSJSONString(payload []byte, i int) int {
	for i++; i < len(payload); i++ {
		switch payload[i] {
		case '\\':
			i++
		case '"':
			return i + 1
		}
	}
	return len(payload)
}

func skipOpenAIWSJSONValue(payload []byte, i int) int {
	if i >= len(payload) {
		return i
	}
	if payload[i] == '"' {
		return scanOpenAIWSJSONString(payload, i)
	}
	if payload[i] != '{' && payload[i] != '[' {
		for i < len(payload) && payload[i] != ',' && payload[i] != '}' {
			i++
		}
		return i
	}
	depth := 0
	for ; i < len(payload); i++ {
		switch payload[i] {
		case '"':
			i = scanOpenAIWSJSONString(payload, i) - 1
		case '{', '[':
			depth++
		case '}', ']':
			depth--
			if depth == 0 {
				return i + 1
			}
		}
	}
	return len(payload)
}

func prepareOpenAIWSHTTPBridgeBody(payload []byte) ([]byte, error) {
	var body map[string]any
	if err := json.Unmarshal(payload, &body); err != nil {
		return nil, err
	}
	if body == nil {
		return nil, errors.New("response.create payload must be a JSON object")
	}
	delete(body, "type")
	delete(body, "generate")
	delete(body, "previous_response_id")
	body["stream"] = true
	return json.Marshal(body)
}

type openAIWSToolCallReplayCollector struct {
	items        []json.RawMessage
	seen         map[string]struct{}
	allItems     []json.RawMessage
	allSeen      map[string]struct{}
	allBytes     int
	allTruncated bool
	reserve      func(int) bool
	disabled     bool
	overflow     bool
}

func (c *openAIWSToolCallReplayCollector) AddEvent(eventType string, message []byte) {
	if c.disabled || c.overflow {
		return
	}
	forEachOpenAIWSReplayOutputItem(eventType, message, func(item gjson.Result) bool {
		c.addAllItem(item)
		if !c.overflow {
			c.addItem(item)
		}
		if c.overflow {
			c.items, c.allItems, c.seen, c.allSeen = nil, nil, nil, nil
		}
		return !c.overflow
	})
	if !c.allTruncated && len(c.allItems) > 1 && (eventType == "response.completed" || eventType == "response.done") {
		output := gjson.GetBytes(message, "response.output")
		if output.IsArray() && output.Get("#").Int() == int64(len(c.allItems)) {
			byKey := make(map[string]json.RawMessage, len(c.allItems))
			for _, item := range c.allItems {
				byKey[openAIWSRetryItemKey(gjson.ParseBytes(item))] = item
			}
			ordered := make([]json.RawMessage, 0, len(c.allItems))
			output.ForEach(func(_, item gjson.Result) bool {
				key := openAIWSRetryItemKey(item)
				raw, ok := byKey[key]
				if !ok {
					return false
				}
				delete(byKey, key)
				ordered = append(ordered, raw)
				return true
			})
			if len(ordered) == len(c.allItems) {
				c.allItems = ordered
			}
		}
	}
}

func openAIWSRetryItemKey(item gjson.Result) string {
	if id := strings.TrimSpace(item.Get("id").Str); id != "" {
		return id
	}
	if id := strings.TrimSpace(item.Get("call_id").Str); id != "" {
		return id
	}
	return strings.TrimSpace(item.Raw)
}

func forEachOpenAIWSReplayOutputItem(eventType string, message []byte, add func(gjson.Result) bool) {
	body := openAIWSPayloadStringView(message)
	switch strings.TrimSpace(eventType) {
	case "response.output_item.done":
		add(gjson.Get(body, "item"))
	case "response.completed", "response.done":
		output := gjson.Get(body, "response.output")
		if output.IsArray() {
			output.ForEach(func(_, item gjson.Result) bool {
				return add(item)
			})
		}
	}
}

func (c *openAIWSToolCallReplayCollector) Items() []json.RawMessage {
	return slices.Clone(c.items)
}

func (c *openAIWSToolCallReplayCollector) AllItems() []json.RawMessage {
	if c == nil || c.allTruncated {
		return nil
	}
	return slices.Clone(c.allItems)
}

func (c *openAIWSToolCallReplayCollector) addAllItem(item gjson.Result) {
	if !item.Exists() || item.Type != gjson.JSON {
		return
	}
	raw := strings.TrimSpace(item.Raw)
	if raw == "" || !strings.HasPrefix(raw, "{") || strings.TrimSpace(item.Get("type").String()) == "" {
		return
	}
	if c.allTruncated || len(c.allItems) >= openAIWSAccountFailoverReplayMaxItems || c.allBytes+len(raw) > openAIWSAccountFailoverReplayMaxBytes {
		c.allTruncated = true
		if c.reserve != nil {
			c.overflow = true
		}
		return
	}
	key := strings.TrimSpace(item.Get("id").String())
	if key == "" {
		key = strings.TrimSpace(item.Get("call_id").String())
	}
	if key == "" {
		key = raw
	}
	if c.allSeen == nil {
		c.allSeen = make(map[string]struct{})
	}
	if _, ok := c.allSeen[key]; ok {
		return
	}
	if c.reserve != nil && !c.reserve(len(raw)+responsesWSBridgeHistoryItemOverhead+len(key)) {
		c.overflow = true
		return
	}
	c.allSeen[strings.Clone(key)] = struct{}{}
	c.allItems = append(c.allItems, json.RawMessage(raw))
	c.allBytes += len(raw)
}

func (c *openAIWSToolCallReplayCollector) addItem(item gjson.Result) {
	if !item.Exists() || item.Type != gjson.JSON {
		return
	}
	raw := strings.TrimSpace(item.Raw)
	if raw == "" || !strings.HasPrefix(raw, "{") {
		return
	}
	if !isCodexToolCallContextItemType(item.Get("type").String()) {
		return
	}
	key := strings.TrimSpace(item.Get("id").String())
	if key == "" {
		key = strings.TrimSpace(item.Get("call_id").String())
	}
	if key == "" {
		key = raw
	}
	if c.seen == nil {
		c.seen = make(map[string]struct{})
	}
	if _, ok := c.seen[key]; ok {
		return
	}
	if c.reserve != nil && !c.reserve(len(raw)+responsesWSBridgeHistoryItemOverhead+len(key)) {
		c.overflow = true
		return
	}
	c.seen[strings.Clone(key)] = struct{}{}
	c.items = append(c.items, json.RawMessage(raw))
}

func buildOpenAIWSHTTPBridgeErrorEvent(statusCode int, message string) []byte {
	message = strings.TrimSpace(message)
	if message == "" {
		message = http.StatusText(statusCode)
	}
	if message == "" {
		message = "upstream request failed"
	}
	event := map[string]any{
		"type":            "error",
		"sequence_number": 0,
		"status":          statusCode,
		"error": map[string]any{
			"type":    "upstream_error",
			"message": message,
		},
	}
	body, err := json.Marshal(event)
	if err != nil {
		return []byte(`{"type":"error","sequence_number":0,"error":{"type":"upstream_error","message":"upstream request failed"}}`)
	}
	return body
}

func (s *OpenAIGatewayService) proxyOpenAIWSHTTPBridgeTurn(
	ctx context.Context,
	c *gin.Context,
	account *Account,
	token string,
	payload []byte,
	payloadBytes int,
	originalModel string,
	imageBillingModel string,
	imageSizeTier string,
	imageInputSize string,
	grokCacheIdentity string,
	turn int,
	writeClientMessage func([]byte) error,
) (*OpenAIForwardResult, error) {
	fingerprintIDs := resolveCodexFingerprintIDsFromGinContext(account, c)
	if turn > 1 {
		fingerprintIDs = nextCodexFingerprintTurn(fingerprintIDs)
	}
	return s.proxyOpenAIWSHTTPBridgeTurnWithFingerprint(
		ctx, c, account, token, payload, payloadBytes, originalModel,
		imageBillingModel, imageSizeTier, imageInputSize, grokCacheIdentity, turn,
		fingerprintIDs, nil, writeClientMessage,
	)
}

func (s *OpenAIGatewayService) proxyOpenAIWSHTTPBridgeTurnWithFingerprint(
	ctx context.Context,
	c *gin.Context,
	account *Account,
	token string,
	payload []byte,
	payloadBytes int,
	originalModel string,
	imageBillingModel string,
	imageSizeTier string,
	imageInputSize string,
	grokCacheIdentity string,
	turn int,
	fingerprintIDs *codexFingerprintIDs,
	replayCollector *openAIWSToolCallReplayCollector,
	writeClientMessage func([]byte) error,
) (*OpenAIForwardResult, error) {
	if s == nil {
		return nil, errors.New("service is nil")
	}
	if s.httpUpstream == nil {
		return nil, errors.New("openai http upstream is nil")
	}
	if account == nil {
		return nil, errors.New("account is nil")
	}
	if writeClientMessage == nil {
		return nil, errors.New("client websocket writer is nil")
	}
	visibleOutputTTFT := s.useOpenAIVisibleOutputTTFT(ctx)
	responseModelObserver := &upstreamResponseModelObserver{}
	timingCollector := &openaitiming.Collector{}

	body, err := prepareOpenAIWSHTTPBridgeBody(payload)
	if err != nil {
		return nil, fmt.Errorf("prepare http bridge body: %w", err)
	}
	if account.Platform != PlatformGrok && isOpenAIResponsesLiteWebSocketPayload(payload) {
		liteBody, liteChanged, liteErr := normalizeOpenAIResponsesLitePayloadForAccount(body, account)
		if liteErr != nil {
			return nil, fmt.Errorf("normalize responses Lite payload: %w", liteErr)
		}
		if liteChanged {
			body = liteBody
		}
	}

	modelCtx := withOpenAIOAuthGatewayTurnKey(ctx, turn)
	if account.Platform == PlatformGrok {
		modelCtx = withGrokTeamRateLimitModel(ctx, resolveGrokWSUpstreamModel(account, body, originalModel))
	}
	upstreamCtx, releaseUpstreamCtx := detachUpstreamContext(modelCtx)
	var upstreamReq *http.Request
	if account.Platform == PlatformGrok {
		upstreamModel := resolveGrokWSUpstreamModel(account, body, originalModel)
		grokIntentSourceBody := body
		body, err = patchGrokResponsesBody(body, upstreamModel)
		if err != nil {
			releaseUpstreamCtx()
			return nil, err
		}
		grokMixedCacheIntent := inspectGrokFreeToolCacheIntent(body)
		body, err = applyGrokResponsesCacheIdentityWithIntent(body, hasGrokResponsesToolIntent(grokIntentSourceBody), grokCacheIdentity, account.IsGrokOAuth())
		if err != nil {
			releaseUpstreamCtx()
			return nil, fmt.Errorf("apply grok prompt cache identity: %w", err)
		}
		body, err = applyGrokFreeRequestToolCacheRouteWithIntent(c, body, grokMixedCacheIntent, account, grokCacheIdentity)
		if err != nil {
			releaseUpstreamCtx()
			return nil, fmt.Errorf("apply grok Free function-tool cache route: %w", err)
		}
		upstreamReq, err = buildGrokResponsesRequest(upstreamCtx, c, account, body, token, grokCacheIdentity, s.cfg, s.settingService)
	} else {
		upstreamReq, err = s.buildUpstreamRequestOpenAIPassthroughWithFingerprint(upstreamCtx, c, account, body, token, fingerprintIDs)
	}
	releaseUpstreamCtx()
	if err != nil {
		return nil, err
	}
	if account.Platform != PlatformGrok && isOpenAIResponsesLiteWebSocketPayload(payload) {
		upstreamReq.Header.Set(responsesLiteHeader, "true")
	}
	stripMappedGPT55LiteHeader(upstreamReq, account, body)

	proxyURL := ""
	if account.ProxyID != nil && account.Proxy != nil {
		proxyURL = account.Proxy.URL()
	}
	if c != nil {
		c.Set("openai_passthrough", true)
		c.Set("openai_ws_http_bridge", true)
	}

	turnStart := time.Now()
	resp, err := s.doAccountHTTPUpstream(upstreamReq, proxyURL, account)
	if err != nil {
		if limited := openAIOAuthGatewayRateLimitFailover(err); limited != nil {
			return nil, limited
		}
		if turn == 1 {
			return nil, s.handleOpenAIUpstreamTransportError(modelCtx, c, account, err, true)
		}
		safeErr := sanitizeUpstreamErrorMessage(err.Error())
		_ = writeClientMessage(buildOpenAIWSHTTPBridgeErrorEvent(http.StatusBadGateway, OpenAIGenericUpstreamFailureClientMessage))
		return nil, fmt.Errorf("upstream http bridge request failed: %s", safeErr)
	}
	defer func() { _ = resp.Body.Close() }()
	if account.IsOpenAI() {
		s.adaptOpenAIHTTP200JSONError(resp, !isEventStreamResponse(resp.Header) && openAIToolResultTurn(body))
	}

	if resp.StatusCode >= 400 {
		respBody, _ := io.ReadAll(io.LimitReader(resp.Body, openAIWSHTTPBridgeErrorBodyLimitBytes))
		if failure := openAIWorkspaceIPFailure(account, resp.StatusCode, resp.Header, respBody); failure != nil {
			return nil, failure
		}
		if account.IsOpenAI() && resp.StatusCode >= 500 && openAIToolResultRetryAllowed(c, account) && openAIToolResultTransientFailure(respBody) && openAICompleteToolResultRequest(body) {
			return nil, s.toolResultFailover(ctx, c, account, resp.Header, respBody, originalModel)
		}
		markOpenAICyberPolicyEvent(c, respBody, resp.StatusCode, nil)
		// 移植自 W openai_ws_http_bridge.go:601-606。偏差：W 传入转换后的 body；L 此函数入参为 payload（同源请求体）。
		if resp.StatusCode == http.StatusBadRequest &&
			extractUpstreamErrorCode(respBody) == openAIWSFallbackReasonInvalidEncryptedContent {
			s.markOpenAIWSInvalidEncryptedContentLineageFromPayload(
				c, payload, "ingress_ws_http_bridge_invalid_encrypted_lineage_mark", account.ID, turn,
			)
		}
		upstreamMsg := sanitizeUpstreamErrorMessage(strings.TrimSpace(extractUpstreamErrorMessage(respBody)))
		if upstreamMsg == "" {
			upstreamMsg = http.StatusText(resp.StatusCode)
		}
		shouldFailover := s.shouldFailoverOpenAIUpstreamResponse(resp.StatusCode, upstreamMsg, respBody)
		if account.Platform == PlatformGrok {
			shouldFailover = s.shouldFailoverGrokUpstreamError(resp.StatusCode, respBody)
			s.handleGrokAccountUpstreamError(modelCtx, account, resp.StatusCode, resp.Header, respBody)
			if shouldFailover && (turn == 1 || resp.StatusCode == http.StatusTooManyRequests) {
				return nil, newOpenAIUpstreamFailoverError(resp.StatusCode, resp.Header, respBody, upstreamMsg, false)
			}
		} else if shouldFailover && (turn == 1 || resp.StatusCode == http.StatusTooManyRequests ||
			(account.IsOpenAI() && isOpenAIUpstreamCapacityShedEvent(respBody))) {
			return nil, s.handleFailoverErrorResponsePassthrough(ctx, resp, c, account, body, respBody)
		}
		if account.Platform != PlatformGrok && (shouldFailover || shouldCooldownOpenAITransientUpstreamError(resp.StatusCode, respBody)) {
			canonicalModel := canonicalOpenAIAccountSchedulingModel(account, originalModel)
			s.handleOpenAIAccountUpstreamError(ctx, account, resp.StatusCode, resp.Header, respBody, canonicalModel)
		}
		clientMessage := upstreamMsg
		if IsOpenAIGenericUpstreamFailureBody(respBody) {
			clientMessage = OpenAIGenericUpstreamFailureClientMessage
		}
		_ = writeClientMessage(buildOpenAIWSHTTPBridgeErrorEvent(resp.StatusCode, clientMessage))
		return nil, fmt.Errorf("upstream http bridge error: status=%d message=%s", resp.StatusCode, upstreamMsg)
	}
	if account.Platform == PlatformGrok {
		s.updateGrokUsageFromResponse(modelCtx, account, resp.Header, resp.StatusCode)
	}

	responseID := ""
	completedID := ""
	usage := OpenAIUsage{}
	imageCounter := newOpenAIImageOutputCounter()
	var firstTokenMs *int
	var localFirstEventTTFTMs *int
	reqStream := openAIWSPayloadBoolFromRaw(body, "stream", true)
	eventCount := 0
	tokenEventCount := 0
	terminalEventCount := 0
	if replayCollector == nil {
		replayCollector = &openAIWSToolCallReplayCollector{}
	}
	firstEventType := ""
	lastEventType := ""
	upstreamTerminalEvent := ""
	sawDone := false
	wroteDownstream := false
	pendingClientMessages := make([][]byte, 0, 4)
	pendingClientMessageBytes := int64(0)
	capacityFailoverSuppressedLogged := false
	clientDisconnected := false
	var createdAtStamper responsesCreatedAtStamper
	mappedModel := ""
	needModelReplace := false
	var mappedModelBytes []byte
	if originalModel != "" {
		mappedModel = strings.TrimSpace(gjson.GetBytes(body, "model").String())
		if mappedModel == "" {
			mappedModel = normalizeOpenAIModelForUpstream(account, account.GetMappedModel(originalModel))
		}
		needModelReplace = mappedModel != "" && mappedModel != originalModel
		if needModelReplace {
			mappedModelBytes = []byte(mappedModel)
		}
	}

	resultWithUsage := func() *OpenAIForwardResult {
		if localFirstEventTTFTMs != nil &&
			(upstreamTerminalEvent == "response.completed" || upstreamTerminalEvent == "response.done") {
			firstTokenMs = localFirstEventTTFTMs
		}
		imageCount := imageCounter.Count()
		result := &OpenAIForwardResult{
			RequestID:                     responseID,
			ClientDisconnect:              clientDisconnected,
			ResponseID:                    completedID,
			Usage:                         usage,
			Model:                         originalModel,
			UpstreamModel:                 mappedModel,
			UpstreamResponseModel:         responseModelObserver.Model(),
			OpenAITiming:                  timingCollector.Snapshot(),
			UpstreamResponseModelConflict: responseModelObserver.Conflict(),
			ServiceTier:                   extractOpenAIServiceTierFromBody(body),
			ReasoningEffort:               ApplyThinkingEnabledFallback(extractOpenAIReasoningEffortFromBody(body, mappedModel, originalModel), body, mappedModel),
			Stream:                        reqStream,
			OpenAIWSMode:                  true,
			UpstreamTerminalEvent:         upstreamTerminalEvent,
			ResponseHeaders:               cloneHeader(resp.Header),
			Duration:                      time.Since(turnStart),
			FirstTokenMs:                  firstTokenMs,
		}
		if replayInput := replayCollector.Items(); len(replayInput) > 0 {
			result.wsReplayInput = replayInput
			result.wsReplayInputExists = true
		}
		result.wsAccountFailoverReplayInput = replayCollector.AllItems()
		if imageCount > 0 {
			result.ImageCount = imageCount
			result.ImageSize = imageSizeTier
			result.ImageInputSize = imageInputSize
			result.ImageOutputSizes = imageCounter.Sizes()
			result.BillingModel = imageBillingModel
		}
		return result
	}

	scanner := bufio.NewScanner(resp.Body)
	maxLineSize := defaultMaxLineSize
	if s.cfg != nil && s.cfg.Gateway.MaxLineSize > 0 {
		maxLineSize = s.cfg.Gateway.MaxLineSize
	}
	scanBuf := getSSEScannerBuf64K()
	scanner.Buffer(scanBuf[:0], maxLineSize)
	// Ported from W backend/internal/service/openai_ws_http_bridge.go:732.
	scanner.Split(newBoundedSSESplit(s.cfg, maxLineSize, nil))
	defer putSSEScannerBuf64K(scanBuf)

	for scanner.Scan() {
		line := scanner.Text()
		data, ok := extractOpenAISSEDataLine(line)
		if !ok {
			continue
		}
		trimmedData := strings.TrimSpace(data)
		if trimmedData == "" {
			continue
		}
		if trimmedData == "[DONE]" {
			sawDone = true
			continue
		}

		upstreamMessage := []byte(trimmedData)
		if normalized, changed := normalizeCompletedImageGenerationStatus(upstreamMessage); changed {
			upstreamMessage = normalized
		}
		eventType, eventResponseID, _ := parseOpenAIWSEventEnvelope(upstreamMessage)
		if account.IsOpenAI() {
			if eventType == openAIStreamKeepaliveEventType && !wroteDownstream {
				continue
			}
			if eventType == "" && openAIResponsesCapacityFailure(upstreamMessage) {
				upstreamMessage, _ = normalizeOpenAIResponsesErrorEvent(upstreamMessage)
				eventType, eventResponseID, _ = parseOpenAIWSEventEnvelope(upstreamMessage)
			}
		}
		if !wroteDownstream {
			if failure := openAIEventWorkspaceIPFailure(account, upstreamMessage, resp.Header); failure != nil {
				return nil, failure
			}
		}
		if account.IsOpenAI() && !wroteDownstream && !clientDisconnected && (eventType == "" || eventType == "error" || eventType == "response.failed") && !isOpenAIWorkspaceIPEvent(account, upstreamMessage) && openAIToolResultRetryAllowed(c, account) && openAIToolResultTransientFailure(upstreamMessage) && openAICompleteToolResultRequest(body) {
			return nil, s.toolResultFailover(ctx, c, account, resp.Header, upstreamMessage, originalModel)
		}
		createdAtStamper.Observe(upstreamMessage, eventType)
		responseModelObserver.ObserveOpenAI(upstreamMessage, eventType)
		timingCollector.Observe(upstreamMessage, eventType)
		if responseID == "" && eventResponseID != "" {
			responseID = eventResponseID
		}
		if eventType != "" {
			eventCount++
			if firstEventType == "" {
				firstEventType = eventType
			}
			lastEventType = eventType
		}
		isTokenEvent := isOpenAIWSTokenEvent(eventType)
		if isTokenEvent {
			tokenEventCount++
		}
		isLocalFirstEventTTFT := isOpenAILocalFirstEventType(eventType)
		if isOpenAIWSTTFTEvent(eventType, visibleOutputTTFT) &&
			(firstTokenMs == nil || isLocalFirstEventTTFT) {
			ms := int(time.Since(turnStart).Milliseconds())
			if isLocalFirstEventTTFT {
				if localFirstEventTTFTMs == nil {
					localFirstEventTTFTMs = &ms
				}
			} else if firstTokenMs == nil {
				firstTokenMs = &ms
			}
		}
		if openAIWSEventShouldParseUsage(eventType) {
			parseOpenAIWSResponseUsageFromCompletedEvent(upstreamMessage, &usage)
		}
		if eventType == "error" || eventType == "response.failed" {
			markOpenAICyberPolicyEvent(c, upstreamMessage, http.StatusOK, &usage)
		}
		imageCounter.AddSSEData(upstreamMessage)

		if needModelReplace && len(mappedModelBytes) > 0 && openAIWSEventMayContainModel(eventType) && strings.Contains(trimmedData, mappedModel) {
			upstreamMessage = replaceOpenAIWSMessageModel(upstreamMessage, mappedModel, originalModel)
		}
		if s.toolCorrector != nil && openAIWSEventMayContainToolCalls(eventType) && openAIWSMessageLikelyContainsToolCalls(upstreamMessage) {
			if corrected, changed := s.toolCorrector.CorrectToolCallsInSSEBytes(upstreamMessage); changed {
				upstreamMessage = corrected
			}
		}
		if stamped, changed := createdAtStamper.Stamp(upstreamMessage, eventType); changed {
			upstreamMessage = stamped
		}
		replayCollector.AddEvent(eventType, upstreamMessage)

		var upstreamEventErr error
		if eventType == "error" || eventType == "response.failed" {
			errMessage := extractOpenAISSEErrorMessage(upstreamMessage)
			if errMessage == "" {
				errMessage = "upstream error event"
			}
			statusCode := openAIStreamFailureStatus(upstreamMessage, errMessage)
			shouldFailover := openAIStreamFailedEventShouldFailover(upstreamMessage, errMessage)
			if eventType == "error" {
				errCodeRaw, errTypeRaw, _ := parseOpenAIWSErrorEventFields(upstreamMessage)
				// 移植自 W openai_ws_http_bridge.go:857-861。
				if reason, _ := classifyOpenAIWSErrorEventFromRaw(errCodeRaw, errTypeRaw, errMessage); reason == openAIWSFallbackReasonInvalidEncryptedContent {
					s.markOpenAIWSInvalidEncryptedContentLineageFromPayload(
						c, payload, "ingress_ws_http_bridge_invalid_encrypted_lineage_mark", account.ID, turn,
					)
				}
				if statusCode == http.StatusBadGateway {
					// 语义状态（含 status/status_code 别名）优先；缺失时回退到
					// 本地 xAI 错误码映射。
					statusCode = openAIWSErrorHTTPStatusFromRaw(errCodeRaw, errTypeRaw)
				}
				shouldFailover = openAIStreamErrorEventShouldFailover(upstreamMessage, errMessage) ||
					s.shouldFailoverOpenAIUpstreamResponse(statusCode, errMessage, upstreamMessage)
			}
			requestScopedCapacity := isOpenAIUpstreamCapacityShedEvent(upstreamMessage)
			// 非 Grok 平台在本轮会升级为 failover 时，账号副作用由
			// newOpenAIStreamFailoverError 内部统一执行；这里不能再记一次，
			// 否则同一终端帧会把 429/凭据失败重复计入账号。
			canRetryTurn := turn == 1 || statusCode == http.StatusTooManyRequests ||
				(account.IsOpenAI() && requestScopedCapacity)
			returnsFailover := !wroteDownstream && shouldFailover && canRetryTurn
			if account.Platform == PlatformGrok && eventType == "error" {
				// SSE error events do not carry an HTTP status. The local status
				// mapper therefore defaults unknown xAI codes (for example
				// new_sensitive) to 502; classify the body as a request-scoped
				// 403 before applying status-based failover or account state.
				if isGrokContentPolicyRejection(http.StatusForbidden, upstreamMessage) {
					shouldFailover = false
				} else {
					shouldFailover = s.shouldFailoverGrokUpstreamError(statusCode, upstreamMessage)
					s.handleGrokAccountUpstreamError(modelCtx, account, statusCode, resp.Header, upstreamMessage)
				}
			} else if eventType == "error" && shouldFailover && !requestScopedCapacity && !returnsFailover {
				accountStatus := statusCode
				if transientStatus := openAIWSPayloadTransientStatus(upstreamMessage); transientStatus != 0 {
					accountStatus = transientStatus
				}
				canonicalModel := canonicalOpenAIAccountSchedulingModel(account, originalModel)
				s.handleOpenAIAccountUpstreamError(ctx, account, accountStatus, resp.Header, upstreamMessage, canonicalModel)
			}
			if !wroteDownstream && shouldFailover && canRetryTurn {
				if account.Platform == PlatformGrok {
					return nil, newOpenAIUpstreamFailoverError(statusCode, resp.Header, upstreamMessage, errMessage, false)
				}
				return nil, s.newOpenAIStreamFailoverError(
					c, account, true, resp.Header.Get("x-request-id"), upstreamMessage, errMessage, resp.Header,
				)
			}
			if wroteDownstream && requestScopedCapacity && !capacityFailoverSuppressedLogged {
				logOpenAICapacityFailoverSuppressed(ctx, account, "ws_http_bridge", resp.Header.Get("x-request-id"), eventType)
				capacityFailoverSuppressedLogged = true
			}
			if eventType == "error" {
				upstreamEventErr = errors.New(errMessage)
			}
		}

		clientMessage := upstreamMessage
		if (eventType == "error" || eventType == "response.failed") && isOpenAIWorkspaceIPEvent(account, upstreamMessage) {
			clientMessage = openAIWorkspaceIPClientEvent(upstreamMessage)
		}
		if eventType == "error" || eventType == "response.failed" {
			if rewritten, changed := sanitizeOpenAICapacityShedErrorForClient(clientMessage); changed {
				clientMessage = rewritten
			}
			if stripped, ok := stripOpenAISafetyReviewDetailsForClient(clientMessage); ok {
				clientMessage = stripped
			}
		}
		if !clientDisconnected {
			// Rejected turns can be replayed only until semantic output is committed.
			stageBeforeSemanticOutput := account.Platform == PlatformOpenAI && !wroteDownstream
			stageFull := int64(len(clientMessage)) > openAIFirstOutputStageMaxBytes-pendingClientMessageBytes
			commitStagedMessages := !stageBeforeSemanticOutput ||
				(turn > 1 && (stageFull || upstreamEventErr != nil)) ||
				openAIStreamDataStartsClientOutput(string(clientMessage), eventType) ||
				isOpenAIWSTerminalEvent(eventType)
			if stageBeforeSemanticOutput && !commitStagedMessages {
				if stageFull {
					return nil, s.newOpenAIStreamFailoverError(
						c,
						account,
						true,
						resp.Header.Get("x-request-id"),
						nil,
						"OpenAI WS HTTP bridge first-output staging limit exceeded",
						resp.Header,
					)
				}
				pendingClientMessages = append(pendingClientMessages, append([]byte(nil), clientMessage...))
				pendingClientMessageBytes += int64(len(clientMessage))
			} else {
				messages := append(pendingClientMessages, clientMessage)
				pendingClientMessages = nil
				pendingClientMessageBytes = 0
				for _, message := range messages {
					if err := writeClientMessage(message); err != nil {
						if isOpenAIWSClientDisconnectError(err) {
							clientDisconnected = true
							closeStatus, closeReason := summarizeOpenAIWSReadCloseError(err)
							logOpenAIWSModeInfo(
								"ingress_ws_http_bridge_client_disconnected_drain account_id=%d turn=%d close_status=%s close_reason=%s",
								account.ID,
								turn,
								closeStatus,
								truncateOpenAIWSLogValue(closeReason, openAIWSHeaderValueMaxLen),
							)
							break
						}
						return nil, wrapOpenAIWSIngressTurnError(
							"write_client",
							fmt.Errorf("write client websocket event: %w", err),
							wroteDownstream,
						)
					}
					wroteDownstream = true
				}
			}
		}

		if upstreamEventErr != nil {
			return resultWithUsage(), upstreamEventErr
		}
		if isOpenAIWSTerminalEvent(eventType) {
			upstreamTerminalEvent = s.handleOpenAIWSTerminalTransientFailure(ctx, account, canonicalOpenAIAccountSchedulingModel(account, originalModel), resp.Header, upstreamMessage)
			completedID = openAIWSCompletedParentID(upstreamTerminalEvent, gjson.GetBytes(upstreamMessage, "response"))
			terminalEventCount++
			firstTokenMsValue := -1
			if firstTokenMs != nil {
				firstTokenMsValue = *firstTokenMs
			}
			logOpenAIWSModeInfo(
				"ingress_ws_http_bridge_turn_completed account_id=%d turn=%d response_id=%s payload_bytes=%d duration_ms=%d events=%d token_events=%d terminal_events=%d first_event=%s last_event=%s first_token_ms=%d client_disconnected=%v",
				account.ID,
				turn,
				truncateOpenAIWSLogValue(responseID, openAIWSIDValueMaxLen),
				payloadBytes,
				time.Since(turnStart).Milliseconds(),
				eventCount,
				tokenEventCount,
				terminalEventCount,
				truncateOpenAIWSLogValue(firstEventType, openAIWSLogValueMaxLen),
				truncateOpenAIWSLogValue(lastEventType, openAIWSLogValueMaxLen),
				firstTokenMsValue,
				clientDisconnected,
			)
			return resultWithUsage(), nil
		}
	}
	if err := scanner.Err(); err != nil {
		streamErr := fmt.Errorf("read upstream http bridge stream: %w", err)
		if turn == 1 && !wroteDownstream {
			return nil, s.handleOpenAIUpstreamTransportError(modelCtx, c, account, streamErr, true)
		}
		return resultWithUsage(), streamErr
	}
	terminalErr := errors.New("upstream http bridge stream ended before terminal event")
	if sawDone {
		terminalErr = errors.New("upstream http bridge stream sent [DONE] before terminal event")
	}
	if turn == 1 && !wroteDownstream {
		return nil, s.handleOpenAIUpstreamTransportError(modelCtx, c, account, terminalErr, true)
	}
	return resultWithUsage(), terminalErr
}

func resolveGrokWSCacheIdentity(c *gin.Context, account *Account, seedPayload, currentPayload []byte, originalModel string) (string, error) {
	body, err := prepareOpenAIWSHTTPBridgeBody(seedPayload)
	if err != nil {
		return "", err
	}
	upstreamModel := resolveGrokWSUpstreamModel(account, currentPayload, originalModel)
	body, err = patchGrokResponsesBody(body, upstreamModel)
	if err != nil {
		return "", err
	}
	return resolveGrokCacheIdentity(c, body, "", upstreamModel), nil
}

func resolveGrokWSUpstreamModel(account *Account, body []byte, originalModel string) string {
	upstreamModel := strings.TrimSpace(gjson.GetBytes(body, "model").String())
	originalModel = strings.TrimSpace(originalModel)
	// Shared ingress has already applied channel and account mappings when the
	// body model differs from the client-facing model. Only resolve from the
	// original model when the body still carries that original value.
	if account != nil && originalModel != "" && (upstreamModel == "" || upstreamModel == originalModel) {
		if mappedModel := normalizeOpenAIModelForUpstream(account, account.GetMappedModel(originalModel)); mappedModel != "" {
			upstreamModel = mappedModel
		}
	}
	if upstreamModel == "" {
		upstreamModel = grokDefaultResponsesModel
	}
	return upstreamModel
}
