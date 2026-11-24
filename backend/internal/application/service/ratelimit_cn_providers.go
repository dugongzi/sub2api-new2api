package service

import (
	"context"
	"log/slog"
	"strings"
	"time"
)

// 国产供应商与多模型聚合平台（Command Code / Cline / OpenCode）的余额与配额快照
// 响应式处理基础件。响应式 402/429 与额度探测共用同一套 Extra 快照与冷却语义。
//
// 本文件只补 Command Code / Cline 响应式处理所依赖的公共部分；Kimi / 智谱 / MiniMax
// 的 403 识别与冷却分别见 ratelimit_kimi.go 与 ratelimit_coding_plan.go。

// cnBalanceLowReasonPrefix 是余额不足临时停调的原因前缀。
const cnBalanceLowReasonPrefix = "cn_balance_low"

// cnBalanceLowReason 构造余额不足临时停调的原因文案。
func cnBalanceLowReason(upstreamMsg string) string {
	if upstreamMsg = strings.TrimSpace(upstreamMsg); upstreamMsg != "" {
		return cnBalanceLowReasonPrefix + ": " + upstreamMsg
	}
	return cnBalanceLowReasonPrefix + ": 余额不足，账号临时停调"
}

// cnProviderResponseIndicatesInsufficientBalance 通过响应体文案识别余额不足
// （智谱 payg 无独立余额端点，仅能靠响应文案识别）。
func cnProviderResponseIndicatesInsufficientBalance(body []byte) bool {
	if len(body) == 0 {
		return false
	}
	s := strings.ToLower(string(body))
	return strings.Contains(s, "余额不足") ||
		strings.Contains(s, "insufficient balance") ||
		strings.Contains(s, "insufficient_credit") ||
		strings.Contains(s, "balance is not enough") ||
		strings.Contains(s, "no enough balance")
}

// handleCNProviderInsufficientBalance 把余额不足标记为可恢复的临时停调：
// 写入 balance_low 快照 + SetTempUnschedulable 一个余额检测周期，
// 由周期任务在余额恢复后清除。返回前已通知调度阻塞。
func (s *RateLimitService) handleCNProviderInsufficientBalance(
	ctx context.Context,
	account *Account,
	upstreamMsg string,
) {
	msg := cnBalanceLowReason(upstreamMsg)

	if err := s.accountRepo.UpdateExtra(ctx, account.ID, map[string]any{
		cnExtraKey(account.Platform, cnBalanceExtraSuffixLow): true,
	}); err != nil {
		slog.Warn("cn_balance_low_mark_failed", "account_id", account.ID, "error", err)
	}

	until := time.Now().Add(s.cnBalanceCooldownDuration())
	s.notifyAccountSchedulingBlocked(account, until, "cn_insufficient_balance")
	if err := s.accountRepo.SetTempUnschedulable(ctx, account.ID, until, msg); err != nil {
		slog.Warn("cn_balance_set_temp_unschedulable_failed", "account_id", account.ID, "error", err)
		return
	}
	slog.Info("cn_provider_insufficient_balance",
		"account_id", account.ID,
		"platform", account.Platform,
		"until", until.UTC(),
	)
}

// cnProviderQuotaSnapshotReset 读取账号快照中最早一个仍在未来的窗口重置时间
// （5h / weekly，含月度窗口的供应商再加 monthly）。429 多数由 5h 滚动窗口触发，
// 取较早的重置点可避免把账号冷却到 weekly 重置（可达数天）的过度停调；
// 如果确是 weekly 窗口耗尽，周期额度探测刷新快照后会再次停调到正确的时间点。
// 无快照或均已过期返回 nil。
func cnProviderQuotaSnapshotReset(account *Account, now time.Time) *time.Time {
	if account == nil || len(account.Extra) == 0 {
		return nil
	}
	switch {
	case account.IsOpenCodeGo():
	case account.IsCommandCode():
		// 有充值积分时上游跳过窗口检查，429 与窗口无关。
		if !commandCodeWindowsBinding(account.Extra) {
			return nil
		}
	case account.IsCNProvider() && account.IsCodingPlan():
	default:
		return nil
	}
	provider := account.Platform
	suffixes := []string{cnExtraSuffix5hReset, cnExtraSuffixWeeklyReset}
	if cnQuotaHasMonthlyWindow(provider) {
		suffixes = append(suffixes, cnExtraSuffixMonthlyReset)
	}
	var earliest *time.Time
	for _, suffix := range suffixes {
		t := parseSchedulingResetAt(account.Extra[cnExtraKey(provider, suffix)])
		if t == nil || !t.After(now) {
			continue
		}
		if earliest == nil || t.Before(*earliest) {
			earliest = t
		}
	}
	return earliest
}
