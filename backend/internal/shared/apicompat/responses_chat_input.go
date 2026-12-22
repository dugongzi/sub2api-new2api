package apicompat

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/jsonx"
)

// ResponsesChatInput holds one request's split history and resolved tools.
// Routing and response restoration read Tools before converting the messages.
// The caller may still adjust sampling and reasoning on the same request,
// but must prepare a new input if the history or declarations change.
type ResponsesChatInput struct {
	req   *ResponsesRequest
	items []json.RawMessage
	Tools []ResponsesTool
}

// PrepareResponsesChatInput resolves tools before the gateway's routing checks.
func PrepareResponsesChatInput(req *ResponsesRequest) (ResponsesChatInput, error) {
	if req == nil {
		return ResponsesChatInput{}, fmt.Errorf("responses request is nil")
	}
	items, err := splitResponsesChatItems(req.Input)
	if err != nil {
		return ResponsesChatInput{}, fmt.Errorf("parse responses input for additional tools: %w", err)
	}
	tools, err := effectiveResponsesTools(req.Tools, items)
	if err != nil {
		return ResponsesChatInput{}, err
	}
	return ResponsesChatInput{req: req, items: items, Tools: tools}, nil
}

// ChatRequest builds the upstream request with the final model settings.
func (in ResponsesChatInput) ChatRequest() (*ChatCompletionsRequest, error) {
	if in.req == nil {
		return nil, fmt.Errorf("responses request is nil")
	}
	messages, err := responsesChatMessages(in.req, in.items)
	if err != nil {
		return nil, err
	}
	return buildChatRequest(in.req, messages, in.Tools)
}

// Bare strings, missing inputs and invalid non-arrays have no tool declarations.
// Defer their validation to the message stage to preserve routing error order.
func splitResponsesChatItems(input json.RawMessage) ([]json.RawMessage, error) {
	raw := bytes.TrimSpace(input)
	if len(raw) == 0 || raw[0] != '[' {
		return nil, nil
	}
	var items []json.RawMessage
	err := jsonx.Unmarshal(raw, &items)
	return items, err
}

func responsesChatMessages(req *ResponsesRequest, items []json.RawMessage) ([]ChatMessage, error) {
	if items == nil {
		return responsesInputToChatMessages(req.Instructions, req.Input)
	}
	return responsesItemsToChatMessages(chatInstructions(req.Instructions), items)
}

func chatInstructions(instructions string) []ChatMessage {
	if strings.TrimSpace(instructions) == "" {
		return nil
	}
	content, _ := jsonx.Marshal(instructions)
	return []ChatMessage{{Role: "system", Content: content}}
}
