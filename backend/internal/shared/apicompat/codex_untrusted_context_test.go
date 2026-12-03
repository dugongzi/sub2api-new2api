package apicompat

// 移植自 W handler/openai_page_context_test.go:57-210（untrusted context 部分）。
// 偏差：W 的 normalizeCodexUntrustedContext 对应 L 的 NormalizeCodexPageContext；
// W 测试中经 OpenAIGatewayHandler.validateFunctionCallOutputRequest 的断言依赖 handler
// 包，apicompat 无法引用，故省略这些断言，只保留归一化结果断言。

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

func untrustedContextItem(name, output string) map[string]any {
	return map[string]any{"type": "function_call_output", "id": "fco_page", "namespace": "agent", "name": name, "output": output}
}

func untrustedContextRequest(t *testing.T, items ...any) []byte {
	t.Helper()
	body, err := json.Marshal(map[string]any{"model": "gpt-5", "input": items})
	require.NoError(t, err)
	return body
}

var codexTextContextNamesForTest = []string{"browser_info", "browser_tabs", "terminal_info", "goal_objective", "untrusted_context", "untrusted_content", "ide_context", "proposed_plan"}

func TestNormalizeCodexAdditionalUntrustedContext(t *testing.T) {
	for _, name := range codexTextContextNamesForTest {
		t.Run(name, func(t *testing.T) {
			output := "external context\nline two"
			if name == "ide_context" {
				output = "# Context from my IDE setup:\n\n## Active file: main.go\n\n## Active selection of the file:\nfunc main() {}"
			}
			contextItem := map[string]any{"type": "function_call_output", "namespace": "agent", "name": name, "output": output}
			body := untrustedContextRequest(t, contextItem,
				map[string]any{"role": "user", "content": "continue"})

			got, changed := NormalizeCodexPageContext(body)
			require.True(t, changed)
			item := gjson.GetBytes(got, "input.0")
			require.Equal(t, "message", item.Get("type").String())
			require.Equal(t, "user", item.Get("role").String())
			require.Equal(t, "<external_"+name+">"+output+"</external_"+name+">", item.Get("content.0.text").String())
			require.False(t, item.Get("call_id").Exists())
			require.Equal(t, "continue", gjson.GetBytes(got, "input.1.content").String())
			again, changed := NormalizeCodexPageContext(got)
			require.False(t, changed)
			require.Equal(t, got, again)
		})
	}
}

func TestNormalizeCodexAdditionalUntrustedContextPreservesRealAndMalformedOutputs(t *testing.T) {
	for _, name := range codexTextContextNamesForTest {
		for _, override := range []map[string]any{
			{"call_id": "call_real"},
			{"call_id": nil},
			{"call_id": 42},
			{"namespace": "other"},
			{"namespace": nil},
			{"namespace": 42},
			{"output": []any{map[string]any{"type": "encrypted_content", "encrypted_content": "sealed"}}},
			{"output": nil},
		} {
			item := untrustedContextItem(name, "context")
			for key, value := range override {
				item[key] = value
			}
			body := untrustedContextRequest(t, item)
			got, changed := NormalizeCodexPageContext(body)
			require.False(t, changed, "name=%s override=%v", name, override)
			require.Equal(t, body, got)
		}
		for _, field := range []string{"namespace", "output"} {
			item := untrustedContextItem(name, "context")
			delete(item, field)
			body := untrustedContextRequest(t, item)
			got, changed := NormalizeCodexPageContext(body)
			require.False(t, changed)
			require.Equal(t, body, got)
		}
	}
	// Recognized external context cannot make an unrelated tool result valid.
	body := untrustedContextRequest(t, untrustedContextItem("browser_info", "tab"),
		map[string]any{"type": "function_call_output", "name": "read_file", "output": "result"})
	got, changed := NormalizeCodexPageContext(body)
	require.True(t, changed)
	require.Equal(t, "function_call_output", gjson.GetBytes(got, "input.1.type").String())
	require.Equal(t, "read_file", gjson.GetBytes(got, "input.1.name").String())

	// Keep historical calls, prior response and exact numeric metadata intact.
	body = []byte(`{"model":"gpt-5","previous_response_id":"resp_history","metadata":{"large":9007199254740993},"input":[{"type":"function_call","name":"read_file","call_id":"call_real","arguments":"{}"},{"type":"function_call_output","call_id":"call_real","output":"result"},{"type":"function_call_output","namespace":"agent","name":"goal_objective","output":"finish"}]}`)
	got, changed = NormalizeCodexPageContext(body)
	require.True(t, changed)
	require.Equal(t, "resp_history", gjson.GetBytes(got, "previous_response_id").String())
	require.Equal(t, "9007199254740993", gjson.GetBytes(got, "metadata.large").Raw)
	for _, index := range []string{"input.0", "input.1"} {
		require.JSONEq(t, gjson.GetBytes(body, index).Raw, gjson.GetBytes(got, index).Raw)
	}
}

