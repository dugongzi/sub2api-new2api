package apicompat

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestP4CacheUsage(t *testing.T) {
	t.Run("raw and derived", func(t *testing.T) {
		const raw = `{"input_tokens":3,"output_tokens":1,"cache_read_input_tokens":0,"cache_creation":{"ephemeral_5m_input_tokens":4},"cached_tokens":0,"prompt_tokens_details":{"cached_tokens":0}}`
		var usage AnthropicUsage
		require.NoError(t, json.Unmarshal([]byte(raw), &usage))
		encoded, err := json.Marshal(usage)
		require.NoError(t, err)
		assert.JSONEq(t, raw, string(encoded))
		assert.Equal(t, 7, AnthropicToResponsesResponse(&AnthropicResponse{Usage: usage}).Usage.InputTokens)
	})
	t.Run("null fields and ttl round trip", func(t *testing.T) {
		const raw = `{"input_tokens":0,"output_tokens":0,"cache_creation_input_tokens":null,"cache_read_input_tokens":null,"cached_tokens":null,"prompt_tokens_details":{"cached_tokens":null},"cache_creation":{"ephemeral_5m_input_tokens":null,"ephemeral_1h_input_tokens":3}}`
		var usage AnthropicUsage
		require.NoError(t, json.Unmarshal([]byte(raw), &usage))
		assert.False(t, usage.HasCacheCreationInputTokens())
		assert.False(t, usage.CacheReadInputTokensPresent)
		assert.False(t, usage.CachedTokensPresent)
		encoded, err := json.Marshal(usage)
		require.NoError(t, err)
		assert.JSONEq(t, `{"input_tokens":0,"output_tokens":0,"cache_creation":{"ephemeral_5m_input_tokens":null,"ephemeral_1h_input_tokens":3},"prompt_tokens_details":{}}`, string(encoded))
	})
	t.Run("stream snapshots", func(t *testing.T) {
		state := NewAnthropicEventToResponsesState()
		for _, frame := range []struct {
			raw  string
			want int
		}{
			{`{"output_tokens":7,"cache_creation":{"ephemeral_5m_input_tokens":20}}`, 20},
			{`{"cache_creation":{"ephemeral_1h_input_tokens":30}}`, 50},
			{`{"cache_creation":{"ephemeral_1h_input_tokens":30,"ephemeral_5m_input_tokens":null}}`, 50},
			{`{"cache_creation":{"ephemeral_5m_input_tokens":0}}`, 30},
			{`{"cache_creation_input_tokens":40}`, 40},
			{`{"cache_creation_input_tokens":0,"cache_creation":{"ephemeral_1h_input_tokens":90}}`, 40},
		} {
			var usage AnthropicUsage
			require.NoError(t, json.Unmarshal([]byte(frame.raw), &usage))
			AnthropicEventToResponsesEvents(&AnthropicStreamEvent{Type: "message_delta", Usage: &usage}, state)
			assert.Equal(t, frame.want, state.CacheCreationInputTokens)
			assert.Equal(t, 7, state.OutputTokens)
		}
	})
	t.Run("chat aliases", func(t *testing.T) {
		for _, tc := range []struct {
			extra string
			want  int
		}{{"", 9}, {`,"cache_write_tokens":null`, 0}, {`,"cache_write_tokens":0`, 0}, {`,"cache_write_tokens":-1`, 0}, {`,"cache_write_tokens":3`, 3}} {
			var usage ChatUsage
			require.NoError(t, json.Unmarshal([]byte(`{"prompt_tokens_details":{"cache_creation_tokens":9`+tc.extra+`}}`), &usage))
			assert.Equal(t, tc.want, chatUsageToAnthropicUsage(&usage).CacheCreationInputTokens)
			assert.Equal(t, tc.want, ChatUsageToResponsesUsage(&usage).CacheCreationInputTokens)
			direct := ChatCompletionsResponseToAnthropic(&ChatCompletionsResponse{Usage: &usage}, "claude-sonnet-4")
			assert.Equal(t, tc.want, direct.Usage.CacheCreationInputTokens)

			responses := ChatCompletionsResponseToResponses(&ChatCompletionsResponse{Usage: &usage}, "claude-sonnet-4", nil, false, nil)
			encoded, err := json.Marshal(responses)
			require.NoError(t, err)
			var roundTrip ResponsesResponse
			require.NoError(t, json.Unmarshal(encoded, &roundTrip))
			viaResponses := ResponsesToAnthropic(&roundTrip, "claude-sonnet-4")
			assert.Equal(t, tc.want, viaResponses.Usage.CacheCreationInputTokens)

			chatEncoded, err := json.Marshal(usage)
			require.NoError(t, err)
			var chatRoundTrip ChatUsage
			require.NoError(t, json.Unmarshal(chatEncoded, &chatRoundTrip))
			viaChatJSON := ChatCompletionsResponseToAnthropic(&ChatCompletionsResponse{Usage: &chatRoundTrip}, "claude-sonnet-4")
			assert.Equal(t, tc.want, viaChatJSON.Usage.CacheCreationInputTokens)
			assert.Equal(t, tc.want, chatUsageToAnthropicUsage(&usage).CacheCreationInputTokens)
		}
	})
}

