package service

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"math/rand/v2"
	"net/url"
	"slices"
	"strings"
	"time"

	"golang.org/x/net/http/httpguts"
)

// EnrichState adds service-owned runtime configuration to an account-derived state.
func (s *OllamaCloudUsageService) EnrichState(state *OllamaCloudUsageState) {
	if state == nil {
		return
	}
	state.EncryptionKeyConfigured = s != nil && s.encryptionKeyConfigured
}

func OllamaCloudUsageStateFromAccount(account *Account) *OllamaCloudUsageState {
	state := &OllamaCloudUsageState{}
	if account == nil {
		return state
	}
	state.AccountID = account.ID
	// mode / monthly credit 在资格判定之前填充：不合格的 ollama_cloud 账号
	// （反代 base_url、oauth 类型）同样带着额度模式与原因码下发，供管理端
	// 解释「为什么没有窗口/余额」。GetOllamaCloudAccountMode 对非
	// ollama_cloud 平台返回空串，Mode 随 omitempty 留空。
	state.Mode = account.GetOllamaCloudAccountMode()
	if credit := account.GetCredentialAsFloat64("monthly_credit_usd"); credit > 0 {
		state.MonthlyCreditUSD = &credit
	}
	state.EligibleReason = ollamaCloudUsageEligibilityReason(account)
	state.Eligible = state.EligibleReason == ""
	if !state.Eligible {
		return state
	}
	state.Configured = ollamaCloudUsageConfigured(account)
	state.AutoRefreshEnabled = state.Configured && ollamaCloudUsageAutoRefreshEnabled(account)
	state.Snapshot = decodeOllamaCloudUsageSnapshot(account.Extra)
	return state
}

// isOllamaCloudUsagePlatform 移植自 W backend/internal/service/ollama_cloud_usage.go:1028。
func isOllamaCloudUsagePlatform(platform string) bool {
	return platform == PlatformOllamaCloud || slices.Contains(ollamaCloudUsageLegacyPlatforms, platform)
}

// ollamaCloudUsageEligibilityReason 返回账号进不了用量链路的具体原因（""
// 表示三条件全部通过）。IsOllamaCloudUsageAccount 与
// OllamaCloudUsageStateFromAccount 共用本判定，避免两份条件各自漂移。
func ollamaCloudUsageEligibilityReason(account *Account) string {
	if account == nil {
		return ""
	}
	if !isOllamaCloudUsagePlatform(account.Platform) {
		return ollamaCloudUsageIneligiblePlatform
	}
	if account.Type != AccountTypeAPIKey {
		return ollamaCloudUsageIneligibleAccountType
	}
	baseURL, _ := account.Credentials["base_url"].(string)
	if !isOllamaCloudBaseURL(baseURL) {
		return ollamaCloudUsageIneligibleBaseURL
	}
	return ""
}

// IsOllamaCloudUsageAccount 报告账号是否进入 Ollama Cloud 用量链路。三个条件
// 全部满足才为 true：
//   - 平台在白名单内（platform=ollama_cloud 或 legacy 宿主平台）；
//   - 类型为 apikey（用量身份复用账号的官方 API key，oauth 账号没有）；
//   - credentials.base_url 是官方 ollama.com host（严格 https、无多余
//     path/query，见 isOllamaCloudBaseURL）。
//
// platform=ollama_cloud 账号同样受 host 门禁约束：反代域名即使平台合规也是
// eligible=false——这是预期行为（抓取恒打官方 settings 页，见
// ollamaCloudUsageSettingsURL 的决策记录），不是 bug。原因码见
// OllamaCloudUsageState.EligibleReason。
func IsOllamaCloudUsageAccount(account *Account) bool {
	if account == nil {
		return false
	}
	return ollamaCloudUsageEligibilityReason(account) == ""
}

// isOllamaCloudOutboundBaseURL 是出站请求整形（max_tokens clamp、推理字段归一化、
// Bearer 认证）用的官方 host 判定：URL 拼装会规范化末尾 "/"，"https://ollama.com/v1/"
// 与 "https://ollama.com/v1" 发往同一端点，判定必须一致。用量窗口资格门禁仍按
// isOllamaCloudBaseURL 严格比对，不受影响。
func isOllamaCloudOutboundBaseURL(raw string) bool {
	return isOllamaCloudBaseURL(strings.TrimRight(strings.TrimSpace(raw), "/"))
}

