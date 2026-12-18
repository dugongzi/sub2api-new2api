package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"sync"
	"sync/atomic"
	"time"

	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/ctxkey"
	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/timezone"
)

const (
	profitControlRateEpsilon             = 1e-9
	profitControlFilterReasonThreshold   = "profit_threshold"
	profitControlFilterReasonInvalidRate = "profit_invalid_account_rate"

	// profitControlActivityLogInterval 是按分组采样输出累计计数的最小间隔。
	profitControlActivityLogInterval = 5 * time.Minute
)

type profitControlGateCtxKey struct{}
type profitControlSuppressCtxKey struct{}
type tokenRequestPricingAtCtxKey struct{}
type tokenRequestBillingGroupCtxKey struct{}

type profitControlGate struct {
	groupID        int64
	platform       string
	threshold      float64
	pricingAt      time.Time
	useAccountRate bool
}

// WithGatewayTokenRequestPricing freezes token pricing for the request. Media-only
// and metadata endpoints deliberately do not call this function.
func WithGatewayTokenRequestPricing(ctx context.Context) (context.Context, time.Time) {
	if ctx == nil {
		ctx = context.Background()
	}
	pricingAt := timezone.Now()
	ctx = context.WithValue(ctx, tokenRequestPricingAtCtxKey{}, pricingAt)
	if group, ok := ctx.Value(ctxkey.Group).(*Group); ok && IsGroupContextValid(group) {
		ctx = context.WithValue(ctx, tokenRequestBillingGroupCtxKey{}, group)
	}
	return ctx, pricingAt
}

func GatewayTokenRequestPricingAtFromContext(ctx context.Context) time.Time {
	pricingAt, _ := tokenRequestPricingAtFromContext(ctx)
	return pricingAt
}

func tokenRequestPricingAtFromContext(ctx context.Context) (time.Time, bool) {
	if ctx == nil {
		return time.Time{}, false
	}
	pricingAt, ok := ctx.Value(tokenRequestPricingAtCtxKey{}).(time.Time)
	return pricingAt, ok && !pricingAt.IsZero()
}

func tokenRequestBillingGroupFromContext(ctx context.Context) *Group {
	if ctx == nil {
		return nil
	}
	if ctx.Value(apiKeyGroupRoutingAttemptKey{}) != nil {
		if group, _ := ctx.Value(tokenRequestBillingGroupCtxKey{}).(*Group); IsGroupContextValid(group) {
			return group
		}
	}
	if group := currentAPIKeyRoutingGroup(ctx); IsGroupContextValid(group) {
		return group
	}
	group, _ := ctx.Value(tokenRequestBillingGroupCtxKey{}).(*Group)
	if IsGroupContextValid(group) {
		return group
	}
	return nil
}

// WithOpenAIProfitControlSuppressed keeps media, count-token, and live traffic
// outside token profit admission even if a defensive scheduler entry is used.
func WithOpenAIProfitControlSuppressed(ctx context.Context) context.Context {
	return context.WithValue(ctx, profitControlSuppressCtxKey{}, struct{}{})
}

func profitControlSuppressed(ctx context.Context) bool {
	if ctx == nil {
		return false
	}
	_, ok := ctx.Value(profitControlSuppressCtxKey{}).(struct{})
	return ok
}

func clampProfitControlThreshold(threshold float64) float64 {
	if math.IsNaN(threshold) || math.IsInf(threshold, 0) || threshold < 0 {
		return 0
	}
	return threshold
}

func profitControlOverThreshold(upstream, threshold float64) bool {
	return upstream-threshold > profitControlRateEpsilon*math.Max(1, math.Abs(threshold))
}

