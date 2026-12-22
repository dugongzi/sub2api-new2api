package service

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/apicompat"
	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/ctxkey"
	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/openai"
	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/urlvalidator"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"
)

// Check the original request before a bridge normalizes its effort spelling.
func (s *OpenAIGatewayService) validateOpenAICompatEffort(body []byte, model string) error {
	if err := s.validateOpenAIRawEffort(body, model); err != nil {
		return err
	}
	if openai.GPT63ModelID(model) == "" && gjson.GetBytes(body, "thinking.type").String() == "disabled" {
		return openai.ValidateGPT61ReasoningEffort(model, "none")
	}
	return nil
}

func (s *OpenAIGatewayService) validateOpenAIRawEffort(body []byte, model string) error {
	base := openai.ResponsesToolModelID(model)
	if base == "" {
		return nil
	}
	isAstra63 := openai.GPT63ModelID(model) != ""
	if isAstra63 && (s == nil || s.cfg == nil || !s.cfg.Gateway.OpenAIGPT63StrictReasoning) {
		return nil
	}
	for _, path := range []string{"reasoning.effort", "reasoning_effort", "output_config.effort"} {
		if err := openai.ValidateGPT61ReasoningEffort(base, gjson.GetBytes(body, path).String()); err != nil {
			return err
		}
	}
	if isAstra63 && gjson.GetBytes(body, "thinking.type").String() == "disabled" {
		return openai.ValidateGPT61ReasoningEffort(base, "none")
	}
	candidates := []string{gjson.GetBytes(body, "model").String()}
	if isAstra63 {
		candidates = append(candidates, model)
	}
	for _, candidate := range candidates {
		requested := openai.CanonicalizeOpenAIModelAliasSpelling(candidate)
		for _, effort := range []string{"none", "minimal"} {
			if strings.HasSuffix(requested, "-"+effort) {
				return openai.ValidateGPT61ReasoningEffort(base, effort)
			}
		}
	}
	if isAstra63 {
		_, effort := latestResponsesInputEffort(body, nil)
		return openai.ValidateGPT63ReasoningEffort(base, effort)
	}
	return nil
}

const responsesConfigurationUpdate = "configuration_update"

// Responses clients can keep the top-level effort fixed for prompt caching.
// Each input update takes effect from its position until another sets effort.
func latestResponsesInputEffort(body []byte, accept func(string) bool) (int, string) {
	if !bytes.Contains(body, []byte(responsesConfigurationUpdate)) && !JSONMayEscapePlainASCII(body) {
		return -1, ""
	}
	input := parseRawJSONView(body).Get("input")
	if !input.IsArray() {
		return -1, ""
	}
	idx, lastIdx := 0, -1
	var latest string
	input.ForEach(func(_, item gjson.Result) bool {
		if item.Get("type").Str == responsesConfigurationUpdate {
			if effort := strings.TrimSpace(item.Get("reasoning.effort").Str); effort != "" && (accept == nil || accept(effort)) {
				lastIdx, latest = idx, effort
			}
		}
		idx++
		return true
	})
	return lastIdx, latest
}

func explicitRequestedReasoningEffortFromBody(body []byte) string {
	if _, latest := latestResponsesInputEffort(body, nil); latest != "" {
		return latest
	}
	if !bytes.Contains(body, []byte("reasoning")) && !bytes.Contains(body, []byte("output_config")) && !JSONMayEscapePlainASCII(body) {
		return ""
	}
	root := parseRawJSONView(body)
	if !root.IsObject() {
		return ""
	}
	var (
		reasoningEffort    string
		reasoningEffortTop string
		outputConfigEffort string
		seenReasoning      bool
		seenReasoningTop   bool
		seenOutputConfig   bool
	)
	root.ForEach(func(key, value gjson.Result) bool {
		switch key.Str {
		case "reasoning":
			if !seenReasoning {
				if effort := value.Get("effort"); effort.Exists() {
					seenReasoning = true
					reasoningEffort = strings.TrimSpace(effort.String())
					if reasoningEffort != "" {
						return false
					}
				}
			}
		case "reasoning_effort":
			if !seenReasoningTop {
				seenReasoningTop = true
				reasoningEffortTop = strings.TrimSpace(value.String())
			}
		case "output_config":
			if !seenOutputConfig {
				if effort := value.Get("effort"); effort.Exists() {
					seenOutputConfig = true
					outputConfigEffort = strings.TrimSpace(effort.String())
				}
			}
		}
		return !seenReasoning || !seenReasoningTop || !seenOutputConfig
	})
	if reasoningEffort != "" {
		return strings.Clone(reasoningEffort)
	}
	if reasoningEffortTop != "" {
		return strings.Clone(reasoningEffortTop)
	}
	if outputConfigEffort != "" {
		return strings.Clone(outputConfigEffort)
	}
	return ""
}

// CanonicalRequestedReasoningEffortWithFields 与 CanonicalRequestedReasoningEffort 语义一致，
// 直接消费入口单次扫描已提取的顶层 effort 字段与模型名，避免对大请求体重复扫描。
func CanonicalRequestedReasoningEffortWithFields(body []byte, reasoningEffort, reasoningEffortTop, outputConfigEffort string, modelCandidates ...string) *string {
	_, raw := latestResponsesInputEffort(body, nil)
	if raw == "" {
		raw = strings.TrimSpace(reasoningEffort)
	}
	if raw == "" {
		raw = strings.TrimSpace(reasoningEffortTop)
	}
	if raw == "" {
		raw = strings.TrimSpace(outputConfigEffort)
	}
	if raw != "" {
		return optionalTrimmedStringPtr(normalizeReasoningEffortMappingSource(raw))
	}
	for _, model := range modelCandidates {
		if value := canonicalReasoningEffortFromModelSuffix(model); value != "" {
			return &value
		}
	}
	return nil
}

// CanonicalRequestedReasoningEffort extracts the client-requested effort before
// group policy rewriting and before model-family remapping (max -> xhigh).
// Empty or unknown values return nil. "max" is preserved even for models that
// later persist "xhigh".
func CanonicalRequestedReasoningEffort(body []byte, modelCandidates ...string) *string {
	if raw := explicitRequestedReasoningEffortFromBody(body); raw != "" {
		return optionalTrimmedStringPtr(normalizeReasoningEffortMappingSource(raw))
	}
	for _, model := range modelCandidates {
		if value := canonicalReasoningEffortFromModelSuffix(model); value != "" {
			return &value
		}
	}
	if model := strings.TrimSpace(gjson.GetBytes(body, "model").String()); model != "" {
		if value := canonicalReasoningEffortFromModelSuffix(model); value != "" {
			return &value
		}
	}
	return nil
}

func canonicalReasoningEffortFromModelSuffix(model string) string {
	if strings.TrimSpace(model) == "" {
		return ""
	}
	modelID := strings.TrimSpace(model)
	if strings.Contains(modelID, "/") {
		parts := strings.Split(modelID, "/")
		modelID = parts[len(parts)-1]
	}
	parts := strings.FieldsFunc(strings.ToLower(modelID), func(r rune) bool {
		switch r {
		case '-', '_', ' ':
			return true
		default:
			return false
		}
	})
	if len(parts) == 0 {
		return ""
	}
	return NormalizeMaxReasoningEffort(parts[len(parts)-1])
}

func (s *OpenAIGatewayService) validateUpstreamBaseURL(raw string) (string, error) {
	// 未配置时只校验 URL 格式（连接测试等无配置场景）；否则按 allowlist 策略校验。
	if s.cfg == nil {
		normalized, err := urlvalidator.ValidateURLFormat(raw, false)
		if err != nil {
			return "", fmt.Errorf("invalid base_url: %w", err)
		}
		return normalized, nil
	}
	if !s.cfg.Security.URLAllowlist.Enabled {
		normalized, err := urlvalidator.ValidateURLFormat(raw, s.cfg.Security.URLAllowlist.AllowInsecureHTTP)
		if err != nil {
			return "", fmt.Errorf("invalid base_url: %w", err)
		}
		return normalized, nil
	}
	normalized, err := urlvalidator.ValidateHTTPSURL(raw, urlvalidator.ValidationOptions{
		AllowedHosts:     s.cfg.Security.URLAllowlist.UpstreamHosts,
		RequireAllowlist: true,
		AllowPrivate:     s.cfg.Security.URLAllowlist.AllowPrivateHosts,
	})
	if err != nil {
		return "", fmt.Errorf("invalid base_url: %w", err)
	}
	return normalized, nil
}

// buildOpenAIResponsesURL 组装 OpenAI Responses 端点。
// - base 以 /v1 结尾：追加 /responses
// - base 以其他版本段结尾（如 /v4）：追加 /responses
// - base 已是 /responses：原样返回
// - 其他情况：追加 /v1/responses
func buildOpenAIResponsesURL(base string) string {
	return buildOpenAIEndpointURL(base, "/v1/responses")
}

// 移植自 W(328db26f4) service/openai_gateway_request_body.go:58-66：供应商 profile
// 声明了 ResponsesPath 时按其拼接（如 DeepSeek 为 /responses）。
func buildOpenAIResponsesURLForPlatform(platform, base string) string {
	if profile := LookupProviderProfile(platform); profile != nil && profile.ResponsesPath != "" {
		return buildOpenAIEndpointURL(base, profile.ResponsesPath)
	}
	return buildOpenAIResponsesURL(base)
}

func normalizeNativeCNResponsesRequestBody(account *Account, body []byte) []byte {
	if account == nil || !account.UsesNativeCNResponses() {
		return body
	}
	normalized, err := sjson.SetBytes(body, "store", false)
	if err != nil {
		return body
	}
	if stripped, err := sjson.DeleteBytes(normalized, "previous_response_id"); err == nil {
		normalized = stripped
	}
	// Keep the common native-Responses path zero-copy. Only decode/re-encode
	// when a tool output and an image marker are both present; ordinary turns
	// retain the existing sjson-only cost.
	if !bytes.Contains(normalized, []byte(`"function_call_output"`)) &&
		!bytes.Contains(normalized, []byte(`"custom_tool_call_output"`)) &&
		!bytes.Contains(normalized, []byte(`"tool_search_output"`)) {
		return normalized
	}
	if !bytes.Contains(normalized, []byte(`"input_image"`)) && !bytes.Contains(normalized, []byte(`"image_url"`)) {
		return normalized
	}
	var requestBody map[string]any
	decoder := json.NewDecoder(bytes.NewReader(normalized))
	decoder.UseNumber()
	if err := decoder.Decode(&requestBody); err != nil {
		return normalized
	}
	input, exists := requestBody["input"]
	if !exists {
		return normalized
	}
	liftedInput, changed := apicompat.LiftResponsesToolOutputMedia(input)
	if !changed {
		return normalized
	}
	requestBody["input"] = liftedInput
	rebuilt, err := marshalOpenAIUpstreamJSON(requestBody)
	if err != nil {
		return normalized
	}
	return rebuilt
}

