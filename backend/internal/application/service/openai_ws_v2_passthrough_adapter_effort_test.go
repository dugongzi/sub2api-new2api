//go:build unit

package service

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestWSPassthroughUsageMeta_InitFromFirstFrame_MappedModelCandidate(t *testing.T) {
	body := []byte(`{"type":"response.create","model":"sol","reasoning":{"effort":"max"}}`)

	meta := newOpenAIWSPassthroughUsageMeta("sol", body)
	meta.initFromFirstFrame(body, "gpt-5.6-sol")

	got := meta.reasoningEffort.Load()
	require.NotNil(t, got, "reasoning effort should be set")
	require.Equal(t, "max", *got, "mapped model gpt-5.6-sol should preserve max")
}

func TestWSPassthroughUsageMeta_InitFromFirstFrame_NonGPT56FallsBackToXHigh(t *testing.T) {
	body := []byte(`{"type":"response.create","model":"gpt-5.4","reasoning":{"effort":"max"}}`)

	meta := newOpenAIWSPassthroughUsageMeta("gpt-5.4", body)
	meta.initFromFirstFrame(body, "gpt-5.4")

	got := meta.reasoningEffort.Load()
	require.NotNil(t, got)
	require.Equal(t, "xhigh", *got, "non-5.6 model should normalize max to xhigh")
}

func TestWSPassthroughUsageMeta_UpdateFromResponseCreate_MappedModelCandidate(t *testing.T) {
	body := []byte(`{"type":"response.create","model":"sol","reasoning":{"effort":"max"}}`)

	meta := newOpenAIWSPassthroughUsageMeta("sol", body)
	meta.updateFromResponseCreate(body, "gpt-5.6-sol", "sol")

	got := meta.reasoningEffort.Load()
	require.NotNil(t, got)
	require.Equal(t, "max", *got, "mapped model should preserve max on multi-turn update")
}

// requested 必须来自客户端原始帧，且每轮覆盖：v2 passthrough 若漏采就会
// 退化成只有上游实际值，用户端看不到自己声明的强度。
func TestWSPassthroughUsageMeta_CaptureRequestedReasoningEffortOverridesPerTurn(t *testing.T) {
	first := []byte(`{"type":"response.create","model":"sol","reasoning":{"effort":"max"}}`)
	meta := newOpenAIWSPassthroughUsageMeta("sol", first)
	meta.captureRequestedReasoningEffort(first, "gpt-5.6-sol")

	got := meta.requestedReasoningEffort.Load()
	require.NotNil(t, got, "首帧应采集到 requested")
	require.Equal(t, "max", *got)

	second := []byte(`{"type":"response.create","model":"sol","reasoning":{"effort":"low"}}`)
	meta.captureRequestedReasoningEffort(second, "gpt-5.6-sol")

	got = meta.requestedReasoningEffort.Load()
	require.NotNil(t, got)
	require.Equal(t, "low", *got, "次轮必须覆盖为客户端本轮声明，而不是继承首轮")
}

func TestWSPassthroughUsageMeta_CaptureRequestedReasoningEffortIgnoresRewrite(t *testing.T) {
	// 模拟上游实际值已被组策略压到 medium，但 requested 仍要保留原始 max。
	requestedRaw := []byte(`{"type":"response.create","model":"gpt-5.4","reasoning":{"effort":"max"}}`)
	rewritten := []byte(`{"type":"response.create","model":"gpt-5.4","reasoning":{"effort":"medium"}}`)

	meta := newOpenAIWSPassthroughUsageMeta("gpt-5.4", requestedRaw)
	meta.initFromFirstFrame(rewritten, "gpt-5.4")
	meta.captureRequestedReasoningEffort(requestedRaw, "gpt-5.4")

	upstream := meta.reasoningEffort.Load()
	requested := meta.requestedReasoningEffort.Load()
	require.NotNil(t, upstream)
	require.NotNil(t, requested)
	require.Equal(t, "medium", *upstream, "上游实际值应为改写后的结果")
	require.Equal(t, "max", *requested, "requested 必须保持客户端声明的原值")
}
