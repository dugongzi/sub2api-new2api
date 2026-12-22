package apicompat

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestAnthropicPairing_ReordersResultsAndKeepsOtherContent(t *testing.T) {
	msgs := convertAnthropic(t, `[
		{"role":"user","content":"start"},
		{"type":"function_call","call_id":"call_A","name":"a","arguments":"{}"},
		{"role":"assistant","content":"working"},
		{"type":"function_call","call_id":"call_B","name":"b","arguments":{"n":2}},
		{"type":"function_call_output","call_id":"call_B","output":"old"},
		{"role":"user","content":"extra"},
		{"type":"function_call_output","call_id":"fc_call_A","output":"first"},
		{"type":"function_call_output","call_id":"call_B","output":"last"},
		{"type":"function_call","call_id":"call_missing","name":"skip","arguments":"{}"},
		{"role":"user","content":"end"}
	]`)

	require.Len(t, msgs, 3)
	require.Equal(t, `"start"`, string(msgs[0].Content))
	require.JSONEq(t, `[
		{"type":"text","text":"working"},
		{"type":"tool_use","id":"call_A","name":"a","input":{}},
		{"type":"tool_use","id":"call_B","name":"b","input":{"n":2}}
	]`, string(msgs[1].Content))
	require.JSONEq(t, `[
		{"type":"tool_result","tool_use_id":"call_A","content":"first"},
		{"type":"tool_result","tool_use_id":"call_B","content":"last"},
		{"type":"text","text":"extra"},
		{"type":"text","text":"end"}
	]`, string(msgs[2].Content))
}

func TestAnthropicPairing_InvalidArgumentDoesNotDiscardSiblings(t *testing.T) {
	msgs := convertAnthropic(t, `[
		{"type":"function_call","call_id":"call_bad","name":"incomplete","arguments":"{"},
		{"type":"function_call","call_id":"call_ok","name":"valid","arguments":"{}"},
		{"type":"function_call_output","call_id":"call_bad","output":"ignored"},
		{"type":"function_call_output","call_id":"call_ok","output":"kept"}
	]`)
	require.Len(t, msgs, 2)
	require.JSONEq(t, `[{"type":"tool_use","id":"call_ok","name":"valid","input":{}}]`, string(msgs[0].Content))
	require.JSONEq(t, `[{"type":"tool_result","tool_use_id":"call_ok","content":"kept"}]`, string(msgs[1].Content))
}

func TestAnthropicPairing_ResultBeforeCallRetainsIndependentContent(t *testing.T) {
	msgs := convertAnthropic(t, `[
		{"role":"user","content":"before"},
		{"type":"function_call_output","call_id":"call_A","output":"answer"},
		{"role":"user","content":"after"},
		{"type":"function_call","call_id":"call_A","name":"lookup","arguments":"{}"}
	]`)
	require.Len(t, msgs, 3)
	require.JSONEq(t, `[{"type":"text","text":"before"},{"type":"text","text":"after"}]`, string(msgs[0].Content))
	require.JSONEq(t, `[{"type":"tool_result","tool_use_id":"call_A","content":"answer"}]`, string(msgs[2].Content))
}

func parallelAnthropicHistory(n int) json.RawMessage {
	var input strings.Builder
	_, _ = input.WriteString(`[{"role":"user","content":"start"}`)
	for i := range n {
		fmt.Fprintf(&input, `,{"type":"function_call","call_id":"call_%d","name":"lookup","arguments":{"i":%d}}`, i, i)
	}
	for i := n - 1; i >= 0; i-- {
		fmt.Fprintf(&input, `,{"type":"function_call_output","call_id":"call_%d","output":"value <%d>"}`, i, i)
	}
	_, _ = input.WriteString(`,{"role":"user","content":"continue"}]`)
	return json.RawMessage(input.String())
}

func TestAnthropicPairing_LongParallelHistory(t *testing.T) {
	const count = 128
	_, msgs, err := convertResponsesInputToAnthropic("", parallelAnthropicHistory(count))
	require.NoError(t, err)
	require.Len(t, msgs, 3)
	calls := parseContentBlocks(msgs[1].Content)
	results := parseContentBlocks(msgs[2].Content)
	require.Len(t, calls, count)
	require.Len(t, results, count+1)
	for i := range count {
		require.Equal(t, fmt.Sprintf("call_%d", i), calls[i].ID)
		require.Equal(t, calls[i].ID, results[i].ToolUseID)
		require.JSONEq(t, fmt.Sprintf(`"value <%d>"`, i), string(results[i].Content))
	}
	require.Equal(t, "continue", results[count].Text)
}

func BenchmarkResponsesToAnthropicParallelCalls(b *testing.B) {
	for _, count := range []int{1, 16, 64, 128} {
		b.Run(fmt.Sprint(count), func(b *testing.B) {
			input := parallelAnthropicHistory(count)
			b.SetBytes(int64(len(input)))
			b.ReportAllocs()
			for b.Loop() {
				_, msgs, err := convertResponsesInputToAnthropic("", input)
				if err != nil || len(msgs) != 3 {
					b.Fatalf("got %d messages, err=%v", len(msgs), err)
				}
			}
		})
	}
}
