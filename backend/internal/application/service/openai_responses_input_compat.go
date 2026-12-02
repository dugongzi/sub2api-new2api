package service

import (
	"fmt"
	"strings"

	"github.com/DR-lin-eng/sub2api-no2api/internal/platform/config"
)

const openAIResponsesInputTextMaxChars = 10000000

// sanitizeOpenAIResponsesOrphanToolOutputs removes tool-output items that have
// no matching call or item reference anywhere in the current input. Named
// function outputs without a call ID are standalone inputs, not orphan results.
func sanitizeOpenAIResponsesOrphanToolOutputs(reqBody map[string]any, input []any, hasPreviousResponseID bool) bool {
	if len(input) == 0 || hasPreviousResponseID {
		return false
	}

	toolCallIDs := make(map[string]struct{}, len(input))
	referenceIDs := make(map[string]struct{}, len(input))
	for _, rawItem := range input {
		item, ok := rawItem.(map[string]any)
		if !ok {
			continue
		}
		itemType := strings.TrimSpace(firstNonEmptyString(item["type"]))
		if itemType == "item_reference" {
			if id := strings.TrimSpace(firstNonEmptyString(item["id"])); id != "" {
				referenceIDs[id] = struct{}{}
			}
			continue
		}
		if !isCodexToolCallContextItemType(itemType) {
			continue
		}
		if id := strings.TrimSpace(firstNonEmptyString(item["call_id"], item["id"])); id != "" {
			toolCallIDs[id] = struct{}{}
		}
	}

	modified := false
	normalized := make([]any, 0, len(input))
	for _, rawItem := range input {
		item, ok := rawItem.(map[string]any)
		if !ok || !isCodexToolCallOutputItemType(strings.TrimSpace(firstNonEmptyString(item["type"]))) {
			normalized = append(normalized, rawItem)
			continue
		}

		callID := strings.TrimSpace(firstNonEmptyString(item["call_id"]))
		// Codex sends externally supplied inputs (such as task delegation) as
		// named function outputs without a preceding function call. Preserve
		// their native type, namespace and output instead of silently dropping
		// the request that started the turn.
		if callID == "" && strings.TrimSpace(firstNonEmptyString(item["type"])) == "function_call_output" &&
			strings.TrimSpace(firstNonEmptyString(item["name"])) != "" {
			normalized = append(normalized, rawItem)
			continue
		}
		_, hasToolCall := toolCallIDs[callID]
		_, hasReference := referenceIDs[callID]
		if callID != "" && (hasToolCall || hasReference) {
			normalized = append(normalized, rawItem)
			continue
		}

		modified = true
	}
	if !modified {
		return false
	}
	reqBody["input"] = normalized
	return true
}

func truncateOpenAIResponsesInputText(_ map[string]any) bool {
	// Do not silently rewrite client or tool output. If an upstream enforces a
	// text limit, forwarding the original value preserves its explicit error for
	// the client and the normal Ops error pipeline. This compatibility shim is
	// retained until the two callers can remove the old mutation hook together.
	return false
}

func openAIResponsesInputMayNeedTruncation(_ []byte) bool {
	// See truncateOpenAIResponsesInputText. Returning false also avoids decoding
	// very large bodies solely for a mutation that must not happen.
	return false
}

func normalizeOpenAIResponsesWebSocketCompatibilityBody(body []byte, account *Account, _ bool) ([]byte, bool, error) {
	return normalizeOpenAIResponsesWebSocketCompatibilityBodyWithConfig(nil, body, account, false)
}

func normalizeOpenAIResponsesWebSocketCompatibilityBodyWithConfig(cfg *config.Config, body []byte, account *Account, _ bool) ([]byte, bool, error) {
	if account == nil || !account.IsOpenAI() {
		return body, false, nil
	}
	// W openai_gateway_request_body.go:1665-1670 applies the legacy input adapter before orphan cleanup.
	original := body
	legacyChanged := false
	if account.IsOpenAIOAuthLike() {
		var err error
		body, legacyChanged, err = normalizeOpenAIResponsesLegacyIngressWithConfig(cfg, body)
		if err != nil {
			return original, false, err
		}
	}
	needsOrphanCleanup := account.IsOpenAIOAuthLike() && openAIResponsesInputMayNeedOrphanCleanup(body)
	if !needsOrphanCleanup && !openAIResponsesInputMayNeedTruncation(body) {
		return body, legacyChanged, nil
	}
	var reqBody map[string]any
	if err := decodeOpenAIJSONUseNumber(body, &reqBody); err != nil {
		return original, false, fmt.Errorf("normalize websocket Responses body: %w", err)
	}
	changed := false
	if needsOrphanCleanup {
		if input, ok := reqBody["input"].([]any); ok && sanitizeOpenAIResponsesOrphanToolOutputs(
			reqBody,
			input,
			strings.TrimSpace(firstNonEmptyString(reqBody["previous_response_id"])) != "",
		) {
			changed = true
		}
	}
	if truncateOpenAIResponsesInputText(reqBody) {
		changed = true
	}
	if !changed {
		return body, legacyChanged, nil
	}
	normalized, err := marshalOpenAIUpstreamJSON(reqBody)
	if err != nil {
		return original, false, fmt.Errorf("serialize normalized websocket Responses body: %w", err)
	}
	return normalized, true, nil
}
