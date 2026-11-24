package service

import (
	"encoding/json"
	"strconv"
	"strings"
	"time"

	"github.com/DR-lin-eng/sub2api-no2api/internal/platform/config"
)

// 调度相关的时间解析与余额冷却时长。
//
// 这些函数供额度探测与限流冷却共用：上游重置时间可能出现在 Extra 快照字符串、
// 时间戳数字或 time.Time 中，统一解析为 *time.Time 后再比较。

// parseSchedulingResetAt 把 Extra 快照中的重置时间解析为 *time.Time；无法识别返回 nil。
func parseSchedulingResetAt(raw any) *time.Time {
	switch v := raw.(type) {
	case nil:
		return nil
	case time.Time:
		ts := v
		return &ts
	case *time.Time:
		return cloneTimePtr(v)
	case string:
		trimmed := strings.TrimSpace(v)
		if trimmed == "" {
			return nil
		}
		ts, err := parseSchedulingTime(trimmed)
		if err != nil {
			return nil
		}
		return &ts
	case json.Number:
		if value, err := v.Int64(); err == nil && value > 0 {
			ts := time.Unix(value, 0)
			return &ts
		}
		if value, err := v.Float64(); err == nil && value > 0 {
			ts := time.Unix(int64(value), 0)
			return &ts
		}
	case float64:
		if v > 0 {
			ts := time.Unix(int64(v), 0)
			return &ts
		}
	case float32:
		if v > 0 {
			ts := time.Unix(int64(v), 0)
			return &ts
		}
	case int:
		if v > 0 {
			ts := time.Unix(int64(v), 0)
			return &ts
		}
	case int64:
		if v > 0 {
			ts := time.Unix(v, 0)
			return &ts
		}
	}
	return nil
}

// parseSchedulingTime 解析常见的 ISO8601 形式。
func parseSchedulingTime(raw string) (time.Time, error) {
	formats := []string{
		time.RFC3339,
		time.RFC3339Nano,
		"2006-01-02T15:04:05Z",
		"2006-01-02T15:04:05.000Z",
	}
	for _, format := range formats {
		if ts, err := time.Parse(format, raw); err == nil {
			return ts, nil
		}
	}
	return time.Time{}, strconv.ErrSyntax
}

// cloneTimePtr 复制时间指针，避免共享可变值。
func cloneTimePtr(src *time.Time) *time.Time {
	if src == nil {
		return nil
	}
	value := *src
	return &value
}

// cnBalanceCheckCooldown 返回余额类冷却时长（= 2× 余额检测周期，默认周期 10 分钟）。
func cnBalanceCheckCooldown(cfg *config.Config) time.Duration {
	minutes := 10
	if cfg != nil {
		if cfgMin := cfg.Gateway.CNProviders.BalanceCheckIntervalMinutes; cfgMin > 0 {
			minutes = cfgMin
		}
	}
	cooldown := time.Duration(minutes) * time.Minute * 2
	if cooldown < time.Minute {
		cooldown = 10 * time.Minute
	}
	return cooldown
}

// cnBalanceCooldownDuration 返回当前服务配置下的余额类冷却时长。
func (s *RateLimitService) cnBalanceCooldownDuration() time.Duration {
	if s == nil {
		return cnBalanceCheckCooldown(nil)
	}
	return cnBalanceCheckCooldown(s.cfg)
}

// cnQuotaHasMonthlyWindow 报告供应商的额度快照是否含月度窗口（OpenCode Go、
// Command Code 与 Kimi 新套餐）。
func cnQuotaHasMonthlyWindow(provider string) bool {
	switch provider {
	case PlatformOpenCodeGo, PlatformCommandCode, PlatformKimi:
		return true
	default:
		return false
	}
}
