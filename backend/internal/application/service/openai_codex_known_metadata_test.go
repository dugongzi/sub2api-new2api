package service

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCodexKnownModelFallbackGPT62Metadata(t *testing.T) {
	cases := []struct {
		id          string
		context     string
		priority    string
		modalities  string
		displayName string
	}{
		{
			id:          "gpt-6.2-sol",
			context:     "500000",
			priority:    "1",
			modalities:  `["text","image","audio"]`,
			displayName: `"GPT-6.2-Sol"`,
		},
		{
			id:          "gpt-6.2-astra",
			context:     "272000",
			priority:    "2",
			modalities:  `["text","image"]`,
			displayName: `"GPT-6.2-Astra"`,
		},
	}

	for _, tc := range cases {
		t.Run(tc.id, func(t *testing.T) {
			descriptor := codexKnownModelFallback(tc.id)
			require.JSONEq(t, tc.context, string(descriptor["context_window"]))
			require.JSONEq(t, "872000", string(descriptor["max_context_window"]))
			require.JSONEq(t, tc.priority, string(descriptor["priority"]))
			require.JSONEq(t, tc.modalities, string(descriptor["input_modalities"]))
			require.JSONEq(t, tc.displayName, string(descriptor["display_name"]))
			require.JSONEq(t, `"low"`, string(descriptor["default_reasoning_level"]))
			require.JSONEq(t, `"code_mode_only"`, string(descriptor["tool_mode"]))

			originalContext := append(json.RawMessage(nil), descriptor["context_window"]...)
			descriptor["context_window"] = json.RawMessage("1")
			require.Equal(t, string(originalContext), string(codexKnownModelFallback(tc.id)["context_window"]))
		})
	}
}
