package service

import (
	"context"
	"fmt"
	"log/slog"
	"sort"
	"strings"
	"sync"
	"time"

	"golang.org/x/sync/errgroup"
)

func normalizePassiveModels(primary string, models []string) []string {
	primaryKey := strings.ToLower(strings.TrimSpace(primary))
	seen := make(map[string]struct{}, len(models))
	out := make([]string, 0, len(models))
	for _, model := range models {
		model = strings.TrimSpace(model)
		key := strings.ToLower(model)
		if model == "" || key == primaryKey {
			continue
		}
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, model)
	}
	sort.Strings(out)
	return out
}

func mergePassiveModels(primary string, manual, available []string) []string {
	return normalizePassiveModels(primary, append(append([]string(nil), manual...), available...))
}

func equalModelLists(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func passiveSampleToCheckResultWithMinimum(sample *ChannelMonitorPassiveSample, checkedAt time.Time, minSamples int) *CheckResult {
	if sample == nil {
		return &CheckResult{Status: MonitorStatusUnknown, Message: "no request samples in this window", CheckedAt: checkedAt}
	}
	total := sample.SuccessCount + sample.FailureCount
	result := &CheckResult{
		Model:     sample.Model,
		LatencyMs: sample.AvgTTFTMs,
		CheckedAt: checkedAt,
	}
	if total == 0 {
		result.Status = MonitorStatusUnknown
		result.Message = "no request samples in this window"
		return result
	}
	// 样本不足时不做成功率判定：低流量窗口里单次失败就能算出 0%，直接判红属于误判。
	if total < int64(minSamples) {
		result.Status = MonitorStatusUnknown
		result.Message = fmt.Sprintf(
			"insufficient request samples in this window: requests=%d, succeeded=%d, failed=%d, min_required=%d",
			total,
			sample.SuccessCount,
			sample.FailureCount,
			minSamples,
		)
		return result
	}
	successRate := float64(sample.SuccessCount) * 100 / float64(total)
	result.Status = passiveStatus(successRate, sample.AvgTTFTMs)
	result.Message = fmt.Sprintf(
		"passive window: requests=%d, succeeded=%d, failed=%d, success_rate=%.2f%%",
		total,
		sample.SuccessCount,
		sample.FailureCount,
		successRate,
	)
	return result
}

func passiveStatus(successRate float64, avgTTFTMs *int) string {
	if successRate < monitorPassiveDegradedRate {
		return MonitorStatusFailed
	}
	if successRate < monitorPassiveOperationalRate {
		return MonitorStatusDegraded
	}
	if avgTTFTMs != nil && time.Duration(*avgTTFTMs)*time.Millisecond > monitorDegradedThreshold {
		return MonitorStatusDegraded
	}
	return MonitorStatusOperational
}

// persistCheckResults 写入本次检测的历史记录并更新 last_checked_at。
// 任一写库失败都只记日志，不影响调用方拿到 results（与 MVP 期望一致：宁可漏记历史也要先返回结果）。
func (s *ChannelMonitorService) persistCheckResults(ctx context.Context, m *ChannelMonitor, results []*CheckResult) {
	rows := make([]*ChannelMonitorHistoryRow, 0, len(results))
	for _, r := range results {
		rows = append(rows, &ChannelMonitorHistoryRow{
			MonitorID:     m.ID,
			Model:         r.Model,
			Status:        r.Status,
			LatencyMs:     r.LatencyMs,
			PingLatencyMs: r.PingLatencyMs,
			Message:       r.Message,
			CheckedAt:     r.CheckedAt,
			Quota:         r.Quota,
		})
	}
	if err := s.repo.InsertHistoryBatch(ctx, rows); err != nil {
		slog.Error("channel_monitor: insert history failed",
			"monitor_id", m.ID, "name", m.Name, "error", err)
	}
	if err := s.repo.MarkChecked(ctx, m.ID, time.Now()); err != nil {
		slog.Error("channel_monitor: mark checked failed",
			"monitor_id", m.ID, "error", err)
	}
}

// runChecksConcurrent 对 primary + extra 模型并发执行检测。
// errgroup 仅用于等待，不传播错误（每个 model 失败都已打包进 CheckResult）。
func (s *ChannelMonitorService) runChecksConcurrent(ctx context.Context, m *ChannelMonitor) []*CheckResult {
	models := append([]string{m.PrimaryModel}, m.ExtraModels...)
	results := make([]*CheckResult, len(models))

	// ping 共享一次，所有模型记录同一个 ping 延迟。
	pingMs := pingEndpointOrigin(ctx, m.Endpoint)

	// 所有模型共用同一份 CheckOptions（来自监控的快照字段）。
	opts := &CheckOptions{
		APIMode:          m.APIMode,
		ExtraHeaders:     m.ExtraHeaders,
		BodyOverrideMode: m.BodyOverrideMode,
		BodyOverride:     m.BodyOverride,
		StreamEnabled:    m.StreamEnabled,
	}

	var eg errgroup.Group
	var mu sync.Mutex
	for i, model := range models {
		i, model := i, model
		eg.Go(func() error {
			r := runCheckForModel(ctx, m.Provider, m.Endpoint, m.APIKey, model, opts)
			r.PingLatencyMs = pingMs
			mu.Lock()
			results[i] = r
			mu.Unlock()
			return nil
		})
	}
	_ = eg.Wait()
	return results
}

// ---------- 调度器协作 ----------

// SetScheduler 由 wire 在 runner 构造后注入，用于在 CRUD 时即时同步任务表。
// 通过 setter 注入避免 service ↔ runner 的依赖环。
func (s *ChannelMonitorService) SetScheduler(sched MonitorScheduler) {
	s.scheduler = sched
}

// ListEnabledMonitors 返回所有 enabled=true 的监控（解密后），供 runner 启动时建立任务表。
func (s *ChannelMonitorService) ListEnabledMonitors(ctx context.Context) ([]*ChannelMonitor, error) {
	all, err := s.repo.ListEnabled(ctx)
	if err != nil {
		return nil, err
	}
	for _, m := range all {
		s.decryptInPlace(m)
	}
	return all, nil
}

// cleanupOldHistory 删除 monitorHistoryRetentionDays 天之前的明细历史记录。
// 由 RunDailyMaintenance 调用；SoftDeleteMixin 自动把 DELETE 改为 UPDATE deleted_at。
func (s *ChannelMonitorService) cleanupOldHistory(ctx context.Context) error {
	before := time.Now().UTC().AddDate(0, 0, -monitorHistoryRetentionDays)
	deleted, err := s.repo.DeleteHistoryBefore(ctx, before)
	if err != nil {
		return fmt.Errorf("delete history before %s: %w", before.Format(time.RFC3339), err)
	}
	if deleted > 0 {
		slog.Info("channel_monitor: history cleanup",
			"deleted_rows", deleted, "before", before.Format(time.RFC3339))
	}
	return nil
}

// RunDailyMaintenance 每日维护任务：聚合昨天之前未聚合的明细，软删过期明细和聚合。
// 由 OpsCleanupService 的 cron 调度触发（共享 schedule 和 leader lock）。
//
// 幂等性：
//   - watermark 保证已聚合的日期不会重复处理；
//   - UpsertDailyRollupsFor 内部使用 ON CONFLICT DO UPDATE，同一日重复跑结果一致。
//
// 每一步失败都只记 slog.Warn，整体函数始终返回 nil 让后续步骤能继续跑
// （与 OpsCleanupService.runCleanupOnce 风格一致）。
func (s *ChannelMonitorService) RunDailyMaintenance(ctx context.Context) error {
	now := time.Now().UTC()
	today := now.Truncate(24 * time.Hour)

	if err := s.runDailyAggregation(ctx, today); err != nil {
		slog.Warn("channel_monitor: maintenance step failed",
			"step", "aggregate", "error", err)
	}
	if err := s.cleanupOldHistory(ctx); err != nil {
		slog.Warn("channel_monitor: maintenance step failed",
			"step", "prune_history", "error", err)
	}
	if err := s.cleanupOldRollups(ctx, today); err != nil {
		slog.Warn("channel_monitor: maintenance step failed",
			"step", "prune_rollups", "error", err)
	}
	return nil
}

// runDailyAggregation 从 watermark+1 聚合到昨天（UTC）。
// 首次跑（watermark nil）：从 today-monitorRollupRetentionDays 开始回填。
// 每次最多聚合 monitorMaintenanceMaxDaysPerRun 天，避免长事务。
func (s *ChannelMonitorService) runDailyAggregation(ctx context.Context, today time.Time) error {
	watermark, err := s.repo.LoadAggregationWatermark(ctx)
	if err != nil {
		return fmt.Errorf("load watermark: %w", err)
	}

	start := s.resolveAggregationStart(watermark, today)
	if !start.Before(today) {
		return nil // 没有需要聚合的日期
	}

	iterations := 0
	for d := start; d.Before(today); d = d.Add(24 * time.Hour) {
		if iterations >= monitorMaintenanceMaxDaysPerRun {
			slog.Info("channel_monitor: maintenance aggregation capped",
				"max_days", monitorMaintenanceMaxDaysPerRun,
				"next_resume", d.Format("2006-01-02"))
			break
		}
		affected, upErr := s.repo.UpsertDailyRollupsFor(ctx, d)
		if upErr != nil {
			return fmt.Errorf("upsert rollups for %s: %w", d.Format("2006-01-02"), upErr)
		}
		if err := s.repo.UpdateAggregationWatermark(ctx, d); err != nil {
			return fmt.Errorf("update watermark to %s: %w", d.Format("2006-01-02"), err)
		}
		slog.Info("channel_monitor: rollups upserted",
			"date", d.Format("2006-01-02"), "affected_rows", affected)
		iterations++
	}
	return nil
}

// resolveAggregationStart 计算本次聚合起点：
//   - watermark == nil：today - monitorRollupRetentionDays（首次回填最多 30 天）
//   - watermark != nil：*watermark + 1 day
func (s *ChannelMonitorService) resolveAggregationStart(watermark *time.Time, today time.Time) time.Time {
	if watermark == nil {
		return today.AddDate(0, 0, -monitorRollupRetentionDays)
	}
	return watermark.UTC().Truncate(24 * time.Hour).Add(24 * time.Hour)
}

// cleanupOldRollups 软删 bucket_date < today - monitorRollupRetentionDays 的日聚合行。
func (s *ChannelMonitorService) cleanupOldRollups(ctx context.Context, today time.Time) error {
	cutoff := today.AddDate(0, 0, -monitorRollupRetentionDays)
	deleted, err := s.repo.DeleteRollupsBefore(ctx, cutoff)
	if err != nil {
		return fmt.Errorf("delete rollups before %s: %w", cutoff.Format("2006-01-02"), err)
	}
	if deleted > 0 {
		slog.Info("channel_monitor: rollups cleanup",
			"deleted_rows", deleted, "before", cutoff.Format("2006-01-02"))
	}
	return nil
}

// ---------- helpers ----------

// decryptInPlace 把 ChannelMonitor.APIKey 从密文解密为明文。
// 解密失败时把字段清空 + 设置 APIKeyDecryptFailed=true（不返回错误，避免阻断列表渲染）。
// runner / RunCheck 必须读取该标志位并拒绝执行检测。
func (s *ChannelMonitorService) decryptInPlace(m *ChannelMonitor) {
	if m == nil {
		return
	}
	if defaultMonitorMode(m.MonitorMode) == MonitorModePassive {
		m.APIKey = ""
		m.APIKeyDecryptFailed = false
		return
	}
	if m.APIKey == "" {
		return
	}
	plain, err := s.encryptor.Decrypt(m.APIKey)
	if err != nil {
		slog.Warn("channel_monitor: decrypt api key failed",
			"monitor_id", m.ID, "error", err)
		m.APIKey = ""
		m.APIKeyDecryptFailed = true
		return
	}
	m.APIKey = plain
}

// applyMonitorUpdate 把 update params 中非 nil 的字段应用到 existing 上。
// APIKey 字段在调用方单独处理（涉及加密）。
//
// 行数稍超过 30：这是逐字段平铺的 dispatcher，每个 if 都是 1-3 行的"非 nil 则覆盖"模式，
// 拆分反而会增加跳转噪音、影响可读性，故保留为单函数。
func applyMonitorUpdate(existing *ChannelMonitor, p ChannelMonitorUpdateParams) error {
	if p.CheckMode != nil {
		existing.CheckMode = defaultCheckMode(*p.CheckMode)
	}
	if p.ClearAccount {
		existing.AccountID = nil
	} else if p.AccountID != nil {
		existing.AccountID = cloneInt64Pointer(p.AccountID)
	}

	existing.MonitorMode = defaultMonitorMode(existing.MonitorMode)
	if p.MonitorMode != nil {
		if err := validateMonitorMode(*p.MonitorMode); err != nil {
			return err
		}
		existing.MonitorMode = defaultMonitorMode(*p.MonitorMode)
	}
	if p.ChannelID != nil && p.GroupID != nil {
		return ErrChannelMonitorInvalidTarget
	}
	if p.ClearChannel {
		existing.ChannelID = nil
	} else if p.ChannelID != nil {
		existing.ChannelID = cloneInt64Pointer(p.ChannelID)
		existing.GroupID = nil
	}
	if p.ClearGroup {
		existing.GroupID = nil
	} else if p.GroupID != nil {
		existing.GroupID = cloneInt64Pointer(p.GroupID)
		existing.ChannelID = nil
	}
	providerChanged := false
	if p.Name != nil {
		existing.Name = strings.TrimSpace(*p.Name)
	}
	if p.Provider != nil {
		if err := validateProvider(*p.Provider); err != nil {
			return err
		}
		providerChanged = existing.Provider != *p.Provider
		existing.Provider = *p.Provider
	}
	if p.Endpoint != nil && defaultCheckMode(existing.CheckMode) != MonitorCheckModeQuota {
		if err := validateEndpoint(*p.Endpoint); err != nil {
			return err
		}
		existing.Endpoint = normalizeEndpoint(*p.Endpoint)
	}
	if p.PrimaryModel != nil {
		primaryModel := normalizeMonitorPrimaryModel(existing.Provider, *p.PrimaryModel)
		if primaryModel == "" {
			return ErrChannelMonitorMissingPrimaryModel
		}
		existing.PrimaryModel = primaryModel
	} else if providerChanged && existing.Provider == MonitorProviderGrok {
		existing.PrimaryModel = MonitorDefaultGrokModel
	}
	if p.ExtraModels != nil {
		existing.ExtraModels = normalizeModels(*p.ExtraModels)
	}
	if p.AllModels != nil {
		existing.AllModels = *p.AllModels && existing.MonitorMode == MonitorModePassive
	}
	if existing.MonitorMode != MonitorModePassive {
		existing.AllModels = false
	}
	if p.GroupName != nil {
		existing.GroupName = strings.TrimSpace(*p.GroupName)
	}
	if p.Enabled != nil {
		existing.Enabled = *p.Enabled
	}
	if p.IntervalSeconds != nil {
		if err := validateInterval(*p.IntervalSeconds); err != nil {
			return err
		}
		existing.IntervalSeconds = *p.IntervalSeconds
	}
	if p.JitterSeconds != nil {
		existing.JitterSeconds = *p.JitterSeconds
	}
	if p.IntervalSeconds != nil || p.JitterSeconds != nil {
		// interval 与 jitter 任一变化都需要重新校验组合约束（interval - jitter >= 下限）。
		if err := validateJitter(existing.JitterSeconds, existing.IntervalSeconds); err != nil {
			return err
		}
	}
	return applyMonitorAdvancedUpdate(existing, p, providerChanged)
}

func (s *ChannelMonitorService) validateMonitorForUpdate(ctx context.Context, monitor *ChannelMonitor) error {
	if err := s.validateLinkedQuotaAccount(ctx, monitor.Provider, monitor.CheckMode, monitor.AccountID); err != nil {
		return err
	}
	if defaultCheckMode(monitor.CheckMode) == MonitorCheckModeQuota {
		return nil
	}

	mode := defaultMonitorMode(monitor.MonitorMode)
	if err := validateMonitorMode(mode); err != nil {
		return err
	}
	if mode == MonitorModePassive {
		return s.validatePassiveTarget(ctx, mode, monitor.Provider, monitor.ChannelID, monitor.GroupID)
	}
	if strings.TrimSpace(monitor.Endpoint) == "" {
		return ErrChannelMonitorInvalidEndpoint
	}
	if strings.TrimSpace(monitor.APIKey) == "" {
		return ErrChannelMonitorMissingAPIKey
	}
	return nil
}

func validatePassiveTargetIDs(channelID, groupID *int64) error {
	if channelID == nil && groupID == nil {
		return ErrChannelMonitorMissingTarget
	}
	if channelID != nil && groupID != nil {
		return ErrChannelMonitorInvalidTarget
	}
	if (channelID != nil && *channelID <= 0) || (groupID != nil && *groupID <= 0) {
		return ErrChannelMonitorMissingTarget
	}
	return nil
}

func (s *ChannelMonitorService) validatePassiveTarget(
	ctx context.Context,
	mode, provider string,
	channelID, groupID *int64,
) error {
	if defaultMonitorMode(mode) != MonitorModePassive {
		return nil
	}
	if err := validatePassiveTargetIDs(channelID, groupID); err != nil {
		return err
	}
	if channelID != nil {
		if s.channelRepo == nil {
			return nil
		}
		_, err := s.channelRepo.GetByID(ctx, *channelID)
		return err
	}
	if s.groupRepo == nil {
		return nil
	}
	group, err := s.groupRepo.GetByID(ctx, *groupID)
	if err != nil {
		return err
	}
	if group == nil {
		return ErrGroupNotFound
	}
	if !strings.EqualFold(group.Platform, provider) {
		return ErrChannelMonitorTargetProviderMismatch
	}
	return nil
}

// applyMonitorAdvancedUpdate 处理自定义请求快照相关字段，从 applyMonitorUpdate 拆出避免过长。
func applyMonitorAdvancedUpdate(existing *ChannelMonitor, p ChannelMonitorUpdateParams, providerChanged bool) error {
	if p.ClearTemplate {
		existing.TemplateID = nil
	} else if p.TemplateID != nil {
		id := *p.TemplateID
		existing.TemplateID = &id
	}
	if p.ExtraHeaders != nil {
		if err := validateExtraHeaders(*p.ExtraHeaders); err != nil {
			return err
		}
		existing.ExtraHeaders = emptyHeadersIfNil(*p.ExtraHeaders)
	}
	if p.StreamEnabled != nil {
		existing.StreamEnabled = *p.StreamEnabled
	}
	newAPIMode := defaultAPIModeForProvider(existing.Provider, existing.APIMode)
	if p.APIMode != nil {
		newAPIMode = defaultAPIModeForProvider(existing.Provider, *p.APIMode)
	} else if providerChanged {
		newAPIMode = defaultAPIModeForProvider(existing.Provider, "")
	}
	if err := validateAPIMode(existing.Provider, newAPIMode); err != nil {
		return err
	}
	// BodyOverrideMode / BodyOverride 联合校验，和模板一致。
	newMode := existing.BodyOverrideMode
	newBody := existing.BodyOverride
	if p.BodyOverrideMode != nil {
		newMode = *p.BodyOverrideMode
	}
	if p.BodyOverride != nil {
		newBody = *p.BodyOverride
	}
	if providerChanged || p.APIMode != nil || p.BodyOverrideMode != nil || p.BodyOverride != nil {
		if err := validateBodyModeForProtocol(existing.Provider, newAPIMode, newMode, newBody); err != nil {
			return err
		}
		existing.BodyOverrideMode = defaultBodyMode(newMode)
		existing.BodyOverride = newBody
	}
	existing.APIMode = newAPIMode
	return nil
}
