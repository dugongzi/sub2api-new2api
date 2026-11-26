//go:build unit

package service

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
)

// stringsJoin 把若干 SSE data 行拼成带空行分隔的流式 body。
func stringsJoin(lines ...string) string {
	out := ""
	for _, l := range lines {
		out += l + "\n\n"
	}
	return out
}

func TestCountGrokNativeSearchCallsFromJSONBytes(t *testing.T) {
	t.Parallel()
	require.Equal(t, 0, countGrokNativeSearchCallsFromJSONBytes(nil))
	require.Equal(t, 0, countGrokNativeSearchCallsFromJSONBytes([]byte(`{"output":[]}`)))
	body := []byte(`{"output":[
		{"type":"web_search_call","id":"ws1","status":"completed"},
		{"type":"x_search_call","id":"xs1"},
		{"type":"function_call","name":"tool_search","call_id":"ts1"},
		{"type":"function_call","name":"lookup","call_id":"other"}
	]}`)
	require.Equal(t, 3, countGrokNativeSearchCallsFromJSONBytes(body))
}

// xAI runs X Search (call_id xs_) and attachment search (as_) on its own server and reports
// them as custom_tool_call items. A custom tool the client declared keeps its call_ id.
func TestCountGrokNativeSearchCalls_ServerSideSearchCustomToolCall(t *testing.T) {
	t.Parallel()
	xSearch := `{"type":"custom_tool_call","id":"ctc_1","call_id":"xs_1","name":"x_keyword_search","input":"{}"}`
	attachment := `{"type":"custom_tool_call","id":"ctc_2","call_id":"as_1","name":"attachment_search","input":"{}"}`
	client := `{"type":"custom_tool_call","id":"ctc_3","call_id":"call_1","name":"exec","input":"dir"}`

	require.Equal(t, 2, countGrokNativeSearchCallsFromJSONBytes([]byte(`{"output":[`+xSearch+`,`+attachment+`,`+client+`]}`)))
	require.Equal(t, 0, countGrokNativeSearchCallsFromJSONBytes([]byte(`{"output":[`+client+`]}`)))

	sse := stringsJoin(
		`data: {"type":"response.output_item.done","item":`+xSearch+`}`,
		`data: {"type":"response.output_item.done","item":`+client+`}`,
		`data: {"type":"response.completed","response":{"output":[`+xSearch+`,`+client+`]}}`,
	)
	require.Equal(t, 1, countGrokNativeSearchCallsFromSSEBody(sse), "item.done and the terminal output list the same call once")
}

func TestCountGrokNativeSearchCallsFromJSONBytes_PrefersNestedResponse(t *testing.T) {
	t.Parallel()
	body := []byte(`{"output":[{"type":"web_search_call","id":"duplicate"}],"response":{"output":[{"type":"web_search_call","id":"duplicate"},{"type":"x_search_call","id":"xs1"}]}}`)
	require.Equal(t, 2, countGrokNativeSearchCallsFromJSONBytes(body))
}

func TestCountGrokNativeSearchCallsFromJSONBytes_FallsBackWhenNestedOutputNull(t *testing.T) {
	t.Parallel()
	body := []byte(`{"output":[{"type":"web_search_call","id":"ws1"}],"response":{"output":null}}`)
	require.Equal(t, 1, countGrokNativeSearchCallsFromJSONBytes(body))
}

func TestCountGrokNativeSearchCallsFromSSEBodyDedups(t *testing.T) {
	t.Parallel()
	sse := stringsJoin(
		`data: {"type":"response.output_item.done","item":{"type":"web_search_call","id":"ws1","call_id":"c1"}}`,
		`data: {"type":"response.output_item.done","item":{"type":"web_search_call","id":"ws1","call_id":"c1"}}`,
		`data: {"type":"response.completed","response":{"output":[{"type":"web_search_call","id":"ws1","call_id":"c1"},{"type":"x_search_call","id":"xs1","call_id":"c2"}]}}`,
	)
	require.Equal(t, 2, countGrokNativeSearchCallsFromSSEBody(sse))
}

func TestCountGrokNativeSearchCallsInSSEDataDedup_LiveStreamPath(t *testing.T) {
	t.Parallel()
	// Mirrors the live streaming accumulator: item.done then response.completed
	// for the same call_id must bill once (regression for ~2× surcharge).
	seen := make(map[string]struct{})
	done := []byte(`{"type":"response.output_item.done","item":{"type":"web_search_call","id":"ws1","call_id":"c1"}}`)
	completed := []byte(`{"type":"response.completed","response":{"output":[{"type":"web_search_call","id":"ws1","call_id":"c1"},{"type":"x_search_call","id":"xs1","call_id":"c2"}]}}`)
	require.Equal(t, 1, countGrokNativeSearchCallsInSSEDataDedup(done, seen))
	require.Equal(t, 1, countGrokNativeSearchCallsInSSEDataDedup(completed, seen))
	// Raw (no-dedup) path still double-counts the same envelope pair.
	require.Equal(t, 1, countGrokNativeSearchCallsInSSEData(done))
	require.Equal(t, 2, countGrokNativeSearchCallsInSSEData(completed))
}

