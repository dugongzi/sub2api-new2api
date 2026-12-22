//go:build unit

package service

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCacheableDeveloperPrefixSeparatesImageInput(t *testing.T) {
	for _, model := range []string{"gpt-6.2-sol", "gpt-6.3-astra"} {
		body := map[string]any{
			"model": model, "instructions": "turn",
			"input": []any{map[string]any{"role": "system", "content": []any{
				map[string]any{"type": "input_text", "text": "reusable"},
				map[string]any{"type": "input_image", "image_url": "https://example.invalid/test.png"},
			}}},
		}
		applyCodexOAuthTransformWithOptions(body, codexOAuthTransformOptions{OmitPromotedSystemMessagesFromInput: true})
		items := body["input"].([]any)
		require.Len(t, items, 2)
		require.Equal(t, "turn", body["instructions"])
		require.Equal(t, "developer", items[0].(map[string]any)["role"])
		require.Equal(t, "user", items[1].(map[string]any)["role"])
		require.Len(t, items[0].(map[string]any)["content"], 1)
		require.Len(t, items[1].(map[string]any)["content"], 1)
	}
}

func BenchmarkCodexCacheableSystemPrefix(b *testing.B) {
	input := make([]any, 1001)
	system := map[string]any{"role": "system", "content": "reusable guidance"}
	input[0] = system
	for i := 1; i < len(input); i++ {
		input[i] = map[string]any{"role": "user", "content": "hello"}
	}
	b.ReportAllocs()
	for b.Loop() {
		system["role"] = "system"
		req := map[string]any{"model": "gpt-6.2-sol", "input": input, "instructions": "this turn"}
		applyCodexOAuthTransform(req, false, false)
	}
}

func TestCacheableDeveloperPrefixKeepsConfigurationOrderAndContinuation(t *testing.T) {
	for _, model := range []string{"gpt-6.2-sol", "gpt-6.3-astra"} {
		for _, prev := range []string{"", "resp_prior"} {
			update := map[string]any{"type": "configuration_update", "reasoning": map[string]any{"effort": "high"}}
			body := map[string]any{"model": model, "input": []any{update, map[string]any{"role": "user", "content": "hi"}}}
			if prev != "" {
				body["previous_response_id"] = prev
			}
			applyCodexOAuthTransform(body, false, false)
			items := body["input"].([]any)
			require.Equal(t, update, items[0])
			if prev == "" {
				require.Len(t, items, 3)
				require.Equal(t, "developer", items[1].(map[string]any)["role"])
			} else {
				require.Len(t, items, 2)
			}
			require.Equal(t, "user", items[len(items)-1].(map[string]any)["role"])
		}
	}
}
