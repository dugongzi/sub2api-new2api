package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"strconv"
	"strings"
	"time"

	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/logger"
	"github.com/gin-gonic/gin"
)

// CyberSessionBlockStore preserves the existing explicit-session store API.
// Transcript support is an optional extension so existing decorators and test
// doubles retain their historical block behavior.
type CyberSessionBlockStore interface {
	SetCyberSessionBlocked(ctx context.Context, key string, ttl time.Duration) error
	IsCyberSessionBlocked(ctx context.Context, key string) (bool, error)
}

// CyberSessionBlockPlanStore adds transcript-prefix persistence and lookup.
type CyberSessionBlockPlanStore interface {
	SetCyberSessionBlockPlan(ctx context.Context, block CyberSessionBlock, ttl time.Duration) error
	CyberSessionTranscriptLengths(ctx context.Context, apiKeyID int64, scopeKey string) ([]int, error)
	FindCyberSessionBlocked(ctx context.Context, keys []string) (string, error)
}

// CyberSessionBlock is one cyber_policy hit to persist. Keys are exact block
// keys; TranscriptLengths records the history length of each transcript key
// among them and, like ScopeKey, is only meaningful for transcript matching.
type CyberSessionBlock struct {
	APIKeyID          int64
	ExplicitKey       string
	ScopeKey          string
	Keys              []string
	TranscriptLengths []int
}

// CyberSessionExplicitBlockKey returns an inexpensive exact key when the
// client supplies a stable session signal.
func CyberSessionExplicitBlockKey(apiKeyID int64, c *gin.Context, body []byte) string {
	return hashCyberSessionBlockKey(apiKeyID, explicitOpenAISessionID(c, body))
}

// CyberSessionBlockKey is retained as the historical public name for the
// explicit-session key. It never includes transcript content.
func CyberSessionBlockKey(apiKeyID int64, c *gin.Context, body []byte) string {
	return CyberSessionExplicitBlockKey(apiKeyID, c, body)
}