func TestCountGrokNativeSearchCallsInSSEDataDedup_NoIDStillDedups(t *testing.T) {
	t.Parallel()
	// Upstream sometimes omits call_id/id; synthetic keys must still prevent 2×.
	seen := make(map[string]struct{})
	done := []byte(`{"type":"response.output_item.done","item":{"type":"web_search_call"}}`)
	completed := []byte(`{"type":"response.completed","response":{"output":[{"type":"web_search_call"}]}}`)
	require.Equal(t, 1, countGrokNativeSearchCallsInSSEDataDedup(done, seen))
	require.Equal(t, 0, countGrokNativeSearchCallsInSSEDataDedup(completed, seen))
}

func TestCountGrokNativeSearchCallsInSSEDataDedup_MultipleNoIDCalls(t *testing.T) {
	t.Parallel()
	seen := make(map[string]struct{})
	firstDone := []byte(`{"type":"response.output_item.done","item":{"type":"web_search_call"}}`)
	secondDone := []byte(`{"type":"response.output_item.done","item":{"type":"web_search_call"}}`)
	completed := []byte(`{"type":"response.completed","response":{"output":[{"type":"web_search_call"},{"type":"web_search_call"}]}}`)
	require.Equal(t, 1, countGrokNativeSearchCallsInSSEDataDedup(firstDone, seen))
	require.Equal(t, 1, countGrokNativeSearchCallsInSSEDataDedup(secondDone, seen))
	require.Equal(t, 0, countGrokNativeSearchCallsInSSEDataDedup(completed, seen))
}

// grokSearchUsageJSON 构造一个带（或不带）server_side_tool_usage_details 的 usage 对象。
func grokSearchUsageJSON(details string) string {
	usage := `{"input_tokens":5,"output_tokens":2,"total_tokens":7`
	if details != "" {
		usage += `,"server_side_tool_usage_details":` + details
	}
	return usage + "}"
}

func TestGrokSearchCountFromUsageJSON(t *testing.T) {
	t.Parallel()
	// xAI 在 usage.server_side_tool_usage_details 里报告按类成功计数，决定按调用计费；
	// 只有 web_search_calls / x_search_calls / document_search_calls 会被读取。
	xSearch := `{"type":"custom_tool_call","id":"ctc_1","call_id":"xs_1","name":"x_keyword_search","input":"{}"}`
	aSearch := `{"type":"custom_tool_call","id":"ctc_2","call_id":"as_1","name":"attachment_search","input":"{}"}`
	client := `{"type":"custom_tool_call","id":"ctc_3","call_id":"call_1","name":"exec","input":"dir"}`
	failed := `{"type":"custom_tool_call","id":"ctc_4","call_id":"xs_999","name":"x_thread_fetch","input":"{}","status":"failed"}`

	cases := []struct {
		name    string
		items   []string
		details string
		want    int
	}{
		{"x_search_calls only, posts and users fetched not read", []string{xSearch}, `{"x_search_calls":3,"x_posts_fetched":13,"x_users_fetched":3}`, 3},
		{"web_search_calls, x_search_calls summed, code_interpreter_calls not read", []string{xSearch}, `{"web_search_calls":2,"x_search_calls":1,"code_interpreter_calls":1,"x_posts_fetched":6}`, 3},
		{"document_search_calls", []string{xSearch}, `{"document_search_calls":5}`, 5},
		{"all three fields", []string{xSearch}, `{"web_search_calls":1,"x_search_calls":2,"document_search_calls":3}`, 6},
		{"only unrelated classes: usage wins with zero", []string{xSearch, aSearch}, `{"code_interpreter_calls":1,"file_search_calls":1,"mcp_calls":1,"x_posts_fetched":7,"x_users_fetched":2}`, 0},
		{"usage absent: items counted", []string{xSearch, aSearch, client}, "", 2},
		{"usage lower than items: failed call not billed", []string{xSearch, failed}, `{"x_search_calls":1}`, 1},
		{"usage zero, items present", []string{xSearch}, `{"x_search_calls":0}`, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			output := "["
			for i, it := range tc.items {
				if i > 0 {
					output += ","
				}
				output += it
			}
			output += "]"
			top := `{"output":` + output + `,"usage":` + grokSearchUsageJSON(tc.details) + "}"
			nested := `{"response":{"output":` + output + `,"usage":` + grokSearchUsageJSON(tc.details) + "}}"
			require.Equal(t, tc.want, countGrokNativeSearchCallsFromJSONBytes([]byte(top)))
			require.Equal(t, tc.want, countGrokNativeSearchCallsFromJSONBytes([]byte(nested)))
		})
	}
}

func TestGrokSearchCountWithTerminalUsage(t *testing.T) {
	t.Parallel()
	usage := `"usage":` + grokSearchUsageJSON(`{"x_search_calls":4}`)
	for _, eventType := range []string{"response.completed", "response.incomplete", "response.done"} {
		data := []byte(fmt.Sprintf(`{"type":%q,"response":{"output":[],%s}}`, eventType, usage))
		require.Equal(t, 4, grokSearchCountWithTerminalUsage(1, data), eventType)
	}
	for _, eventType := range []string{"response.created", "response.in_progress", "response.output_item.done"} {
		data := []byte(fmt.Sprintf(`{"type":%q,"response":{%s}}`, eventType, usage))
		require.Equal(t, 1, grokSearchCountWithTerminalUsage(1, data), eventType)
	}
	require.Equal(t, 1, grokSearchCountWithTerminalUsage(1, []byte(`{"type":"response.completed","response":{"usage":{"input_tokens":1}}}`)))
}