const openAIResponsesIDMaxLength = 64

func shouldStripOpenAIResponsesInputItemID(itemType, id string, idIsString, stripAllReasoningIDs bool) bool {
	itemType = strings.TrimSpace(itemType)
	if itemType == "reasoning" && stripAllReasoningIDs {
		return true
	}
	if idIsString && len(id) > openAIResponsesIDMaxLength {
		// Item IDs are upstream object references. Do not hash-rewrite them:
		// a synthetic rs/msg/fc ID would pass validation but fail lookup.
		return true
	}

	expectedPrefix, constrained := openAIResponsesInputItemIDPrefix(itemType)
	if !constrained {
		return false
	}
	return !idIsString || !strings.HasPrefix(id, expectedPrefix)
}

func openAIResponsesInputItemIDString(value any) (string, bool) {
	id, ok := value.(string)
	return id, ok
}

// sanitizeOpenAIResponsesCallID preserves valid client-provided call IDs and
// only compacts values that OpenAI would reject for exceeding its 64-character
// limit. compactCodexCallID is deterministic, so paired call/output items keep
// the same ID across full-history replays and across every gateway transport.
func sanitizeOpenAIResponsesCallID(id string) string {
	if len(id) <= openAIResponsesIDMaxLength {
		return id
	}
	return compactCodexCallID(id)
}

func isLikelyOpenAIResponsesToolCallReferenceID(id string) bool {
	return strings.HasPrefix(id, "call_") ||
		strings.HasPrefix(id, "toolu_") ||
		strings.HasPrefix(id, "srvtoolu_") ||
		strings.HasPrefix(id, codexCallIDPrefix)
}

func sanitizeOpenAIResponsesItemReferenceID(id string) (replacement string, replace, drop bool) {
	if len(id) <= openAIResponsesIDMaxLength {
		return "", false, false
	}
	if isLikelyOpenAIResponsesToolCallReferenceID(id) {
		return sanitizeOpenAIResponsesCallID(id), true, false
	}
	// An overlong rs/msg/unknown reference cannot have been issued by the
	// upstream and cannot be made resolvable by changing its value.
	return "", false, true
}

func isOpenAIResponsesCallInputItemType(itemType string) bool {
	switch strings.TrimSpace(itemType) {
	case "function_call",
		"tool_call",
		"local_shell_call",
		"tool_search_call",
		"custom_tool_call",
		"mcp_tool_call":
		return true
	default:
		return false
	}
}

func rawOpenAIResponsesInputItemIDShouldBeStripped(item gjson.Result, itemType string, stripAllReasoningIDs bool) bool {
	if !item.IsObject() {
		return false
	}
	id := item.Get("id")
	if !id.Exists() {
		return false
	}
	if itemType == "item_reference" {
		return false
	}
	return shouldStripOpenAIResponsesInputItemID(
		itemType,
		id.String(),
		id.Type == gjson.String,
		stripAllReasoningIDs,
	)
}

func rawOpenAIResponsesItemReferenceAction(item gjson.Result, itemType string) (replacement string, replace, drop bool) {
	if !item.IsObject() || itemType != "item_reference" {
		return "", false, false
	}
	id := item.Get("id")
	if id.Type != gjson.String {
		return "", false, false
	}
	return sanitizeOpenAIResponsesItemReferenceID(id.String())
}

func rawOpenAIResponsesInputItemCallID(item gjson.Result) (string, bool) {
	if !item.IsObject() {
		return "", false
	}
	callID := item.Get("call_id")
	if callID.Type != gjson.String {
		return "", false
	}
	sanitized := sanitizeOpenAIResponsesCallID(callID.String())
	return sanitized, sanitized != callID.String()
}

func rawOpenAIResponsesInputItemNeedsSanitization(item gjson.Result, stripAllReasoningIDs bool) bool {
	itemType := strings.TrimSpace(item.Get("type").String())
	if _, replace, drop := rawOpenAIResponsesItemReferenceAction(item, itemType); replace || drop {
		return true
	}
	if rawOpenAIResponsesInputItemIDShouldBeStripped(item, itemType, stripAllReasoningIDs) {
		return true
	}
	if item.Get("call_id").Exists() && shouldStripOpenAIResponsesNonPairCallID(itemType) {
		return true
	}
	_, compactCallID := rawOpenAIResponsesInputItemCallID(item)
	return compactCallID
}

func sanitizeRawOpenAIResponsesInputItem(item gjson.Result, stripAllReasoningIDs bool) (string, bool, bool, error) {
	if !item.IsObject() {
		return item.Raw, false, true, nil
	}

	itemRaw := item.Raw
	changed := false
	itemType := strings.TrimSpace(item.Get("type").String())
	if replacement, replace, drop := rawOpenAIResponsesItemReferenceAction(item, itemType); drop {
		return "", true, false, nil
	} else if replace {
		var err error
		itemRaw, err = sjson.Set(itemRaw, "id", replacement)
		if err != nil {
			return item.Raw, false, true, err
		}
		changed = true
	}
	if rawOpenAIResponsesInputItemIDShouldBeStripped(item, itemType, stripAllReasoningIDs) {
		var err error
		itemRaw, err = sjson.Delete(itemRaw, "id")
		if err != nil {
			return item.Raw, false, true, err
		}
		changed = true
	}
	if item.Get("call_id").Exists() && shouldStripOpenAIResponsesNonPairCallID(itemType) {
		var err error
		itemRaw, err = sjson.Delete(itemRaw, "call_id")
		if err != nil {
			return item.Raw, false, true, err
		}
		changed = true
	} else if compactedCallID, compact := rawOpenAIResponsesInputItemCallID(item); compact {
		var err error
		itemRaw, err = sjson.Set(itemRaw, "call_id", compactedCallID)
		if err != nil {
			return item.Raw, false, true, err
		}
		changed = true
	}
	return itemRaw, changed, true, nil
}

// sanitizeOpenAIResponsesInputIDs adapts the shared item-ID and call-ID policy
// to raw HTTP and WebSocket payloads. API-key accounts may replay genuine
// stored rs_* items, while ChatGPT Codex OAuth runs with store=false and must
// strip every reasoning ID. Overlong ordinary item IDs are removed because a
// rewritten upstream object reference would not be resolvable; tool-call style
// item_reference IDs are compacted consistently with call_id, while other
// unresolvable overlong references are dropped. Overlong call_id values are
// compacted for every account/transport. The input array is rebuilt at most
// once, preserving raw JSON so large integers and extension fields do not lose
// precision.
func sanitizeOpenAIResponsesInputIDs(body []byte, stripAllReasoningIDs bool) ([]byte, bool, error) {
	if len(body) == 0 || (!bytes.Contains(body, []byte(`"id"`)) && !bytes.Contains(body, []byte(`"call_id"`))) {
		return body, false, nil
	}

	root := parseRawJSONView(body)
	input := root.Get("input")
	if !input.Exists() {
		return body, false, nil
	}

	if input.IsArray() {
		changed := false
		input.ForEach(func(_, item gjson.Result) bool {
			changed = rawOpenAIResponsesInputItemNeedsSanitization(item, stripAllReasoningIDs)
			return !changed
		})
		if !changed {
			return body, false, nil
		}

		// GJSON intentionally exposes raw slices of the original body.  Keep
		// unchanged image/tool items as those slices and copy the complete body
		// only once at the final replacement step.  Duplicate-key or malformed
		// JSON is handed to the decoder path to preserve its last-key semantics.
		if !root.IsObject() || !gjson.ValidBytes(body) || !utf8.Valid(body) || hasDuplicateJSONObjectKeys(root) {
			return sanitizeOpenAIResponsesInputIDsDecoded(body, stripAllReasoningIDs)
		}
		items := make([]string, 0, 16)
		fallback := false
		var rebuildErr error
		input.ForEach(func(_, item gjson.Result) bool {
			if item.IsObject() && rawOpenAIResponsesInputItemNeedsSanitization(item, stripAllReasoningIDs) && hasDuplicateJSONObjectKeys(item) {
				fallback = true
				return false
			}
			itemRaw, _, keep, sanitizeErr := sanitizeRawOpenAIResponsesInputItem(item, stripAllReasoningIDs)
			if sanitizeErr != nil {
				rebuildErr = sanitizeErr
				return false
			}
			if !keep {
				return true
			}
			items = append(items, itemRaw)
			return true
		})
		if fallback {
			return sanitizeOpenAIResponsesInputIDsDecoded(body, stripAllReasoningIDs)
		}
		if rebuildErr != nil {
			return body, false, fmt.Errorf("sanitize Responses input item ids: %w", rebuildErr)
		}
		return replaceOpenAIRawInput(body, input, items), true, nil
	}

	itemRaw, changed, keep, err := sanitizeRawOpenAIResponsesInputItem(input, stripAllReasoningIDs)
	if err != nil {
		return body, false, fmt.Errorf("sanitize Responses input item: %w", err)
	}
	if !changed {
		return body, false, nil
	}
	if !root.IsObject() || !gjson.ValidBytes(body) || !utf8.Valid(body) || hasDuplicateJSONObjectKeys(root) {
		return sanitizeOpenAIResponsesInputIDsDecoded(body, stripAllReasoningIDs)
	}
	if !keep {
		itemRaw = "[]"
	}
	return replaceOpenAIRawValue(body, input, itemRaw), true, nil
}

// sanitizeOpenAIResponsesInputIDsDecoded is the compatibility path for
// malformed or duplicate-key JSON.  The standard decoder intentionally keeps
// the last duplicate key, unlike GJSON's first-key view.
func sanitizeOpenAIResponsesInputIDsDecoded(body []byte, stripAllReasoningIDs bool) ([]byte, bool, error) {
	input := parseRawJSONView(body).Get("input")
	if !input.Exists() {
		return body, false, nil
	}
	if input.IsArray() {
		changed := false
		input.ForEach(func(_, item gjson.Result) bool {
			changed = rawOpenAIResponsesInputItemNeedsSanitization(item, stripAllReasoningIDs)
			return !changed
		})
		if !changed {
			return body, false, nil
		}
		var rebuilt bytes.Buffer
		rebuilt.Grow(len(input.Raw))
		_ = rebuilt.WriteByte('[')
		first := true
		var rebuildErr error
		input.ForEach(func(_, item gjson.Result) bool {
			itemRaw, _, keep, sanitizeErr := sanitizeRawOpenAIResponsesInputItem(item, stripAllReasoningIDs)
			if sanitizeErr != nil {
				rebuildErr = sanitizeErr
				return false
			}
			if !keep {
				return true
			}
			if !first {
				_ = rebuilt.WriteByte(',')
			}
			first = false
			_, _ = rebuilt.WriteString(itemRaw)
			return true
		})
		if rebuildErr != nil {
			return body, false, fmt.Errorf("sanitize Responses input item ids: %w", rebuildErr)
		}
		_ = rebuilt.WriteByte(']')
		sanitized, err := sjson.SetRawBytes(body, "input", rebuilt.Bytes())
		if err != nil {
			return body, false, fmt.Errorf("replace sanitized Responses input: %w", err)
		}
		return sanitized, true, nil
	}
	itemRaw, changed, keep, err := sanitizeRawOpenAIResponsesInputItem(input, stripAllReasoningIDs)
	if err != nil {
		return body, false, fmt.Errorf("sanitize Responses input item: %w", err)
	}
	if !changed {
		return body, false, nil
	}
	if !keep {
		itemRaw = "[]"
	}
	sanitized, err := sjson.SetRawBytes(body, "input", []byte(itemRaw))
	if err != nil {
		return body, false, fmt.Errorf("replace sanitized Responses input item: %w", err)
	}
	return sanitized, true, nil
}

