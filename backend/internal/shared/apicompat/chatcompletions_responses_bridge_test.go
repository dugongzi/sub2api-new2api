package apicompat

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestResponsesInputToChatMessages_DeveloperRoleMapsToSystem(t *testing.T) {
	messages, err := responsesInputToChatMessages("", json.RawMessage(`[{"role":"developer","content":"follow project instructions"}]`))
	require.NoError(t, err)
	require.Len(t, messages, 1)

	assert.Equal(t, "system", messages[0].Role)
	assert.JSONEq(t, `"follow project instructions"`, string(messages[0].Content))
}

func TestResponsesInputToChatMessages_SkipsInvalidHistoricalFunctionCall(t *testing.T) {
	input := json.RawMessage(`[
		{"type":"function_call","call_id":"call_bad","name":"exec_command","arguments":"{\"cmd\": \"ssh root@HOST"},
		{"type":"function_call_output","call_id":"call_bad","output":"failed to parse function arguments"},
		{"type":"function_call","call_id":"call_ok","name":"exec_command","arguments":"{}"},
		{"type":"function_call_output","call_id":"call_ok","output":"ok"},
		{"role":"user","content":"continue"}
	]`)

	messages, err := responsesInputToChatMessages("", input)
	require.NoError(t, err)
	require.Len(t, messages, 3)
	require.Equal(t, "assistant", messages[0].Role)
	require.Len(t, messages[0].ToolCalls, 1)
	require.Equal(t, "call_ok", messages[0].ToolCalls[0].ID)
	require.Equal(t, "tool", messages[1].Role)
	require.Equal(t, "call_ok", messages[1].ToolCallID)
	require.Equal(t, "user", messages[2].Role)
}

func TestResponsesInputToChatMessages_SkipsInvalidEmptyCallIDOutput(t *testing.T) {
	input := json.RawMessage(`[
		{"type":"function_call","call_id":"","name":"exec_command","arguments":"{\"cmd\": \"ssh root@HOST"},
		{"type":"function_call_output","call_id":"","output":"failed to parse function arguments"},
		{"role":"user","content":"continue"}
	]`)

	messages, err := responsesInputToChatMessages("", input)
	require.NoError(t, err)
	require.Len(t, messages, 1)
	require.Equal(t, "user", messages[0].Role)
}

func TestChatCompletionsResponseToResponses_SkipsInvalidFunctionArguments(t *testing.T) {
	resp := &ChatCompletionsResponse{
		Model: "deepseek-v4-flash",
		Choices: []ChatChoice{{
			Message: ChatMessage{
				Role: "assistant",
				ToolCalls: []ChatToolCall{
					{ID: "call_bad", Type: "function", Function: ChatFunctionCall{Name: "exec_command", Arguments: `{"cmd": "ssh root@HOST`}},
					{ID: "call_ok", Type: "function", Function: ChatFunctionCall{Name: "exec_command", Arguments: `{}`}},
				},
			},
			FinishReason: "length",
		}},
	}

	out := ChatCompletionsResponseToResponses(resp, "deepseek-v4-flash", nil, false, nil)
	require.Equal(t, "incomplete", out.Status)
	require.Len(t, out.Output, 1)
	require.Equal(t, "function_call", out.Output[0].Type)
	require.Equal(t, "call_ok", out.Output[0].CallID)
	require.Equal(t, `{}`, out.Output[0].Arguments)
}

func TestResponsesInputToChatMessages_KeepsChatCompletionRoles(t *testing.T) {
	input := json.RawMessage(`[
		{"role":"system","content":"system message"},
		{"role":"user","content":"user message"},
		{"role":"assistant","content":"assistant message"},
		{"role":"tool","content":"tool message"}
	]`)

	messages, err := responsesInputToChatMessages("", input)
	require.NoError(t, err)
	require.Len(t, messages, 4)

	assert.Equal(t, []string{"system", "user", "assistant", "tool"}, chatMessageRoles(messages))
}

func TestResponsesInputToChatMessages_EmptyRoleFallsBackToUser(t *testing.T) {
	messages, err := responsesInputToChatMessages("", json.RawMessage(`[{"role":"","content":"hello"}]`))
	require.NoError(t, err)
	require.Len(t, messages, 1)

	assert.Equal(t, "user", messages[0].Role)
}

func TestResponsesInputToChatMessages_DeveloperRoleTrimAndCaseInsensitive(t *testing.T) {
	input := json.RawMessage(`[
		{"role":" Developer ","content":"one"},
		{"role":"\tDEVELOPER\n","content":"two"}
	]`)

	messages, err := responsesInputToChatMessages("", input)
	require.NoError(t, err)
	require.Len(t, messages, 1)

	assert.Equal(t, []string{"system"}, chatMessageRoles(messages))
	assert.JSONEq(t, `"one\n\ntwo"`, string(messages[0].Content))
}

