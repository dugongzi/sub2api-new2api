//go:build unit

package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

// AntigravityGeminiModelIDs 只收集 Antigravity 账号声明的 gemini-* 映射；
// requireMixed 为 true 时还必须开启混合调度。
func TestAntigravityGeminiModelIDs(t *testing.T) {
	repo := &declaredGeminiRepo{accounts: []Account{
		{ID: 1, Platform: PlatformAntigravity, Extra: map[string]any{"mixed_scheduling": true}, Credentials: map[string]any{
			"model_mapping": map[string]any{"gemini-3.8-flash": "gemini-3.8-flash", "claude-opus-4-6": "claude-opus-4-6"},
		}},
		{ID: 2, Platform: PlatformAntigravity, Extra: map[string]any{"mixed_scheduling": false}, Credentials: map[string]any{
			"model_mapping": map[string]any{"gemini-3.1-pro": "gemini-3.1-pro"},
		}},
		{ID: 3, Platform: PlatformGemini, Credentials: map[string]any{
			"model_mapping": map[string]any{"gemini-ignored": "gemini-ignored"},
		}},
	}}
	svc := &GeminiMessagesCompatService{accountRepo: repo}
	groupID := int64(1)

	mixedOnly, err := svc.AntigravityGeminiModelIDs(context.Background(), &groupID, true)
	require.NoError(t, err)
	// 本地 GetModelMapping 会把族键展开成 thinking 变体，因此这里断言包含而非精确相等。
	require.Contains(t, mixedOnly, "gemini-3.8-flash", "只取开启混合调度的 Antigravity 账号")
	require.NotContains(t, mixedOnly, "claude-opus-4-6", "只要 gemini-*")
	require.NotContains(t, mixedOnly, "gemini-3.1-pro", "未开启混合调度的账号不参与")

	all, err := svc.AntigravityGeminiModelIDs(context.Background(), &groupID, false)
	require.NoError(t, err)
	require.Contains(t, all, "gemini-3.8-flash")
	require.Contains(t, all, "gemini-3.1-pro", "不要求混合调度时包含所有 Antigravity 账号")
	require.NotContains(t, all, "gemini-ignored", "纯 Gemini 账号的映射不参与")
	require.NotContains(t, all, "claude-opus-4-6")
}

func TestAntigravityGeminiModelIDsEmptyWhenNoAntigravityAccounts(t *testing.T) {
	repo := &declaredGeminiRepo{accounts: []Account{
		{ID: 1, Platform: PlatformGemini, Credentials: map[string]any{"model_mapping": map[string]any{"gemini-x": "gemini-x"}}},
	}}
	svc := &GeminiMessagesCompatService{accountRepo: repo}
	groupID := int64(1)

	ids, err := svc.AntigravityGeminiModelIDs(context.Background(), &groupID, false)
	require.NoError(t, err)
	require.Empty(t, ids)
}

func TestIsAntigravityGeminiModel(t *testing.T) {
	require.True(t, isAntigravityGeminiModel("gemini-3.8-flash"))
	require.True(t, isAntigravityGeminiModel("models/gemini-3.8-flash"))
	require.True(t, isAntigravityGeminiModel("gemini-3-pro-image"), "图片模型也属于 gemini 族")
	require.False(t, isAntigravityGeminiModel("claude-opus-4-6"))
	require.False(t, isAntigravityGeminiModel(""))

	// 与 rate limit 用的文本模型判定区分：图片模型不算文本模型。
	require.False(t, isAntigravityGeminiTextModel("gemini-3-pro-image"))
}