func TestP4SyntheticCacheUsageRoundtrip(t *testing.T) {
	for _, usage := range []AnthropicUsage{
		anthropicUsageFromResponsesUsage(nil),
		anthropicUsageFromResponsesUsage(&ResponsesUsage{}),
		chatUsageToAnthropicUsage(nil),
		chatUsageToAnthropicUsage(&ChatUsage{}),
		ChatCompletionsResponseToAnthropic(nil, "model").Usage,
	} {
		encoded, err := json.Marshal(usage)
		require.NoError(t, err)
		var decoded AnthropicUsage
		require.NoError(t, json.Unmarshal(encoded, &decoded))
		assert.True(t, decoded.HasCacheCreationInputTokens())
		assert.True(t, decoded.CacheReadInputTokensPresent)
		assert.Zero(t, decoded.CacheReadInputTokens)
		assert.Zero(t, decoded.CacheCreationInputTokens)
	}
}

func TestP4SyntheticStreamCacheUsagePresence(t *testing.T) {
	for _, terminal := range []string{"message_stop", "eof"} {
		t.Run("anthropic input "+terminal, func(t *testing.T) {
			state := NewAnthropicEventToResponsesState()
			start := AnthropicStreamEvent{Type: "message_start", Message: &AnthropicResponse{Usage: AnthropicUsage{}}}
			AnthropicEventToResponsesEvents(&start, state)
			var events []ResponsesStreamEvent
			if terminal == "message_stop" {
				events = AnthropicEventToResponsesEvents(&AnthropicStreamEvent{Type: "message_stop"}, state)
			} else {
				events = FinalizeAnthropicResponsesStream(state)
			}
			require.NotEmpty(t, events)
			require.NotNil(t, events[len(events)-1].Response)
			require.NotNil(t, events[len(events)-1].Response.Usage)
			assert.Zero(t, events[len(events)-1].Response.Usage.CacheCreationInputTokens)
		})
	}

	for _, terminal := range []string{"completed", "eof"} {
		t.Run("responses output "+terminal, func(t *testing.T) {
			state := NewResponsesEventToAnthropicState()
			start := ResponsesStreamEvent{Type: "response.created"}
			starts := ResponsesEventToAnthropicEvents(&start, state)
			require.Len(t, starts, 1)
			assert.True(t, starts[0].Message.Usage.HasCacheCreationInputTokens())
			var events []AnthropicStreamEvent
			if terminal == "completed" {
				completed := ResponsesStreamEvent{Type: "response.completed", Response: &ResponsesResponse{Status: "completed", Usage: &ResponsesUsage{}}}
				events = ResponsesEventToAnthropicEvents(&completed, state)
			} else {
				events = FinalizeResponsesAnthropicStream(state)
			}
			var delta *AnthropicStreamEvent
			for i := range events {
				if events[i].Type == "message_delta" {
					delta = &events[i]
				}
			}
			require.NotNil(t, delta)
			require.NotNil(t, delta.Usage)
			assert.True(t, delta.Usage.HasCacheCreationInputTokens())
			assert.True(t, delta.Usage.CacheReadInputTokensPresent)
		})
	}
}