func resolveProfitControlGate(
	ctx context.Context,
	groupID *int64,
	loadGroup func(context.Context, int64) (*Group, error),
	resolveUserRate func(context.Context, int64, int64, float64) float64,
) *profitControlGate {
	if ctx == nil || groupID == nil || *groupID <= 0 || profitControlSuppressed(ctx) {
		return nil
	}
	pricingAt, ok := tokenRequestPricingAtFromContext(ctx)
	if !ok {
		return nil
	}

	var group *Group
	if current, ok := ctx.Value(ctxkey.Group).(*Group); ok && IsGroupContextValid(current) && current.ID == *groupID {
		group = current
	} else if loadGroup != nil {
		loaded, err := loadGroup(ctx, *groupID)
		if err != nil {
			slog.Warn("profit_control_group_load_failed", "group_id", *groupID, "error", err)
			return nil
		}
		group = loaded
	}
	if group == nil || !group.ProfitControlEnabled || !profitControlPlatformSupported(group.Platform) {
		return nil
	}

	billingGroup := tokenRequestBillingGroupFromContext(ctx)
	if billingGroup == nil {
		if current, ok := ctx.Value(ctxkey.Group).(*Group); ok && IsGroupContextValid(current) {
			billingGroup = current
		} else {
			billingGroup = group
		}
	}
	downstream := billingGroup.RateMultiplier
	if userID, _ := ctx.Value(ctxkey.UserID).(int64); userID > 0 {
		if rate, known := requestBillingRate(ctx, userID, billingGroup.ID); known {
			downstream = rate
		} else if resolveUserRate != nil {
			downstream = resolveUserRate(ctx, userID, billingGroup.ID, billingGroup.RateMultiplier)
		}
	}
	downstream *= billingGroup.PeakMultiplierAt(pricingAt)
	threshold := clampProfitControlThreshold(
		downstream * (1 - group.ProfitMinMargin - group.ProfitSafetyBuffer),
	)
	return &profitControlGate{
		groupID:        group.ID,
		platform:       group.Platform,
		threshold:      threshold,
		pricingAt:      pricingAt,
		useAccountRate: group.ProfitUseAccountRate,
	}
}

func installProfitControlGate(ctx context.Context, groupID *int64, gate *profitControlGate) context.Context {
	existing, _ := ctx.Value(profitControlGateCtxKey{}).(*profitControlGate)
	if gate == nil {
		if existing != nil && groupID != nil && existing.groupID != *groupID {
			return context.WithValue(ctx, profitControlGateCtxKey{}, (*profitControlGate)(nil))
		}
		return ctx
	}
	if existing != nil && existing.groupID == gate.groupID {
		return ctx
	}
	openAIProfitControlObserverInstance.recordInstall(gate.groupID, gate.platform, gate.threshold)
	return context.WithValue(ctx, profitControlGateCtxKey{}, gate)
}

func (s *GatewayService) withGatewayProfitControlGate(ctx context.Context, groupID *int64) context.Context {
	if s == nil {
		return ctx
	}
	// W backend/internal/service/gateway_profit_control.go:14-19 (328db26f4).
	// Only a token request with a valid routing group may replace an inherited gate.
	if _, ok := tokenRequestPricingAtFromContext(ctx); !ok || groupID == nil || *groupID <= 0 {
		return ctx
	}
	if existing, _ := ctx.Value(profitControlGateCtxKey{}).(*profitControlGate); existing != nil && existing.groupID == *groupID {
		return ctx
	}
	gate := resolveProfitControlGate(
		ctx,
		groupID,
		func(loadCtx context.Context, id int64) (*Group, error) {
			if s.schedulerSnapshot != nil {
				return s.schedulerSnapshot.GetGroupByIDLite(loadCtx, id)
			}
			return s.resolveGroupByID(loadCtx, id)
		},
		s.ResolveUserGroupRateMultiplier,
	)
	return installProfitControlGate(ctx, groupID, gate)
}

func (s *OpenAIGatewayService) withOpenAIProfitControlGate(ctx context.Context, groupID *int64) context.Context {
	if s == nil {
		return ctx
	}
	gate := resolveProfitControlGate(
		ctx,
		groupID,
		func(loadCtx context.Context, id int64) (*Group, error) {
			if s.schedulerSnapshot != nil {
				return s.schedulerSnapshot.GetGroupByIDLite(loadCtx, id)
			}
			return nil, nil
		},
		s.ResolveUserGroupRateMultiplier,
	)
	return installProfitControlGate(ctx, groupID, gate)
}

func (s *OpenAIGatewayService) WithOpenAIRequestPricingContext(ctx context.Context, groupID *int64) (context.Context, time.Time) {
	ctx, pricingAt := WithGatewayTokenRequestPricing(ctx)
	return s.withOpenAIProfitControlGate(ctx, groupID), pricingAt
}