func trimOpenAIEncryptedReasoningItems(reqBody map[string]any) bool {
	if len(reqBody) == 0 {
		return false
	}

	inputValue, has := reqBody["input"]
	if !has {
		return false
	}

	switch input := inputValue.(type) {
	case []any:
		filtered := input[:0]
		changed := false
		for _, item := range input {
			nextItem, itemChanged, keep := sanitizeEncryptedReasoningInputItem(item)
			if itemChanged {
				changed = true
			}
			if !keep {
				continue
			}
			filtered = append(filtered, nextItem)
		}
		if !changed {
			return false
		}
		if len(filtered) == 0 {
			delete(reqBody, "input")
			return true
		}
		reqBody["input"] = filtered
		return true
	case []map[string]any:
		filtered := input[:0]
		changed := false
		for _, item := range input {
			nextItem, itemChanged, keep := sanitizeEncryptedReasoningInputItem(item)
			if itemChanged {
				changed = true
			}
			if !keep {
				continue
			}
			nextMap, ok := nextItem.(map[string]any)
			if !ok {
				filtered = append(filtered, item)
				continue
			}
			filtered = append(filtered, nextMap)
		}
		if !changed {
			return false
		}
		if len(filtered) == 0 {
			delete(reqBody, "input")
			return true
		}
		reqBody["input"] = filtered
		return true
	case map[string]any:
		nextItem, changed, keep := sanitizeEncryptedReasoningInputItem(input)
		if !changed {
			return false
		}
		if !keep {
			delete(reqBody, "input")
			return true
		}
		nextMap, ok := nextItem.(map[string]any)
		if !ok {
			return false
		}
		reqBody["input"] = nextMap
		return true
	default:
		return false
	}
}

func sanitizeEncryptedReasoningInputItem(item any) (next any, changed bool, keep bool) {
	inputItem, ok := item.(map[string]any)
	if !ok {
		return item, false, true
	}

	itemType, _ := inputItem["type"].(string)
	switch strings.TrimSpace(itemType) {
	case "compaction", "compaction_summary":
		if _, encrypted := inputItem["encrypted_content"]; encrypted {
			return nil, true, false
		}
		return item, false, true
	case "reasoning":
	default:
		return item, false, true
	}

	if _, has := inputItem["encrypted_content"]; has {
		delete(inputItem, "encrypted_content")
		changed = true
	}

	// xAI 422: "content": null 导致 untagged enum 反序列化失败
	if v, has := inputItem["content"]; has && v == nil {
		delete(inputItem, "content")
		changed = true
	}

	if !changed {
		return item, false, true
	}
	if len(inputItem) == 1 {
		return nil, true, false
	}
	return inputItem, true, true
}

// IsOpenAIResponsesCompactPath reports whether the request targets the legacy
// /responses/compact endpoint, including its forwardable subpaths.
func IsOpenAIResponsesCompactPath(c *gin.Context) bool {
	return isOpenAIResponsesCompactPath(c)
}

// IsOpenAIResponsesCompactPathForTest is retained for compatibility with
// existing package tests while callers migrate to the production helper.
func IsOpenAIResponsesCompactPathForTest(c *gin.Context) bool {
	return IsOpenAIResponsesCompactPath(c)
}

func OpenAICompactSessionSeedKeyForTest() string {
	return openAICompactSessionSeedKey
}

func NormalizeOpenAICompactRequestBodyForTest(body []byte) ([]byte, bool, error) {
	return normalizeOpenAICompactRequestBody(body)
}

func isOpenAIResponsesCompactPath(c *gin.Context) bool {
	suffix := strings.TrimSpace(openAIResponsesRequestPathSuffix(c))
	return suffix == "/compact" || strings.HasPrefix(suffix, "/compact/")
}

func normalizeOpenAICompactRequestBody(body []byte) ([]byte, bool, error) {
	if len(body) == 0 {
		return body, false, nil
	}

	normalized := []byte(`{}`)
	// Keep the current Codex /compact schema while still dropping request-scoped
	// fields such as prompt_cache_key, store, and stream.
	for _, field := range []string{
		"model",
		"input",
		"instructions",
		"tools",
		"parallel_tool_calls",
		"reasoning",
		"service_tier",
		"text",
		"previous_response_id",
	} {
		value := gjson.GetBytes(body, field)
		if !value.Exists() {
			continue
		}
		next, err := sjson.SetRawBytes(normalized, field, []byte(value.Raw))
		if err != nil {
			return body, false, fmt.Errorf("normalize compact body %s: %w", field, err)
		}
		normalized = next
	}

	if bytes.Equal(bytes.TrimSpace(body), bytes.TrimSpace(normalized)) {
		return body, false, nil
	}
	return normalized, true, nil
}

func normalizeOpenAICodexCompactReasoningEffortForAccount(c *gin.Context, account *Account, body []byte) ([]byte, bool, error) {
	if account == nil || !account.IsOpenAIOAuth() || !isOpenAIResponsesCompactPath(c) {
		return body, false, nil
	}

	requestedModel := strings.TrimSpace(gjson.GetBytes(body, "model").String())
	effectiveModel := account.GetMappedModel(requestedModel)
	return normalizeOpenAICodexCompactReasoningEffort(body, effectiveModel)
}

func normalizeOpenAICodexCompactReasoningEffort(body []byte, effectiveModel string) ([]byte, bool, error) {
	if !isOpenAIGPT56Model(effectiveModel) ||
		!strings.EqualFold(strings.TrimSpace(gjson.GetBytes(body, "reasoning.effort").String()), "max") {
		return body, false, nil
	}

	// Codex Ultra 在客户端编排层会下发 max；ChatGPT compact 端点目前只接受到
	// xhigh。这里只降级 OpenAI OAuth 的 GPT-5.6 compact 子请求，普通 Responses、
	// API Key 请求和其他平台的 OAuth 请求保留 max。
	normalized, err := sjson.SetBytes(body, "reasoning.effort", "xhigh")
	if err != nil {
		return body, false, fmt.Errorf("normalize codex compact reasoning effort: %w", err)
	}
	return normalized, true, nil
}

func resolveOpenAICompactSessionID(c *gin.Context) string {
	if c != nil {
		if sessionID := strings.TrimSpace(c.GetHeader("session_id")); sessionID != "" {
			return sessionID
		}
		if conversationID := strings.TrimSpace(c.GetHeader("conversation_id")); conversationID != "" {
			return conversationID
		}
		if seed, ok := c.Get(openAICompactSessionSeedKey); ok {
			if seedStr, ok := seed.(string); ok && strings.TrimSpace(seedStr) != "" {
				return strings.TrimSpace(seedStr)
			}
		}
	}
	return uuid.NewString()
}

func openAIResponsesRequestPathSuffix(c *gin.Context) string {
	suffix, ok := sanitizedUpstreamPathSuffix(rawOpenAIResponsesRequestPathSuffix(c))
	if !ok {
		return ""
	}
	return suffix
}

// IsForwardableOpenAIResponsesRequestPath reports whether a Responses suffix
// can be appended to the upstream path without changing its structure.
func IsForwardableOpenAIResponsesRequestPath(c *gin.Context) bool {
	_, ok := sanitizedUpstreamPathSuffix(rawOpenAIResponsesRequestPathSuffix(c))
	return ok
}

func IsOpenAIResponsesInputTokensRequestPath(c *gin.Context) bool {
	return openAIResponsesRequestPathSuffix(c) == "/input_tokens"
}

func rawOpenAIResponsesRequestPathSuffix(c *gin.Context) string {
	if c == nil || c.Request == nil || c.Request.URL == nil {
		return ""
	}
	normalizedPath := strings.TrimRight(strings.TrimSpace(c.Request.URL.Path), "/")
	if normalizedPath == "" {
		return ""
	}
	idx := strings.LastIndex(normalizedPath, "/responses")
	if idx < 0 {
		return ""
	}
	suffix := normalizedPath[idx+len("/responses"):]
	if suffix == "" || suffix == "/" {
		return ""
	}
	if !strings.HasPrefix(suffix, "/") {
		return ""
	}
	return suffix
}

func appendOpenAIResponsesRequestPathSuffix(baseURL, suffix string) string {
	trimmedBase := strings.TrimRight(strings.TrimSpace(baseURL), "/")
	trimmedSuffix, ok := sanitizedUpstreamPathSuffix(suffix)
	if !ok || trimmedBase == "" || trimmedSuffix == "" {
		return trimmedBase
	}
	return trimmedBase + trimmedSuffix
}

func (s *OpenAIGatewayService) replaceModelInResponseBody(body []byte, fromModel, toModel string) []byte {
	if fromModel == "" || toModel == "" || fromModel == toModel {
		return body
	}
	// 上游可能返回与映射名不同的模型名（如带日期版本），统一改回客户端公网模型。
	if m := gjson.GetBytes(body, "model"); m.Type == gjson.String && m.Str != toModel && gjson.ValidBytes(body) {
		newBody, err := sjson.SetBytes(body, "model", toModel)
		if err != nil {
			return body
		}
		return newBody
	}
	return body
}

func getOpenAIReasoningEffortFromReqBody(reqBody map[string]any, requestedModel string) (value string, present bool) {
	if reqBody == nil {
		return "", false
	}

	if effort := latestResponsesInputEffortFromMap(reqBody, recognizedResponsesEffort(requestedModel)); effort != "" {
		return normalizeOpenAIReasoningEffortForModel(effort, requestedModel), true
	}
	// Primary: reasoning.effort
	if reasoning, ok := reqBody["reasoning"].(map[string]any); ok {
		if effort, ok := reasoning["effort"].(string); ok {
			return normalizeOpenAIReasoningEffortForModel(effort, requestedModel), true
		}
	}

	// Fallback: some clients may use a flat field.
	if effort, ok := reqBody["reasoning_effort"].(string); ok {
		return normalizeOpenAIReasoningEffortForModel(effort, requestedModel), true
	}

	return "", false
}

