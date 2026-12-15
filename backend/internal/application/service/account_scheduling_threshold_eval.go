package service

import (
	"encoding/json"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/xai"
)

// 账号用量阈值停调的纯决策层：读取各平台已写入 account.Extra 的窗口用量快照，
// 与管理端配置的按平台阈值比较，产出“是否停调、停调到哪个窗口重置点”的决策。
//
// 本文件不做任何 IO 与持久化；写入 temp_unschedulable 由 RateLimitService
// .ApplyAccountSchedulingThreshold 承担（见 ratelimit_scheduling_threshold.go）。
//
// 各平台的快照来源：
//   - OpenAI：codex_5h_used_percent / codex_7d_used_percent（Codex 用量探测写入）
//   - Anthropic：session_window_utilization / passive_usage_7d_utilization
//   - Grok：grok_usage_snapshot 的请求数/token 滚动窗口，缺省沿用计费快照。
//   - Kimi / Zhipu / MiniMax / OpenCode Go / Command Code：<provider>_5h_used_percent 等
//     （CNProviderQuotaService 写入的 Coding Plan / 订阅窗口）
//
// Gemini / Antigravity / DeepSeek 不在白名单：前者没有可停调的用量窗口口径，后者是
// 余额型，由余额检测处理。

// AccountSchedulingThresholdDecision 描述一个账号的停调决策。
type AccountSchedulingThresholdDecision struct {
	ShouldPause      bool
	Platform         string
	Window           string
	Scope            string
	ThresholdPercent int
	UsedPercent      float64
	Until            *time.Time
}

type accountSchedulingThresholdCandidate struct {
	window      string
	scope       string
	usedPercent float64
	until       *time.Time
}

const accountSchedulingThresholdCredentialKey = "account_scheduling_threshold"

// EvaluateAccountSchedulingThreshold 按账号级覆盖或平台级阈值，判断账号是否应因用量停调。
func EvaluateAccountSchedulingThreshold(account *Account, thresholds map[string]int, now time.Time) AccountSchedulingThresholdDecision {
	decision := AccountSchedulingThresholdDecision{}
	if account == nil {
		return decision
	}

	decision.Platform = strings.ToLower(strings.TrimSpace(account.Platform))
	if decision.Platform == "" {
		return decision
	}
	if !IsAllowedSchedulingThresholdPlatform(decision.Platform) {
		return decision
	}

	threshold, ok := resolveEffectiveAccountSchedulingThreshold(account, thresholds, decision.Platform)
	decision.ThresholdPercent = threshold
	if !ok || threshold >= 100 {
		return decision
	}

	var winner *accountSchedulingThresholdCandidate
	switch decision.Platform {
	case PlatformOpenAI:
		winner = pickLatestResetSchedulingCandidate(openAIThresholdCandidates(account, now), threshold, now)
	case PlatformAnthropic:
		winner = pickLatestResetSchedulingCandidate(anthropicThresholdCandidates(account), threshold, now)
	case PlatformGrok:
		winner = pickLatestResetSchedulingCandidate(grokThresholdCandidates(account, now), threshold, now)
	case PlatformKimi, PlatformZhipu, PlatformMiniMax, PlatformOpenCodeGo, PlatformCommandCode:
		winner = pickLatestResetSchedulingCandidate(cnProviderThresholdCandidates(account, decision.Platform), threshold, now)
	case PlatformOllamaCloud:
		winner = pickLatestResetSchedulingCandidate(ollamaCloudThresholdCandidates(account), threshold, now)
	default:
		return decision
	}

	if winner == nil {
		return decision
	}

	decision.ShouldPause = true
	decision.Window = winner.window
	decision.Scope = winner.scope
	decision.UsedPercent = winner.usedPercent
	decision.Until = winner.until
	return decision
}

