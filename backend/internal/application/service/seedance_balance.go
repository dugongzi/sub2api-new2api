package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

// Seedance uses an output-token estimate at submission and Ark's measured tokens at capture.
func (s *OpenAIGatewayService) ReserveSeedanceBalance(ctx context.Context, key *APIKey, userID int64, req InflightEstimateRequest) (*BalanceHoldRecord, error) {
	if s.videoBalanceRepository() == nil || key == nil || key.User == nil || key.User.ID != userID || key.UserID != userID || userID <= 0 {
		return nil, ErrBalanceHoldFailed
	}
	amount, priced := s.EstimateInflightReservation(ctx, key, req)
	if !priced {
		return nil, ErrBalanceHoldFailed.WithCause(fmt.Errorf("missing token price for %s", req.Model))
	}
	now := time.Now()
	record, err := s.videoBalanceRepository().ReserveVideoBalance(ctx, &BalanceHoldRecord{
		HoldKey: uuid.NewString(), UserID: userID, APIKeyID: key.ID, GroupID: derefGroupID(key.GroupID),
		Model: req.Model, BillingMode: string(BillingModeToken),
		HoldAmount: QuantizeUsageBillingAmount(amount), Currency: videoBalanceHoldCurrency,
		ExpiresAt: now.Add(grokVideoPendingBillingTTL(s.cfg)),
	})
	if err == nil {
		s.invalidateMultimodalVideoBalanceCache(ctx, userID)
	}
	return record, err
}

// A durable row takes precedence over a sticky cache binding, even after release.
func (s *OpenAIGatewayService) SeedanceBalanceHold(ctx context.Context, key *APIKey, userID int64, taskID string) (*BalanceHoldRecord, error) {
	repo := s.videoBalanceRepository()
	if repo == nil {
		return nil, nil
	}
	record, err := repo.GetBalanceHoldByUpstreamRequestID(ctx, taskID)
	if err != nil || record == nil {
		return nil, err
	}
	if key == nil || !strings.HasPrefix(taskID, "seedance:") || record.BillingMode != string(BillingModeToken) || record.UserID != userID || key.UserID != userID || record.APIKeyID != key.ID || record.GroupID != derefGroupID(key.GroupID) {
		return nil, ErrBalanceHoldNotFound
	}
	return record, nil
}

func (s *OpenAIGatewayService) captureSeedanceUsage(ctx context.Context, hold *BalanceHoldRecord, log *UsageLog, p *postUsageBillingParams) error {
	cmd := buildUsageBillingCommand(log.RequestID, log, p)
	if cmd == nil || hold.UserID != cmd.UserID || hold.APIKeyID != cmd.APIKeyID || hold.AccountID != cmd.AccountID || hold.GroupID != cmd.GroupID || p.IsSubscriptionBill {
		return ErrBalanceHoldFailed
	}
	cmd.BalanceCost = 0 // The repository captures the hold and charges any excess atomically.
	if s.billingCacheService != nil && s.billingCacheService.HasUserPlatformQuotaLimit(ctx, cmd.UserID, p.Platform) {
		cmd.QuotaPlatform, cmd.UserPlatformQuotaCost = p.Platform, log.ActualCost
	}
	result, err := s.videoBalanceRepository().CaptureVideoBalance(ctx, &VideoBalanceCapture{HoldKey: hold.HoldKey, Billing: cmd, UsageLog: log})
	if err != nil {
		return err
	}
	if result.Billing.Applied {
		s.invalidateMultimodalVideoBalanceCache(ctx, cmd.UserID)
		if s.billingCacheService != nil {
			_ = s.billingCacheService.InvalidateAPIKeyRateLimit(ctx, cmd.APIKeyID)
			if cmd.UserPlatformQuotaCost > 0 {
				s.billingCacheService.IncrementDurableUserPlatformQuotaUsage(cmd.UserID, p.Platform, cmd.UserPlatformQuotaCost)
			}
		}
		if s.deferredService != nil {
			s.deferredService.ScheduleLastUsedUpdate(cmd.AccountID)
		}
	}
	return nil
}

func (pending *GrokVideoPendingBilling) SeedanceUsage(result *OpenAIForwardResult, taskID string) *OpenAIForwardResult {
	merged := *result
	merged.Model = pending.Model
	merged.BillingModel = firstUsageBillingModel([]string{pending.BillingModel, pending.Model})
	merged.UpstreamModel = firstUsageBillingModel([]string{pending.UpstreamModel, result.UpstreamModel})
	merged.RequestID = StableGrokVideoBillingRequestID(taskID)
	merged.ResponseID = taskID
	merged.Duration = GrokVideoE2EDuration(pending.CreatedAt, time.Now())
	return &merged
}

func (s *OpenAIGatewayService) BindSeedanceTask(ctx context.Context, key *APIKey, hold *BalanceHoldRecord, accountID int64, taskID string, pending GrokVideoPendingBilling) error {
	if hold != nil {
		if hold.APIKeyID != key.ID || hold.UserID != key.UserID || hold.GroupID != derefGroupID(key.GroupID) {
			return ErrBalanceHoldNotFound
		}
		if err := s.BindMultimodalVideoBalanceUpstream(ctx, hold, accountID, taskID); err != nil {
			return err
		}
	} else if err := s.BindGrokMediaVideoRequestAccount(ctx, key.GroupID, taskID, key.UserID, key.ID, accountID); err != nil {
		return err
	}
	err := s.StoreGrokVideoPendingBilling(ctx, taskID, key.UserID, key.ID, pending)
	if err != nil && hold != nil {
		releaseCtx, cancel := detachedBillingContext(ctx)
		defer cancel()
		return errors.Join(err, s.ReleaseMultimodalVideoBalance(releaseCtx, hold))
	}
	return err
}

// SettleSeedanceHold runs before delivering terminal status. A confirmed cache miss
// cannot price Ark tokens. A cache read error leaves the hold intact for retry.
func (s *OpenAIGatewayService) SettleSeedanceHold(ctx context.Context, hold *BalanceHoldRecord, input *OpenAIRecordUsageInput) error {
	if input == nil || input.APIKey == nil || input.Account == nil || input.User == nil || input.Result == nil || hold == nil {
		return ErrBalanceHoldNotFound
	}
	key, result := input.APIKey, input.Result
	if key.UserID != hold.UserID || input.User.ID != hold.UserID || key.ID != hold.APIKeyID || derefGroupID(key.GroupID) != hold.GroupID || input.Account.ID != hold.AccountID || result.ResponseID != hold.UpstreamRequestID {
		return ErrBalanceHoldNotFound
	}
	if hold.Status != BalanceHoldStatusPending {
		return nil
	}
	if IsSeedanceNonBillableTerminalStatus(result.SeedanceTaskStatus) {
		if err := s.ReleaseMultimodalVideoBalance(ctx, hold); err != nil {
			return err
		}
		return s.DiscardGrokVideoPendingBilling(ctx, result.ResponseID, key.UserID, key.ID)
	}
	if result.SeedanceTaskStatus != "succeeded" {
		return nil
	}
	pending, err := s.LoadGrokVideoPendingBilling(ctx, result.ResponseID, key.UserID, key.ID)
	if err != nil {
		return err
	}
	if pending == nil {
		return s.ReleaseMultimodalVideoBalance(ctx, hold)
	}
	if result.Usage.OutputTokens <= 0 {
		return nil
	}
	input.Result = pending.SeedanceUsage(result, result.ResponseID)
	input.OriginalModel = pending.OriginalModel
	input.ChannelMappedModel = pending.Model
	input.seedanceHold = hold
	return s.RecordUsage(ctx, input)
}
