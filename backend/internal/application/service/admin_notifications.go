package service

import (
	notifyapp "github.com/DR-lin-eng/sub2api-no2api/internal/modules/adminnotify/usecase"
	"github.com/DR-lin-eng/sub2api-no2api/internal/platform/config"
	"strings"
)

type BalanceAlertSink interface {
	BalanceAlertsEnabled() bool
	NotifyBalance(int64)
}

func ProvideAdminNotifications(settings SettingRepository, secrets SecretEncryptor, store notifyapp.Store, locks LeaderLockCache, mail *EmailService, push notifyapp.PushSender, cfg *config.Config) *notifyapp.Service {
	return notifyapp.ProvideService(settings, secrets, store, locks, mail, push, cfg, classifyUpstreamBillingError)
}
func ProvideCNProviderBalanceService(accounts AccountRepository, proxies ProxyRepository, upstream HTTPUpstream, cfg *config.Config, notifications *notifyapp.Service) *CNProviderBalanceService {
	s := NewCNProviderBalanceService(accounts, proxies, upstream, cfg)
	s.balanceAlerts = notifications
	return s
}
func classifyUpstreamBillingError(code int, body []byte) (bool, bool) {
	insufficient := isUpstreamInsufficientBalanceError(code, body)
	if code == 402 {
		return insufficient, extractUpstreamErrorCode(body) != "deactivated_workspace"
	}
	if insufficient || code < 400 {
		return insufficient, insufficient
	}
	message := string(body)
	return false, strings.Contains(message, "账户欠费") || strings.Contains(message, "账号欠费") || strings.Contains(message, "已欠费") || strings.Contains(message, "Arrearage")
}