func TestResponsesToChatCompletionsRequest_InstructionsAndInputDeveloperRole(t *testing.T) {
	req := &ResponsesRequest{
		Model:        "gpt-4o",
		Instructions: "Use concise answers.",
		Input: json.RawMessage(`[
			{"role":"developer","content":[{"type":"input_text","text":"Prefer JSON."}]},
			{"role":"user","content":"Hello"}
		]`),
	}

	out, err := ResponsesToChatCompletionsRequest(req)
	require.NoError(t, err)
	require.Len(t, out.Messages, 2)

	assert.Equal(t, []string{"system", "user"}, chatMessageRoles(out.Messages))
	assert.JSONEq(t, `"Use concise answers.\n\nPrefer JSON."`, string(out.Messages[0].Content))
	assert.JSONEq(t, `"Hello"`, string(out.Messages[1].Content))
}

func TestResponsesToChatCompletionsRequest_TextFormatJsonObject(t *testing.T) {
	req := &ResponsesRequest{
		Model: "gpt-4o",
		Input: json.RawMessage(`[
			{"role":"user","content":"Return JSON"}
		]`),
		Text: &ResponsesText{
			Format: json.RawMessage(`{"type":"json_object"}`),
		},
	}

	out, err := ResponsesToChatCompletionsRequest(req)
	require.NoError(t, err)
	assert.JSONEq(t, `{"type":"json_object"}`, string(out.ResponseFormat))
}

func TestResponsesToChatCompletionsRequest_TextFormatJsonSchema(t *testing.T) {
	req := &ResponsesRequest{
		Model: "gpt-4o",
		Input: json.RawMessage(`[
			{"role":"user","content":"Return structured JSON"}
		]`),
		Text: &ResponsesText{
			Format: json.RawMessage(`{
				"type":"json_schema",
				"name":"answer",
				"schema":{
					"type":"object",
					"properties":{"ok":{"type":"boolean"}},
					"required":["ok"],
					"additionalProperties":false
				},
				"strict":true
			}`),
		},
	}

	out, err := ResponsesToChatCompletionsRequest(req)
	require.NoError(t, err)
	assert.JSONEq(t, `{
		"type":"json_schema",
		"json_schema":{
			"name":"answer",
			"schema":{
				"type":"object",
				"properties":{"ok":{"type":"boolean"}},
				"required":["ok"],
				"additionalProperties":false
			},
			"strict":true
		}
	}`, string(out.ResponseFormat))
}

func TestResponsesToChatCompletionsRequest_ParallelToolCalls(t *testing.T) {
	parallel := false
	req := &ResponsesRequest{
		Model: "gpt-4o",
		Input: json.RawMessage(`[
			{"role":"user","content":"Use tools"}
		]`),
		ParallelToolCalls: &parallel,
	}

	out, err := ResponsesToChatCompletionsRequest(req)
	require.NoError(t, err)
	require.NotNil(t, out.ParallelToolCalls)
	assert.False(t, *out.ParallelToolCalls)

	payload, err := json.Marshal(out)
	require.NoError(t, err)
	assert.Contains(t, string(payload), `"parallel_tool_calls":false`)
}

func TestResponsesToChatCompletionsRequest_ChainedToolCallsReplayTurnReasoning(t *testing.T) {
	req := &ResponsesRequest{
		Model: "deepseek-reasoner",
		Input: json.RawMessage(`[
			{"type":"reasoning","id":"r1","summary":[{"type":"summary_text","text":"turn thinking"}]},
			{"type":"function_call","call_id":"call_a","name":"exec","arguments":"{}"},
			{"type":"function_call_output","call_id":"call_a","output":"ok"},
			{"type":"function_call","call_id":"call_b","name":"exec","arguments":"{}"},
			{"type":"function_call_output","call_id":"call_b","output":"ok"},
			{"type":"message","role":"user","content":[{"type":"input_text","text":"next"}]},
			{"type":"reasoning","id":"r2","summary":[{"type":"summary_text","text":"second turn"}]},
			{"type":"function_call","call_id":"call_c","name":"exec","arguments":"{}"},
			{"type":"function_call_output","call_id":"call_c","output":"ok"}
		]`),
	}

	out, err := ResponsesToChatCompletionsRequest(req)
	require.NoError(t, err)
	byCall := make(map[string]ChatMessage)
	for _, message := range out.Messages {
		for _, call := range message.ToolCalls {
			byCall[call.ID] = message
		}
	}
	require.Equal(t, "turn thinking", byCall["call_a"].ReasoningContent)
	require.Equal(t, "turn thinking", byCall["call_b"].ReasoningContent)
	require.Equal(t, "second turn", byCall["call_c"].ReasoningContent)
}