func TestNormalizeCodexAdditionalUntrustedContextBlankCallIDsAndMixedInput(t *testing.T) {
	names := codexTextContextNamesForTest
	for _, callID := range []string{"", " \t\n"} {
		items := make([]any, 0, len(names))
		for _, name := range names {
			item := untrustedContextItem(name, "context for "+name)
			item["call_id"] = callID
			delete(item, "id")
			items = append(items, item)
		}
		got, changed := NormalizeCodexPageContext(untrustedContextRequest(t, items...))
		require.True(t, changed)
		require.Len(t, gjson.GetBytes(got, "input").Array(), len(names))
		for i, item := range gjson.GetBytes(got, "input").Array() {
			require.Equal(t, "user", item.Get("role").String())
			require.Equal(t, "<external_"+names[i]+">context for "+names[i]+"</external_"+names[i]+">", item.Get("content.0.text").String())
		}
	}
}

func TestNormalizeCodexAdditionalUntrustedContextRejectsDuplicateMembers(t *testing.T) {
	for _, name := range codexTextContextNamesForTest {
		for _, body := range []string{
			`{"input":[{"type":"function_call_output","namespace":"agent","name":"` + name + `","call_id":"real","call_id":"","output":"context"}]}`,
			`{"input":[{"type":"function_call_output","namespace":"agent","name":"` + name + `","output":"first","output":"second"}]}`,
		} {
			got, changed := NormalizeCodexPageContext([]byte(body))
			require.False(t, changed)
			require.Equal(t, body, string(got))
		}
	}
}

func TestNormalizeCodexProposedPlanChunks(t *testing.T) {
	chunks := []string{"# Plan\n", " \n\t", "1. Run tests."}
	var items []any
	for _, chunk := range chunks {
		items = append(items, untrustedContextItem("proposed_plan", chunk))
	}
	got, changed := NormalizeCodexPageContext(untrustedContextRequest(t, items...))
	require.True(t, changed)
	messages := gjson.GetBytes(got, "input").Array()
	require.Len(t, messages, len(chunks))
	for i, message := range messages {
		require.Equal(t, "user", message.Get("role").String())
		require.Equal(t, "<external_proposed_plan>"+chunks[i]+"</external_proposed_plan>", message.Get("content.0.text").String())
	}
}

func TestNormalizeCodexAdditionalUntrustedContextBlankOutput(t *testing.T) {
	for _, name := range codexTextContextNamesForTest {
		for _, output := range []string{"", " \t"} {
			body := untrustedContextRequest(t, untrustedContextItem(name, output))
			got, changed := NormalizeCodexPageContext(body)
			wantChange := name == "untrusted_content" || (name == "proposed_plan" && output != "")
			require.Equal(t, wantChange, changed, "name=%s output=%q", name, output)
			if wantChange {
				require.Equal(t, "<external_"+name+">"+output+"</external_"+name+">", gjson.GetBytes(got, "input.0.content.0.text").String())
			} else {
				require.Equal(t, body, got)
			}
		}
	}
}
