# 用户端与非 Admin 前端映射（阶段 8）

任务 6 第一批比对固定在 W `328db26f4` 和 L `3a94178c2`。范围是 W 的 `frontend/src`，排除 `views/admin/`、`api/admin/` 和 `components/admin/`。L 列路径相对于 `frontend/src/`。

| W 文件 | 已核实映射 | 逐字一致 | 仅 import 路径变化 | 移植补齐 | 本地适配 | 部分完成 | 冻结（F2） | 未核对 |
| ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| 683 | 391 | 101 | 58 | 59 | 158 | 13 | 2 | 292 |

逐字一致按 Git blob ID 判定，并核对文件归属、引用方或收录入口。仅 import 路径变化的行逐字保留导入绑定和其余源码，并核对 W 和 L 的本地模块解析路径。首批的依赖映射见文末脚本，后续批次在行内记录模块拆分及实际调用。结论限于文件映射，spec 行记录测试源码及收录入口。第一批的 584 个未核对项包含原表全部 53 个多候选项。第二批在 L `811347a8f` 找到支付和微信恢复模块及各自的回归测试，共 4 个改名文件。下方复核命令保留第一批的固定版本。

| W 文件（328db26f4） | L 路径（未核对项仅列候选） | 审计备注 | 状态 |
| --- | --- | --- | --- |
| `frontend/src/App.vue` | `App.vue` | W 714e66975b → L 78cea289d5。main.ts 挂载根组件，两侧处理 setup、公告、合规、favicon 和标题。L 保留客服通知，补订阅开关变化时清空或启动轮询及计费标题更新，appSubscriptionSync 挂载断言。公开 DTO 缺 subscription_enabled，缺省按启用。 | 部分完成 |
| `frontend/src/__tests__/integration/data-import.spec.ts` | `__tests__/integration/data-import.spec.ts` | 同路径候选，尚未语义审计 | 未核对 |
| `frontend/src/__tests__/integration/navigation.spec.ts` | `__tests__/integration/navigation.spec.ts` | W 54e3e1c062 → L 1a726247bf。两侧集成测试驱动导航加载、快速连续导航及预加载，L 使用 common/composables 和 core/routes 的依赖。 | 本地适配 |
| `frontend/src/__tests__/integration/proxy-data-import.spec.ts` | `__tests__/integration/proxy-data-import.spec.ts` | b96e253ba 补回部分导入、失败后重试及关闭弹窗只刷新一次的回归。7 个用例全部通过。 | 移植补齐 |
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
| `frontend/src/api/__tests__/codex.spec.ts` | `features/keys/__tests__/codexCatalog.spec.ts` | 覆盖网关前缀、授权请求、响应格式与 UTF-8 大小，另由 TestGatewayRoutesModelsPathsUseDistinctHandlers 核对实际路由。 新增设置应用 token 及 cookie 后的同源/跨源传输选项回归。 | 本地适配 |
| `frontend/src/api/__tests__/keys.bulkUpdate.spec.ts` | `features/keys/__tests__/keysDatasource.spec.ts` | 真实批量函数通过统一 client 逐个更新并去重，回归覆盖并发上限、部分失败与空集。 | 本地适配 |
| `frontend/src/api/__tests__/passkey.spec.ts` | `features/passkeys/__tests__/passkeyDatasource.spec.ts` | W/L Vitest 自动发现；W 用例 converts assertion options and response bytes to WebAuthn JSON → L converts assertion options and response bytes to WebAuthn JSON | 本地适配 |
| `frontend/src/api/__tests__/payment.spec.ts` | `features/billing/__tests__/paymentDatasource.spec.ts` | blob `e38fba57fbc6` → `f066d6714ccc`。实际 Vitest mock core/networks/client，覆盖支付请求协议。 | 仅 import 路径变化 |
| `frontend/src/api/__tests__/redeem.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/api/__tests__/settings.authSourceDefaults.spec.ts` | `features/admin-settings/__tests__/settings.authSourceDefaults.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/api/__tests__/settings.paymentVisibleMethods.spec.ts` | `features/admin-settings/__tests__/settings.paymentVisibleMethods.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/api/__tests__/settings.wechatConnect.spec.ts` | `features/admin-settings/__tests__/settings.wechatConnect.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/api/__tests__/tokenRefresh.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/api/__tests__/user.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/api/adminUIRequest.ts` | `core/networks/adminUIRequest.ts` | blob `0964c757475b`。引用方 W/L `adminUIRequest.spec.ts` | 逐字一致 |
| `frontend/src/api/announcements.ts` | `features/announcements/data/datasources/announcementsDatasource.ts` | 列表和单条已读两个请求沿用相同端点及参数，客户端由 core/networks 提供。 | 本地适配 |
| `frontend/src/api/auth.ts` | `features/auth/data/datasources/authDatasource.ts` | W 引用 views/auth/LoginView.vue:246, views/auth/RegisterView.vue:388 → L 引用 api/index.ts:22, core/stores/appStore.ts:15。L facade 分拆至 authSessionActions/authOAuthActions/authQueries/authVerificationActions 与 authDtos。密码走 credential envelope，refresh cookie + 内存 access token。 | 本地适配 |
| `frontend/src/api/batchImage.ts` | `core/i18n/locales/en/batchImage.ts<br>core/i18n/locales/zh/batchImage.ts` | 多候选，需按 feature/调用方消歧 | 未核对 |
| `frontend/src/api/channelMonitor.ts` | `core/constants/channelMonitor.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/api/channelMonitorV2.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/api/channels.ts` | `core/i18n/locales/en/admin/channels.ts<br>core/i18n/locales/zh/admin/channels.ts` | 多候选，需按 feature/调用方消歧 | 未核对 |
| `frontend/src/api/client.ts` | `core/networks/client.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/api/codex.ts` | `features/keys/data/datasources/codexCatalog.ts` | 公用 API 根路径与前缀保留，使用当前 API key Bearer GET /backend-api/codex/models?client_version=0.158.0。L /v1/models 返回标准列表，实际登记的 manifest handler 只接受 OpenAI 组。 目录由 core/networks/client 的 getGatewayWithApiKey 请求，仅用调用者 API key，credentials=omit、redirect=error。 | 本地适配 |
| `frontend/src/api/groups.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/api/index.ts` | `api/index.ts` | 同路径候选，尚未语义审计 | 未核对 |
| `frontend/src/api/keys.ts` | `features/keys/data/datasources/keysDatasource.ts` | W 导出符号均存在，CRUD 连接用户 /keys，批量修改保留每个 key 的结果。分组走 /groups/available 和 /groups/rates。 | 本地适配 |
| `frontend/src/api/mcp.ts` | `core/i18n/locales/en/mcp.ts<br>core/i18n/locales/zh/mcp.ts` | 多候选，需按 feature/调用方消歧 | 未核对 |
| `frontend/src/api/modelPlaza.ts` | `features/model-plaza/data/datasources/modelPlazaDatasource.ts` | 公开模型响应增加可选阶梯倍率类型，视频独立倍率保持可选，兼容旧服务端。 | 移植补齐 |
| `frontend/src/api/passkey.ts` | `features/passkeys/data/datasources/passkeyDatasource.ts` | W 引用 api/index.ts:22, api/__tests__/passkey.spec.ts:21 → L 引用 features/auth/presentation/stores/authStore.ts:34, features/passkeys/presentation/widgets/ProfilePasskeyCard.vue:187 | 仅 import 路径变化 |
| `frontend/src/api/payment.ts` | `features/billing/data/datasources/paymentDatasource.ts` | blob `e18508c53531` → `3cb3a287dce4`。请求统一经 core/networks/client，页面及订单组件直接消费。 | 仅 import 路径变化 |
| `frontend/src/api/redeem.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/api/setup.ts` | `__tests__/setup.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/api/subscriptions.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/api/tokenRefresh.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/api/totp.ts` | `features/profile/data/datasources/totpDatasource.ts` | W 引用 api/index.ts:21 → L 引用 features/auth/presentation/widgets/TotpStepUpDialog.vue:75, api/index.ts:33 | 仅 import 路径变化 |
| `frontend/src/api/url.ts` | `core/networks/url.ts` | blob `a2cde2561f85`。两侧 api client 直接导入 getAPIBaseURL。 | 逐字一致 |
| `frontend/src/api/usage.ts` | `features/usage/data/datasources/usageDatasource.ts` | W 导出符号均存在，查询、统计、快照、错误详情对应用户路由，L 另有 pending usage 查询；每日用量走 /user/api-keys/:id/usage/daily。 | 本地适配 |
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
| `frontend/src/components/__tests__/ApiKeyCreate.spec.ts` | `features/keys/__tests__/ApiKeyCreate.spec.ts` | 创建成功、分组字段、失败提示、空名与提交中禁用五例，实际页面另通过 KeysPage 调用 keysAPI.create。 | 本地适配 |
| `frontend/src/components/__tests__/Dashboard.spec.ts` | `features/dashboard-user/__tests__/Dashboard.spec.ts` | 保留 W Dashboard 用例，依赖路径指向本地 feature。 | 本地适配 |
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
| `frontend/src/components/charts/TokenUsageTrend.vue` | `common/widgets/charts/TokenUsageTrend.vue` | W 328db26f4 第4行，L 第4行 tokenUsageTrend。额外共用组件，管理和用户 UsagePage 均实际渲染。W/L 图表计算一致，L 将标题和空态移到两种路由可加载的 dashboard 语言包。 | 本地适配 |
| `frontend/src/components/charts/UserBreakdownSubTable.vue` | `common/widgets/charts/UserBreakdownSubTable.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/charts/__tests__/GroupDistributionChart.spec.ts` | `common/widgets/charts/__tests__/GroupDistributionChart.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/charts/__tests__/ModelDistributionChart.spec.ts` | `common/widgets/charts/__tests__/ModelDistributionChart.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/charts/__tests__/TokenUsageTrend.spec.ts` | `common/widgets/charts/__tests__/TokenUsageTrend.spec.ts` | W 328db26f4 第29行，L 第29行 calculates cache hit rate。共用图表三例验证普通、零分母与含 Anthropic cache_creation 的命中率，W/L 断言一致，测试语言键随组件改为共享命名空间。 | 本地适配 |
| `frontend/src/components/common/AnnouncementBell.vue` | `common/widgets/data/AnnouncementBell.vue` | 单条确认等待 markAsRead 成功后关闭，失败保留详情并提示。L 使用共享 body 滚动锁。 | 本地适配 |
| `frontend/src/components/common/AnnouncementPopup.vue` | `common/widgets/data/AnnouncementPopup.vue` | 两种展示模式沿用原有弹窗队列、富文本净化和确认行为。L 使用可释放的滚动锁。 | 本地适配 |
| `frontend/src/components/common/AutoRefreshButton.vue` | `common/widgets/data/AutoRefreshButton.vue` | blob `e73b1cfa3ada`。引用方 W/L `MonitorHero.vue` | 逐字一致 |
| `frontend/src/components/common/BaseDialog.vue` | `common/widgets/feedback/BaseDialog.vue` | W 调用 views/user/MCPView.vue:85, views/user/KeysView.vue:1225 → L 调用 common/widgets/feedback/ConfirmDialog.vue:37, features/keys/presentation/pages/KeysPage.vue:249。叠层 Escape、稳定标题 ID、重开滚动归零。保留 L page 模式、initialFocus 和共享滚动锁。 | 移植补齐 |
| `frontend/src/components/common/ConfirmDialog.vue` | `common/widgets/feedback/ConfirmDialog.vue` | blob `6ffd9b773c28`。引用方 W/L `OllamaCloudUsageSettings.vue` | 逐字一致 |
| `frontend/src/components/common/DataTable.vue` | `common/widgets/data/DataTable.vue` | W 调用 views/user/KeysView.vue:1223, views/admin/UsersView.vue:812 → L 调用 common/widgets/README.md:259, features/keys/presentation/widgets/KeysTable.vue:3。列排序及本地偏好采用 safeStorage，表格 props、排序和插槽协议保留。 | 本地适配 |
| `frontend/src/components/common/DateRangePicker.vue` | `common/widgets/forms/DateRangePicker.vue` | W 调用 views/user/UsageView.vue:231, views/admin/UsageView.vue:195 → L 调用 features/usage/presentation/pages/UsagePage.vue:224, features/admin-usage/presentation/pages/UsagePage.vue:206。关闭丢弃草稿、跨午夜计算预设。L last24Hours 保留精确到时间的区间，日期输入用 YYYY-MM-DD。 | 本地适配 |
| `frontend/src/components/common/EmptyState.vue` | `common/widgets/feedback/EmptyState.vue` | W 调用 views/user/KeysView.vue:1227, views/admin/UsersView.vue:815 → L 调用 features/keys/presentation/widgets/KeysTable.vue:4, features/admin-users/presentation/pages/UsersPage.vue:605 | 仅 import 路径变化 |
| `frontend/src/components/common/ExportProgressDialog.vue` | `common/widgets/feedback/ExportProgressDialog.vue` | blob `f8712a479bdd`。引用方 W/L `UsageExportProgress.vue` | 逐字一致 |
| `frontend/src/components/common/GrokFreeIcon.vue` | `common/widgets/icons/GrokFreeIcon.vue` | blob `2f8adb0f0927`。引用方 W/L `PlatformTypeBadge.vue` | 逐字一致 |
| `frontend/src/components/common/GroupBadge.vue` | `common/widgets/data/GroupBadge.vue` | W 调用 views/user/KeysView.vue:1233, views/admin/UsersView.vue:816 → L 调用 common/widgets/data/GroupSelector.vue:62, common/widgets/data/GroupOptionItem.vue:64。公共翻译域负责有效期，保留本地平台配色。 | 本地适配 |
| `frontend/src/components/common/GroupCapacityBadge.vue` | `common/widgets/data/GroupCapacityBadge.vue` | blob `a8580b54e9fe`。引用方 W/L `GroupsView.vue` → `GroupsPage.vue` | 逐字一致 |
| `frontend/src/components/common/GroupOptionItem.vue` | `common/widgets/data/GroupOptionItem.vue` | W 调用 views/user/KeysView.vue:1234, views/admin/RedeemView.vue:642 → L 调用 features/admin-redeem/presentation/pages/RedeemPage.vue:698, features/admin-users/presentation/widgets/UserApiKeysDialog.vue:119。费率、峰时倍率、公用 groups.rateLabel 翻译域。 | 本地适配 |
| `frontend/src/components/common/GroupSelector.vue` | `common/widgets/data/GroupSelector.vue` | W 调用 components/account/EditAccountModal.vue:3444, components/account/CreateAccountModal.vue:4190 → L 调用 features/admin-accounts/presentation/widgets/BulkEditAccountDialog.vue:660, features/activity-center/presentation/pages/AdminActivityCenterPage.vue:498。简单模式隐藏组合分组并清理选中 ID，普通模式保留组合分组。 | 移植补齐 |
| `frontend/src/components/common/HelpTooltip.vue` | `common/widgets/feedback/HelpTooltip.vue` | W 调用 views/admin/AccountsView.vue:508, views/admin/ChannelMonitorView.vue:190 → L 调用 features/admin-ops/presentation/widgets/OpsMetricsGrid.vue:4, features/admin-ops/presentation/widgets/OpsLatencyChart.vue:8。同一 blob fee25fbfd80f。验证从 trigger 移到悬浮提示、折返和离开，以及点击模式。 | 移植补齐 |
| `frontend/src/components/common/ImageUpload.vue` | `common/widgets/data/ImageUpload.vue` | W 调用 views/admin/SettingsView.vue:8996, components/common/__tests__/ImageUpload.readOrder.spec.ts:3 → L 调用 features/admin-settings/presentation/widgets/settings-tabs/SettingsGeneralTab.vue:585, features/admin-settings/presentation/widgets/settings-tabs/SettingsPaymentTab.vue:563。保留 SVG 清洗、旧 FileReader 身份检查和 abort，恢复本地化上传/移除/读错提示。 | 移植补齐 |
| `frontend/src/components/common/Input.vue` | `common/widgets/forms/Input.vue` | blob `a6c531cf0e31`。引用方 W/L `AdminComplianceDialog.vue` | 逐字一致 |
| `frontend/src/components/common/IpGeoBatchToolbar.vue` | `common/widgets/data/IpGeoBatchToolbar.vue` | W 调用 components/user/UserErrorRequestsTable.vue:131, views/admin/ops/components/OpsErrorLogTable.vue:188 → L 调用 features/admin-ops/presentation/widgets/OpsErrorLogTable.vue:188, features/usage/presentation/widgets/UserErrorRequestsTable.vue:131 | 仅 import 路径变化 |
| `frontend/src/components/common/IpGeoCell.vue` | `common/widgets/data/IpGeoCell.vue` | W 调用 components/admin/usage/UsageTable.vue:597, components/user/UserErrorRequestsTable.vue:130 → L 调用 features/admin-usage/presentation/widgets/UsageTable.vue:635, features/admin-ops/presentation/widgets/OpsErrorLogTable.vue:187 | 仅 import 路径变化 |
| `frontend/src/components/common/LoadingSpinner.vue` | `common/widgets/feedback/LoadingSpinner.vue` | blob `b368ba584f77`。引用方 W/L `DailyRevenueChart.vue` | 逐字一致 |
| `frontend/src/components/common/LocaleSwitcher.vue` | `common/widgets/data/LocaleSwitcher.vue` | W 调用 views/HomeView.vue:500, views/KeyUsageView.vue:424 → L 调用 common/pages/HomePage.vue:496, common/widgets/layout/AppHeader.vue:281 | 仅 import 路径变化 |
| `frontend/src/components/common/ModelIcon.vue` | `common/widgets/icons/ModelIcon.vue` | blob `2a05bf71fac2`。引用方 W/L `ModelWhitelistSelector.vue` | 逐字一致 |
| `frontend/src/components/common/MonitorQuotaView.vue` | `—` | W 328db26f4 的三个运行时调用均展示渠道监控配额：components/admin/monitor/MonitorPrimaryModelCell.vue:68、MonitorRunResultDialog.vue:44、components/user/monitor/MonitorCard.vue:92。docs/UPSTREAM_GLOBAL_AUDIT_SCOPE_20261123.md:244 与 docs/PORT_PROGRESS.md:1115 将 quota 快照及 W226 归入 F2 冻结。 | 冻结（F2） |
| `frontend/src/components/common/NavigationProgress.vue` | `common/widgets/feedback/NavigationProgress.vue` | blob `d6ea47ee1c77` → `6e12f9b1c993`。依赖 `composables/useNavigationLoading.ts`。引用方 W/L `App.vue` | 仅 import 路径变化 |
| `frontend/src/components/common/Pagination.vue` | `common/widgets/data/Pagination.vue` | W 调用 views/user/UsageView.vue:229, views/user/KeysView.vue:1224 → L 调用 features/keys/presentation/pages/KeysPage.vue:248, features/usage/presentation/pages/UsagePage.vue:222。数字或字符串跳页输入归一化、Enter、空值与页码上界。 | 本地适配 |
| `frontend/src/components/common/PlatformIcon.vue` | `common/widgets/icons/PlatformIcon.vue` | W 调用 views/user/KeysView.vue:1240, views/admin/GroupsView.vue:4354 → L 调用 common/widgets/data/GroupBadge.vue:35, common/widgets/icons/PlatformTypeBadge.vue:73。补 command_code/cline 和 W 厂商标志，保留 L multimodal 图标。 | 移植补齐 |
| `frontend/src/components/common/PlatformTypeBadge.vue` | `common/widgets/icons/PlatformTypeBadge.vue` | W 调用 views/admin/ProxiesView.vue:984, views/admin/AccountsView.vue:529 → L 调用 features/admin-proxies/presentation/widgets/ProxyPageDialogs.vue:6, features/admin-accounts/presentation/widgets/AccountsTableView.vue:508。按 OpenAI SKU 显示 Pro 100/200/500、Business、Enterprise、Edu，保留 L Agent Identity、PAT 和 Grok 档位。 | 移植补齐 |
| `frontend/src/components/common/ProxyAdBanner.vue` | `common/widgets/data/ProxyAdBanner.vue` | W 调用 views/admin/ProxiesView.vue:982, components/account/EditAccountModal.vue:3443 → L 调用 features/admin-proxies/presentation/widgets/CreateProxyDialog.vue:4, features/admin-accounts/presentation/widgets/edit/EditAccountAdvancedFields.vue:878 | 仅 import 路径变化 |
| `frontend/src/components/common/ProxySelector.vue` | `common/widgets/data/ProxySelector.vue` | W 调用 views/admin/SettingsView.vue:8995, views/admin/RiskControlView.vue:1159 → L 调用 features/admin-risk-control/presentation/pages/RiskControlPage.vue:762, features/admin-accounts/presentation/widgets/BulkEditCapacityFields.vue:142。单条/批量代理测试的进行中和失败状态，现有 L 逻辑一致。 | 本地适配 |
| `frontend/src/components/common/README.md` | `common/widgets/README.md` | 公共 widget API 与示例，L 文档保留本地目录、表格偏好与说明。 | 本地适配 |
| `frontend/src/components/common/SearchInput.vue` | `common/widgets/forms/SearchInput.vue` | W 调用 views/user/KeysView.vue:1229, views/user/BatchImageGuideView.vue:762 → L 调用 features/keys/presentation/pages/KeysPage.vue:252, features/admin-accounts/presentation/widgets/AccountTableFilters.vue:24。组合输入完成后更新 v-model 与延迟 search，专属用例检查逐次和组合事件。 | 本地适配 |
| `frontend/src/components/common/Select.vue` | `common/widgets/forms/Select.vue` | W 调用 views/user/KeysView.vue:1228, views/user/UsageView.vue:230 → L 调用 common/widgets/data/Pagination.vue:124, features/keys/presentation/pages/KeysPage.vue:251。远程模式不做本地过滤，300ms 防抖、关闭取消、loading、键盘、IME 和高亮。L 弹层向左避让视口右边界。 | 移植补齐 |
| `frontend/src/components/common/Skeleton.vue` | `common/widgets/feedback/Skeleton.vue` | blob `aa90a6198bd5`。两侧均未发现 src 内直接路径引用，仅核实组件文件 | 逐字一致 |
| `frontend/src/components/common/StatCard.vue` | `common/widgets/data/StatCard.vue` | W 调用 components/common/index.ts:6 → L 调用 common/widgets/index.ts:4 | 仅 import 路径变化 |
| `frontend/src/components/common/StatusBadge.vue` | `common/widgets/data/StatusBadge.vue` | blob `a844b6cc330a`。两侧均未发现 src 内直接路径引用，仅核实组件文件 | 逐字一致 |
| `frontend/src/components/common/SubscriptionProgressMini.vue` | `common/widgets/data/SubscriptionProgressMini.vue` | W 调用 components/layout/AppHeader.vue:261, components/common/__tests__/SubscriptionProgressMini.spec.ts:3 → L 调用 common/widgets/layout/AppHeader.vue:282, common/widgets/data/__tests__/SubscriptionProgressMini.spec.ts:3。显式 subscription_enabled=false 时隐藏且挂载不取订阅，日期按日历显示。L 公开设置 DTO 的该开关待设置 owner，缺省沿用 opt-out。 | 部分完成 |
| `frontend/src/components/common/TextArea.vue` | `common/widgets/forms/TextArea.vue` | blob `d392fbfd58a4`。引用方 W/L `AccountTestModal.vue` → `AccountTestDialog.vue` | 逐字一致 |
| `frontend/src/components/common/Toast.vue` | `common/widgets/feedback/Toast.vue` | W 调用 App.vue:4, components/common/index.ts:7 → L 调用 App.vue:4, common/widgets/index.ts:8 | 仅 import 路径变化 |
| `frontend/src/components/common/Toggle.vue` | `common/widgets/forms/Toggle.vue` | blob `9e9b4333092c`。引用方 W/L `OllamaCloudUsageSettings.vue` | 逐字一致 |
| `frontend/src/components/common/VersionBadge.vue` | `common/widgets/data/VersionBadge.vue` | W 调用 components/layout/AppSidebar.vue:195 → L 调用 common/widgets/layout/AppSidebar.vue:219。L 采用本项目安装源、集群更新入口、回滚/重启二次确认。 | 本地适配 |
| `frontend/src/components/common/__tests__/AnnouncementBell.spec.ts` | `common/widgets/data/__tests__/AnnouncementBell.spec.ts` | 验证打开公告后提交失败仍可重试，成功后才关闭并报告成功。 | 移植补齐 |
| `frontend/src/components/common/__tests__/AnnouncementPopup.spec.ts` | `common/widgets/data/__tests__/AnnouncementPopup.spec.ts` | 保留预览、用户态关闭与卸载测试，增加 L 滚动锁覆盖。 | 本地适配 |
| `frontend/src/components/common/__tests__/BaseDialog.escape.spec.ts` | `common/widgets/feedback/__tests__/BaseDialog.escape.spec.ts` | W/L Vitest 自动发现，W 用例 closes only the most recently opened dialog, then allows the parent to close; does not dismiss a parent behind a child that disallows Escape，L 用例 closes only the most recently opened dialog, then allows the parent to close; does not dismiss a parent behind a child that disallows Escape。叠层 Escape、稳定标题 ID、重开滚动归零。保留 L page 模式、initialFocus 和共享滚动锁。 | 仅 import 路径变化 |
| `frontend/src/components/common/__tests__/BaseDialog.ids.spec.ts` | `common/widgets/feedback/__tests__/BaseDialog.ids.spec.ts` | W/L Vitest 自动发现，W 用例 associates simultaneous dialogs with their own title; keeps the title association stable when a dialog is reopened，L 用例 associates simultaneous dialogs with their own title; keeps the title association stable when a dialog is reopened。同一 blob 4e315bdde92c。叠层 Escape、稳定标题 ID、重开滚动归零。保留 L page 模式、initialFocus 和共享滚动锁。 | 移植补齐 |
| `frontend/src/components/common/__tests__/BaseDialog.scrollLock.spec.ts` | `common/widgets/feedback/__tests__/BaseDialog.scrollLock.spec.ts` | W/L Vitest 自动发现，W 用例 keeps the body locked when a hidden sibling mounts or unmounts; keeps the lock until the last visible dialog closes，L 用例 keeps the body locked when a hidden sibling mounts or unmounts; keeps the lock until the last visible dialog closes。同一 blob 3e4182f3c274。叠层 Escape、稳定标题 ID、重开滚动归零。保留 L page 模式、initialFocus 和共享滚动锁。 | 移植补齐 |
| `frontend/src/components/common/__tests__/BaseDialog.spec.ts` | `common/widgets/feedback/__tests__/BaseDialog.spec.ts` | W/L Vitest 自动发现，W 用例 resets body scroll position when reopened，L 用例 can focus the dialog without scrolling to a later action; does not release another dialog scroll lock when a hidden dialog mounts。叠层 Escape、稳定标题 ID、重开滚动归零。保留 L page 模式、initialFocus 和共享滚动锁。 | 移植补齐 |
| `frontend/src/components/common/__tests__/DataTable.spec.ts` | `common/widgets/data/__tests__/DataTable.spec.ts` | blob `b77831da693c`。两侧 Vitest 的 `src/**/*.{test,spec}.{js,ts,jsx,tsx}` 收录 | 逐字一致 |
| `frontend/src/components/common/__tests__/DateRangePicker.dismiss.spec.ts` | `common/widgets/forms/__tests__/DateRangePicker.dismiss.spec.ts` | W/L Vitest 自动发现，W 用例 discards draft dates when dismissed with %s; retains a newly applied range after the parent accepts both updates，L 用例 discards draft dates when dismissed with %s; retains a newly applied range after the parent accepts both updates。同一 blob 222cd54b0839。关闭丢弃草稿、跨午夜计算预设。L last24Hours 保留精确到时间的区间，日期输入用 YYYY-MM-DD。 | 移植补齐 |
| `frontend/src/components/common/__tests__/DateRangePicker.midnight.spec.ts` | `common/widgets/forms/__tests__/DateRangePicker.midnight.spec.ts` | W/L Vitest 自动发现，W 用例 refreshes %s when the page stays mounted overnight; updates the maximum selectable date when reopened，L 用例 refreshes %s when the page stays mounted overnight; updates the maximum selectable date when reopened。同一 blob 79e240456464。关闭丢弃草稿、跨午夜计算预设。L last24Hours 保留精确到时间的区间，日期输入用 YYYY-MM-DD。 | 移植补齐 |
| `frontend/src/components/common/__tests__/DateRangePicker.spec.ts` | `common/widgets/forms/__tests__/DateRangePicker.spec.ts` | W/L Vitest 自动发现，W 用例 uses last 24 hours as the default recognized preset; emits range updates with last24Hours preset when applied，L 用例 discards edits when dismissed and preserves a later applied range; computes relative presets again after midnight without a timer。关闭丢弃草稿、跨午夜计算预设。L last24Hours 保留精确到时间的区间，日期输入用 YYYY-MM-DD。 | 本地适配 |
| `frontend/src/components/common/__tests__/GroupOptionItem.spec.ts` | `common/widgets/data/__tests__/GroupOptionItem.spec.ts` | W/L Vitest 自动发现，W 用例 applies multiline and overflow-safe text styles，L 用例 applies multiline and overflow-safe text styles; renders the shared rate label for $consumer/$permission/$locale without exposing a locale key。费率、峰时倍率、公用 groups.rateLabel 翻译域。 | 本地适配 |
| `frontend/src/components/common/__tests__/GroupSelector.spec.ts` | `common/widgets/data/__tests__/GroupSelector.spec.ts` | W/L Vitest 自动发现，W 用例 hides composite groups in simple mode and preserves basic groups; keeps composite groups available in advanced mode，L 用例 hides composite groups in simple mode and preserves basic groups; keeps composite groups available in advanced mode。简单模式隐藏组合分组并清理选中 ID，普通模式保留组合分组。 | 移植补齐 |
| `frontend/src/components/common/__tests__/HelpTooltip.spec.ts` | `common/widgets/feedback/__tests__/HelpTooltip.spec.ts` | W/L Vitest 自动发现，W 用例 keeps the existing hover interaction by default; keeps a hover tooltip open while the pointer moves between the trigger and the tooltip，L 用例 keeps the existing hover interaction by default; supports click-to-toggle details and closes on outside click。验证从 trigger 移到悬浮提示、折返和离开，以及点击模式。 | 移植补齐 |
| `frontend/src/components/common/__tests__/ImageUpload.readOrder.spec.ts` | `common/widgets/data/__tests__/ImageUpload.readOrder.spec.ts` | W/L Vitest 自动发现，W 用例 keeps the newest %s selection when reads finish out of order; does not restore an image after the remove button is clicked，L 用例 keeps the newest %s selection when reads finish out of order; does not restore an image after the remove button is clicked。同一 blob 07f9689b8d97。保留 SVG 清洗、旧 FileReader 身份检查和 abort，恢复本地化上传/移除/读错提示。 | 移植补齐 |
| `frontend/src/components/common/__tests__/IpGeoCell.spec.ts` | `common/widgets/data/__tests__/IpGeoCell.spec.ts` | W/L Vitest 自动发现，W 用例 renders a clickable fetch link in idle state and triggers fetchOne on click; renders loading state，L 用例 renders a clickable fetch link in idle state and triggers fetchOne on click; renders loading state | 仅 import 路径变化 |
| `frontend/src/components/common/__tests__/LocaleSwitcher.spec.ts` | `common/widgets/data/__tests__/LocaleSwitcher.spec.ts` | W/L Vitest 自动发现，W 用例 reloads the page after switching to another language; does nothing when the current language is chosen again，L 用例 reloads the page after switching to another language; does nothing when the current language is chosen again | 移植补齐 |
| `frontend/src/components/common/__tests__/MonitorQuotaView.spec.ts` | `—` | W 328db26f4 此 spec 第 5 行直接导入 MonitorQuotaView，七个用例专测 F2 快照的用量、余额、空值与错误状态。随组件按 docs/PORT_PROGRESS.md:1115 冻结。 | 冻结（F2） |
| `frontend/src/components/common/__tests__/NavigationProgress.spec.ts` | `common/widgets/feedback/__tests__/NavigationProgress.spec.ts` | W/L Vitest 自动发现，W 用例 isLoading=false 时进度条应该隐藏; isLoading=true 时进度条应该可见，L 用例 isLoading=false 时进度条应该隐藏; isLoading=true 时进度条应该可见 | 仅 import 路径变化 |
| `frontend/src/components/common/__tests__/Pagination.jump.spec.ts` | `common/widgets/data/__tests__/Pagination.jump.spec.ts` | W/L Vitest 自动发现，W 用例 jumps to the entered numeric page using %s; clamps an entered page to the last page，L 用例 jumps to the entered numeric page using %s; clamps an entered page to the last page。同一 blob 59e0870dbae0。数字或字符串跳页输入归一化、Enter、空值与页码上界。 | 移植补齐 |
| `frontend/src/components/common/__tests__/PlatformTypeBadge.grok.spec.ts` | `common/widgets/icons/__tests__/PlatformTypeBadge.grok.spec.ts` | W/L Vitest 自动发现，W 用例 renders FREE and BASIC as Grok Free with a lightweight plan icon; keeps SuperGrok labels compatible and marks paid Grok plans，L 用例 renders FREE and BASIC as Grok Free with a lightweight plan icon; keeps SuperGrok labels compatible and marks paid Grok plans。按 OpenAI SKU 显示 Pro 100/200/500、Business、Enterprise、Edu，保留 L Agent Identity、PAT 和 Grok 档位。 | 本地适配 |
| `frontend/src/components/common/__tests__/PlatformTypeBadge.openaiPlans.spec.ts` | `common/widgets/icons/__tests__/PlatformTypeBadge.openaiPlans.spec.ts` | W/L Vitest 自动发现，W 用例 labels pro / chatgptpro as Pro 200 with the Pro color; labels prolite as Pro 100 sharing the Pro color，L 用例 labels pro / chatgptpro as Pro 200 with the Pro color; labels prolite as Pro 100 sharing the Pro color。同一 blob a0802a049d27。按 OpenAI SKU 显示 Pro 100/200/500、Business、Enterprise、Edu，保留 L Agent Identity、PAT 和 Grok 档位。 | 移植补齐 |
| `frontend/src/components/common/__tests__/ProxySelector.testing.spec.ts` | `common/widgets/data/__tests__/ProxySelector.testing.spec.ts` | W/L Vitest 自动发现，W 用例 does not restart an individual test when a batch is started; shows per-proxy outcomes and allows another batch after a failure，L 用例 does not restart an individual test when a batch is started; shows per-proxy outcomes and allows another batch after a failure。同一 blob f175fa6a92c2。单条/批量代理测试的进行中和失败状态，现有 L 逻辑一致。 | 移植补齐 |
| `frontend/src/components/common/__tests__/SearchInput.spec.ts` | `common/widgets/forms/__tests__/SearchInput.spec.ts` | W/L Vitest 自动发现，W 用例 waits for committed IME text before updating or searching; still updates plain text immediately and debounces searches，L 用例 waits for committed IME text before updating or searching; still updates plain text immediately and debounces searches。同一 blob 02bee44af7f3。组合输入完成后更新 v-model 与延迟 search，专属用例检查逐次和组合事件。 | 移植补齐 |
| `frontend/src/components/common/__tests__/Select.ime.spec.ts` | `common/widgets/forms/__tests__/Select.ime.spec.ts` | W/L Vitest 自动发现，W 用例 leaves composing %s to the input method，L 用例 leaves composing %s to the input method。同一 blob 7d92ab201fe2。远程模式不做本地过滤，300ms 防抖、关闭取消、loading、键盘、IME 和高亮。L 弹层向左避让视口右边界。 | 移植补齐 |
| `frontend/src/components/common/__tests__/Select.keyboard.spec.ts` | `common/widgets/forms/__tests__/Select.keyboard.spec.ts` | W/L Vitest 自动发现，W 用例 selects an enabled option without a search input (%s); allows Escape to close a non-searchable dropdown and restore trigger focus，L 用例 selects an enabled option without a search input (%s); allows Escape to close a non-searchable dropdown and restore trigger focus。同一 blob e4af8a4593d4。远程模式不做本地过滤，300ms 防抖、关闭取消、loading、键盘、IME 和高亮。L 弹层向左避让视口右边界。 | 移植补齐 |
| `frontend/src/components/common/__tests__/Select.searchHighlight.spec.ts` | `common/widgets/forms/__tests__/Select.searchHighlight.spec.ts` | W/L Vitest 自动发现，W 用例 selects a filtered result when the previous highlight index is no longer valid; restores keyboard selection after a search with no matches，L 用例 selects a filtered result when the previous highlight index is no longer valid; restores keyboard selection after a search with no matches。同一 blob 5e2b65e3a3df。远程模式不做本地过滤，300ms 防抖、关闭取消、loading、键盘、IME 和高亮。L 弹层向左避让视口右边界。 | 移植补齐 |
| `frontend/src/components/common/__tests__/Select.spec.ts` | `common/widgets/forms/__tests__/Select.spec.ts` | W/L Vitest 自动发现，W 用例 preserves the existing 200px minimum width when space is available; shrinks the minimum width to fit near the right viewport edge，L 用例 preserves the existing 200px minimum width when space is available; moves a visible right-edge dropdown left without shrinking it into a narrow strip。远程模式不做本地过滤，300ms 防抖、关闭取消、loading、键盘、IME 和高亮。L 弹层向左避让视口右边界。 | 移植补齐 |
| `frontend/src/components/common/__tests__/SubscriptionProgressMini.spec.ts` | `common/widgets/data/__tests__/SubscriptionProgressMini.spec.ts` | W/L Vitest 自动发现，W 用例 labels %s as %s，L 用例 hides subscriptions and skips the fetch when disabled; labels %s as %s。显式 subscription_enabled=false 时隐藏且挂载不取订阅，日期按日历显示。L 公开设置 DTO 的该开关待设置 owner，缺省沿用 opt-out。 | 移植补齐 |
| `frontend/src/components/common/__tests__/disabledSelectors.spec.ts` | `common/widgets/forms/__tests__/disabledSelectors.spec.ts` | W/L Vitest 自动发现，W 用例 closes an open Select and can reopen when enabled again; closes an open proxy picker when the account form becomes disabled，L 用例 closes an open Select and can reopen when enabled again; closes an open proxy picker when the account form becomes disabled | 仅 import 路径变化 |
| `frontend/src/components/common/index.ts` | `common/widgets/index.ts` | W 调用 components/common/README.md:253 → L 调用 common/widgets/README.md:253。W 十个组件和 Column 类型在 L common/widgets/index.ts 重导出。 | 本地适配 |
| `frontend/src/components/common/types.ts` | `common/types/uiTypes.ts` | blob `fd19573dcb95`。引用方 W/L `AnnouncementReadStatusDialog.vue` | 逐字一致 |
| `frontend/src/components/icons/Icon.vue` | `common/widgets/icons/Icon.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/icons/index.ts` | `common/widgets/icons/index.ts` | blob `ea5ccfd44538`。Icon.vue 同级导出，账号操作菜单从此入口导入。 | 逐字一致 |
| `frontend/src/components/keys/BulkEditKeysModal.vue` | `features/keys/presentation/widgets/BulkEditKeysDialog.vue` | 选中字段才纳入变更，支持显式清空，提交后携带每个 id 的成功或失败信息。L 经 domain/apiKeyBulkChanges 表达变更。 | 本地适配 |
| `frontend/src/components/keys/EndpointPopover.vue` | `features/keys/presentation/widgets/EndpointPopover.vue` | 相同的端点提示与复制确认，L 接入 common widget 与 clipboard composable。 | 本地适配 |
| `frontend/src/components/keys/UseKeyModal.vue` | `features/keys/presentation/widgets/UseKeyDialog.vue` | 补 Claude-only、Codex 默认 API key/旧认证、独立根路径及带 /v1 的 Responses 路径、OpenAI 远程和文件目录、路由平台配置。L 使用 env_key，保留本地 provider id。W Composite 等非 OpenAI 目录仍缺后端 manifest 支持。 | 部分完成 |
| `frontend/src/components/keys/__tests__/BulkEditKeysModal.spec.ts` | `features/keys/__tests__/BulkEditKeysDialog.spec.ts` | 覆盖单字段勾选、0 值、清除 IP 与有效期、分组必选和日期 ISO 转换。 | 本地适配 |
| `frontend/src/components/keys/__tests__/EndpointPopover.spec.ts` | `features/keys/__tests__/EndpointPopover.spec.ts` | 覆盖说明放置在 URL 上方以及点击后的复制反馈。 | 本地适配 |
| `frontend/src/components/keys/__tests__/UseKeyModal.spec.ts` | `features/keys/__tests__/UseKeyCatalogDialog.spec.ts` | 与 UseKeyDialog.spec.ts 联合覆盖 HTTP/WS、两个 OS、上下限 1 MiB、下载内容、切换账号、Claude-only 与原生 Claude 5.5。Composite 目录的 W 成功路径缺本地接口支持。 | 部分完成 |
| `frontend/src/components/layout/AppHeader.vue` | `common/widgets/layout/AppHeader.vue` | W 99a3305658 → L 0ab0a823e6。AppLayout 挂载顶栏。补窄屏模型广场图标的可访问名称、订阅关闭时不挂载徽章、购买页标题与说明。保留钱包同步失败提示和可收缩标题。 | 本地适配 |
| `frontend/src/components/layout/AppLayout.vue` | `common/widgets/layout/AppLayout.vue` | W 4c5b0c5de0 → L f1cd2fd185。W views/user 页面及 L features/keys/presentation/pages/KeysPage.vue 组合侧栏、顶栏和默认插槽。L 管理引导增加合规状态就绪条件。 | 本地适配 |
| `frontend/src/components/layout/AppSidebar.vue` | `common/widgets/layout/AppSidebar.vue` | W 72e0f06b1a → L df31fda64a。AppLayout 挂载，用户条目与简易管理员菜单按开关显示 MCP 图标。订阅菜单及购买标题随设置变化，保留 staff 权限过滤，渠道监控保留 L 的既有入口，F2 冻结。 | 本地适配 |
| `frontend/src/components/layout/AuthLayout.vue` | `common/widgets/layout/AuthLayout.vue` | W 引用 components/layout/index.ts:9 → L 引用 features/auth/presentation/pages/LoginPage.vue:279, features/auth/presentation/pages/OAuth2AuthorizePage.vue:68。登录注册通用壳层及 footer slot；L common/widgets/layout 归属。 | 本地适配 |
| `frontend/src/components/layout/EXAMPLES.md` | `common/widgets/layout/EXAMPLES.md` | W 6a4bbd227e → L 6086a7e76c。W/L 是布局的示例文档，Dashboard、认证页等示例改用 common/widgets/layout 的路径。 | 本地适配 |
| `frontend/src/components/layout/INTEGRATION.md` | `common/widgets/layout/INTEGRATION.md` | W c2041aa7d2 → L 4090abc0c9。L 指明 core/routes 的 guard 与 feature 页归属，保留表格插槽示例。修正其既有具名 TablePageLayout 导入所依赖的 index 导出。 | 本地适配 |
| `frontend/src/components/layout/README.md` | `common/widgets/layout/README.md` | W e2cbdd172c → L e02af9d37b。W 组件说明对应 L common/widgets/layout/README.md 的壳层和导入示例，补 App 轮询、订阅徽章及计费标题实际归属。 | 本地适配 |
| `frontend/src/components/layout/TablePageLayout.vue` | `common/widgets/layout/TablePageLayout.vue` | W 3620697add → L 57740b8f51。W AvailableChannelsView、L KeysPage 组合表格壳。移动断点 1024px，L 在 setup 读取 matchMedia，change/resize 有对应卸载清理。 | 本地适配 |
| `frontend/src/components/layout/__tests__/AppSidebar.spec.ts` | `common/widgets/layout/__tests__/AppSidebar.spec.ts` | W 636fc9d724 → L 71ed918d05。校验 SVG、滚动恢复、组展开及简单模式。补 MCP 图标、普通条目开关和简易管理员入口断言，保留员工权限覆盖。 | 本地适配 |
| `frontend/src/components/layout/__tests__/TablePageLayout.spec.ts` | `common/widgets/layout/__tests__/TablePageLayout.spec.ts` | W 3631d09313 → L f0823b6c6a。断言表格横向滚动不被 mobile-mode 覆盖，L 加首帧 matchMedia 和 change 监听回归。 | 本地适配 |
| `frontend/src/components/layout/__tests__/docUrlSanitization.spec.ts` | `common/widgets/layout/__tests__/docUrlSanitization.spec.ts` | W 3b0c6062b2 → L 17c81dfeb2。W 三个来源 AppHeader、HomeView、KeyUsageView 映到 L AppHeader、HomePage、KeyUsagePage，断言 docUrl 调用 sanitizeUrl。 | 本地适配 |
| `frontend/src/components/layout/__tests__/siteLogoSanitization.spec.ts` | `common/widgets/layout/__tests__/siteLogoSanitization.spec.ts` | W d6b35f37bc → L 20de4ea6f2。检查 AppSidebar、HomePage、KeyUsagePage 对 logo 的 sanitizeUrl 及 allowRelative、allowDataUrl 参数。 | 本地适配 |
| `frontend/src/components/layout/index.ts` | `common/widgets/layout/index.ts` | blob `65b36c80f722`。两侧 layout/README 指向聚合入口，四个布局组件均存在。 | 逐字一致 |
| `frontend/src/components/modelPlaza/ModelPlazaContent.vue` | `features/model-plaza/presentation/widgets/ModelPlazaContent.vue` | 保留平台、分组、倍率和模型名筛选，采用本地标题与布局。 | 本地适配 |
| `frontend/src/components/modelPlaza/PlazaFilterBar.vue` | `features/model-plaza/presentation/widgets/PlazaFilterBar.vue` | 平台、分组、倍率、搜索及重置交互保留，依赖导入指向本地 owner。 | 本地适配 |
| `frontend/src/components/modelPlaza/PlazaGroupSection.vue` | `features/model-plaza/presentation/widgets/PlazaGroupSection.vue` | 分组及用户倍率、图像与视频独立倍率、计费高峰参数传入价格表。 | 本地适配 |
| `frontend/src/components/modelPlaza/PlazaModelPricingTable.vue` | `features/model-plaza/presentation/widgets/PlazaModelPricingTable.vue` | 行级复制精确模型 ID。价格列可随缓存价格扩展。阶梯绝对价优先，可选倍率基于模型基础价计算，保留 1h 和 12h 缓存价。 | 移植补齐 |
| `frontend/src/components/modelPlaza/PlazaNavBar.vue` | `features/model-plaza/presentation/widgets/PlazaNavBar.vue` | 独立模式的站点导航、语言和认证入口使用本地组件与 store。 | 本地适配 |
| `frontend/src/components/modelPlaza/__tests__/PlazaGroupSection.spec.ts` | `features/model-plaza/__tests__/PlazaGroupSection.spec.ts` | 覆盖分组定价与高峰参数，并断言独立视频倍率可以为零。 | 本地适配 |
| `frontend/src/components/modelPlaza/__tests__/PlazaModelPricingTable.spec.ts` | `features/model-plaza/__tests__/PlazaModelPricingTable.spec.ts` | 覆盖复制、倍率阶梯、官方与实付缓存价格、视频分辨率价阶、工作日、分时和高峰叠加提示。 | 移植补齐 |
| `frontend/src/components/payment/AmountInput.vue` | `features/billing/presentation/widgets/AmountInput.vue` | 金额、赠送和格式化的 import 转移，输入模式校验只有缩进变化。 | 本地适配 |
| `frontend/src/components/payment/OrderStatusBadge.vue` | `features/billing/presentation/widgets/OrderStatusBadge.vue` | eb3434226 显示服务端未知状态原值，已知状态保留双语翻译。 | 移植补齐 |
| `frontend/src/components/payment/OrderTable.vue` | `features/billing/presentation/widgets/OrderTable.vue` | blob `4ae61e990eed` → `28e77273c26d`。订单表列、空态、状态徽标和币种绑定逐行核对。 | 仅 import 路径变化 |
| `frontend/src/components/payment/PaymentMethodSelector.vue` | `features/billing/presentation/widgets/PaymentMethodSelector.vue` | blob `25e99f06be5e` → `473d4f218acc`。支付顺序、内建支付宝及微信判断解析至 providerConfigSignals。 | 仅 import 路径变化 |
| `frontend/src/components/payment/PaymentProviderDialog.vue` | `features/billing/presentation/widgets/PaymentProviderDialog.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/payment/PaymentProviderList.vue` | `features/billing/presentation/widgets/PaymentProviderList.vue` | blob `49ebc726ed33` → `7e146208b30d`。渠道类型、编辑和开关事件接至拆分后的 providerConfigSignals。 | 仅 import 路径变化 |
| `frontend/src/components/payment/PaymentQRDialog.vue` | `features/billing/presentation/widgets/PaymentQRDialog.vue` | blob `621d8f010d16` → `a06469ef095c`。核实轮询 paymentStore、关闭清理、支付弹窗和 currencySymbol。 | 仅 import 路径变化 |
| `frontend/src/components/payment/PaymentStatusPanel.vue` | `features/billing/presentation/widgets/PaymentStatusPanel.vue` | eb3434226 将桌面支付宝纳入待支付主动核实，原有重试间隔和次数不变。 | 移植补齐 |
| `frontend/src/components/payment/ProviderCard.vue` | `features/billing/presentation/widgets/ProviderCard.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/payment/StripePaymentInline.vue` | `features/billing/presentation/widgets/StripePaymentInline.vue` | blob `48b0748e7497` → `f5bff414316e`。核实 Stripe 初始化及确认、请求和错误消息入口。 | 仅 import 路径变化 |
| `frontend/src/components/payment/SubscriptionPlanCard.vue` | `features/subscriptions/presentation/widgets/SubscriptionPlanCard.vue` | 周期和币种显示复用 paymentDisplay，卡片覆盖单复数周期及费率路径。 | 本地适配 |
| `frontend/src/components/payment/ToggleSwitch.vue` | `features/billing/presentation/widgets/ToggleSwitch.vue` | blob `c74a86cd4391`。引用方 W/L `PaymentProviderDialog.vue` | 逐字一致 |
| `frontend/src/components/payment/__tests__/AmountInput.spec.ts` | `features/billing/__tests__/AmountInput.spec.ts` | blob `44e6144fd1bb` → `ee553076e378`。Vitest 收录，测试真实金额输入组件。 | 仅 import 路径变化 |
| `frontend/src/components/payment/__tests__/PaymentMethodSelector.spec.ts` | `features/billing/__tests__/PaymentMethodSelector.spec.ts` | eb3434226 补齐十二项自定义支付名称换行、标题和截断验证。 | 移植补齐 |
| `frontend/src/components/payment/__tests__/PaymentProviderDialog.spec.ts` | `features/billing/__tests__/PaymentProviderDialog.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/payment/__tests__/PaymentQRDialog.spec.ts` | `features/billing/__tests__/PaymentQRDialog.spec.ts` | blob `26269cbc39c1` → `6e6fb38fb352`。Vitest 收录，mock 指向实际组件所用的 paymentStore 及 datasource。 | 仅 import 路径变化 |
| `frontend/src/components/payment/__tests__/PaymentStatusPanel.spec.ts` | `features/billing/__tests__/PaymentStatusPanel.spec.ts` | eb3434226 补齐 desktop Alipay 主动核实验收，8 例通过。 | 移植补齐 |
| `frontend/src/components/payment/__tests__/SubscriptionPlanCard.spec.ts` | `features/subscriptions/__tests__/SubscriptionPlanCard.spec.ts` | 周期和币种显示复用 paymentDisplay，卡片覆盖单复数周期及费率路径。 | 本地适配 |
| `frontend/src/components/payment/__tests__/alipayDeepLink.spec.ts` | `features/billing/__tests__/alipayDeepLink.spec.ts` | blob `bbc52e200e11` → `76b270e2a363`。依赖 `components/payment/alipayDeepLink.ts`。两侧 Vitest 的 `src/**/*.{test,spec}.{js,ts,jsx,tsx}` 收录 | 仅 import 路径变化 |
| `frontend/src/components/payment/__tests__/currency.spec.ts` | `features/billing/__tests__/currency.spec.ts` | blob `da571f864ee9` → `b0265cab33c5`。currencyFormatter 重导出 paymentDisplay 的币种符号和格式化函数。 | 仅 import 路径变化 |
| `frontend/src/components/payment/__tests__/paymentCountdown.spec.ts` | `features/billing/__tests__/paymentCountdown.spec.ts` | 二维码对话框、面板与独立页面均覆盖后台挂起后的校时、超时停止轮询和正常倒计时。9 个用例通过。 | 移植补齐 |
| `frontend/src/components/payment/__tests__/paymentFlow.spec.ts` | `features/billing/__tests__/paymentFlow.spec.ts` | W 场景全部保留，另覆 async 支付按设备和返回数据选择二维码或跳转。 | 本地适配 |
| `frontend/src/components/payment/__tests__/providerConfig.spec.ts` | `features/billing/__tests__/providerConfig.spec.ts` | W 用例保留，另测 EasyPay async 模式。 | 本地适配 |
| `frontend/src/components/payment/__tests__/validity.spec.ts` | `features/billing/__tests__/validity.spec.ts` | blob `e301719fb3df` → `6eb0625331ed`。Vitest 收录并测试 presentation/utils/validity 的套餐有效期。 | 仅 import 路径变化 |
| `frontend/src/components/payment/alipayDeepLink.ts` | `features/billing/presentation/utils/alipayDeepLink.ts` | blob `194e169a2c90`。引用方 W/L `PaymentStatusPanel.vue` | 逐字一致 |
| `frontend/src/components/payment/currency.ts` | `features/billing/paymentDisplay.ts` | 符号表、三字母代码校验、小数位与 Intl 格式化回退一致。 | 本地适配 |
| `frontend/src/components/payment/orderUtils.ts` | `features/billing/paymentDisplay.ts` | 订单徽标映射、四种可退款状态和空日期回退一致。 | 本地适配 |
| `frontend/src/components/payment/paymentFlow.ts` | `features/billing/presentation/paymentFlowResolver.ts` | 可见方式别名拆到 paymentMethods.ts，其他启动与恢复决策代码相同。 | 本地适配 |
| `frontend/src/components/payment/providerConfig.ts` | `features/billing/presentation/providerConfigSignals.ts` | 保留 W 的配置及支付方式。L 后端支持 EasyPay async，配置和卡片均显示该模式。 | 本地适配 |
| `frontend/src/components/payment/validity.ts` | `features/billing/paymentDisplay.ts` | 套餐卡与账单共用有效期显示，兼容单复数月、周和默认天数。 | 本地适配 |
| `frontend/src/components/user/MonitorDetailDialog.vue` | `features/channel-monitor-user/presentation/widgets/MonitorDetailDialog.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/user/PlatformCostCell.vue` | `features/subscriptions/presentation/widgets/PlatformCostCell.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/user/PlatformUsageBreakdown.vue` | `features/subscriptions/presentation/widgets/PlatformUsageBreakdown.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/user/UserAttributeForm.vue` | `features/admin-users/presentation/widgets/UserAttributeForm.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/user/UserAttributesConfigModal.vue` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/components/user/UserConcurrencyCell.vue` | `features/admin-users/presentation/widgets/UserConcurrencyCell.vue` | blob `2edffa3911f7`。引用方 W/L `UsersView.vue` → `UsersPage.vue` | 逐字一致 |
| `frontend/src/components/user/UserErrorDetailModal.vue` | `features/usage/presentation/widgets/UserErrorDetailDialog.vue` | 由错误行打开，按错误 id 读取本人 /usage/errors/:id。切换和关闭后丢弃旧请求的成功与错误，L 关闭时还结束 loading。 | 本地适配 |
| `frontend/src/components/user/UserErrorRequestsTable.vue` | `features/usage/presentation/widgets/UserErrorRequestsTable.vue` | 错误页签受 allow_user_view_error_requests 限制，列表按本人 /usage/errors 取数，点击行向详情组件传入 id；类别使用 L 的共享标签映射。 | 本地适配 |
| `frontend/src/components/user/UserPlatformQuotaCell.vue` | `features/subscriptions/presentation/widgets/UserPlatformQuotaCell.vue` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/user/__tests__/MonitorCard.quota.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/components/user/__tests__/MonitorDetailDialog.spec.ts` | `features/channel-monitor-user/__tests__/MonitorDetailDialog.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/user/__tests__/UserAttributeForm.race.spec.ts` | `features/admin-users/__tests__/UserAttributeForm.race.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/user/__tests__/UserAttributeForm.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/components/user/__tests__/UserAttributesConfigModal.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/components/user/__tests__/UserErrorDetailModal.spec.ts` | `features/usage/__tests__/UserErrorDetailDialog.spec.ts` | 补四例异步竞态，包含旧成功晚回、loading、新旧错误与相同 id 重开。 | 本地适配 |
| `frontend/src/components/user/__tests__/UserPlatformQuotaCell.spec.ts` | `features/subscriptions/__tests__/UserPlatformQuotaCell.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/components/user/dashboard/UserDashboardCharts.vue` | `features/dashboard-user/presentation/widgets/UserDashboardCharts.vue` | 保留趋势与模型分布、日期和粒度交互，L 的模型明细表独立滚动。 | 本地适配 |
| `frontend/src/components/user/dashboard/UserDashboardQuickActions.vue` | `features/dashboard-user/presentation/widgets/UserDashboardQuickActions.vue` | 快捷入口与导航动作保留，引用本地图标与 i18n。 | 本地适配 |
| `frontend/src/components/user/dashboard/UserDashboardRecentUsage.vue` | `features/dashboard-user/presentation/widgets/UserDashboardRecentUsage.vue` | 保留加载、空态和近期请求展示，格式化和通用控件采用本地路径。 | 本地适配 |
| `frontend/src/components/user/dashboard/UserDashboardStats.vue` | `features/dashboard-user/presentation/widgets/UserDashboardStats.vue` | 显示有用量或有效限额的平台，零上限计为已配置。平台数排除其他补差卡。保留可用、冻结和待结算余额与 L 的平台顺序。 | 移植补齐 |
| `frontend/src/components/user/dashboard/__tests__/UserDashboardStats.spec.ts` | `features/dashboard-user/__tests__/UserDashboardStats.spec.ts` | 覆盖空限额、仅配额、零限额、去重、其他补差和简易模式。L 已将 Kimi 纳入固定顺序，未知平台样本使用 vendor-x。 | 移植补齐 |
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
| `frontend/src/features/prompt-audit/PromptAuditView.vue` | `features/prompt-audit/presentation/pages/PromptAuditPage.vue` | W 328db26f4 第172行，L 第172行 configToDraft。管理路由 /admin/prompt-audit 分别加载配置、运行态、分组和事件。草稿指纹、阻断确认、单条/批量/筛选删除接本地 datasource，由 PromptAuditPage.spec 走页面交互。 | 本地适配 |
| `frontend/src/features/prompt-audit/__tests__/PromptAuditView.spec.ts` | `features/prompt-audit/__tests__/PromptAuditPage.spec.ts` | W 328db26f4 第76行，L 第76行 starts config。八例覆盖并发加载、页面标签、阻断确认、保存清理明文、过期结果、范围变化后失效以及单条/批量/筛选删除。 | 本地适配 |
| `frontend/src/features/prompt-audit/__tests__/api.spec.ts` | `features/prompt-audit/__tests__/promptAuditDatasource.spec.ts` | W 328db26f4 第12行，L 第12行 independent admin route。三例验证独立管理命名空间、临时探测凭据只进入请求及服务端预览令牌用于确认删除。 | 本地适配 |
| `frontend/src/features/prompt-audit/__tests__/components.spec.ts` | `features/prompt-audit/__tests__/components.spec.ts` | W 328db26f4 第29行，L 第38行 edits a saved endpoint。十例组件交互覆盖端点凭据保留/清除/替换、分组和扫描器、事件详情、范围预览/确认及旧记录回退。 | 本地适配 |
| `frontend/src/features/prompt-audit/__tests__/integrationSurface.spec.ts` | `features/prompt-audit/__tests__/integrationSurface.spec.ts` | W 328db26f4 第12行，L 第12行 registers an admin。三例检查实际 core/routes 和 AppSidebar，路由要求登录、管理员及 risk-control，安全导航按子项载入，双语结构及控件名对齐。 | 本地适配 |
| `frontend/src/features/prompt-audit/__tests__/viewModel.spec.ts` | `features/prompt-audit/__tests__/viewModel.spec.ts` | W 328db26f4 第42行，L 第42行 models all nine。六例覆盖空集合归一化、九个扫描器、凭据三态、最新一轮阻断、草稿指纹及范围删除的 ISO 时间。 | 本地适配 |
| `frontend/src/features/prompt-audit/api.ts` | `features/prompt-audit/data/datasources/promptAuditDatasource.ts` | W 328db26f4 第17行，L 第17行 basePath。PromptAuditPage 使用 /admin/prompt-audit 的配置、探测、运行态、事件和删除接口，分组使用 /admin/groups/all。确认删除携带服务端预览令牌。 | 本地适配 |
| `frontend/src/features/prompt-audit/components/EndpointPool.vue` | `features/prompt-audit/presentation/widgets/EndpointPool.vue` | W 328db26f4 第146行，L 第146行 createDefaultEndpoint。PromptAuditPage 挂载端点池，组件处理新增/修改、保存凭据保留或显式清除、单次探测，components.spec 覆盖解密失败和替换流程。 | 仅 import 路径变化 |
| `frontend/src/features/prompt-audit/components/EventDetailDialog.vue` | `features/prompt-audit/presentation/widgets/EventDetailDialog.vue` | W 328db26f4 第82行，L 第82行 PromptAuditEvent。EventWorkspace 选事件后由页面加载并传入详情。完整提示词、旧记录脱敏回退与结构化 guard 返回见 components.spec，未知枚举显示本地化未知值。 | 本地适配 |
| `frontend/src/features/prompt-audit/components/EventWorkspace.vue` | `features/prompt-audit/presentation/widgets/EventWorkspace.vue` | W 328db26f4 第111行，L 第111行 emptyEventFilters。PromptAuditPage 传列表和分页，组件发筛选、选择、查看和删除事件。判定、风险与类别使用显式词表，未知结果使用中性色与本地化标签。 | 本地适配 |
| `frontend/src/features/prompt-audit/components/FilterDeleteDialog.vue` | `features/prompt-audit/presentation/widgets/FilterDeleteDialog.vue` | W 328db26f4 第123行，L 第123行 PromptDeletePreview。页面接收范围、预览及确认事件，保留预设和自定义时间校验、零匹配结果。components.spec 与页面删除流程共同覆盖。 | 仅 import 路径变化 |
| `frontend/src/features/prompt-audit/components/PolicyPanel.vue` | `features/prompt-audit/presentation/widgets/PolicyPanel.vue` | W 328db26f4 第48行，L 第48行 SCANNER_CATALOG。配置页使用 PolicyPanel 修改草稿。筛选分组、失效分组、九个扫描器及 worker 上下界在组件测试中覆盖。 | 仅 import 路径变化 |
| `frontend/src/features/prompt-audit/components/RuntimeOverview.vue` | `features/prompt-audit/presentation/widgets/RuntimeOverview.vue` | W 328db26f4 第77行，L 第77行 PromptAuditRuntime。配置页显示进程、模式、版本、队列和依赖状态。使用本地化依赖文案，RuntimeOverview.spec 验证未知状态不暴露后端原值。 | 本地适配 |
| `frontend/src/features/prompt-audit/types.ts` | `features/prompt-audit/domain/models/promptAuditTypes.ts` | W 328db26f4 第26行，L 第26行 blocking_latest_turn_only。PromptAuditPage 与 datasource 共享独立的配置、草稿、端点、事件和删除类型。两个阻断字段在 W/L 的类型一致，仅缩进变化。修正清单中的同名候选路径。 | 本地适配 |
| `frontend/src/features/prompt-audit/viewModel.ts` | `features/prompt-audit/domain/promptAuditViewModel.ts` | W 328db26f4 第60行，L 第60行 buildUpdateRequest。页面使用 configToDraft/buildUpdateRequest/draftFingerprint，删除组件使用时间范围归一化，九个扫描器和明文凭据处理与 W 一致。差异为 import 与缩进。 | 本地适配 |
| `frontend/src/i18n/__tests__/ipGeoLocales.spec.ts` | `core/i18n/__tests__/ipGeoLocales.spec.ts` | blob `65091444c3bb`。两侧 Vitest 的 `src/**/*.{test,spec}.{js,ts,jsx,tsx}` 收录 | 逐字一致 |
| `frontend/src/i18n/__tests__/localeKeyCompleteness.spec.ts` | `core/i18n/__tests__/routeLocaleCoverage.spec.ts` | W c6a08b8b8d → L cda8b4af83。L 等价入口 routeLocaleCoverage 检查全源静态键、双语叶子一致及路由依赖分包。补非空叶检查，英文数量单位 accountsUnit 允许空，ImageUpload 自有双语消息限定在组件内。 | 本地适配 |
| `frontend/src/i18n/__tests__/localesMessageCompile.spec.ts` | `core/i18n/__tests__/localesMessageCompile.spec.ts` | blob `c507a447b948`。两侧 Vitest 的 `src/**/*.{test,spec}.{js,ts,jsx,tsx}` 收录 | 逐字一致 |
| `frontend/src/i18n/__tests__/localesNoKeyCollision.spec.ts` | `core/i18n/__tests__/localesNoKeyCollision.spec.ts` | W 6e89d10de9 → L dcb47a0665。对声明参加测试的根模块与 admin 模块逐项检查顶层名覆盖和 admin 保留名。L 增 accountInspection，部分扩展模块未列入此测试。 | 本地适配 |
| `frontend/src/i18n/__tests__/openaiFastPolicyLocales.spec.ts` | `core/i18n/__tests__/openaiFastPolicyLocales.spec.ts` | W cea1adfd1b → L 7f87d64c44。双语断言用户作用域、目标模型与其他模型的处理文案。W 的 tierUltrafast、tierMissing、summaryTargetModels、summaryOtherModels 在 L 具体设置词典缺失，属词典/feature 范围。 | 部分完成 |
| `frontend/src/i18n/__tests__/opsLocaleKeys.spec.ts` | `core/i18n/__tests__/opsLocaleKeys.spec.ts` | W 4f5cdd4e38 → L cbde2acd11。从 en/zh 聚合入口验证 ops 时间范围、errorDetail 状态、根因及四类 payload 标题，另保留 groups 搜索定价覆盖。 | 本地适配 |
| `frontend/src/i18n/__tests__/riskControlLocales.spec.ts` | `core/i18n/__tests__/riskControlLocales.spec.ts` | blob `eab94fe6fcc8`。两侧 Vitest 的 `src/**/*.{test,spec}.{js,ts,jsx,tsx}` 收录 | 逐字一致 |
| `frontend/src/i18n/__tests__/usageServiceTierLocales.spec.ts` | `core/i18n/__tests__/usageServiceTierLocales.spec.ts` | W e0dcc6db51 → L e0dcc6db51。经双语聚合入口校验 usage.serviceTier、Fast、Flex、Standard，补已注册的 serviceTierUltrafast 断言。 | 逐字一致 |
| `frontend/src/i18n/__tests__/wsModeLocaleDesc.spec.ts` | `core/i18n/__tests__/wsModeLocaleDesc.spec.ts` | W 63ae32c42e → L fc0686a906。读取双语 admin/accounts 模块，断言 mode_router_v2_enabled 和 http_bridge 说明，L 另覆盖 Codex 预热标签。 | 本地适配 |
| `frontend/src/i18n/index.ts` | `core/i18n/index.ts` | W 79bf77e8ba → L a02b3895fd。main.ts 调 initI18n，再由 router 按 path 加载 scope，setLocale 切语种后重新解析带计费模式的标题。L base 加载布局消息，保留按需 user/admin 等分包及 safeLocalStorage。 | 本地适配 |
| `frontend/src/i18n/locales/en/admin/accounts.ts` | `core/i18n/locales/en/admin/accounts.ts<br>core/i18n/locales/zh/admin/accounts.ts` | 多候选，需按 feature/调用方消歧 | 未核对 |
| `frontend/src/i18n/locales/en/admin/audit.ts` | `core/i18n/locales/en/admin/audit.ts` | blob `10c48ebb8fab`。两侧对应语种的 admin/index 展开 audit。 | 逐字一致 |
| `frontend/src/i18n/locales/en/admin/channels.ts` | `core/i18n/locales/en/admin/channels.ts<br>core/i18n/locales/zh/admin/channels.ts` | 多候选，需按 feature/调用方消歧 | 未核对 |
| `frontend/src/i18n/locales/en/admin/index.ts` | `core/i18n/locales/en/admin/index.ts` | W b86114e058 → L 19ea92bc96。en 聚合与运行时 admin scope 同用此入口。adminAccessKeys、plugins 作为 admin 子域，保留 cluster、ingressRisk、egress、routingSchemes 等 L 扩展。 | 本地适配 |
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
| `frontend/src/i18n/locales/en/index.ts` | `core/i18n/locales/en/index.ts` | W f53c638492 → L d007b2a8dc。作为完整 en 词典的测试入口，MCP 模块自带 mcp 外层，adminAccessKeys 由 admin 注册。与运行时 base 同源注册 layoutBilling，排除冻结的 channelMonitorV2。 | 本地适配 |
| `frontend/src/i18n/locales/en/landing.ts` | `core/i18n/locales/en/landing.ts<br>core/i18n/locales/zh/landing.ts` | 多候选，需按 feature/调用方消歧 | 未核对 |
| `frontend/src/i18n/locales/en/mcp.ts` | `core/i18n/locales/en/mcp.ts<br>core/i18n/locales/zh/mcp.ts` | 多候选，需按 feature/调用方消歧 | 未核对 |
| `frontend/src/i18n/locales/en/misc.ts` | `core/i18n/locales/en/misc.ts<br>core/i18n/locales/zh/misc.ts` | 多候选，需按 feature/调用方消歧 | 未核对 |
| `frontend/src/i18n/locales/zh/admin/accounts.ts` | `core/i18n/locales/en/admin/accounts.ts<br>core/i18n/locales/zh/admin/accounts.ts` | 多候选，需按 feature/调用方消歧 | 未核对 |
| `frontend/src/i18n/locales/zh/admin/audit.ts` | `core/i18n/locales/zh/admin/audit.ts` | blob `644e2e2592bb`。两侧对应语种的 admin/index 展开 audit。 | 逐字一致 |
| `frontend/src/i18n/locales/zh/admin/channels.ts` | `core/i18n/locales/en/admin/channels.ts<br>core/i18n/locales/zh/admin/channels.ts` | 多候选，需按 feature/调用方消歧 | 未核对 |
| `frontend/src/i18n/locales/zh/admin/index.ts` | `core/i18n/locales/zh/admin/index.ts` | W b86114e058 → L e6beef258e。zh 聚合与运行时 admin scope 同用此入口。adminAccessKeys 和 plugins 保持 L 命名空间，routeLocaleCoverage 对照 en 检查键集。 | 本地适配 |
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
| `frontend/src/i18n/locales/zh/index.ts` | `core/i18n/locales/zh/index.ts` | W f53c638492 → L b23cbeca49。作为完整 zh 词典的测试入口，MCP 和 adminAccessKeys 对齐中文运行时层级，layoutBilling 与 base 同源，排除冻结的 channelMonitorV2。 | 本地适配 |
| `frontend/src/i18n/locales/zh/landing.ts` | `core/i18n/locales/en/landing.ts<br>core/i18n/locales/zh/landing.ts` | 多候选，需按 feature/调用方消歧 | 未核对 |
| `frontend/src/i18n/locales/zh/mcp.ts` | `core/i18n/locales/en/mcp.ts<br>core/i18n/locales/zh/mcp.ts` | 多候选，需按 feature/调用方消歧 | 未核对 |
| `frontend/src/i18n/locales/zh/misc.ts` | `core/i18n/locales/en/misc.ts<br>core/i18n/locales/zh/misc.ts` | 多候选，需按 feature/调用方消歧 | 未核对 |
| `frontend/src/main.ts` | `main.ts` | W 8d29b4c662 → L 52e8320340。两侧 index.html 引用 src/main.ts，先初始化主题、Pinia 和注入设置，等待 i18n 与路由就绪后 mount。L 加载 core/themes 并先安装安全存储保护。 | 本地适配 |
| `frontend/src/router/README.md` | `core/routes/README.md` | W 4ffacb8f4f → L 8ed6a57feb。L 以 core/routes/index.ts 作为记录来源，说明 setup/权限/标题与 chunk 恢复。补订阅、购买和 MCP 守卫的实际契约。 | 本地适配 |
| `frontend/src/router/__tests__/feature-access.spec.ts` | `core/routes/__tests__/feature-access.spec.ts` | W 7a1670c9f4 → L 596fa6eed6。捕获实际 beforeEach，校验公开设置未加载、明确关闭和失败。补订阅 opt-out、管理员落点，保留 cookie 恢复等待与 L 自有功能开关。 | 本地适配 |
| `frontend/src/router/__tests__/guards.spec.ts` | `core/routes/__tests__/guards.spec.ts` | W 06bc6423f9 → L 61728687a0。W/L 均模拟 guard 决策，核后台模式白名单、setup 重定向及 simple mode。L 另外覆盖 /oauth/authorize，真实 guard 由 feature-access 等测试执行。 | 本地适配 |
| `frontend/src/router/__tests__/mcp-route.spec.ts` | `core/routes/__tests__/mcp-route.spec.ts` | W 1277b05811 → L ecdf59d972。真实 router.push 未登录的 /oauth/mcp/authorize，检查 /login 的 redirect 完整保留 PKCE、state、回调 URL。L 路由额外使用 requiresMCP。 | 本地适配 |
| `frontend/src/router/__tests__/title.spec.ts` | `core/routes/__tests__/title.spec.ts` | W 3afda981ea → L 40c73be073。覆盖无标题回退、自定义菜单名，以及已加载双语消息下三种计费模式的文档标题与顶栏描述。 | 本地适配 |
| `frontend/src/router/__tests__/wechat-route.spec.ts` | `core/routes/__tests__/wechat-route.spec.ts` | W f85a732df9 → L 7d5d36b607。从真实 router.getRoutes 读取普通微信回调和支付微信回调的路径、requiresAuth=false 及标题。 | 本地适配 |
| `frontend/src/router/index.ts` | `core/routes/index.ts` | W d163d9cba2 → L 9fd48fc78c。main.ts 安装，保护 /subscriptions 直达，显式关闭按角色返回首页。MCP 两条路由保留 opt-in，连接页补说明。保留 L 员工权限、公开广场、cookie 恢复及其他本地扩展。后端订阅开关缺口见 App.vue 行。 | 部分完成 |
| `frontend/src/router/meta.d.ts` | `core/routes/meta.d.ts` | W e667d74571 → L c2063e1499。RouteMeta 类型供 index.ts 的路由记录与 guard 共同读取，补 requiresSubscription，保留 L requiresMCP 等扩展。 | 本地适配 |
| `frontend/src/router/setupRedirect.ts` | `core/routes/setupRedirect.ts` | blob `0169928db4fe`。引用方 W/L `guards.spec.ts` | 逐字一致 |
| `frontend/src/router/title.ts` | `core/routes/title.ts` | W d20d76e1ed → L 43a6b9b5fd。App.vue、router guard、i18n.setLocale 调 resolveRouteDocumentTitle。购买页按三种模式解析元信息，侧栏、顶栏及浏览器标题共用，同步保留自定义菜单优先级。 | 本地适配 |
| `frontend/src/stores/README.md` | `common/README.md<br>common/widgets/README.md<br>common/widgets/layout/README.md<br>core/routes/README.md` | 多候选，需按 feature/调用方消歧 | 未核对 |
| `frontend/src/stores/__tests__/adminCompliance.reset.spec.ts` | `features/admin-settings/presentation/stores/__tests__/adminCompliance.reset.spec.ts` | 异路径候选，需语义核对 | 未核对 |
| `frontend/src/stores/__tests__/adminSettings.retry.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/stores/__tests__/announcements.fetch.spec.ts` | `features/announcements/__tests__/announcements.fetch.spec.ts` | 覆盖登出与会话切换、强制刷新乱序、陈旧失败、当前失败重试和并发节流。 | 移植补齐 |
| `frontend/src/stores/__tests__/announcements.markAll.spec.ts` | `features/announcements/__tests__/announcements.markAll.spec.ts` | 覆盖批量部分失败、仅重试失败项、等待全部请求及保留新到公告。 | 移植补齐 |
| `frontend/src/stores/__tests__/app.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/stores/__tests__/auth.spec.ts` | `features/auth/__tests__/authStore.spec.ts` | W/L Vitest 自动发现；W 用例 成功登录后设置 token 和 user → L treats verified staff as delegated access, not a full administrator。L 改测内存 token + cookie 恢复、并发去重、pending 保留与已验证角色。 | 本地适配 |
| `frontend/src/stores/__tests__/payment.config.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/stores/__tests__/subscriptions.clear.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/stores/__tests__/subscriptions.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/stores/adminCompliance.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/stores/adminSettings.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/stores/announcements.ts` | `features/announcements/presentation/stores/announcementsStore.ts` | 请求版本约束 fetch 发布，批量标记使用 allSettled，L 对批量更新额外校验会话与公告实例。 | 本地适配 |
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
| `frontend/src/utils/__tests__/accountSelection.spec.ts` | `features/admin-accounts/__tests__/accountSelection.spec.ts` | 同一份轻量筛选跨页取 ID，重复或条数不足时拒绝，也测本地 BPS、配额和计划筛选。 Vitest 收录 accountSelection.spec.ts。 | 本地适配 |
| `frontend/src/utils/__tests__/accountUsageRefresh.spec.ts` | `core/utils/__tests__/accountUsageRefresh.spec.ts` | 两种 Claude 凭据逐字段更新 5h、7d、7d OI 和窗口状态，忽略无关 extra 排序，保留 OpenAI、Grok canonical 与旧别名断言。 Vitest 收录 accountUsageRefresh.spec.ts。 | 移植补齐 |
| `frontend/src/utils/__tests__/authError.spec.ts` | `core/utils/__tests__/authError.spec.ts` | blob `adef590e0940` → `b0b31287a046`。依赖 `utils/authError.ts`。两侧 Vitest 的 `src/**/*.{test,spec}.{js,ts,jsx,tsx}` 收录 | 仅 import 路径变化 |
| `frontend/src/utils/__tests__/billingMode.spec.ts` | `core/utils/__tests__/billingMode.spec.ts` | blob `d7009b0eeaa9`。显式 video 或 token 优先，缺模式且 image_count 大于零才推断 image。 Vitest 收录 billingMode.spec.ts。 | 逐字一致 |
| `frontend/src/utils/__tests__/branding.spec.ts` | `core/services/__tests__/branding.spec.ts` | 相同 favicon DOM 和 URL 校验断言，仅替换模块入口。 Vitest 收录 branding.spec.ts。 | 仅 import 路径变化 |
| `frontend/src/utils/__tests__/ccswitchImport.antigravityUrl.spec.ts` | `core/utils/__tests__/ccswitchImport.antigravityUrl.spec.ts` | blob `91bcf5f9f844`。Claude 和 Gemini 各测四种基址，保留子路径、homepage 和客户端，平台路径只附加一次。 Vitest 收录 ccswitchImport.antigravityUrl.spec.ts。 | 逐字一致 |
| `frontend/src/utils/__tests__/ccswitchImport.spec.ts` | `core/utils/__tests__/ccswitchImport.spec.ts` | 配置端点根路径及 /v1、UTF-8 与 TOML 转义、嵌入配置和四平台单次 /v1/usage 均有断言。 Vitest 收录 ccswitchImport.spec.ts。 | 移植补齐 |
| `frontend/src/utils/__tests__/codexCatalogConfig.spec.ts` | `core/utils/__tests__/codexCatalogConfig.spec.ts` | 解析 JSON、slug 查找、none、默认值不支持时的降级与 TOML 行均独立执行。 Vitest 收录 codexCatalogConfig.spec.ts。 | 移植补齐 |
| `frontend/src/utils/__tests__/device.spec.ts` | `core/utils/__tests__/device.spec.ts` | blob `cbb4477bcfee`。两侧 Vitest 的 `src/**/*.{test,spec}.{js,ts,jsx,tsx}` 收录 | 逐字一致 |
| `frontend/src/utils/__tests__/embedded-url.spec.ts` | `core/utils/__tests__/embedded-url.spec.ts` | L 验证主动协议、无效 URL、去除旧 token 和携带能力凭证的目标 origin，保留 W 的嵌入上下文测试意图。 Vitest 收录 embedded-url.spec.ts。 | 本地适配 |
| `frontend/src/utils/__tests__/featureFlags.spec.ts` | `core/services/__tests__/featureFlags.spec.ts` | Pinia 覆盖订阅 opt-out、MCP opt-in、显式 false 和纯解析器，另测监控模式和默认间隔。 Vitest 收录 featureFlags.spec.ts。 | 移植补齐 |
| `frontend/src/utils/__tests__/floatingPanel.spec.ts` | `core/utils/__tests__/floatingPanel.spec.ts` | blob `0a5a4624fdcb` → `aa79b7274e63`。依赖 `utils/floatingPanel.ts`。两侧 Vitest 的 `src/**/*.{test,spec}.{js,ts,jsx,tsx}` 收录 | 仅 import 路径变化 |
| `frontend/src/utils/__tests__/formatBytes.spec.ts` | `core/utils/__tests__/formatBytes.spec.ts` | 断言字节和字节速率，仅管理运维格式化模块导入位置变化。 Vitest 收录 formatBytes.spec.ts。 | 仅 import 路径变化 |
| `frontend/src/utils/__tests__/formatCompactNumber.spec.ts` | `core/utils/__tests__/formatCompactNumber.spec.ts` | blob `a5a9ed9f3719`。两侧 Vitest 的 `src/**/*.{test,spec}.{js,ts,jsx,tsx}` 收录 | 逐字一致 |
| `frontend/src/utils/__tests__/formatDateLocalInput.spec.ts` | `core/utils/__tests__/formatDateLocalInput.spec.ts` | blob `76b7af851f0a`。两侧 Vitest 的 `src/**/*.{test,spec}.{js,ts,jsx,tsx}` 收录 | 逐字一致 |
| `frontend/src/utils/__tests__/formatDateTimeLocalInput.spec.ts` | `core/utils/__tests__/formatDateTimeLocalInput.spec.ts` | blob `29b5be270342`。本地分钟往返、带时区拒绝、历法溢出、秒和小数秒及浏览器时区。 Vitest 收录 formatDateTimeLocalInput.spec.ts。 | 逐字一致 |
| `frontend/src/utils/__tests__/formatDateTimeToMinute.spec.ts` | `core/utils/__tests__/formatDateTimeToMinute.spec.ts` | blob `1e881adb180b`。两侧 Vitest 的 `src/**/*.{test,spec}.{js,ts,jsx,tsx}` 收录 | 逐字一致 |
| `frontend/src/utils/__tests__/formatMultiplier.spec.ts` | `core/utils/__tests__/formatMultiplier.spec.ts` | blob `9c3b68308557`。两侧 Vitest 的 `src/**/*.{test,spec}.{js,ts,jsx,tsx}` 收录 | 逐字一致 |
| `frontend/src/utils/__tests__/formatReasoningEffort.spec.ts` | `core/utils/__tests__/formatReasoningEffort.spec.ts` | 标签大小写、请求与转发不同、缺省和 x-high 别名一致性。 Vitest 收录 formatReasoningEffort.spec.ts。 | 移植补齐 |
| `frontend/src/utils/__tests__/geminiExplicitCache.spec.ts` | `features/admin-accounts/__tests__/geminiExplicitCache.spec.ts` | blob `ef9f80158b6c` → `cae293e74348`。依赖 `utils/geminiExplicitCache.ts`。两侧 Vitest 的 `src/**/*.{test,spec}.{js,ts,jsx,tsx}` 收录 | 仅 import 路径变化 |
| `frontend/src/utils/__tests__/intervalPrices.spec.ts` | `core/utils/__tests__/intervalPrices.spec.ts` | blob `fa679dab9feb`。基价继承、缓存倍率、显式 0、独立 1h 与 12h 覆盖。 Vitest 收录 intervalPrices.spec.ts。 | 逐字一致 |
| `frontend/src/utils/__tests__/ipGeoLookup.spec.ts` | `core/utils/__tests__/ipGeoLookup.spec.ts` | blob `ab1dd29e130b`。两侧 Vitest 的 `src/**/*.{test,spec}.{js,ts,jsx,tsx}` 收录 | 逐字一致 |
| `frontend/src/utils/__tests__/latencyHealth.spec.ts` | `core/utils/__tests__/latencyHealth.spec.ts` | 首 token/总时长分级，补 TPS 分母、单小数、无效值、非文本和未知请求，保留 L live 分支。 Vitest 收录 latencyHealth.spec.ts。 | 移植补齐 |
| `frontend/src/utils/__tests__/oauthAffiliate.spec.ts` | `core/utils/__tests__/oauthAffiliate.spec.ts` | W/L Vitest 自动发现；W 用例 persists affiliate referral code across pages → L persists affiliate referral code across pages | 仅 import 路径变化 |
| `frontend/src/utils/__tests__/openaiWsMode.spec.ts` | `core/utils/__tests__/openaiWsMode.spec.ts` | 测试 off 空说明、连接池/透传/HTTP 桥各自文案，另测 L 表单并发提示兼容接口。 Vitest 收录 openaiWsMode.spec.ts。 | 移植补齐 |
| `frontend/src/utils/__tests__/pricing.formatScaled.spec.ts` | `core/utils/__tests__/pricing.formatScaled.spec.ts` | blob `6885061bee1a`。两侧 Vitest 的 `src/**/*.{test,spec}.{js,ts,jsx,tsx}` 收录 | 逐字一致 |
| `frontend/src/utils/__tests__/proxyExpiry.boundary.spec.ts` | `core/utils/__tests__/proxyExpiry.boundary.spec.ts` | blob `aa9db9ffcbac`。固定时钟测试 0、-1ms、负不足一天、正 1ms 和整一天，使用现有 core/utils/proxyExpiry。 Vitest 收录 proxyExpiry.boundary.spec.ts。 | 逐字一致 |
| `frontend/src/utils/__tests__/proxyExpiry.spec.ts` | `core/utils/__tests__/proxyExpiry.spec.ts` | blob `dc7c0b63f780`。两侧 Vitest 的 `src/**/*.{test,spec}.{js,ts,jsx,tsx}` 收录 | 逐字一致 |
| `frontend/src/utils/__tests__/rechargeBonus.spec.ts` | `features/billing/__tests__/rechargeBonus.spec.ts` | blob `b4cba9b7a2a3`。新增余额倍率 0.140845、0.5、舍入、NaN 的显示断言并运行阶梯计算。 Vitest 收录 rechargeBonus.spec.ts。 | 逐字一致 |
| `frontend/src/utils/__tests__/registrationEmailBlacklist.spec.ts` | `features/admin-settings/__tests__/registrationEmailBlacklist.spec.ts` | blob `12deea0547be` → `914f58aeab26`。依赖 `utils/registrationEmailBlacklist.ts`。两侧 Vitest 的 `src/**/*.{test,spec}.{js,ts,jsx,tsx}` 收录 | 仅 import 路径变化 |
| `frontend/src/utils/__tests__/registrationEmailPolicy.spec.ts` | `core/utils/__tests__/registrationEmailPolicy.spec.ts` | blob `492a9a3d54d8` → `a91ffc019469`。依赖 `utils/registrationEmailPolicy.ts`。两侧 Vitest 的 `src/**/*.{test,spec}.{js,ts,jsx,tsx}` 收录 | 仅 import 路径变化 |
| `frontend/src/utils/__tests__/siteBillingMode.spec.ts` | `core/utils/__tests__/siteBillingMode.spec.ts` | 订阅与充值两开关的组合、双关闭回退以及三种模式可逆序列化。 Vitest 收录 siteBillingMode.spec.ts。 | 移植补齐 |
| `frontend/src/utils/__tests__/stableObjectKey.spec.ts` | `core/utils/__tests__/stableObjectKey.spec.ts` | blob `5a6f99f433bf` → `1d77c51b34e2`。依赖 `utils/stableObjectKey.ts`。两侧 Vitest 的 `src/**/*.{test,spec}.{js,ts,jsx,tsx}` 收录 | 仅 import 路径变化 |
| `frontend/src/utils/__tests__/subscriptionQuota.spec.ts` | `core/utils/__tests__/subscriptionQuota.spec.ts` | blob `9cc8bc707129`。两侧 Vitest 的 `src/**/*.{test,spec}.{js,ts,jsx,tsx}` 收录 | 逐字一致 |
| `frontend/src/utils/__tests__/tablePreferences.spec.ts` | `core/utils/__tests__/tablePreferences.spec.ts` | blob `6c7336b66e04` → `7f9b006ab64a`。依赖 `utils/tablePreferences.ts`。两侧 Vitest 的 `src/**/*.{test,spec}.{js,ts,jsx,tsx}` 收录 | 仅 import 路径变化 |
| `frontend/src/utils/__tests__/usageServiceTier.spec.ts` | `core/utils/__tests__/usageServiceTier.spec.ts` | fast/default 别名、flex/ultrafast、缺省及未知值，翻译函数实际取用对应键。 Vitest 收录 usageServiceTier.spec.ts。 | 移植补齐 |
| `frontend/src/utils/accountQuota.ts` | `features/admin-accounts/presentation/accountQuota.ts` | API key、Bedrock 和 service account 允许本地配额，其余类型拒绝。L 入参放宽为 string。 W 调用 components/account/AccountCapacityCell.vue:42, components/account/AccountUsageCell.vue:779。 L 调用 features/admin-accounts/presentation/accountEditUpdatePayload.ts:2, features/admin-accounts/presentation/composables/useCreateAccountOAuthActions.ts:1。 | 本地适配 |
| `frontend/src/utils/accountSelection.ts` | `features/admin-accounts/presentation/composables/accountSelection.ts` | 每页 1000，固定筛选与轻量请求，按 ID 去重并校验已选数。L 同模块还在列表更新时重算本地筛选。 W 调用 views/admin/AccountsView.vue:533。 L 调用 features/admin-accounts/presentation/pages/AccountsPage.vue:54。 | 本地适配 |
| `frontend/src/utils/accountUsageRefresh.ts` | `core/utils/accountUsageRefresh.ts` | 列表差异比较及用量格 watcher 都使用统一 key，Claude 使用被动窗口字段，Gemini 使用会话字段；保留 OpenAI 抑制窗口与 Grok 独立比较。 W 调用 components/account/AccountUsageCell.vue:775, views/admin/AccountsView.vue:534。 L 调用 features/admin-accounts/presentation/pages/AccountsPage.vue:79, features/admin-accounts/presentation/widgets/AccountUsageCell.vue:593。 | 移植补齐 |
| `frontend/src/utils/apiError.ts` | `core/utils/apiError.ts` | blob `07a17aca139a`。引用方 W/L `AccountPriorityCell.vue` | 逐字一致 |
| `frontend/src/utils/authError.ts` | `core/utils/authError.ts` | blob `fb48e9c4f0e7`。引用方 W/L `authError.spec.ts` | 逐字一致 |
| `frontend/src/utils/billingMode.ts` | `core/utils/billingMode.ts` | 显式模式优先、缺字段回退与 image 单价一致。L 使用共享 usage 词表并支持 live。 W 调用 components/admin/usage/UsageTable.vue:572, views/user/UsageView.vue:242。 L 调用 core/utils/usageBillingCalculation.ts:8, core/utils/usageMetrics.ts:1。 | 本地适配 |
| `frontend/src/utils/branding.ts` | `core/services/branding.ts` | updateFavicon 的 DOM 更新一致，sanitizeUrl 导入指向 core/utils/url。 W 调用 App.vue:11, main.ts:7。 L 调用 App.vue:16, main.ts:7。 | 仅 import 路径变化 |
| `frontend/src/utils/ccswitchImport.ts` | `core/utils/ccswitchImport.ts` | Codex 默认模型对齐 gpt-6.1-sol，Antigravity 归一化斜杠，Grok 保留 /v1；UTF-8 嵌入配置和根路径经 deeplink 断言验证。 W 调用 views/user/KeysView.vue:1247。 L 调用 features/keys/presentation/pages/KeysPage.vue:275。 | 移植补齐 |
| `frontend/src/utils/codexAuthConfig.ts` | `core/utils/codexAuthConfig.ts` | blob `4143825a070d`。引用方 W/L `ccswitchImport.ts` | 逐字一致 |
| `frontend/src/utils/codexCatalogConfig.ts` | `core/utils/codexCatalogConfig.ts` | UseKeyDialog 复用 c90f0373c 的共享解析、effort 选择和 TOML 字符串转义。 | 本地适配 |
| `frontend/src/utils/device.ts` | `core/utils/device.ts` | blob `cd3930c5ede5`。引用方 W/L `main.ts` | 逐字一致 |
| `frontend/src/utils/embedded-url.ts` | `core/utils/embedded-url.ts` | L 用目标 origin 的 postMessage 传短期能力凭证，URL 清除敏感参数，src_url 仅携带 origin/path。无效 URL 返回空串。 W 调用 views/user/CustomPageView.vue:139。 L 调用 App.vue:17, common/widgets/layout/AuthLayout.vue:62。 | 本地适配 |
| `frontend/src/utils/errorBadges.ts` | `core/utils/errorBadges.ts` | blob `3354f096f3cd`。引用方 W/L `UsageFilters.vue` | 逐字一致 |
| `frontend/src/utils/errorCategory.ts` | `core/utils/errorCategory.ts` | phase/type 到类别的分支相同，源码差异是后端镜像路径的注释。 W 调用 views/admin/ops/components/OpsErrorLogTable.vue:192。 L 调用 features/admin-ops/presentation/widgets/OpsErrorLogTable.vue:192。 | 本地适配 |
| `frontend/src/utils/featureFlags.ts` | `core/services/featureFlags.ts` | 纯解析器和监控 helper 已齐，AppSidebar 消费监控开关，MonitorFormDialog 消费刷新间隔。L settings DTO 实际下发 channel_monitor_enabled/default_interval_seconds，v2、隐私等可选字段目前使用缺省值。 W 调用 App.vue:12, components/common/SubscriptionProgressMini.vue:185。 L 调用 common/pages/HomePage.vue:498, common/widgets/layout/AppHeader.vue:286。 | 部分完成 |
| `frontend/src/utils/floatingPanel.ts` | `core/utils/floatingPanel.ts` | blob `01ee00f101e5`。引用方 W/L `floatingPanel.spec.ts` | 逐字一致 |
| `frontend/src/utils/format.ts` | `core/utils/format.ts` | 保留本地日期溢出检查及 DST 解析。补 reasoning effort 规范化和双值显示，管理端 CSV 使用 AdminUsageLog.upstream_reasoning_effort；普通用户的 DTO 只暴露请求值。 W 调用 components/account/AccountStatusIndicator.vue:166, components/account/AccountTodayStatsCell.vue:59。 L 调用 common/widgets/data/AnnouncementBell.vue:322, common/widgets/data/AnnouncementPopup.vue:96。 | 移植补齐 |
| `frontend/src/utils/formatters.ts` | `core/utils/formatters.ts` | blob `ebffa2e681bc`。引用方 W/L `UpstreamBillingRateCell.vue` | 逐字一致 |
| `frontend/src/utils/geminiExplicitCache.ts` | `features/admin-accounts/presentation/geminiExplicitCache.ts` | blob `72fc31170e54`。引用方 W/L `AccountUsageCell.vue` | 逐字一致 |
| `frontend/src/utils/imageUsage.ts` | `core/utils/imageUsage.ts` | 图像输入/输出 token、费用、尺寸来源及分解一致。L 通过封闭 i18n 映射翻译来源。 W 调用 components/admin/usage/UsageTable.vue:585。 L 调用 core/utils/usageBillingCalculation.ts:9, features/admin-usage/presentation/widgets/UsageTable.vue:623。 | 本地适配 |
| `frontend/src/utils/ipGeoLookup.ts` | `core/utils/ipGeoLookup.ts` | Vue 响应式缓存、私网检查和单条/批量查询逻辑一致。L 用 safeLocalStorage 处理浏览器禁用存储。 W 调用 components/admin/usage/UsageTable.vue:599, components/common/IpGeoBatchToolbar.vue:23。 L 调用 common/widgets/data/IpGeoBatchToolbar.vue:23, common/widgets/data/IpGeoCell.vue:65。 | 本地适配 |
| `frontend/src/utils/keyGroupProviders.ts` | `features/keys/presentation/keyGroupProviders.ts` | 按上游 platform 分类，平台名与图标不依赖分组展示名。L 添加 multimodal 到 other。 W 调用 views/user/KeysView.vue:1242。 L 调用 features/keys/presentation/widgets/KeyGroupBindingsEditor.vue:16。 | 本地适配 |
| `frontend/src/utils/latencyHealth.ts` | `core/utils/latencyHealth.ts` | 耗时分级、非文本排除、总耗时算一位小数 tok/s 一致。L 另外排除 billing_mode=live。 W 调用 components/admin/usage/UsageTable.vue:564。 L 调用 features/admin-usage/presentation/widgets/UsageTable.vue:602。 | 本地适配 |
| `frontend/src/utils/maskApiKey.ts` | `core/utils/maskApiKey.ts` | blob `ab54980bc513`。引用方 W/L `MonitorKeyPickerDialog.vue` | 逐字一致 |
| `frontend/src/utils/oauthAffiliate.ts` | `core/utils/oauthAffiliate.ts` | W 引用 views/auth/LoginView.vue:253, views/auth/RegisterView.vue:400 → L 引用 features/auth/presentation/pages/LoginPage.vue:309, features/auth/presentation/pages/RegisterPage.vue:412。取推荐码、标准化、存取/清理 session/local 提示；L 安全存储适配。 | 本地适配 |
| `frontend/src/utils/openaiWsMode.ts` | `core/utils/openaiWsMode.ts` | 补三种启用模式专属说明，W off 返回 null。L 表单的既有并发提示接口在 off 时仍返回通用并发说明。 W 调用 components/account/BulkEditAccountModal.vue:1607, components/account/BulkEditAccountModal.vue:1608。 L 调用 features/admin-accounts/presentation/accountBulkUpdatePayload.ts:5, features/admin-accounts/presentation/accountCreateOpenAIExtra.ts:2。 | 移植补齐 |
| `frontend/src/utils/peak-rate.ts` | `core/utils/peak-rate.ts` | blob `1135d4fe379d`。引用方 W/L `AvailableChannelsTable.vue` | 逐字一致 |
| `frontend/src/utils/planType.ts` | `core/utils/planType.ts` | blob `592e496274e5`。OpenAI 状态徽章使用 SKU label，覆盖 Pro 100/200/500、Business/Enterprise、Edu，保留未知值。credentialsBuilder 以 canonical SKU 构建完整列表，同名 Business/Enterprise 不合并，别名只替换自身 SKU。 W 调用 components/account/credentialsBuilder.ts:1, components/common/PlatformTypeBadge.vue:72。 L 调用 common/widgets/icons/PlatformTypeBadge.vue:68, features/admin-accounts/presentation/credentialsBuilder.ts:1。 | 逐字一致 |
| `frontend/src/utils/platformColors.ts` | `core/utils/platformColors.ts` | 同一份平台映射驱动徽章、边框、图标和按钮；L 使用本地主题色、CN 平台对比度与 multimodal 颜色。 W 调用 components/account/CNProviderBalanceCell.vue:65, components/admin/group/GroupRPMOverridesModal.vue:219。 L 调用 features/admin-accounts/presentation/widgets/CNProviderUsageCell.vue:5, features/admin-channels/presentation/pages/ChannelsPage.vue:653。 | 本地适配 |
| `frontend/src/utils/pricing.ts` | `core/utils/pricing.ts` | 显式绝对价优先，其次基础价乘倍率；显式零保留；缓存写 1h/12h 有各自优先级。渠道模型与模型广场（含官方阶梯）使用解析结果。 W 调用 components/channels/PricingRow.vue:10, components/channels/SupportedModelChip.vue:186。 L 调用 features/channels-user/presentation/widgets/PricingRow.vue:10, features/channels-user/presentation/widgets/SupportedModelChip.vue:186。 | 移植补齐 |
| `frontend/src/utils/proxyExpiry.ts` | `core/utils/proxyExpiry.ts` | blob `527d6e7ac086`。引用方 W/L `proxyExpiry.spec.ts` | 逐字一致 |
| `frontend/src/utils/rechargeBonus.ts` | `features/billing/rechargeBonus.ts` | 充值阶梯排序、门槛、倍率与报价规则一致，L 对超大倍率额外处理指数显示。 W 调用 api/admin/settings.ts:15, components/admin/settings/RechargeBonusTierEditor.vue:196。 L 调用 features/admin-settings/presentation/composables/settingsForm.ts:23, features/admin-settings/presentation/composables/settingsForm.ts:146。 | 本地适配 |
| `frontend/src/utils/registrationEmailBlacklist.ts` | `features/admin-settings/presentation/registrationEmailBlacklist.ts` | blob `4d38c7539bf0`。引用方 W/L `RegistrationEmailBlacklistEditor.vue` | 逐字一致 |
| `frontend/src/utils/registrationEmailPolicy.ts` | `core/utils/registrationEmailPolicy.ts` | blob `bdb3dbc565a3`。引用方 W/L `registrationEmailPolicy.spec.ts` | 逐字一致 |
| `frontend/src/utils/sanitize.ts` | `core/utils/sanitize.ts` | blob `a61a52e176bf`。引用方 W/L `ImageUpload.vue` | 逐字一致 |
| `frontend/src/utils/siteBillingMode.ts` | `core/utils/siteBillingMode.ts` | 纯工具支持两个开关和三种模式。AppSidebar 从站点模式决定订阅入口；L 后端只提供 purchase_subscription_enabled（购买入口）而未提供 W 的 subscription_enabled，管理端保存仍沿用 L settings 契约。 W 调用 App.vue:13, components/layout/AppHeader.vue:267。 L 调用 common/widgets/layout/AppSidebar.vue:222。 | 部分完成 |
| `frontend/src/utils/stableObjectKey.ts` | `core/utils/stableObjectKey.ts` | blob `a61414f03fcb`。引用方 W/L `HeaderOverrideEditor.vue` | 逐字一致 |
| `frontend/src/utils/subscriptionQuota.ts` | `core/utils/subscriptionQuota.ts` | blob `d4135aa4bc65`。引用方 W/L `SubscriptionProgressMini.vue` | 逐字一致 |
| `frontend/src/utils/tablePreferences.ts` | `core/utils/tablePreferences.ts` | blob `ba65bf28e516`。引用方 W/L `Pagination.vue` | 逐字一致 |
| `frontend/src/utils/tencentCaptcha.ts` | `core/services/humanVerification.ts` | W 引用 components/TencentCaptchaGate.vue:22, components/__tests__/TencentCaptchaGate.spec.ts:4 → L 引用 features/auth/presentation/pages/LoginPage.vue:317, features/auth/presentation/pages/RegisterPage.vue:419。loadTencentCaptcha(region) 单飞加载、境内/国际区域选择与失败重试；SDK 生命周期在 HumanVerificationWidget。 | 本地适配 |
| `frontend/src/utils/url.ts` | `core/utils/url.ts` | 匹配 core/utils/url 的 sanitizeUrl，L 拒绝含反斜杠的相对路径。core/networks/url 是网络地址工具。 W 调用 utils/branding.ts:1。 L 调用 core/services/branding.ts:1。 | 本地适配 |
| `frontend/src/utils/usageLoadQueue.ts` | `core/utils/usageLoadQueue.ts` | blob `042b12403279`。引用方 W/L `AccountUsageCell.vue` → `useAccountUsageLoader.ts` | 逐字一致 |
| `frontend/src/utils/usagePricing.ts` | `core/utils/usagePricing.ts` | blob `8c0dc2bdbec6`。引用方 W/L `UsageTable.vue` | 逐字一致 |
| `frontend/src/utils/usageRequestType.ts` | `core/utils/usageRequestType.ts` | blob `13aeaf68dcb4`。引用方 W/L `UsageCleanupDialog.vue` | 逐字一致 |
| `frontend/src/utils/usageServiceTier.ts` | `core/utils/usageServiceTier.ts` | blob `bca239814807`。优先级/默认值别名归一化，新增 ultrafast 专用翻译，两种 locale 同步，保留未知 tier 原值。 W 调用 components/admin/usage/UsageTable.vue:554。 L 调用 features/admin-usage/presentation/widgets/UsageTable.vue:591。 | 逐字一致 |
| `frontend/src/views/HomeView.vue` | `common/pages/HomePage.vue` | 默认与紧凑首页按功能开关、登录要求及认证状态展示广场入口。保留 L 的 HTML 净化及 iframe 沙箱。 | 移植补齐 |
| `frontend/src/views/KeyUsageView.vue` | `features/keys/presentation/pages/KeyUsagePage.vue` | 匿名页面接受 API key 查询网关 /v1/usage，展示限额、余额及每日记录。新增 subscription_enabled 显式关闭时的余额标签。L 公开设置 DTO 尚无此字段，线上走兼容默认。 /v1/usage 与目录共用隔离传输。 | 部分完成 |
| `frontend/src/views/ModelPlazaView.vue` | `features/model-plaza/presentation/pages/ModelPlazaPage.vue` | 挂载获取广场数据。embedded=1 且用户已登录时使用应用布局，其余访问使用广场导航。 | 本地适配 |
| `frontend/src/views/NotFoundView.vue` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/views/__tests__/HomeView.compact.spec.ts` | `common/pages/__tests__/HomePageCompact.spec.ts` | 补充默认和紧凑首页的匿名与已登录两种受限入口测试，保留自定义内容优先级和角色入口测试。 | 移植补齐 |
| `frontend/src/views/__tests__/KeyUsageView.spec.ts` | `features/keys/__tests__/KeyUsagePage.spec.ts` | 输入密钥回车触发真实页面 fetch 路径，测试每日明细及公开设置默认、显式 false 时的钱包标签。 | 本地适配 |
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
| `frontend/src/views/user/DashboardView.vue` | `features/dashboard-user/presentation/pages/DashboardPage.vue` | 加载用量、趋势、最近记录与账号平台限额。L 保留独立 API Key 用量模块和余额结算状态。 | 本地适配 |
| `frontend/src/views/user/KeysView.vue` | `features/keys/presentation/pages/KeysPage.vue` | 列表、创建编辑、分组、批量更新和用量刷新已追到 keysDatasource 与注册的 keys、groups、usage 路由。L 的 group_bindings 支持多组有序回退，使用弹窗从选中密钥接收 claude_code_only。 | 本地适配 |
| `frontend/src/views/user/MCPView.vue` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/views/user/PaymentQRCodeView.vue` | `features/billing/presentation/pages/PaymentQRCodePage.vue` | blob `b535b1468226` → `f9afe2caede9`。二维码独立路由使用真实 paymentStore 和订单 API，另有挂起后恢复倒计时回归。 | 仅 import 路径变化 |
| `frontend/src/views/user/PaymentResultView.vue` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/views/user/PaymentView.vue` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/views/user/ProfileView.vue` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/views/user/RedeemView.vue` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/views/user/StripePaymentView.vue` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/views/user/StripePopupView.vue` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/views/user/SubscriptionsView.vue` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/views/user/UsageView.vue` | `features/usage/presentation/pages/UsagePage.vue` | 本人 list/stats/dashboard/snapshot-v2、分页密钥下拉、列设置、CSV、错误列表和详情已追到 user.go。已接订阅筛选可见性，公开设置缺 subscription_enabled。UsageHandler.parseUserUsageFilters 未读取 native_compaction_v2，W 压缩筛选待后端。 | 部分完成 |
| `frontend/src/views/user/UserOrdersView.vue` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/views/user/__tests__/AffiliateView.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/views/user/__tests__/AirwallexPaymentView.lifecycle.spec.ts` | `features/billing/__tests__/AirwallexPaymentPage.lifecycle.spec.ts` | SDK 加载和初始化期间离开页面均不跳转，留在页面正常跳转。3 个用例通过。 | 移植补齐 |
| `frontend/src/views/user/__tests__/AirwallexPaymentView.spec.ts` | `features/billing/__tests__/AirwallexPaymentPage.spec.ts` | blob `586e66960451` → `2d95da856c82`。Vitest 收录并导入真实页面，使用相同的支付恢复键。 | 仅 import 路径变化 |
| `frontend/src/views/user/__tests__/ChannelStatusV1View.details.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/views/user/__tests__/ChannelStatusV1View.refresh.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/views/user/__tests__/ChannelStatusView.mode.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/views/user/__tests__/CustomPageView.race.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/views/user/__tests__/CustomPageView.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/views/user/__tests__/KeysView.spec.ts` | `features/keys/__tests__/KeysPage.spec.ts` | KeysPage 与 KeyGroupBindingsEditor 专项覆盖选中可见行、批量更新成功清理、创建时更换 provider、编辑保留选项、后台批次失败和慢用量。L 另验每批五个密钥、两批并发。 | 本地适配 |
| `frontend/src/views/user/__tests__/MCPView.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/views/user/__tests__/PaymentResultView.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/views/user/__tests__/PaymentView.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/views/user/__tests__/ProfileView.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/views/user/__tests__/RedeemView.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/views/user/__tests__/StripePaymentView.spec.ts` | `未定位` | 需定位本地 owner；如属无需求或冻结须记理由 | 未核对 |
| `frontend/src/views/user/__tests__/UsageView.spec.ts` | `features/usage/__tests__/UsagePage.spec.ts` | 已验筛选、列权限、分页去重/取消、CSV 字段和公式保护、订阅关闭。usageExport.spec.ts 覆盖同页 429 重试、上限和取消。native_compaction_v2 的跨请求回归待服务端实现。 | 部分完成 |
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
