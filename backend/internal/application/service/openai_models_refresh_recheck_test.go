package service

import (
	"context"
	"github.com/stretchr/testify/require"
	"testing"
	"time"
)

// L 专有测试（W 无对应文件）；随统一缓存改为直接覆盖 W
// openai_codex_models_service.go:1929-1955 refreshCachedOpenAIModels 的“进入单飞后
// 复查新鲜缓存”分支。偏差：原断言“不调用未接线的上游客户端”改为“不调用 fetch 回调”，
// 因为 W 的 refresh 通过 fetch 闭包访问上游，语义等价。
func TestCodexModelsDelayedRefreshReusesFreshCache(t *testing.T) {
	svc := &OpenAIGatewayService{}
	const key = "late-cold-caller"
	_, state := svc.openAIModelsCache.get(key, time.Now())
	require.Equal(t, openAIModelsCacheMiss, state)
	// Another caller finishes before this caller enters the singleflight group.
	manifest := &OpenAIModelsResponse{Body: []byte(`{"models":[{"slug":"gpt-5.4"}]}`)}
	svc.openAIModelsCache.set(key, manifest, time.Now())
	result := <-svc.refreshCachedOpenAIModels(key, openAIModelsRequest{useAPIKeyUpstream: true}, func(context.Context, string) (*OpenAIModelsResponse, error) {
		t.Error("late caller must not fetch upstream when the cache is already fresh")
		return nil, nil
	})
	require.NoError(t, result.Err, "late caller must not try the unwired upstream client")
	require.Same(t, manifest, result.Val)
}
