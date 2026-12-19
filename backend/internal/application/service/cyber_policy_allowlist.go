// Source: W 6a69dd051 (risk control user allowlist).
package service

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"unicode"
)

// ContentModerationModeCyberLogOnly keeps upstream cyber-policy evidence
// without applying account penalties or notifications.
const ContentModerationModeCyberLogOnly = "cyber_log_only"

// ContentModerationModeRiskControlLogOnly keeps moderation evidence while
// allowing the request and excluding it from local penalties.
const ContentModerationModeRiskControlLogOnly = "risk_control_log_only"

// ParseCyberPolicyUserAllowlist parses positive platform user IDs separated
// by commas or whitespace. Invalid input rejects the entire privileged list.
func ParseCyberPolicyUserAllowlist(raw string) (map[int64]struct{}, error) {
	if len(raw) > 16384 {
		return nil, fmt.Errorf("cyber_policy_user_allowlist must not exceed 16384 bytes")
	}
	ids := make(map[int64]struct{})
	for _, field := range strings.FieldsFunc(raw, func(r rune) bool { return r == ',' || unicode.IsSpace(r) }) {
		id, err := strconv.ParseInt(field, 10, 64)
		if err != nil || id <= 0 {
			return nil, fmt.Errorf("cyber_policy_user_allowlist must contain positive user IDs separated by commas or whitespace")
		}
		ids[id] = struct{}{}
	}
	return ids, nil
}

func (s *SettingService) IsCyberPolicyUserAllowlisted(ctx context.Context, userID int64) bool {
	if s == nil || s.settingRepo == nil || userID <= 0 {
		return false
	}
	s.GetCyberSessionBlockRuntime(ctx)
	if cached, ok := s.cyberSessionBlockRuntimeCache.Load().(*cachedCyberSessionBlockRuntime); ok && cached != nil {
		_, allowed := cached.allowlistedUsers[userID]
		return allowed
	}
	return false
}

func (s *OpenAIGatewayService) CyberPolicyLogOnly(ctx context.Context, apiKey *APIKey) bool {
	if s == nil || s.settingService == nil || apiKey == nil {
		return false
	}
	userID := apiKey.UserID
	if userID <= 0 && apiKey.User != nil {
		userID = apiKey.User.ID
	}
	return s.settingService.IsCyberPolicyUserAllowlisted(ctx, userID)
}