func TestResponsesInputToChatMessages_MovesToolOutputImagesToUserMessage(t *testing.T) {
	input := json.RawMessage(`[
		{"type":"function_call","call_id":"call_1","name":"inspect","arguments":"{}"},
		{"type":"function_call_output","call_id":"call_1","output":[
			{"type":"input_text","text":"visible result"},
			{"type":"input_image","image_url":"data:image/png;base64,AAAA"}
		]}
	]`)

	messages, err := responsesInputToChatMessages("", input)
	require.NoError(t, err)
	require.Len(t, messages, 3)
	assert.Equal(t, []string{"assistant", "tool", "user"}, chatMessageRoles(messages))
	assert.Contains(t, string(messages[1].Content), toolOutputMediaMarker)

	var parts []ChatContentPart
	require.NoError(t, json.Unmarshal(messages[2].Content, &parts))
	require.Len(t, parts, 2)
	assert.Equal(t, "[Tool output media for call call_1]", parts[0].Text)
	require.NotNil(t, parts[1].ImageURL)
	assert.Equal(t, "data:image/png;base64,AAAA", parts[1].ImageURL.URL)
}

func TestResponsesInputToChatMessages_PreservesMediaFreeToolOutput(t *testing.T) {
	input := json.RawMessage(`[
		{"type":"function_call","call_id":"call_1","name":"lookup","arguments":"{}"},
		{"type":"function_call_output","call_id":"call_1","output":{"count":12,"ok":true}}
	]`)

	messages, err := responsesInputToChatMessages("", input)
	require.NoError(t, err)
	require.Len(t, messages, 2)
	assert.JSONEq(t, `"{\"count\":12,\"ok\":true}"`, string(messages[1].Content))
}

func TestResponsesInputToChatMessages_DropsOrphanedToolOutputMedia(t *testing.T) {
	input := json.RawMessage(`[
		{"type":"function_call_output","call_id":"missing","output":"data:image/png;base64,AAAA"}
	]`)

	messages, err := responsesInputToChatMessages("", input)
	require.NoError(t, err)
	assert.Empty(t, messages)
}

func chatMessageRoles(messages []ChatMessage) []string {
	roles := make([]string, 0, len(messages))
	for _, message := range messages {
		roles = append(roles, message.Role)
	}
	return roles
}

func TestChatToResponsesPreservesRefusal(t *testing.T) {
	const refusal = "The request was declined."

	result := ChatCompletionsResponseToResponses(&ChatCompletionsResponse{
		Choices: []ChatChoice{{
			Message:      ChatMessage{Role: "assistant", Refusal: refusal},
			FinishReason: "content_filter",
		}},
	}, "example-model", nil, false, nil)
	require.Equal(t, "incomplete", result.Status)
	require.Equal(t, "content_filter", result.IncompleteDetails.Reason)
	require.Len(t, result.Output, 1)
	require.Equal(t, []ResponsesContentPart{{Type: "refusal", Refusal: refusal}}, result.Output[0].Content)
}

func TestChatToResponsesStreamsRefusal(t *testing.T) {
	state := NewChatCompletionsToResponsesStreamState("example-model")
	first, rest, stop := "The request ", "was declined.", "content_filter"
	events := ChatCompletionsChunkToResponsesEvents(&ChatCompletionsChunk{
		Choices: []ChatChunkChoice{{Delta: ChatDelta{Refusal: &first}}},
	}, state)
	events = append(events, ChatCompletionsChunkToResponsesEvents(&ChatCompletionsChunk{
		Choices: []ChatChunkChoice{{Delta: ChatDelta{Refusal: &rest}, FinishReason: &stop}},
	}, state)...)
	events = append(events, FinalizeChatCompletionsResponsesStream(state)...)

	var types []string
	var deltas []string
	require.NotEmpty(t, events)
	terminal := events[len(events)-1]
	require.NotNil(t, terminal.Response)
	require.Len(t, terminal.Response.Output, 1)
	message := terminal.Response.Output[0]
	require.NotEmpty(t, message.ID)

	for i, event := range events {
		types = append(types, event.Type)
		require.Equal(t, i, event.SequenceNumber)
		switch event.Type {
		case "response.refusal.delta", "response.refusal.done":
			require.Equal(t, message.ID, event.ItemID)
			wire, err := json.Marshal(event)
			require.NoError(t, err)
			require.Contains(t, string(wire), `"content_index":0`)
			require.Contains(t, string(wire), `"output_index":0`)
			if event.Type == "response.refusal.delta" {
				deltas = append(deltas, event.Delta)
			} else {
				require.Contains(t, string(wire), `"refusal":"The request was declined."`)
			}
		}
	}
	require.Equal(t, []string{
		"response.created",
		"response.output_item.added",
		"response.content_part.added",
		"response.refusal.delta",
		"response.refusal.delta",
		"response.refusal.done",
		"response.content_part.done",
		"response.output_item.done",
		"response.incomplete",
	}, types)
	require.Equal(t, []string{first, rest}, deltas)
	require.NotNil(t, terminal.Response.IncompleteDetails)
	require.Equal(t, "content_filter", terminal.Response.IncompleteDetails.Reason)
	require.Equal(t, []ResponsesContentPart{{Type: "refusal", Refusal: first + rest}}, message.Content)
}
