//go:build unit

package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

func compositeTestContext(publicModel, upstreamModel string) context.Context {
	return WithCompositeRouteDecision(context.Background(), CompositeRouteDecision{
		Matched:        true,
		PublicModel:    publicModel,
		UpstreamModel:  upstreamModel,
		TargetPlatform: PlatformAnthropic,
	})
}

// TestCompositeClientModelReportsPublicName 锁定 composite 路由的响应模型回显：
// 上游被改写成别的模型时，客户端仍看到自己请求的公开模型名。
func TestCompositeClientModelReportsPublicName(t *testing.T) {
	renamed := compositeTestContext("public-model", "claude-opus-5-5")
	require.Equal(t, "public-model", compositeClientModel(renamed, ""))
	require.Equal(t, "public-model", gjson.GetBytes(
		restoreCompositeClientModel(renamed, []byte(`{"model":"claude-opus-5-5"}`)), "model").String())

	// 公开模型与上游模型一致时用 fallback，响应不动。
	same := WithCompositeRouteDecision(context.Background(), CompositeRouteDecision{
		Matched: true, PublicModel: "claude-opus-5-5", UpstreamModel: "claude-opus-5-5", TargetPlatform: PlatformAnthropic,
	})
	require.Equal(t, "claude-opus-5-5", compositeClientModel(same, "claude-opus-5-5"))
	body := []byte(`{"model":"claude-opus-5-5"}`)
	require.Equal(t, string(body), string(restoreCompositeClientModel(same, body)))

	// 非 composite 请求：fallback 且 body 原样返回。
	require.Equal(t, "claude-opus-5-5", compositeClientModel(context.Background(), "claude-opus-5-5"))
	require.Equal(t, string(body), string(restoreCompositeClientModel(context.Background(), body)))

	// 响应里没有 model 字段时原样返回。
	noModel := []byte(`{"ok":true}`)
	require.Equal(t, string(noModel), string(restoreCompositeClientModel(renamed, noModel)))
}

// TestAdaptThinkingToClaude55 锁定 thinking 模式适配：Claude 5.5 拒绝的模式
// 换成它能接受的最接近模式。
func TestAdaptThinkingToClaude55(t *testing.T) {
	t.Run("sonnet 5.5 enabled becomes adaptive without budget", func(t *testing.T) {
		out := adaptThinkingToClaude55([]byte(`{"thinking":{"type":"enabled","budget_tokens":2048}}`), "claude-sonnet-5-5")
		require.Equal(t, "adaptive", gjson.GetBytes(out, "thinking.type").String())
		require.False(t, gjson.GetBytes(out, "thinking.budget_tokens").Exists())
	})
	t.Run("sonnet 5.5 disabled becomes between_tools", func(t *testing.T) {
		out := adaptThinkingToClaude55([]byte(`{"thinking":{"type":"disabled"}}`), "claude-sonnet-5-5")
		require.Equal(t, "between_tools", gjson.GetBytes(out, "thinking.type").String())
	})
	t.Run("non 5.5 untouched", func(t *testing.T) {
		body := []byte(`{"thinking":{"type":"enabled","budget_tokens":2048}}`)
		require.Equal(t, string(body), string(adaptThinkingToClaude55(body, "claude-sonnet-4-5")))
	})
	t.Run("other modes left for validation", func(t *testing.T) {
		body := []byte(`{"thinking":{"type":"between_tools"}}`)
		require.Equal(t, string(body), string(adaptThinkingToClaude55(body, "claude-sonnet-5-5")))
	})
}

// TestRewriteCompositeRequestModelAdaptsThinking 证明 middleware 改写 composite
// 上游模型时同步适配 thinking 模式，而不是只换模型名。
func TestRewriteCompositeRequestModelAdaptsThinking(t *testing.T) {
	out := RewriteCompositeRequestModel(
		[]byte(`{"model":"public-model","thinking":{"type":"enabled","budget_tokens":1024}}`),
		"model", "claude-sonnet-5-5",
	)
	require.Equal(t, "claude-sonnet-5-5", gjson.GetBytes(out, "model").String())
	require.Equal(t, "adaptive", gjson.GetBytes(out, "thinking.type").String())
	require.False(t, gjson.GetBytes(out, "thinking.budget_tokens").Exists())

	// 非 5.5 上游只改模型名。
	plain := RewriteCompositeRequestModel(
		[]byte(`{"model":"public-model","thinking":{"type":"enabled","budget_tokens":1024}}`),
		"model", "claude-sonnet-4-5",
	)
	require.Equal(t, "claude-sonnet-4-5", gjson.GetBytes(plain, "model").String())
	require.Equal(t, int64(1024), gjson.GetBytes(plain, "thinking.budget_tokens").Int())
}

// TestDetectModelPlatformCompositeAdditions 锁定 W 新增的模型族识别。
func TestDetectModelPlatformCompositeAdditions(t *testing.T) {
	for _, model := range []string{"k3", "k3-256k", "kimi-k3"} {
		platform, ok := DetectModelPlatform(model)
		require.True(t, ok, model)
		require.Equal(t, PlatformKimi, platform, model)
	}
	for _, model := range []string{"abab5.5", "abab6.5-chat", "abab7-preview", "minimax-01"} {
		platform, ok := DetectModelPlatform(model)
		require.True(t, ok, model)
		require.Equal(t, PlatformMiniMax, platform, model)
	}
}
