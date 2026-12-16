package service

import (
	"context"
	"fmt"
	"time"
)

const ChannelMonitorCheckModeMetadataKey = "sub2api:check_mode"
const ChannelMonitorAccountIDMetadataKey = "sub2api:account_id"

func (s *ChannelMonitorService) validateLinkedQuotaAccount(ctx context.Context, provider, mode string, id *int64) error {
	if err := validateCheckMode(provider, mode); err != nil {
		return err
	}
	if !monitorCheckModeUsesQuota(defaultCheckMode(mode)) {
		return nil
	}
	if id == nil || *id <= 0 || s.quotaFetcher == nil {
		return fmt.Errorf("quota monitoring requires a linked account")
	}
	account, err := s.quotaFetcher.LoadAccount(ctx, *id)
	if err != nil || account == nil {
		return fmt.Errorf("linked account not found")
	}
	if account.Platform != provider {
		return fmt.Errorf("linked account provider mismatch")
	}
	return monitorAccountQuotaCapability(account)
}
func (s *ChannelMonitorService) runQuotaMonitorCheck(ctx context.Context, m *ChannelMonitor) ([]*CheckResult, error) {
	if m.AccountID == nil || s.quotaFetcher == nil {
		return nil, fmt.Errorf("quota monitoring requires a linked account")
	}
	snapshot := s.quotaFetcher.Fetch(ctx, *m.AccountID)
	now := time.Now()
	var results []*CheckResult
	if defaultCheckMode(m.CheckMode) == MonitorCheckModeQuota {
		results = []*CheckResult{deriveQuotaCheckResult(snapshot, m.PrimaryModel, now)}
	} else {
		results = s.runChecksConcurrent(ctx, m)
		quota := deriveQuotaCheckResult(snapshot, m.PrimaryModel, now)
		for _, r := range results {
			if r.Status == MonitorStatusOperational && quota.Status != MonitorStatusOperational {
				r.Status = quota.Status
				r.Message = quota.Message
			}
		}
	}
	for _, r := range results {
		r.Quota = snapshot
	}
	s.persistCheckResults(ctx, m, results)
	return results, nil
}
