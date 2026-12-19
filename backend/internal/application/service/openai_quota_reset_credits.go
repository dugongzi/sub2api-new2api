package service

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	infraerrors "github.com/DR-lin-eng/sub2api-no2api/internal/shared/errors"
)

const openAIQuotaResetCreditsKey = "codex_reset_credit_snapshot"

const openAIQuotaCreditsKey = "codex_credits_snapshot"

// Project only the balance fields used by the quota card. Keep the live quota
// payload compatible with other consumers of the raw upstream credits object.
type openAIDisplayCredits struct {
	HasCredits bool    `json:"has_credits"`
	Unlimited  bool    `json:"unlimited"`
	Balance    *string `json:"balance"`
}
type openAICreditsSnapshot struct {
	Credits   *openAIDisplayCredits `json:"credits"`
	FetchedAt int64                 `json:"fetched_at"`
}

func creditsSnapshotFromUsage(usage *OpenAIQuotaUsage) (openAICreditsSnapshot, error) {
	if usage == nil {
		return openAICreditsSnapshot{}, infraerrors.New(http.StatusBadGateway, "OPENAI_QUOTA_EMPTY_USAGE", "openai quota query returned an empty result")
	}
	snapshot := openAICreditsSnapshot{FetchedAt: usage.FetchedAt}
	if len(usage.Credits) != 0 && !bytes.Equal(bytes.TrimSpace(usage.Credits), []byte("null")) {
		var raw struct {
			HasCredits *bool           `json:"has_credits"`
			Unlimited  bool            `json:"unlimited"`
			Balance    json.RawMessage `json:"balance"`
		}
		if err := json.Unmarshal(usage.Credits, &raw); err != nil || raw.HasCredits == nil {
			return snapshot, infraerrors.New(http.StatusBadGateway, "OPENAI_QUOTA_INVALID_CREDITS", "invalid Codex credit balance")
		}
		credits := &openAIDisplayCredits{HasCredits: *raw.HasCredits, Unlimited: raw.Unlimited}
		if len(raw.Balance) > 0 && string(raw.Balance) != "null" {
			var text string
			if json.Unmarshal(raw.Balance, &text) != nil {
				var n json.Number
				if json.Unmarshal(raw.Balance, &n) != nil {
					return snapshot, infraerrors.New(http.StatusBadGateway, "OPENAI_QUOTA_INVALID_CREDITS", "invalid Codex credit balance")
				}
				text = n.String()
			}
			if len(text) > 64 {
				return snapshot, infraerrors.New(http.StatusBadGateway, "OPENAI_QUOTA_INVALID_CREDITS", "invalid Codex credit balance")
			}
			credits.Balance = &text
		}
		snapshot.Credits = credits
	}
	return snapshot, nil
}
func (s *OpenAIQuotaService) CacheCreditsSnapshot(ctx context.Context, accountID int64, usage *OpenAIQuotaUsage) error {
	if err := scopedAccountIDAccess(ctx, s.accountRepo, accountID, scopedAccountOperation(ctx, "openai.quota.read"), true); err != nil {
		return err
	}
	snapshot, err := creditsSnapshotFromUsage(usage)
	if err != nil {
		return err
	}
	return s.accountRepo.UpdateExtra(ctx, accountID, map[string]any{openAIQuotaCreditsKey: snapshot})
}

// CacheResetCreditsSnapshot persists a complete display snapshot after an
// explicit admin refresh. Positive counts without expiration details are not
// cacheable because readers would have no safe way to expire them.
func (s *OpenAIQuotaService) CacheResetCreditsSnapshot(ctx context.Context, accountID int64, credits *OpenAIRateLimitResetCredits) error {
	if err := scopedAccountIDAccess(ctx, s.accountRepo, accountID, scopedAccountOperation(ctx, "openai.quota.read"), true); err != nil {
		return err
	}
	if credits == nil || (credits.AvailableCount > 0 && len(credits.Credits) == 0) {
		return infraerrors.New(
			http.StatusBadGateway,
			"OPENAI_QUOTA_RESET_CREDITS_REFRESH_FAILED",
			"failed to refresh reset-credit expiration details; cached data was preserved",
		)
	}
	if err := s.accountRepo.UpdateExtra(ctx, accountID, map[string]any{
		openAIQuotaResetCreditsKey: credits,
	}); err != nil {
		return infraerrors.New(
			http.StatusInternalServerError,
			"OPENAI_QUOTA_CACHE_WRITE_FAILED",
			"failed to cache reset-credit details",
		).WithCause(err)
	}
	return nil
}

