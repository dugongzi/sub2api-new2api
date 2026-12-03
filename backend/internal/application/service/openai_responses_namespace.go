package service

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"unsafe"

	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/apicompat"
	"github.com/gin-gonic/gin"
	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"
)

const openAIResponsesNamespaceNamesContextKey = "openai_responses_namespace_names"

// shouldFlattenOpenAIResponsesNamespaces determines whether Codex namespace
// tools need the legacy flattened representation. Native OpenAI OAuth
// Responses preserves namespaces by default; compact requests and explicitly
// configured compatibility upstreams retain the established flattening path.
func shouldFlattenOpenAIResponsesNamespaces(
	account *Account,
	transport OpenAIUpstreamTransport,
	passthroughEnabled bool,
	compactPath bool,
) bool {
	if account == nil || !account.IsOpenAIOAuth() {
		return false
	}
	if !compactPath && !account.IsOpenAIResponsesFlattenNamespacesEnabled() {
		return false
	}
	if transport == OpenAIUpstreamTransportResponsesWebsocketV2 && !passthroughEnabled {
		return false
	}
	return true
}

func shouldKeepOpenAIResponsesToolCallNamespaces(
	account *Account,
	transport OpenAIUpstreamTransport,
	passthroughEnabled bool,
	compactPath bool,
	body []byte,
) bool {
	if account == nil || compactPath {
		return false
	}
	if account.IsOpenAIApiKey() {
		return hasOpenAIResponsesNamespaceToolDeclaration(body)
	}
	if !account.IsOpenAIOAuth() {
		return false
	}
	return !shouldFlattenOpenAIResponsesNamespaces(account, transport, passthroughEnabled, compactPath)
}

func hasOpenAIResponsesNamespaceToolDeclaration(body []byte) bool {
	hasNamespaceTool := func(tools gjson.Result) bool {
		if !tools.IsArray() {
			return false
		}
		found := false
		tools.ForEach(func(_, tool gjson.Result) bool {
			if strings.EqualFold(strings.TrimSpace(tool.Get("type").String()), "namespace") {
				found = true
				return false
			}
			return true
		})
		return found
	}

	if hasNamespaceTool(gjson.GetBytes(body, "tools")) {
		return true
	}

	// Responses Lite carries namespace declarations in input.additional_tools.
	// The view is read-only and stays inside this call. It avoids copying the
	// full input array before deciding whether any namespace needs deletion.
	input := gjson.Get(unsafe.String(unsafe.SliceData(body), len(body)), "input")
	if !input.IsArray() {
		return false
	}
	found := false
	input.ForEach(func(_, item gjson.Result) bool {
		if !strings.EqualFold(strings.TrimSpace(item.Get("type").String()), "additional_tools") {
			return true
		}
		if hasNamespaceTool(item.Get("tools")) {
			found = true
			return false
		}
		return true
	})
	return found
}

var openAIResponsesToolCallItemTypes = map[string]bool{
	"function_call":    true,
	"tool_call":        true,
	"custom_tool_call": true,
	"mcp_tool_call":    true,
}

// shouldKeepOpenAIResponsesExternalMessageNamespaces 判定清理 input 残留 namespace 时
// 是否保留 Codex ExternalMessage（无 call_id、带 name 与 namespace 的 function_call_output）
// 上的 namespace。
//
// Codex 0.167+ 使用此类 standalone function_call_output 传递外部上下文（如 agent.*、
// codex_app.automation_update 等）。非 compact 且未开启摊平的 OAuth / API Key 转发
// 若把该字段剥离，兼容 Codex 协议的上游会将其误判为 "named result without namespace"
// 并直接 400；而标准 Responses API 本身同样会拒绝无 call_id 的 function_call_output，
// 因此在非 compact、非摊平路径上保留该字段不会增加回归风险。
func shouldKeepOpenAIResponsesExternalMessageNamespaces(
	account *Account,
	transport OpenAIUpstreamTransport,
	passthroughEnabled bool,
	compactPath bool,
) bool {
	if account == nil || compactPath {
		return false
	}
	if account.IsOpenAIApiKey() {
		return true
	}
	if !account.IsOpenAIOAuthLike() {
		return false
	}
	return !shouldFlattenOpenAIResponsesNamespaces(account, transport, passthroughEnabled, compactPath)
}