func (s *OpenAIGatewayService) WithOpenAITurnPricingContext(ctx context.Context, groupID *int64) (context.Context, time.Time) {
	pricingAt := timezone.Now()
	ctx = context.WithValue(ctx, tokenRequestPricingAtCtxKey{}, pricingAt)
	// A WS turn freezes the refreshed authenticated group without mutating the
	// connection's routing state. The profit gate must use the same sale price
	// as this turn's usage record, including multi-group connections.
	if group, _ := ctx.Value(ctxkey.Group).(*Group); IsGroupContextValid(group) &&
		groupID != nil && group.ID == *groupID {
		ctx = context.WithValue(ctx, tokenRequestBillingGroupCtxKey{}, group)
		ctx = context.WithValue(ctx, apiKeyGroupRoutingAttemptKey{}, group.ID)
	}
	if existing, _ := ctx.Value(profitControlGateCtxKey{}).(*profitControlGate); existing != nil {
		id := existing.groupID
		groupID = &id
		ctx = context.WithValue(ctx, profitControlGateCtxKey{}, (*profitControlGate)(nil))
	}
	return s.withOpenAIProfitControlGate(ctx, groupID), pricingAt
}

func OpenAIPricingAtFromContext(ctx context.Context) time.Time {
	return GatewayTokenRequestPricingAtFromContext(ctx)
}

func profitControlVetoReason(ctx context.Context, account *Account) (bool, string) {
	gate, _ := ctx.Value(profitControlGateCtxKey{}).(*profitControlGate)
	if gate == nil || account == nil {
		return false, ""
	}
	cost, _, ok := ProfitControlAccountCost(account, gate.useAccountRate)
	if !ok {
		openAIProfitControlObserverInstance.recordVeto(gate.groupID, gate.platform, gate.threshold, profitControlFilterReasonInvalidRate)
		return true, profitControlFilterReasonInvalidRate
	}
	if profitControlOverThreshold(cost, gate.threshold) {
		openAIProfitControlObserverInstance.recordVeto(gate.groupID, gate.platform, gate.threshold, profitControlFilterReasonThreshold)
		return true, profitControlFilterReasonThreshold
	}
	return false, ""
}

func OpenAIProfitControlVeto(ctx context.Context, account *Account) (bool, string) {
	return profitControlVetoReason(ctx, account)
}

func profitControlVetoLatest(ctx context.Context, selected *Account, snapshot *SchedulerSnapshotService) (*Account, bool, string) {
	gate, _ := ctx.Value(profitControlGateCtxKey{}).(*profitControlGate)
	if gate == nil || selected == nil {
		return selected, false, ""
	}
	latest := selected
	if snapshot != nil {
		refreshed, err := snapshot.GetAccount(ctx, selected.ID)
		if err != nil || refreshed == nil {
			slog.Warn("profit_control_account_refresh_failed", "group_id", gate.groupID, "platform", gate.platform, "account_id", selected.ID, "error", err)
			openAIProfitControlObserverInstance.recordRefreshFailure(gate.groupID, gate.platform, gate.threshold)
		} else if !refreshed.UpdatedAt.Before(selected.UpdatedAt) {
			latest = refreshed
		}
	}
	vetoed, reason := profitControlVetoReason(ctx, latest)
	return latest, vetoed, reason
}

func (s *GatewayService) GatewayProfitControlVetoLatest(ctx context.Context, selected *Account) (*Account, bool, string) {
	if s == nil {
		return selected, false, ""
	}
	return profitControlVetoLatest(ctx, selected, s.schedulerSnapshot)
}

func (s *OpenAIGatewayService) ProfitControlVetoLatest(ctx context.Context, selected *Account) (*Account, bool, string) {
	if s == nil {
		return selected, false, ""
	}
	return profitControlVetoLatest(ctx, selected, s.schedulerSnapshot)
}

func attachSelectionProfitGate(ctx context.Context, selection *AccountSelectionResult) *AccountSelectionResult {
	if selection == nil {
		return nil
	}
	if gate, _ := ctx.Value(profitControlGateCtxKey{}).(*profitControlGate); gate != nil {
		selection.profitGate = gate
	}
	return selection
}

func ContextWithSelectionProfitGate(ctx context.Context, selection *AccountSelectionResult) context.Context {
	if selection == nil || selection.profitGate == nil {
		return ctx
	}
	return context.WithValue(ctx, profitControlGateCtxKey{}, selection.profitGate)
}