// evaluateAnthropicFableSchedulingThreshold 单独评估 Anthropic 7d_oi（Fable 专属窗口），
// 该窗口只冷却 Fable 模型而非整个账号。
func evaluateAnthropicFableSchedulingThreshold(account *Account, thresholds map[string]int, now time.Time) AccountSchedulingThresholdDecision {
	decision := AccountSchedulingThresholdDecision{}
	if account == nil || !strings.EqualFold(strings.TrimSpace(account.Platform), PlatformAnthropic) {
		return decision
	}

	decision.Platform = PlatformAnthropic
	threshold, ok := resolveEffectiveAccountSchedulingThreshold(account, thresholds, PlatformAnthropic)
	decision.ThresholdPercent = threshold
	if !ok || threshold >= 100 {
		return decision
	}

	candidate := anthropicFableThresholdCandidate(account)
	if !candidateMatchesThreshold(candidate, threshold, now) {
		return decision
	}

	decision.ShouldPause = true
	decision.Window = candidate.window
	decision.Scope = candidate.scope
	decision.UsedPercent = candidate.usedPercent
	decision.Until = candidate.until
	return decision
}

func resolveEffectiveAccountSchedulingThreshold(account *Account, thresholds map[string]int, platform string) (int, bool) {
	if account != nil {
		if threshold, ok := accountSchedulingThresholdOverride(account); ok {
			return threshold, true
		}
	}
	return lookupAccountSchedulingThreshold(thresholds, platform)
}

func accountSchedulingThresholdOverride(account *Account) (int, bool) {
	if account == nil || len(account.Credentials) == 0 {
		return 0, false
	}
	raw, ok := account.Credentials[accountSchedulingThresholdCredentialKey]
	if !ok {
		return 0, false
	}
	return parseAccountSchedulingThresholdValue(raw)
}

func parseAccountSchedulingThresholdValue(raw any) (int, bool) {
	var value int
	switch v := raw.(type) {
	case int:
		value = v
	case int64:
		value = int(v)
	case float64:
		value = int(math.Round(v))
	case float32:
		value = int(math.Round(float64(v)))
	case json.Number:
		parsed, err := v.Float64()
		if err != nil {
			return 0, false
		}
		value = int(math.Round(parsed))
	case string:
		raw := strings.TrimSpace(v)
		parsed, err := strconv.Atoi(raw)
		if err == nil {
			value = parsed
			break
		}
		parsedFloat, floatErr := strconv.ParseFloat(raw, 64)
		if floatErr != nil {
			return 0, false
		}
		value = int(math.Round(parsedFloat))
	default:
		return 0, false
	}
	if value < 1 || value > 100 {
		return 0, false
	}
	return value, true
}

func lookupAccountSchedulingThreshold(thresholds map[string]int, platform string) (int, bool) {
	if len(thresholds) == 0 {
		return 0, false
	}
	value, ok := thresholds[platform]
	return value, ok
}

func openAIThresholdCandidates(account *Account, now time.Time) []*accountSchedulingThresholdCandidate {
	if account == nil {
		return nil
	}
	if !openAICodexSnapshotIdentityTrusted(account) {
		return nil
	}
	return []*accountSchedulingThresholdCandidate{
		openAIThresholdCandidate(account.Extra, "5h", now),
		openAIThresholdCandidate(account.Extra, "7d", now),
	}
}

// openAICodexSnapshotIdentityTrusted 防止把别的账号（换绑邮箱/工作区后残留）的 Codex
// 快照用在当前账号上，造成误停调或误放行。
func openAICodexSnapshotIdentityTrusted(account *Account) bool {
	if account == nil || !account.IsOpenAIOAuth() || len(account.Extra) == 0 {
		return true
	}

	if identityValuesConflict(
		firstStringValue(account.Credentials, "email"),
		firstStringValue(account.Extra, "email", "email_address"),
	) {
		return false
	}
	if identityValuesConflict(
		firstStringValue(account.Credentials, "chatgpt_account_id"),
		firstStringValue(account.Extra, "chatgpt_account_id", "account_id"),
	) {
		return false
	}
	if identityValuesConflict(
		firstStringValue(account.Credentials, "workspace_id", "chatgpt_workspace_id", "organization_id", "org_id"),
		firstStringValue(account.Extra, "workspace_id", "chatgpt_workspace_id", "organization_id", "org_id"),
	) {
		return false
	}
	return true
}

