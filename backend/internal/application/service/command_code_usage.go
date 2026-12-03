package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/DR-lin-eng/sub2api-no2api/internal/modules/commandcode"
	"github.com/DR-lin-eng/sub2api-no2api/internal/platform/config"
	infraerrors "github.com/DR-lin-eng/sub2api-no2api/internal/shared/errors"
)

// Command Code 的积分与用量查询编排：HTTP 调用 /alpha 下四个只读接口、Extra 快照
// 持久化与充值积分触发的窗口冷却解除。协议结构与换算见
// internal/modules/commandcode。
//
// 订阅套餐的滚动窗口只限制套餐内积分：有充值积分时请求跳过窗口检查，此时窗口快照
// 不参与阈值停调与 429 冷却（见 commandCodeWindowsBinding），已有的窗口冷却在探测到
// 充值积分后解除（见 clearCommandCodeWindowCooldown）。

var errCommandCodeInvalidResponse = errors.New("invalid command code usage response")

// commandCodeHTTPError 是 /alpha 接口的非 2xx 响应。
type commandCodeHTTPError struct {
	status int
	body   string
}

func (e *commandCodeHTTPError) Error() string {
	return fmt.Sprintf("HTTP %d: %s", e.status, e.body)
}

func (e *commandCodeHTTPError) unauthorized() bool {
	return e.status == http.StatusUnauthorized || e.status == http.StatusForbidden
}

func isCommandCodeAuthError(err error) bool {
	var httpErr *commandCodeHTTPError
	return errors.As(err, &httpErr) && httpErr.unauthorized()
}

func isApplicationError(err error) bool {
	var appErr *infraerrors.ApplicationError
	return errors.As(err, &appErr)
}

type commandCodeUsageClient struct {
	cfg          *config.Config
	httpUpstream HTTPUpstream
	account      *Account
	apiKey       string
	proxyURL     string
}

