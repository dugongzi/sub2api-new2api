package service

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

func TestSanitizeOpenAIResponsesToolParameterTypes(t *testing.T) {
	t.Run("messages schema null required only follows schema edges", func(t *testing.T) {
		body := []byte(`{"messages":[{"role":"user","content":"required:null"}],"tools":[{"input_schema":{"type":null,"required":null,"properties":{"required":{"type":"string"},"nested":{"type":"object","required":null}},"default":{"required":null},"const":{"required":null},"allOf":[{"required":null}]}}]}`)
		sanitized, changed, err := sanitizeOpenAIResponsesToolParameterTypes(body)
		require.NoError(t, err)
		require.True(t, changed)
		require.True(t, json.Valid(sanitized))
		require.Equal(t, "[]", gjson.GetBytes(sanitized, "tools.0.input_schema.required").Raw)
		require.Equal(t, "[]", gjson.GetBytes(sanitized, "tools.0.input_schema.properties.nested.required").Raw)
		require.Equal(t, "[]", gjson.GetBytes(sanitized, "tools.0.input_schema.allOf.0.required").Raw)
		require.Equal(t, "null", gjson.GetBytes(sanitized, "tools.0.input_schema.default.required").Raw)
		require.Equal(t, "null", gjson.GetBytes(sanitized, "tools.0.input_schema.const.required").Raw)
		require.Equal(t, "string", gjson.GetBytes(sanitized, "tools.0.input_schema.properties.required.type").String())
	})
	t.Run("top level function tool", func(t *testing.T) {
		body := []byte(`{"model":"gpt-5.6-sol","input":"Reply with OK.","tools":[{"type":"function","name":"automation_update","description":"Update an automation.","parameters":{"type":null,"properties":{}}}]}`)

		sanitized, changed, err := sanitizeOpenAIResponsesToolParameterTypes(body)

		require.NoError(t, err)
		require.True(t, changed)
		require.Equal(t, "object", gjson.GetBytes(sanitized, "tools.0.parameters.type").String())
		require.Equal(t, "automation_update", gjson.GetBytes(sanitized, "tools.0.name").String())
		require.Equal(t, "gpt-5.6-sol", gjson.GetBytes(sanitized, "model").String())
	})

	t.Run("nested historical and chat completions tools", func(t *testing.T) {
		body := []byte(`{"input":[{"type":"additional_tools","tools":[{"type":"namespace","tools":[{"type":"function","name":"nested","parameters":{"type":null}}]}]}],"tools":[{"type":"function","function":{"name":"legacy","parameters":{"type":null}}}]}`)

		sanitized, changed, err := sanitizeOpenAIResponsesToolParameterTypes(body)

		require.NoError(t, err)
		require.True(t, changed)
		require.Equal(t, "object", gjson.GetBytes(sanitized, "input.0.tools.0.tools.0.parameters.type").String())
		require.Equal(t, "object", gjson.GetBytes(sanitized, "tools.0.function.parameters.type").String())
	})

	t.Run("valid and missing types stay byte identical", func(t *testing.T) {
		for _, body := range [][]byte{
			[]byte(`{"tools":[{"type":"function","parameters":{"type":"object"}}]}`),
			[]byte(`{"tools":[{"type":"function","parameters":{"properties":{}}}]}`),
		} {
			sanitized, changed, err := sanitizeOpenAIResponsesToolParameterTypes(body)
			require.NoError(t, err)
			require.False(t, changed)
			require.Equal(t, body, sanitized)
		}
	})

	t.Run("malformed shapes are no ops", func(t *testing.T) {
		for _, body := range [][]byte{
			nil,
			[]byte(`{"tools":null}`),
			[]byte(`{"tools":{"type":"function"}}`),
			[]byte(`{"tools":["freeform"]}`),
			[]byte(`{"tools":[{"parameters":null}]}`),
			[]byte(`{"tools":[{"parameters":{"type":["object","null"]}}]}`),
		} {
			sanitized, changed, err := sanitizeOpenAIResponsesToolParameterTypes(body)
			require.NoError(t, err)
			require.False(t, changed)
			require.Equal(t, body, sanitized)
		}
	})

	t.Run("does not mutate input", func(t *testing.T) {
		body := []byte(`{"tools":[{"parameters":{"type":null}}]}`)
		original := append([]byte(nil), body...)

		sanitized, changed, err := sanitizeOpenAIResponsesToolParameterTypes(body)

		require.NoError(t, err)
		require.True(t, changed)
		require.Equal(t, original, body)
		require.NotEqual(t, original, sanitized)
	})
}