func TestAnthropicUsageAdapterZeroContracts(t *testing.T) {
	for _, usage := range []AnthropicUsage{
		anthropicUsageFromResponsesUsage(nil),
		anthropicUsageFromResponsesUsage(&ResponsesUsage{}),
		chatUsageToAnthropicUsage(nil),
		chatUsageToAnthropicUsage(&ChatUsage{}),
	} {
		encoded, err := json.Marshal(usage)
		require.NoError(t, err)
		var decoded AnthropicUsage
		require.NoError(t, json.Unmarshal(encoded, &decoded))
		assert.True(t, decoded.HasCacheCreationInputTokens())
		assert.Zero(t, decoded.CacheCreationInputTokens)
		assert.True(t, decoded.CacheReadInputTokensPresent)
	}

	for _, response := range []*AnthropicResponse{
		ChatCompletionsResponseToAnthropic(&ChatCompletionsResponse{}, "claude-sonnet-4"),
		ResponsesToAnthropic(&ResponsesResponse{}, "claude-sonnet-4"),
	} {
		assert.True(t, response.Usage.HasCacheCreationInputTokens())
		assert.True(t, response.Usage.CacheReadInputTokensPresent)
	}

	responsesState := NewResponsesEventToAnthropicState()
	chatState := NewChatCompletionsToAnthropicStreamState("claude-sonnet-4")
	startEvents := resToAnthHandleCreated(&ResponsesStreamEvent{}, responsesState)
	startEvents = append(startEvents, ensureCCAnthropicMessageStart(chatState)...)
	for _, event := range startEvents {
		encoded, err := json.Marshal(event)
		require.NoError(t, err)
		var decoded AnthropicStreamEvent
		require.NoError(t, json.Unmarshal(encoded, &decoded))
		require.NotNil(t, decoded.Message)
		assert.True(t, decoded.Message.Usage.HasCacheCreationInputTokens())
		assert.True(t, decoded.Message.Usage.CacheReadInputTokensPresent)
	}

	terminalEvents := FinalizeResponsesAnthropicStream(responsesState)
	terminalEvents = append(terminalEvents, FinalizeChatCompletionsAnthropicStream(chatState)...)
	usageEvents := 0
	for _, event := range terminalEvents {
		if event.Usage == nil {
			continue
		}
		encoded, err := json.Marshal(event)
		require.NoError(t, err)
		var decoded AnthropicStreamEvent
		require.NoError(t, json.Unmarshal(encoded, &decoded))
		require.NotNil(t, decoded.Usage)
		assert.True(t, decoded.Usage.HasCacheCreationInputTokens())
		assert.True(t, decoded.Usage.CacheReadInputTokensPresent)
		assert.Zero(t, decoded.Usage.CacheCreationInputTokens)
		usageEvents++
	}
	assert.Equal(t, 2, usageEvents)
}

