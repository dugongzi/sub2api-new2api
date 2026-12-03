package apicompat

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

func codexProbeUnicodeEscape(hex string) string {
	return `\` + "u" + hex
}

func TestMayContainCodexCallOutputCandidateUnicodeEscapes(t *testing.T) {
	cases := []struct {
		name string
		body string
		want bool
	}{
		{
			name: "escaped type character",
			body: `{"input":[{"type":"function_call_outpu` + codexProbeUnicodeEscape("0074") + `","name":"automation_update"}]}`,
			want: true,
		},
		{
			name: "escaped name character",
			body: `{"input":[{"type":"function_call_output","name":"` + codexProbeUnicodeEscape("0061") + `utomation_update"}]}`,
			want: true,
		},
		{
			name: "declared tool is not an input output",
			body: `{"tools":[{"type":"function","name":"automation_update"}],"input":[{"type":"function_call","name":"automation_update"}]}`,
			want: false,
		},
		{
			name: "unrelated escaped text",
			body: `{"input":[{"type":"message","content":"` + codexProbeUnicodeEscape("0061") + `utomation_update"}]}`,
			want: false,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, mayContainCodexCallOutputCandidate([]byte(tc.body), "automation_update"))
		})
	}
}

func TestNormalizeCodexCallOutputBootstrapEscapedDiscriminators(t *testing.T) {
	output := "Automation: Review\n" +
		"Automation ID: review\n" +
		"Automation memory: $CODEX_HOME/automations/review/memory.md\n" +
		"Last run: never\n\nRun the review."
	body := []byte(`{"input":[{"type":"function_call_outpu` + codexProbeUnicodeEscape("0074") +
		`","namespace":"codex_app","name":"` + codexProbeUnicodeEscape("0061") + `utomation_update","output":` +
		string(mustMarshalJSON(t, output)) + `}]}`)

	// W openai_gateway_handler.go:1729-1761 gates the page/delegation/automation
	// normalizers before its Responses validation path. L runs this shared owner
	// from both HTTP Responses and WS ingress before forwarding, so this test locks
	// the same candidate-before-normalize semantics for both transports.
	got, kind, changed := NormalizeCodexCallOutputBootstrap(body)
	require.True(t, changed)
	require.Equal(t, CodexBootstrapAutomation, kind)
	require.Equal(t, "message", gjson.GetBytes(got, "input.0.type").String())
	require.Equal(t, output, gjson.GetBytes(got, "input.0.content.0.text").String())
}

func TestNormalizeCodexPageContextEscapedDiscriminators(t *testing.T) {
	body := []byte(`{"input":[{"type":"function_call_outpu` + codexProbeUnicodeEscape("0074") +
		`","namespace":"agent","name":"` + codexProbeUnicodeEscape("0067") +
		`oal_objective","output":"review the supplied context"}]}`)

	got, changed := NormalizeCodexPageContext(body)
	require.True(t, changed)
	require.Equal(t, "message", gjson.GetBytes(got, "input.0.type").String())
	require.Equal(t, "user", gjson.GetBytes(got, "input.0.role").String())
	require.Equal(t, "<external_goal_objective>review the supplied context</external_goal_objective>", gjson.GetBytes(got, "input.0.content.0.text").String())
}

func TestResponsesInputHasAgentFunctionCallOutput(t *testing.T) {
	cases := []struct {
		name string
		body string
		want bool
	}{
		{"unknown name", `{"input":[{"type":"function_call_output","namespace":"agent","name":"browser_tabs","output":"tabs"}]}`, true},
		{"blank call id", `{"input":[{"type":"function_call_output","namespace":"agent","name":"browser_tabs","call_id":" ","output":"tabs"}]}`, true},
		{"no namespace", `{"input":[{"type":"function_call_output","name":"read_file","output":"body"}]}`, false},
		{"other namespace", `{"input":[{"type":"function_call_output","namespace":"codex_app","name":"read_file","output":"body"}]}`, false},
		{"real call id", `{"input":[{"type":"function_call_output","namespace":"agent","name":"browser_tabs","call_id":"call_real","output":"tabs"}]}`, false},
		{"escaped type", `{"input":[{"\u0074ype":"function_call_output","namespace":"agent","name":"browser_tabs"}]}`, true},
		{"escaped namespace", `{"input":[{"type":"function_call_output","namespace":"\u0061gent","name":"browser_tabs"}]}`, true},
		{"type not output", `{"input":[{"type":"function_call","namespace":"agent","name":"browser_tabs"}]}`, false},
		{"non-object item", `{"input":["function_call_output agent browser_tabs"]}`, false},
		{"input not array", `{"input":{"type":"function_call_output","namespace":"agent","name":"browser_tabs"}}`, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, ResponsesInputHasAgentFunctionCallOutput([]byte(tc.body)))
		})
	}
}