func identityValuesConflict(left, right string) bool {
	left = strings.TrimSpace(left)
	right = strings.TrimSpace(right)
	return left != "" && right != "" && !strings.EqualFold(left, right)
}

// firstStringValue 返回给定键中第一个非空字符串值。
func firstStringValue(values map[string]any, keys ...string) string {
	if len(values) == 0 {
		return ""
	}
	for _, key := range keys {
		raw, ok := values[key]
		if !ok || raw == nil {
			continue
		}
		switch typed := raw.(type) {
		case string:
			if v := strings.TrimSpace(typed); v != "" {
				return v
			}
		default:
			if v := strings.TrimSpace(stringValue(raw)); v != "" {
				return v
			}
		}
	}
	return ""
}

func openAIThresholdCandidate(extra map[string]any, window string, now time.Time) *accountSchedulingThresholdCandidate {
	if len(extra) == 0 {
		return nil
	}

	var (
		usedPercentKey string
		resetAtKey     string
	)
	switch window {
	case "5h":
		usedPercentKey = "codex_5h_used_percent"
		resetAtKey = "codex_5h_reset_at"
	case "7d":
		usedPercentKey = "codex_7d_used_percent"
		resetAtKey = "codex_7d_reset_at"
	default:
		return nil
	}

	usedPercent, ok := extra[usedPercentKey]
	if !ok {
		return nil
	}
	if openAIQuotaWindowReset(extra, window, now) || (openAICodexSnapshotStaleForPause(extra, now) && !openAIQuotaWindowResetPending(extra, window, now)) {
		return nil
	}
	until := parseSchedulingResetAt(extra[resetAtKey])
	if until == nil {
		if resetAt, ok := openAICodexWindowResetAt(extra, window); ok {
			until = &resetAt
		}
	}
	return &accountSchedulingThresholdCandidate{
		window:      window,
		usedPercent: parseExtraFloat64(usedPercent),
		until:       until,
	}
}

func anthropicThresholdCandidates(account *Account) []*accountSchedulingThresholdCandidate {
	if account == nil {
		return nil
	}

	var candidates []*accountSchedulingThresholdCandidate
	if usedPercent := utilizationAsPercent(account.Extra["session_window_utilization"]); usedPercent > 0 {
		candidates = append(candidates, &accountSchedulingThresholdCandidate{
			window:      "5h",
			usedPercent: usedPercent,
			until:       cloneTimePtr(account.SessionWindowEnd),
		})
	}
	if usedPercent := utilizationAsPercent(account.Extra["passive_usage_7d_utilization"]); usedPercent > 0 {
		candidates = append(candidates, &accountSchedulingThresholdCandidate{
			window:      "7d",
			usedPercent: usedPercent,
			until:       parseSchedulingResetAt(account.Extra["passive_usage_7d_reset"]),
		})
	}
	return candidates
}

func anthropicFableThresholdCandidate(account *Account) *accountSchedulingThresholdCandidate {
	if account == nil {
		return nil
	}
	usedPercent := utilizationAsPercent(account.Extra["passive_usage_7d_oi_utilization"])
	if usedPercent <= 0 {
		return nil
	}
	return &accountSchedulingThresholdCandidate{
		window:      "7d_oi",
		scope:       anthropicFableRateLimitKey,
		usedPercent: usedPercent,
		until:       parseSchedulingResetAt(account.Extra["passive_usage_7d_oi_reset"]),
	}
}

// NOTE: Gemini / Kiro / Antigravity 有意不参与阈值停调（见 AllowedSchedulingThresholdPlatforms
// 与上面的平台分支）。它们的 kiro_sched_* / antigravity_sched_* Extra 仅作观测快照。