func (s *GatewayService) isGatewayAccountProfitEligible(ctx context.Context, account *Account) bool {
	vetoed, _ := profitControlVetoReason(ctx, account)
	return !vetoed
}

func gatewayProfitControlGateActive(ctx context.Context) bool {
	gate, _ := ctx.Value(profitControlGateCtxKey{}).(*profitControlGate)
	return gate != nil
}

func (s *GatewayService) bindGatewayStickySessionDuringSelection(ctx context.Context, groupID *int64, sessionHash string, accountID int64) error {
	if gatewayProfitControlGateActive(ctx) {
		return nil
	}
	return s.BindStickySession(ctx, groupID, sessionHash, accountID)
}

func (s *GatewayService) BindStickySessionAfterProfitAdmission(ctx context.Context, groupID *int64, sessionHash string, accountID int64) error {
	if !gatewayProfitControlGateActive(ctx) {
		return s.BindStickySession(ctx, groupID, sessionHash, accountID)
	}
	existing, err := s.GetCachedSessionAccountID(ctx, groupID, sessionHash)
	if err != nil && !errors.Is(err, ErrStickySessionNotFound) {
		return nil
	}
	if existing > 0 && existing != accountID {
		return nil
	}
	return s.BindStickySession(ctx, groupID, sessionHash, accountID)
}

func (s *OpenAIGatewayService) bindOpenAIStickySessionDuringSelection(ctx context.Context, groupID *int64, sessionHash string, accountID int64) error {
	// 移植自 W backend/internal/service/openai_profit_control.go:345（328db26f4）：guardian 子请求不改写父线程绑定。
	if gatewayProfitControlGateActive(ctx) || openAIImageSizeSpilloverPass(ctx) || preserveOpenAIGuardianParentBinding(ctx, sessionHash) {
		return nil
	}
	return s.BindStickySession(ctx, groupID, sessionHash, accountID)
}

func (s *OpenAIGatewayService) BindStickySessionAfterProfitAdmission(ctx context.Context, groupID *int64, sessionHash string, accountID int64) error {
	// 移植自 W backend/internal/service/openai_profit_control.go:361-363（328db26f4）。
	if preserveOpenAIGuardianParentBinding(ctx, sessionHash) {
		return nil
	}
	if !gatewayProfitControlGateActive(ctx) {
		return s.BindStickySession(ctx, groupID, sessionHash, accountID)
	}
	existing, err := s.getStickySessionAccountID(ctx, groupID, sessionHash)
	if err != nil && !errors.Is(err, ErrStickySessionNotFound) {
		return nil
	}
	if existing > 0 && existing != accountID {
		return nil
	}
	return s.BindStickySession(ctx, groupID, sessionHash, accountID)
}

// ---- 可观测性：按分组累计计数 + 采样日志（无逐请求输出） ----
//
// 计数按"每次准入评估"累计，而非每请求：粘性层校验与候选池过滤可能对同一账号
// 各评估一次，failover 重入也会再次计数。计数用于确认门在真实流量上生效及否决
// 构成，不能当作精确的请求数或账号数。

type openAIProfitControlGroupStats struct {
	installs         atomic.Int64
	vetoThreshold    atomic.Int64
	vetoInvalidRate  atomic.Int64
	refreshFailures  atomic.Int64
	lastLogUnixMilli atomic.Int64
}

type openAIProfitControlObserver struct {
	groups sync.Map // "platform:groupID" -> *openAIProfitControlGroupStats
}

var openAIProfitControlObserverInstance = &openAIProfitControlObserver{}

func profitControlObserverKey(groupID int64, platform string) string {
	return platform + ":" + fmt.Sprintf("%d", groupID)
}

func (o *openAIProfitControlObserver) stats(groupID int64, platform string) *openAIProfitControlGroupStats {
	key := profitControlObserverKey(groupID, platform)
	if v, ok := o.groups.Load(key); ok {
		if s, ok := v.(*openAIProfitControlGroupStats); ok {
			return s
		}
	}
	v, _ := o.groups.LoadOrStore(key, &openAIProfitControlGroupStats{})
	if s, ok := v.(*openAIProfitControlGroupStats); ok {
		return s
	}
	// 不可达：map 中只存 *openAIProfitControlGroupStats；兜底返回独立实例避免 panic。
	return &openAIProfitControlGroupStats{}
}

