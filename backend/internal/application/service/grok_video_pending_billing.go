package service

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/DR-lin-eng/sub2api-no2api/internal/platform/config"
)

const (
	grokVideoPendingBillingTTLDefault = 24 * time.Hour
	grokVideoBilledClaimTTLDefault    = 48 * time.Hour
)

// GrokVideoPendingBilling snapshots create-time billing data until an async
// video task completes. Seedance uses this same structure and idempotency path.
type GrokVideoPendingBilling struct {
	Model                string `json:"model"`
	BillingModel         string `json:"billing_model,omitempty"`
	UpstreamModel        string `json:"upstream_model,omitempty"`
	VideoResolution      string `json:"video_resolution,omitempty"`
	VideoDurationSeconds int    `json:"video_duration_seconds,omitempty"`
	OriginalModel        string `json:"original_model,omitempty"`
	CreatedAt            string `json:"created_at,omitempty"`
}

func GrokVideoPendingCreatedAtNow() string {
	return time.Now().UTC().Format(time.RFC3339Nano)
}

func GrokVideoE2EDuration(createdAt string, discoveredAt time.Time) time.Duration {
	createdAt = strings.TrimSpace(createdAt)
	if createdAt == "" {
		return 0
	}
	if discoveredAt.IsZero() {
		discoveredAt = time.Now()
	}
	created, err := time.Parse(time.RFC3339Nano, createdAt)
	if err != nil {
		created, err = time.Parse(time.RFC3339, createdAt)
		if err != nil {
			return 0
		}
	}
	duration := discoveredAt.Sub(created)
	if duration < 0 {
		return 0
	}
	return duration
}

func grokVideoPendingBillingKey(requestID string, userID, apiKeyID int64) string {
	requestID = strings.TrimSpace(requestID)
	if requestID == "" || userID <= 0 || apiKeyID <= 0 {
		return ""
	}
	return fmt.Sprintf("%d:%d:%s", userID, apiKeyID, requestID)
}

func grokVideoPendingBillingTTL(_ *config.Config) time.Duration {
	return grokVideoPendingBillingTTLDefault
}

func grokVideoBilledClaimTTL(_ *config.Config) time.Duration {
	return grokVideoBilledClaimTTLDefault
}

func (s *OpenAIGatewayService) grokVideoBillingCache() (GrokVideoBillingCache, error) {
	if s == nil || s.cache == nil {
		return nil, fmt.Errorf("grok video billing cache is unavailable")
	}
	cache, ok := s.cache.(GrokVideoBillingCache)
	if !ok {
		return nil, fmt.Errorf("grok video billing cache is unavailable")
	}
	return cache, nil
}

func (s *OpenAIGatewayService) StoreGrokVideoPendingBilling(
	ctx context.Context,
	requestID string,
	userID, apiKeyID int64,
	pending GrokVideoPendingBilling,
) error {
	cache, err := s.grokVideoBillingCache()
	if err != nil {
		return err
	}
	key := grokVideoPendingBillingKey(requestID, userID, apiKeyID)
	if key == "" {
		return fmt.Errorf("grok video pending billing key is invalid")
	}
	pending.Model = strings.TrimSpace(pending.Model)
	pending.BillingModel = strings.TrimSpace(pending.BillingModel)
	pending.UpstreamModel = strings.TrimSpace(pending.UpstreamModel)
	pending.OriginalModel = strings.TrimSpace(pending.OriginalModel)
	if pending.VideoResolution != "" {
		pending.VideoResolution = NormalizeVideoBillingResolutionOrDefault(pending.VideoResolution)
	}
	if pending.VideoDurationSeconds > 0 {
		pending.VideoDurationSeconds = NormalizeVideoBillingDurationSecondsOrDefault(pending.VideoDurationSeconds)
	}
	if strings.TrimSpace(pending.CreatedAt) == "" {
		pending.CreatedAt = GrokVideoPendingCreatedAtNow()
	} else {
		pending.CreatedAt = strings.TrimSpace(pending.CreatedAt)
	}
	payload, err := json.Marshal(pending)
	if err != nil {
		return err
	}
	return cache.SetGrokVideoPendingBilling(ctx, key, payload, grokVideoPendingBillingTTL(s.cfg))
}

// A missing Redis value is a normal cache miss: callers fail closed and do not
// charge using incomplete status data.
func (s *OpenAIGatewayService) LoadGrokVideoPendingBilling(
	ctx context.Context,
	requestID string,
	userID, apiKeyID int64,
) (*GrokVideoPendingBilling, error) {
	cache, err := s.grokVideoBillingCache()
	if err != nil {
		return nil, err
	}
	key := grokVideoPendingBillingKey(requestID, userID, apiKeyID)
	if key == "" {
		return nil, fmt.Errorf("grok video pending billing key is invalid")
	}
	payload, err := cache.GetGrokVideoPendingBilling(ctx, key)
	if err != nil || len(payload) == 0 {
		return nil, err
	}
	var pending GrokVideoPendingBilling
	if err := json.Unmarshal(payload, &pending); err != nil {
		return nil, err
	}
	return &pending, nil
}

// DiscardGrokVideoPendingBilling removes the create snapshot for a terminal
// non-billable task. It does not touch the separate billed claim key.
func (s *OpenAIGatewayService) DiscardGrokVideoPendingBilling(ctx context.Context, requestID string, userID, apiKeyID int64) error {
	cache, err := s.grokVideoBillingCache()
	if err != nil {
		return err
	}
	key := grokVideoPendingBillingKey(requestID, userID, apiKeyID)
	if key == "" {
		return fmt.Errorf("grok video pending billing key is invalid")
	}
	return cache.DeleteGrokVideoPendingBilling(ctx, key)
}

// ClaimGrokVideoBilling grants one poller the right to record completion usage.
func (s *OpenAIGatewayService) ClaimGrokVideoBilling(ctx context.Context, requestID string, userID, apiKeyID int64) (bool, error) {
	cache, err := s.grokVideoBillingCache()
	if err != nil {
		return false, err
	}
	key := grokVideoPendingBillingKey(requestID, userID, apiKeyID)
	if key == "" {
		return false, fmt.Errorf("grok video billing claim key is invalid")
	}
	return cache.ClaimGrokVideoBilled(ctx, key, grokVideoBilledClaimTTL(s.cfg))
}

// ReleaseGrokVideoBilling permits a later poll to retry after durable usage
// recording fails.
func (s *OpenAIGatewayService) ReleaseGrokVideoBilling(ctx context.Context, requestID string, userID, apiKeyID int64) error {
	cache, err := s.grokVideoBillingCache()
	if err != nil {
		return err
	}
	key := grokVideoPendingBillingKey(requestID, userID, apiKeyID)
	if key == "" {
		return fmt.Errorf("grok video billing claim key is invalid")
	}
	return cache.ReleaseGrokVideoBilled(ctx, key)
}

func StableGrokVideoBillingRequestID(taskRequestID string) string {
	taskRequestID = strings.TrimSpace(taskRequestID)
	if taskRequestID == "" {
		return ""
	}
	if strings.HasPrefix(taskRequestID, "grok-video:") {
		return taskRequestID
	}
	return "grok-video:" + taskRequestID
}