func TestAnthropicConvertersRawCacheUsageLifecycle(t *testing.T) {
	for _, test := range []struct {
		name      string
		aggregate int
		want      []int
	}{
		{"zero aggregate derives partial TTL", 0, []int{20, 50, 50, 50, 30}},
		{"positive aggregate survives placeholders", 40, []int{40, 40, 40, 40, 40}},
	} {
		for _, terminal := range []string{"message_stop", "eof"} {
			t.Run(test.name+"/"+terminal, func(t *testing.T) {
				state := NewAnthropicEventToResponsesState()
				chatState := NewResponsesEventToChatState()
				chatState.IncludeUsage = true
				var completed *ResponsesResponse
				var chatUsage *ChatUsage
				consume := func(events []ResponsesStreamEvent) {
					for _, event := range events {
						if event.Type == "response.completed" {
							completed = event.Response
						}
						for _, chunk := range ResponsesEventToChatChunks(&event, chatState) {
							if chunk.Usage != nil {
								chatUsage = chunk.Usage
							}
						}
					}
				}
				start := AnthropicStreamEvent{Type: "message_start", Message: &AnthropicResponse{
					ID: "msg_cache", Model: "claude-sonnet-4", Usage: AnthropicUsage{
						InputTokens: 10, CacheReadInputTokens: 9,
						CacheCreationInputTokens: test.aggregate, CacheCreationInputTokensPresent: true,
					},
				}}
				consume(AnthropicEventToResponsesEvents(&start, state))
				for index, snapshot := range []string{
					`{"output_tokens":7,"cache_creation_input_tokens":0,"cache_creation":{"ephemeral_5m_input_tokens":20}}`,
					`{"cache_creation_input_tokens":0,"cache_creation":{"ephemeral_1h_input_tokens":30}}`,
					`{"input_tokens":0,"output_tokens":0,"cache_read_input_tokens":0,"cache_creation_input_tokens":0}`,
					`{"input_tokens":0,"output_tokens":0,"cache_read_input_tokens":0,"cache_creation_input_tokens":0}`,
					`{"cache_creation":{"ephemeral_5m_input_tokens":0}}`,
				} {
					var event AnthropicStreamEvent
					require.NoError(t, json.Unmarshal([]byte(`{"type":"message_delta","usage":`+snapshot+`}`), &event))
					consume(AnthropicEventToResponsesEvents(&event, state))
					require.Equal(t, test.want[index], state.CacheCreationInputTokens, "snapshot %d", index)
					require.Equal(t, 7, state.OutputTokens, "snapshot %d", index)
				}
				if terminal == "message_stop" {
					consume(AnthropicEventToResponsesEvents(&AnthropicStreamEvent{Type: "message_stop"}, state))
				} else {
					consume(FinalizeAnthropicResponsesStream(state))
				}
				want := test.want[len(test.want)-1]
				require.NotNil(t, completed)
				require.NotNil(t, completed.Usage)
				require.Equal(t, want, completed.Usage.CacheCreationInputTokens)
				require.Equal(t, 19+want, completed.Usage.InputTokens)
				require.Equal(t, 7, completed.Usage.OutputTokens)
				require.Equal(t, 26+want, completed.Usage.TotalTokens)
				require.NotNil(t, chatUsage)
				require.Equal(t, 19+want, chatUsage.PromptTokens)
				require.Equal(t, 7, chatUsage.CompletionTokens)
				require.NotNil(t, chatUsage.PromptTokensDetails)
				require.Equal(t, want, chatUsage.PromptTokensDetails.CacheCreationTokens)
				require.Equal(t, 9, chatUsage.PromptTokensDetails.CachedTokens)
				assert.Empty(t, FinalizeAnthropicResponsesStream(state))
				assert.Empty(t, FinalizeResponsesChatStream(chatState))
			})
		}
	}
}

func TestAnthropicUsageFromResponsesUsage_CacheCreation(t *testing.T) {
	usage := &ResponsesUsage{
		InputTokens:              20,
		OutputTokens:             5,
		CacheCreationInputTokens: 6,
		InputTokensDetails: &ResponsesInputTokensDetails{
			CachedTokens: 4,
		},
	}

	got := anthropicUsageFromResponsesUsage(usage)

	assert.Equal(t, 10, got.InputTokens, "input = total(20) - cache_read(4) - cache_creation(6)")
	assert.Equal(t, 5, got.OutputTokens)
	assert.Equal(t, 4, got.CacheReadInputTokens)
	assert.Equal(t, 6, got.CacheCreationInputTokens, "cache creation must be preserved")
}

func TestAnthropicUsageFromResponsesUsage_NoCacheCreation(t *testing.T) {
	usage := &ResponsesUsage{
		InputTokens:  10,
		OutputTokens: 5,
		InputTokensDetails: &ResponsesInputTokensDetails{
			CachedTokens: 3,
		},
	}

	got := anthropicUsageFromResponsesUsage(usage)

	assert.Equal(t, 7, got.InputTokens)
	assert.Equal(t, 3, got.CacheReadInputTokens)
	assert.Equal(t, 0, got.CacheCreationInputTokens)
}