// get 请求一个 /alpha 接口并解码 JSON。
func (c *commandCodeUsageClient) get(ctx context.Context, path string, query url.Values, out any) error {
	target := commandcode.APIBase + path
	if len(query) > 0 {
		target += "?" + query.Encode()
	}
	validatedURL, err := cnValidateProbeURL(c.cfg, target)
	if err != nil {
		return infraerrors.New(http.StatusForbidden, "CN_QUOTA_URL_REJECTED", err.Error())
	}
	callCtx, cancel := context.WithTimeout(ctx, cnQuotaUpstreamTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(callCtx, http.MethodGet, validatedURL, nil)
	if err != nil {
		return infraerrors.Newf(http.StatusInternalServerError, "CN_QUOTA_REQUEST_BUILD_FAILED", "build request: %v", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Accept", "application/json")
	c.account.ApplyHeaderOverrides(req.Context(), req.Header)

	resp, err := doAccountHTTPUpstreamWithConcurrency(c.httpUpstream, req, c.proxyURL, c.account, maxInt(c.account.Concurrency, 1))
	if err != nil {
		return fmt.Errorf("upstream request failed: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, cnQuotaMaxBodyBytes))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return &commandCodeHTTPError{status: resp.StatusCode, body: truncate(strings.TrimSpace(string(body)), 240)}
	}
	if err := json.Unmarshal(body, out); err != nil {
		return fmt.Errorf("%w: %s: %v", errCommandCodeInvalidResponse, path, err)
	}
	return nil
}

// fetch 取积分与窗口；withPeriod 时再取订阅周期与本周期用量以还原月度窗口。
// whoami 用来取 orgId，任何失败都整体返回：无从判断是否组织账户时，按个人账户查会把
// 组织账号查成成员的个人钱包，并据此按余额停调。
func (c *commandCodeUsageClient) fetch(ctx context.Context, withPeriod bool) (*commandcode.Usage, error) {
	var whoami struct {
		Org *struct {
			ID string `json:"id"`
		} `json:"org"`
	}
	query := url.Values{}
	if err := c.get(ctx, commandcode.WhoamiPath, nil, &whoami); err != nil {
		return nil, err
	}
	if whoami.Org != nil && strings.TrimSpace(whoami.Org.ID) != "" {
		query.Set("orgId", strings.TrimSpace(whoami.Org.ID))
	}

	usage := &commandcode.Usage{}
	if err := c.get(ctx, commandcode.CreditsPath, query, &usage.Credits); err != nil {
		return nil, err
	}
	if usage.Credits.Credits == nil {
		return nil, fmt.Errorf("%w: credits missing", errCommandCodeInvalidResponse)
	}
	if !withPeriod {
		return usage, nil
	}

	var subscription commandcode.SubscriptionPayload
	if err := c.get(ctx, commandcode.SubscriptionsPath, query, &subscription); err != nil {
		if isCommandCodeAuthError(err) {
			return nil, err
		}
		slog.Warn("command_code_subscription_failed", "account_id", c.account.ID, "error", err)
		usage.PeriodFetchFailed = true
		return usage, nil
	}
	usage.Subscription = &subscription
	periodStart := strings.TrimSpace(subscription.Data.CurrentPeriodStart)
	if periodStart == "" {
		return usage, nil
	}
	summaryQuery := url.Values{}
	for key, values := range query {
		summaryQuery[key] = values
	}
	summaryQuery.Set("since", periodStart)
	var summary commandcode.SummaryPayload
	if err := c.get(ctx, commandcode.UsageSummaryPath, summaryQuery, &summary); err != nil {
		if isCommandCodeAuthError(err) {
			return nil, err
		}
		slog.Warn("command_code_usage_summary_failed", "account_id", c.account.ID, "error", err)
		usage.PeriodFetchFailed = true
		return usage, nil
	}
	usage.Summary = &summary
	return usage, nil
}

func newCommandCodeUsageClient(cfg *config.Config, httpUpstream HTTPUpstream, account *Account, proxyURL string) *commandCodeUsageClient {
	return &commandCodeUsageClient{
		cfg:          cfg,
		httpUpstream: httpUpstream,
		account:      account,
		apiKey:       strings.TrimSpace(account.GetCNAPIKey()),
		proxyURL:     proxyURL,
	}
}

// commandCodeQuotaTiers 把模块窗口档位转换为探测结果使用的 CNQuotaTier。
func commandCodeQuotaTiers(usage *commandcode.Usage) []CNQuotaTier {
	src := usage.Tiers()
	if len(src) == 0 {
		return nil
	}
	out := make([]CNQuotaTier, 0, len(src))
	for _, tier := range src {
		out = append(out, CNQuotaTier{Window: tier.Window, UsedPercent: tier.UsedPercent, ResetAt: tier.ResetAt})
	}
	return out
}

// commandCodeBalanceResult 按模块汇总的积分构造余额结果（美元）。
func commandCodeBalanceResult(usage *commandcode.Usage, now time.Time) *CNProviderBalanceResult {
	total := usage.Balance()
	return &CNProviderBalanceResult{
		Provider:   PlatformCommandCode,
		Success:    true,
		Balance:    total,
		Currency:   commandcode.Currency,
		Balances:   []CNProviderBalanceEntry{{Currency: commandcode.Currency, Balance: total}},
		Available:  true,
		StatusCode: http.StatusOK,
		FetchedAt:  now.Unix(),
	}
}

// commandCodeUsageExtraUpdates 构造窗口 + 余额快照。缺席的窗口写 nil，避免套餐
// 变化后沿用旧快照；窗口尚未开始时没有重置时间，同样清掉上一个窗口的值；月度窗口
// 取数失败时保留旧快照；传 nil tiers 时只写余额。
func commandCodeUsageExtraUpdates(usage *commandcode.Usage, tiers []CNQuotaTier, balance *CNProviderBalanceResult, now time.Time, withTiers bool) map[string]any {
	updates := cnBalanceExtraUpdates(PlatformCommandCode, balance, now)
	updates[cnExtraKey(PlatformCommandCode, commandCodeExtraSuffixPurchasedCredits)] = usage.PurchasedCredits()
	if !withTiers {
		return updates
	}
	for key, value := range cnQuotaExtraUpdates(PlatformCommandCode, tiers, now) {
		updates[key] = value
	}
	present := make(map[string]CNQuotaTier, len(tiers))
	for _, tier := range tiers {
		present[tier.Window] = tier
	}
	for _, window := range []struct {
		name, used, reset string
	}{
		{"5h", cnExtraSuffix5hUsed, cnExtraSuffix5hReset},
		{"weekly", cnExtraSuffixWeeklyUsed, cnExtraSuffixWeeklyReset},
		{"monthly", cnExtraSuffixMonthlyUsed, cnExtraSuffixMonthlyReset},
	} {
		tier, ok := present[window.name]
		if !ok && window.name == "monthly" && usage.PeriodFetchFailed {
			continue
		}
		if !ok {
			updates[cnExtraKey(PlatformCommandCode, window.used)] = nil
		}
		if tier.ResetAt == "" {
			updates[cnExtraKey(PlatformCommandCode, window.reset)] = nil
		}
	}
	return updates
}

// commandCodeFetchFailure 把取数错误转换为探测失败文案；ok=false 表示应作为错误返回。
func commandCodeFetchFailure(err error) (status int, message string, ok bool) {
	var httpErr *commandCodeHTTPError
	switch {
	case errors.As(err, &httpErr) && httpErr.unauthorized():
		return httpErr.status, fmt.Sprintf("Authentication failed (HTTP %d)", httpErr.status), true
	case errors.As(err, &httpErr):
		return httpErr.status, fmt.Sprintf("API error (HTTP %d): %s", httpErr.status, httpErr.body), true
	case errors.Is(err, errCommandCodeInvalidResponse):
		return http.StatusOK, "Invalid usage response", true
	default:
		return 0, "", false
	}
}

// clearCommandCodeWindowCooldown 在探测到充值积分时解除窗口用满的临时停调：充值积分
// 不受滚动窗口限制，上游已允许继续请求。只清除 commandCodeUsageLimitReason 前缀的停调，
// 积分不足、花费上限、管理员规则等其他原因的停调不受影响。
func clearCommandCodeWindowCooldown(ctx context.Context, repo AccountRepository, account *Account, usage *commandcode.Usage, now time.Time) bool {
	if usage == nil || usage.PurchasedCredits() <= 0 {
		return false
	}
	if account.TempUnschedulableUntil == nil || !now.Before(*account.TempUnschedulableUntil) ||
		!strings.HasPrefix(account.TempUnschedulableReason, commandCodeUsageLimitReason) {
		return false
	}
	if err := repo.ClearTempUnschedulable(ctx, account.ID); err != nil {
		slog.Warn("command_code_usage_limit_clear_failed", "account_id", account.ID, "error", err)
		return false
	}
	slog.Info("command_code_usage_limit_cleared", "account_id", account.ID,
		"purchased_credits", usage.PurchasedCredits())
	return true
}

// commandCodeWindowsBinding 报告账号快照中的滚动 / 月度窗口是否限制调度：
// 有充值积分时上游跳过窗口检查，窗口用满也不会被拒绝。
func commandCodeWindowsBinding(extra map[string]any) bool {
	purchased, ok := cnParseF64(extra[cnExtraKey(PlatformCommandCode, commandCodeExtraSuffixPurchasedCredits)])
	return !ok || purchased <= 0
}

// queryCommandCodeUsage 查询 Command Code 积分与窗口，落窗口与余额快照。
func (s *CNProviderQuotaService) queryCommandCodeUsage(ctx context.Context, account *Account) (*CNProviderQuotaProbeResult, error) {
	client := newCommandCodeUsageClient(s.cfg, s.httpUpstream, account, s.resolveProxyURL(ctx, account))
	if client.apiKey == "" {
		return nil, infraerrors.New(http.StatusBadRequest, "CN_QUOTA_NO_APIKEY", "account api_key is empty")
	}
	now := time.Now().UTC()
	result := &CNProviderQuotaProbeResult{
		Provider:  PlatformCommandCode,
		Source:    "command_code_usage",
		FetchedAt: now.Unix(),
	}
	usage, err := client.fetch(ctx, true)
	if err != nil {
		status, message, ok := commandCodeFetchFailure(err)
		if !ok {
			if isApplicationError(err) {
				return nil, err
			}
			return nil, infraerrors.Newf(http.StatusBadGateway, "CN_QUOTA_REQUEST_FAILED", "%v", err)
		}
		result.StatusCode = status
		result.Error = message
		return result, nil
	}

	tiers := commandCodeQuotaTiers(usage)
	balance := commandCodeBalanceResult(usage, now)
	result.StatusCode = http.StatusOK
	result.Tiers = tiers
	result.PlanLevel = usage.PlanName()
	result.Balance = balance
	result.Success = true
	result.CredentialValid = true

	updates := commandCodeUsageExtraUpdates(usage, tiers, balance, now, true)
	if err := s.accountRepo.UpdateExtra(ctx, account.ID, updates); err != nil {
		slog.Warn("cn_quota_persist_failed", "account_id", account.ID, "provider", PlatformCommandCode, "error", err)
	} else {
		result.Persisted = true
		balance.Persisted = true
	}
	clearCommandCodeWindowCooldown(ctx, s.accountRepo, account, usage, now)
	return result, nil
}

// queryCommandCodeBalance 只查积分余额（whoami + credits），落余额快照。
func (s *CNProviderBalanceService) queryCommandCodeBalance(ctx context.Context, account *Account) (*CNProviderBalanceResult, error) {
	client := newCommandCodeUsageClient(s.cfg, s.httpUpstream, account, s.resolveProxyURL(ctx, account))
	if client.apiKey == "" {
		return nil, infraerrors.New(http.StatusBadRequest, "CN_BALANCE_NO_APIKEY", "account api_key is empty")
	}
	now := time.Now().UTC()
	usage, err := client.fetch(ctx, false)
	if err != nil {
		status, message, ok := commandCodeFetchFailure(err)
		if !ok {
			if isApplicationError(err) {
				return nil, err
			}
			return nil, infraerrors.Newf(http.StatusBadGateway, "CN_BALANCE_REQUEST_FAILED", "%v", err)
		}
		return &CNProviderBalanceResult{
			Provider:   PlatformCommandCode,
			StatusCode: status,
			FetchedAt:  now.Unix(),
			Available:  true,
			Error:      message,
		}, nil
	}
	result := commandCodeBalanceResult(usage, now)
	if err := s.accountRepo.UpdateExtra(ctx, account.ID, commandCodeUsageExtraUpdates(usage, nil, result, now, false)); err != nil {
		slog.Warn("cn_balance_persist_failed", "account_id", account.ID, "provider", PlatformCommandCode, "error", err)
	} else {
		result.Persisted = true
	}
	clearCommandCodeWindowCooldown(ctx, s.accountRepo, account, usage, now)
	return result, nil
}