func deriveOpenAIReasoningEffortFromModel(model string) string {
	if strings.TrimSpace(model) == "" {
		return ""
	}

	modelID := strings.TrimSpace(model)
	if strings.Contains(modelID, "/") {
		parts := strings.Split(modelID, "/")
		modelID = parts[len(parts)-1]
	}

	parts := strings.FieldsFunc(strings.ToLower(modelID), func(r rune) bool {
		switch r {
		case '-', '_', ' ':
			return true
		default:
			return false
		}
	})
	if len(parts) == 0 {
		return ""
	}

	return normalizeOpenAIReasoningEffortForModel(parts[len(parts)-1], modelID)
}

// deriveOpenAIReasoningEffortFromModelCandidates 依次对每个候选模型做后缀推导，
// 返回第一个非空结果。
func deriveOpenAIReasoningEffortFromModelCandidates(models []string) string {
	for _, model := range models {
		if value := deriveOpenAIReasoningEffortFromModel(model); value != "" {
			return value
		}
	}
	return ""
}

type openAIRequestView struct {
	body                    []byte
	Model                   string
	Stream                  bool
	PromptCacheKey          string
	PreviousResponseID      string
	HasPreviousResponseID   bool
	ServiceTier             string
	ReasoningEffort         string
	ReasoningEffortTop      string
	MetadataUserID          string
	HasInstructions         bool
	InstructionsEmpty       bool
	InstructionsRaw         string
	StoreIsFalse            bool
	HasParallelToolCalls    bool
	HasTextVerbosity        bool
	TextFormatType          string
	ResponseFormatType      string
	MaxOutputTokens         gjson.Result
	MaxTokens               gjson.Result
	HasMaxCompletionTokens  bool
	HasPromptCacheRetention bool
	HasSafetyIdentifier     bool
	HasPromptCacheOptions   bool
	Input                   gjson.Result
	patches                 []openAIRequestPatch
	patchesDisabled         bool
}

type openAIRequestPatch struct {
	path   string
	delete bool
	value  any
}

func newOpenAIRequestView(body []byte) openAIRequestView {
	if len(body) == 0 {
		return openAIRequestView{InstructionsEmpty: true}
	}

	const (
		modelField uint32 = 1 << iota
		streamField
		promptCacheKeyField
		previousResponseIDField
		serviceTierField
		reasoningField
		reasoningEffortTopField
		metadataField
		instructionsField
		storeField
		parallelToolCallsField
		textVerbosityField
		textFormatTypeField
		responseFormatField
		maxOutputTokensField
		maxTokensField
		maxCompletionTokensField
		promptCacheRetentionField
		safetyIdentifierField
		promptCacheOptionsField
		inputField
		allRequestViewFields = modelField | streamField | promptCacheKeyField |
			previousResponseIDField | serviceTierField | reasoningField | reasoningEffortTopField |
			metadataField | instructionsField | storeField | parallelToolCallsField |
			textVerbosityField | textFormatTypeField | responseFormatField |
			maxOutputTokensField | maxTokensField |
			maxCompletionTokensField | promptCacheRetentionField | safetyIdentifierField |
			promptCacheOptionsField | inputField
	)

	view := openAIRequestView{body: body, InstructionsEmpty: true}
	root := parseRawJSONView(body)
	if !root.IsObject() {
		return view
	}
	var seen uint32
	// parseRawJSONView reads body without copying, so extracted strings alias the
	// body. They flow into usage logs and async tasks that outlive the request, so
	// clone them; otherwise a multi-MB body stays alive after its budget is freed.
	field := func(value gjson.Result) string {
		return strings.Clone(strings.TrimSpace(value.String()))
	}
	root.ForEach(func(key, value gjson.Result) bool {
		switch key.Str {
		case "model":
			if seen&modelField == 0 {
				view.Model = field(value)
				seen |= modelField
			}
		case "stream":
			if seen&streamField == 0 {
				view.Stream = value.Bool()
				seen |= streamField
			}
		case "prompt_cache_key":
			if seen&promptCacheKeyField == 0 {
				view.PromptCacheKey = field(value)
				seen |= promptCacheKeyField
			}
		case "previous_response_id":
			if seen&previousResponseIDField == 0 {
				view.HasPreviousResponseID = true
				view.PreviousResponseID = field(value)
				seen |= previousResponseIDField
			}
		case "service_tier":
			if seen&serviceTierField == 0 {
				view.ServiceTier = field(value)
				seen |= serviceTierField
			}
		case "reasoning":
			if seen&reasoningField == 0 {
				if effort := value.Get("effort"); effort.Exists() {
					view.ReasoningEffort = field(effort)
					seen |= reasoningField
				}
			}
		case "reasoning_effort":
			if seen&reasoningEffortTopField == 0 {
				view.ReasoningEffortTop = field(value)
				seen |= reasoningEffortTopField
			}
		case "metadata":
			if seen&metadataField == 0 {
				if uid := value.Get("user_id"); uid.Exists() {
					view.MetadataUserID = field(uid)
					seen |= metadataField
				}
			}
		case "instructions":
			if seen&instructionsField == 0 {
				view.HasInstructions = true
				view.InstructionsRaw = value.Raw
				view.InstructionsEmpty = value.Type != gjson.String || strings.TrimSpace(value.String()) == ""
				seen |= instructionsField
			}
		case "store":
			if seen&storeField == 0 {
				view.StoreIsFalse = value.Type == gjson.False
				seen |= storeField
			}
		case "parallel_tool_calls":
			if seen&parallelToolCallsField == 0 {
				view.HasParallelToolCalls = true
				seen |= parallelToolCallsField
			}
		case "text":
			if value.IsObject() {
				if seen&textVerbosityField == 0 && value.Get("verbosity").Exists() {
					view.HasTextVerbosity = true
					seen |= textVerbosityField
				}
				if seen&textFormatTypeField == 0 {
					if ft := value.Get("format.type"); ft.Exists() {
						view.TextFormatType = field(ft)
						seen |= textFormatTypeField
					}
				}
			}
		case "response_format":
			if seen&responseFormatField == 0 && value.IsObject() {
				if rt := value.Get("type"); rt.Exists() {
					view.ResponseFormatType = field(rt)
					seen |= responseFormatField
				}
			}
		case "max_output_tokens":
			if seen&maxOutputTokensField == 0 {
				view.MaxOutputTokens = value
				seen |= maxOutputTokensField
			}
		case "max_tokens":
			if seen&maxTokensField == 0 {
				view.MaxTokens = value
				seen |= maxTokensField
			}
		case "max_completion_tokens":
			if seen&maxCompletionTokensField == 0 {
				view.HasMaxCompletionTokens = true
				seen |= maxCompletionTokensField
			}
		case "prompt_cache_retention":
			if seen&promptCacheRetentionField == 0 {
				view.HasPromptCacheRetention = true
				seen |= promptCacheRetentionField
			}
		case "safety_identifier":
			if seen&safetyIdentifierField == 0 {
				view.HasSafetyIdentifier = true
				seen |= safetyIdentifierField
			}
		case "prompt_cache_options":
			if seen&promptCacheOptionsField == 0 {
				view.HasPromptCacheOptions = true
				seen |= promptCacheOptionsField
			}
		case "input":
			if seen&inputField == 0 {
				view.Input = value
				seen |= inputField
			}
		}
		return seen != allRequestViewFields
	})
	return view
}

// Decode 保留阶段一既有 full-map 行为；后续阶段会把调用点下沉到复杂分支。
func (v openAIRequestView) Decode(c *gin.Context) (map[string]any, error) {
	return getOpenAIRequestBodyMap(c, v.body)
}

func (v *openAIRequestView) MarkPatchSet(path string, value any) {
	if v == nil || v.patchesDisabled {
		return
	}
	path = strings.TrimSpace(path)
	if !isSimpleOpenAIRequestPatchPath(path) {
		v.DisablePatches()
		return
	}
	v.patches = append(v.patches, openAIRequestPatch{path: path, value: value})
}

func (v *openAIRequestView) MarkPatchDelete(path string) {
	if v == nil || v.patchesDisabled {
		return
	}
	path = strings.TrimSpace(path)
	if !isSimpleOpenAIRequestPatchPath(path) {
		v.DisablePatches()
		return
	}
	v.patches = append(v.patches, openAIRequestPatch{path: path, delete: true})
}

func isSimpleOpenAIRequestPatchPath(path string) bool {
	if path == "" || strings.ContainsRune(path, '\\') {
		return false
	}
	for _, part := range strings.Split(path, ".") {
		if strings.TrimSpace(part) == "" {
			return false
		}
	}
	return true
}

func (v *openAIRequestView) DisablePatches() {
	if v == nil {
		return
	}
	v.patchesDisabled = true
	v.patches = nil
}

func (v openAIRequestView) HasPatches() bool {
	return !v.patchesDisabled && len(v.patches) > 0
}

func (v openAIRequestView) ApplyPatches() ([]byte, error) {
	if v.patchesDisabled || len(v.patches) == 0 {
		return nil, errors.New("openai request patches disabled")
	}
	if body, applied, err := applyOpenAIRequestSetPatches(v.body, v.patches); applied {
		return body, err
	}
	body := v.body
	for _, patch := range v.patches {
		var err error
		if patch.delete {
			body, err = sjson.DeleteBytes(body, patch.path)
		} else {
			body, err = sjson.SetBytes(body, patch.path, patch.value)
		}
		if err != nil {
			return nil, err
		}
	}
	return body, nil
}

func setOpenAIRequestMapPath(reqBody map[string]any, path string, value any) {
	path = strings.TrimSpace(path)
	if reqBody == nil || path == "" {
		return
	}
	parts := strings.Split(path, ".")
	current := reqBody
	for _, part := range parts[:len(parts)-1] {
		part = strings.TrimSpace(part)
		if part == "" {
			return
		}
		next, _ := current[part].(map[string]any)
		if next == nil {
			next = map[string]any{}
			current[part] = next
		}
		current = next
	}
	last := strings.TrimSpace(parts[len(parts)-1])
	if last != "" {
		current[last] = value
	}
}

func deleteOpenAIRequestMapPath(reqBody map[string]any, path string) {
	path = strings.TrimSpace(path)
	if reqBody == nil || path == "" {
		return
	}
	parts := strings.Split(path, ".")
	current := reqBody
	for _, part := range parts[:len(parts)-1] {
		part = strings.TrimSpace(part)
		if part == "" {
			return
		}
		next, _ := current[part].(map[string]any)
		if next == nil {
			return
		}
		current = next
	}
	last := strings.TrimSpace(parts[len(parts)-1])
	if last != "" {
		delete(current, last)
	}
}

func extractOpenAIRequestMetaFromBody(body []byte) (model string, stream bool, promptCacheKey string) {
	view := newOpenAIRequestView(body)
	return view.Model, view.Stream, view.PromptCacheKey
}