func isOllamaCloudBaseURL(raw string) bool {
	raw = strings.TrimSpace(raw)
	if raw == "" || strings.ContainsAny(raw, "?#") {
		return false
	}
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Opaque != "" || !strings.EqualFold(parsed.Scheme, "https") || parsed.User != nil || parsed.ForceQuery || parsed.RawQuery != "" || parsed.Fragment != "" || parsed.RawFragment != "" {
		return false
	}
	hostname := strings.ToLower(parsed.Hostname())
	if hostname != "ollama.com" && hostname != "www.ollama.com" {
		return false
	}
	authority := strings.ToLower(parsed.Host)
	if authority != hostname && authority != hostname+":443" {
		return false
	}
	if parsed.RawPath != "" {
		return false
	}
	return parsed.Path == "" || parsed.Path == "/v1"
}

func ollamaCloudUsageIdentity(account *Account) map[string]any {
	if !IsOllamaCloudUsageAccount(account) {
		return nil
	}
	apiKey, ok := account.Credentials["api_key"].(string)
	if !ok || apiKey == "" {
		return nil
	}
	return map[string]any{"host": "ollama.com", "api_key": apiKey}
}

func ollamaCloudUsageGroupFingerprint(account *Account) (string, bool) {
	identity := ollamaCloudUsageIdentity(account)
	if identity == nil {
		return "", false
	}
	apiKey, _ := identity["api_key"].(string)
	sum := sha256.Sum256([]byte("ollama.com\x00" + apiKey))
	return hex.EncodeToString(sum[:]), true
}

func isExactOllamaCloudSettingsURL(parsed *url.URL) bool {
	return parsed != nil && parsed.Scheme == "https" && parsed.Host == "ollama.com" && parsed.Path == "/settings" &&
		parsed.User == nil && parsed.RawQuery == "" && parsed.Fragment == "" && parsed.RawPath == ""
}

func normalizeOllamaCloudUsageCookie(raw string) (string, error) {
	if len(raw) > ollamaCloudUsageMaxSessionBytes {
		return "", errors.New("session is too large")
	}
	raw = strings.TrimSpace(raw)
	if strings.ContainsAny(raw, "\r\n") {
		return "", errors.New("session contains invalid header characters")
	}
	if raw == "" {
		return "", errors.New("session cannot be empty")
	}
	if !httpguts.ValidHeaderFieldValue(raw) {
		return "", errors.New("session contains invalid header characters")
	}
	blockedAttributes := map[string]struct{}{
		"domain": {}, "path": {}, "expires": {}, "max-age": {}, "samesite": {}, "secure": {}, "httponly": {}, "partitioned": {},
	}
	parts := strings.Split(raw, ";")
	normalized := make([]string, 0, len(parts))
	seen := make(map[string]struct{}, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		name, value, ok := strings.Cut(part, "=")
		name = strings.TrimSpace(name)
		value = strings.TrimSpace(value)
		if !ok || name == "" || value == "" || !httpguts.ValidHeaderFieldName(name) || strings.HasPrefix(name, "$") {
			return "", errors.New("session must be a Cookie header containing name=value pairs")
		}
		lowerName := strings.ToLower(name)
		if _, blocked := blockedAttributes[lowerName]; blocked {
			return "", errors.New("paste a Cookie header, not a Set-Cookie value with attributes")
		}
		if _, duplicate := seen[lowerName]; duplicate {
			return "", errors.New("session contains duplicate cookie names")
		}
		if strings.ContainsAny(value, ";\r\n") {
			return "", errors.New("session contains an invalid cookie value")
		}
		seen[lowerName] = struct{}{}
		if isAllowedOllamaCloudSessionCookie(name) {
			normalized = append(normalized, name+"="+value)
		}
	}
	if len(normalized) == 0 {
		return "", errors.New("session does not contain an allowed Ollama session cookie")
	}
	return strings.Join(normalized, "; "), nil
}

