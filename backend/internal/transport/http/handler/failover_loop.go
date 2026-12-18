package handler

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/DR-lin-eng/sub2api-no2api/internal/application/service"
	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/logger"
	"go.uber.org/zap"
)

// TempUnscheduler 用于 HandleFailoverError 中同账号重试耗尽后的临时封禁。
// GatewayService 隐式实现此接口。
type TempUnscheduler interface {
	TempUnscheduleRetryableError(ctx context.Context, accountID int64, failoverErr *service.UpstreamFailoverError)
}

// FailoverAction 表示 failover 错误处理后的下一步动作
type FailoverAction int

const (
	// FailoverContinue 继续循环（同账号重试或切换账号，调用方统一 continue）
	FailoverContinue FailoverAction = iota
	// FailoverExhausted 切换次数耗尽（调用方应返回错误响应）
	FailoverExhausted
	// FailoverCanceled context 已取消（调用方应直接 return）
	FailoverCanceled
)

const (
	// maxSameAccountRetries 同账号重试次数默认上限（针对 RetryableOnSameAccount 错误）。
	// 生产调用方通常传入账号级配置 account.GetPoolModeRetryCount()，该常量仅作兜底/测试默认值。
	maxSameAccountRetries = 3
	// sameAccountRetryDelay 同账号重试间隔
	sameAccountRetryDelay = 500 * time.Millisecond
	// maxRequestScopedRetryDelay caps exponential backoff for request-scoped
	// transient failures so high retry budgets cannot create minute-long waits.
	maxRequestScopedRetryDelay = 8 * time.Second
	// singleAccountBackoffDelay 单账号分组 503 退避重试固定延时。
	// Service 层在 SingleAccountRetry 模式下已做充分原地重试（最多 3 次、总等待 30s），
	// Handler 层只需短暂间隔后重新进入 Service 层即可。
	singleAccountBackoffDelay = 2 * time.Second
	// 利润终检不会产生上游请求，也不会推进账号切换计数，因此需要独立预算。
	maxProfitVetoAttempts = 10
)

const profitVetoExhaustedMessage = "No available accounts: all candidates rejected by group profit control"

func sameAccountRetryDelayFor(failoverErr *service.UpstreamFailoverError, retryCount int) time.Duration {
	if failoverErr == nil || failoverErr.Scope != service.GatewayFailureScopeRequest {
		return sameAccountRetryDelay
	}

	delay := sameAccountRetryDelay
	for i := 1; i < retryCount; i++ {
		if delay >= maxRequestScopedRetryDelay/2 {
			delay = maxRequestScopedRetryDelay
			break
		}
		delay *= 2
	}
	// The hint is a floor on the existing backoff, within the same wait cap.
	// Callers retain their attempt budgets and context-cancelable sleep.
	return min(max(delay, failoverErr.SameAccountRetryDelay), maxRequestScopedRetryDelay)
}

// FailoverState 跨循环迭代共享的 failover 状态
type FailoverState struct {
	boundAccountID int64
	sameAccountRetryBudget
	SwitchCount            int
	MaxSwitches            int
	FailedAccountIDs       map[int64]struct{}
	LastFailoverErr        *service.UpstreamFailoverError
	ForceCacheBilling      bool
	hasBoundSession        bool
	profitVetoedAccountIDs map[int64]struct{}
	profitVetoCount        int
}

// RecordProfitVeto excludes an account without consuming an upstream switch.
func (s *FailoverState) RecordProfitVeto(accountID int64) FailoverAction {
	s.ExcludeAccount(accountID)
	if s.profitVetoedAccountIDs == nil {
		s.profitVetoedAccountIDs = make(map[int64]struct{}, 1)
	}
	s.profitVetoedAccountIDs[accountID] = struct{}{}
	s.profitVetoCount++
	if s.profitVetoCount >= maxProfitVetoAttempts {
		return FailoverExhausted
	}
	return FailoverContinue
}

func (s *FailoverState) ProfitVetoCount() int { return s.profitVetoCount }

func (s *FailoverState) allExclusionsAreProfitVetoed() bool {
	if len(s.profitVetoedAccountIDs) == 0 || len(s.FailedAccountIDs) == 0 {
		return false
	}
	for accountID := range s.FailedAccountIDs {
		if _, ok := s.profitVetoedAccountIDs[accountID]; !ok {
			return false
		}
	}
	return true
}

// NewFailoverState 创建 failover 状态
func NewFailoverState(maxSwitches int, hasBoundSession bool) *FailoverState {
	return &FailoverState{
		MaxSwitches:     maxSwitches,
		hasBoundSession: hasBoundSession,
	}
}

func addFailedAccountID(failedAccountIDs *map[int64]struct{}, accountID int64) {
	if *failedAccountIDs == nil {
		*failedAccountIDs = make(map[int64]struct{}, 1)
	}
	(*failedAccountIDs)[accountID] = struct{}{}
}