// CachePostResetSnapshot 持久化消费后观测到的额度窗口与重置卡快照。手动与自动
// 用卡共用该入口，避免两条路径在失败语义上逐渐分叉。
func (s *OpenAIQuotaService) CachePostResetSnapshot(ctx context.Context, accountID int64, usage *OpenAIQuotaUsage) error {
	if err := scopedAccountIDAccess(ctx, s.accountRepo, accountID, scopedAccountOperation(ctx, "openai.quota.reset"), true); err != nil {
		return err
	}
	if usage == nil {
		return s.CacheResetCreditsSnapshot(ctx, accountID, nil)
	}
	if err := scopedAccountIDAccess(ctx, s.accountRepo, accountID, scopedAccountOperation(ctx, "openai.quota.read"), true); err != nil {
		return err
	}
	credits := usage.RateLimitResetCredits
	if credits == nil || (credits.AvailableCount > 0 && len(credits.Credits) == 0) {
		return infraerrors.New(
			http.StatusBadGateway,
			"OPENAI_QUOTA_RESET_CREDITS_REFRESH_FAILED",
			"failed to refresh reset-credit expiration details; cached data was preserved",
		)
	}
	updates := buildOpenAIAutoResetUsageUpdates(usage, time.Now())
	if updates == nil {
		updates = make(map[string]any, 1)
	}
	balance, err := creditsSnapshotFromUsage(usage)
	if err != nil {
		return err
	}
	rateLimits, err := quotaRateLimitCacheValue(usage)
	if err != nil {
		return err
	}
	updates[openAIQuotaCreditsKey] = balance
	updates[openAIQuotaRateLimitSnapshotKey] = rateLimits
	updates[openAIQuotaResetCreditsKey] = credits
	if err := s.accountRepo.UpdateExtra(ctx, accountID, updates); err != nil {
		return infraerrors.New(
			http.StatusInternalServerError,
			"OPENAI_QUOTA_CACHE_WRITE_FAILED",
			"failed to cache post-reset snapshot",
		).WithCause(err)
	}
	return nil
}

type openAIRateLimitResetCreditDetailPayload struct {
	ID             string `json:"id,omitempty"`
	CreditID       string `json:"credit_id,omitempty"`
	CreditIDCamel  string `json:"creditId,omitempty"`
	ExpiresAt      string `json:"expires_at,omitempty"`
	ExpiresAtCamel string `json:"expiresAt,omitempty"`
	ResetType      string `json:"reset_type,omitempty"`
	ResetTypeCamel string `json:"resetType,omitempty"`
	Status         string `json:"status,omitempty"`
}

type openAIRateLimitResetCreditDetailsPayload struct {
	AvailableCount        json.RawMessage `json:"available_count,omitempty"`
	AvailableCountCamel   json.RawMessage `json:"availableCount,omitempty"`
	Credits               json.RawMessage `json:"credits,omitempty"`
	RateLimitResetCredits json.RawMessage `json:"rate_limit_reset_credits,omitempty"`
	Items                 json.RawMessage `json:"items,omitempty"`
	Data                  json.RawMessage `json:"data,omitempty"`
}

type openAIRateLimitResetCreditDetails struct {
	AvailableCount       *int
	AvailableCreditCount int
	CreditListPresent    bool
	Credits              []OpenAIRateLimitResetCreditDetail
	AutoResetCandidates  []openAIAutoResetCreditCandidate
}

// openAIAutoResetCreditCandidate 仅在服务内部流转。上游卡 ID 不进入 API DTO、
// 账号 extra 或日志，避免管理端响应扩大敏感标识暴露面。
type openAIAutoResetCreditCandidate struct {
	ID        string
	ExpiresAt string
}

