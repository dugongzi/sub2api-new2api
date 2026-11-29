//go:build unit

package handler

import (
	"encoding/json"
	"testing"

	"github.com/DR-lin-eng/sub2api-no2api/internal/application/service"
	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/gemini"
	"github.com/stretchr/testify/require"
)

func TestMergeGeminiModelListsPrefersNativeMetadata(t *testing.T) {
	native := []gemini.Model{
		{Name: "models/gemini-3.8-flash", DisplayName: "native-flash"},
	}
	extra := []gemini.Model{
		{Name: "models/gemini-3.8-flash", DisplayName: "extra-flash"},
		{Name: "models/gemini-3.1-pro"},
	}

	merged := mergeGeminiModelLists(native, extra)
	require.Len(t, merged, 2)
	require.Equal(t, "native-flash", merged[0].DisplayName, "两边都声明时保留上游原生元数据")
	require.Equal(t, "models/gemini-3.1-pro", merged[1].Name)
}

func TestAppendUpstreamGeminiModelsPreservesEnvelope(t *testing.T) {
	body := []byte(`{"models":[{"name":"models/gemini-3.8-flash","displayName":"up"}],"nextPageToken":"tok"}`)
	extra := []gemini.Model{
		{Name: "models/gemini-3.8-flash"},
		{Name: "models/gemini-custom"},
	}

	merged, ok := appendUpstreamGeminiModels(body, extra)
	require.True(t, ok)

	var envelope map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(merged, &envelope))
	require.JSONEq(t, `"tok"`, string(envelope["nextPageToken"]), "信封里的其它字段原样保留")

	var models []map[string]any
	require.NoError(t, json.Unmarshal(envelope["models"], &models))
	require.Len(t, models, 2, "已存在的模型不重复追加")
	require.Equal(t, "models/gemini-custom", models[1]["name"])
}

func TestAppendUpstreamGeminiModelsRejectsMalformedBody(t *testing.T) {
	_, ok := appendUpstreamGeminiModels([]byte(`not-json`), []gemini.Model{{Name: "models/x"}})
	require.False(t, ok)

	body := []byte(`{"nextPageToken":"tok"}`)
	merged, ok := appendUpstreamGeminiModels(body, []gemini.Model{{Name: "models/x"}})
	require.False(t, ok, "没有 models 字段时不改写")
	require.Equal(t, body, merged)
}

func TestFilterUpstreamGeminiModelsBody(t *testing.T) {
	body := []byte(`{"models":[{"name":"models/a"},{"name":"models/b"}],"nextPageToken":"tok"}`)
	allowlist := service.GroupModelAllowlist{Enabled: true, Models: []string{"models/a"}}

	filtered, dropped, ok := filterUpstreamGeminiModelsBody(body, allowlist)
	require.True(t, ok)
	require.True(t, dropped)
	var envelope map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(filtered, &envelope))
	require.JSONEq(t, `"tok"`, string(envelope["nextPageToken"]))
	require.NotContains(t, string(filtered), "models/b")

	// 全部命中时保持原始响应体，调用方据此完整透传上游响应头。
	allAllowed := service.GroupModelAllowlist{Enabled: true, Models: []string{"models/a", "models/b"}}
	same, dropped, ok := filterUpstreamGeminiModelsBody(body, allAllowed)
	require.True(t, ok)
	require.False(t, dropped)
	require.Equal(t, body, same)

	// 解析失败时 ok=false，调用方透传原始响应。
	_, _, ok = filterUpstreamGeminiModelsBody([]byte(`not-json`), allowlist)
	require.False(t, ok)

	// 无 models 字段（如纯错误信封）不改写。
	noModels := []byte(`{"error":{"code":400}}`)
	sameBody, dropped, ok := filterUpstreamGeminiModelsBody(noModels, allowlist)
	require.True(t, ok)
	require.False(t, dropped)
	require.Equal(t, noModels, sameBody)
}
