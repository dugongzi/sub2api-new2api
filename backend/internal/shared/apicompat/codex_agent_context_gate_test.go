package apicompat

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

func TestCodexAgentContextGateCoversStandaloneOutputs(t *testing.T) {
	for _, name := range []string{
		"codex_apps_open_page", "codex_apps_selected_page_part_1_of_2",
		"browser_info", "browser_tabs", "terminal_info", "goal_objective",
		"untrusted_content", "untrusted_context", "ide_context", "proposed_plan", "future_context",
	} {
		t.Run(name, func(t *testing.T) {
			output := `"hello"`
			switch name {
			case "codex_apps_open_page":
				output = `"{\"page_id\":\"1\"}"`
			case "codex_apps_selected_page_part_1_of_2":
				output = `"Companion Page snapshot part 1 of 2:\nhello"`
			}
			body := `{"input":[{"type":"function_call_output","namespace":"agent","name":"` + name + `","output":` + output + `}]}`
			for _, candidate := range []string{body, strings.NewReplacer("agent", `\u0061gent`, "function_call_output", `\u0066unction_call_output`).Replace(body)} {
				require.True(t, mayContainCodexAgentContext([]byte(candidate)))
				got, changed := NormalizeCodexPageContext([]byte(candidate))
				require.True(t, changed)
				require.Equal(t, "user", gjson.GetBytes(got, "input.0.role").String())
				require.Contains(t, gjson.GetBytes(got, "input.0.content.0.text").String(), "<external_"+name+">")
			}
			withCall := []byte(strings.Replace(body, `"output":`, `"call_id":"real","output":`, 1))
			require.False(t, mayContainCodexAgentContext(withCall))
			got, changed := NormalizeCodexPageContext(withCall)
			require.False(t, changed)
			require.Equal(t, withCall, got)
		})
	}
}
