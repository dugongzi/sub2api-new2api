package service

import (
	"bytes"
	"encoding/json"
	"strings"
	"sync"

	"github.com/tidwall/gjson"
)

// Keep the original client request and the ordered output of successful
// parents separately from the pool's tool-only previous-response repair.
// A retry must not inherit account-specific metadata or a partial history.
// In passthrough the two relay directions run on separate goroutines.
type openAIWSToolHistory struct {
	mu                    sync.Mutex
	budget                openAIWSToolHistoryBudget
	input                 []json.RawMessage
	output                openAIWSToolCallReplayCollector
	parent, window, model string
	current               []byte
	toolTurn              bool
	invalid               bool
	closed                bool
}

func (h *openAIWSToolHistory) reset() {
	h.budget.reset()
	h.input, h.current = nil, nil
	h.parent, h.model, h.window = "", "", ""
	h.toolTurn, h.invalid = false, false
	h.output = openAIWSToolCallReplayCollector{}
}

func (h *openAIWSToolHistory) invalidate() {
	h.reset()
	h.invalid = true
}

func (h *openAIWSToolHistory) stop() {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.reset()
	h.closed = true
}

func (h *openAIWSToolHistory) begin(payload []byte, model string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed {
		return
	}
	view := requestJSONReadOnlyString(payload)
	parent := strings.TrimSpace(gjson.Get(view, "previous_response_id").Str)
	window := openAIWSPayloadCodexWindowID(payload)
	incremental := parent != ""
	if !incremental && bytes.Contains(payload, []byte("_output")) {
		coverage := AnalyzeToolCallOutputContextCoverageBytes(payload)
		incremental = coverage.HasFunctionCallOutput && !coverage.ContextCoversAllCallIDs
	}
	if !incremental {
		h.reset()
	} else if h.invalid || h.parent == "" || (parent != "" && h.parent != parent) ||
		(window != "" && h.window != "" && h.window != window) {
		h.invalidate()
		return
	}
	if !h.budget.reserveInput(payload) {
		h.invalidate()
		return
	}
	// Copy only the input items, without decoding and copying the entire
	// input array first. Never retain the read-only string view.
	input := gjson.Get(view, "input")
	var items []json.RawMessage
	switch {
	case input.IsArray():
		input.ForEach(func(_, item gjson.Result) bool {
			items = append(items, json.RawMessage(item.Raw))
			return true
		})
	case input.IsObject():
		items = []json.RawMessage{json.RawMessage(input.Raw)}
	case input.Type == gjson.String:
		item, _ := json.Marshal(map[string]string{"role": "user", "type": "message", "content": input.Str})
		items = []json.RawMessage{item}
	default:
		h.invalidate()
		return
	}
	if incremental {
		items = mergeOpenAIWSFailoverInput(h.input, items)
	}
	h.input = items
	h.parent = ""
	if window != "" {
		h.window = window
	}
	h.model = model
	h.output = openAIWSToolCallReplayCollector{reserve: func(n int) bool { return h.budget.reserve(int64(n)) }}
	h.toolTurn = openAIToolResultTurn(payload)
	h.current = nil
	if h.toolTurn {
		if !h.budget.reserve(int64(cap(payload))) {
			h.invalidate()
			return
		}
		h.current = payload
	}
}

func (h *openAIWSToolHistory) isToolTurn() bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.toolTurn && !h.invalid && !h.closed
}

func (h *openAIWSToolHistory) observe(eventType string, message []byte) {
	switch eventType {
	case "response.output_item.done", "response.completed", "response.done", "response.failed", "response.incomplete", "response.cancelled", "response.canceled":
	default:
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.invalid || h.closed || h.parent != "" {
		return
	}
	h.output.AddEvent(eventType, message)
	if h.output.allTruncated {
		h.invalidate()
		return
	}
	if eventType == "response.output_item.done" {
		return
	}
	h.budget.release(int64(cap(h.current)))
	h.current = nil
	h.toolTurn = false
	h.parent = openAIWSToolHistoryParentID(eventType, gjson.Get(requestJSONReadOnlyString(message), "response"))
	if h.parent == "" {
		h.invalidate()
		return
	}
	h.input = append(h.input, h.output.allItems...)
	h.output = openAIWSToolCallReplayCollector{}
}

// Rebuild only on a rejected attempt. Tool calls belong to the parent,
// and every submitted result must refer to a concrete prior call.
func (h *openAIWSToolHistory) retryPayload() []byte {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed || h.invalid || !h.toolTurn || h.current == nil || h.parent != "" {
		return nil
	}
	payload, safe, err := buildOpenAIWSCurrentTurnRetryPayload(h.current, h.input, true, h.model)
	if err != nil || !safe || !openAICompleteToolResultRequest(payload) {
		return nil
	}
	return payload
}

// Reuse the repository-wide replay reservation pool for every transport.
type openAIWSToolHistoryBudget struct {
	history ResponsesWSBridgeHistory
	bytes   int64
}

func (b *openAIWSToolHistoryBudget) reserve(n int64) bool {
	if n < 0 || n > int64(ResponsesWSBridgeHistoryLimit) || !b.history.TryReserve(int(n)) {
		return false
	}
	b.bytes += n
	return true
}
func (b *openAIWSToolHistoryBudget) release(n int64) {
	if n != 0 {
		b.history.Release(int(n))
		b.bytes -= n
	}
}
func (b *openAIWSToolHistoryBudget) reset() { b.release(b.bytes) }
func (b *openAIWSToolHistoryBudget) reserveInput(payload []byte) bool {
	input := gjson.GetBytes(payload, "input")
	size := int64(len(input.Raw))
	if input.Type == gjson.String {
		size *= 6
	}
	if input.IsArray() {
		input.ForEach(func(_, _ gjson.Result) bool { size += 128; return size <= ResponsesWSBridgeHistoryLimit })
	} else {
		size += 128
	}
	return b.reserve(size)
}
func mergeOpenAIWSFailoverInput(previous, current []json.RawMessage) []json.RawMessage {
	if len(current) == 0 {
		return append([]json.RawMessage(nil), previous...)
	}
	if openAIWSRawItemsHasPrefix(current, previous) {
		return append([]json.RawMessage(nil), current...)
	}
	out := make([]json.RawMessage, 0, len(previous)+len(current))
	out = append(out, previous...)
	return append(out, current...)
}
func openAIWSToolHistoryParentID(kind string, response gjson.Result) string {
	if kind != "response.completed" && kind != "response.done" {
		return ""
	}
	if status := response.Get("status").Str; status != "" && status != "completed" {
		return ""
	}
	return strings.TrimSpace(response.Get("id").Str)
}