func isOpenAIResponsesToolCallItemType(itemType string) bool {
	return openAIResponsesToolCallItemTypes[strings.ToLower(strings.TrimSpace(itemType))]
}

// isCodexExternalMessageOutputItem 识别 Codex ExternalMessage 形态的 standalone
// function_call_output（缺失或空白 call_id，且同时带有非空字符串 name 与 namespace）。
// 单次遍历 item 同时校验重复键：任意关键字段（type/call_id/name/namespace）重复或类型非字符串
// 一律返回 false，避免 gjson 首键语义与上游尾键语义不一致导致走私。
func isCodexExternalMessageOutputItem(item gjson.Result) bool {
	if !item.IsObject() {
		return false
	}
	var (
		typeCount, callIDCount, nameCount, nsCount int
		validType, validName, validNS              bool
		invalidCallID                              bool
	)
	item.ForEach(func(key, val gjson.Result) bool {
		switch key.String() {
		case "type":
			typeCount++
			if typeCount > 1 || val.Type != gjson.String {
				return false
			}
			validType = strings.EqualFold(strings.TrimSpace(val.String()), "function_call_output")
		case "call_id":
			callIDCount++
			if callIDCount > 1 || val.Type != gjson.String || strings.TrimSpace(val.String()) != "" {
				invalidCallID = true
				return false
			}
		case "name":
			nameCount++
			if nameCount > 1 || val.Type != gjson.String {
				return false
			}
			validName = strings.TrimSpace(val.String()) != ""
		case "namespace":
			nsCount++
			if nsCount > 1 || val.Type != gjson.String {
				return false
			}
			validNS = strings.TrimSpace(val.String()) != ""
		}
		return true
	})
	return typeCount == 1 && validType &&
		callIDCount <= 1 && !invalidCallID &&
		nameCount == 1 && validName &&
		nsCount == 1 && validNS
}

// shouldStripOpenAIResponsesInputNamespaces removes residual input item
// namespaces for OpenAI OAuth and API Key HTTP forwarding. Native WSv2 keeps
// namespaces because that protocol supports them and does not restore payloads.
func shouldStripOpenAIResponsesInputNamespaces(account *Account, transport OpenAIUpstreamTransport, passthroughEnabled bool) bool {
	if account == nil || (!account.IsOpenAIOAuth() && !account.IsOpenAIApiKey()) {
		return false
	}
	if transport == OpenAIUpstreamTransportResponsesWebsocketV2 && !passthroughEnabled {
		return false
	}
	return true
}

func flattenOpenAIResponsesNamespaces(c *gin.Context, body []byte) ([]byte, error) {
	if !bytes.Contains(body, []byte(`"namespace"`)) {
		return body, nil
	}
	var requestBody map[string]any
	if err := json.Unmarshal(body, &requestBody); err != nil {
		return body, fmt.Errorf("decode OpenAI namespace body: %w", err)
	}
	names, changed, err := apicompat.FlattenResponsesNamespacesExcept(requestBody, map[string]bool{"image_gen": true})
	if err != nil {
		return body, err
	}
	if !changed {
		return body, nil
	}
	rebuilt, err := marshalOpenAIUpstreamJSON(requestBody)
	if err != nil {
		return body, fmt.Errorf("encode OpenAI namespace body: %w", err)
	}
	setOpenAIResponsesNamespaceNames(c, names)
	return rebuilt, nil
}

type openAIResponsesInputNamespaceStripOptions struct {
	keepToolCallNamespaces        bool
	keepExternalMessageNamespaces bool
}

