package openai

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGPT62CodexBaseInstructionsUseModelMetadata(t *testing.T) {
	cases := []struct {
		model string
		raw   []byte
	}{
		{model: "gpt-6.2-sol", raw: CodexGPT62SolMetadata},
		{model: "gpt-6.2-astra", raw: CodexGPT62AstraMetadata},
	}
	instructions := make([]string, 0, len(cases))
	for _, tc := range cases {
		var descriptor struct {
			ModelMessages struct {
				InstructionsTemplate string `json:"instructions_template"`
			} `json:"model_messages"`
		}
		require.NoError(t, json.Unmarshal(tc.raw, &descriptor))
		require.NotEmpty(t, descriptor.ModelMessages.InstructionsTemplate)
		require.Equal(t, descriptor.ModelMessages.InstructionsTemplate, CodexBaseInstructionsForModel(tc.model))
		instructions = append(instructions, descriptor.ModelMessages.InstructionsTemplate)
	}
	require.NotEqual(t, instructions[0], instructions[1])
}
