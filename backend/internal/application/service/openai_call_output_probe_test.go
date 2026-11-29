package service

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func jsonUEscape(hex string) string { return `\` + "u" + hex }

func TestResponsesInputHasFunctionCallOutputNamed(t *testing.T) {
	cases := []struct {
		name string
		body string
		want bool
	}{
		{"declared tool only", `{"tools":[{"type":"function","name":"automation_update"}],"input":[{"type":"function_call_output","call_id":"c","name":"other","output":"ok"}]}`, false},
		{"matching output", `{"input":[{"type":"function_call_output","name":"automation_update","output":"x"}]}`, true},
		{"prefix match", `{"input":[{"type":"function_call_output","name":"codex_apps_selected_page_part_1_of_2"}]}`, true},
		{"escaped key", `{"input":[{"` + jsonUEscape("0074") + `ype":"function_call_output","name":"automation_update"}]}`, true},
		{"escaped value", `{"input":[{"type":"function_call_output","name":"` + jsonUEscape("0061") + `utomation_update"}]}`, true},
		{"type not output", `{"input":[{"type":"function_call","name":"automation_update"}]}`, false},
		{"non-object item", `{"input":["function_call_output automation_update"]}`, false},
		{"input not array", `{"input":{"type":"function_call_output","name":"automation_update"}}`, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, ResponsesInputHasFunctionCallOutputNamed([]byte(tc.body), "automation_update", "codex_apps_selected_page_part_"))
		})
	}
}

// referenceOpenAIRequestBodyHasTools is the scan without the literal gate.