func isAllowedOllamaCloudSessionCookie(name string) bool {
	switch name {
	case "wos-session", "__Secure-session", "session", "ollama_session", "__Host-ollama_session":
		return true
	}
	for _, base := range []string{
		"next-auth.session-token",
		"__Secure-next-auth.session-token",
		"authjs.session-token",
		"__Secure-authjs.session-token",
	} {
		if name == base {
			return true
		}
		if suffix, ok := strings.CutPrefix(name, base+"."); ok && suffix != "" {
			validShard := true
			for _, char := range suffix {
				if char < '0' || char > '9' {
					validShard = false
					break
				}
			}
			if validShard {
				return true
			}
		}
	}
	return false
}

func ollamaCloudUsageConfigured(account *Account) bool {
	if account == nil || account.Extra == nil {
		return false
	}
	value, ok := account.Extra[OllamaCloudUsageSessionExtraKey].(string)
	return ok && strings.TrimSpace(value) != ""
}

func ollamaCloudUsageAutoRefreshEnabled(account *Account) bool {
	if account == nil || account.Extra == nil {
		return false
	}
	enabled, ok := account.Extra[OllamaCloudUsageAutoRefreshExtraKey].(bool)
	return ok && enabled
}

func decodeOllamaCloudUsageSnapshot(extra map[string]any) *OllamaCloudUsageSnapshot {
	if extra == nil {
		return nil
	}
	value, ok := extra[OllamaCloudUsageSnapshotExtraKey]
	if !ok || value == nil {
		return nil
	}
	raw, err := json.Marshal(value)
	if err != nil {
		return nil
	}
	var snapshot OllamaCloudUsageSnapshot
	if err := json.Unmarshal(raw, &snapshot); err != nil {
		return nil
	}
	if snapshot.Status != OllamaCloudUsageStatusOK && snapshot.Status != OllamaCloudUsageStatusUnauthorized && snapshot.Status != OllamaCloudUsageStatusFailed {
		return nil
	}
	return &snapshot
}

func nextOllamaCloudUsageDelay(intervalMinutes, failureCount int, retryAfterDuration time.Duration) time.Duration {
	minimumDelay := retryAfterDuration
	base := time.Duration(intervalMinutes) * time.Minute
	if base < ollamaCloudUsageMinIntervalMinutes*time.Minute {
		base = ollamaCloudUsageMinIntervalMinutes * time.Minute
	}
	if failureCount > 0 {
		shift := min(failureCount-1, 6)
		base *= time.Duration(1 << shift)
	}
	if base > ollamaCloudUsageMaxDelay {
		base = ollamaCloudUsageMaxDelay
	}
	if retryAfterDuration > base {
		base = retryAfterDuration
	}
	jitterRange := base / 10
	if jitterRange > 5*time.Minute {
		jitterRange = 5 * time.Minute
	}
	if jitterRange > 0 {
		base += time.Duration(rand.Int64N(int64(jitterRange)*2+1)) - jitterRange
	}
	if base < minimumDelay {
		return minimumDelay
	}
	if base < time.Minute {
		return time.Minute
	}
	return base
}

func (s *OllamaCloudUsageService) currentTime() time.Time {
	if s != nil && s.now != nil {
		return s.now()
	}
	return time.Now()
}

var ollamaCloudUsageLegacyPlatforms = []string{
	PlatformOpenAI, PlatformAnthropic, PlatformKimi, PlatformZhipu, PlatformDeepseek, PlatformMiniMax,
}

// OllamaCloudUsagePlatforms 是 Ollama Cloud 用量平台白名单的权威列表
// （legacy 宿主平台 + platform=ollama_cloud 本体）。repository 侧 SQL 白名单
// ollamaCloudUsagePlatformsSQL 直接由本列表派生，新增平台只改这里。
var OllamaCloudUsagePlatforms = append(slices.Clone(ollamaCloudUsageLegacyPlatforms), PlatformOllamaCloud)

// ollamaCloudUsageIneligible* 是 EligibleReason 的取值（D9）：与
// ollamaCloudUsageEligibilityReason 的判定顺序一一对应。
const (
	ollamaCloudUsageIneligiblePlatform    = "platform_not_eligible"
	ollamaCloudUsageIneligibleAccountType = "wrong_account_type"
	ollamaCloudUsageIneligibleBaseURL     = "unsupported_base_url"
)

// isOllamaCloudUsagePlatform 收敛 Ollama Cloud 用量窗口的平台白名单：新
// platform 本体 + platform 化之前的 legacy 宿主平台。