func stripOpenAIInternalInputMetadataDecoded(reqBody map[string]any) bool {
	input, _ := reqBody["input"].([]any)
	changed := false
	for _, value := range input {
		item, ok := value.(map[string]any)
		if !ok {
			continue
		}
		if _, exists := item["internal_chat_message_metadata_passthrough"]; exists {
			delete(item, "internal_chat_message_metadata_passthrough")
			changed = true
		}
	}
	return changed
}

// stripOAuthInputMetadata removes fields on input items only. Rebuild the
// input array once rather than copying the whole history for each deletion.
func stripOAuthInputMetadata(body []byte) ([]byte, bool, error) {
	input := parseRawJSONView(body).Get("input")
	if !input.IsArray() {
		return body, false, nil
	}
	const field = "internal_chat_message_metadata_passthrough"
	hasMetadata := false
	input.ForEach(func(_, item gjson.Result) bool {
		hasMetadata = item.IsObject() && item.Get(field).Exists()
		return !hasMetadata
	})
	if !hasMetadata {
		return body, false, nil
	}

	// Clean each item locally, then rebuild the request once. Deleting by
	// input.N on the full body copies the entire history for every message.
	var items []string
	var normalizeErr error
	input.ForEach(func(_, item gjson.Result) bool {
		raw := item.Raw
		if item.IsObject() && item.Get(field).Exists() {
			raw, normalizeErr = sjson.Delete(raw, field)
			if normalizeErr != nil {
				return false
			}
		}
		items = append(items, raw)
		return true
	})
	if normalizeErr != nil {
		return body, false, fmt.Errorf("normalize oauth input metadata: %w", normalizeErr)
	}
	return replaceOpenAIRawInput(body, input, items), true, nil
}

// normalizeOpenAIPassthroughOAuthBody 将透传 OAuth 请求体收敛为旧链路关键行为：
// 1) 删除 ChatGPT internal API 不支持的顶层 Responses 参数
// 2) store=false 3) 非 compact 保持 stream=true；compact 强制 stream=false
func normalizeOpenAIPassthroughOAuthBody(body []byte, compact bool) ([]byte, bool, error) {
	if len(body) == 0 {
		return body, false, nil
	}

	normalized := body
	changed := false

	for _, field := range openAIChatGPTInternalUnsupportedFields {
		if value := gjson.GetBytes(normalized, field); !value.Exists() {
			continue
		}
		next, err := sjson.DeleteBytes(normalized, field)
		if err != nil {
			return body, false, fmt.Errorf("normalize passthrough body delete %s: %w", field, err)
		}
		normalized = next
		changed = true
	}

	if inputResult := parseRawJSONView(normalized).Get("input"); inputResult.Exists() {
		switch {
		case inputResult.Type == gjson.String:
			text := inputResult.String()
			var inputValue any
			if strings.TrimSpace(text) != "" {
				inputValue = []any{map[string]any{
					"type": "message", "role": "user", "content": text,
				}}
			} else {
				inputValue = []any{}
			}
			next, err := sjson.SetBytes(normalized, "input", inputValue)
			if err != nil {
				return body, false, fmt.Errorf("normalize passthrough body input string: %w", err)
			}
			normalized = next
			changed = true
		case inputResult.Type == gjson.JSON && !inputResult.IsArray():
			next, err := sjson.SetRawBytes(normalized, "input", []byte("["+inputResult.Raw+"]"))
			if err != nil {
				return body, false, fmt.Errorf("normalize passthrough body input object: %w", err)
			}
			normalized = next
			changed = true
		}
	}

	cleaned, stripped, err := stripOAuthInputMetadata(normalized)
	if err != nil {
		return body, false, err
	}
	normalized = cleaned
	changed = changed || stripped

	if compact {
		if store := gjson.GetBytes(normalized, "store"); store.Exists() {
			next, err := sjson.DeleteBytes(normalized, "store")
			if err != nil {
				return body, false, fmt.Errorf("normalize passthrough body delete store: %w", err)
			}
			normalized = next
			changed = true
		}
		if stream := gjson.GetBytes(normalized, "stream"); stream.Exists() {
			next, err := sjson.DeleteBytes(normalized, "stream")
			if err != nil {
				return body, false, fmt.Errorf("normalize passthrough body delete stream: %w", err)
			}
			normalized = next
			changed = true
		}
	} else {
		if store := gjson.GetBytes(normalized, "store"); !store.Exists() || store.Type != gjson.False {
			next, err := sjson.SetBytes(normalized, "store", false)
			if err != nil {
				return body, false, fmt.Errorf("normalize passthrough body store=false: %w", err)
			}
			normalized = next
			changed = true
		}
		if stream := gjson.GetBytes(normalized, "stream"); !stream.Exists() || stream.Type != gjson.True {
			next, err := sjson.SetBytes(normalized, "stream", true)
			if err != nil {
				return body, false, fmt.Errorf("normalize passthrough body stream=true: %w", err)
			}
			normalized = next
			changed = true
		}
	}

	return normalized, changed, nil
}

func isOpenAICodexModel(model string) bool {
	return strings.Contains(strings.ToLower(strings.TrimSpace(model)), "codex")
}

func extractOpenAIReasoningEffortFromView(view openAIRequestView, modelCandidates ...string) *string {
	model := firstNonEmpty(modelCandidates...)
	_, reasoningEffort := latestResponsesInputEffort(view.body, recognizedResponsesEffort(model))
	if reasoningEffort == "" {
		reasoningEffort = view.ReasoningEffort
	}
	if reasoningEffort == "" {
		reasoningEffort = view.ReasoningEffortTop
	}
	if reasoningEffort != "" {
		normalized := normalizeOpenAIReasoningEffortForModel(reasoningEffort, model)
		if normalized == "" {
			return nil
		}
		return &normalized
	}

	value := deriveOpenAIReasoningEffortFromModelCandidates(modelCandidates)
	if value == "" {
		return nil
	}
	return &value
}

// extractOpenAIReasoningEffortFromBody 按优先级传入模型候选（如 upstreamModel,
// billingModel, originalModel）：显式 effort 的模型归一化（max 保留判定）用第一个
// 非空候选；body 未携带 effort 时的模型后缀推导依次尝试每个候选——OAuth 的
// normalizeCodexModel 会剥掉 upstreamModel 的 effort 后缀，只有原始模型名还留着。
func extractOpenAIReasoningEffortFromBody(body []byte, modelCandidates ...string) *string {
	model := firstNonEmpty(modelCandidates...)
	_, reasoningEffort := latestResponsesInputEffort(body, recognizedResponsesEffort(model))
	if reasoningEffort == "" {
		reasoningEffort = strings.TrimSpace(gjson.GetBytes(body, "reasoning.effort").String())
	}
	if reasoningEffort == "" {
		reasoningEffort = strings.TrimSpace(gjson.GetBytes(body, "reasoning_effort").String())
	}
	if reasoningEffort != "" {
		normalized := normalizeOpenAIReasoningEffortForModel(reasoningEffort, model)
		if normalized == "" {
			return nil
		}
		return &normalized
	}

	value := deriveOpenAIReasoningEffortFromModelCandidates(modelCandidates)
	if value == "" {
		return nil
	}
	return &value
}

func extractOpenAIServiceTier(reqBody map[string]any) *string {
	if reqBody == nil {
		return nil
	}
	raw, ok := reqBody["service_tier"].(string)
	if !ok {
		return nil
	}
	return normalizeOpenAIServiceTier(raw)
}

func extractOpenAIServiceTierFromBody(body []byte) *string {
	if len(body) == 0 {
		return nil
	}
	return normalizeOpenAIServiceTier(gjson.GetBytes(body, "service_tier").String())
}

func normalizeOpenAIServiceTier(raw string) *string {
	value := strings.ToLower(strings.TrimSpace(raw))
	if value == "" {
		return nil
	}
	if value == "fast" {
		value = "priority"
	}
	// Preserve official tier values for request forwarding and returned usage.
	// 真未知值仍返回 nil，由 normalizeResponsesBodyServiceTier 从 body 中删除。
	switch value {
	case "priority", "flex", "auto", "default", "scale", "ultrafast":
		return &value
	default:
		return nil
	}
}

// OpenAIFastBlockedError indicates a request was rejected by the OpenAI fast
// policy (action=block). Mirrors BetaBlockedError on the Claude side.
type OpenAIFastBlockedError struct {
	Message string
}

func (e *OpenAIFastBlockedError) Error() string { return e.Message }

// evaluateOpenAIFastPolicy returns the action and error message that should be
// applied for a request with the given account/model/service_tier. When the
// policy service is unavailable or no rule matches, it returns
// (BetaPolicyActionPass, "") so callers can short-circuit safely.
//
// Matching rules:
//   - Scope filters by account type (all / oauth / apikey / bedrock)
//   - UserIDs, when present, filters by the trusted Sub2API user that owns the API key
//   - ServiceTier must be empty (= any), "all", or equal the normalized tier
//   - ModelWhitelist narrows the rule to specific models; FallbackAction
//     handles the non-matching case (default: pass)
//   - User-specific rules take precedence over global rules; each group keeps
//     the configured first-match order
//
// 与 Claude BetaPolicy 的差异（保留首条匹配 short-circuit）：
//   - BetaPolicy 处理的是 anthropic-beta header 中的 token 集合，不同
//     规则可能针对不同 token，filter 需要累加成 set；block 则 first-match。
//   - OpenAI fast policy 操作的是单个字段 service_tier：filter 即删字段，
//     没有可累加的对象。一次请求只携带一个 service_tier，规则的 tier
//     维度天然互斥；同一 (scope, tier) 下若多条规则的 model whitelist
//     发生重叠，admin 可通过规则顺序明确意图。因此采用 first-match 而
//     非 BetaPolicy 那样的"block 覆盖 filter 覆盖 pass"语义。
func (s *OpenAIGatewayService) evaluateOpenAIFastPolicy(ctx context.Context, account *Account, model, serviceTier string) (action, errMsg string) {
	if s == nil || s.settingService == nil {
		return BetaPolicyActionPass, ""
	}
	tier := strings.ToLower(strings.TrimSpace(serviceTier))
	if tier == "" {
		return BetaPolicyActionPass, ""
	}
	settings := openAIFastPolicySettingsFromContext(ctx)
	if settings == nil {
		fetched, err := s.settingService.GetOpenAIFastPolicySettings(ctx)
		if err != nil || fetched == nil {
			return BetaPolicyActionPass, ""
		}
		settings = fetched
	}
	return evaluateOpenAIFastPolicyWithSettings(settings, openAIFastPolicyUserID(ctx), account, model, tier)
}

func (s *OpenAIGatewayService) shouldForceOpenAIFastPriorityForMissingTier(ctx context.Context, account *Account, model string) bool {
	if account == nil || account.Platform != PlatformOpenAI {
		return false
	}
	action, _ := s.evaluateOpenAIFastPolicy(ctx, account, model, OpenAIFastTierMissing)
	return action == OpenAIFastPolicyActionForcePriority
}

