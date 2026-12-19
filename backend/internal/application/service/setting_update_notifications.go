package service

import (
	"encoding/json"
	"fmt"
	"strconv"
)

func writeNotificationSystemSettingUpdates(updates map[string]string, settings *SystemSettings) error {
	updates[SettingKeyBalanceLowNotifyEnabled] = strconv.FormatBool(settings.BalanceLowNotifyEnabled)
	updates[SettingKeyBalanceLowNotifyThreshold] = strconv.FormatFloat(settings.BalanceLowNotifyThreshold, 'f', 8, 64)
	updates[SettingKeyBalanceLowNotifyRechargeURL] = settings.BalanceLowNotifyRechargeURL
	updates[SettingKeySubscriptionExpiryNotifyEnabled] = strconv.FormatBool(settings.SubscriptionExpiryNotifyEnabled)
	updates[SettingKeyAccountQuotaNotifyEnabled] = strconv.FormatBool(settings.AccountQuotaNotifyEnabled)
	updates[SettingKeyAccountQuotaNotifyEmails] = MarshalNotifyEmails(settings.AccountQuotaNotifyEmails)

	// A non-nil map keeps the existing whole-replacement semantics.
	updates[SettingKeyDefaultPlatformQuotasApplyToAdminCreated] = strconv.FormatBool(settings.DefaultPlatformQuotasApplyToAdminCreated)
	if settings.DefaultPlatformQuotas != nil {
		if err := validateDefaultPlatformQuotaMap(settings.DefaultPlatformQuotas); err != nil {
			return err
		}
		blob, err := json.Marshal(settings.DefaultPlatformQuotas)
		if err != nil {
			return fmt.Errorf("marshal default platform quotas: %w", err)
		}
		updates[SettingKeyDefaultPlatformQuotas] = string(blob)
	}

	// 按平台自动停调阈值：non-nil 为整体替换语义。
	if settings.AccountSchedulingThresholds != nil {
		normalized, err := validateAndNormalizeAccountSchedulingThresholds(settings.AccountSchedulingThresholds)
		if err != nil {
			return err
		}
		blob, err := json.Marshal(normalized)
		if err != nil {
			return fmt.Errorf("marshal account scheduling thresholds: %w", err)
		}
		updates[SettingKeyAccountSchedulingThresholds] = string(blob)
	}

	updates[SettingKeyAllowUserViewErrorRequests] = strconv.FormatBool(settings.AllowUserViewErrorRequests)
	updates[SettingKeyAllowUserViewUsageDetails] = strconv.FormatBool(settings.AllowUserViewUsageDetails)
	updates[SettingKeyCNModelCNYPricingEnabled] = strconv.FormatBool(settings.CNModelCNYPricingEnabled)
	return nil
}
