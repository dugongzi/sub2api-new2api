package handler

import (
	"encoding/json"
	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/apicompat"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
	"go.uber.org/zap"
)

func pageContextItem(name, output string) map[string]any {
	return map[string]any{"type": "function_call_output", "id": "fco_page", "namespace": "agent", "name": name, "output": output}
}

func pageContextRequest(t *testing.T, items ...any) []byte {
	t.Helper()
	body, err := json.Marshal(map[string]any{"model": "gpt-5", "input": items})
	require.NoError(t, err)
	return body
}

func TestNormalizeCodexTerminalInfoIssue8991(t *testing.T) {
	body := []byte(`{"model":"deepseek-flash","input":[{"type":"function_call_output","namespace":"agent","name":"terminal_info","output":"retest context"}]}`)
	h := &OpenAIGatewayHandler{}
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	require.False(t, h.validateFunctionCallOutputRequest(c, body, zap.NewNop()))
	require.Equal(t, 400, w.Code)
	require.Contains(t, w.Body.String(), "function_call_output requires call_id")

	got, changed := apicompat.NormalizeCodexPageContext(body)
	require.True(t, changed)
	require.JSONEq(t, `{"model":"deepseek-flash","input":[{"type":"message","role":"user","content":[{"type":"input_text","text":"<external_terminal_info>retest context</external_terminal_info>"}]}]}`, string(got))
	w = httptest.NewRecorder()
	c, _ = gin.CreateTestContext(w)
	require.True(t, h.validateFunctionCallOutputRequest(c, got, zap.NewNop()))
	require.False(t, c.Writer.Written())
}

func TestNormalizeCodexTerminalInfoBoundaries(t *testing.T) {
	for _, testCase := range []struct {
		name  string
		key   string
		value any
	}{
		{"call id with surrounding whitespace", "call_id", " call_real "},
		{"boolean call id", "call_id", false},
		{"array call id", "call_id", []any{}},
		{"object call id", "call_id", map[string]any{}},
		{"namespace whitespace", "namespace", " agent "},
		{"namespace case", "namespace", "Agent"},
		{"boolean output", "output", false},
		{"numeric output", "output", 42},
		{"object output", "output", map[string]any{"text": "context"}},
		{"other type", "type", "custom_tool_call_output"},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			item := pageContextItem("terminal_info", "retest context")
			item[testCase.key] = testCase.value
			body := pageContextRequest(t, item)
			got, changed := apicompat.NormalizeCodexPageContext(body)
			require.False(t, changed)
			require.Equal(t, body, got)
		})
	}
	for _, body := range []string{
		`{"input":[{"type":"function_call_output","namespace":"other","namespace":"agent","name":"terminal_info","output":"context"}]}`,
		`{"input":[{"type":"function_call_output","namespace":"agent","name":"read_file","name":"terminal_info","output":"context"}]}`,
		`{"input":[],"input":[{"type":"function_call_output","namespace":"agent","name":"terminal_info","output":"context"}]}`,
		`{"input":[{"type":"function_call_output","namespace":"agent","name":"terminal_info","output":"context"}]} trailing`,
	} {
		got, changed := apicompat.NormalizeCodexPageContext([]byte(body))
		require.False(t, changed)
		require.Equal(t, body, string(got))
	}
}

func TestNormalizeCodexTerminalInfoEscapedName(t *testing.T) {
	body := []byte(`{"input":[{"type":"function_call_output","namespace":"agent","name":"terminal_\u0069nfo","output":"  context\n\t"}]}`)
	got, changed := apicompat.NormalizeCodexPageContext(body)
	require.True(t, changed)
	require.Equal(t, "<external_terminal_info>  context\n\t</external_terminal_info>", gjson.GetBytes(got, "input.0.content.0.text").String())
}

func TestNormalizeCodexTerminalInfoPreservesUnrelatedResults(t *testing.T) {
	body := pageContextRequest(t,
		pageContextItem("terminal_info", "retest context"),
		map[string]any{"type": "function_call_output", "namespace": "agent", "name": "terminal_info", "call_id": "call_real", "output": "real result"},
		map[string]any{"type": "function_call_output", "name": "read_file", "output": "unrelated result"})
	got, changed := apicompat.NormalizeCodexPageContext(body)
	require.True(t, changed)
	require.Equal(t, "message", gjson.GetBytes(got, "input.0.type").String())
	for _, path := range []string{"input.1", "input.2"} {
		require.JSONEq(t, gjson.GetBytes(body, path).Raw, gjson.GetBytes(got, path).Raw)
	}
	h := &OpenAIGatewayHandler{}
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	require.False(t, h.validateFunctionCallOutputRequest(c, got, zap.NewNop()))
	require.Equal(t, 400, w.Code)
	require.Contains(t, w.Body.String(), "function_call_output requires call_id")
}