func TestResponsesEventToAnthropicEvents_StreamingCacheCreation(t *testing.T) {
	state := NewResponsesEventToAnthropicState()
	state.MessageStartSent = true

	completedEvt := &ResponsesStreamEvent{
		Type: "response.completed",
		Response: &ResponsesResponse{
			Status: "completed",
			Usage: &ResponsesUsage{
				InputTokens:              20,
				OutputTokens:             5,
				CacheCreationInputTokens: 6,
				InputTokensDetails: &ResponsesInputTokensDetails{
					CachedTokens: 4,
				},
			},
		},
	}

	events := ResponsesEventToAnthropicEvents(completedEvt, state)

	var deltaEvt *AnthropicStreamEvent
	for i := range events {
		if events[i].Type == "message_delta" {
			deltaEvt = &events[i]
			break
		}
	}
	require.NotNil(t, deltaEvt, "should have message_delta event")
	require.NotNil(t, deltaEvt.Usage)
	assert.Equal(t, 6, deltaEvt.Usage.CacheCreationInputTokens, "streaming cache_creation must be preserved")
	assert.Equal(t, 10, deltaEvt.Usage.InputTokens, "input = 20 - 4(read) - 6(creation)")
	assert.Equal(t, 4, deltaEvt.Usage.CacheReadInputTokens)
}

func TestAnthropicToResponsesResponse_CacheCreation(t *testing.T) {
	resp := AnthropicResponse{
		ID:    "msg_test",
		Type:  "message",
		Role:  "assistant",
		Model: "claude-opus-4-6",
		Usage: AnthropicUsage{
			InputTokens:              10,
			OutputTokens:             5,
			CacheReadInputTokens:     4,
			CacheCreationInputTokens: 6,
		},
		StopReason: AnthropicStopReasonPtr("end_turn"),
	}

	out := AnthropicToResponsesResponse(&resp)

	require.NotNil(t, out.Usage)
	assert.Equal(t, 20, out.Usage.InputTokens, "total = input(10) + cache_read(4) + cache_creation(6)")
	assert.Equal(t, 6, out.Usage.CacheCreationInputTokens, "cache creation must round-trip")
}

func TestAnthropicUsageDecodesCacheCreationBreakdown(t *testing.T) {
	var usage AnthropicUsage
	require.NoError(t, json.Unmarshal([]byte(`{"input_tokens":10,"cache_creation":{"ephemeral_5m_input_tokens":0,"ephemeral_1h_input_tokens":7}}`), &usage))
	require.NotNil(t, usage.CacheCreation)
	require.NotNil(t, usage.CacheCreation.Ephemeral5mInputTokens)
	require.NotNil(t, usage.CacheCreation.Ephemeral1hInputTokens)
	assert.Equal(t, 0, *usage.CacheCreation.Ephemeral5mInputTokens)
	assert.Equal(t, 7, *usage.CacheCreation.Ephemeral1hInputTokens)
}

func TestAnthropicToResponsesResponse_UsesCacheCreationBreakdown(t *testing.T) {
	fiveMinutes := 2
	oneHour := 3
	resp := AnthropicResponse{Usage: AnthropicUsage{
		InputTokens: 10,
		CacheCreation: &AnthropicCacheCreation{
			Ephemeral5mInputTokens: &fiveMinutes,
			Ephemeral1hInputTokens: &oneHour,
		},
	}}

	out := AnthropicToResponsesResponse(&resp)
	require.NotNil(t, out.Usage)
	assert.Equal(t, 15, out.Usage.InputTokens)
	assert.Equal(t, 5, out.Usage.CacheCreationInputTokens)
}

