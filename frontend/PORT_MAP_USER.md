# 用户端与非 Admin 前端映射（阶段 8）

上游基准：`328db26f4`。范围：排除 `views/admin`、`api/admin`、`components/admin` 后的 `frontend/src` 文件。当前文件只建立核对台账；按文件名发现的候选路径不代表功能等价或验收完成。每行必须对照 W 源码和调用方审阅后，才可从“未核对”改状态。

- W 文件数：683
- 初始状态：全部未核对；不把同名当作完成。

| W 文件（328db26f4） | L 候选路径（仅定位） | 审计备注 | 状态 |
| --- | --- | --- | --- |
| `frontend/src/App.vue` | `App.vue` | 同路径候选，尚未语义审计 | 未核对 |
| `frontend/src/__tests__/integration/data-import.spec.ts` | `__tests__/integration/data-import.spec.ts` | 同路径候选，尚未语义审计 | 未核对 |
| `frontend/src/__tests__/integration/navigation.spec.ts` | `__tests__/integration/navigation.spec.ts` | 同路径候选，尚未语义审计 | 未核对 |
| `frontend/src/__tests__/integration/proxy-data-import.spec.ts` | `__tests__/integration/proxy-data-import.spec.ts` | 同路径候选，尚未语义审计 | 未核对 |
| `frontend/src/__tests__/integration/usage-reasoning-effort.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/__tests__/setup.ts` | `__tests__/setup.ts` | 同路径候选，尚未语义审计 | 未核对 |
| `frontend/src/api/__tests__/admin.accounts.duplicate.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/api/__tests__/admin.accounts.grokModelDiagnostics.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/api/__tests__/admin.accounts.ollamaCloudUsage.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/api/__tests__/admin.accounts.opencodeGoUsage.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/api/__tests__/admin.accounts.upstreamBillingProbe.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/api/__tests__/admin.channelMonitor.duplicate.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/api/__tests__/admin.emailBlacklist.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/api/__tests__/admin.grok.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/api/__tests__/admin.groups.duplicate.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/api/__tests__/admin.groups.usage-summary.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/api/__tests__/admin.proxies.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/api/__tests__/admin.subscriptions.bulk.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/api/__tests__/admin.system.rollback.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/api/__tests__/admin.users.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/api/__tests__/adminUIRequest.spec.ts` | `core/networks/__tests__/adminUIRequest.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/api/__tests__/auth-captcha-oauth-start.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/api/__tests__/auth-oauth-adoption.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/api/__tests__/channelMonitorV2.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/api/__tests__/client.spec.ts` | `core/networks/__tests__/client.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/api/__tests__/codex.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/api/__tests__/keys.bulkUpdate.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/api/__tests__/passkey.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/api/__tests__/payment.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/api/__tests__/redeem.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/api/__tests__/settings.authSourceDefaults.spec.ts` | `features/admin-settings/__tests__/settings.authSourceDefaults.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/api/__tests__/settings.paymentVisibleMethods.spec.ts` | `features/admin-settings/__tests__/settings.paymentVisibleMethods.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/api/__tests__/settings.wechatConnect.spec.ts` | `features/admin-settings/__tests__/settings.wechatConnect.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/api/__tests__/tokenRefresh.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/api/__tests__/user.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/api/adminUIRequest.ts` | `core/networks/adminUIRequest.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/api/announcements.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/api/auth.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/api/batchImage.ts` | `core/i18n/locales/en/batchImage.ts<br>core/i18n/locales/zh/batchImage.ts` | 多候选，需按 feature/调用方消歧 | 未核对 |
| `frontend/src/api/channelMonitor.ts` | `core/constants/channelMonitor.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/api/channelMonitorV2.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/api/channels.ts` | `core/i18n/locales/en/admin/channels.ts<br>core/i18n/locales/zh/admin/channels.ts` | 多候选，需按 feature/调用方消歧 | 未核对 |
| `frontend/src/api/client.ts` | `core/networks/client.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/api/codex.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/api/groups.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/api/index.ts` | `api/index.ts` | 同路径候选，尚未语义审计 | 未核对 |
| `frontend/src/api/keys.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/api/mcp.ts` | `core/i18n/locales/en/mcp.ts<br>core/i18n/locales/zh/mcp.ts` | 多候选，需按 feature/调用方消歧 | 未核对 |
| `frontend/src/api/modelPlaza.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/api/passkey.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/api/payment.ts` | `types/payment.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/api/redeem.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/api/setup.ts` | `__tests__/setup.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/api/subscriptions.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/api/tokenRefresh.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/api/totp.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/api/url.ts` | `core/networks/url.ts<br>core/utils/url.ts` | 多候选，需按 feature/调用方消歧 | 未核对 |
| `frontend/src/api/usage.ts` | `types/usage.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/api/user.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/assets/icons/airwallex.svg` | `assets/icons/airwallex.svg` | 同路径候选，尚未语义审计 | 未核对 |
| `frontend/src/assets/icons/alipay.svg` | `assets/icons/alipay.svg` | 同路径候选，尚未语义审计 | 未核对 |
| `frontend/src/assets/icons/easypay.svg` | `assets/icons/easypay.svg` | 同路径候选，尚未语义审计 | 未核对 |
| `frontend/src/assets/icons/payment.svg` | `assets/icons/payment.svg` | 同路径候选，尚未语义审计 | 未核对 |
| `frontend/src/assets/icons/stripe.svg` | `assets/icons/stripe.svg` | 同路径候选，尚未语义审计 | 未核对 |
| `frontend/src/assets/icons/wxpay.svg` | `assets/icons/wxpay.svg` | 同路径候选，尚未语义审计 | 未核对 |
| `frontend/src/components/AliyunCaptchaWidget.vue` | `features/auth/presentation/widgets/AliyunCaptchaWidget.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/CaptchaChallenge.vue` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/components/Guide/steps.ts` | `core/services/guide/steps.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/TencentCaptchaGate.vue` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/components/TurnstileWidget.vue` | `features/auth/presentation/widgets/TurnstileWidget.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/__tests__/AliyunCaptchaWidget.spec.ts` | `features/auth/__tests__/AliyunCaptchaWidget.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/__tests__/ApiKeyCreate.spec.ts` | `features/keys/__tests__/ApiKeyCreate.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/__tests__/Dashboard.spec.ts` | `features/dashboard-user/__tests__/Dashboard.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/__tests__/LoginForm.spec.ts` | `features/auth/__tests__/LoginForm.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/__tests__/TencentCaptchaGate.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/components/__tests__/TurnstileWidget.spec.ts` | `features/auth/__tests__/TurnstileWidget.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/account/AccountCapacityCell.vue` | `features/admin-accounts/presentation/widgets/AccountCapacityCell.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/account/AccountGroupsCell.vue` | `features/admin-accounts/presentation/widgets/AccountGroupsCell.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/account/AccountPriorityCell.vue` | `features/admin-accounts/presentation/widgets/AccountPriorityCell.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/account/AccountQuotaInfo.vue` | `features/admin-accounts/presentation/widgets/AccountQuotaInfo.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/account/AccountStatsModal.vue` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/components/account/AccountStatusIndicator.vue` | `features/admin-accounts/presentation/widgets/AccountStatusIndicator.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/account/AccountTestModal.vue` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/components/account/AccountTodayStatsCell.vue` | `features/admin-accounts/presentation/widgets/AccountTodayStatsCell.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/account/AccountUsageCell.vue` | `features/admin-accounts/presentation/widgets/AccountUsageCell.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/account/BulkEditAccountModal.vue` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/components/account/CNProviderBalanceCell.vue` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/components/account/CNProviderQuotaCell.vue` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/components/account/CapacityBadge.vue` | `features/admin-accounts/presentation/widgets/CapacityBadge.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/account/ClaudeResetCreditsCell.vue` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/components/account/CnBaseUrlPresets.vue` | `features/admin-accounts/presentation/widgets/CNBaseUrlPresets.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/account/CreateAccountModal.vue` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/components/account/EditAccountModal.vue` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/components/account/GrokBaseUrlPresets.vue` | `features/admin-accounts/presentation/widgets/GrokBaseUrlPresets.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/account/GrokModelDiagnosticsPanel.vue` | `features/admin-accounts/presentation/widgets/GrokModelDiagnosticsPanel.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/account/GrokQuotaProbeCell.vue` | `features/admin-accounts/presentation/widgets/GrokQuotaProbeCell.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/account/HeaderOverrideEditor.vue` | `features/admin-accounts/presentation/widgets/HeaderOverrideEditor.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/account/HeaderOverrideJsonTools.vue` | `features/admin-accounts/presentation/widgets/HeaderOverrideJsonTools.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/account/ModelWhitelistSelector.vue` | `features/admin-accounts/presentation/widgets/ModelWhitelistSelector.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/account/OAuthAuthorizationFlow.vue` | `features/admin-accounts/presentation/widgets/OAuthAuthorizationFlow.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/account/OllamaCloudUsageCell.vue` | `features/admin-accounts/presentation/widgets/OllamaCloudUsageCell.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/account/OllamaCloudUsageSettings.vue` | `features/admin-accounts/presentation/widgets/OllamaCloudUsageSettings.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/account/OpenAIImageSizeTiersField.vue` | `features/admin-accounts/presentation/widgets/OpenAIImageSizeTiersField.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/account/OpenAIQuotaResetCell.vue` | `features/admin-accounts/presentation/widgets/OpenAIQuotaResetCell.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/account/OpenAIReferralCell.vue` | `features/admin-accounts/presentation/widgets/OpenAIReferralCell.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/account/OpenCodeGoProtocolRulesEditor.vue` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/components/account/OpenCodeGoUsageCell.vue` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/components/account/QuotaBadge.vue` | `features/admin-accounts/presentation/widgets/QuotaBadge.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/account/QuotaDimensionRow.vue` | `features/admin-accounts/presentation/widgets/QuotaDimensionRow.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/account/QuotaLimitCard.vue` | `features/admin-accounts/presentation/widgets/QuotaLimitCard.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/account/QuotaNotifyToggle.vue` | `features/admin-accounts/presentation/widgets/QuotaNotifyToggle.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/account/ReAuthAccountModal.vue` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/components/account/SyncFromCrsModal.vue` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/components/account/TempUnschedStatusModal.vue` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/components/account/UpstreamBillingRateCell.vue` | `features/admin-accounts/presentation/widgets/UpstreamBillingRateCell.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/account/UpstreamRequestIdHeaderField.vue` | `features/admin-accounts/presentation/widgets/UpstreamRequestIdHeaderField.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/account/UsageProgressBar.vue` | `features/admin-accounts/presentation/widgets/UsageProgressBar.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/account/__tests__/AccountPriorityCell.spec.ts` | `features/admin-accounts/__tests__/AccountPriorityCell.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/account/__tests__/AccountStatusIndicator.spec.ts` | `features/admin-accounts/__tests__/AccountStatusIndicator.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/account/__tests__/AccountTestModal.spec.ts` | `features/admin-accounts/__tests__/AccountTestModal.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/account/__tests__/AccountUsageCell.spec.ts` | `features/admin-accounts/__tests__/AccountUsageCell.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/account/__tests__/BulkEditAccountModal.spec.ts` | `features/admin-accounts/__tests__/BulkEditAccountModal.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/account/__tests__/CNProviderBalanceCell.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/components/account/__tests__/CNProviderQuotaCell.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/components/account/__tests__/ClaudeResetCreditsCell.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/components/account/__tests__/CreateAccountModal.grok.spec.ts` | `features/admin-accounts/__tests__/CreateAccountModal.grok.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/account/__tests__/CreateAccountModal.spec.ts` | `features/admin-accounts/__tests__/CreateAccountModal.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/account/__tests__/EditAccountModal.grokMediaEligibility.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/components/account/__tests__/EditAccountModal.grokUpstream.spec.ts` | `features/admin-accounts/__tests__/EditAccountModal.grokUpstream.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/account/__tests__/EditAccountModal.spec.ts` | `features/admin-accounts/__tests__/EditAccountModal.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/account/__tests__/GrokModelDiagnosticsPanel.spec.ts` | `features/admin-accounts/__tests__/GrokModelDiagnosticsPanel.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/account/__tests__/GrokQuotaProbeCell.spec.ts` | `features/admin-accounts/__tests__/GrokQuotaProbeCell.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/account/__tests__/ModelWhitelistSelector.spec.ts` | `features/admin-accounts/__tests__/ModelWhitelistSelector.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/account/__tests__/OllamaCloudUsageCell.spec.ts` | `features/admin-accounts/__tests__/OllamaCloudUsageCell.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/account/__tests__/OllamaCloudUsageSettings.spec.ts` | `features/admin-accounts/__tests__/OllamaCloudUsageSettings.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/account/__tests__/OpenAIImageSizeTiersField.spec.ts` | `features/admin-accounts/__tests__/OpenAIImageSizeTiersField.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/account/__tests__/OpenAIQuotaResetCell.spark_shadow.spec.ts` | `features/admin-accounts/__tests__/OpenAIQuotaResetCell.spark_shadow.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/account/__tests__/OpenAIReferralCell.spec.ts` | `features/admin-accounts/presentation/widgets/__tests__/OpenAIReferralCell.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/account/__tests__/OpenAIReferralCell.transport.spec.ts` | `features/admin-accounts/presentation/widgets/__tests__/OpenAIReferralCell.transport.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/account/__tests__/OpenCodeGoProtocolRulesEditor.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/components/account/__tests__/OpenCodeGoUsageCell.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/components/account/__tests__/TempUnschedStatusModal.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/components/account/__tests__/UpstreamBillingRateCell.spec.ts` | `features/admin-accounts/__tests__/UpstreamBillingRateCell.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/account/__tests__/UpstreamRequestIdHeaderField.spec.ts` | `features/admin-accounts/__tests__/UpstreamRequestIdHeaderField.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/account/__tests__/UsageProgressBar.spec.ts` | `features/admin-accounts/__tests__/UsageProgressBar.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/account/__tests__/accountExpiry.spec.ts` | `features/admin-accounts/__tests__/accountExpiry.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/account/__tests__/credentialsBuilder.cnAdaptive.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/components/account/__tests__/credentialsBuilder.platformCatalog.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/components/account/__tests__/credentialsBuilder.spec.ts` | `features/admin-accounts/__tests__/credentialsBuilder.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/account/__tests__/longContextBilling.spec.ts` | `features/admin-accounts/__tests__/longContextBilling.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/account/accountExpiry.ts` | `features/admin-accounts/presentation/accountExpiry.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/account/credentialsBuilder.ts` | `features/admin-accounts/presentation/credentialsBuilder.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/account/index.ts` | `api/index.ts<br>api/admin/index.ts<br>common/widgets/index.ts<br>common/widgets/icons/index.ts` | 多候选，需按 feature/调用方消歧 | 未核对 |
| `frontend/src/components/account/longContextBilling.ts` | `features/admin-accounts/presentation/longContextBilling.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/account/openaiImageSizeTiers.ts` | `features/admin-accounts/presentation/openaiImageSizeTiers.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/auth/DingTalkOAuthSection.vue` | `features/auth/presentation/widgets/DingTalkOAuthSection.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/auth/EmailOAuthButtons.vue` | `features/auth/presentation/widgets/EmailOAuthButtons.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/auth/GitHubMark.vue` | `features/auth/presentation/widgets/GitHubMark.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/auth/GoogleMark.vue` | `features/auth/presentation/widgets/GoogleMark.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/auth/LinuxDoOAuthSection.vue` | `features/auth/presentation/widgets/LinuxDoOAuthSection.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/auth/LoginAgreementPrompt.vue` | `features/auth/presentation/widgets/LoginAgreementPrompt.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/auth/OidcOAuthSection.vue` | `features/auth/presentation/widgets/OidcOAuthSection.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/auth/PendingOAuthCreateAccountForm.vue` | `features/auth/presentation/widgets/PendingOAuthCreateAccountForm.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/auth/TotpLoginModal.vue` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/components/auth/TotpStepUpDialog.vue` | `features/auth/presentation/widgets/TotpStepUpDialog.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/auth/WechatOAuthSection.vue` | `features/auth/presentation/widgets/WechatOAuthSection.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/auth/__tests__/EmailOAuthButtons.spec.ts` | `features/auth/__tests__/EmailOAuthButtons.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/auth/__tests__/OAuthLoginSections.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/components/auth/__tests__/PendingOAuthCreateAccountForm.spec.ts` | `features/auth/__tests__/PendingOAuthCreateAccountForm.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/auth/__tests__/TotpLoginModal.spec.ts` | `features/auth/__tests__/TotpLoginModal.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/auth/__tests__/WechatOAuthSection.spec.ts` | `features/auth/__tests__/WechatOAuthSection.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/channels/AvailableChannelsTable.vue` | `features/channels-user/presentation/widgets/AvailableChannelsTable.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/channels/PricingRow.vue` | `features/channels-user/presentation/widgets/PricingRow.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/channels/SupportedModelChip.vue` | `features/channels-user/presentation/widgets/SupportedModelChip.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/channels/__tests__/AvailableChannelsTable.spec.ts` | `features/channels-user/__tests__/AvailableChannelsTable.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/channels/__tests__/SupportedModelChip.spec.ts` | `features/channels-user/__tests__/SupportedModelChip.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/charts/EndpointDistributionChart.vue` | `common/widgets/charts/EndpointDistributionChart.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/charts/GroupDistributionChart.vue` | `common/widgets/charts/GroupDistributionChart.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/charts/ModelDistributionChart.vue` | `common/widgets/charts/ModelDistributionChart.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/charts/TokenUsageTrend.vue` | `common/widgets/charts/TokenUsageTrend.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/charts/UserBreakdownSubTable.vue` | `common/widgets/charts/UserBreakdownSubTable.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/charts/__tests__/GroupDistributionChart.spec.ts` | `common/widgets/charts/__tests__/GroupDistributionChart.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/charts/__tests__/ModelDistributionChart.spec.ts` | `common/widgets/charts/__tests__/ModelDistributionChart.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/charts/__tests__/TokenUsageTrend.spec.ts` | `common/widgets/charts/__tests__/TokenUsageTrend.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/common/AnnouncementBell.vue` | `common/widgets/data/AnnouncementBell.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/common/AnnouncementPopup.vue` | `common/widgets/data/AnnouncementPopup.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/common/AutoRefreshButton.vue` | `common/widgets/data/AutoRefreshButton.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/common/BaseDialog.vue` | `common/widgets/feedback/BaseDialog.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/common/ConfirmDialog.vue` | `common/widgets/feedback/ConfirmDialog.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/common/DataTable.vue` | `common/widgets/data/DataTable.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/common/DateRangePicker.vue` | `common/widgets/forms/DateRangePicker.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/common/EmptyState.vue` | `common/widgets/feedback/EmptyState.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/common/ExportProgressDialog.vue` | `common/widgets/feedback/ExportProgressDialog.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/common/GrokFreeIcon.vue` | `common/widgets/icons/GrokFreeIcon.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/common/GroupBadge.vue` | `common/widgets/data/GroupBadge.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/common/GroupCapacityBadge.vue` | `common/widgets/data/GroupCapacityBadge.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/common/GroupOptionItem.vue` | `common/widgets/data/GroupOptionItem.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/common/GroupSelector.vue` | `common/widgets/data/GroupSelector.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/common/HelpTooltip.vue` | `common/widgets/feedback/HelpTooltip.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/common/ImageUpload.vue` | `common/widgets/data/ImageUpload.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/common/Input.vue` | `common/widgets/forms/Input.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/common/IpGeoBatchToolbar.vue` | `common/widgets/data/IpGeoBatchToolbar.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/common/IpGeoCell.vue` | `common/widgets/data/IpGeoCell.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/common/LoadingSpinner.vue` | `common/widgets/feedback/LoadingSpinner.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/common/LocaleSwitcher.vue` | `common/widgets/data/LocaleSwitcher.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/common/ModelIcon.vue` | `common/widgets/icons/ModelIcon.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/common/MonitorQuotaView.vue` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/components/common/NavigationProgress.vue` | `common/widgets/feedback/NavigationProgress.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/common/Pagination.vue` | `common/widgets/data/Pagination.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/common/PlatformIcon.vue` | `common/widgets/icons/PlatformIcon.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/common/PlatformTypeBadge.vue` | `common/widgets/icons/PlatformTypeBadge.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/common/ProxyAdBanner.vue` | `common/widgets/data/ProxyAdBanner.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/common/ProxySelector.vue` | `common/widgets/data/ProxySelector.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/common/README.md` | `common/README.md<br>common/widgets/README.md<br>common/widgets/layout/README.md<br>core/routes/README.md` | 多候选，需按 feature/调用方消歧 | 未核对 |
| `frontend/src/components/common/SearchInput.vue` | `common/widgets/forms/SearchInput.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/common/Select.vue` | `common/widgets/forms/Select.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/common/Skeleton.vue` | `common/widgets/feedback/Skeleton.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/common/StatCard.vue` | `common/widgets/data/StatCard.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/common/StatusBadge.vue` | `common/widgets/data/StatusBadge.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/common/SubscriptionProgressMini.vue` | `common/widgets/data/SubscriptionProgressMini.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/common/TextArea.vue` | `common/widgets/forms/TextArea.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/common/Toast.vue` | `common/widgets/feedback/Toast.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/common/Toggle.vue` | `common/widgets/forms/Toggle.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/common/VersionBadge.vue` | `common/widgets/data/VersionBadge.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/common/__tests__/AnnouncementBell.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/components/common/__tests__/AnnouncementPopup.spec.ts` | `common/widgets/data/__tests__/AnnouncementPopup.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/common/__tests__/BaseDialog.escape.spec.ts` | `common/widgets/feedback/__tests__/BaseDialog.escape.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/common/__tests__/BaseDialog.ids.spec.ts` | `common/widgets/feedback/__tests__/BaseDialog.ids.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/common/__tests__/BaseDialog.scrollLock.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/components/common/__tests__/BaseDialog.spec.ts` | `common/widgets/feedback/__tests__/BaseDialog.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/common/__tests__/DataTable.spec.ts` | `common/widgets/data/__tests__/DataTable.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/common/__tests__/DateRangePicker.dismiss.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/components/common/__tests__/DateRangePicker.midnight.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/components/common/__tests__/DateRangePicker.spec.ts` | `common/widgets/forms/__tests__/DateRangePicker.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/common/__tests__/GroupOptionItem.spec.ts` | `common/widgets/data/__tests__/GroupOptionItem.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/common/__tests__/GroupSelector.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/components/common/__tests__/HelpTooltip.spec.ts` | `common/widgets/feedback/__tests__/HelpTooltip.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/common/__tests__/ImageUpload.readOrder.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/components/common/__tests__/IpGeoCell.spec.ts` | `common/widgets/data/__tests__/IpGeoCell.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/common/__tests__/LocaleSwitcher.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/components/common/__tests__/MonitorQuotaView.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/components/common/__tests__/NavigationProgress.spec.ts` | `common/widgets/feedback/__tests__/NavigationProgress.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/common/__tests__/Pagination.jump.spec.ts` | `common/widgets/data/__tests__/Pagination.jump.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/common/__tests__/PlatformTypeBadge.grok.spec.ts` | `common/widgets/icons/__tests__/PlatformTypeBadge.grok.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/common/__tests__/PlatformTypeBadge.openaiPlans.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/components/common/__tests__/ProxySelector.testing.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/components/common/__tests__/SearchInput.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/components/common/__tests__/Select.ime.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/components/common/__tests__/Select.keyboard.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/components/common/__tests__/Select.searchHighlight.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/components/common/__tests__/Select.spec.ts` | `common/widgets/forms/__tests__/Select.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/common/__tests__/SubscriptionProgressMini.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/components/common/__tests__/disabledSelectors.spec.ts` | `common/widgets/forms/__tests__/disabledSelectors.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/common/index.ts` | `api/index.ts<br>api/admin/index.ts<br>common/widgets/index.ts<br>common/widgets/icons/index.ts` | 多候选，需按 feature/调用方消歧 | 未核对 |
| `frontend/src/components/common/types.ts` | `common/widgets/model-attributes/types.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/icons/Icon.vue` | `common/widgets/icons/Icon.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/icons/index.ts` | `api/index.ts<br>api/admin/index.ts<br>common/widgets/index.ts<br>common/widgets/icons/index.ts` | 多候选，需按 feature/调用方消歧 | 未核对 |
| `frontend/src/components/keys/BulkEditKeysModal.vue` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/components/keys/EndpointPopover.vue` | `features/keys/presentation/widgets/EndpointPopover.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/keys/UseKeyModal.vue` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/components/keys/__tests__/BulkEditKeysModal.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/components/keys/__tests__/EndpointPopover.spec.ts` | `features/keys/__tests__/EndpointPopover.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/keys/__tests__/UseKeyModal.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/components/layout/AppHeader.vue` | `common/widgets/layout/AppHeader.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/layout/AppLayout.vue` | `common/widgets/layout/AppLayout.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/layout/AppSidebar.vue` | `common/widgets/layout/AppSidebar.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/layout/AuthLayout.vue` | `common/widgets/layout/AuthLayout.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/layout/EXAMPLES.md` | `common/widgets/layout/EXAMPLES.md` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/layout/INTEGRATION.md` | `common/widgets/layout/INTEGRATION.md` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/layout/README.md` | `common/README.md<br>common/widgets/README.md<br>common/widgets/layout/README.md<br>core/routes/README.md` | 多候选，需按 feature/调用方消歧 | 未核对 |
| `frontend/src/components/layout/TablePageLayout.vue` | `common/widgets/layout/TablePageLayout.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/layout/__tests__/AppSidebar.spec.ts` | `common/widgets/layout/__tests__/AppSidebar.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/layout/__tests__/TablePageLayout.spec.ts` | `common/widgets/layout/__tests__/TablePageLayout.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/layout/__tests__/docUrlSanitization.spec.ts` | `common/widgets/layout/__tests__/docUrlSanitization.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/layout/__tests__/siteLogoSanitization.spec.ts` | `common/widgets/layout/__tests__/siteLogoSanitization.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/layout/index.ts` | `api/index.ts<br>api/admin/index.ts<br>common/widgets/index.ts<br>common/widgets/icons/index.ts` | 多候选，需按 feature/调用方消歧 | 未核对 |
| `frontend/src/components/modelPlaza/ModelPlazaContent.vue` | `features/model-plaza/presentation/widgets/ModelPlazaContent.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/modelPlaza/PlazaFilterBar.vue` | `features/model-plaza/presentation/widgets/PlazaFilterBar.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/modelPlaza/PlazaGroupSection.vue` | `features/model-plaza/presentation/widgets/PlazaGroupSection.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/modelPlaza/PlazaModelPricingTable.vue` | `features/model-plaza/presentation/widgets/PlazaModelPricingTable.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/modelPlaza/PlazaNavBar.vue` | `features/model-plaza/presentation/widgets/PlazaNavBar.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/modelPlaza/__tests__/PlazaGroupSection.spec.ts` | `features/model-plaza/__tests__/PlazaGroupSection.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/modelPlaza/__tests__/PlazaModelPricingTable.spec.ts` | `features/model-plaza/__tests__/PlazaModelPricingTable.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/payment/AmountInput.vue` | `features/billing/presentation/widgets/AmountInput.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/payment/OrderStatusBadge.vue` | `features/billing/presentation/widgets/OrderStatusBadge.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/payment/OrderTable.vue` | `features/billing/presentation/widgets/OrderTable.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/payment/PaymentMethodSelector.vue` | `features/billing/presentation/widgets/PaymentMethodSelector.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/payment/PaymentProviderDialog.vue` | `features/billing/presentation/widgets/PaymentProviderDialog.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/payment/PaymentProviderList.vue` | `features/billing/presentation/widgets/PaymentProviderList.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/payment/PaymentQRDialog.vue` | `features/billing/presentation/widgets/PaymentQRDialog.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/payment/PaymentStatusPanel.vue` | `features/billing/presentation/widgets/PaymentStatusPanel.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/payment/ProviderCard.vue` | `features/billing/presentation/widgets/ProviderCard.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/payment/StripePaymentInline.vue` | `features/billing/presentation/widgets/StripePaymentInline.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/payment/SubscriptionPlanCard.vue` | `features/subscriptions/presentation/widgets/SubscriptionPlanCard.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/payment/ToggleSwitch.vue` | `features/billing/presentation/widgets/ToggleSwitch.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/payment/__tests__/AmountInput.spec.ts` | `features/billing/__tests__/AmountInput.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/payment/__tests__/PaymentMethodSelector.spec.ts` | `features/billing/__tests__/PaymentMethodSelector.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/payment/__tests__/PaymentProviderDialog.spec.ts` | `features/billing/__tests__/PaymentProviderDialog.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/payment/__tests__/PaymentQRDialog.spec.ts` | `features/billing/__tests__/PaymentQRDialog.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/payment/__tests__/PaymentStatusPanel.spec.ts` | `features/billing/__tests__/PaymentStatusPanel.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/payment/__tests__/SubscriptionPlanCard.spec.ts` | `features/subscriptions/__tests__/SubscriptionPlanCard.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/payment/__tests__/alipayDeepLink.spec.ts` | `features/billing/__tests__/alipayDeepLink.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/payment/__tests__/currency.spec.ts` | `features/billing/__tests__/currency.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/payment/__tests__/paymentCountdown.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/components/payment/__tests__/paymentFlow.spec.ts` | `features/billing/__tests__/paymentFlow.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/payment/__tests__/providerConfig.spec.ts` | `features/billing/__tests__/providerConfig.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/payment/__tests__/validity.spec.ts` | `features/billing/__tests__/validity.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/payment/alipayDeepLink.ts` | `features/billing/presentation/utils/alipayDeepLink.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/payment/currency.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/components/payment/orderUtils.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/components/payment/paymentFlow.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/components/payment/providerConfig.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/components/payment/validity.ts` | `features/billing/presentation/utils/validity.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/user/MonitorDetailDialog.vue` | `features/channel-monitor-user/presentation/widgets/MonitorDetailDialog.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/user/PlatformCostCell.vue` | `features/subscriptions/presentation/widgets/PlatformCostCell.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/user/PlatformUsageBreakdown.vue` | `features/subscriptions/presentation/widgets/PlatformUsageBreakdown.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/user/UserAttributeForm.vue` | `features/admin-users/presentation/widgets/UserAttributeForm.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/user/UserAttributesConfigModal.vue` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/components/user/UserConcurrencyCell.vue` | `features/admin-users/presentation/widgets/UserConcurrencyCell.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/user/UserErrorDetailModal.vue` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/components/user/UserErrorRequestsTable.vue` | `features/usage/presentation/widgets/UserErrorRequestsTable.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/user/UserPlatformQuotaCell.vue` | `features/subscriptions/presentation/widgets/UserPlatformQuotaCell.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/user/__tests__/MonitorCard.quota.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/components/user/__tests__/MonitorDetailDialog.spec.ts` | `features/channel-monitor-user/__tests__/MonitorDetailDialog.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/user/__tests__/UserAttributeForm.race.spec.ts` | `features/admin-users/__tests__/UserAttributeForm.race.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/user/__tests__/UserAttributeForm.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/components/user/__tests__/UserAttributesConfigModal.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/components/user/__tests__/UserErrorDetailModal.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/components/user/__tests__/UserPlatformQuotaCell.spec.ts` | `features/subscriptions/__tests__/UserPlatformQuotaCell.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/user/dashboard/UserDashboardCharts.vue` | `features/dashboard-user/presentation/widgets/UserDashboardCharts.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/user/dashboard/UserDashboardQuickActions.vue` | `features/dashboard-user/presentation/widgets/UserDashboardQuickActions.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/user/dashboard/UserDashboardRecentUsage.vue` | `features/dashboard-user/presentation/widgets/UserDashboardRecentUsage.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/user/dashboard/UserDashboardStats.vue` | `features/dashboard-user/presentation/widgets/UserDashboardStats.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/user/dashboard/__tests__/UserDashboardStats.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/components/user/monitor/MonitorAvailabilityRow.vue` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/components/user/monitor/MonitorCard.vue` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/components/user/monitor/MonitorCardGrid.vue` | `features/channel-monitor-user/presentation/widgets/MonitorCardGrid.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/user/monitor/MonitorHero.vue` | `features/channel-monitor-user/presentation/widgets/MonitorHero.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/user/monitor/MonitorMetricPair.vue` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/components/user/monitor/MonitorTimeline.vue` | `features/channel-monitor-user/presentation/widgets/MonitorTimeline.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/user/monitor/ProviderIcon.vue` | `features/channel-monitor-user/presentation/widgets/ProviderIcon.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/user/profile/ProfileAccountBindingsCard.vue` | `features/profile/presentation/widgets/ProfileAccountBindingsCard.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/user/profile/ProfileAvatarCard.vue` | `features/profile/presentation/widgets/ProfileAvatarCard.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/user/profile/ProfileBalanceNotifyCard.vue` | `features/profile/presentation/widgets/ProfileBalanceNotifyCard.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/user/profile/ProfileEditForm.vue` | `features/profile/presentation/widgets/ProfileEditForm.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/user/profile/ProfileIdentityBindingsSection.vue` | `features/profile/presentation/widgets/ProfileIdentityBindingsSection.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/user/profile/ProfileInfoCard.vue` | `features/profile/presentation/widgets/ProfileInfoCard.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/user/profile/ProfilePasskeyCard.vue` | `features/passkeys/presentation/widgets/ProfilePasskeyCard.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/user/profile/ProfilePasswordForm.vue` | `features/profile/presentation/widgets/ProfilePasswordForm.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/user/profile/ProfileTotpCard.vue` | `features/profile/presentation/widgets/ProfileTotpCard.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/user/profile/TotpDisableDialog.vue` | `features/profile/presentation/widgets/TotpDisableDialog.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/user/profile/TotpSetupModal.vue` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/components/user/profile/__tests__/ProfileAvatarCard.spec.ts` | `features/profile/__tests__/ProfileAvatarCard.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/user/profile/__tests__/ProfileBalanceNotifyCard.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/components/user/profile/__tests__/ProfileEditForm.draft.spec.ts` | `features/profile/presentation/widgets/__tests__/ProfileEditForm.draft.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/user/profile/__tests__/ProfileEditForm.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/components/user/profile/__tests__/ProfileIdentityBindingsSection.spec.ts` | `features/profile/__tests__/ProfileIdentityBindingsSection.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/user/profile/__tests__/ProfileInfoCard.spec.ts` | `features/profile/__tests__/ProfileInfoCard.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/user/profile/__tests__/ProfilePasswordForm.spec.ts` | `features/profile/__tests__/ProfilePasswordForm.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/user/profile/__tests__/Totp.errors.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/components/user/profile/__tests__/TotpSetupModal.inputs.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/components/user/profile/__tests__/totp-timer-cleanup.spec.ts` | `features/profile/__tests__/totp-timer-cleanup.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/composables/__tests__/antigravityMappings.retry.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/composables/__tests__/useAntigravityOAuth.spec.ts` | `features/admin-accounts/presentation/composables/__tests__/useAntigravityOAuth.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/composables/__tests__/useBatchImageAccess.retry.spec.ts` | `features/batch-image/presentation/composables/__tests__/useBatchImageAccess.retry.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/composables/__tests__/useClipboard.spec.ts` | `common/composables/__tests__/useClipboard.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/composables/__tests__/useForm.spec.ts` | `common/composables/__tests__/useForm.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/composables/__tests__/useGeminiOAuth.errors.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/composables/__tests__/useGrokOAuth.spec.ts` | `features/admin-accounts/presentation/composables/__tests__/useGrokOAuth.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/composables/__tests__/useKeyedDebouncedSearch.spec.ts` | `common/composables/__tests__/useKeyedDebouncedSearch.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/composables/__tests__/useModelWhitelist.spec.ts` | `features/admin-accounts/presentation/composables/__tests__/useModelWhitelist.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/composables/__tests__/useNavigationLoading.spec.ts` | `common/composables/__tests__/useNavigationLoading.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/composables/__tests__/useOpenAIOAuth.spec.ts` | `features/admin-accounts/presentation/composables/__tests__/useOpenAIOAuth.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/composables/__tests__/usePersistedPageSize.spec.ts` | `common/composables/__tests__/usePersistedPageSize.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/composables/__tests__/useRoutePrefetch.spec.ts` | `common/composables/__tests__/useRoutePrefetch.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/composables/__tests__/useStepUp.spec.ts` | `common/composables/__tests__/useStepUp.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/composables/__tests__/useSwipeSelect.spec.ts` | `common/composables/__tests__/useSwipeSelect.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/composables/__tests__/useTableLoader.spec.ts` | `common/composables/__tests__/useTableLoader.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/composables/useAccountOAuth.ts` | `features/admin-accounts/presentation/composables/useAccountOAuth.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/composables/useAdminAccessKeyPermissions.ts` | `features/admin-settings/presentation/composables/useAdminAccessKeyPermissions.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/composables/useAntigravityOAuth.ts` | `features/admin-accounts/presentation/composables/useAntigravityOAuth.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/composables/useAutoRefresh.ts` | `common/composables/useAutoRefresh.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/composables/useBatchImageAccess.ts` | `features/batch-image/presentation/composables/useBatchImageAccess.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/composables/useChannelMonitorFormat.ts` | `features/channel-monitor-user/presentation/composables/useChannelMonitorFormat.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/composables/useClipboard.ts` | `common/composables/useClipboard.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/composables/useForm.ts` | `common/composables/useForm.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/composables/useGeminiOAuth.ts` | `features/admin-accounts/presentation/composables/useGeminiOAuth.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/composables/useGrokOAuth.ts` | `features/admin-accounts/presentation/composables/useGrokOAuth.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/composables/useKeyedDebouncedSearch.ts` | `common/composables/useKeyedDebouncedSearch.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/composables/useModelWhitelist.ts` | `features/admin-accounts/presentation/composables/useModelWhitelist.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/composables/useNavigationLoading.ts` | `common/composables/useNavigationLoading.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/composables/useOnboardingTour.ts` | `core/services/useOnboardingTour.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/composables/useOpenAIOAuth.ts` | `features/admin-accounts/presentation/composables/useOpenAIOAuth.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/composables/usePersistedPageSize.ts` | `common/composables/usePersistedPageSize.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/composables/useQuotaNotifyState.ts` | `features/admin-accounts/presentation/composables/useQuotaNotifyState.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/composables/useRoutePrefetch.ts` | `common/composables/useRoutePrefetch.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/composables/useStepUp.ts` | `common/composables/useStepUp.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/composables/useSwipeSelect.ts` | `common/composables/useSwipeSelect.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/composables/useTableLoader.ts` | `common/composables/useTableLoader.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/composables/useTableSelection.ts` | `common/composables/useTableSelection.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/constants/__tests__/platforms.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/constants/account.ts` | `core/constants/account.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/constants/channel.ts` | `core/constants/channel.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/constants/channelMonitor.ts` | `core/constants/channelMonitor.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/constants/platformCatalog.builtin.json` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/constants/platformCatalog.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/constants/platforms.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/features/channel-monitor-v2/FilterMultiSelect.vue` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/features/channel-monitor-v2/MetricCell.vue` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/features/channel-monitor-v2/MonitorRankBadge.vue` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/features/channel-monitor-v2/MonitorSettingsPanel.vue` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/features/channel-monitor-v2/MonitorTrendChart.vue` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/features/channel-monitor-v2/RelayPulseMatrix.vue` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/features/channel-monitor-v2/__tests__/MetricCell.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/features/channel-monitor-v2/__tests__/MonitorSettingsPanel.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/features/channel-monitor-v2/__tests__/RelayPulseMatrix.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/features/channel-monitor-v2/__tests__/designSystem.structure.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/features/channel-monitor-v2/__tests__/monitorFormat.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/features/channel-monitor-v2/__tests__/monitorZoom.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/features/channel-monitor-v2/monitorFormat.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/features/channel-monitor-v2/monitorZoom.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/features/prompt-audit/PromptAuditView.vue` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/features/prompt-audit/__tests__/PromptAuditView.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/features/prompt-audit/__tests__/api.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/features/prompt-audit/__tests__/components.spec.ts` | `features/prompt-audit/__tests__/components.spec.ts` | 同路径候选，尚未语义审计 | 未核对 |
| `frontend/src/features/prompt-audit/__tests__/integrationSurface.spec.ts` | `features/prompt-audit/__tests__/integrationSurface.spec.ts` | 同路径候选，尚未语义审计 | 未核对 |
| `frontend/src/features/prompt-audit/__tests__/viewModel.spec.ts` | `features/prompt-audit/__tests__/viewModel.spec.ts` | 同路径候选，尚未语义审计 | 未核对 |
| `frontend/src/features/prompt-audit/api.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/features/prompt-audit/components/EndpointPool.vue` | `features/prompt-audit/presentation/widgets/EndpointPool.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/features/prompt-audit/components/EventDetailDialog.vue` | `features/prompt-audit/presentation/widgets/EventDetailDialog.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/features/prompt-audit/components/EventWorkspace.vue` | `features/prompt-audit/presentation/widgets/EventWorkspace.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/features/prompt-audit/components/FilterDeleteDialog.vue` | `features/prompt-audit/presentation/widgets/FilterDeleteDialog.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/features/prompt-audit/components/PolicyPanel.vue` | `features/prompt-audit/presentation/widgets/PolicyPanel.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/features/prompt-audit/components/RuntimeOverview.vue` | `features/prompt-audit/presentation/widgets/RuntimeOverview.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/features/prompt-audit/types.ts` | `common/widgets/model-attributes/types.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/features/prompt-audit/viewModel.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/i18n/__tests__/ipGeoLocales.spec.ts` | `core/i18n/__tests__/ipGeoLocales.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/i18n/__tests__/localeKeyCompleteness.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/i18n/__tests__/localesMessageCompile.spec.ts` | `core/i18n/__tests__/localesMessageCompile.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/i18n/__tests__/localesNoKeyCollision.spec.ts` | `core/i18n/__tests__/localesNoKeyCollision.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/i18n/__tests__/openaiFastPolicyLocales.spec.ts` | `core/i18n/__tests__/openaiFastPolicyLocales.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/i18n/__tests__/opsLocaleKeys.spec.ts` | `core/i18n/__tests__/opsLocaleKeys.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/i18n/__tests__/riskControlLocales.spec.ts` | `core/i18n/__tests__/riskControlLocales.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/i18n/__tests__/usageServiceTierLocales.spec.ts` | `core/i18n/__tests__/usageServiceTierLocales.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/i18n/__tests__/wsModeLocaleDesc.spec.ts` | `core/i18n/__tests__/wsModeLocaleDesc.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/i18n/index.ts` | `api/index.ts<br>api/admin/index.ts<br>common/widgets/index.ts<br>common/widgets/icons/index.ts` | 多候选，需按 feature/调用方消歧 | 未核对 |
| `frontend/src/i18n/locales/en/admin/accounts.ts` | `core/i18n/locales/en/admin/accounts.ts<br>core/i18n/locales/zh/admin/accounts.ts` | 多候选，需按 feature/调用方消歧 | 未核对 |
| `frontend/src/i18n/locales/en/admin/audit.ts` | `core/i18n/locales/en/admin/audit.ts<br>core/i18n/locales/zh/admin/audit.ts` | 多候选，需按 feature/调用方消歧 | 未核对 |
| `frontend/src/i18n/locales/en/admin/channels.ts` | `core/i18n/locales/en/admin/channels.ts<br>core/i18n/locales/zh/admin/channels.ts` | 多候选，需按 feature/调用方消歧 | 未核对 |
| `frontend/src/i18n/locales/en/admin/index.ts` | `api/index.ts<br>api/admin/index.ts<br>common/widgets/index.ts<br>common/widgets/icons/index.ts` | 多候选，需按 feature/调用方消歧 | 未核对 |
| `frontend/src/i18n/locales/en/admin/ops.ts` | `core/i18n/locales/en/admin/ops.ts<br>core/i18n/locales/zh/admin/ops.ts` | 多候选，需按 feature/调用方消歧 | 未核对 |
| `frontend/src/i18n/locales/en/admin/overview.ts` | `core/i18n/locales/en/admin/overview.ts<br>core/i18n/locales/zh/admin/overview.ts` | 多候选，需按 feature/调用方消歧 | 未核对 |
| `frontend/src/i18n/locales/en/admin/plugins.ts` | `core/i18n/locales/en/admin/plugins.ts<br>core/i18n/locales/zh/admin/plugins.ts` | 多候选，需按 feature/调用方消歧 | 未核对 |
| `frontend/src/i18n/locales/en/admin/promptAudit.ts` | `core/i18n/locales/en/admin/promptAudit.ts<br>core/i18n/locales/zh/admin/promptAudit.ts` | 多候选，需按 feature/调用方消歧 | 未核对 |
| `frontend/src/i18n/locales/en/admin/resources.ts` | `core/i18n/locales/en/admin/resources.ts<br>core/i18n/locales/zh/admin/resources.ts` | 多候选，需按 feature/调用方消歧 | 未核对 |
| `frontend/src/i18n/locales/en/admin/settings.ts` | `core/i18n/locales/en/admin/settings.ts<br>core/i18n/locales/zh/admin/settings.ts` | 多候选，需按 feature/调用方消歧 | 未核对 |
| `frontend/src/i18n/locales/en/adminAccessKeys.ts` | `core/i18n/locales/en/admin/adminAccessKeys.ts<br>core/i18n/locales/zh/admin/adminAccessKeys.ts` | 多候选，需按 feature/调用方消歧 | 未核对 |
| `frontend/src/i18n/locales/en/batchImage.ts` | `core/i18n/locales/en/batchImage.ts<br>core/i18n/locales/zh/batchImage.ts` | 多候选，需按 feature/调用方消歧 | 未核对 |
| `frontend/src/i18n/locales/en/channelMonitorV2.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/i18n/locales/en/common.ts` | `core/i18n/locales/en/common.ts<br>core/i18n/locales/zh/common.ts<br>types/common.ts` | 多候选，需按 feature/调用方消歧 | 未核对 |
| `frontend/src/i18n/locales/en/dashboard.ts` | `core/i18n/locales/en/dashboard.ts<br>core/i18n/locales/zh/dashboard.ts` | 多候选，需按 feature/调用方消歧 | 未核对 |
| `frontend/src/i18n/locales/en/index.ts` | `api/index.ts<br>api/admin/index.ts<br>common/widgets/index.ts<br>common/widgets/icons/index.ts` | 多候选，需按 feature/调用方消歧 | 未核对 |
| `frontend/src/i18n/locales/en/landing.ts` | `core/i18n/locales/en/landing.ts<br>core/i18n/locales/zh/landing.ts` | 多候选，需按 feature/调用方消歧 | 未核对 |
| `frontend/src/i18n/locales/en/mcp.ts` | `core/i18n/locales/en/mcp.ts<br>core/i18n/locales/zh/mcp.ts` | 多候选，需按 feature/调用方消歧 | 未核对 |
| `frontend/src/i18n/locales/en/misc.ts` | `core/i18n/locales/en/misc.ts<br>core/i18n/locales/zh/misc.ts` | 多候选，需按 feature/调用方消歧 | 未核对 |
| `frontend/src/i18n/locales/zh/admin/accounts.ts` | `core/i18n/locales/en/admin/accounts.ts<br>core/i18n/locales/zh/admin/accounts.ts` | 多候选，需按 feature/调用方消歧 | 未核对 |
| `frontend/src/i18n/locales/zh/admin/audit.ts` | `core/i18n/locales/en/admin/audit.ts<br>core/i18n/locales/zh/admin/audit.ts` | 多候选，需按 feature/调用方消歧 | 未核对 |
| `frontend/src/i18n/locales/zh/admin/channels.ts` | `core/i18n/locales/en/admin/channels.ts<br>core/i18n/locales/zh/admin/channels.ts` | 多候选，需按 feature/调用方消歧 | 未核对 |
| `frontend/src/i18n/locales/zh/admin/index.ts` | `api/index.ts<br>api/admin/index.ts<br>common/widgets/index.ts<br>common/widgets/icons/index.ts` | 多候选，需按 feature/调用方消歧 | 未核对 |
| `frontend/src/i18n/locales/zh/admin/ops.ts` | `core/i18n/locales/en/admin/ops.ts<br>core/i18n/locales/zh/admin/ops.ts` | 多候选，需按 feature/调用方消歧 | 未核对 |
| `frontend/src/i18n/locales/zh/admin/overview.ts` | `core/i18n/locales/en/admin/overview.ts<br>core/i18n/locales/zh/admin/overview.ts` | 多候选，需按 feature/调用方消歧 | 未核对 |
| `frontend/src/i18n/locales/zh/admin/plugins.ts` | `core/i18n/locales/en/admin/plugins.ts<br>core/i18n/locales/zh/admin/plugins.ts` | 多候选，需按 feature/调用方消歧 | 未核对 |
| `frontend/src/i18n/locales/zh/admin/promptAudit.ts` | `core/i18n/locales/en/admin/promptAudit.ts<br>core/i18n/locales/zh/admin/promptAudit.ts` | 多候选，需按 feature/调用方消歧 | 未核对 |
| `frontend/src/i18n/locales/zh/admin/resources.ts` | `core/i18n/locales/en/admin/resources.ts<br>core/i18n/locales/zh/admin/resources.ts` | 多候选，需按 feature/调用方消歧 | 未核对 |
| `frontend/src/i18n/locales/zh/admin/settings.ts` | `core/i18n/locales/en/admin/settings.ts<br>core/i18n/locales/zh/admin/settings.ts` | 多候选，需按 feature/调用方消歧 | 未核对 |
| `frontend/src/i18n/locales/zh/adminAccessKeys.ts` | `core/i18n/locales/en/admin/adminAccessKeys.ts<br>core/i18n/locales/zh/admin/adminAccessKeys.ts` | 多候选，需按 feature/调用方消歧 | 未核对 |
| `frontend/src/i18n/locales/zh/batchImage.ts` | `core/i18n/locales/en/batchImage.ts<br>core/i18n/locales/zh/batchImage.ts` | 多候选，需按 feature/调用方消歧 | 未核对 |
| `frontend/src/i18n/locales/zh/channelMonitorV2.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/i18n/locales/zh/common.ts` | `core/i18n/locales/en/common.ts<br>core/i18n/locales/zh/common.ts<br>types/common.ts` | 多候选，需按 feature/调用方消歧 | 未核对 |
| `frontend/src/i18n/locales/zh/dashboard.ts` | `core/i18n/locales/en/dashboard.ts<br>core/i18n/locales/zh/dashboard.ts` | 多候选，需按 feature/调用方消歧 | 未核对 |
| `frontend/src/i18n/locales/zh/index.ts` | `api/index.ts<br>api/admin/index.ts<br>common/widgets/index.ts<br>common/widgets/icons/index.ts` | 多候选，需按 feature/调用方消歧 | 未核对 |
| `frontend/src/i18n/locales/zh/landing.ts` | `core/i18n/locales/en/landing.ts<br>core/i18n/locales/zh/landing.ts` | 多候选，需按 feature/调用方消歧 | 未核对 |
| `frontend/src/i18n/locales/zh/mcp.ts` | `core/i18n/locales/en/mcp.ts<br>core/i18n/locales/zh/mcp.ts` | 多候选，需按 feature/调用方消歧 | 未核对 |
| `frontend/src/i18n/locales/zh/misc.ts` | `core/i18n/locales/en/misc.ts<br>core/i18n/locales/zh/misc.ts` | 多候选，需按 feature/调用方消歧 | 未核对 |
| `frontend/src/main.ts` | `main.ts` | 同路径候选，尚未语义审计 | 未核对 |
| `frontend/src/router/README.md` | `common/README.md<br>common/widgets/README.md<br>common/widgets/layout/README.md<br>core/routes/README.md` | 多候选，需按 feature/调用方消歧 | 未核对 |
| `frontend/src/router/__tests__/feature-access.spec.ts` | `core/routes/__tests__/feature-access.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/router/__tests__/guards.spec.ts` | `core/routes/__tests__/guards.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/router/__tests__/mcp-route.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/router/__tests__/title.spec.ts` | `core/routes/__tests__/title.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/router/__tests__/wechat-route.spec.ts` | `core/routes/__tests__/wechat-route.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/router/index.ts` | `api/index.ts<br>api/admin/index.ts<br>common/widgets/index.ts<br>common/widgets/icons/index.ts` | 多候选，需按 feature/调用方消歧 | 未核对 |
| `frontend/src/router/meta.d.ts` | `core/routes/meta.d.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/router/setupRedirect.ts` | `core/routes/setupRedirect.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/router/title.ts` | `core/routes/title.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/stores/README.md` | `common/README.md<br>common/widgets/README.md<br>common/widgets/layout/README.md<br>core/routes/README.md` | 多候选，需按 feature/调用方消歧 | 未核对 |
| `frontend/src/stores/__tests__/adminCompliance.reset.spec.ts` | `features/admin-settings/presentation/stores/__tests__/adminCompliance.reset.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/stores/__tests__/adminSettings.retry.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/stores/__tests__/announcements.fetch.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/stores/__tests__/announcements.markAll.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/stores/__tests__/app.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/stores/__tests__/auth.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/stores/__tests__/payment.config.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/stores/__tests__/subscriptions.clear.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/stores/__tests__/subscriptions.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/stores/adminCompliance.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/stores/adminSettings.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/stores/announcements.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/stores/app.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/stores/auth.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/stores/index.ts` | `stores/index.ts` | 同路径候选，尚未语义审计 | 未核对 |
| `frontend/src/stores/onboarding.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/stores/payment.ts` | `types/payment.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/stores/subscriptions.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/style.css` | `core/themes/style.css` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/styles/announcement-markdown.css` | `core/themes/announcement-markdown.css` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/styles/onboarding.css` | `core/themes/onboarding.css` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/types/global.d.ts` | `types/global.d.ts` | 同路径候选，尚未语义审计 | 未核对 |
| `frontend/src/types/index.ts` | `types/index.ts` | 同路径候选，尚未语义审计 | 未核对 |
| `frontend/src/types/openaiReferrals.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/types/payment.ts` | `types/payment.ts` | 同路径候选，尚未语义审计 | 未核对 |
| `frontend/src/utils/__tests__/accountSelection.spec.ts` | `features/admin-accounts/__tests__/accountSelection.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/utils/__tests__/accountUsageRefresh.spec.ts` | `core/utils/__tests__/accountUsageRefresh.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/utils/__tests__/authError.spec.ts` | `core/utils/__tests__/authError.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/utils/__tests__/billingMode.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/utils/__tests__/branding.spec.ts` | `core/services/__tests__/branding.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/utils/__tests__/ccswitchImport.antigravityUrl.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/utils/__tests__/ccswitchImport.spec.ts` | `core/utils/__tests__/ccswitchImport.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/utils/__tests__/codexCatalogConfig.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/utils/__tests__/device.spec.ts` | `core/utils/__tests__/device.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/utils/__tests__/embedded-url.spec.ts` | `core/utils/__tests__/embedded-url.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/utils/__tests__/featureFlags.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/utils/__tests__/floatingPanel.spec.ts` | `core/utils/__tests__/floatingPanel.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/utils/__tests__/formatBytes.spec.ts` | `core/utils/__tests__/formatBytes.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/utils/__tests__/formatCompactNumber.spec.ts` | `core/utils/__tests__/formatCompactNumber.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/utils/__tests__/formatDateLocalInput.spec.ts` | `core/utils/__tests__/formatDateLocalInput.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/utils/__tests__/formatDateTimeLocalInput.spec.ts` | `core/utils/__tests__/formatDateTimeLocalInput.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/utils/__tests__/formatDateTimeToMinute.spec.ts` | `core/utils/__tests__/formatDateTimeToMinute.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/utils/__tests__/formatMultiplier.spec.ts` | `core/utils/__tests__/formatMultiplier.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/utils/__tests__/formatReasoningEffort.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/utils/__tests__/geminiExplicitCache.spec.ts` | `features/admin-accounts/__tests__/geminiExplicitCache.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/utils/__tests__/intervalPrices.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/utils/__tests__/ipGeoLookup.spec.ts` | `core/utils/__tests__/ipGeoLookup.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/utils/__tests__/latencyHealth.spec.ts` | `core/utils/__tests__/latencyHealth.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/utils/__tests__/oauthAffiliate.spec.ts` | `core/utils/__tests__/oauthAffiliate.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/utils/__tests__/openaiWsMode.spec.ts` | `core/utils/__tests__/openaiWsMode.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/utils/__tests__/pricing.formatScaled.spec.ts` | `core/utils/__tests__/pricing.formatScaled.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/utils/__tests__/proxyExpiry.boundary.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/utils/__tests__/proxyExpiry.spec.ts` | `core/utils/__tests__/proxyExpiry.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/utils/__tests__/rechargeBonus.spec.ts` | `features/billing/__tests__/rechargeBonus.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/utils/__tests__/registrationEmailBlacklist.spec.ts` | `features/admin-settings/__tests__/registrationEmailBlacklist.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/utils/__tests__/registrationEmailPolicy.spec.ts` | `core/utils/__tests__/registrationEmailPolicy.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/utils/__tests__/siteBillingMode.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/utils/__tests__/stableObjectKey.spec.ts` | `core/utils/__tests__/stableObjectKey.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/utils/__tests__/subscriptionQuota.spec.ts` | `core/utils/__tests__/subscriptionQuota.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/utils/__tests__/tablePreferences.spec.ts` | `core/utils/__tests__/tablePreferences.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/utils/__tests__/usageServiceTier.spec.ts` | `core/utils/__tests__/usageServiceTier.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/utils/accountQuota.ts` | `features/admin-accounts/presentation/accountQuota.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/utils/accountSelection.ts` | `features/admin-accounts/presentation/composables/accountSelection.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/utils/accountUsageRefresh.ts` | `core/utils/accountUsageRefresh.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/utils/apiError.ts` | `core/utils/apiError.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/utils/authError.ts` | `core/utils/authError.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/utils/billingMode.ts` | `core/utils/billingMode.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/utils/branding.ts` | `core/services/branding.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/utils/ccswitchImport.ts` | `core/utils/ccswitchImport.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/utils/codexAuthConfig.ts` | `core/utils/codexAuthConfig.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/utils/codexCatalogConfig.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/utils/device.ts` | `core/utils/device.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/utils/embedded-url.ts` | `core/utils/embedded-url.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/utils/errorBadges.ts` | `core/utils/errorBadges.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/utils/errorCategory.ts` | `core/utils/errorCategory.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/utils/featureFlags.ts` | `core/services/featureFlags.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/utils/floatingPanel.ts` | `core/utils/floatingPanel.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/utils/format.ts` | `core/utils/format.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/utils/formatters.ts` | `core/utils/formatters.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/utils/geminiExplicitCache.ts` | `features/admin-accounts/presentation/geminiExplicitCache.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/utils/imageUsage.ts` | `core/utils/imageUsage.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/utils/ipGeoLookup.ts` | `core/utils/ipGeoLookup.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/utils/keyGroupProviders.ts` | `features/keys/presentation/keyGroupProviders.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/utils/latencyHealth.ts` | `core/utils/latencyHealth.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/utils/maskApiKey.ts` | `core/utils/maskApiKey.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/utils/oauthAffiliate.ts` | `core/utils/oauthAffiliate.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/utils/openaiWsMode.ts` | `core/utils/openaiWsMode.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/utils/peak-rate.ts` | `core/utils/peak-rate.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/utils/planType.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/utils/platformColors.ts` | `core/utils/platformColors.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/utils/pricing.ts` | `core/utils/pricing.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/utils/proxyExpiry.ts` | `core/utils/proxyExpiry.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/utils/rechargeBonus.ts` | `features/billing/rechargeBonus.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/utils/registrationEmailBlacklist.ts` | `features/admin-settings/presentation/registrationEmailBlacklist.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/utils/registrationEmailPolicy.ts` | `core/utils/registrationEmailPolicy.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/utils/sanitize.ts` | `core/utils/sanitize.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/utils/siteBillingMode.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/utils/stableObjectKey.ts` | `core/utils/stableObjectKey.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/utils/subscriptionQuota.ts` | `core/utils/subscriptionQuota.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/utils/tablePreferences.ts` | `core/utils/tablePreferences.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/utils/tencentCaptcha.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/utils/url.ts` | `core/networks/url.ts<br>core/utils/url.ts` | 多候选，需按 feature/调用方消歧 | 未核对 |
| `frontend/src/utils/usageLoadQueue.ts` | `core/utils/usageLoadQueue.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/utils/usagePricing.ts` | `core/utils/usagePricing.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/utils/usageRequestType.ts` | `core/utils/usageRequestType.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/utils/usageServiceTier.ts` | `core/utils/usageServiceTier.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/views/HomeView.vue` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/views/KeyUsageView.vue` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/views/ModelPlazaView.vue` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/views/NotFoundView.vue` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/views/__tests__/HomeView.compact.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/views/__tests__/KeyUsageView.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/views/auth/DingTalkCallbackView.vue` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/views/auth/DingTalkEmailCompletionView.vue` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/views/auth/EmailVerifyView.vue` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/views/auth/ForgotPasswordView.vue` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/views/auth/LinuxDoCallbackView.vue` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/views/auth/LoginView.vue` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/views/auth/MCPOAuthAuthorizeView.vue` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/views/auth/OAuthCallbackView.vue` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/views/auth/OidcCallbackView.vue` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/views/auth/README.md` | `common/README.md<br>common/widgets/README.md<br>common/widgets/layout/README.md<br>core/routes/README.md` | 多候选，需按 feature/调用方消歧 | 未核对 |
| `frontend/src/views/auth/RegisterView.vue` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/views/auth/ResetPasswordView.vue` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/views/auth/USAGE_EXAMPLES.md` | `features/auth/USAGE_EXAMPLES.md` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/views/auth/VISUAL_GUIDE.md` | `features/auth/VISUAL_GUIDE.md` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/views/auth/WechatCallbackView.vue` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/views/auth/WechatPaymentCallbackView.vue` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/views/auth/__tests__/EmailVerifyView.spec.ts` | `features/auth/__tests__/EmailVerifyView.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/views/auth/__tests__/LinuxDoCallbackView.spec.ts` | `features/auth/__tests__/LinuxDoCallbackView.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/views/auth/__tests__/LoginView.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/views/auth/__tests__/MCPLoginRedirect.spec.ts` | `features/auth/__tests__/MCPLoginRedirect.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/views/auth/__tests__/MCPOAuthAuthorizeView.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/views/auth/__tests__/OAuthCallbackView.spec.ts` | `features/auth/__tests__/OAuthCallbackView.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/views/auth/__tests__/OidcCallbackView.spec.ts` | `features/auth/__tests__/OidcCallbackView.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/views/auth/__tests__/RegisterView.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/views/auth/__tests__/TencentCaptchaActionGate.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/views/auth/__tests__/TencentCaptchaForgotPassword.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/views/auth/__tests__/WechatCallbackView.spec.ts` | `features/auth/__tests__/WechatCallbackView.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/views/auth/__tests__/WechatPaymentCallbackView.spec.ts` | `features/auth/__tests__/WechatPaymentCallbackView.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/views/auth/index.ts` | `api/index.ts<br>api/admin/index.ts<br>common/widgets/index.ts<br>common/widgets/icons/index.ts` | 多候选，需按 feature/调用方消歧 | 未核对 |
| `frontend/src/views/public/LegalDocumentView.vue` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/views/setup/SetupWizardView.vue` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/views/user/AffiliateView.vue` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/views/user/AirwallexPaymentView.vue` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/views/user/AvailableChannelsView.vue` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/views/user/BatchImageGuideView.vue` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/views/user/ChannelStatusV1View.vue` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/views/user/ChannelStatusV2View.vue` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/views/user/ChannelStatusView.vue` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/views/user/CustomPageView.vue` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/views/user/DashboardView.vue` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/views/user/KeysView.vue` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/views/user/MCPView.vue` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/views/user/PaymentQRCodeView.vue` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/views/user/PaymentResultView.vue` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/views/user/PaymentView.vue` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/views/user/ProfileView.vue` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/views/user/RedeemView.vue` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/views/user/StripePaymentView.vue` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/views/user/StripePopupView.vue` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/views/user/SubscriptionsView.vue` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/views/user/UsageView.vue` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/views/user/UserOrdersView.vue` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/views/user/__tests__/AffiliateView.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/views/user/__tests__/AirwallexPaymentView.lifecycle.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/views/user/__tests__/AirwallexPaymentView.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/views/user/__tests__/ChannelStatusV1View.details.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/views/user/__tests__/ChannelStatusV1View.refresh.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/views/user/__tests__/ChannelStatusView.mode.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/views/user/__tests__/CustomPageView.race.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/views/user/__tests__/CustomPageView.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/views/user/__tests__/KeysView.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/views/user/__tests__/MCPView.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/views/user/__tests__/PaymentResultView.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/views/user/__tests__/PaymentView.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/views/user/__tests__/ProfileView.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/views/user/__tests__/RedeemView.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/views/user/__tests__/StripePaymentView.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/views/user/__tests__/UsageView.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/views/user/__tests__/UserOrdersView.filters.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/views/user/__tests__/paymentUx.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/views/user/__tests__/paymentWechatResume.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/views/user/__tests__/stripeLazyLoading.spec.ts` | `features/billing/__tests__/stripeLazyLoading.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/views/user/paymentUx.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/views/user/paymentWechatResume.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/vite-env.d.ts` | `vite-env.d.ts` | 同路径候选，尚未语义审计 | 未核对 |