// Prefer the rolling request/token window observed on the upstream response.
// Older accounts with only a billing probe retain their billing fallback.
func grokThresholdCandidates(account *Account, now time.Time) []*accountSchedulingThresholdCandidate {
	if account == nil {
		return nil
	}
	if snapshot, _ := grokQuotaSnapshotFromExtra(account.Extra); snapshot != nil {
		var best *accountSchedulingThresholdCandidate
		for _, window := range []*xai.QuotaWindow{snapshot.Requests, snapshot.Tokens} {
			if window == nil || window.Limit == nil || *window.Limit <= 0 || window.Remaining == nil {
				continue
			}
			// W openai_gateway_grok.go:1930-1966 selects the most-used window.
			// Subtract counts before division so an exact threshold stays inclusive.
			remaining := *window.Remaining
			if remaining < 0 {
				remaining = 0
			} else if remaining > *window.Limit {
				remaining = *window.Limit
			}
			consumed := *window.Limit - remaining
			used := 100 * float64(consumed) / float64(*window.Limit)
			if best != nil && used <= best.usedPercent {
				continue
			}
			until := parseSchedulingResetAt(window.ResetAt)
			if window.ResetUnix != nil {
				until = parseSchedulingResetAt(*window.ResetUnix)
			}
			if until != nil {
				observed, err := time.Parse(time.RFC3339, snapshot.UpdatedAt)
				if err != nil {
					observed = now
				}
				horizon := observed.Add(25 * time.Hour)
				if until.After(horizon) {
					until = &horizon
				}
			}
			best = &accountSchedulingThresholdCandidate{window: "quota", scope: "grok", usedPercent: used, until: until}
		}
		if best != nil {
			return []*accountSchedulingThresholdCandidate{best}
		}
	}
	snapshot, ok := account.Extra[grokBillingExtraKey].(map[string]any)
	if !ok || len(snapshot) == 0 {
		return nil
	}

	usedPercent := 0.0
	for _, key := range []string{"usage_percent", "used_percent"} {
		if raw, exists := snapshot[key]; exists && raw != nil {
			usedPercent = parseExtraFloat64(raw)
			break
		}
	}
	until := parseSchedulingResetAt(snapshot["period_end"])
	if until == nil {
		until = parseSchedulingResetAt(snapshot["billing_period_end"])
	}
	return []*accountSchedulingThresholdCandidate{
		{
			window:      "quota",
			scope:       "grok",
			usedPercent: usedPercent,
			until:       until,
		},
	}
}

// cnProviderThresholdCandidates 读取国产供应商 Coding Plan、OpenCode Go 与 Command Code
// 账号的 5h / weekly（及月度）窗口用量快照（由 CNProviderQuotaService 写入 account.Extra，
// 键形如 <provider>_5h_used_percent / <provider>_weekly_reset_at）。payg 账号无此快照，
// 候选为空 → 不触发阈值停调（余额型走余额检测）。与 openai 的快照驱动停调一致：
// 仅当用量超阈值且窗口尚未重置时才停调。
func cnProviderThresholdCandidates(account *Account, provider string) []*accountSchedulingThresholdCandidate {
	if account == nil || len(account.Extra) == 0 {
		return nil
	}
	if provider == PlatformCommandCode && !commandCodeWindowsBinding(account.Extra) {
		return nil
	}
	candidates := []*accountSchedulingThresholdCandidate{
		cnThresholdCandidate(account.Extra, provider, "5h"),
		cnThresholdCandidate(account.Extra, provider, "weekly"),
	}
	if cnQuotaHasMonthlyWindow(provider) {
		candidates = append(candidates, cnThresholdCandidate(account.Extra, provider, "monthly"))
	}
	return candidates
}

func cnThresholdCandidate(extra map[string]any, provider, window string) *accountSchedulingThresholdCandidate {
	var usedKey, resetKey string
	switch window {
	case "5h":
		usedKey = cnExtraKey(provider, cnExtraSuffix5hUsed)
		resetKey = cnExtraKey(provider, cnExtraSuffix5hReset)
	case "weekly":
		usedKey = cnExtraKey(provider, cnExtraSuffixWeeklyUsed)
		resetKey = cnExtraKey(provider, cnExtraSuffixWeeklyReset)
	case "monthly":
		usedKey = cnExtraKey(provider, cnExtraSuffixMonthlyUsed)
		resetKey = cnExtraKey(provider, cnExtraSuffixMonthlyReset)
	default:
		return nil
	}
	usedPercent, ok := extra[usedKey]
	if !ok {
		return nil
	}
	return &accountSchedulingThresholdCandidate{
		window:      window,
		scope:       provider,
		usedPercent: parseExtraFloat64(usedPercent),
		until:       parseSchedulingResetAt(extra[resetKey]),
	}
}