func TestAnthropicEventToResponsesEvents_MergesCacheCreationBreakdown(t *testing.T) {
	tests := []struct {
		name      string
		delta     string
		want5m    int
		want1h    int
		wantTotal int
	}{
		{"explicit_1h_zero", `{"cache_creation":{"ephemeral_1h_input_tokens":0}}`, 2, 0, 2},
		{"explicit_5m_zero", `{"cache_creation":{"ephemeral_5m_input_tokens":0}}`, 0, 3, 3},
		{"omitted_details", `{}`, 2, 3, 5},
		{"empty_details", `{"cache_creation":{}}`, 2, 3, 5},
		{"legacy_aggregate_after_details", `{"cache_creation_input_tokens":99}`, 2, 3, 99},
		{"explicit_both_zero", `{"cache_creation_input_tokens":99,"cache_creation":{"ephemeral_5m_input_tokens":0,"ephemeral_1h_input_tokens":0}}`, 0, 0, 99},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var startUsage, deltaUsage AnthropicUsage
			require.NoError(t, json.Unmarshal([]byte(`{"input_tokens":10,"cache_read_input_tokens":4,"cache_creation":{"ephemeral_5m_input_tokens":2,"ephemeral_1h_input_tokens":3}}`), &startUsage))
			require.NoError(t, json.Unmarshal([]byte(test.delta), &deltaUsage))
			state := NewAnthropicEventToResponsesState()
			AnthropicEventToResponsesEvents(&AnthropicStreamEvent{
				Type:    "message_start",
				Message: &AnthropicResponse{ID: "msg_test", Usage: startUsage},
			}, state)
			assert.Equal(t, 5, state.CacheCreationInputTokens)
			AnthropicEventToResponsesEvents(&AnthropicStreamEvent{Type: "message_delta", Usage: &deltaUsage}, state)
			require.NotNil(t, state.CacheCreation.Ephemeral5mInputTokens)
			require.NotNil(t, state.CacheCreation.Ephemeral1hInputTokens)
			assert.Equal(t, test.want5m, *state.CacheCreation.Ephemeral5mInputTokens)
			assert.Equal(t, test.want1h, *state.CacheCreation.Ephemeral1hInputTokens)
			assert.Equal(t, test.wantTotal, state.CacheCreationInputTokens)
			AnthropicEventToResponsesEvents(&AnthropicStreamEvent{
				Type: "message_delta", Usage: &AnthropicUsage{OutputTokens: 7},
			}, state)

			events := AnthropicEventToResponsesEvents(&AnthropicStreamEvent{Type: "message_stop"}, state)
			require.Len(t, events, 1)
			require.Equal(t, "response.completed", events[0].Type)
			require.NotNil(t, events[0].Response)
			usage := events[0].Response.Usage
			require.NotNil(t, usage)
			assert.Equal(t, test.wantTotal, usage.CacheCreationInputTokens)
			assert.Equal(t, 14+test.wantTotal, usage.InputTokens)
			assert.Equal(t, 7, usage.OutputTokens)
			assert.Equal(t, 21+test.wantTotal, usage.TotalTokens)
		})
	}
}

func TestAnthropicEventToResponsesEvents_CacheCreationLegacyFallback(t *testing.T) {
	state := NewAnthropicEventToResponsesState()
	AnthropicEventToResponsesEvents(&AnthropicStreamEvent{
		Type:    "message_start",
		Message: &AnthropicResponse{Usage: AnthropicUsage{InputTokens: 10, CacheCreationInputTokens: 5}},
	}, state)
	AnthropicEventToResponsesEvents(&AnthropicStreamEvent{
		Type: "message_delta", Usage: &AnthropicUsage{CacheCreationInputTokens: 6, CacheCreation: &AnthropicCacheCreation{}},
	}, state)
	AnthropicEventToResponsesEvents(&AnthropicStreamEvent{Type: "message_delta", Usage: &AnthropicUsage{OutputTokens: 7}}, state)
	assert.Nil(t, state.CacheCreation.Ephemeral5mInputTokens)
	assert.Nil(t, state.CacheCreation.Ephemeral1hInputTokens)

	events := AnthropicEventToResponsesEvents(&AnthropicStreamEvent{Type: "message_stop"}, state)
	require.Len(t, events, 1)
	require.NotNil(t, events[0].Response)
	require.NotNil(t, events[0].Response.Usage)
	assert.Equal(t, 6, events[0].Response.Usage.CacheCreationInputTokens)
	assert.Equal(t, 16, events[0].Response.Usage.InputTokens)
}