// evaluateOpenAIFastPolicyWithSettings is the pure-function core extracted so
// long-lived sessions (e.g. WS) can prefetch settings once and avoid hitting
// the settingService on every frame. See WSSession entry and
// openAIFastPolicySettingsFromContext for the caching glue.
func evaluateOpenAIFastPolicyWithSettings(settings *OpenAIFastPolicySettings, userID int64, account *Account, model, tier string) (action, errMsg string) {
	if settings == nil {
		return BetaPolicyActionPass, ""
	}
	isOAuth := account != nil && account.IsOAuth()
	isBedrock := account != nil && account.IsBedrock()

	// 用户专属规则先于全局规则。规则组内仍按配置顺序首条命中，允许
	// 管理员为某位用户配置例外，而不被先出现的全局规则覆盖。
	for _, userScoped := range []bool{true, false} {
		for _, rule := range settings.Rules {
			if (len(rule.UserIDs) > 0) != userScoped || !openAIFastPolicyUserMatches(rule.UserIDs, userID) {
				continue
			}
			if !betaPolicyScopeMatches(rule.Scope, isOAuth, isBedrock) {
				continue
			}
			ruleTier := strings.ToLower(strings.TrimSpace(rule.ServiceTier))
			if tier == OpenAIFastTierMissing {
				if ruleTier != OpenAIFastTierMissing {
					continue
				}
			} else if ruleTier != "" && ruleTier != OpenAIFastTierAny && ruleTier != tier {
				continue
			}
			eff := BetaPolicyRule{
				Action:               rule.Action,
				ErrorMessage:         rule.ErrorMessage,
				ModelWhitelist:       rule.ModelWhitelist,
				FallbackAction:       rule.FallbackAction,
				FallbackErrorMessage: rule.FallbackErrorMessage,
			}
			return resolveRuleAction(eff, model)
		}
	}
	return BetaPolicyActionPass, ""
}

func openAIFastPolicyUserID(ctx context.Context) int64 {
	if ctx == nil {
		return 0
	}
	userID, _ := ctx.Value(ctxkey.UserID).(int64)
	if userID <= 0 {
		return 0
	}
	return userID
}

func openAIFastPolicyUserMatches(ruleUserIDs []int64, userID int64) bool {
	if len(ruleUserIDs) == 0 {
		return true
	}
	for _, ruleUserID := range ruleUserIDs {
		if ruleUserID == userID {
			return true
		}
	}
	return false
}

// openAIFastPolicyCtxKey 是 context 中预取的 OpenAIFastPolicySettings 缓存
// 键，仅用于 WebSocket 长会话内多帧复用同一份策略快照，避免每帧 DB 命中。
//
// Trade-off：策略变更不会影响当前 WS session（只影响新 session）。这是
// 有意为之 —— 对长会话来说，"策略一致性"比"立刻生效"更重要，且 Claude
// BetaPolicy 的 gin.Context 缓存也是同样取舍。需要 hot-reload 时管理员
// 可以通过踢断 session 强制刷新。
type openAIFastPolicyCtxKeyType struct{}

var openAIFastPolicyCtxKey = openAIFastPolicyCtxKeyType{}

// withOpenAIFastPolicyContext 将一份 settings 快照绑定到 context，供该 ctx
// 衍生 goroutine 中的 evaluateOpenAIFastPolicy 复用。
func withOpenAIFastPolicyContext(ctx context.Context, settings *OpenAIFastPolicySettings) context.Context {
	if ctx == nil || settings == nil {
		return ctx
	}
	return context.WithValue(ctx, openAIFastPolicyCtxKey, settings)
}

func openAIFastPolicySettingsFromContext(ctx context.Context) *OpenAIFastPolicySettings {
	if ctx == nil {
		return nil
	}
	if v, ok := ctx.Value(openAIFastPolicyCtxKey).(*OpenAIFastPolicySettings); ok {
		return v
	}
	return nil
}

// openAIGroupForcesFast 报告可信请求分组是否对该 OpenAI 平台请求强制
// service_tier=priority。分组标志只在 openai / composite 平台生效，且要求
// 请求上下文携带已校验的分组快照。
func openAIGroupForcesFast(ctx context.Context, account *Account) bool {
	if ctx == nil || account == nil || account.Platform != PlatformOpenAI {
		return false
	}
	group, _ := ctx.Value(ctxkey.Group).(*Group)
	if !IsGroupContextValid(group) || !groupSupportsOpenAIFast(group.Platform) {
		return false
	}
	return group.ForceOpenAIFast
}

// applyOpenAIFastPolicyToBody applies the OpenAI fast policy to a raw request
// body. When action=filter it removes the service_tier field; when
// action=block it returns (body, *OpenAIFastBlockedError). On pass it
// normalizes the service_tier value (e.g. client alias "fast" → "priority").
// action=force_priority rewrites any matched known tier to "priority". Before
// the global policy is evaluated, a trusted request Group with
// ForceOpenAIUltrafast takes precedence for supported models; otherwise
// ForceOpenAIFast sets service_tier to "priority". The global policy remains authoritative.
//
// Rationale for normalize-on-pass: chat-completions / messages 入口在调用本
// 函数之前已经通过 normalizeResponsesBodyServiceTier 把 service_tier 归一化
// 到了上游可识别值；passthrough（OpenAI 自动透传） / native /responses 等
// 入口没有这一前置步骤，pass 路径下若不在此处归一化，"fast" 就会被原样
// 透传到 OpenAI 上游导致 400/拒绝。把归一化收敛到本函数，所有入口行为一致。
func (s *OpenAIGatewayService) applyOpenAIFastPolicyToBody(ctx context.Context, account *Account, model string, body []byte) ([]byte, error) {
	if len(body) == 0 {
		return body, nil
	}
	if forcedTier := openAIGroupForcedServiceTier(ctx, account, model); forcedTier != "" {
		updated, err := sjson.SetBytes(body, "service_tier", forcedTier)
		if err != nil {
			return body, fmt.Errorf("force group service_tier %s on body: %w", forcedTier, err)
		}
		body = updated
	}
	rawTier := gjson.GetBytes(body, "service_tier").String()
	if rawTier == "" {
		if s.shouldForceOpenAIFastPriorityForMissingTier(ctx, account, model) {
			updated, err := sjson.SetBytes(body, "service_tier", OpenAIFastTierPriority)
			if err != nil {
				return body, fmt.Errorf("force missing service_tier priority on body: %w", err)
			}
			return updated, nil
		}
		return body, nil
	}
	normTier := normalizedOpenAIServiceTierValue(rawTier)
	if normTier == "" {
		return body, nil
	}
	action, errMsg := s.evaluateOpenAIFastPolicy(ctx, account, model, normTier)
	switch action {
	case BetaPolicyActionBlock:
		msg := errMsg
		if msg == "" {
			msg = fmt.Sprintf("openai service_tier=%s is not allowed for model %s", normTier, model)
		}
		return body, &OpenAIFastBlockedError{Message: msg}
	case BetaPolicyActionFilter:
		trimmed, err := sjson.DeleteBytes(body, "service_tier")
		if err != nil {
			return body, fmt.Errorf("strip service_tier from body: %w", err)
		}
		return trimmed, nil
	case OpenAIFastPolicyActionForcePriority:
		updated, err := sjson.SetBytes(body, "service_tier", OpenAIFastTierPriority)
		if err != nil {
			return body, fmt.Errorf("force service_tier priority on body: %w", err)
		}
		return updated, nil
	default:
		// pass：把别名（如 "fast"）写回为规范值（"priority"）。
		if normTier == rawTier {
			return body, nil
		}
		updated, err := sjson.SetBytes(body, "service_tier", normTier)
		if err != nil {
			return body, fmt.Errorf("normalize service_tier on pass: %w", err)
		}
		return updated, nil
	}
}

// writeOpenAIFastPolicyBlockedResponse writes a 403 JSON response for a
// request blocked by the OpenAI fast policy.
func writeOpenAIFastPolicyBlockedResponse(c *gin.Context, err *OpenAIFastBlockedError) {
	if c == nil || err == nil {
		return
	}
	MarkOpsClientBusinessLimited(c, OpsClientBusinessLimitedReasonLocalPolicyDenied)
	// body-signal compact 心跳可能已把响应头提交为 200（长排队后才进入
	// Forward），此时以 response.failed 终止事件回传；未提交时先停拍再写
	// JSON，保持原状态码语义（#3887）。
	if StopOpenAICompactSSEKeepaliveCommitted(c) {
		writeOpenAICompactSSEFailureMessage(c, http.StatusForbidden, "permission_error", err.Message)
		return
	}
	c.JSON(http.StatusForbidden, gin.H{
		"error": gin.H{
			"type":    "permission_error",
			"message": err.Message,
		},
	})
}

// writeOpenAIReasoningEffortPolicyDeniedResponse writes a 403 JSON response
// (or a Responses SSE failure event when compact/slot-wait keepalive already
// committed HTTP 200 text/event-stream headers) for a request denied by the
// group reasoning effort policy.
func writeOpenAIReasoningEffortPolicyDeniedResponse(c *gin.Context, err error) {
	if c == nil || err == nil {
		return
	}
	MarkOpsClientBusinessLimited(c, OpsClientBusinessLimitedReasonLocalPolicyDenied)
	MarkResponseCommitted(c)
	if StopOpenAICompactSSEKeepaliveCommitted(c) ||
		(c.Writer != nil && c.Writer.Written() && strings.HasPrefix(c.Writer.Header().Get("Content-Type"), "text/event-stream")) {
		writeOpenAICompactSSEFailureMessage(c, http.StatusForbidden, "permission_error", err.Error())
		return
	}
	if c.Writer == nil {
		return
	}
	c.JSON(http.StatusForbidden, gin.H{
		"error": gin.H{
			"type":    "permission_error",
			"message": err.Error(),
		},
	})
}