func recordOpenAIProfitVeto(failedAccountIDs *map[int64]struct{}, accountID int64, vetoCount *int) bool {
	addFailedAccountID(failedAccountIDs, accountID)
	*vetoCount++
	return *vetoCount < maxProfitVetoAttempts
}

func tryIncrementSameAccountRetry(counts *map[int64]int, accountID int64, limit int) (int, bool) {
	if limit <= 0 || (*counts)[accountID] >= limit {
		return (*counts)[accountID], false
	}
	if *counts == nil {
		*counts = make(map[int64]int, 1)
	}
	(*counts)[accountID]++
	return (*counts)[accountID], true
}

// Counts are per account. The earliest observed deadline bounds replays for the request.
type sameAccountRetryBudget struct {
	SameAccountRetryCount map[int64]int
	deadline              time.Time
}

func (b *sameAccountRetryBudget) wait(ctx context.Context, accountID int64, limit int, failure *service.UpstreamFailoverError, log *zap.Logger, event string) FailoverAction {
	if !failure.RetryableOnSameAccount {
		return FailoverExhausted
	}
	if end := failure.SameAccountRetryDeadline; !end.IsZero() && (b.deadline.IsZero() || end.Before(b.deadline)) {
		b.deadline = end
	}
	if failure.SameAccountRetryMax > 0 {
		limit = min(limit, failure.SameAccountRetryMax)
	}
	delay := sameAccountRetryDelayFor(failure, b.SameAccountRetryCount[accountID]+1)
	if !b.deadline.IsZero() && !time.Now().Add(delay).Before(b.deadline) {
		return FailoverExhausted
	}
	count, retry := tryIncrementSameAccountRetry(&b.SameAccountRetryCount, accountID, limit)
	if !retry {
		return FailoverExhausted
	}
	remaining := time.Duration(0)
	if !b.deadline.IsZero() {
		remaining = max(time.Until(b.deadline), 0)
	}
	log.Warn(event, zap.Int64("account_id", accountID), zap.Int("upstream_status", failure.StatusCode),
		zap.Int("retry_limit", limit), zap.Int("retry_count", count), zap.Duration("retry_delay", delay), zap.Duration("retry_budget_remaining", remaining), zap.Duration("upstream_retry_after", failure.UpstreamRetryAfter))
	if !sleepWithContext(ctx, delay) || ctx.Err() != nil {
		return FailoverCanceled
	}
	if !b.deadline.IsZero() && !time.Now().Before(b.deadline) {
		return FailoverExhausted
	}
	return FailoverContinue
}

// ExcludeAccount lazily creates the exclusion set only after a request actually fails.
func (s *FailoverState) ExcludeAccount(accountID int64) {
	if s.FailedAccountIDs == nil {
		s.FailedAccountIDs = make(map[int64]struct{}, 1)
	}
	s.FailedAccountIDs[accountID] = struct{}{}
}

// HandleFailoverError 处理 UpstreamFailoverError，返回下一步动作。
// 包含：缓存计费判断、同账号重试、临时封禁、切换计数、Antigravity 延时。
func (s *FailoverState) HandleFailoverError(
	ctx context.Context,
	gatewayService TempUnscheduler,
	accountID int64,
	platform string,
	retryLimit int,
	failoverErr *service.UpstreamFailoverError,
) FailoverAction {
	// 客户端已断开：failover 只会用已取消的 context 重新选号并必然失败，
	// 不应再被当成账号耗尽处理（误报 502）。
	if ctx != nil && ctx.Err() != nil {
		return FailoverCanceled
	}
	s.LastFailoverErr = failoverErr
	if failoverErr == nil || !failoverErr.ShouldRetryNextAccount() {
		return FailoverExhausted
	}

	action := s.wait(ctx, accountID, retryLimit, failoverErr, logger.FromContext(ctx), "gateway.failover_same_account_retry")
	if needForceCacheBilling(s.hasBoundSession, failoverErr, action != FailoverExhausted) {
		s.ForceCacheBilling = true
	}
	if action != FailoverExhausted {
		return action
	}

	if failoverErr.RetryableOnSameAccount {
		gatewayService.TempUnscheduleRetryableError(ctx, accountID, failoverErr)
	}

	// 加入失败列表
	s.ExcludeAccount(accountID)

	// 检查是否耗尽
	if s.SwitchCount >= s.MaxSwitches {
		return FailoverExhausted
	}

	// 递增切换计数
	s.SwitchCount++
	logger.FromContext(ctx).Warn("gateway.failover_switch_account",
		zap.Int64("account_id", accountID),
		zap.Int("upstream_status", failoverErr.StatusCode),
		zap.Int("switch_count", s.SwitchCount),
		zap.Int("max_switches", s.MaxSwitches),
		zap.Duration("upstream_retry_after", failoverErr.UpstreamRetryAfter),
	)

	// Antigravity 平台换号线性递增延时
	if platform == service.PlatformAntigravity {
		delay := time.Duration(s.SwitchCount-1) * time.Second
		if !sleepWithContext(ctx, delay) {
			return FailoverCanceled
		}
	}

	return FailoverContinue
}

