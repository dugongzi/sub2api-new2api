//go:build unit

package service

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func thresholdMap(platform string, value int) map[string]int {
	return map[string]int{platform: value}
}

func TestEvaluateAccountSchedulingThreshold_OpenAIPausesUntilLatestReset(t *testing.T) {
	now := time.Now().UTC()
	until5h := now.Add(30 * time.Minute)
	until7d := now.Add(72 * time.Hour)

	account := &Account{
		ID:        1,
		Platform:  PlatformOpenAI,
		Type:      AccountTypeOAuth,
		Extra: map[string]any{
			"codex_5h_used_percent": 92.0,
			"codex_5h_reset_at":     until5h.Format(time.RFC3339),
			"codex_7d_used_percent": 95.0,
			"codex_7d_reset_at":     until7d.Format(time.RFC3339),
		},
	}

	decision := EvaluateAccountSchedulingThreshold(account, thresholdMap(PlatformOpenAI, 90), now)
	require.True(t, decision.ShouldPause)
	require.Equal(t, "7d", decision.Window, "应停调到最晚重置的窗口")
	require.Equal(t, 90, decision.ThresholdPercent)
	require.Equal(t, 95.0, decision.UsedPercent)
	require.NotNil(t, decision.Until)
	require.WithinDuration(t, until7d, *decision.Until, time.Second)
}

func TestEvaluateAccountSchedulingThreshold_OpenAIBelowThresholdDoesNotPause(t *testing.T) {
	now := time.Now().UTC()
	account := &Account{
		ID:       2,
		Platform: PlatformOpenAI,
		Type:     AccountTypeOAuth,
		Extra: map[string]any{
			"codex_7d_used_percent": 50.0,
			"codex_7d_reset_at":     now.Add(24 * time.Hour).Format(time.RFC3339),
		},
	}

	decision := EvaluateAccountSchedulingThreshold(account, thresholdMap(PlatformOpenAI, 90), now)
	require.False(t, decision.ShouldPause)
	require.Nil(t, decision.Until)
}

func TestEvaluateAccountSchedulingThreshold_ThresholdHundredDisables(t *testing.T) {
	now := time.Now().UTC()
	account := &Account{
		ID:       3,
		Platform: PlatformOpenAI,
		Type:     AccountTypeOAuth,
		Extra: map[string]any{
			"codex_7d_used_percent": 100.0,
			"codex_7d_reset_at":     now.Add(24 * time.Hour).Format(time.RFC3339),
		},
	}

	decision := EvaluateAccountSchedulingThreshold(account, thresholdMap(PlatformOpenAI, 100), now)
	require.False(t, decision.ShouldPause, "100 表示该平台不启用阈值停调")
}

func TestEvaluateAccountSchedulingThreshold_AccountCredentialOverridesPlatform(t *testing.T) {
	now := time.Now().UTC()
	account := &Account{
		ID:       4,
		Platform: PlatformOpenAI,
		Type:     AccountTypeOAuth,
		Credentials: map[string]any{
			"account_scheduling_threshold": 60,
		},
		Extra: map[string]any{
			"codex_7d_used_percent": 70.0,
			"codex_7d_reset_at":     now.Add(24 * time.Hour).Format(time.RFC3339),
		},
	}

	decision := EvaluateAccountSchedulingThreshold(account, thresholdMap(PlatformOpenAI, 90), now)
	require.True(t, decision.ShouldPause)
	require.Equal(t, 60, decision.ThresholdPercent)

	// 账号级覆盖支持字符串形式（管理端表单提交）。
	account.Credentials["account_scheduling_threshold"] = "75.4"
	decision = EvaluateAccountSchedulingThreshold(account, thresholdMap(PlatformOpenAI, 90), now)
	require.Equal(t, 75, decision.ThresholdPercent)
}

func TestEvaluateAccountSchedulingThreshold_OpenAIIdentityConflictSkipsSnapshot(t *testing.T) {
	now := time.Now().UTC()
	account := &Account{
		ID:       5,
		Platform: PlatformOpenAI,
		Type:     AccountTypeOAuth,
		Credentials: map[string]any{
			"email": "current@example.test",
		},
		Extra: map[string]any{
			"email":                 "stale@example.test",
			"codex_7d_used_percent": 99.0,
			"codex_7d_reset_at":     now.Add(24 * time.Hour).Format(time.RFC3339),
		},
	}

	decision := EvaluateAccountSchedulingThreshold(account, thresholdMap(PlatformOpenAI, 80), now)
	require.False(t, decision.ShouldPause, "换绑后残留的 Codex 快照不得用于停调")
}