// applyOpenAIFastPolicyToWSResponseCreate evaluates the OpenAI fast policy
// against a single client→upstream WebSocket frame whose top-level
// "type"=="response.create". It mirrors the HTTP-side
// applyOpenAIFastPolicyToBody contract but operates on a Realtime/Responses
// WS payload:
//
//   - pass: keeps service_tier, normalizing aliases such as "fast" to "priority"
//   - filter: returns a copy with top-level service_tier removed
//   - force_priority: keeps service_tier and rewrites it to "priority"
//   - block: returns (frame, *OpenAIFastBlockedError)
//
// Only frames whose "type" field strictly equals "response.create" are
// inspected/mutated. Any other frame type — including the empty string —
// passes through untouched. The OpenAI Realtime client-event spec requires
// "type" to be set, so an empty type is treated as a malformed frame we do
// not police; the upstream is the source of truth for rejecting it.
//
// service_tier lives at the top level of response.create — same as the
// Responses HTTP body shape (see openai_gateway_chat_completions.go:304 +
// extractOpenAIServiceTierFromBody at line 5593, and the test fixture at
// openai_ws_forwarder_ingress_session_test.go:402). We therefore only need
// to inspect / strip the top-level field; there is no nested form in the
// schema today.
//
// The caller is responsible for choosing the upstream model passed in —
// this helper does not re-derive it.
func (s *OpenAIGatewayService) applyOpenAIFastPolicyToWSResponseCreate(
	ctx context.Context,
	account *Account,
	model string,
	frame []byte,
) ([]byte, *OpenAIFastBlockedError, error) {
	if len(frame) == 0 {
		return frame, nil, nil
	}
	if !gjson.ValidBytes(frame) {
		return frame, nil, nil
	}
	frameType := strings.TrimSpace(gjson.GetBytes(frame, "type").String())
	// Strict match: only response.create is policy-checked. Empty / other
	// types pass through untouched so we never accidentally strip fields
	// from response.cancel, conversation.item.create, or any future
	// client-event the spec adds. The Realtime spec requires "type" on
	// every client event, so an empty type is malformed input — let the
	// upstream reject it rather than guessing at our layer.
	if frameType != "response.create" {
		return frame, nil, nil
	}
	if forcedTier := openAIGroupForcedServiceTier(ctx, account, model); forcedTier != "" {
		updated, err := sjson.SetBytes(frame, "service_tier", forcedTier)
		if err != nil {
			return frame, nil, fmt.Errorf("force group service_tier %s in ws frame: %w", forcedTier, err)
		}
		frame = updated
	}
	rawTier := gjson.GetBytes(frame, "service_tier").String()
	if rawTier == "" {
		if s.shouldForceOpenAIFastPriorityForMissingTier(ctx, account, model) {
			updated, err := sjson.SetBytes(frame, "service_tier", OpenAIFastTierPriority)
			if err != nil {
				return frame, nil, fmt.Errorf("force missing service_tier priority in ws frame: %w", err)
			}
			return updated, nil, nil
		}
		return frame, nil, nil
	}
	normTier := normalizedOpenAIServiceTierValue(rawTier)
	if normTier == "" {
		return frame, nil, nil
	}
	action, errMsg := s.evaluateOpenAIFastPolicy(ctx, account, model, normTier)
	switch action {
	case BetaPolicyActionBlock:
		msg := errMsg
		if msg == "" {
			msg = fmt.Sprintf("openai service_tier=%s is not allowed for model %s", normTier, model)
		}
		return frame, &OpenAIFastBlockedError{Message: msg}, nil
	case BetaPolicyActionFilter:
		trimmed, err := sjson.DeleteBytes(frame, "service_tier")
		if err != nil {
			return frame, nil, fmt.Errorf("strip service_tier from ws frame: %w", err)
		}
		return trimmed, nil, nil
	case OpenAIFastPolicyActionForcePriority:
		updated, err := sjson.SetBytes(frame, "service_tier", OpenAIFastTierPriority)
		if err != nil {
			return frame, nil, fmt.Errorf("force service_tier priority in ws frame: %w", err)
		}
		return updated, nil, nil
	default:
		if normTier == rawTier {
			return frame, nil, nil
		}
		updated, err := sjson.SetBytes(frame, "service_tier", normTier)
		if err != nil {
			return frame, nil, fmt.Errorf("normalize service_tier in ws frame: %w", err)
		}
		return updated, nil, nil
	}
}

// newOpenAIFastPolicyWSEventID returns a Realtime-style event_id for a
// server-emitted error event. Matches the loose "evt_<rand>" convention used
// by upstream Realtime servers; the exact value is not load-bearing and is
// only required for client-side log correlation. We reuse the existing
// google/uuid dependency rather than pulling a new one.
func newOpenAIFastPolicyWSEventID() string {
	id, err := uuid.NewRandom()
	if err != nil {
		// Extremely unlikely; fall back to a fixed prefix so the field is
		// still non-empty and the schema stays self-consistent.
		return "evt_openai_fast_policy"
	}
	// Strip dashes so it visually matches "evt_<hex>" rather than UUID v4
	// canonical form, mirroring what real Realtime traces look like.
	return "evt_" + strings.ReplaceAll(id.String(), "-", "")
}

// buildOpenAIFastPolicyBlockedWSEvent renders an OpenAI Realtime/Responses
// style "error" event payload for a request blocked by the OpenAI fast
// policy. The shape mirrors Realtime error events as observed in upstream
// traces and per the spec's server "error" event:
//
//	{
//	  "event_id": "evt_<random>",
//	  "type": "error",
//	  "error": {
//	    "type": "invalid_request_error",
//	    "code": "policy_violation",
//	    "message": "..."
//	  }
//	}
//
// event_id lets clients correlate the rejection in their logs; "code" gives
// programmatic clients a stable identifier (HTTP-side equivalent is the
// 403 permission_error JSON body).
func buildOpenAIFastPolicyBlockedWSEvent(err *OpenAIFastBlockedError) []byte {
	if err == nil {
		return nil
	}
	eventID := newOpenAIFastPolicyWSEventID()
	payload, mErr := json.Marshal(map[string]any{
		"event_id": eventID,
		"type":     "error",
		"error": map[string]any{
			"type":    "invalid_request_error",
			"code":    "policy_violation",
			"message": err.Message,
		},
	})
	if mErr != nil {
		// Fallback to a minimal hand-rolled payload; Marshal of the literal
		// shape above should never fail in practice.
		return []byte(`{"event_id":"` + eventID + `","type":"error","error":{"type":"invalid_request_error","code":"policy_violation","message":"openai fast policy blocked this request"}}`)
	}
	return payload
}

func openAIRequestBodyMayContainImageInput(body []byte) bool {
	if len(body) == 0 {
		return false
	}
	root := parseRawJSONView(body)
	input := root.Get("input")
	messages := root.Get("messages.#-1")
	return openAIJSONValueMayContainImageInput(input) || openAIJSONValueMayContainImageInput(messages)
}

func openAIJSONValueMayContainImageInput(value gjson.Result) bool {
	if !value.Exists() {
		return false
	}
	if value.IsArray() {
		found := false
		value.ForEach(func(_, item gjson.Result) bool {
			if openAIJSONValueMayContainImageInput(item) {
				found = true
				return false
			}
			return true
		})
		return found
	}
	if value.IsObject() {
		if strings.TrimSpace(value.Get("type").String()) == "input_image" || value.Get("image_url").Exists() {
			return true
		}
		return openAIJSONValueMayContainImageInput(value.Get("content"))
	}
	return false
}

var openAIBase64PrefixBytes = []byte("base64,")

func openAIRequestBodyMayContainEmptyBase64InputImage(body []byte) bool {
	if len(body) == 0 || !openAIRequestBodyMayContainEmptyBase64DataURI(body) || !openAIRequestBodyMayContainInputImageToken(body) {
		return false
	}
	input := parseRawJSONView(body).Get("input")
	if !input.Exists() {
		return false
	}
	return openAIJSONValueMayContainEmptyBase64InputImage(input)
}

// openAIRequestBodyMayContainEmptyBase64DataURI 检查请求体是否存在可能解码为空 base64 data URI 的候选片段。
// 非空 base64 图片在 "base64," 后紧跟 ASCII base64 字符，单字节即可跳过；
// 仅当存在 \u 平面 ASCII 转义、或某个 "base64," 后紧跟纯空白/转义并以引号结束时返回 true。
func openAIRequestBodyMayContainEmptyBase64DataURI(body []byte) bool {
	if JSONMayEscapePlainASCII(body) {
		return true
	}
	rest := body
	for {
		idx := bytes.Index(rest, openAIBase64PrefixBytes)
		if idx < 0 {
			return false
		}
		i := idx + len(openAIBase64PrefixBytes)
		for i < len(rest) {
			b := rest[i]
			switch b {
			case '"':
				return true
			case ' ', '\t', '\n', '\r':
				i++
			case '\\':
				if i+1 >= len(rest) {
					return true
				}
				switch rest[i+1] {
				case 't', 'n', 'r', 'f', 'u':
					// 可能是转义空白（如 \n/\t/\u0020/\u3000），继续或保守放行
					if rest[i+1] == 'u' {
						return true
					}
					i += 2
				default:
					// 非空白转义（如 \/），不为空
					goto nextMatch
				}
			default:
				if b >= 0x80 {
					// 可能是多字节 Unicode 空白，保守交由结构扫描判定
					return true
				}
				goto nextMatch
			}
		}
		if i >= len(rest) {
			return true
		}
	nextMatch:
		rest = rest[idx+len(openAIBase64PrefixBytes):]
	}
}

func openAIRequestBodyMayContainInputImageToken(body []byte) bool {
	if bytes.Contains(body, []byte("input_image")) {
		return true
	}
	// JSON 字符串任意字符都可能被 unicode escape，遇到 \u 时交给 gjson 解码后的结构扫描兜底。
	return bytes.Contains(body, []byte("\\u"))
}

func openAIJSONValueMayContainEmptyBase64InputImage(value gjson.Result) bool {
	if !value.Exists() {
		return false
	}
	if value.IsArray() {
		found := false
		value.ForEach(func(_, item gjson.Result) bool {
			if openAIJSONValueMayContainEmptyBase64InputImage(item) {
				found = true
				return false
			}
			return true
		})
		return found
	}
	if value.IsObject() {
		var (
			itemType     string
			imageURL     string
			content      gjson.Result
			seenType     bool
			seenImageURL bool
			seenContent  bool
		)
		value.ForEach(func(key, v gjson.Result) bool {
			switch key.Str {
			case "type":
				if !seenType {
					seenType = true
					itemType = strings.TrimSpace(v.String())
				}
			case "image_url":
				if !seenImageURL {
					seenImageURL = true
					imageURL = v.String()
				}
			case "content":
				if !seenContent {
					seenContent = true
					content = v
				}
			}
			return !seenType || !seenImageURL || !seenContent
		})
		if itemType == "input_image" && isEmptyBase64DataURI(imageURL) {
			return true
		}
		if seenContent {
			return openAIJSONValueMayContainEmptyBase64InputImage(content)
		}
		return false
	}
	return false
}

func sanitizeEmptyBase64InputImagesInOpenAIBody(body []byte) ([]byte, bool, error) {
	if !openAIRequestBodyMayContainEmptyBase64InputImage(body) {
		return body, false, nil
	}

	var reqBody map[string]any
	if err := json.Unmarshal(body, &reqBody); err != nil {
		return body, false, fmt.Errorf("sanitize request body: %w", err)
	}
	if !sanitizeEmptyBase64InputImagesInOpenAIRequestBodyMap(reqBody) {
		return body, false, nil
	}
	normalized, err := marshalOpenAIUpstreamJSON(reqBody)
	if err != nil {
		return body, false, fmt.Errorf("serialize sanitized request body: %w", err)
	}
	return normalized, true, nil
}