func (o *openAIProfitControlObserver) recordInstall(groupID int64, platform string, threshold float64) {
	s := o.stats(groupID, platform)
	s.installs.Add(1)
	o.maybeLog(groupID, platform, threshold, s)
}

func (o *openAIProfitControlObserver) recordVeto(groupID int64, platform string, threshold float64, reason string) {
	s := o.stats(groupID, platform)
	switch reason {
	case profitControlFilterReasonThreshold:
		s.vetoThreshold.Add(1)
	case profitControlFilterReasonInvalidRate:
		s.vetoInvalidRate.Add(1)
	}
	o.maybeLog(groupID, platform, threshold, s)
}

func (o *openAIProfitControlObserver) recordRefreshFailure(groupID int64, platform string, threshold float64) {
	s := o.stats(groupID, platform)
	s.refreshFailures.Add(1)
	o.maybeLog(groupID, platform, threshold, s)
}

// maybeLog 以 CAS 保证同分组 ≥ profitControlActivityLogInterval 才输出一条
// 累计计数 Info；计数为进程内累计值，用于确认门在真实流量上生效及否决构成。
func (o *openAIProfitControlObserver) maybeLog(groupID int64, platform string, threshold float64, s *openAIProfitControlGroupStats) {
	now := time.Now().UnixMilli()
	last := s.lastLogUnixMilli.Load()
	if last != 0 && now-last < profitControlActivityLogInterval.Milliseconds() {
		return
	}
	if !s.lastLogUnixMilli.CompareAndSwap(last, now) {
		return
	}
	slog.Info("profit_control_activity",
		"group_id", groupID,
		"platform", platform,
		"threshold", threshold,
		"installs_total", s.installs.Load(),
		"veto_threshold_total", s.vetoThreshold.Load(),
		"veto_invalid_account_rate_total", s.vetoInvalidRate.Load(),
		"refresh_failure_total", s.refreshFailures.Load(),
	)
}

// Profit cost sources name where ProfitControlAccountCost took the rate from.
const (
	ProfitCostSourceProbe   = "probe"
	ProfitCostSourceManual  = "manual"
	ProfitCostSourceAccount = "account"
)

// ProfitControlAccountCost returns the cost multiplier profit control compares with the
// group threshold. The admin-entered upstream rate always takes precedence. Otherwise,
// groups that opt into the account rate use rate_multiplier; other groups prefer the
// base rate the probe reported (peak excluded), falling back to rate_multiplier.
// ok is false when the chosen rate is missing or invalid.
func ProfitControlAccountCost(account *Account, useAccountRate bool) (float64, string, bool) {
	if account == nil {
		return 0, "", false
	}
	if rate, ok := manualUpstreamRate(account.Extra); ok {
		return rate, ProfitCostSourceManual, true
	}
	if useAccountRate {
		return accountRateCost(account)
	}
	if rate, ok := probedUpstreamRate(account.Extra); ok {
		return rate, ProfitCostSourceProbe, true
	}
	return accountRateCost(account)
}

func accountRateCost(account *Account) (float64, string, bool) {
	if account.RateMultiplier == nil || math.IsNaN(*account.RateMultiplier) ||
		math.IsInf(*account.RateMultiplier, 0) || *account.RateMultiplier < 0 {
		return 0, ProfitCostSourceAccount, false
	}
	return *account.RateMultiplier, ProfitCostSourceAccount, true
}

func probedUpstreamRate(extra map[string]any) (float64, bool) {
	snapshot, ok := readOpenAIUpstreamBillingScheduleSnapshot(extra)
	if !ok {
		return 0, false
	}
	rate, ok := resolveAccountExtraNumber(snapshot.data, "resolved_rate_multiplier")
	if !ok || math.IsNaN(rate) || math.IsInf(rate, 0) || rate <= 0 {
		return 0, false
	}
	return rate, true
}

// manualUpstreamRate reads the admin-entered rate; validateUpstreamBillingManualRate
// guarantees a JSON number on write.
func manualUpstreamRate(extra map[string]any) (float64, bool) {
	rate, ok := resolveAccountExtraNumber(extra, UpstreamBillingManualRateExtraKey)
	if !ok || math.IsNaN(rate) || math.IsInf(rate, 0) || rate < 0 {
		return 0, false
	}
	return rate, true
}
