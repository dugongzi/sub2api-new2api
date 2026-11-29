package service

import "strings"

func openAIResponsesInputItemIDPrefix(itemType string) (string, bool) {
	switch strings.TrimSpace(itemType) {
	case "message":
		return "msg", true
	case "reasoning":
		return "rs", true
	case "web_search_call":
		return "ws", true
	case "custom_tool_call", "tool_search_call":
		return openAIResponsesToolCallIDPrefix(itemType), true
	case "custom_tool_call_output":
		// OpenAI validates replayed custom call output item IDs in the fc namespace.
		return "fc", true
	default:
		if isOpenAIResponsesCallInputItemType(itemType) {
			return openAIResponsesToolCallIDPrefix(itemType), true
		}
		return "", false
	}
}

func openAIResponsesToolCallIDPrefix(itemType string) string {
	switch strings.TrimSpace(itemType) {
	case "custom_tool_call", "custom_tool_call_output":
		return "ctc"
	case "tool_search_call", "tool_search_output":
		return "tsc"
	default:
		return "fc"
	}
}

func shouldStripOpenAIResponsesNonPairCallID(itemType string) bool {
	switch strings.TrimSpace(itemType) {
	case "message", "reasoning", "image_generation_call":
		return true
	default:
		return false
	}
}

// sanitizeOpenAIResponsesInputItemIDs preserves the established raw-input
// rebuild strategy while exposing the upstream item-ID compatibility entrypoint.
func sanitizeOpenAIResponsesInputItemIDs(body []byte) ([]byte, bool, error) {
	return sanitizeOpenAIResponsesInputIDs(body, false)
}