func sanitizeEmptyBase64InputImagesInOpenAIRequestBodyMap(reqBody map[string]any) bool {
	if reqBody == nil {
		return false
	}
	input, ok := reqBody["input"]
	if !ok {
		return false
	}
	normalizedInput, changed := sanitizeEmptyBase64InputImagesInOpenAIInput(input)
	if !changed {
		return false
	}
	reqBody["input"] = normalizedInput
	return true
}

func sanitizeEmptyBase64InputImagesInOpenAIInput(input any) (any, bool) {
	items, ok := input.([]any)
	if !ok {
		return input, false
	}

	normalizedItems := make([]any, 0, len(items))
	changed := false
	for _, item := range items {
		itemMap, ok := item.(map[string]any)
		if !ok {
			normalizedItems = append(normalizedItems, item)
			continue
		}
		if shouldDropEmptyBase64InputImagePart(itemMap) {
			changed = true
			continue
		}
		content, ok := itemMap["content"]
		if !ok {
			normalizedItems = append(normalizedItems, itemMap)
			continue
		}
		parts, ok := content.([]any)
		if !ok {
			normalizedItems = append(normalizedItems, itemMap)
			continue
		}

		normalizedParts := make([]any, 0, len(parts))
		itemChanged := false
		for _, part := range parts {
			if shouldDropEmptyBase64InputImagePart(part) {
				changed = true
				itemChanged = true
				continue
			}
			normalizedParts = append(normalizedParts, part)
		}
		if itemChanged {
			if len(normalizedParts) == 0 {
				continue
			}
			itemMap["content"] = normalizedParts
		}
		normalizedItems = append(normalizedItems, itemMap)
	}
	if !changed {
		return input, false
	}
	return normalizedItems, true
}

func shouldDropEmptyBase64InputImagePart(part any) bool {
	partMap, ok := part.(map[string]any)
	if !ok {
		return false
	}
	typeValue, _ := partMap["type"].(string)
	if strings.TrimSpace(typeValue) != "input_image" {
		return false
	}
	imageURL, _ := partMap["image_url"].(string)
	return isEmptyBase64DataURI(imageURL)
}

func isEmptyBase64DataURI(raw string) bool {
	if !strings.HasPrefix(raw, "data:") {
		return false
	}
	rest := strings.TrimPrefix(raw, "data:")
	semicolonIdx := strings.Index(rest, ";")
	if semicolonIdx < 0 {
		return false
	}
	rest = rest[semicolonIdx+1:]
	if !strings.HasPrefix(rest, "base64,") {
		return false
	}
	payload := strings.TrimPrefix(rest, "base64,")
	for i := 0; i < len(payload); {
		if b := payload[i]; b < 0x80 {
			if b != ' ' && b != '\t' && b != '\n' && b != '\r' && b != '\v' && b != '\f' {
				return false
			}
			i++
			continue
		}
		r, size := utf8.DecodeRuneInString(payload[i:])
		if !unicode.IsSpace(r) {
			return false
		}
		i += size
	}
	return true
}

// extractOpenAIReasoningEffort 的模型候选语义同 extractOpenAIReasoningEffortFromBody。
func extractOpenAIReasoningEffort(reqBody map[string]any, modelCandidates ...string) *string {
	if value, present := getOpenAIReasoningEffortFromReqBody(reqBody, firstNonEmpty(modelCandidates...)); present {
		if value == "" {
			return nil
		}
		return &value
	}

	value := deriveOpenAIReasoningEffortFromModelCandidates(modelCandidates)
	if value == "" {
		return nil
	}
	return &value
}

func normalizeOpenAIReasoningEffort(raw string) string {
	value := strings.ToLower(strings.TrimSpace(raw))
	if value == "" {
		return ""
	}

	// Normalize separators for "x-high"/"x_high" variants.
	value = strings.NewReplacer("-", "", "_", "", " ", "").Replace(value)

	switch value {
	// none/minimal 必须保留：计费按 effort 倍率（如 {"none":0.5}）结算，
	// 折叠为空会让请求退回 1x。
	case "none", "minimal", "low", "medium", "high":
		return value
	case "xhigh", "extrahigh", "max":
		return "xhigh"
	default:
		// Only store known effort levels for now to keep UI consistent.
		return ""
	}
}

func normalizeOpenAIReasoningEffortForModel(raw, model string) string {
	if openai.GPT63ModelID(model) != "" {
		return normalizeReasoningEffortMappingSource(raw)
	}
	rawNormalized := strings.ToLower(strings.TrimSpace(raw))
	if (rawNormalized == "none" || rawNormalized == "minimal") && normalizeKnownOpenAICodexModel(model) == "gpt-6.1-terra" {
		return "none"
	}
	if (rawNormalized == "none" || rawNormalized == "minimal") && (isOpenAIGPT6AstraModel(model) || isOpenAIGPT61SolModel(model)) {
		return "low"
	}
	if rawNormalized == "max" && !usesLegacyOpenAIMaxEffort(model) {
		return "max"
	}
	return normalizeOpenAIReasoningEffort(raw)
}

func normalizeOpenAIReasoningEffortForUpstream(raw, model string) (string, bool) {
	normalized := strings.ToLower(strings.TrimSpace(raw))
	if (normalized == "none" || normalized == "minimal") && (isOpenAIGPT6AstraModel(model) || isOpenAIGPT61SolModel(model)) {
		return "low", true
	}
	if normalized == "minimal" {
		return "none", true
	}
	return "", false
}

// 逐字移植自 W backend/internal/service/openai_gateway_request_body.go:1444-1476。
func normalizeOpenAIOAuthResponsesCompatibilityFields(reqBody map[string]any) bool {
	if reqBody == nil {
		return false
	}
	changed := false
	if prompt, exists := reqBody["prompt"]; exists {
		if input, hasInput := reqBody["input"]; !hasInput || input == nil {
			if prompt != nil {
				reqBody["input"] = prompt
			}
		}
		delete(reqBody, "prompt")
		changed = true
	}
	if _, exists := reqBody["commands"]; exists {
		delete(reqBody, "commands")
		changed = true
	}
	// Codex can attach internal message metadata when a custom provider is
	// named OpenAI. ChatGPT rejects this field on input items (#7066).
	input, _ := reqBody["input"].([]any)
	for _, value := range input {
		item, ok := value.(map[string]any)
		if !ok {
			continue
		}
		if _, exists := item["internal_chat_message_metadata_passthrough"]; exists {
			delete(item, "internal_chat_message_metadata_passthrough")
			changed = true
		}
	}
	return changed
}

const openAIRequestBodyJSONValidatedKey = "openai_request_body_json_validated"

// MarkOpenAIRequestBodyJSONValidated 标记当前请求体已通过入口 JSON 语法校验，
// 供下游只读规范化步骤跳过重复的全量 gjson.ValidBytes 扫描。
func MarkOpenAIRequestBodyJSONValidated(c *gin.Context) {
	if c == nil {
		return
	}
	c.Set(openAIRequestBodyJSONValidatedKey, true)
}

func isOpenAIRequestBodyJSONValidated(c *gin.Context) bool {
	if c == nil {
		return false
	}
	v, ok := c.Get(openAIRequestBodyJSONValidatedKey)
	if !ok {
		return false
	}
	validated, ok := v.(bool)
	return ok && validated
}

func (s *OpenAIGatewayService) normalizeGPT63ResponsesRequest(body []byte, model string) ([]byte, error) {
	if openai.GPT63ModelID(model) == "" {
		return body, nil
	}
	if err := s.validateOpenAICompatEffort(body, model); err != nil {
		return body, err
	}
	normalized, _, err := normalizeGPT6ResponsesSampling(body, model)
	return normalized, err
}

func normalizeGPT6ResponsesSampling(body []byte, model string) ([]byte, bool, error) {
	if (!openai.IsGPT6SolOrLunaModelSpelling(model) && !openai.IsGPT61SolModelSpelling(model) && openai.GPT62ModelID(model) == "" && openai.GPT63ModelID(model) == "") || gjson.GetBytes(body, "reasoning.effort").String() == "none" {
		return body, false, nil
	}
	out := body
	changed := false
	for _, key := range []string{"temperature", "top_p", "top_logprobs", "logprobs"} {
		if !gjson.GetBytes(out, key).Exists() {
			continue
		}
		var err error
		out, err = sjson.DeleteBytes(out, key)
		if err != nil {
			return body, false, fmt.Errorf("remove GPT-6 sampling parameter %s: %w", key, err)
		}
		changed = true
	}
	if include := gjson.GetBytes(out, "include"); include.IsArray() {
		items := include.Array()
		for i := len(items) - 1; i >= 0; i-- {
			if items[i].String() != "message.output_text.logprobs" {
				continue
			}
			var err error
			out, err = sjson.DeleteBytes(out, fmt.Sprintf("include.%d", i))
			if err != nil {
				return body, false, fmt.Errorf("remove GPT-6 logprobs include: %w", err)
			}
			changed = true
		}
	}
	return out, changed, nil
}

func usesLegacyOpenAIMaxEffort(model string) bool {
	id := strings.TrimSuffix(canonicalizeOpenAIModelAliasSpelling(model), "-openai-compact")
	if i := strings.LastIndexByte(id, '-'); i >= 0 && isOpenAIGPT6EffortSuffix(id[i+1:]) {
		id = id[:i]
	}
	if n := len(id); n > 11 && id[n-11] == '-' && isCodexDateSuffix(id[n-10:]) {
		id = id[:n-11]
	}
	switch id {
	case "gpt-5", "gpt-5-mini", "gpt-5-nano", "gpt-5-codex", "codex-mini-latest",
		"gpt-5.1", "gpt-5.1-codex", "gpt-5.1-codex-mini",
		"gpt-5.2", "gpt-5.2-codex", "gpt-5.2-pro",
		"gpt-5.3", "gpt-5.3-codex", "gpt-5.3-codex-spark",
		"gpt-5.4", "gpt-5.4-mini", "gpt-5.4-nano", "gpt-5.4-pro", "gpt-5.4-chat-latest",
		"gpt-5.5", "gpt-5.5-pro":
		return true
	default:
		return false
	}
}

func recognizedResponsesEffort(model string) func(string) bool {
	return func(effort string) bool {
		return normalizeReasoningEffortMappingSource(effort) != "" || isGPT63PersistentEffort(model, effort)
	}
}

func latestResponsesInputEffortFromMap(reqBody map[string]any, accept func(string) bool) string {
	items, _ := reqBody["input"].([]any)
	for i := len(items) - 1; i >= 0; i-- {
		item, _ := items[i].(map[string]any)
		if item["type"] != responsesConfigurationUpdate {
			continue
		}
		reasoning, _ := item["reasoning"].(map[string]any)
		raw, _ := reasoning["effort"].(string)
		if effort := strings.TrimSpace(raw); effort != "" && (accept == nil || accept(effort)) {
			return effort
		}
	}
	return ""
}
