//go:build unit

package service

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

// TestApplyBedrockCCCompatResolvesModelIDBeforeSanitize 锁定 W 的行为：
// ApplyBedrockCCCompat 先用 ResolveBedrockModelID 把请求模型解析成实际发往上游的
// Bedrock 模型 ID，再做 thinking 修复。否则账号 model_mapping 把客户端模型映射到
// Opus 4.7+ 时，thinking.type 不会被改写成 adaptive。
func TestApplyBedrockCCCompatResolvesModelIDBeforeSanitize(t *testing.T) {
	groupID := int64(55)
	channels := &ChannelService{}
	channels.cache.Store(&channelCache{
		loadedAt: time.Now(),
		channelByGroupID: map[int64]*Channel{
			groupID: {Status: StatusActive, FeaturesConfig: map[string]any{featureKeyBedrockCCCompat: true}},
		},
	})
	svc := &GatewayService{channelService: channels}

	// 账号把客户端模型映射到 claude-opus-4-8（Opus 4.7+ 只接受 adaptive thinking）。
	account := &Account{
		Platform: PlatformAnthropic,
		Type:     AccountTypeBedrock,
		Credentials: map[string]any{
			"aws_region":    "eu-west-1",
			"model_mapping": map[string]any{"claude-client": "claude-opus-4-8"},
		},
	}

	body := []byte(`{"model":"claude-client","max_tokens":1024,"messages":[{"role":"user","content":"hello"}],"thinking":{"type":"enabled","budget_tokens":2048}}`)

	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest(http.MethodPost, "/v1/messages", nil)

	converted := svc.ApplyBedrockCCCompat(c, body, "claude-client", account, &groupID)

	// 映射解析命中 Opus 4.7+：enabled → adaptive，并移除 budget_tokens。
	require.Equal(t, "adaptive", gjson.GetBytes(converted, "thinking.type").String())
	require.False(t, gjson.GetBytes(converted, "thinking.budget_tokens").Exists())

	// 通道未启用 CC 兼容时原样返回，不做任何改写。
	svcDisabled := &GatewayService{channelService: &ChannelService{}}
	svcDisabled.channelService.cache.Store(&channelCache{
		loadedAt: time.Now(),
		channelByGroupID: map[int64]*Channel{
			groupID: {Status: StatusActive, FeaturesConfig: map[string]any{featureKeyBedrockCCCompat: false}},
		},
	})
	unchanged := svcDisabled.ApplyBedrockCCCompat(c, body, "claude-client", account, &groupID)
	require.Equal(t, "enabled", gjson.GetBytes(unchanged, "thinking.type").String())
}