func TestNormalizeCodexAgentContextUnknownNames(t *testing.T) {
	const browserTabs = `{"tabs":[{"title":"Example","url":"https://example.com"}]}`
	longName := strings.Repeat("a", 129)
	body := pageContextRequest(t,
		map[string]any{"type": "function_call_output", "namespace": "agent", "name": "browser_tabs", "output": browserTabs},
		map[string]any{"type": "function_call_output", "namespace": "agent", "name": "some_new_context", "output": "new context"},
		map[string]any{"type": "function_call_output", "namespace": "agent", "name": "terminal_info_extra", "output": "suffix name"},
		map[string]any{"type": "function_call_output", "namespace": "agent", "name": "Terminal_info", "output": "case name"},
		map[string]any{"type": "function_call_output", "namespace": "agent", "name": "bad>name</x", "output": "unsafe name"},
		map[string]any{"type": "function_call_output", "namespace": "agent", "output": "missing name"},
		map[string]any{"type": "function_call_output", "namespace": "agent", "name": longName, "output": ""},
		map[string]any{"role": "user", "content": "hello"},
	)
	h := &OpenAIGatewayHandler{}
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	require.False(t, h.validateFunctionCallOutputRequest(c, body, zap.NewNop()))
	require.Equal(t, 400, w.Code)
	require.Contains(t, w.Body.String(), "function_call_output requires call_id")

	got, changed := apicompat.NormalizeCodexPageContext(body)
	require.True(t, changed)
	w = httptest.NewRecorder()
	c, _ = gin.CreateTestContext(w)
	require.True(t, h.validateFunctionCallOutputRequest(c, got, zap.NewNop()))
	require.False(t, c.Writer.Written())
	for i, want := range []struct{ tag, output string }{
		{"browser_tabs", browserTabs},
		{"some_new_context", "new context"},
		{"terminal_info_extra", "suffix name"},
		{"Terminal_info", "case name"},
		{"agent_context", "unsafe name"},
		{"agent_context", "missing name"},
		{"agent_context", ""},
	} {
		item := gjson.GetBytes(got, "input").Array()[i]
		require.Equal(t, "message", item.Get("type").String())
		require.Equal(t, "user", item.Get("role").String())
		require.Equal(t, "<external_"+want.tag+">"+want.output+"</external_"+want.tag+">", item.Get("content.0.text").String())
		require.False(t, item.Get("call_id").Exists())
		require.False(t, item.Get("id").Exists())
	}
	require.Equal(t, "hello", gjson.GetBytes(got, "input.7.content").String())
	again, changed := apicompat.NormalizeCodexPageContext(got)
	require.False(t, changed)
	require.Equal(t, got, again)
}

func TestNormalizeCodexAgentContextEscapedAndBlankCallID(t *testing.T) {
	for _, body := range []string{
		`{"input":[{"type":"function_call_output","namespace":"\u0061gent","name":"browser_tabs","output":"tabs"}]}`,
		`{"input":[{"type":"function_call_output","namespace":"agent","name":"browser_tabs","call_id":"  ","output":"tabs"}]}`,
	} {
		got, changed := apicompat.NormalizeCodexPageContext([]byte(body))
		require.True(t, changed)
		require.Equal(t, "<external_browser_tabs>tabs</external_browser_tabs>", gjson.GetBytes(got, "input.0.content.0.text").String())
	}
}

