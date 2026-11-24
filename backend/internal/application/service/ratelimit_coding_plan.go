package service

import (
	"context"
	"strings"

	"github.com/tidwall/gjson"
)

func isCodingPlanQuotaExhausted403(account *Account, body []byte, message string) bool {
	if account == nil || !account.IsCNProvider() || !account.IsCodingPlan() {
		return false
	}
	message = strings.ToLower(message)
	return strings.EqualFold(strings.TrimSpace(gjson.GetBytes(body, "error.type").String()), "access_terminated_error") ||
		strings.Contains(message, "usage limit") || strings.Contains(message, "quota will reset")
}

// cooldownCodingPlanQuotaSnapshot 复用已加载的额度快照，冷却到最早的未来窗口重置点。
// 429 多由 5h 滚动窗口触发，取较早的重置点可避免把账号冷却到 weekly（可达数天）
// 的过度停调；若确实是 weekly 窗口耗尽，周期额度探测刷新快照后会再次停调到正确时间点。
func (s *RateLimitService) cooldownCodingPlanQuotaSnapshot(ctx context.Context, account *Account) bool {
	return s.cooldownCNProviderToQuotaSnapshotReset(ctx, account, "cn_quota_exhausted", "coding_plan_quota_cooldown") != nil
}
