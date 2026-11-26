package service

import (
	"net/http"
	"testing"

	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/claude"
	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

func TestNormalizeGLM53AnthropicThinking(t *testing.T) {
	tests := []struct {
		name        string
		model       string
		body        string
		wantChanged bool
		wantEffort  string
	}{
		{name: "high maps to high", model: "glm-5.3", body: `{"model":"glm-5.3","output_config":{"effort":"high"}}`, wantChanged: true, wantEffort: "high"},
		{name: "medium maps to high", model: "glm-5.3", body: `{"model":"glm-5.3","output_config":{"effort":"medium"}}`, wantChanged: true, wantEffort: "high"},
		{name: "none maps to low", model: "glm-5.3", body: `{"model":"glm-5.3","output_config":{"effort":"none"}}`, wantChanged: true, wantEffort: "low"},
		{name: "thinking disabled maps to low", model: "glm-5.3", body: `{"model":"glm-5.3","thinking":{"type":"disabled"}}`, wantChanged: true, wantEffort: "low"},
		{name: "thinking enabled maps to high", model: "glm-5.3", body: `{"model":"glm-5.3","thinking":{"type":"enabled"}}`, wantChanged: true, wantEffort: "high"},
		{name: "max maps to max", model: "glm-5.3", body: `{"model":"glm-5.3","output_config":{"effort":"max"}}`, wantChanged: true, wantEffort: "max"},
		{name: "no preference unchanged", model: "glm-5.3", body: `{"model":"glm-5.3"}`},
		{name: "other model unchanged", model: "glm-4.6", body: `{"model":"glm-4.6","output_config":{"effort":"high"}}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body := []byte(tt.body)
			got, changed := NormalizeGLM53AnthropicThinking(body, tt.model)
			require.Equal(t, tt.wantChanged, changed)
			if !tt.wantChanged {
				require.Equal(t, tt.body, string(got))
				return
			}
			require.Equal(t, "enabled", gjson.GetBytes(got, "thinking.type").String())
			require.Equal(t, tt.wantEffort, gjson.GetBytes(got, "output_config.effort").String())
		})
	}
}

func TestFilterSonnet55ToolsetBetaHeader(t *testing.T) {
	const beta = claude.BetaFineGrainedToolStreaming
	computerTool := `{"tools":[{"type":"computer_toolset_20260801"}]}`

	headersWith := func() http.Header {
		h := http.Header{}
		setHeaderRaw(h, "anthropic-beta", beta+",context-1m-2025-08-07")
		return h
	}
	headersWithout := func() http.Header {
		h := http.Header{}
		setHeaderRaw(h, "anthropic-beta", "context-1m-2025-08-07")
		return h
	}

	t.Run("sonnet 5.5 with computer toolset drops token", func(t *testing.T) {
		h := headersWith()
		filterSonnet55ToolsetBetaHeader(h, []byte(computerTool), "claude-sonnet-5-5")
		got := getHeaderRaw(h, "anthropic-beta")
		require.NotContains(t, got, beta)
		require.Contains(t, got, "context-1m-2025-08-07")
	})

	t.Run("haiku 5.5 with browser toolset drops token", func(t *testing.T) {
		h := headersWith()
		filterSonnet55ToolsetBetaHeader(h, []byte(`{"tools":[{"type":"browser_toolset_20260801"}]}`), "claude-haiku-5-5")
		require.NotContains(t, getHeaderRaw(h, "anthropic-beta"), beta)
	})

	t.Run("vertex dated model id is normalized", func(t *testing.T) {
		h := headersWith()
		filterSonnet55ToolsetBetaHeader(h, []byte(computerTool), "claude-sonnet-5-5@20260801")
		require.NotContains(t, getHeaderRaw(h, "anthropic-beta"), beta)
	})

	t.Run("without target toolset header kept", func(t *testing.T) {
		h := headersWith()
		filterSonnet55ToolsetBetaHeader(h, []byte(`{"tools":[{"type":"custom"}]}`), "claude-sonnet-5-5")
		require.Contains(t, getHeaderRaw(h, "anthropic-beta"), beta)
	})

	t.Run("non 5.5 model header kept", func(t *testing.T) {
		h := headersWith()
		filterSonnet55ToolsetBetaHeader(h, []byte(computerTool), "claude-sonnet-5")
		require.Contains(t, getHeaderRaw(h, "anthropic-beta"), beta)
	})

	t.Run("token absent header untouched", func(t *testing.T) {
		h := headersWithout()
		filterSonnet55ToolsetBetaHeader(h, []byte(computerTool), "claude-sonnet-5-5")
		require.Equal(t, "context-1m-2025-08-07", getHeaderRaw(h, "anthropic-beta"))
	})
}