func TestEvaluateAccountSchedulingThreshold_AnthropicWindows(t *testing.T) {
	now := time.Now().UTC()
	sessionEnd := now.Add(2 * time.Hour)
	account := &Account{
		ID:               6,
		Platform:         PlatformAnthropic,
		Type:             AccountTypeOAuth,
		SessionWindowEnd: &sessionEnd,
		Extra: map[string]any{
			"session_window_utilization": 0.94,
		},
	}

	decision := EvaluateAccountSchedulingThreshold(account, thresholdMap(PlatformAnthropic, 90), now)
	require.True(t, decision.ShouldPause)
	require.Equal(t, "5h", decision.Window)
	require.Equal(t, 94.0, decision.UsedPercent)
	require.NotNil(t, decision.Until)
	require.WithinDuration(t, sessionEnd, *decision.Until, time.Second)

	// 7d 窗口低于阈值时不参与；7d_oi 只冷却 Fable 模型，由独立评估器处理。
	account.Extra = map[string]any{
		"session_window_utilization":      0.10,
		"passive_usage_7d_utilization":    0.40,
		"passive_usage_7d_reset":          float64(now.Add(48 * time.Hour).Unix()),
		"passive_usage_7d_oi_utilization": 0.99,
		"passive_usage_7d_oi_reset":       float64(now.Add(48 * time.Hour).Unix()),
	}
	decision = EvaluateAccountSchedulingThreshold(account, thresholdMap(PlatformAnthropic, 90), now)
	require.False(t, decision.ShouldPause)
}

func TestEvaluateAnthropicFableSchedulingThreshold_OnlyFableWindow(t *testing.T) {
	now := time.Now().UTC()
	oiReset := now.Add(48 * time.Hour)
	account := &Account{
		ID:       7,
		Platform: PlatformAnthropic,
		Type:     AccountTypeOAuth,
		Extra: map[string]any{
			"passive_usage_7d_oi_utilization": 0.96,
			"passive_usage_7d_oi_reset":       float64(oiReset.Unix()),
		},
	}

	decision := evaluateAnthropicFableSchedulingThreshold(account, thresholdMap(PlatformAnthropic, 90), now)
	require.True(t, decision.ShouldPause)
	require.Equal(t, "7d_oi", decision.Window)
	require.Equal(t, anthropicFableRateLimitKey, decision.Scope)
	require.NotNil(t, decision.Until)
	require.WithinDuration(t, oiReset, *decision.Until, time.Second)
}

func TestEvaluateAccountSchedulingThreshold_GrokReadsBillingSnapshot(t *testing.T) {
	now := time.Now().UTC()
	resetAt := now.Add(6 * time.Hour)
	account := &Account{
		ID:       8,
		Platform: PlatformGrok,
		Type:     AccountTypeOAuth,
		Extra: map[string]any{
			grokBillingExtraKey: map[string]any{
				"usage_percent": 92.5,
				"period_end":    resetAt.Format(time.RFC3339),
			},
		},
	}

	decision := EvaluateAccountSchedulingThreshold(account, thresholdMap(PlatformGrok, 90), now)
	require.True(t, decision.ShouldPause)
	require.Equal(t, "quota", decision.Window)
	require.Equal(t, "grok", decision.Scope)
	require.Equal(t, 92.5, decision.UsedPercent)
	require.NotNil(t, decision.Until)
	require.WithinDuration(t, resetAt, *decision.Until, time.Second)
}

func TestEvaluateAccountSchedulingThreshold_CNProviderWindows(t *testing.T) {
	now := time.Now().UTC()
	weeklyReset := now.Add(72 * time.Hour)
	account := &Account{
		ID:       9,
		Platform: PlatformKimi,
		Type:     AccountTypeOAuth,
		Extra: map[string]any{
			"kimi_5h_used_percent":     30.0,
			"kimi_5h_reset_at":         float64(now.Add(time.Hour).Unix()),
			"kimi_weekly_used_percent": 95.0,
			"kimi_weekly_reset_at":     float64(weeklyReset.Unix()),
		},
	}

	decision := EvaluateAccountSchedulingThreshold(account, thresholdMap(PlatformKimi, 90), now)
	require.True(t, decision.ShouldPause)
	require.Equal(t, "weekly", decision.Window)
	require.Equal(t, PlatformKimi, decision.Scope)
	require.NotNil(t, decision.Until)
	require.WithinDuration(t, weeklyReset, *decision.Until, time.Second)
}