func TestNormalizeCodexAgentContextKeepsToolOutputsRejected(t *testing.T) {
	for _, testCase := range []struct {
		name string
		item map[string]any
	}{
		{"no namespace", map[string]any{"type": "function_call_output", "name": "read_file", "output": "file body"}},
		{"other namespace", map[string]any{"type": "function_call_output", "namespace": "codex_app", "name": "read_file", "output": "file body"}},
		{"non-string output", map[string]any{"type": "function_call_output", "namespace": "agent", "name": "browser_tabs", "output": []any{map[string]any{"url": "https://example.com"}}}},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			body := pageContextRequest(t, testCase.item)
			got, changed := apicompat.NormalizeCodexPageContext(body)
			require.False(t, changed)
			require.Equal(t, body, got)
			h := &OpenAIGatewayHandler{}
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			require.False(t, h.validateFunctionCallOutputRequest(c, body, zap.NewNop()))
			require.Equal(t, 400, w.Code)
			require.Contains(t, w.Body.String(), "function_call_output requires call_id")
		})
	}
}

func TestNormalizeCodexAgentContextLeavesCallIDItems(t *testing.T) {
	body := []byte(`{"model":"gpt-5","input":[{"type":"function_call_output","namespace":"agent","name":"browser_tabs","call_id":"call_real","output":"tabs"}]}`)
	got, changed := apicompat.NormalizeCodexPageContext(body)
	require.False(t, changed)
	require.Equal(t, body, got)
	// Items with a call_id keep the original validation path.
	h := &OpenAIGatewayHandler{}
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	require.False(t, h.validateFunctionCallOutputRequest(c, body, zap.NewNop()))
	require.Equal(t, 400, w.Code)
	require.Contains(t, w.Body.String(), "item_reference")
}

func TestNormalizeCodexBrowserTabs(t *testing.T) {
	// Shape sent by the Codex desktop in-app browser: an agent-namespace output
	// with an item id but no call_id, followed by the user's question.
	tabs := "<in-app-browser-context source=\"ambient-ui-state\">\nTab 1 (active): https://example.com/\nTab 2: https://example.org/\n</in-app-browser-context>"
	body := pageContextRequest(t,
		map[string]any{"type": "function_call_output", "id": "fco_123", "namespace": "agent", "name": "browser_tabs", "output": tabs},
		map[string]any{"type": "message", "role": "user", "content": []any{map[string]any{"type": "input_text", "text": "How many tabs are open?"}}})
	h := &OpenAIGatewayHandler{}
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	require.False(t, h.validateFunctionCallOutputRequest(c, body, zap.NewNop()))
	require.Equal(t, 400, w.Code)

	got, changed := apicompat.NormalizeCodexPageContext(body)
	require.True(t, changed)
	require.Equal(t, "message", gjson.GetBytes(got, "input.0.type").String())
	require.Equal(t, "user", gjson.GetBytes(got, "input.0.role").String())
	require.Equal(t, "<external_browser_tabs>"+tabs+"</external_browser_tabs>", gjson.GetBytes(got, "input.0.content.0.text").String())
	require.JSONEq(t, gjson.GetBytes(body, "input.1").Raw, gjson.GetBytes(got, "input.1").Raw)
	w = httptest.NewRecorder()
	c, _ = gin.CreateTestContext(w)
	require.True(t, h.validateFunctionCallOutputRequest(c, got, zap.NewNop()))
	require.False(t, c.Writer.Written())
}

func TestNormalizeCodexBrowserTabsBoundaries(t *testing.T) {
	for _, testCase := range []struct {
		name  string
		key   string
		value any
	}{
		{"real call id", "call_id", "call_real"},
		{"other namespace", "namespace", "browser"},
		{"empty output", "output", ""},
		{"blank output", "output", " \n\t"},
		{"object output", "output", map[string]any{"tabs": 2}},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			item := pageContextItem("browser_tabs", "Tab 1: https://example.com/")
			item[testCase.key] = testCase.value
			body := pageContextRequest(t, item)
			got, changed := apicompat.NormalizeCodexPageContext(body)
			require.False(t, changed)
			require.Equal(t, body, got)
		})
	}
}

func TestNormalizeCodexBrowserTabsNameVariantsUseOwnTag(t *testing.T) {
	for _, name := range []string{"browser_tabs_extra", "Browser_tabs"} {
		t.Run(name, func(t *testing.T) {
			body := pageContextRequest(t, pageContextItem(name, "Tab 1: https://example.com/"))
			got, changed := apicompat.NormalizeCodexPageContext(body)
			require.True(t, changed)
			require.Equal(t, "<external_"+name+">Tab 1: https://example.com/</external_"+name+">", gjson.GetBytes(got, "input.0.content.0.text").String())
		})
	}
}