func buildToolSchemaNullTypeBody(t *testing.T, hits int) []byte {
	t.Helper()
	tools := make([]any, 0, hits)
	for i := 0; i < hits; i++ {
		tools = append(tools, map[string]any{
			"type":       "function",
			"name":       "automation_update",
			"parameters": map[string]any{"type": nil, "properties": map[string]any{}},
		})
	}
	body, err := json.Marshal(map[string]any{"model": "gpt-5.6-sol", "tools": tools})
	require.NoError(t, err)
	return body
}

func TestSanitizeOpenAIResponsesToolParameterTypes_RewriteCountIndependentOfHits(t *testing.T) {
	// AllocsPerRun reads process-wide allocation counters. Isolate this guard
	// from unrelated background work in the service test binary.
	const isolatedAllocEnv = "SUB2API_TOOL_SCHEMA_ALLOC_ISOLATED"
	if os.Getenv(isolatedAllocEnv) != "1" {
		executable, err := os.Executable()
		require.NoError(t, err)
		cmd := exec.CommandContext(t.Context(), executable, "-test.run=^"+t.Name()+"$", "-test.count=1", "-test.timeout=1m")
		cmd.Env = append(os.Environ(), isolatedAllocEnv+"=1")
		output, err := cmd.CombinedOutput()
		require.NoError(t, err, "isolated allocation guard failed:\n%s", output)
		return
	}

	small := buildToolSchemaNullTypeBody(t, 4)
	large := buildToolSchemaNullTypeBody(t, 2000)

	smallAllocs := testing.AllocsPerRun(2, func() {
		_, _, _ = sanitizeOpenAIResponsesToolParameterTypes(small)
	})
	largeAllocs := testing.AllocsPerRun(2, func() {
		_, _, _ = sanitizeOpenAIResponsesToolParameterTypes(large)
	})

	require.Less(t, largeAllocs, smallAllocs+40)
	sanitized, changed, err := sanitizeOpenAIResponsesToolParameterTypes(large)
	require.NoError(t, err)
	require.True(t, changed)
	require.Equal(t, 2000, int(gjson.GetBytes(sanitized, "tools.#").Int()))
}

func TestSanitizeOpenAIResponsesToolParameterTypesNullGate(t *testing.T) {
	for _, raw := range []string{
		"",
		`{"input":"say n\u0075ll","tools":[{"parameters":{"type":"\u006eull"}}]}`,
		`{"input":"null","tools":[{"parameters":{"type":"null","default":null}}]}`,
		`{"input":[{"content":"plain text"}],"tools":[{"parameters":{"type":"object","required":[]}}]}`,
	} {
		body := []byte(raw)
		got, changed, err := sanitizeOpenAIResponsesToolParameterTypes(body)
		require.NoError(t, err)
		require.False(t, changed)
		require.Equal(t, raw, string(got))
		if len(body) > 0 {
			require.Same(t, &body[0], &got[0])
		}
	}

	const raw = `  {"input":[{"\u0074ools":[{"parameters":{"ty\u0070e":null,"requ\u0069red":null,"default":"\u006eull"}}]}]}`
	body := []byte(raw)
	got, changed, err := sanitizeOpenAIResponsesToolParameterTypes(body)
	require.NoError(t, err)
	require.True(t, changed)
	require.Equal(t, raw, string(body))
	require.Equal(t, `  {"input":[{"\u0074ools":[{"parameters":{"ty\u0070e":"object","requ\u0069red":[],"default":"\u006eull"}}]}]}`, string(got))
}

func BenchmarkOpenAIResponsesToolSchemaNullGate(b *testing.B) {
	for _, marker := range []string{"clean", "null"} {
		b.Run(marker, func(b *testing.B) {
			body := append([]byte(`{"input":[{"content":"`), bytes.Repeat([]byte("x"), 1<<20)...)
			body = append(body, marker+`"}],"tools":[{"parameters":{"type":"object"}}]}`...)
			b.ReportAllocs()
			b.SetBytes(int64(len(body)))
			for b.Loop() {
				if _, changed, err := sanitizeOpenAIResponsesToolParameterTypes(body); changed || err != nil {
					b.Fatal("unexpected change to prompt")
				}
			}
		})
	}
}
