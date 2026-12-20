package service

import "strings"

func codexInstructionsFieldAbsentOrString(reqBody map[string]any) bool {
	value, exists := reqBody["instructions"]
	if !exists {
		return true
	}
	_, ok := value.(string)
	return ok
}

// hasCodexDeveloperPrefix matches the base-instruction shape emitted by Codex:
// a leading developer message with a single nonblank input_text part.
// Responses Lite may put additional_tools declarations in front of it.
// Only the leading items are inspected, so the cost does not grow with history.
func hasCodexDeveloperPrefix(input any) bool {
	items, ok := input.([]any)
	if !ok {
		return false
	}
	for _, raw := range items {
		item, ok := raw.(map[string]any)
		if !ok {
			return false
		}
		if role, _ := item["role"].(string); role != "developer" {
			return false
		}
		switch itemType, _ := item["type"].(string); itemType {
		case "additional_tools":
			if _, ok := item["tools"].([]any); !ok {
				return false
			}
		case "message":
			content, ok := item["content"].([]any)
			if !ok || len(content) != 1 {
				return false
			}
			part, ok := content[0].(map[string]any)
			if !ok {
				return false
			}
			if partType, _ := part["type"].(string); partType != "input_text" {
				return false
			}
			text, _ := part["text"].(string)
			return strings.TrimSpace(text) != ""
		default:
			return false
		}
	}
	return false
}

// A mixed system message needs its text next to the split image, and JSON
// mode needs the caller's formatting instructions in the input.
func omitPromotedResponsesSystemText(format string, body map[string]any) bool {
	if strings.EqualFold(format, "json_object") {
		return false
	}
	items, _ := body["input"].([]any)
	for _, item := range items {
		message, _ := item.(map[string]any)
		if message["role"] != "system" {
			continue
		}
		if _, _, hasText, hasImage := splitCodexInstructionContent(message["content"]); hasText && hasImage {
			return false
		}
	}
	return true
}