// pickLatestResetSchedulingCandidate 在超阈值的候选中取重置时间最晚的一个：停调覆盖到
// 最后一个仍在消耗的窗口，避免 5h 用满只停 5h、而 weekly 也满了却提前放开。
// ollamaCloudThresholdCandidates 读取 ollama_cloud 账号 5h / 7d 滚动窗口的用量快照
// （由 OllamaCloudUsageService 写入 account.Extra，经 decodeOllamaCloudUsageSnapshot
// 解出嵌套 struct —— 与 CN 的扁平 extra 键不同构，不复用 cnThresholdCandidate）。
//
// 仅 legacy 账号有滚动窗口；credits 型是月度美元信用池、没有窗口 reset 可等，
// 候选恒空（credits 赗欠告警走余额告警通道，不写 TempUnschedulableUntil）。
// 快照缺失 / status != ok / 无窗口数据时同样返回 nil —— 宁可不停调也不基于
// 坏快照误停。窗口语义与 openai/anthropic/kimi 同类：取最晚 reset。
func ollamaCloudThresholdCandidates(account *Account) []*accountSchedulingThresholdCandidate {
	if account == nil || account.GetOllamaCloudAccountMode() != AccountModeOllamaLegacy {
		return nil
	}
	snapshot := decodeOllamaCloudUsageSnapshot(account.Extra)
	if snapshot == nil || snapshot.Status != OllamaCloudUsageStatusOK || snapshot.Data == nil {
		return nil
	}
	return []*accountSchedulingThresholdCandidate{
		ollamaCloudThresholdCandidate(snapshot.Data.FiveHour, "5h"),
		ollamaCloudThresholdCandidate(snapshot.Data.SevenDay, "weekly"),
	}
}

func ollamaCloudThresholdCandidate(window *OllamaCloudUsageWindow, label string) *accountSchedulingThresholdCandidate {
	if window == nil {
		return nil
	}
	return &accountSchedulingThresholdCandidate{
		window:      label,
		scope:       PlatformOllamaCloud,
		usedPercent: window.UsedPercent,
		until:       cloneTimePtr(window.ResetAt),
	}
}

func pickLatestResetSchedulingCandidate(candidates []*accountSchedulingThresholdCandidate, threshold int, now time.Time) *accountSchedulingThresholdCandidate {
	var winner *accountSchedulingThresholdCandidate
	for _, candidate := range candidates {
		if !candidateMatchesThreshold(candidate, threshold, now) {
			continue
		}
		if winner == nil || candidate.until.After(*winner.until) {
			winner = candidate
			continue
		}
		if winner.until.Equal(*candidate.until) && candidate.usedPercent > winner.usedPercent {
			winner = candidate
		}
	}
	return winner
}

func candidateMatchesThreshold(candidate *accountSchedulingThresholdCandidate, threshold int, now time.Time) bool {
	if candidate == nil || candidate.until == nil || !candidate.until.After(now) {
		return false
	}
	return candidate.usedPercent >= float64(threshold)
}

// utilizationAsPercent 把 0..1 的利用率归一化为百分比；已经是百分比的值原样返回。
func utilizationAsPercent(raw any) float64 {
	switch v := raw.(type) {
	case float64:
		if v >= 0 && v <= 1 {
			return v * 100
		}
		return v
	case float32:
		value := float64(v)
		if value >= 0 && value <= 1 {
			return value * 100
		}
		return value
	case int:
		return float64(v)
	case int64:
		return float64(v)
	case json.Number:
		value, err := v.Float64()
		if err != nil {
			return 0
		}
		if strings.Contains(v.String(), ".") && value >= 0 && value <= 1 {
			return value * 100
		}
		return value
	case string:
		trimmed := strings.TrimSpace(v)
		value, err := strconv.ParseFloat(trimmed, 64)
		if err != nil {
			return 0
		}
		if strings.Contains(trimmed, ".") && value >= 0 && value <= 1 {
			return value * 100
		}
		return value
	default:
		return 0
	}
}