func TestEvaluateAccountSchedulingThreshold_CommandCodeRequiresWindowBinding(t *testing.T) {
	now := time.Now().UTC()
	extra := map[string]any{
		"command_code_5h_used_percent": 95.0,
		"command_code_5h_reset_at":     float64(now.Add(time.Hour).Unix()),
	}
	account := &Account{ID: 10, Platform: PlatformCommandCode, Type: AccountTypeAPIKey, Extra: extra}

	// 含已购积分时走积分口径，窗口阈值不生效。
	extra[cnExtraKey(PlatformCommandCode, commandCodeExtraSuffixPurchasedCredits)] = 100.0
	decision := EvaluateAccountSchedulingThreshold(account, thresholdMap(PlatformCommandCode, 90), now)
	require.False(t, decision.ShouldPause)

	// 无已购积分（订阅窗口口径）时，窗口阈值生效。
	extra[cnExtraKey(PlatformCommandCode, commandCodeExtraSuffixPurchasedCredits)] = 0.0
	decision = EvaluateAccountSchedulingThreshold(account, thresholdMap(PlatformCommandCode, 90), now)
	require.True(t, decision.ShouldPause)
}

func TestEvaluateAccountSchedulingThreshold_UnsupportedPlatformNeverPauses(t *testing.T) {
	now := time.Now().UTC()
	for _, platform := range []string{PlatformGemini, PlatformDeepseek, "kiro"} {
		account := &Account{
			ID:       11,
			Platform: platform,
			Type:     AccountTypeOAuth,
			Credentials: map[string]any{
				"account_scheduling_threshold": 1,
			},
			Extra: map[string]any{
				"session_window_utilization": 1.0,
			},
		}
		decision := EvaluateAccountSchedulingThreshold(account, map[string]int{platform: 1}, now)
		require.False(t, decision.ShouldPause, "platform %s should be excluded", platform)
	}
}

func TestEvaluateAccountSchedulingThreshold_MissingPlatformThresholdDoesNotPause(t *testing.T) {
	now := time.Now().UTC()
	account := &Account{
		ID:       12,
		Platform: PlatformOpenAI,
		Type:     AccountTypeOAuth,
		Extra: map[string]any{
			"codex_7d_used_percent": 99.0,
			"codex_7d_reset_at":     now.Add(24 * time.Hour).Format(time.RFC3339),
		},
	}

	decision := EvaluateAccountSchedulingThreshold(account, map[string]int{PlatformAnthropic: 50}, now)
	require.False(t, decision.ShouldPause)
}

func TestEvaluateAccountSchedulingThreshold_ExpiredWindowDoesNotPause(t *testing.T) {
	now := time.Now().UTC()
	account := &Account{
		ID:       13,
		Platform: PlatformOpenAI,
		Type:     AccountTypeOAuth,
		Extra: map[string]any{
			"codex_7d_used_percent": 99.0,
			"codex_7d_reset_at":     now.Add(-time.Hour).Format(time.RFC3339),
		},
	}

	decision := EvaluateAccountSchedulingThreshold(account, thresholdMap(PlatformOpenAI, 80), now)
	require.False(t, decision.ShouldPause, "窗口已重置时快照不再代表当前用量")
}

func TestIsAccountSchedulingThresholdReason(t *testing.T) {
	reason := BuildDetailedAccountSchedulingThresholdReason(AccountSchedulingThresholdReasonInput{
		Platform:         PlatformOpenAI,
		Window:           "7d",
		ThresholdPercent: 80,
		UsedPercent:      91.5,
		Until:            time.Now().UTC().Add(time.Hour),
	})
	require.True(t, IsAccountSchedulingThresholdReason(reason))

	other := BuildTempUnschedReasonPayload("error_code_rule", "boom")
	require.False(t, IsAccountSchedulingThresholdReason(other))
	require.False(t, IsAccountSchedulingThresholdReason(""))

	state := tempUnschedStateFromStoredReason(reason, 0)
	require.NotNil(t, state)
	require.NotEmpty(t, state.ErrorMessage)
	require.Contains(t, state.ErrorMessage, "91.5% used >= 80%")
}

func TestGrokRollingThresholdAtConfiguredPercentage(t *testing.T) {
	now := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	account := &Account{Platform: PlatformGrok, Extra: map[string]any{
		grokQuotaSnapshotExtraKey: map[string]any{
			"updated_at": now.Format(time.RFC3339),
			"requests": map[string]any{"limit": 100, "remaining": 80, "reset_unix": now.Add(time.Hour).Unix()},
		},
	}}
	decision := EvaluateAccountSchedulingThreshold(account, thresholdMap(PlatformGrok, 20), now)
	require.True(t, decision.ShouldPause)
	require.Equal(t, 20.0, decision.UsedPercent)
	require.False(t, EvaluateAccountSchedulingThreshold(account, thresholdMap(PlatformGrok, 21), now).ShouldPause)
}
