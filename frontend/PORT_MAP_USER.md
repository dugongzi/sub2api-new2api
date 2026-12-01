# 用户端与非 Admin 前端映射（阶段 8）

任务 6 第一批比对固定在 W `328db26f4` 和 L `3a94178c2`。范围是 W 的 `frontend/src`，排除 `views/admin/`、`api/admin/` 和 `components/admin/`。L 列路径相对于 `frontend/src/`。

| W 文件 | 已核实映射 | 逐字一致 | 仅 import 路径变化 | 移植补齐 | 本地适配 | 部分完成 | 未核对 |
| ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| 683 | 184 | 92 | 41 | 5 | 44 | 2 | 499 |

逐字一致按 Git blob ID 判定，并核对文件归属、引用方或收录入口。仅 import 路径变化的行逐字保留导入绑定和其余源码，并核对 W 和 L 的本地模块解析路径。首批的依赖映射见文末脚本，后续批次在行内记录模块拆分及实际调用。结论限于文件映射，spec 行记录测试源码及收录入口。第一批的 584 个未核对项包含原表全部 53 个多候选项。第二批在 L `811347a8f` 找到支付和微信恢复模块及各自的回归测试，共 4 个改名文件。下方复核命令保留第一批的固定版本。

| W 文件（328db26f4） | L 路径（未核对项仅列候选） | 审计备注 | 状态 |
| --- | --- | --- | --- |
| `frontend/src/App.vue` | `App.vue` | 同路径候选，尚未语义审计 | 未核对 |
| `frontend/src/__tests__/integration/data-import.spec.ts` | `__tests__/integration/data-import.spec.ts` | 同路径候选，尚未语义审计 | 未核对 |
| `frontend/src/__tests__/integration/navigation.spec.ts` | `__tests__/integration/navigation.spec.ts` | 同路径候选，尚未语义审计 | 未核对 |
| `frontend/src/__tests__/integration/proxy-data-import.spec.ts` | `__tests__/integration/proxy-data-import.spec.ts` | 同路径候选，尚未语义审计 | 未核对 |
| `frontend/src/__tests__/integration/usage-reasoning-effort.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/__tests__/setup.ts` | `__tests__/setup.ts` | blob `9dad8c1f123b`。两侧 `vitest.config.ts` 的 setupFiles 入口 | 逐字一致 |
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
| `frontend/src/api/__tests__/adminUIRequest.spec.ts` | `core/networks/__tests__/adminUIRequest.spec.ts` | blob `fba7b3b1802b` → `36256921df77`。依赖 `api/adminUIRequest.ts`。两侧 Vitest 的 `src/**/*.{test,spec}.{js,ts,jsx,tsx}` 收录 | 仅 import 路径变化 |
| `frontend/src/api/__tests__/auth-captcha-oauth-start.spec.ts` | `features/auth/__tests__/authOAuthStart.spec.ts` | W/L Vitest 自动发现；W 用例 posts Tencent captcha proof and preserves OAuth query parameters → L keeps the legacy GET URL contract when no action proof is needed | 本地适配 |
| `frontend/src/api/__tests__/auth-oauth-adoption.spec.ts` | `features/auth/__tests__/authOauthAdoption.spec.ts` | W/L Vitest 自动发现；W 用例 posts adoption decisions when exchanging pending oauth completion → L posts adoption decisions when exchanging pending oauth completion | 本地适配 |
| `frontend/src/api/__tests__/channelMonitorV2.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/api/__tests__/client.spec.ts` | `core/networks/__tests__/client.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/api/__tests__/codex.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/api/__tests__/keys.bulkUpdate.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/api/__tests__/passkey.spec.ts` | `features/passkeys/__tests__/passkeyDatasource.spec.ts` | W/L Vitest 自动发现；W 用例 converts assertion options and response bytes to WebAuthn JSON → L converts assertion options and response bytes to WebAuthn JSON | 本地适配 |
| `frontend/src/api/__tests__/payment.spec.ts` | `features/billing/__tests__/paymentDatasource.spec.ts` | blob `e38fba57fbc6` → `f066d6714ccc`。实际 Vitest mock core/networks/client，覆盖支付请求协议。 | 仅 import 路径变化 |
| `frontend/src/api/__tests__/redeem.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/api/__tests__/settings.authSourceDefaults.spec.ts` | `features/admin-settings/__tests__/settings.authSourceDefaults.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/api/__tests__/settings.paymentVisibleMethods.spec.ts` | `features/admin-settings/__tests__/settings.paymentVisibleMethods.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/api/__tests__/settings.wechatConnect.spec.ts` | `features/admin-settings/__tests__/settings.wechatConnect.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/api/__tests__/tokenRefresh.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/api/__tests__/user.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/api/adminUIRequest.ts` | `core/networks/adminUIRequest.ts` | blob `0964c757475b`。引用方 W/L `adminUIRequest.spec.ts` | 逐字一致 |
| `frontend/src/api/announcements.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/api/auth.ts` | `features/auth/data/datasources/authDatasource.ts` | W 引用 views/auth/LoginView.vue:246, views/auth/RegisterView.vue:388 → L 引用 api/index.ts:22, core/stores/appStore.ts:15。L facade 分拆至 authSessionActions/authOAuthActions/authQueries/authVerificationActions 与 authDtos。密码走 credential envelope，refresh cookie + 内存 access token。 | 本地适配 |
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
| `frontend/src/api/passkey.ts` | `features/passkeys/data/datasources/passkeyDatasource.ts` | W 引用 api/index.ts:22, api/__tests__/passkey.spec.ts:21 → L 引用 features/auth/presentation/stores/authStore.ts:34, features/passkeys/presentation/widgets/ProfilePasskeyCard.vue:187 | 仅 import 路径变化 |
| `frontend/src/api/payment.ts` | `features/billing/data/datasources/paymentDatasource.ts` | blob `e18508c53531` → `3cb3a287dce4`。请求统一经 core/networks/client，页面及订单组件直接消费。 | 仅 import 路径变化 |
| `frontend/src/api/redeem.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/api/setup.ts` | `__tests__/setup.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/api/subscriptions.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/api/tokenRefresh.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/api/totp.ts` | `features/profile/data/datasources/totpDatasource.ts` | W 引用 api/index.ts:21 → L 引用 features/auth/presentation/widgets/TotpStepUpDialog.vue:75, api/index.ts:33 | 仅 import 路径变化 |
| `frontend/src/api/url.ts` | `core/networks/url.ts` | blob `a2cde2561f85`。两侧 api client 直接导入 getAPIBaseURL。 | 逐字一致 |
| `frontend/src/api/usage.ts` | `types/usage.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/api/user.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/assets/icons/airwallex.svg` | `assets/icons/airwallex.svg` | blob `8270f497d275`。引用方 W/L `PaymentMethodSelector.vue` | 逐字一致 |
| `frontend/src/assets/icons/alipay.svg` | `assets/icons/alipay.svg` | blob `22c744c34b07`。引用方 W/L `PaymentMethodSelector.vue` | 逐字一致 |
| `frontend/src/assets/icons/easypay.svg` | `assets/icons/easypay.svg` | blob `7c7df9a8fa17`。两侧均未发现 src 内直接路径引用，仅核实图标资源 | 逐字一致 |
| `frontend/src/assets/icons/payment.svg` | `assets/icons/payment.svg` | blob `c78bea4cf746`。引用方 W/L `PaymentMethodSelector.vue` | 逐字一致 |
| `frontend/src/assets/icons/stripe.svg` | `assets/icons/stripe.svg` | blob `7bfb7250e975`。引用方 W/L `PaymentMethodSelector.vue` | 逐字一致 |
| `frontend/src/assets/icons/wxpay.svg` | `assets/icons/wxpay.svg` | blob `3e102acf9610`。引用方 W/L `PaymentMethodSelector.vue` | 逐字一致 |
| `frontend/src/components/AliyunCaptchaWidget.vue` | `features/auth/presentation/widgets/AliyunCaptchaWidget.vue` | W 引用 components/CaptchaChallenge.vue:32, components/__tests__/AliyunCaptchaWidget.spec.ts:3 → L 引用 features/auth/presentation/widgets/HumanVerificationWidget.vue:40, features/auth/__tests__/AliyunCaptchaWidget.spec.ts:4。verifyAliyun 缓存和并发复用；L 等 SDK getInstance 并用 MutationObserver 观察关闭，替代 W 的定时重复点击。 | 本地适配 |
| `frontend/src/components/CaptchaChallenge.vue` | `features/auth/presentation/widgets/HumanVerificationWidget.vue` | W 引用 views/auth/LoginView.vue:237, views/auth/RegisterView.vue:378 → L 引用 features/auth/presentation/pages/LoginPage.vue:289, features/auth/presentation/pages/RegisterPage.vue:383。转为统一 provider Widget，verifyAction 返回 wire proof；还支持 local 以外的 reCAPTCHA、Cap。 | 本地适配 |
| `frontend/src/components/Guide/steps.ts` | `core/services/guide/steps.ts` | blob `aeb38ab5d7b8`。引用方 W/L `useOnboardingTour.ts` | 逐字一致 |
| `frontend/src/components/TencentCaptchaGate.vue` | `features/auth/presentation/widgets/HumanVerificationWidget.vue` | W 引用 components/CaptchaChallenge.vue:31, components/__tests__/TencentCaptchaGate.spec.ts:3 → L 引用 features/auth/presentation/pages/LoginPage.vue:289, features/auth/presentation/pages/RegisterPage.vue:383。CN 按动作取票，intl 预加载；verifyTencent 单飞、取消、销毁和灾备 ticket 拒绝。 | 本地适配 |
| `frontend/src/components/TurnstileWidget.vue` | `features/auth/presentation/widgets/TurnstileWidget.vue` | blob `e04bd0aa3f9d`。引用方 W/L `TurnstileWidget.spec.ts` | 逐字一致 |
| `frontend/src/components/__tests__/AliyunCaptchaWidget.spec.ts` | `features/auth/__tests__/AliyunCaptchaWidget.spec.ts` | W/L Vitest 自动发现；W 用例 渲染可见验证按钮并以 popup 模式初始化，全局配置就位 → L initializes once, clicks once, and returns the normalized token | 本地适配 |
| `frontend/src/components/__tests__/ApiKeyCreate.spec.ts` | `features/keys/__tests__/ApiKeyCreate.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/__tests__/Dashboard.spec.ts` | `features/dashboard-user/__tests__/Dashboard.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/__tests__/LoginForm.spec.ts` | `features/auth/__tests__/LoginForm.spec.ts` | W/L Vitest 自动发现；W 用例 成功登录后跳转到 dashboard → L 成功登录后跳转到 dashboard | 本地适配 |
| `frontend/src/components/__tests__/TencentCaptchaGate.spec.ts` | `features/auth/__tests__/HumanVerificationWidget.spec.ts` | W/L Vitest 自动发现；W 用例 does not render a visible verification button → L returns a valid proof and destroys the SDK instance | 本地适配 |
| `frontend/src/components/__tests__/TurnstileWidget.spec.ts` | `features/auth/__tests__/TurnstileWidget.spec.ts` | blob `3a6fcf73067d` → `e10d6660d32b`。依赖 `components/TurnstileWidget.vue`。两侧 Vitest 的 `src/**/*.{test,spec}.{js,ts,jsx,tsx}` 收录 | 仅 import 路径变化 |
| `frontend/src/components/account/AccountCapacityCell.vue` | `features/admin-accounts/presentation/widgets/AccountCapacityCell.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/account/AccountGroupsCell.vue` | `features/admin-accounts/presentation/widgets/AccountGroupsCell.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/account/AccountPriorityCell.vue` | `features/admin-accounts/presentation/widgets/AccountPriorityCell.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/account/AccountQuotaInfo.vue` | `features/admin-accounts/presentation/widgets/AccountQuotaInfo.vue` | blob `2f7f80de0d3a`。引用方 W/L `AccountUsageCell.vue` | 逐字一致 |
| `frontend/src/components/account/AccountStatsModal.vue` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/components/account/AccountStatusIndicator.vue` | `features/admin-accounts/presentation/widgets/AccountStatusIndicator.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/account/AccountTestModal.vue` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/components/account/AccountTodayStatsCell.vue` | `features/admin-accounts/presentation/widgets/AccountTodayStatsCell.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/account/AccountUsageCell.vue` | `features/admin-accounts/presentation/widgets/AccountUsageCell.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/account/BulkEditAccountModal.vue` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/components/account/CNProviderBalanceCell.vue` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/components/account/CNProviderQuotaCell.vue` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/components/account/CapacityBadge.vue` | `features/admin-accounts/presentation/widgets/CapacityBadge.vue` | blob `0abbafdd4b54`。引用方 W/L `AccountCapacityCell.vue` | 逐字一致 |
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
| `frontend/src/components/account/OpenAIImageSizeTiersField.vue` | `features/admin-accounts/presentation/widgets/OpenAIImageSizeTiersField.vue` | blob `bfc800849627` → `87ea484ebc33`。依赖 `components/account/openaiImageSizeTiers.ts`。引用方 W/L `OpenAIImageSizeTiersField.spec.ts` | 仅 import 路径变化 |
| `frontend/src/components/account/OpenAIQuotaResetCell.vue` | `features/admin-accounts/presentation/widgets/OpenAIQuotaResetCell.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/account/OpenAIReferralCell.vue` | `features/admin-accounts/presentation/widgets/OpenAIReferralCell.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/account/OpenCodeGoProtocolRulesEditor.vue` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/components/account/OpenCodeGoUsageCell.vue` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/components/account/QuotaBadge.vue` | `features/admin-accounts/presentation/widgets/QuotaBadge.vue` | blob `7cf0f59dcbb3`。引用方 W/L `AccountCapacityCell.vue` | 逐字一致 |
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
| `frontend/src/components/account/__tests__/OpenAIImageSizeTiersField.spec.ts` | `features/admin-accounts/__tests__/OpenAIImageSizeTiersField.spec.ts` | blob `f01cb67af7ff` → `e9f556abfa1b`。依赖 `components/account/OpenAIImageSizeTiersField.vue`、`components/account/openaiImageSizeTiers.ts`。两侧 Vitest 的 `src/**/*.{test,spec}.{js,ts,jsx,tsx}` 收录 | 仅 import 路径变化 |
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
| `frontend/src/components/account/longContextBilling.ts` | `features/admin-accounts/presentation/longContextBilling.ts` | blob `38c64391b5fb`。引用方 W/L `longContextBilling.spec.ts` | 逐字一致 |
| `frontend/src/components/account/openaiImageSizeTiers.ts` | `features/admin-accounts/presentation/openaiImageSizeTiers.ts` | blob `6cd003c57ae2`。引用方 W/L `OpenAIImageSizeTiersField.vue` | 逐字一致 |
| `frontend/src/components/auth/DingTalkOAuthSection.vue` | `features/auth/presentation/widgets/DingTalkOAuthSection.vue` | W 引用 views/auth/LoginView.vue:230, views/auth/__tests__/MCPLoginRedirect.spec.ts:7 → L 引用 features/auth/presentation/pages/LoginPage.vue:281, features/auth/__tests__/MCPLoginRedirect.spec.ts:7。原按钮 emit dingtalk start，传 redirect，记录推荐码。 | 仅 import 路径变化 |
| `frontend/src/components/auth/EmailOAuthButtons.vue` | `features/auth/presentation/widgets/EmailOAuthButtons.vue` | W 引用 views/auth/LoginView.vue:233, views/auth/RegisterView.vue:375 → L 引用 features/auth/presentation/pages/LoginPage.vue:284, features/auth/presentation/pages/RegisterPage.vue:378。GitHub/Google start 事件保留 redirect、aff_code、trim 后的 promo_code 和 pending provider。L 安全存储封装。 | 本地适配 |
| `frontend/src/components/auth/GitHubMark.vue` | `features/auth/presentation/widgets/GitHubMark.vue` | blob `a790e622b1f6`。引用方 W/L `EmailOAuthButtons.vue` | 逐字一致 |
| `frontend/src/components/auth/GoogleMark.vue` | `features/auth/presentation/widgets/GoogleMark.vue` | blob `a848a8110941`。引用方 W/L `EmailOAuthButtons.vue` | 逐字一致 |
| `frontend/src/components/auth/LinuxDoOAuthSection.vue` | `features/auth/presentation/widgets/LinuxDoOAuthSection.vue` | W 引用 views/auth/LoginView.vue:229, views/auth/RegisterView.vue:372 → L 引用 features/auth/presentation/pages/LoginPage.vue:280, features/auth/presentation/pages/RegisterPage.vue:375。原按钮 emit linuxdo start，传 redirect 和非空 promo_code；记录推荐码。 | 本地适配 |
| `frontend/src/components/auth/LoginAgreementPrompt.vue` | `features/auth/presentation/widgets/LoginAgreementPrompt.vue` | W 引用 views/auth/LoginView.vue:234, views/auth/RegisterView.vue:376 → L 引用 features/auth/presentation/pages/LoginPage.vue:285, features/auth/presentation/pages/RegisterPage.vue:379。同一 modal/checkbox 协议、accept/reject/open 事件。 | 仅 import 路径变化 |
| `frontend/src/components/auth/OidcOAuthSection.vue` | `features/auth/presentation/widgets/OidcOAuthSection.vue` | W 引用 views/auth/LoginView.vue:231, views/auth/RegisterView.vue:373 → L 引用 features/auth/presentation/pages/LoginPage.vue:282, features/auth/presentation/pages/RegisterPage.vue:376。原按钮 emit oidc start，传 redirect，记录推荐码。 | 仅 import 路径变化 |
| `frontend/src/components/auth/PendingOAuthCreateAccountForm.vue` | `features/auth/presentation/widgets/PendingOAuthCreateAccountForm.vue` | W 引用 views/auth/OidcCallbackView.vue:252, views/auth/WechatCallbackView.vue:325 → L 引用 features/auth/presentation/pages/OidcCallbackPage.vue:252, features/auth/presentation/pages/WechatCallbackPage.vue:325。send-code 与 create-account 的表单；L 支持本地验证码，邮件验证启用时后端 VerifyHumanVerificationForRegister 收到 verify_code 则跳过重复验证。 | 本地适配 |
| `frontend/src/components/auth/TotpLoginModal.vue` | `features/auth/presentation/widgets/TotpLoginDialog.vue` | W 引用 views/auth/LoginView.vue:235, components/auth/__tests__/TotpLoginModal.spec.ts:3 → L 引用 features/auth/presentation/pages/LoginPage.vue:286, features/auth/__tests__/TotpLoginModal.spec.ts:3。六位验证码、粘贴、取消、校验状态；L 增加 IME composition 处理。 | 本地适配 |
| `frontend/src/components/auth/TotpStepUpDialog.vue` | `features/auth/presentation/widgets/TotpStepUpDialog.vue` | W 引用 views/auth/MCPOAuthAuthorizeView.vue:75, views/admin/BackupView.vue:430 → L 引用 features/auth/index.ts:2, features/auth/totpStepUpDialog.ts:1。stepUp(otp) 成功恢复 controller；L 增加 IME composition 处理。 | 本地适配 |
| `frontend/src/components/auth/WechatOAuthSection.vue` | `features/auth/presentation/widgets/WechatOAuthSection.vue` | W 引用 views/auth/LoginView.vue:232, views/auth/RegisterView.vue:374 → L 引用 features/auth/presentation/pages/LoginPage.vue:283, features/auth/presentation/pages/RegisterPage.vue:377。按内外置浏览器和站点设置选择 mp/open；不可用时禁用。 | 本地适配 |
| `frontend/src/components/auth/__tests__/EmailOAuthButtons.spec.ts` | `features/auth/__tests__/EmailOAuthButtons.spec.ts` | W/L Vitest 自动发现；W 用例 emits the GitHub OAuth request with redirect and affiliate parameters → L emits an oauth start request with the affiliate code | 本地适配 |
| `frontend/src/components/auth/__tests__/OAuthLoginSections.spec.ts` | `features/auth/__tests__/OAuthLoginSections.spec.ts` | W/L Vitest 自动发现；W 用例 includes a trimmed promo code in the LinuxDo OAuth request → L includes a trimmed promo code in the LinuxDo OAuth request。移植 W 三种 provider 点击及 LinuxDo promo 用例。 | 移植补齐 |
| `frontend/src/components/auth/__tests__/PendingOAuthCreateAccountForm.spec.ts` | `features/auth/__tests__/PendingOAuthCreateAccountForm.spec.ts` | W/L Vitest 自动发现；W 用例 does not restart the code cooldown after switching away during a send → L emits trimmed email, password, and verify code on submit。L email-verified submit 不重复出示已消费票据；无邮箱验证的腾讯建号仍需证明。 | 本地适配 |
| `frontend/src/components/auth/__tests__/TotpLoginModal.spec.ts` | `features/auth/__tests__/TotpLoginModal.spec.ts` | W/L Vitest 自动发现；W 用例 sends verification errors to toast and does not render inline red text → L sends verification errors to toast and does not render inline red text | 本地适配 |
| `frontend/src/components/auth/__tests__/WechatOAuthSection.spec.ts` | `features/auth/__tests__/WechatOAuthSection.spec.ts` | W/L Vitest 自动发现；W 用例 starts the open WeChat OAuth flow with the current redirect target when open mode is configured → L starts the open WeChat OAuth flow with the current redirect target when open mode is configured | 本地适配 |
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
| `frontend/src/components/common/AutoRefreshButton.vue` | `common/widgets/data/AutoRefreshButton.vue` | blob `e73b1cfa3ada`。引用方 W/L `MonitorHero.vue` | 逐字一致 |
| `frontend/src/components/common/BaseDialog.vue` | `common/widgets/feedback/BaseDialog.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/common/ConfirmDialog.vue` | `common/widgets/feedback/ConfirmDialog.vue` | blob `6ffd9b773c28`。引用方 W/L `OllamaCloudUsageSettings.vue` | 逐字一致 |
| `frontend/src/components/common/DataTable.vue` | `common/widgets/data/DataTable.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/common/DateRangePicker.vue` | `common/widgets/forms/DateRangePicker.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/common/EmptyState.vue` | `common/widgets/feedback/EmptyState.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/common/ExportProgressDialog.vue` | `common/widgets/feedback/ExportProgressDialog.vue` | blob `f8712a479bdd`。引用方 W/L `UsageExportProgress.vue` | 逐字一致 |
| `frontend/src/components/common/GrokFreeIcon.vue` | `common/widgets/icons/GrokFreeIcon.vue` | blob `2f8adb0f0927`。引用方 W/L `PlatformTypeBadge.vue` | 逐字一致 |
| `frontend/src/components/common/GroupBadge.vue` | `common/widgets/data/GroupBadge.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/common/GroupCapacityBadge.vue` | `common/widgets/data/GroupCapacityBadge.vue` | blob `a8580b54e9fe`。引用方 W/L `GroupsView.vue` → `GroupsPage.vue` | 逐字一致 |
| `frontend/src/components/common/GroupOptionItem.vue` | `common/widgets/data/GroupOptionItem.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/common/GroupSelector.vue` | `common/widgets/data/GroupSelector.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/common/HelpTooltip.vue` | `common/widgets/feedback/HelpTooltip.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/common/ImageUpload.vue` | `common/widgets/data/ImageUpload.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/common/Input.vue` | `common/widgets/forms/Input.vue` | blob `a6c531cf0e31`。引用方 W/L `AdminComplianceDialog.vue` | 逐字一致 |
| `frontend/src/components/common/IpGeoBatchToolbar.vue` | `common/widgets/data/IpGeoBatchToolbar.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/common/IpGeoCell.vue` | `common/widgets/data/IpGeoCell.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/common/LoadingSpinner.vue` | `common/widgets/feedback/LoadingSpinner.vue` | blob `b368ba584f77`。引用方 W/L `DailyRevenueChart.vue` | 逐字一致 |
| `frontend/src/components/common/LocaleSwitcher.vue` | `common/widgets/data/LocaleSwitcher.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/common/ModelIcon.vue` | `common/widgets/icons/ModelIcon.vue` | blob `2a05bf71fac2`。引用方 W/L `ModelWhitelistSelector.vue` | 逐字一致 |
| `frontend/src/components/common/MonitorQuotaView.vue` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/components/common/NavigationProgress.vue` | `common/widgets/feedback/NavigationProgress.vue` | blob `d6ea47ee1c77` → `6e12f9b1c993`。依赖 `composables/useNavigationLoading.ts`。引用方 W/L `App.vue` | 仅 import 路径变化 |
| `frontend/src/components/common/Pagination.vue` | `common/widgets/data/Pagination.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/common/PlatformIcon.vue` | `common/widgets/icons/PlatformIcon.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/common/PlatformTypeBadge.vue` | `common/widgets/icons/PlatformTypeBadge.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/common/ProxyAdBanner.vue` | `common/widgets/data/ProxyAdBanner.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/common/ProxySelector.vue` | `common/widgets/data/ProxySelector.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/common/README.md` | `common/README.md<br>common/widgets/README.md<br>common/widgets/layout/README.md<br>core/routes/README.md` | 多候选，需按 feature/调用方消歧 | 未核对 |
| `frontend/src/components/common/SearchInput.vue` | `common/widgets/forms/SearchInput.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/common/Select.vue` | `common/widgets/forms/Select.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/common/Skeleton.vue` | `common/widgets/feedback/Skeleton.vue` | blob `aa90a6198bd5`。两侧均未发现 src 内直接路径引用，仅核实组件文件 | 逐字一致 |
| `frontend/src/components/common/StatCard.vue` | `common/widgets/data/StatCard.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/common/StatusBadge.vue` | `common/widgets/data/StatusBadge.vue` | blob `a844b6cc330a`。两侧均未发现 src 内直接路径引用，仅核实组件文件 | 逐字一致 |
| `frontend/src/components/common/SubscriptionProgressMini.vue` | `common/widgets/data/SubscriptionProgressMini.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/common/TextArea.vue` | `common/widgets/forms/TextArea.vue` | blob `d392fbfd58a4`。引用方 W/L `AccountTestModal.vue` → `AccountTestDialog.vue` | 逐字一致 |
| `frontend/src/components/common/Toast.vue` | `common/widgets/feedback/Toast.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/common/Toggle.vue` | `common/widgets/forms/Toggle.vue` | blob `9e9b4333092c`。引用方 W/L `OllamaCloudUsageSettings.vue` | 逐字一致 |
| `frontend/src/components/common/VersionBadge.vue` | `common/widgets/data/VersionBadge.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/common/__tests__/AnnouncementBell.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/components/common/__tests__/AnnouncementPopup.spec.ts` | `common/widgets/data/__tests__/AnnouncementPopup.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/common/__tests__/BaseDialog.escape.spec.ts` | `common/widgets/feedback/__tests__/BaseDialog.escape.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/common/__tests__/BaseDialog.ids.spec.ts` | `common/widgets/feedback/__tests__/BaseDialog.ids.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/common/__tests__/BaseDialog.scrollLock.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/components/common/__tests__/BaseDialog.spec.ts` | `common/widgets/feedback/__tests__/BaseDialog.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/common/__tests__/DataTable.spec.ts` | `common/widgets/data/__tests__/DataTable.spec.ts` | blob `b77831da693c`。两侧 Vitest 的 `src/**/*.{test,spec}.{js,ts,jsx,tsx}` 收录 | 逐字一致 |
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
| `frontend/src/components/common/types.ts` | `common/types/uiTypes.ts` | blob `fd19573dcb95`。引用方 W/L `AnnouncementReadStatusDialog.vue` | 逐字一致 |
| `frontend/src/components/icons/Icon.vue` | `common/widgets/icons/Icon.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/icons/index.ts` | `common/widgets/icons/index.ts` | blob `ea5ccfd44538`。Icon.vue 同级导出，账号操作菜单从此入口导入。 | 逐字一致 |
| `frontend/src/components/keys/BulkEditKeysModal.vue` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/components/keys/EndpointPopover.vue` | `features/keys/presentation/widgets/EndpointPopover.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/keys/UseKeyModal.vue` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/components/keys/__tests__/BulkEditKeysModal.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/components/keys/__tests__/EndpointPopover.spec.ts` | `features/keys/__tests__/EndpointPopover.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/keys/__tests__/UseKeyModal.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/components/layout/AppHeader.vue` | `common/widgets/layout/AppHeader.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/layout/AppLayout.vue` | `common/widgets/layout/AppLayout.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/layout/AppSidebar.vue` | `common/widgets/layout/AppSidebar.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/layout/AuthLayout.vue` | `common/widgets/layout/AuthLayout.vue` | W 引用 components/layout/index.ts:9 → L 引用 features/auth/presentation/pages/LoginPage.vue:279, features/auth/presentation/pages/OAuth2AuthorizePage.vue:68。登录注册通用壳层及 footer slot；L common/widgets/layout 归属。 | 本地适配 |
| `frontend/src/components/layout/EXAMPLES.md` | `common/widgets/layout/EXAMPLES.md` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/layout/INTEGRATION.md` | `common/widgets/layout/INTEGRATION.md` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/layout/README.md` | `common/README.md<br>common/widgets/README.md<br>common/widgets/layout/README.md<br>core/routes/README.md` | 多候选，需按 feature/调用方消歧 | 未核对 |
| `frontend/src/components/layout/TablePageLayout.vue` | `common/widgets/layout/TablePageLayout.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/layout/__tests__/AppSidebar.spec.ts` | `common/widgets/layout/__tests__/AppSidebar.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/layout/__tests__/TablePageLayout.spec.ts` | `common/widgets/layout/__tests__/TablePageLayout.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/layout/__tests__/docUrlSanitization.spec.ts` | `common/widgets/layout/__tests__/docUrlSanitization.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/layout/__tests__/siteLogoSanitization.spec.ts` | `common/widgets/layout/__tests__/siteLogoSanitization.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/layout/index.ts` | `common/widgets/layout/index.ts` | blob `65b36c80f722`。两侧 layout/README 指向聚合入口，四个布局组件均存在。 | 逐字一致 |
| `frontend/src/components/modelPlaza/ModelPlazaContent.vue` | `features/model-plaza/presentation/widgets/ModelPlazaContent.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/modelPlaza/PlazaFilterBar.vue` | `features/model-plaza/presentation/widgets/PlazaFilterBar.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/modelPlaza/PlazaGroupSection.vue` | `features/model-plaza/presentation/widgets/PlazaGroupSection.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/modelPlaza/PlazaModelPricingTable.vue` | `features/model-plaza/presentation/widgets/PlazaModelPricingTable.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/modelPlaza/PlazaNavBar.vue` | `features/model-plaza/presentation/widgets/PlazaNavBar.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/modelPlaza/__tests__/PlazaGroupSection.spec.ts` | `features/model-plaza/__tests__/PlazaGroupSection.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/modelPlaza/__tests__/PlazaModelPricingTable.spec.ts` | `features/model-plaza/__tests__/PlazaModelPricingTable.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/payment/AmountInput.vue` | `features/billing/presentation/widgets/AmountInput.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/payment/OrderStatusBadge.vue` | `features/billing/presentation/widgets/OrderStatusBadge.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/payment/OrderTable.vue` | `features/billing/presentation/widgets/OrderTable.vue` | blob `4ae61e990eed` → `28e77273c26d`。订单表列、空态、状态徽标和币种绑定逐行核对。 | 仅 import 路径变化 |
| `frontend/src/components/payment/PaymentMethodSelector.vue` | `features/billing/presentation/widgets/PaymentMethodSelector.vue` | blob `25e99f06be5e` → `473d4f218acc`。支付顺序、内建支付宝及微信判断解析至 providerConfigSignals。 | 仅 import 路径变化 |
| `frontend/src/components/payment/PaymentProviderDialog.vue` | `features/billing/presentation/widgets/PaymentProviderDialog.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/payment/PaymentProviderList.vue` | `features/billing/presentation/widgets/PaymentProviderList.vue` | blob `49ebc726ed33` → `7e146208b30d`。渠道类型、编辑和开关事件接至拆分后的 providerConfigSignals。 | 仅 import 路径变化 |
| `frontend/src/components/payment/PaymentQRDialog.vue` | `features/billing/presentation/widgets/PaymentQRDialog.vue` | blob `621d8f010d16` → `a06469ef095c`。核实轮询 paymentStore、关闭清理、支付弹窗和 currencySymbol。 | 仅 import 路径变化 |
| `frontend/src/components/payment/PaymentStatusPanel.vue` | `features/billing/presentation/widgets/PaymentStatusPanel.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/payment/ProviderCard.vue` | `features/billing/presentation/widgets/ProviderCard.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/payment/StripePaymentInline.vue` | `features/billing/presentation/widgets/StripePaymentInline.vue` | blob `48b0748e7497` → `f5bff414316e`。核实 Stripe 初始化及确认、请求和错误消息入口。 | 仅 import 路径变化 |
| `frontend/src/components/payment/SubscriptionPlanCard.vue` | `features/subscriptions/presentation/widgets/SubscriptionPlanCard.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/payment/ToggleSwitch.vue` | `features/billing/presentation/widgets/ToggleSwitch.vue` | blob `c74a86cd4391`。引用方 W/L `PaymentProviderDialog.vue` | 逐字一致 |
| `frontend/src/components/payment/__tests__/AmountInput.spec.ts` | `features/billing/__tests__/AmountInput.spec.ts` | blob `44e6144fd1bb` → `ee553076e378`。Vitest 收录，测试真实金额输入组件。 | 仅 import 路径变化 |
| `frontend/src/components/payment/__tests__/PaymentMethodSelector.spec.ts` | `features/billing/__tests__/PaymentMethodSelector.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/payment/__tests__/PaymentProviderDialog.spec.ts` | `features/billing/__tests__/PaymentProviderDialog.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/payment/__tests__/PaymentQRDialog.spec.ts` | `features/billing/__tests__/PaymentQRDialog.spec.ts` | blob `26269cbc39c1` → `6e6fb38fb352`。Vitest 收录，mock 指向实际组件所用的 paymentStore 及 datasource。 | 仅 import 路径变化 |
| `frontend/src/components/payment/__tests__/PaymentStatusPanel.spec.ts` | `features/billing/__tests__/PaymentStatusPanel.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/payment/__tests__/SubscriptionPlanCard.spec.ts` | `features/subscriptions/__tests__/SubscriptionPlanCard.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/payment/__tests__/alipayDeepLink.spec.ts` | `features/billing/__tests__/alipayDeepLink.spec.ts` | blob `bbc52e200e11` → `76b270e2a363`。依赖 `components/payment/alipayDeepLink.ts`。两侧 Vitest 的 `src/**/*.{test,spec}.{js,ts,jsx,tsx}` 收录 | 仅 import 路径变化 |
| `frontend/src/components/payment/__tests__/currency.spec.ts` | `features/billing/__tests__/currency.spec.ts` | blob `da571f864ee9` → `b0265cab33c5`。currencyFormatter 重导出 paymentDisplay 的币种符号和格式化函数。 | 仅 import 路径变化 |
| `frontend/src/components/payment/__tests__/paymentCountdown.spec.ts` | `features/billing/__tests__/paymentCountdown.spec.ts` | 二维码对话框、面板与独立页面均覆盖后台挂起后的校时、超时停止轮询和正常倒计时。9 个用例通过。 | 移植补齐 |
| `frontend/src/components/payment/__tests__/paymentFlow.spec.ts` | `features/billing/__tests__/paymentFlow.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/payment/__tests__/providerConfig.spec.ts` | `features/billing/__tests__/providerConfig.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/payment/__tests__/validity.spec.ts` | `features/billing/__tests__/validity.spec.ts` | blob `e301719fb3df` → `6eb0625331ed`。Vitest 收录并测试 presentation/utils/validity 的套餐有效期。 | 仅 import 路径变化 |
| `frontend/src/components/payment/alipayDeepLink.ts` | `features/billing/presentation/utils/alipayDeepLink.ts` | blob `194e169a2c90`。引用方 W/L `PaymentStatusPanel.vue` | 逐字一致 |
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
| `frontend/src/components/user/UserConcurrencyCell.vue` | `features/admin-users/presentation/widgets/UserConcurrencyCell.vue` | blob `2edffa3911f7`。引用方 W/L `UsersView.vue` → `UsersPage.vue` | 逐字一致 |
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
| `frontend/src/composables/__tests__/useKeyedDebouncedSearch.spec.ts` | `common/composables/__tests__/useKeyedDebouncedSearch.spec.ts` | blob `4866746afb6c` → `ee0970e3a19c`。依赖 `composables/useKeyedDebouncedSearch.ts`。两侧 Vitest 的 `src/**/*.{test,spec}.{js,ts,jsx,tsx}` 收录 | 仅 import 路径变化 |
| `frontend/src/composables/__tests__/useModelWhitelist.spec.ts` | `features/admin-accounts/presentation/composables/__tests__/useModelWhitelist.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/composables/__tests__/useNavigationLoading.spec.ts` | `common/composables/__tests__/useNavigationLoading.spec.ts` | blob `624890ab3b67`。两侧 Vitest 的 `src/**/*.{test,spec}.{js,ts,jsx,tsx}` 收录 | 逐字一致 |
| `frontend/src/composables/__tests__/useOpenAIOAuth.spec.ts` | `features/admin-accounts/presentation/composables/__tests__/useOpenAIOAuth.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/composables/__tests__/usePersistedPageSize.spec.ts` | `common/composables/__tests__/usePersistedPageSize.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/composables/__tests__/useRoutePrefetch.spec.ts` | `common/composables/__tests__/useRoutePrefetch.spec.ts` | blob `95a7716fce33`。两侧 Vitest 的 `src/**/*.{test,spec}.{js,ts,jsx,tsx}` 收录 | 逐字一致 |
| `frontend/src/composables/__tests__/useStepUp.spec.ts` | `common/composables/__tests__/useStepUp.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/composables/__tests__/useSwipeSelect.spec.ts` | `common/composables/__tests__/useSwipeSelect.spec.ts` | blob `36a7cf17ab10`。两侧 Vitest 的 `src/**/*.{test,spec}.{js,ts,jsx,tsx}` 收录 | 逐字一致 |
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
| `frontend/src/composables/useKeyedDebouncedSearch.ts` | `common/composables/useKeyedDebouncedSearch.ts` | blob `81133c38dab2`。引用方 W/L `useKeyedDebouncedSearch.spec.ts` | 逐字一致 |
| `frontend/src/composables/useModelWhitelist.ts` | `features/admin-accounts/presentation/composables/useModelWhitelist.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/composables/useNavigationLoading.ts` | `common/composables/useNavigationLoading.ts` | blob `172029c3f904`。引用方 W/L `navigation.spec.ts` | 逐字一致 |
| `frontend/src/composables/useOnboardingTour.ts` | `core/services/useOnboardingTour.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/composables/useOpenAIOAuth.ts` | `features/admin-accounts/presentation/composables/useOpenAIOAuth.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/composables/usePersistedPageSize.ts` | `common/composables/usePersistedPageSize.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/composables/useQuotaNotifyState.ts` | `features/admin-accounts/presentation/composables/useQuotaNotifyState.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/composables/useRoutePrefetch.ts` | `common/composables/useRoutePrefetch.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/composables/useStepUp.ts` | `common/composables/useStepUp.ts` | blob `1e1fedeb68c1`。引用方 W/L `TotpStepUpDialog.vue` | 逐字一致 |
| `frontend/src/composables/useSwipeSelect.ts` | `common/composables/useSwipeSelect.ts` | blob `0257ccba8574`。引用方 W/L `useSwipeSelect.spec.ts` | 逐字一致 |
| `frontend/src/composables/useTableLoader.ts` | `common/composables/useTableLoader.ts` | blob `67c1dcdbf4cd`。引用方 W/L `useTableLoader.spec.ts` | 逐字一致 |
| `frontend/src/composables/useTableSelection.ts` | `common/composables/useTableSelection.ts` | blob `f0e096ff9d09`。引用方 W/L `AccountsView.vue` → `AccountsPage.vue` | 逐字一致 |
| `frontend/src/constants/__tests__/platforms.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/constants/account.ts` | `core/constants/account.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/constants/channel.ts` | `core/constants/channel.ts` | blob `0d548d1fbcfd`。引用方 W/L `PricingEntryCard.vue` | 逐字一致 |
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
| `frontend/src/i18n/__tests__/ipGeoLocales.spec.ts` | `core/i18n/__tests__/ipGeoLocales.spec.ts` | blob `65091444c3bb`。两侧 Vitest 的 `src/**/*.{test,spec}.{js,ts,jsx,tsx}` 收录 | 逐字一致 |
| `frontend/src/i18n/__tests__/localeKeyCompleteness.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/i18n/__tests__/localesMessageCompile.spec.ts` | `core/i18n/__tests__/localesMessageCompile.spec.ts` | blob `c507a447b948`。两侧 Vitest 的 `src/**/*.{test,spec}.{js,ts,jsx,tsx}` 收录 | 逐字一致 |
| `frontend/src/i18n/__tests__/localesNoKeyCollision.spec.ts` | `core/i18n/__tests__/localesNoKeyCollision.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/i18n/__tests__/openaiFastPolicyLocales.spec.ts` | `core/i18n/__tests__/openaiFastPolicyLocales.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/i18n/__tests__/opsLocaleKeys.spec.ts` | `core/i18n/__tests__/opsLocaleKeys.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/i18n/__tests__/riskControlLocales.spec.ts` | `core/i18n/__tests__/riskControlLocales.spec.ts` | blob `eab94fe6fcc8`。两侧 Vitest 的 `src/**/*.{test,spec}.{js,ts,jsx,tsx}` 收录 | 逐字一致 |
| `frontend/src/i18n/__tests__/usageServiceTierLocales.spec.ts` | `core/i18n/__tests__/usageServiceTierLocales.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/i18n/__tests__/wsModeLocaleDesc.spec.ts` | `core/i18n/__tests__/wsModeLocaleDesc.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/i18n/index.ts` | `api/index.ts<br>api/admin/index.ts<br>common/widgets/index.ts<br>common/widgets/icons/index.ts` | 多候选，需按 feature/调用方消歧 | 未核对 |
| `frontend/src/i18n/locales/en/admin/accounts.ts` | `core/i18n/locales/en/admin/accounts.ts<br>core/i18n/locales/zh/admin/accounts.ts` | 多候选，需按 feature/调用方消歧 | 未核对 |
| `frontend/src/i18n/locales/en/admin/audit.ts` | `core/i18n/locales/en/admin/audit.ts` | blob `10c48ebb8fab`。两侧对应语种的 admin/index 展开 audit。 | 逐字一致 |
| `frontend/src/i18n/locales/en/admin/channels.ts` | `core/i18n/locales/en/admin/channels.ts<br>core/i18n/locales/zh/admin/channels.ts` | 多候选，需按 feature/调用方消歧 | 未核对 |
| `frontend/src/i18n/locales/en/admin/index.ts` | `api/index.ts<br>api/admin/index.ts<br>common/widgets/index.ts<br>common/widgets/icons/index.ts` | 多候选，需按 feature/调用方消歧 | 未核对 |
| `frontend/src/i18n/locales/en/admin/ops.ts` | `core/i18n/locales/en/admin/ops.ts<br>core/i18n/locales/zh/admin/ops.ts` | 多候选，需按 feature/调用方消歧 | 未核对 |
| `frontend/src/i18n/locales/en/admin/overview.ts` | `core/i18n/locales/en/admin/overview.ts<br>core/i18n/locales/zh/admin/overview.ts` | 多候选，需按 feature/调用方消歧 | 未核对 |
| `frontend/src/i18n/locales/en/admin/plugins.ts` | `core/i18n/locales/en/admin/plugins.ts<br>core/i18n/locales/zh/admin/plugins.ts` | 多候选，需按 feature/调用方消歧 | 未核对 |
| `frontend/src/i18n/locales/en/admin/promptAudit.ts` | `core/i18n/locales/en/admin/promptAudit.ts<br>core/i18n/locales/zh/admin/promptAudit.ts` | 多候选，需按 feature/调用方消歧 | 未核对 |
| `frontend/src/i18n/locales/en/admin/resources.ts` | `core/i18n/locales/en/admin/resources.ts<br>core/i18n/locales/zh/admin/resources.ts` | 多候选，需按 feature/调用方消歧 | 未核对 |
| `frontend/src/i18n/locales/en/admin/settings.ts` | `core/i18n/locales/en/admin/settings.ts<br>core/i18n/locales/zh/admin/settings.ts` | 多候选，需按 feature/调用方消歧 | 未核对 |
| `frontend/src/i18n/locales/en/adminAccessKeys.ts` | `core/i18n/locales/en/admin/adminAccessKeys.ts` | blob `7809ec15d708`。L 同语种 admin/index 注册到 admin.adminAccessKeys，设置页和双语回归采用此键。 | 逐字一致 |
| `frontend/src/i18n/locales/en/batchImage.ts` | `core/i18n/locales/en/batchImage.ts<br>core/i18n/locales/zh/batchImage.ts` | 多候选，需按 feature/调用方消歧 | 未核对 |
| `frontend/src/i18n/locales/en/channelMonitorV2.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/i18n/locales/en/common.ts` | `core/i18n/locales/en/common.ts<br>core/i18n/locales/zh/common.ts<br>types/common.ts` | 多候选，需按 feature/调用方消歧 | 未核对 |
| `frontend/src/i18n/locales/en/dashboard.ts` | `core/i18n/locales/en/dashboard.ts<br>core/i18n/locales/zh/dashboard.ts` | 多候选，需按 feature/调用方消歧 | 未核对 |
| `frontend/src/i18n/locales/en/index.ts` | `api/index.ts<br>api/admin/index.ts<br>common/widgets/index.ts<br>common/widgets/icons/index.ts` | 多候选，需按 feature/调用方消歧 | 未核对 |
| `frontend/src/i18n/locales/en/landing.ts` | `core/i18n/locales/en/landing.ts<br>core/i18n/locales/zh/landing.ts` | 多候选，需按 feature/调用方消歧 | 未核对 |
| `frontend/src/i18n/locales/en/mcp.ts` | `core/i18n/locales/en/mcp.ts<br>core/i18n/locales/zh/mcp.ts` | 多候选，需按 feature/调用方消歧 | 未核对 |
| `frontend/src/i18n/locales/en/misc.ts` | `core/i18n/locales/en/misc.ts<br>core/i18n/locales/zh/misc.ts` | 多候选，需按 feature/调用方消歧 | 未核对 |
| `frontend/src/i18n/locales/zh/admin/accounts.ts` | `core/i18n/locales/en/admin/accounts.ts<br>core/i18n/locales/zh/admin/accounts.ts` | 多候选，需按 feature/调用方消歧 | 未核对 |
| `frontend/src/i18n/locales/zh/admin/audit.ts` | `core/i18n/locales/zh/admin/audit.ts` | blob `644e2e2592bb`。两侧对应语种的 admin/index 展开 audit。 | 逐字一致 |
| `frontend/src/i18n/locales/zh/admin/channels.ts` | `core/i18n/locales/en/admin/channels.ts<br>core/i18n/locales/zh/admin/channels.ts` | 多候选，需按 feature/调用方消歧 | 未核对 |
| `frontend/src/i18n/locales/zh/admin/index.ts` | `api/index.ts<br>api/admin/index.ts<br>common/widgets/index.ts<br>common/widgets/icons/index.ts` | 多候选，需按 feature/调用方消歧 | 未核对 |
| `frontend/src/i18n/locales/zh/admin/ops.ts` | `core/i18n/locales/en/admin/ops.ts<br>core/i18n/locales/zh/admin/ops.ts` | 多候选，需按 feature/调用方消歧 | 未核对 |
| `frontend/src/i18n/locales/zh/admin/overview.ts` | `core/i18n/locales/en/admin/overview.ts<br>core/i18n/locales/zh/admin/overview.ts` | 多候选，需按 feature/调用方消歧 | 未核对 |
| `frontend/src/i18n/locales/zh/admin/plugins.ts` | `core/i18n/locales/en/admin/plugins.ts<br>core/i18n/locales/zh/admin/plugins.ts` | 多候选，需按 feature/调用方消歧 | 未核对 |
| `frontend/src/i18n/locales/zh/admin/promptAudit.ts` | `core/i18n/locales/en/admin/promptAudit.ts<br>core/i18n/locales/zh/admin/promptAudit.ts` | 多候选，需按 feature/调用方消歧 | 未核对 |
| `frontend/src/i18n/locales/zh/admin/resources.ts` | `core/i18n/locales/en/admin/resources.ts<br>core/i18n/locales/zh/admin/resources.ts` | 多候选，需按 feature/调用方消歧 | 未核对 |
| `frontend/src/i18n/locales/zh/admin/settings.ts` | `core/i18n/locales/en/admin/settings.ts<br>core/i18n/locales/zh/admin/settings.ts` | 多候选，需按 feature/调用方消歧 | 未核对 |
| `frontend/src/i18n/locales/zh/adminAccessKeys.ts` | `core/i18n/locales/zh/admin/adminAccessKeys.ts` | blob `21c9779b076c`。L 同语种 admin/index 注册到 admin.adminAccessKeys，设置页和双语回归采用此键。 | 逐字一致 |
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
| `frontend/src/router/setupRedirect.ts` | `core/routes/setupRedirect.ts` | blob `0169928db4fe`。引用方 W/L `guards.spec.ts` | 逐字一致 |
| `frontend/src/router/title.ts` | `core/routes/title.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/stores/README.md` | `common/README.md<br>common/widgets/README.md<br>common/widgets/layout/README.md<br>core/routes/README.md` | 多候选，需按 feature/调用方消歧 | 未核对 |
| `frontend/src/stores/__tests__/adminCompliance.reset.spec.ts` | `features/admin-settings/presentation/stores/__tests__/adminCompliance.reset.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/stores/__tests__/adminSettings.retry.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/stores/__tests__/announcements.fetch.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/stores/__tests__/announcements.markAll.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/stores/__tests__/app.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/stores/__tests__/auth.spec.ts` | `features/auth/__tests__/authStore.spec.ts` | W/L Vitest 自动发现；W 用例 成功登录后设置 token 和 user → L treats verified staff as delegated access, not a full administrator。L 改测内存 token + cookie 恢复、并发去重、pending 保留与已验证角色。 | 本地适配 |
| `frontend/src/stores/__tests__/payment.config.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/stores/__tests__/subscriptions.clear.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/stores/__tests__/subscriptions.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/stores/adminCompliance.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/stores/adminSettings.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/stores/announcements.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/stores/app.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/stores/auth.ts` | `features/auth/presentation/stores/authStore.ts` | W 引用 router/index.ts:7, views/auth/MCPOAuthAuthorizeView.vue:78 → L 引用 features/auth/index.ts:1, features/auth/presentation/pages/LoginPage.vue:290。login/login2FA/loginWithPasskey/register/logout、pending summary 和 checkAuth。L 的 checkAuth 异步去重并从 HttpOnly cookie 恢复，仅服务端已确认的角色可以取得管理权限。 | 本地适配 |
| `frontend/src/stores/index.ts` | `stores/index.ts` | 同路径候选，尚未语义审计 | 未核对 |
| `frontend/src/stores/onboarding.ts` | `core/stores/onboardingStore.ts` | blob `1f7a8336cbb4`。引用方 W/L `AppLayout.vue` | 逐字一致 |
| `frontend/src/stores/payment.ts` | `types/payment.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/stores/subscriptions.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/style.css` | `core/themes/style.css` | blob `63e26e4eb71e`。引用方 W/L `main.ts` | 逐字一致 |
| `frontend/src/styles/announcement-markdown.css` | `core/themes/announcement-markdown.css` | blob `c5852b11135a`。引用方 W/L `AnnouncementBell.vue` | 逐字一致 |
| `frontend/src/styles/onboarding.css` | `core/themes/onboarding.css` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/types/global.d.ts` | `types/global.d.ts` | blob `138bd6e7d246`。两侧 `tsconfig.json` 的 `src/**/*.ts` 收录 | 逐字一致 |
| `frontend/src/types/index.ts` | `types/index.ts` | 同路径候选，尚未语义审计 | 未核对 |
| `frontend/src/types/openaiReferrals.ts` | `features/admin-accounts/data/dtos/openAIReferralDtos.ts` | blob `a9ef1af965a1`。引用方 W/L `OpenAIReferralCell.vue` | 逐字一致 |
| `frontend/src/types/payment.ts` | `types/payment.ts` | 同路径候选，尚未语义审计 | 未核对 |
| `frontend/src/utils/__tests__/accountSelection.spec.ts` | `features/admin-accounts/__tests__/accountSelection.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/utils/__tests__/accountUsageRefresh.spec.ts` | `core/utils/__tests__/accountUsageRefresh.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/utils/__tests__/authError.spec.ts` | `core/utils/__tests__/authError.spec.ts` | blob `adef590e0940` → `b0b31287a046`。依赖 `utils/authError.ts`。两侧 Vitest 的 `src/**/*.{test,spec}.{js,ts,jsx,tsx}` 收录 | 仅 import 路径变化 |
| `frontend/src/utils/__tests__/billingMode.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/utils/__tests__/branding.spec.ts` | `core/services/__tests__/branding.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/utils/__tests__/ccswitchImport.antigravityUrl.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/utils/__tests__/ccswitchImport.spec.ts` | `core/utils/__tests__/ccswitchImport.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/utils/__tests__/codexCatalogConfig.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/utils/__tests__/device.spec.ts` | `core/utils/__tests__/device.spec.ts` | blob `cbb4477bcfee`。两侧 Vitest 的 `src/**/*.{test,spec}.{js,ts,jsx,tsx}` 收录 | 逐字一致 |
| `frontend/src/utils/__tests__/embedded-url.spec.ts` | `core/utils/__tests__/embedded-url.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/utils/__tests__/featureFlags.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/utils/__tests__/floatingPanel.spec.ts` | `core/utils/__tests__/floatingPanel.spec.ts` | blob `0a5a4624fdcb` → `aa79b7274e63`。依赖 `utils/floatingPanel.ts`。两侧 Vitest 的 `src/**/*.{test,spec}.{js,ts,jsx,tsx}` 收录 | 仅 import 路径变化 |
| `frontend/src/utils/__tests__/formatBytes.spec.ts` | `core/utils/__tests__/formatBytes.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/utils/__tests__/formatCompactNumber.spec.ts` | `core/utils/__tests__/formatCompactNumber.spec.ts` | blob `a5a9ed9f3719`。两侧 Vitest 的 `src/**/*.{test,spec}.{js,ts,jsx,tsx}` 收录 | 逐字一致 |
| `frontend/src/utils/__tests__/formatDateLocalInput.spec.ts` | `core/utils/__tests__/formatDateLocalInput.spec.ts` | blob `76b7af851f0a`。两侧 Vitest 的 `src/**/*.{test,spec}.{js,ts,jsx,tsx}` 收录 | 逐字一致 |
| `frontend/src/utils/__tests__/formatDateTimeLocalInput.spec.ts` | `core/utils/__tests__/formatDateTimeLocalInput.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/utils/__tests__/formatDateTimeToMinute.spec.ts` | `core/utils/__tests__/formatDateTimeToMinute.spec.ts` | blob `1e881adb180b`。两侧 Vitest 的 `src/**/*.{test,spec}.{js,ts,jsx,tsx}` 收录 | 逐字一致 |
| `frontend/src/utils/__tests__/formatMultiplier.spec.ts` | `core/utils/__tests__/formatMultiplier.spec.ts` | blob `9c3b68308557`。两侧 Vitest 的 `src/**/*.{test,spec}.{js,ts,jsx,tsx}` 收录 | 逐字一致 |
| `frontend/src/utils/__tests__/formatReasoningEffort.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/utils/__tests__/geminiExplicitCache.spec.ts` | `features/admin-accounts/__tests__/geminiExplicitCache.spec.ts` | blob `ef9f80158b6c` → `cae293e74348`。依赖 `utils/geminiExplicitCache.ts`。两侧 Vitest 的 `src/**/*.{test,spec}.{js,ts,jsx,tsx}` 收录 | 仅 import 路径变化 |
| `frontend/src/utils/__tests__/intervalPrices.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/utils/__tests__/ipGeoLookup.spec.ts` | `core/utils/__tests__/ipGeoLookup.spec.ts` | blob `ab1dd29e130b`。两侧 Vitest 的 `src/**/*.{test,spec}.{js,ts,jsx,tsx}` 收录 | 逐字一致 |
| `frontend/src/utils/__tests__/latencyHealth.spec.ts` | `core/utils/__tests__/latencyHealth.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/utils/__tests__/oauthAffiliate.spec.ts` | `core/utils/__tests__/oauthAffiliate.spec.ts` | W/L Vitest 自动发现；W 用例 persists affiliate referral code across pages → L persists affiliate referral code across pages | 仅 import 路径变化 |
| `frontend/src/utils/__tests__/openaiWsMode.spec.ts` | `core/utils/__tests__/openaiWsMode.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/utils/__tests__/pricing.formatScaled.spec.ts` | `core/utils/__tests__/pricing.formatScaled.spec.ts` | blob `6885061bee1a`。两侧 Vitest 的 `src/**/*.{test,spec}.{js,ts,jsx,tsx}` 收录 | 逐字一致 |
| `frontend/src/utils/__tests__/proxyExpiry.boundary.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/utils/__tests__/proxyExpiry.spec.ts` | `core/utils/__tests__/proxyExpiry.spec.ts` | blob `dc7c0b63f780`。两侧 Vitest 的 `src/**/*.{test,spec}.{js,ts,jsx,tsx}` 收录 | 逐字一致 |
| `frontend/src/utils/__tests__/rechargeBonus.spec.ts` | `features/billing/__tests__/rechargeBonus.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/utils/__tests__/registrationEmailBlacklist.spec.ts` | `features/admin-settings/__tests__/registrationEmailBlacklist.spec.ts` | blob `12deea0547be` → `914f58aeab26`。依赖 `utils/registrationEmailBlacklist.ts`。两侧 Vitest 的 `src/**/*.{test,spec}.{js,ts,jsx,tsx}` 收录 | 仅 import 路径变化 |
| `frontend/src/utils/__tests__/registrationEmailPolicy.spec.ts` | `core/utils/__tests__/registrationEmailPolicy.spec.ts` | blob `492a9a3d54d8` → `a91ffc019469`。依赖 `utils/registrationEmailPolicy.ts`。两侧 Vitest 的 `src/**/*.{test,spec}.{js,ts,jsx,tsx}` 收录 | 仅 import 路径变化 |
| `frontend/src/utils/__tests__/siteBillingMode.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/utils/__tests__/stableObjectKey.spec.ts` | `core/utils/__tests__/stableObjectKey.spec.ts` | blob `5a6f99f433bf` → `1d77c51b34e2`。依赖 `utils/stableObjectKey.ts`。两侧 Vitest 的 `src/**/*.{test,spec}.{js,ts,jsx,tsx}` 收录 | 仅 import 路径变化 |
| `frontend/src/utils/__tests__/subscriptionQuota.spec.ts` | `core/utils/__tests__/subscriptionQuota.spec.ts` | blob `9cc8bc707129`。两侧 Vitest 的 `src/**/*.{test,spec}.{js,ts,jsx,tsx}` 收录 | 逐字一致 |
| `frontend/src/utils/__tests__/tablePreferences.spec.ts` | `core/utils/__tests__/tablePreferences.spec.ts` | blob `6c7336b66e04` → `7f9b006ab64a`。依赖 `utils/tablePreferences.ts`。两侧 Vitest 的 `src/**/*.{test,spec}.{js,ts,jsx,tsx}` 收录 | 仅 import 路径变化 |
| `frontend/src/utils/__tests__/usageServiceTier.spec.ts` | `core/utils/__tests__/usageServiceTier.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/utils/accountQuota.ts` | `features/admin-accounts/presentation/accountQuota.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/utils/accountSelection.ts` | `features/admin-accounts/presentation/composables/accountSelection.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/utils/accountUsageRefresh.ts` | `core/utils/accountUsageRefresh.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/utils/apiError.ts` | `core/utils/apiError.ts` | blob `07a17aca139a`。引用方 W/L `AccountPriorityCell.vue` | 逐字一致 |
| `frontend/src/utils/authError.ts` | `core/utils/authError.ts` | blob `fb48e9c4f0e7`。引用方 W/L `authError.spec.ts` | 逐字一致 |
| `frontend/src/utils/billingMode.ts` | `core/utils/billingMode.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/utils/branding.ts` | `core/services/branding.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/utils/ccswitchImport.ts` | `core/utils/ccswitchImport.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/utils/codexAuthConfig.ts` | `core/utils/codexAuthConfig.ts` | blob `4143825a070d`。引用方 W/L `ccswitchImport.ts` | 逐字一致 |
| `frontend/src/utils/codexCatalogConfig.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/utils/device.ts` | `core/utils/device.ts` | blob `cd3930c5ede5`。引用方 W/L `main.ts` | 逐字一致 |
| `frontend/src/utils/embedded-url.ts` | `core/utils/embedded-url.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/utils/errorBadges.ts` | `core/utils/errorBadges.ts` | blob `3354f096f3cd`。引用方 W/L `UsageFilters.vue` | 逐字一致 |
| `frontend/src/utils/errorCategory.ts` | `core/utils/errorCategory.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/utils/featureFlags.ts` | `core/services/featureFlags.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/utils/floatingPanel.ts` | `core/utils/floatingPanel.ts` | blob `01ee00f101e5`。引用方 W/L `floatingPanel.spec.ts` | 逐字一致 |
| `frontend/src/utils/format.ts` | `core/utils/format.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/utils/formatters.ts` | `core/utils/formatters.ts` | blob `ebffa2e681bc`。引用方 W/L `UpstreamBillingRateCell.vue` | 逐字一致 |
| `frontend/src/utils/geminiExplicitCache.ts` | `features/admin-accounts/presentation/geminiExplicitCache.ts` | blob `72fc31170e54`。引用方 W/L `AccountUsageCell.vue` | 逐字一致 |
| `frontend/src/utils/imageUsage.ts` | `core/utils/imageUsage.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/utils/ipGeoLookup.ts` | `core/utils/ipGeoLookup.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/utils/keyGroupProviders.ts` | `features/keys/presentation/keyGroupProviders.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/utils/latencyHealth.ts` | `core/utils/latencyHealth.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/utils/maskApiKey.ts` | `core/utils/maskApiKey.ts` | blob `ab54980bc513`。引用方 W/L `MonitorKeyPickerDialog.vue` | 逐字一致 |
| `frontend/src/utils/oauthAffiliate.ts` | `core/utils/oauthAffiliate.ts` | W 引用 views/auth/LoginView.vue:253, views/auth/RegisterView.vue:400 → L 引用 features/auth/presentation/pages/LoginPage.vue:309, features/auth/presentation/pages/RegisterPage.vue:412。取推荐码、标准化、存取/清理 session/local 提示；L 安全存储适配。 | 本地适配 |
| `frontend/src/utils/openaiWsMode.ts` | `core/utils/openaiWsMode.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/utils/peak-rate.ts` | `core/utils/peak-rate.ts` | blob `1135d4fe379d`。引用方 W/L `AvailableChannelsTable.vue` | 逐字一致 |
| `frontend/src/utils/planType.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/utils/platformColors.ts` | `core/utils/platformColors.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/utils/pricing.ts` | `core/utils/pricing.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/utils/proxyExpiry.ts` | `core/utils/proxyExpiry.ts` | blob `527d6e7ac086`。引用方 W/L `proxyExpiry.spec.ts` | 逐字一致 |
| `frontend/src/utils/rechargeBonus.ts` | `features/billing/rechargeBonus.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/utils/registrationEmailBlacklist.ts` | `features/admin-settings/presentation/registrationEmailBlacklist.ts` | blob `4d38c7539bf0`。引用方 W/L `RegistrationEmailBlacklistEditor.vue` | 逐字一致 |
| `frontend/src/utils/registrationEmailPolicy.ts` | `core/utils/registrationEmailPolicy.ts` | blob `bdb3dbc565a3`。引用方 W/L `registrationEmailPolicy.spec.ts` | 逐字一致 |
| `frontend/src/utils/sanitize.ts` | `core/utils/sanitize.ts` | blob `a61a52e176bf`。引用方 W/L `ImageUpload.vue` | 逐字一致 |
| `frontend/src/utils/siteBillingMode.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/utils/stableObjectKey.ts` | `core/utils/stableObjectKey.ts` | blob `a61414f03fcb`。引用方 W/L `HeaderOverrideEditor.vue` | 逐字一致 |
| `frontend/src/utils/subscriptionQuota.ts` | `core/utils/subscriptionQuota.ts` | blob `d4135aa4bc65`。引用方 W/L `SubscriptionProgressMini.vue` | 逐字一致 |
| `frontend/src/utils/tablePreferences.ts` | `core/utils/tablePreferences.ts` | blob `ba65bf28e516`。引用方 W/L `Pagination.vue` | 逐字一致 |
| `frontend/src/utils/tencentCaptcha.ts` | `core/services/humanVerification.ts` | W 引用 components/TencentCaptchaGate.vue:22, components/__tests__/TencentCaptchaGate.spec.ts:4 → L 引用 features/auth/presentation/pages/LoginPage.vue:317, features/auth/presentation/pages/RegisterPage.vue:419。loadTencentCaptcha(region) 单飞加载、境内/国际区域选择与失败重试；SDK 生命周期在 HumanVerificationWidget。 | 本地适配 |
| `frontend/src/utils/url.ts` | `core/networks/url.ts<br>core/utils/url.ts` | 多候选，需按 feature/调用方消歧 | 未核对 |
| `frontend/src/utils/usageLoadQueue.ts` | `core/utils/usageLoadQueue.ts` | blob `042b12403279`。引用方 W/L `AccountUsageCell.vue` → `useAccountUsageLoader.ts` | 逐字一致 |
| `frontend/src/utils/usagePricing.ts` | `core/utils/usagePricing.ts` | blob `8c0dc2bdbec6`。引用方 W/L `UsageTable.vue` | 逐字一致 |
| `frontend/src/utils/usageRequestType.ts` | `core/utils/usageRequestType.ts` | blob `13aeaf68dcb4`。引用方 W/L `UsageCleanupDialog.vue` | 逐字一致 |
| `frontend/src/utils/usageServiceTier.ts` | `core/utils/usageServiceTier.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/views/HomeView.vue` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/views/KeyUsageView.vue` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/views/ModelPlazaView.vue` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/views/NotFoundView.vue` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/views/__tests__/HomeView.compact.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/views/__tests__/KeyUsageView.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/views/auth/DingTalkCallbackView.vue` | `features/auth/presentation/pages/DingTalkCallbackPage.vue` | W 引用 router/index.ts:115 → L 引用 core/routes/index.ts:120。钉钉 pending exchange / 创建 / 绑定 / 2FA，L 用 captcha_token 并支持本地验证码字段。 | 本地适配 |
| `frontend/src/views/auth/DingTalkEmailCompletionView.vue` | `features/auth/presentation/pages/DingTalkEmailCompletionPage.vue` | W 引用 router/index.ts:125 → L 引用 core/routes/index.ts:130。PendingOAuthCreateAccountForm → /auth/oauth/pending/create-account，成功 setToken、绑定流程回钉钉回调。 | 本地适配 |
| `frontend/src/views/auth/EmailVerifyView.vue` | `features/auth/presentation/pages/EmailVerifyPage.vue` | W 引用 router/index.ts:65, views/auth/__tests__/EmailVerifyView.spec.ts:4 → L 引用 core/routes/index.ts:70, features/auth/__tests__/EmailVerifyView.spec.ts:3。sendCode 与 handleVerify 均读取域名配额开关；消费过的票据清除。L 由内存恢复密码再加密；已验证邮箱建号免第二次人机票据，见 auth_oauth_pending_flow.go → VerifyHumanVerificationForRegister。 后端缺口：公开设置 registration_email_domain_quota_enabled。 | 部分完成 |
| `frontend/src/views/auth/ForgotPasswordView.vue` | `features/auth/presentation/pages/ForgotPasswordPage.vue` | W 引用 router/index.ts:144, views/auth/__tests__/TencentCaptchaForgotPassword.spec.ts:4 → L 引用 core/routes/index.ts:169, features/auth/__tests__/TencentCaptchaForgotPassword.spec.ts:4。校验邮箱后获取 action proof，取消不请求，成功发送 forgotPassword 并重置；保留本地验证码和通用 captcha_token。 | 本地适配 |
| `frontend/src/views/auth/LinuxDoCallbackView.vue` | `features/auth/presentation/pages/LinuxDoCallbackPage.vue` | W 引用 router/index.ts:85, views/auth/__tests__/LinuxDoCallbackView.spec.ts:4 → L 引用 core/routes/index.ts:90, features/auth/__tests__/LinuxDoCallbackView.spec.ts:9。pending session / 绑定 / 登录 2FA / 建号，L captcha_token 和本地 captcha_id/code 替代 W 专属 turnstile_token。 | 本地适配 |
| `frontend/src/views/auth/LoginView.vue` | `features/auth/presentation/pages/LoginPage.vue` | W 引用 router/index.ts:45, views/auth/index.ts:6 → L 引用 core/routes/index.ts:50, features/auth/presentation/pages/index.ts:6。动态注册入口、密码/TOTP、Passkey、OAuth start。L 等公开设置和 credential envelope；修复 Aliyun 从提交动作打开弹窗。 | 本地适配 |
| `frontend/src/views/auth/MCPOAuthAuthorizeView.vue` | `features/mcp/presentation/pages/MCPOAuthAuthorizePage.vue` | W 引用 router/index.ts:294, views/auth/__tests__/MCPOAuthAuthorizeView.spec.ts:4 → L 引用 core/routes/index.ts:148, features/mcp/__tests__/MCPOAuthAuthorizePage.spec.ts:4。对应 MCP consent，不是通用 OAuth2AuthorizePage。解析授权参数、step-up、同意/拒绝，L 增加必填 state。 | 本地适配 |
| `frontend/src/views/auth/OAuthCallbackView.vue` | `features/auth/presentation/pages/OAuthCallbackPage.vue` | W 引用 router/index.ts:75, views/auth/__tests__/MCPLoginRedirect.spec.ts:9 → L 引用 core/routes/index.ts:80, features/auth/__tests__/MCPLoginRedirect.spec.ts:9。pending exchange、邀请码、profile adoption、安全重定向。L 另处理 requires_2fa / temp_token。 | 本地适配 |
| `frontend/src/views/auth/OidcCallbackView.vue` | `features/auth/presentation/pages/OidcCallbackPage.vue` | W 引用 router/index.ts:134, views/auth/__tests__/OidcCallbackView.spec.ts:4 → L 引用 core/routes/index.ts:139, features/auth/__tests__/OidcCallbackView.spec.ts:9。授权完成、pending 创建/绑定、二步验证与重定向。L 接收统一验证码负载。 | 本地适配 |
| `frontend/src/views/auth/README.md` | `features/auth/README.md` | W/L feature 文档（无运行时调用方）。W 页面使用概览；L auth owner、session cookie / credential envelope、路由与验收说明。文档按本地架构重写。 | 本地适配 |
| `frontend/src/views/auth/RegisterView.vue` | `features/auth/presentation/pages/RegisterPage.vue` | W 引用 router/index.ts:55, views/auth/index.ts:7 → L 引用 core/routes/index.ts:60, features/auth/presentation/pages/index.ts:7。优惠码/邀请/推荐码、确认密码、注册/转邮箱验证。补服务端显式域名配额开关和错误提示。L 后端尚无该开关，缺省继续名单预检。 后端缺口：公开设置 registration_email_domain_quota_enabled。 | 部分完成 |
| `frontend/src/views/auth/ResetPasswordView.vue` | `features/auth/presentation/pages/ResetPasswordPage.vue` | W 引用 router/index.ts:154 → L 引用 core/routes/index.ts:179。resetPassword 请求、链接 token、密码确认与回登录路径。 | 仅 import 路径变化 |
| `frontend/src/views/auth/USAGE_EXAMPLES.md` | `features/auth/USAGE_EXAMPLES.md` | W/L feature 文档（无运行时调用方）。认证交互示例，按文档对照；示例不是当前接口契约，登录凭据和 token 生命周期以 auth README 及运行时代码为准。 | 仅 import 路径变化 |
| `frontend/src/views/auth/VISUAL_GUIDE.md` | `features/auth/VISUAL_GUIDE.md` | blob `a978b7315211`。认证页面的视觉指南文档 | 逐字一致 |
| `frontend/src/views/auth/WechatCallbackView.vue` | `features/auth/presentation/pages/WechatCallbackPage.vue` | W 引用 router/index.ts:95, views/auth/__tests__/WechatCallbackView.spec.ts:3 → L 引用 core/routes/index.ts:100, features/auth/__tests__/WechatCallbackView.spec.ts:8。微信 open/mp、pending 登录、建号、绑定和二步验证；作认证回调处理。 | 本地适配 |
| `frontend/src/views/auth/WechatPaymentCallbackView.vue` | `features/billing/presentation/pages/WechatPaymentCallbackPage.vue` | blob `225c84e13a6a`。引用方 W/L `index.ts` | 逐字一致 |
| `frontend/src/views/auth/__tests__/EmailVerifyView.spec.ts` | `features/auth/__tests__/EmailVerifyView.spec.ts` | W/L Vitest 自动发现；W 用例 acquires a fresh Tencent proof for each resend action → L uses the pending oauth verify-code endpoint when register data carries a pending auth session。L 覆盖 pending 建号/绑定、已消费票据、开启配额的非名单域名发码及建号；W 重复提交验证测试按 L 后端契约调整。 | 本地适配 |
| `frontend/src/views/auth/__tests__/LinuxDoCallbackView.spec.ts` | `features/auth/__tests__/LinuxDoCallbackView.spec.ts` | W/L Vitest 自动发现；W 用例 accepts the legacy fragment token success callback without pending-session exchange → L accepts the legacy fragment token success callback without pending-session exchange | 本地适配 |
| `frontend/src/views/auth/__tests__/LoginView.spec.ts` | `features/auth/__tests__/LoginPageSettingsResilience.spec.ts` | W/L Vitest 自动发现；W 用例 shows the registration entry when registration is enabled → L uses the injected/cache snapshot and enables the form without a second direct query。L 启用、关闭、缺失三态 + 异步设置首屏；另测加载失败和重试。 | 本地适配 |
| `frontend/src/views/auth/__tests__/MCPLoginRedirect.spec.ts` | `features/auth/__tests__/MCPLoginRedirect.spec.ts` | W/L Vitest 自动发现；W 用例 returns to the original OAuth query after password login → L returns to the original OAuth query after password login | 本地适配 |
| `frontend/src/views/auth/__tests__/MCPOAuthAuthorizeView.spec.ts` | `features/mcp/__tests__/MCPOAuthAuthorizePage.spec.ts` | W/L Vitest 自动发现；W 用例 previews the exact query, displays the client and full return address, and waits for explicit consent → L previews the exact query, displays the client and full return address, and waits for explicit consent | 本地适配 |
| `frontend/src/views/auth/__tests__/OAuthCallbackView.spec.ts` | `features/auth/__tests__/OAuthCallbackView.spec.ts` | W/L Vitest 自动发现；W 用例 renders localized callback copy actions → L renders localized callback copy actions | 本地适配 |
| `frontend/src/views/auth/__tests__/OidcCallbackView.spec.ts` | `features/auth/__tests__/OidcCallbackView.spec.ts` | W/L Vitest 自动发现；W 用例 accepts the legacy fragment token success callback without pending-session exchange → L accepts the legacy fragment token success callback without pending-session exchange | 本地适配 |
| `frontend/src/views/auth/__tests__/RegisterView.spec.ts` | `features/auth/__tests__/RegisterPage.spec.ts` | W/L Vitest 自动发现；W 用例 does not flash the promo-code field before disabled settings finish loading → L keeps the optional affiliate invitation field before Turnstile。L RegisterPage.spec.ts、RegisterViewCredentialStorage.spec.ts、registrationError.spec.ts 分测推荐、配额开关、首屏 promo、非秘密元数据、中英错误文案。 | 本地适配 |
| `frontend/src/views/auth/__tests__/TencentCaptchaActionGate.spec.ts` | `features/auth/__tests__/TencentCaptchaActionGate.spec.ts` | W/L Vitest 自动发现；W 用例 clicking login opens Tencent captcha before calling login → L clicking login opens Tencent captcha before calling login。补回 W 七个入口断言：账号、OAuth、Passkey、取消与无效表单。 | 移植补齐 |
| `frontend/src/views/auth/__tests__/TencentCaptchaForgotPassword.spec.ts` | `features/auth/__tests__/TencentCaptchaForgotPassword.spec.ts` | W/L Vitest 自动发现；W 用例 把公开设置中的站点传给验证码组件 → L 把公开设置中的站点传给验证码组件。补 W 的 intl region、ticket/randstr POST，另测 Aliyun 取消后重试。 | 移植补齐 |
| `frontend/src/views/auth/__tests__/WechatCallbackView.spec.ts` | `features/auth/__tests__/WechatCallbackView.spec.ts` | W/L Vitest 自动发现；W 用例 overrides an incompatible query mode with the configured open capability during bind recovery → L overrides an incompatible query mode with the configured open capability during bind recovery | 本地适配 |
| `frontend/src/views/auth/__tests__/WechatPaymentCallbackView.spec.ts` | `features/auth/__tests__/WechatPaymentCallbackView.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/views/auth/index.ts` | `features/auth/presentation/pages/index.ts` | W 引用 无直接静态导入 → L 引用 无直接静态导入。兼容导出 LoginView/RegisterView，L router 直接懒加载 Page。 | 仅 import 路径变化 |
| `frontend/src/views/public/LegalDocumentView.vue` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/views/setup/SetupWizardView.vue` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/views/user/AffiliateView.vue` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/views/user/AirwallexPaymentView.vue` | `features/billing/presentation/pages/AirwallexPaymentPage.vue` | blob `c9af90c47c11` → `bbb266c1d924`。路由映射为 AirwallexPaymentPage，从 paymentFlowResolver 恢复支付。另有 SDK 生命周期回归。 | 仅 import 路径变化 |
| `frontend/src/views/user/AvailableChannelsView.vue` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/views/user/BatchImageGuideView.vue` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/views/user/ChannelStatusV1View.vue` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/views/user/ChannelStatusV2View.vue` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/views/user/ChannelStatusView.vue` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/views/user/CustomPageView.vue` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/views/user/DashboardView.vue` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/views/user/KeysView.vue` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/views/user/MCPView.vue` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/views/user/PaymentQRCodeView.vue` | `features/billing/presentation/pages/PaymentQRCodePage.vue` | blob `b535b1468226` → `f9afe2caede9`。二维码独立路由使用真实 paymentStore 和订单 API，另有挂起后恢复倒计时回归。 | 仅 import 路径变化 |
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
| `frontend/src/views/user/__tests__/AirwallexPaymentView.lifecycle.spec.ts` | `features/billing/__tests__/AirwallexPaymentPage.lifecycle.spec.ts` | SDK 加载和初始化期间离开页面均不跳转，留在页面正常跳转。3 个用例通过。 | 移植补齐 |
| `frontend/src/views/user/__tests__/AirwallexPaymentView.spec.ts` | `features/billing/__tests__/AirwallexPaymentPage.spec.ts` | blob `586e66960451` → `2d95da856c82`。Vitest 收录并导入真实页面，使用相同的支付恢复键。 | 仅 import 路径变化 |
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
| `frontend/src/views/user/__tests__/paymentUx.spec.ts` | `features/billing/__tests__/paymentUxSignals.spec.ts` | blob `8d73d1fa25eb` → `e9d7fd4af10c`。Vitest 收录，直接导入 paymentUxSignals。 | 仅 import 路径变化 |
| `frontend/src/views/user/__tests__/paymentWechatResume.spec.ts` | `features/billing/__tests__/paymentWechatResumeResolver.spec.ts` | blob `85b2b0fd7040` → `919c9c49bc3d`。Vitest 收录，直接导入 paymentWechatResumeResolver。 | 仅 import 路径变化 |
| `frontend/src/views/user/__tests__/stripeLazyLoading.spec.ts` | `features/billing/__tests__/stripeLazyLoading.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/views/user/paymentUx.ts` | `features/billing/presentation/paymentUxSignals.ts` | blob `04fc797868fb` → `492c4497c70c`。PaymentPage 与 PaymentResultPage 调用，支付方式别名和错误分支逐行一致。 | 仅 import 路径变化 |
| `frontend/src/views/user/paymentWechatResume.ts` | `features/billing/presentation/paymentWechatResumeResolver.ts` | blob `8121bc56fc4b` → `95e851d19115`。PaymentPage 调用，核实查询清理、金额和订阅计划恢复逻辑。 | 仅 import 路径变化 |
| `frontend/src/vite-env.d.ts` | `vite-env.d.ts` | blob `6264aa8a7bba`。两侧 `tsconfig.json` 的 `src/**/*.ts` 收录 | 逐字一致 |

## 第一批复核

在本提交的仓库根目录运行以下命令（Python 3.10+ 和 Git）。脚本从两个提交读取 blob，核对原表行序、未核对行、已核实路径、依赖和计数。

```sh
python -X utf8 -c "from pathlib import Path; s=Path('frontend/PORT_MAP_USER.md').read_text(encoding='utf-8'); exec(s.split('~~~python\n')[1].split('\n~~~')[0])"
```

~~~python
import posixpath
import re
import subprocess
from collections import Counter
from pathlib import Path

W, L = '328db26f4', '3a94178c2'
root = 'frontend/src/'
ledger = Path('frontend/PORT_MAP_USER.md')
def git(*args):
    return subprocess.check_output(['git', *args])

def tree(rev):
    result = {}
    for line in git('ls-tree', '-r', rev, '--', root).decode().splitlines():
        meta, path = line.split('\t')
        result[path.removeprefix(root)] = meta.split()[2]
    return result

def resolve(files, parent, spec):
    path = spec[2:] if spec.startswith('@/') else posixpath.normpath(posixpath.join(posixpath.dirname(parent), spec))
    hits = [p for p in (path, path + '.ts', path + '.vue', path + '/index.ts') if p in files]
    assert len(hits) == 1, (parent, spec, hits)
    return hits[0]

rows = re.compile(r'^\| `frontend/src/([^`]+)` \| `([^`]+)` \| ([^|]+) \| ([^|]+) \|$', re.M)
base = rows.findall(git('show', L + ':' + ledger.as_posix()).decode())
current = rows.findall(git('show', 'aedcd49c7:' + ledger.as_posix()).decode())
assert len(base) == len(current) == len({r[0] for r in current}) == 683
upstream, local = tree(W), tree(L)
assert {r[0] for r in current} == {p for p in upstream if not p.startswith(('views/admin/', 'api/admin/', 'components/admin/'))}
mapping = {a: b for a, b, _, status in current if status != '未核对'}
assert len(set(mapping.values())) == len(mapping)
# 本批静态 import 包含具名（含多行）及默认导入。保留引号、绑定和所有其他字节。
imports = re.compile(rb'''(?m)^import\s+(?:\{[\w\s,$]*\}|[\w$]+)\s+from\s+(['"])([^'"\r\n]+)\1''')
counts = Counter()
for previous, row in zip(base, current):
    a, b, note, status = row
    assert a == previous[0]
    counts[status] += 1
    if status == '未核对':
        assert row == previous
        continue
    assert '<br>' not in previous[1]
    left, right = upstream[a], local[b]
    if status == '逐字一致':
        assert left == right and list(local.values()).count(right) == 1 and left[:12] in note, a
        continue
    assert status == '仅 import 路径变化' and left != right, a
    assert left[:12] in note and right[:12] in note, a
    source, target = (git('cat-file', 'blob', oid) for oid in (left, right))
    replacements = []
    for old, new in zip(imports.finditer(source), imports.finditer(target), strict=True):
        before, after = old[2].decode(), new[2].decode()
        if before.startswith(('.', '@/')):
            assert after.startswith(('.', '@/'))
            assert mapping[resolve(upstream, a, before)] == resolve(local, b, after), a
        else:
            assert before == after, a
        replacements.append((old.start(2), old.end(2), new[2]))
    for start, end, spec in reversed(replacements):
        source = source[:start] + spec + source[end:]
    assert source == target, a
assert counts == {'逐字一致': 85, '仅 import 路径变化': 14, '未核对': 584}, counts
print('PASS total=683 exact=85 import_only=14 unchecked=584')
~~~