// CyberSessionScopeKey is a coarse, non-blocking fingerprint used only to
// avoid transcript parsing and MGET for sources that never produced a hit.
func CyberSessionScopeKey(apiKeyID int64, clientIP, userAgent string) string {
	if apiKeyID <= 0 {
		return ""
	}
	raw := "cyber-scope:v1|api_key=" + strconv.FormatInt(apiKeyID, 10) +
		"|ip=" + strings.TrimSpace(clientIP) +
		"|ua=" + NormalizeSessionUserAgent(userAgent)
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

func hashCyberSessionBlockKey(apiKeyID int64, raw string) string {
	if raw == "" {
		return ""
	}
	isolated := isolateOpenAISessionID(apiKeyID, raw)
	sum := sha256.Sum256([]byte(isolated))
	return hex.EncodeToString(sum[:])
}

// cyberSessionBlockStore probes the cache for the cyber block capability.
// Decorators around gatewayCache must preserve CyberSessionBlockStore or the
// protective feature intentionally fails open.
func (s *OpenAIGatewayService) cyberSessionBlockStore() CyberSessionBlockStore {
	if s == nil || s.cache == nil {
		return nil
	}
	store, ok := s.cache.(CyberSessionBlockStore)
	if !ok {
		return nil
	}
	return store
}

// CyberSessionBlockRuntime returns (enabled, TTL). The switch defaults off.
func (s *OpenAIGatewayService) CyberSessionBlockRuntime(ctx context.Context) (bool, time.Duration) {
	if s == nil || s.settingService == nil {
		return false, time.Hour
	}
	return s.settingService.GetCyberSessionBlockRuntime(ctx)
}

// MarkCyberSessionBlocked preserves the original explicit-session write path.
// Disabled/unavailable storage is fail-open.
func (s *OpenAIGatewayService) MarkCyberSessionBlocked(ctx context.Context, key string) {
	if key == "" {
		return
	}
	enabled, ttl := s.CyberSessionBlockRuntime(ctx)
	if !enabled {
		return
	}
	store := s.cyberSessionBlockStore()
	if store == nil {
		return
	}
	if err := store.SetCyberSessionBlocked(ctx, key, ttl); err != nil {
		logger.LegacyPrintf("service.openai_gateway", "cyber session block write failed: err=%v", err)
	}
}

// MarkCyberSessionBlockPlan stores the W transcript extension when available.
// Legacy stores receive only the explicit key, preserving their old behavior.
func (s *OpenAIGatewayService) MarkCyberSessionBlockPlan(ctx context.Context, block CyberSessionBlock) {
	if s == nil || len(block.Keys) == 0 {
		return
	}
	enabled, ttl := s.CyberSessionBlockRuntime(ctx)
	if !enabled {
		return
	}
	if store, ok := s.cache.(CyberSessionBlockPlanStore); ok {
		if err := store.SetCyberSessionBlockPlan(ctx, block, ttl); err != nil {
			logger.LegacyPrintf("service.openai_gateway", "cyber transcript block write failed: err=%v", err)
		}
		return
	}
	if explicitKey := firstCyberSessionExplicitBlockKey(block); explicitKey != "" {
		s.MarkCyberSessionBlocked(ctx, explicitKey)
	}
}

func firstCyberSessionExplicitBlockKey(block CyberSessionBlock) string {
	if len(block.Keys) == 0 {
		return ""
	}
	return block.ExplicitKey
}

// FindCyberSessionBlockedForRequest applies explicit-first lookup followed by
// scope-gated transcript matching. All failures remain fail-open.
func (s *OpenAIGatewayService) FindCyberSessionBlockedForRequest(ctx context.Context, apiKeyID int64, c *gin.Context, body []byte, clientIP, userAgent string) string {
	enabled, _ := s.CyberSessionBlockRuntime(ctx)
	if !enabled {
		return ""
	}
	store := s.cyberSessionBlockStore()
	if store == nil {
		return ""
	}
	if explicitKey := CyberSessionExplicitBlockKey(apiKeyID, c, body); explicitKey != "" {
		blocked, err := store.IsCyberSessionBlocked(ctx, explicitKey)
		if err != nil {
			logger.LegacyPrintf("service.openai_gateway", "cyber explicit session read failed: err=%v", err)
			return ""
		}
		if blocked {
			return explicitKey
		}
	}
	planStore, ok := s.cache.(CyberSessionBlockPlanStore)
	if !ok {
		return ""
	}
	lengths, err := planStore.CyberSessionTranscriptLengths(ctx, apiKeyID, CyberSessionScopeKey(apiKeyID, clientIP, userAgent))
	if err != nil {
		logger.LegacyPrintf("service.openai_gateway", "cyber session scope read failed: err=%v", err)
		return ""
	}
	// Recompute only recorded prefix lengths: appended history still matches,
	// while unrelated long conversations cannot be rejected by length alone.
	keys := cyberSessionTranscriptKeysAt(apiKeyID, body, lengths)
	if len(keys) == 0 {
		return ""
	}
	key, err := planStore.FindCyberSessionBlocked(ctx, keys)
	if err != nil {
		logger.LegacyPrintf("service.openai_gateway", "cyber session block batch read failed: err=%v", err)
		return ""
	}
	return key
}

// IsCyberSessionBlocked preserves the old single-key helper for callers and
// tests that only need explicit-session admission. Transcript-aware callers
// use FindCyberSessionBlockedForRequest instead.
func (s *OpenAIGatewayService) IsCyberSessionBlocked(ctx context.Context, key string) bool {
	if key == "" {
		return false
	}
	enabled, _ := s.CyberSessionBlockRuntime(ctx)
	if !enabled {
		return false
	}
	store := s.cyberSessionBlockStore()
	if store == nil {
		return false
	}
	blocked, err := store.IsCyberSessionBlocked(ctx, key)
	if err != nil {
		logger.LegacyPrintf("service.openai_gateway", "cyber session block read failed: err=%v", err)
		return false
	}
	return blocked
}