// HandleSelectionExhausted 处理选号失败（所有候选账号都在排除列表中）时的退避重试决策。
// 针对 Antigravity 单账号分组的 503 (MODEL_CAPACITY_EXHAUSTED) 场景：
// 清除排除列表、等待退避后重新选号。
//
// 返回 FailoverContinue 时，调用方应设置 SingleAccountRetry context 并 continue。
// 返回 FailoverExhausted 时，调用方应返回错误响应。
// 返回 FailoverCanceled 时，调用方应直接 return。
func (s *FailoverState) HandleSelectionExhausted(ctx context.Context) FailoverAction {
	// 客户端已断开时选号失败是 context canceled 的必然结果，
	// 不代表账号耗尽，直接按取消终止。
	if ctx.Err() != nil {
		return FailoverCanceled
	}

	if s.LastFailoverErr != nil &&
		s.LastFailoverErr.StatusCode == http.StatusServiceUnavailable &&
		s.SwitchCount <= s.MaxSwitches {
		if s.allExclusionsAreProfitVetoed() {
			logger.FromContext(ctx).Warn("gateway.failover_selection_exhausted_by_profit_veto",
				zap.Int("profit_veto_count", s.profitVetoCount),
				zap.Int("excluded_accounts", len(s.FailedAccountIDs)),
			)
			return FailoverExhausted
		}

		logger.FromContext(ctx).Warn("gateway.failover_single_account_backoff",
			zap.Duration("backoff_delay", singleAccountBackoffDelay),
			zap.Int("switch_count", s.SwitchCount),
			zap.Int("max_switches", s.MaxSwitches),
		)
		if !sleepWithContext(ctx, singleAccountBackoffDelay) {
			return FailoverCanceled
		}
		logger.FromContext(ctx).Warn("gateway.failover_single_account_retry",
			zap.Int("switch_count", s.SwitchCount),
			zap.Int("max_switches", s.MaxSwitches),
		)
		s.FailedAccountIDs = nil
		for accountID := range s.profitVetoedAccountIDs {
			s.ExcludeAccount(accountID)
		}
		return FailoverContinue
	}
	return FailoverExhausted
}

// needForceCacheBilling 判断 failover 时是否需要强制缓存计费。
// 粘性会话实际切换账号、或上游明确标记时，将 input_tokens 转为 cache_read 计费。
func needForceCacheBilling(hasBoundSession bool, failoverErr *service.UpstreamFailoverError, sameAccountRetry bool) bool {
	return (hasBoundSession && !sameAccountRetry) || (failoverErr != nil && failoverErr.ForceCacheBilling)
}

// failoverClientGone 判断下游客户端是否已断开（请求 context 已取消）。
// 客户端断开后 failover 必须静默终止：用已取消的 context 重新选号只会得到
// context.Canceled，并被误报成账号耗尽（通用 502）；上游 detach 的在途请求
// 照常完成计费，但不再为无人接收的响应启动新的上游尝试。
// 响应尚未提交时把状态码标记为 499（client closed request），供访问日志归类。
func failoverClientGone(c *gin.Context) bool {
	if c == nil || c.Request == nil || c.Request.Context().Err() == nil {
		return false
	}
	// 先停 compact 心跳（接管 ResponseWriter，建立 happens-before），与
	// handleStreamingAwareError/errorResponse 等终结路径对齐，避免心跳
	// goroutine 与下面的状态标记并发触碰同一 writer。心跳已提交 200 时
	// 状态码已固化，不再标 499。
	if service.StopOpenAICompactSSEKeepaliveCommitted(c) {
		return true
	}
	if !c.Writer.Written() {
		c.Status(statusClientClosedRequest)
	}
	return true
}

// sleepWithContext 等待指定时长，返回 false 表示 context 已取消。
func sleepWithContext(ctx context.Context, d time.Duration) bool {
	if d <= 0 {
		return true
	}
	select {
	case <-ctx.Done():
		return false
	case <-time.After(d):
		return true
	}
}

// SetBoundAccountID 记录请求开始时粘性会话绑定的账号 ID。
// 仅在 hasBoundSession 为 true 时生效；调用方传入的 ID 必须在 failover
// 循环改写本地绑定变量之前取得。
func (s *FailoverState) SetBoundAccountID(accountID int64) {
	if s.hasBoundSession && accountID > 0 {
		s.boundAccountID = accountID
	}
}

// ForceCacheBillingFor 返回由 accountID 完成本次请求时是否强制缓存计费。
// failover 后最终回到粘性会话原绑定账号时，该账号的上游 usage 已如实反映
// 缓存命中，不再把 input_tokens 转为 cache_read 计费；其余情况沿用
// ForceCacheBilling。
func (s *FailoverState) ForceCacheBillingFor(accountID int64) bool {
	if !s.ForceCacheBilling {
		return false
	}
	return s.boundAccountID == 0 || accountID != s.boundAccountID
}
