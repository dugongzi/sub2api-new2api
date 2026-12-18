package service

import (
	"context"
	"log/slog"
	"net/http"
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

// cnFrequencyLimitQuotaGuardPercent 是「频率型 429」降级前必须通过的额度护栏：
// 快照里任一窗口用量达到该百分比，就不再按频控处理，仍冷却到窗口重置点。
// 快照最多滞后一个额度探测周期（默认 10 分钟），因此真实耗尽在极端情况下可能
// 被短暂降级成秒级冷却；5 秒后重试仍会拿到 429，下一轮探测刷新快照后自动纠正。
const cnFrequencyLimitQuotaGuardPercent = 90

// cnFrequencyLimitMarkers 是「请求频率/速率限制」类 429 的文案特征（小写比较）。
// 智谱实测文案：「您的账户已达到速率限制，请您控制请求频率」。
// 智谱平台过载（错误码 1305）的实测文案「该模型当前访问量过大，请您稍后再试」
// 与账号额度无关，同样按秒级冷却处理。
// Kimi（Moonshot）引擎过载的 429 文案「The engine is currently overloaded,
// please try again later」（type engine_overloaded_error）同理（#8371）。
var cnFrequencyLimitMarkers = []string{
	"速率限制",
	"请求频率",
	"访问频率",
	"请求过于频繁",
	"请求太频繁",
	"too many requests",
	"rate limit exceeded",
	"rate_limit_exceeded",
	"ratelimit exceeded",
	"访问量过大",
	"overloaded",
}

// cnQuotaExhaustionMarkers 是额度耗尽类文案；命中任一即认为 429 与额度有关，
// 绝不降级为短冷却（宁可多停调，也不要把真耗尽当成限频反复重试）。
var cnQuotaExhaustionMarkers = []string{
	"额度",
	"已用尽",
	"用完",
	"quota",
	"usage limit",
	"insufficient",
	"balance",
}

// cnProviderQuotaSnapshotNearExhausted 判断 Coding Plan 账号的滚动窗口用量快照
// 是否已接近耗尽（任一窗口 >= percent）。快照完全缺失（额度探测还没跑过或
// 解析失败）时返回 true：此时无法证明 429 与额度无关，保守沿用窗口冷却。
func cnProviderQuotaSnapshotNearExhausted(account *Account, percent float64) bool {
	if account == nil || len(account.Extra) == 0 {
		return true
	}
	provider := account.Platform
	suffixes := []string{cnExtraSuffix5hUsed, cnExtraSuffixWeeklyUsed}
	if cnQuotaHasMonthlyWindow(provider) {
		suffixes = append(suffixes, cnExtraSuffixMonthlyUsed)
	}
	seen := false
	for _, suffix := range suffixes {
		raw, ok := account.Extra[cnExtraKey(provider, suffix)]
		if !ok {
			continue
		}
		seen = true
		if parseExtraFloat64(raw) >= percent {
			return true
		}
	}
	return !seen
}

// cnProviderResponseIndicatesFrequencyLimit 通过响应体文案识别「请求频率/速率
// 限制」类 429 —— 它与滚动窗口的额度消耗无关，重试即可能成功，不该按额度
// 耗尽冷却到窗口结束。命中频控文案且不含任何额度类文案才算频控。
func cnProviderResponseIndicatesFrequencyLimit(body []byte) bool {
	if len(body) == 0 {
		return false
	}
	s := strings.ToLower(string(body))
	matched := false
	for _, marker := range cnFrequencyLimitMarkers {
		if strings.Contains(s, marker) {
			matched = true
			break
		}
	}
	if !matched {
		return false
	}
	for _, marker := range cnQuotaExhaustionMarkers {
		if strings.Contains(s, marker) {
			return false
		}
	}
	return true
}

// cooldownCNProviderToQuotaSnapshotReset 把账号冷却到配额快照中最早的未来窗口
// 重置点（SetRateLimited，窗口过期后调度自动恢复），供 429（OpenCodeGo /
// Coding Plan）与配额耗尽 403 共用。仅在冷却成功持久化后返回非 nil；
// 无快照或写库失败时返回 nil，由调用方落入各自的兜底逻辑（避免写库失败
// 时账号完全失去持久冷却）。
func (s *RateLimitService) cooldownCNProviderToQuotaSnapshotReset(ctx context.Context, account *Account, reason, logEvent string) *time.Time {
	until := cnProviderQuotaSnapshotReset(account, time.Now())
	if until == nil {
		return nil
	}
	s.notifyAccountSchedulingBlocked(account, *until, reason)
	if err := s.accountRepo.SetRateLimited(ctx, account.ID, *until); err != nil {
		slog.Warn("rate_limit_set_failed", "account_id", account.ID, "error", err)
		return nil
	}
	slog.Info(logEvent,
		"account_id", account.ID,
		"platform", account.Platform,
		"reset_at", until.UTC(),
	)
	return until
}

// setCNProviderTempUnschedulable 写临时停调（含调度层通知与日志），供 CN 403
// 各分支（并发限制、配额耗尽兜底）共用。告警 key 由 notifyReason 派生，保持
// 各分支既有日志 key 稳定（<prefix>_set_temp_unschedulable_failed）。
//
//nolint:unused // 保留上游 CN 临时停调写入入口，不改变本地 403/429 冷却策略。
func (s *RateLimitService) setCNProviderTempUnschedulable(ctx context.Context, account *Account, until time.Time, notifyReason, storeReason, logEvent string) {
	s.notifyAccountSchedulingBlocked(account, until, notifyReason)
	if err := s.accountRepo.SetTempUnschedulable(ctx, account.ID, until, storeReason); err != nil {
		slog.Warn(notifyReason+"_set_temp_unschedulable_failed", "account_id", account.ID, "error", err)
		return
	}
	slog.Info(logEvent,
		"account_id", account.ID,
		"platform", account.Platform,
		"until", until.UTC(),
	)
}

// applyCNProviderReactive429 处理国产供应商的 429 响应。
// 返回 true 表示已处理（调用方应 return），false 表示未命中、继续走默认 429 逻辑。
func (s *RateLimitService) applyCNProviderReactive429(
	ctx context.Context,
	account *Account,
	headers http.Header,
	responseBody []byte,
) bool {
	if account.IsOpenCodeGo() {
		if s.cooldownCNProviderToQuotaSnapshotReset(ctx, account, "429", "opencode_go_rate_limited") != nil {
			return true
		}
		if resetAt := parseOpenAIRateLimitResetTime(responseBody); resetAt != nil {
			resetTime := time.Unix(*resetAt, 0)
			s.notifyAccountSchedulingBlocked(account, resetTime, "429")
			if err := s.accountRepo.SetRateLimited(ctx, account.ID, resetTime); err != nil {
				slog.Warn("rate_limit_set_failed", "account_id", account.ID, "error", err)
				return true
			}
			slog.Info("opencode_go_rate_limited",
				"account_id", account.ID,
				"platform", account.Platform,
				"reset_at", resetTime,
			)
			return true
		}
		return false
	}
	if !account.IsCNProvider() {
		return false
	}
	// 1) 余额不足文案：可恢复临时停调（含智谱 payg 这类无余额端点的场景）。
	if cnProviderResponseIndicatesInsufficientBalance(responseBody) {
		s.handleCNProviderInsufficientBalance(ctx, account, extractUpstreamErrorMessage(responseBody))
		return true
	}
	// 2) 智谱 Coding Plan 额度耗尽（1308/1310）文案自带重置时刻：直接冷却到该时刻，
	// 解析失败或写库失败时回退到下面的快照冷却。
	if s.cooldownZhipuQuotaToStatedReset(ctx, account, responseBody) {
		return true
	}
	// 3) 频率型 429（"速率限制"/"请求频率"）：与滚动窗口额度无关，交给默认 429
	// 兜底使用秒级冷却（管理端可配，默认 5s）。否则一次并发突发会把账号冷却到
	// 5h 窗口结束（实测 1.5~4.8 小时），把「限频」误伤成「额度耗尽」。
	// 护栏：快照显示窗口用量已接近耗尽时不降级，仍按窗口冷却（见
	// cnProviderQuotaSnapshotNearExhausted）。
	if account.IsCodingPlan() &&
		cnProviderResponseIndicatesFrequencyLimit(responseBody) &&
		!cnProviderQuotaSnapshotNearExhausted(account, cnFrequencyLimitQuotaGuardPercent) {
		slog.Info("cn_coding_plan_frequency_429",
			"account_id", account.ID,
			"platform", account.Platform,
			"handling", "short_429_cooldown",
		)
		return false
	}
	// 4) Coding Plan 窗口耗尽：冷却到快照中最早的窗口重置点（见
	// cnProviderQuotaSnapshotReset：429 多由 5h 窗口触发，取较早点避免过度停调）。
	if account.IsCodingPlan() &&
		s.cooldownCNProviderToQuotaSnapshotReset(ctx, account, "429", "cn_coding_plan_rate_limited") != nil {
		return true
	}
	return false
}