// stripOpenAIResponsesInputNamespaces removes namespace only from direct input
// array items. Namespace declarations and nested namespace fields are left
// untouched. Rebuilding the input array once keeps this linear for long
// histories and avoids decoding JSON numbers through float64.
func stripOpenAIResponsesInputNamespaces(body []byte, keepToolCallNamespaces bool) ([]byte, error) {
	return stripOpenAIResponsesInputNamespacesWithOptions(body, openAIResponsesInputNamespaceStripOptions{
		keepToolCallNamespaces: keepToolCallNamespaces,
	})
}

func stripOpenAIResponsesInputNamespacesWithOptions(body []byte, opts openAIResponsesInputNamespaceStripOptions) ([]byte, error) {
	if !bytes.Contains(body, []byte(`"namespace"`)) {
		return body, nil
	}
	input := gjson.Get(unsafe.String(unsafe.SliceData(body), len(body)), "input")
	if !input.IsArray() {
		return body, nil
	}

	var rebuilt bytes.Buffer
	changed := false
	// Offsets below are relative to input.Raw, not the full request body.
	copyFrom := 0
	var stripErr error
	input.ForEach(func(_, item gjson.Result) bool {
		if !item.IsObject() || !item.Get("namespace").Exists() ||
			(opts.keepToolCallNamespaces && isOpenAIResponsesToolCallItemType(item.Get("type").String())) ||
			(opts.keepExternalMessageNamespaces && isCodexExternalMessageOutputItem(item)) {
			return true
		}
		itemBody, err := sjson.DeleteBytes([]byte(item.Raw), "namespace")
		if err != nil {
			stripErr = err
			return false
		}
		if !changed {
			// Allocate only on the first change; copy unchanged spans without
			// traversing their items again or converting them to byte slices.
			rebuilt.Grow(len(input.Raw))
			changed = true
		}
		itemStart := item.Index - input.Index
		_, _ = rebuilt.WriteString(input.Raw[copyFrom:itemStart])
		_, _ = rebuilt.Write(itemBody)
		copyFrom = itemStart + len(item.Raw)
		return true
	})
	if stripErr != nil {
		return body, fmt.Errorf("delete OpenAI input namespace: %w", stripErr)
	}
	if !changed {
		return body, nil
	}
	_, _ = rebuilt.WriteString(input.Raw[copyFrom:])
	stripped, err := sjson.SetRawBytes(body, "input", rebuilt.Bytes())
	if err != nil {
		return body, fmt.Errorf("replace OpenAI input after namespace deletion: %w", err)
	}
	return stripped, nil
}

func clearOpenAIResponsesNamespaceNames(c *gin.Context) {
	if c == nil {
		return
	}
	if _, exists := c.Get(openAIResponsesNamespaceNamesContextKey); exists {
		c.Set(openAIResponsesNamespaceNamesContextKey, map[string]apicompat.ResponsesNamespaceName(nil))
	}
}

func setOpenAIResponsesNamespaceNames(c *gin.Context, names map[string]apicompat.ResponsesNamespaceName) {
	if c != nil && len(names) > 0 {
		c.Set(openAIResponsesNamespaceNamesContextKey, names)
	}
}

func openAIResponsesNamespaceNames(c *gin.Context) map[string]apicompat.ResponsesNamespaceName {
	if c == nil {
		return nil
	}
	value, ok := c.Get(openAIResponsesNamespaceNamesContextKey)
	if !ok {
		return nil
	}
	names, _ := value.(map[string]apicompat.ResponsesNamespaceName)
	return names
}

func restoreOpenAIResponsesNamespacePayload(c *gin.Context, payload []byte) ([]byte, error) {
	names := openAIResponsesNamespaceNames(c)
	if len(names) == 0 || !json.Valid(payload) {
		return payload, nil
	}
	restored, changed, err := apicompat.RestoreResponsesNamespaceCalls(payload, names)
	if err != nil {
		return payload, err
	}
	if changed {
		return restored, nil
	}
	return payload, nil
}