func parseOpenAIRateLimitResetCreditDetails(body []byte) (openAIRateLimitResetCreditDetails, error) {
	trimmed := bytes.TrimSpace(body)
	if len(trimmed) == 0 {
		return openAIRateLimitResetCreditDetails{}, nil
	}

	var rawCredits []*openAIRateLimitResetCreditDetailPayload
	var availableCount *int
	var creditListPresent bool
	if trimmed[0] == '[' {
		if err := json.Unmarshal(trimmed, &rawCredits); err != nil {
			return openAIRateLimitResetCreditDetails{}, err
		}
		creditListPresent = true
	} else {
		var payload openAIRateLimitResetCreditDetailsPayload
		if err := json.Unmarshal(trimmed, &payload); err != nil {
			return openAIRateLimitResetCreditDetails{}, err
		}
		availableCount = parseOpenAIResetCreditAvailableCount(payload.AvailableCount, payload.AvailableCountCamel)
		var err error
		rawCredits, creditListPresent, err = firstPresentResetCreditPayload(
			payload.Credits,
			payload.RateLimitResetCredits,
			payload.Items,
			payload.Data,
		)
		if err != nil {
			return openAIRateLimitResetCreditDetails{AvailableCount: availableCount}, err
		}
	}

	credits := make([]OpenAIRateLimitResetCreditDetail, 0, len(rawCredits))
	autoResetCandidates := make([]openAIAutoResetCreditCandidate, 0, len(rawCredits))
	availableCreditCount := 0
	for _, raw := range rawCredits {
		if raw == nil {
			continue
		}
		resetType := strings.TrimSpace(raw.ResetType)
		if resetType == "" {
			resetType = strings.TrimSpace(raw.ResetTypeCamel)
		}
		if resetType != "" && !strings.EqualFold(resetType, "codex_rate_limits") {
			continue
		}
		if status := strings.TrimSpace(raw.Status); status != "" && !strings.EqualFold(status, "available") {
			continue
		}
		availableCreditCount++
		expiresAt := strings.TrimSpace(raw.ExpiresAt)
		if expiresAt == "" {
			expiresAt = strings.TrimSpace(raw.ExpiresAtCamel)
		}
		if expiresAt == "" {
			continue
		}
		credits = append(credits, OpenAIRateLimitResetCreditDetail{ExpiresAt: expiresAt})
		creditID := strings.TrimSpace(raw.ID)
		if creditID == "" {
			creditID = strings.TrimSpace(raw.CreditID)
		}
		if creditID == "" {
			creditID = strings.TrimSpace(raw.CreditIDCamel)
		}
		autoResetCandidates = append(autoResetCandidates, openAIAutoResetCreditCandidate{
			ID:        creditID,
			ExpiresAt: expiresAt,
		})
	}
	return openAIRateLimitResetCreditDetails{
		AvailableCount:       availableCount,
		AvailableCreditCount: availableCreditCount,
		CreditListPresent:    creditListPresent,
		Credits:              credits,
		AutoResetCandidates:  autoResetCandidates,
	}, nil
}

func parseOpenAIResetCreditAvailableCount(values ...json.RawMessage) *int {
	for _, value := range values {
		trimmed := bytes.TrimSpace(value)
		if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
			continue
		}

		var count int
		if trimmed[0] == '"' {
			var text string
			if err := json.Unmarshal(trimmed, &text); err != nil {
				continue
			}
			parsed, err := strconv.Atoi(strings.TrimSpace(text))
			if err != nil {
				continue
			}
			count = parsed
		} else if err := json.Unmarshal(trimmed, &count); err != nil {
			continue
		}
		if count >= 0 {
			return &count
		}
	}
	return nil
}

func firstPresentResetCreditPayload(values ...json.RawMessage) ([]*openAIRateLimitResetCreditDetailPayload, bool, error) {
	for _, value := range values {
		trimmed := bytes.TrimSpace(value)
		if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
			continue
		}
		var credits []*openAIRateLimitResetCreditDetailPayload
		if err := json.Unmarshal(trimmed, &credits); err != nil {
			return nil, false, err
		}
		return credits, true, nil
	}
	return nil, false, nil
}
