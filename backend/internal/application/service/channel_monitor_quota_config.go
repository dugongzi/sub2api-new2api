package service

import (
	"errors"
	"strings"
	"time"
)

const (
	MonitorCheckModeProbe           = "probe"
	MonitorCheckModeQuota           = "quota"
	MonitorCheckModeQuotaProbe      = "quota_probe"
	MonitorDefaultQuotaModel        = "quota"
	monitorQuotaFetchCacheTTL       = 5 * time.Minute
	monitorQuotaErrorCacheTTL       = 60 * time.Second
	monitorQuotaFetchTimeout        = 45 * time.Second
	monitorQuotaDegradedUsedPercent = 90.0
	errorCodeQuotaRefreshFailed     = "quota_refresh_failed"
)

var ErrChannelMonitorAccountNotSupportable = errors.New("linked account does not support quota monitoring")
var ErrChannelMonitorInvalidCheckMode = errors.New("invalid quota check mode")

func providerSupportsProbe(p string) bool { return isSupportedProvider(p) }
func defaultCheckMode(mode string) string {
	if strings.TrimSpace(mode) == "" {
		return MonitorCheckModeProbe
	}
	return mode
}
func monitorCheckModeUsesQuota(mode string) bool {
	return mode == MonitorCheckModeQuota || mode == MonitorCheckModeQuotaProbe
}
func validateCheckMode(provider, mode string) error {
	switch defaultCheckMode(mode) {
	case MonitorCheckModeProbe, MonitorCheckModeQuotaProbe:
		if !providerSupportsProbe(provider) {
			return ErrChannelMonitorInvalidCheckMode
		}
	case MonitorCheckModeQuota:
	default:
		return ErrChannelMonitorInvalidCheckMode
	}
	return nil
}

func monitorAccountQuotaCapability(account *Account) error {
	switch account.Platform {
	case PlatformOpenCodeGo:
		return nil
	case PlatformOllamaCloud:
		if ollamaCloudUsageEligibilityReason(account) != "" {
			return ErrChannelMonitorAccountNotSupportable
		}
		return nil
	case PlatformKimi, PlatformZhipu, PlatformDeepseek, PlatformMiniMax:
		if account.IsCodingPlan() {
			if p := account.GetCodingPlanProvider(); p != PlatformKimi && p != PlatformZhipu && p != PlatformMiniMax {
				return ErrChannelMonitorAccountNotSupportable
			}
			return nil
		}
		if account.Platform == PlatformZhipu || account.Platform == PlatformMiniMax {
			return ErrChannelMonitorAccountNotSupportable
		}
		return nil
	case PlatformAnthropic:
		if account.Type == AccountTypeOAuth || account.Type == AccountTypeSetupToken {
			return nil
		}
		return ErrChannelMonitorAccountNotSupportable
	case PlatformOpenAI:
		if account.Type == AccountTypeOAuth {
			return nil
		}
		return ErrChannelMonitorAccountNotSupportable
	default:
		return nil
	}
}
