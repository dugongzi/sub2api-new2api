# G8 上游前端移植路径映射

- 上游基准：`328db26f4`。
- 范围：W 的 `views/admin`、`api/admin`、`components/admin` 全部树文件，以及阶段 8 留置的 referral/quota 组件和关联 spec/type/util。
- L 路径统一相对 `frontend/src/`；“同名/等价候选”只表示定位到当前 owner，不表示语义已经审完。
- 计划路径仅是架构归属；无本地路由/API 的项不接线，待报告缺口。

- 映射条目：304 个唯一 W 文件。
- 最终状态计数：完成 103，部分完成 34，跳过 6，未核对 161（合计 304）；本轮新增 admin-proxies、admin-settings retry、admin-dashboard trend、announcements stale-guard、profile TOTP、admin-users bulk-delete 行为已合入 p7/int，映射行的逐项状态更新将在下一次台账整理中完成。
- 机械差异统计：212 个 W↔L 直接文件对中，6 个逐行一致、32 个仅 import 路径变化；其余 174 个存在实质文本差异，需逐项语义审查，不按自动 diff 直接判等。
- admin-groups 手工模型白名单前端闭环已提交：独立 resolver/state、专用候选查询、create/edit 表单、双语文案与回归覆盖已落地；L 后端已存在 `model_allowlist` 字段及候选路由；内部位置 `*` 的后端校验已由 `225eeed08`（逐字移植 W `group_model_allowlist.go`）放开。
- “未核对”表示已找到本地 owner/候选路径但尚未完成 W↔L 语义差异审阅；不视作完成。


### P7 Task6 首轮前端核对（2026-12-01）

- 已核对并补齐：admin-accounts API 端点与 DTO（OpenCode Go usage、Claude reset credits）、admin-groups 三组行为 spec、admin-ops 告警分页 spec、admin-channels IntervalRow 边界 spec、affiliate records null/空态/刷新行为、admin-orders refund balance warning。
- 已核对但保留部分完成：OpenCode Go / Claude reset usage UI 组件尚未迁移；admin-users 批量删除入口仍是后端/前端残留；Group 页面完整 W spec、Codex manifest、其余未核对条目未宣称完成。
- 本轮 focused feature 验收：`162 files / 1044 tests` 全部 PASS；typecheck/lint 已在各分轮 PASS。
## G8 执行状态

- 已逐目录核验本地 owner、路由和关键别名；映射项中标注“同名候选/需核对”的条目尚未全部完成语义审计，不能作为“已移植”声明。
- 已移植 `views/admin/ops/components/LogRetentionSelect.vue` 到 admin-ops feature；改动和适配理由在最终报告登记。
- admin-groups 手工模型白名单子任务：已提交 `64c122989f7d10392221cb53d68734ca13c73fe2`；4 个相关 spec 共 24 tests 通过，typecheck 通过。范围仅是该 feature，不代表 G8 全量完成。
- 当前仍跳过/部分完成：Codex pinned manifest 的页面级回归；Claude reset 与 OpenCode Go usage 的 API 已补齐但 UI 尚未迁移；订阅批量操作已在管理页接入。
- `components/account/OpenCodeGoProtocolRulesEditor.vue` 的多协议 profile 下拉依赖 W provider profile catalog；L 只保留现有单首选协议编辑器，平台 profile 未合并，尚未擅自扩展。


## `views/admin`

| W 文件（328db26f4） | L 对应位置/计划位置 | 对照/适配备注 | G8 状态 |
| `frontend/src/views/admin/AccountsView.vue` | `features/admin-accounts/presentation/pages/AccountsPage.vue` | F7 账号编辑入口（W `EditAccountModal.vue` → L `EditAccountDialog.vue` / `accountEditUpdatePayload.ts`）已有 5h/7d 自动停调阈值。阶段 8 待为 OpenAI OAuth 母账号补自动用卡开关 `auto_reset_credit_enabled` 和 `auto_reset_credit_5h_threshold`、`auto_reset_credit_7d_threshold` 的回显、校验与保存（默认 100%，允许 0.1%–100%，按比例提交）。编辑请求应省略后端维护的 `codex_auto_reset_credit_state`，并在 `EditAccountModal.spec.ts` 覆盖母账号与影子账号的差异。F6 Codex Session 导入还需在 `useCreateAccountOAuthActions.ts` 构造请求时传入用户填写并去掉两端空格的 `extra.upstream_request_id_header`，与普通创建保持一致。页面其余功能待核对。 | 部分完成 |
| `frontend/src/views/admin/AnnouncementsView.vue` | `features/announcements/presentation/pages/AnnouncementsPage.vue` | L 等价页面/组件（需逐项差异核对） | 未核对 |
| `frontend/src/views/admin/AuditLogView.vue` | `features/admin-audit/presentation/pages/AuditLogPage.vue` | L 等价页面/组件（需逐项差异核对） | 未核对 |
| `frontend/src/views/admin/BackupView.vue` | `features/admin-backup/presentation/pages/BackupPage.vue` | L 等价页面/组件（需逐项差异核对） | 未核对 |
| `frontend/src/views/admin/ChannelMonitorView.vue` | `features/admin-channel-monitor/presentation/pages/ChannelMonitorPage.vue` | L 等价页面/组件（需逐项差异核对） | 未核对 |
| `frontend/src/views/admin/ChannelsView.vue` | `features/admin-channels/presentation/pages/ChannelsPage.vue` | L 等价页面/组件（需逐项差异核对） | 未核对 |
| `frontend/src/views/admin/DashboardView.vue` | `features/admin-dashboard/presentation/pages/DashboardPage.vue` | L 等价页面/组件（需逐项差异核对） | 未核对 |
| `frontend/src/views/admin/GroupsView.vue` | `features/admin-groups/presentation/pages/GroupsPage.vue` | 六项视频、搜索、音频及 Ultra Fast 分组字段已接入 Create/Edit。`a50d0087d` 补齐 OpenAI 分组编辑页的固定账号搜索、回显、增删、保存顺序和调度回退开关。页面其余交互待核对 | 部分完成 |
| `frontend/src/views/admin/PluginsView.vue` | `features/admin-plugins/presentation/pages/PluginsPage.vue` | L 等价页面/组件（需逐项差异核对） | 未核对 |
| `frontend/src/views/admin/PromoCodesView.vue` | `features/admin-promo/presentation/pages/PromoCodesPage.vue` | L 等价页面/组件（需逐项差异核对） | 未核对 |
| `frontend/src/views/admin/ProxiesView.vue` | `features/admin-proxies/presentation/pages/ProxiesPage.vue` | L 等价页面/组件（需逐项差异核对） | 未核对 |
| `frontend/src/views/admin/RedeemView.vue` | `features/admin-redeem/presentation/pages/RedeemPage.vue` | L 等价页面/组件（需逐项差异核对） | 未核对 |
| `frontend/src/views/admin/RiskControlView.vue` | `features/admin-risk-control/presentation/pages/RiskControlPage.vue` | L 等价页面/组件（需逐项差异核对） | 未核对 |
| `frontend/src/views/admin/SettingsView.vue` | `features/admin-settings/presentation/pages/SettingsPage.vue` | L 等价页面/组件（需逐项差异核对） | 未核对 |
| `frontend/src/views/admin/SubscriptionsView.vue` | `features/admin-subscriptions/presentation/pages/SubscriptionsPage.vue` | 已审批量操作、分配、用户搜索与详情链接，余下页面行为待逐项复核。 | 未核对 |
| `frontend/src/views/admin/UsageView.vue` | `features/admin-usage/presentation/pages/UsagePage.vue` | L 等价页面/组件（需逐项差异核对） | 未核对 |
| `frontend/src/views/admin/UsersView.vue` | `features/admin-users/presentation/pages/UsersPage.vue` | L 等价页面/组件（需逐项差异核对） | 未核对 |
| `frontend/src/views/admin/__tests__/AccountsView.bulkEdit.spec.ts` | `features/admin-accounts/__tests__/AccountsPage.bulkEdit.spec.ts` | 按 L Page 命名映射的 W spec；本轮逐项查找同等覆盖 | 未核对 |
| `frontend/src/views/admin/__tests__/AccountsView.lite.spec.ts` | `features/admin-accounts/__tests__/AccountsPage.lite.spec.ts` | 按 L Page 命名映射的 W spec；本轮逐项查找同等覆盖 | 未核对 |
| `frontend/src/views/admin/__tests__/AccountsView.priorityColumn.spec.ts` | `features/admin-accounts/__tests__/AccountsPage.priorityColumn.spec.ts` | 按 L Page 命名映射的 W spec；本轮逐项查找同等覆盖 | 未核对 |
| `frontend/src/views/admin/__tests__/AccountsView.schedulerScore.spec.ts` | `features/admin-accounts/__tests__/AccountsPage.schedulerScore.spec.ts` | 按 L Page 命名映射的 W spec；本轮逐项查找同等覆盖 | 未核对 |
| `frontend/src/views/admin/__tests__/AccountsView.selectAllResults.spec.ts` | `features/admin-accounts/__tests__/AccountsPage.selectAllResults.spec.ts` | 按 L Page 命名映射的 W spec；本轮逐项查找同等覆盖 | 未核对 |
| `frontend/src/views/admin/__tests__/AccountsView.sparkShadow.spec.ts` | `features/admin-accounts/__tests__/AccountsPage.sparkShadow.spec.ts` | 按 L Page 命名映射的 W spec；本轮逐项查找同等覆盖 | 未核对 |
| `frontend/src/views/admin/__tests__/AccountsView.usageWindowsHint.spec.ts` | `features/admin-accounts/__tests__/AccountsPage.usageWindowsHint.spec.ts` | 按 L Page 命名映射的 W spec；本轮逐项查找同等覆盖 | 未核对 |
| `frontend/src/views/admin/__tests__/BackupView.spec.ts` | `features/admin-backup/__tests__/BackupPage.spec.ts` | 按 L Page 命名映射的 W spec；本轮逐项查找同等覆盖 | 未核对 |
| `frontend/src/views/admin/__tests__/ChannelMonitorView.checkModeBadge.spec.ts` | `features/admin-channel-monitor/__tests__/ChannelMonitorPage.checkModeBadge.spec.ts` | 按 L Page 命名映射的 W spec；本轮逐项查找同等覆盖 | 未核对 |
| `frontend/src/views/admin/__tests__/ChannelMonitorView.duplicate.spec.ts` | `features/admin-channel-monitor/__tests__/ChannelMonitorPage.duplicate.spec.ts` | 按 L Page 命名映射的 W spec；本轮逐项查找同等覆盖 | 未核对 |
| `frontend/src/views/admin/__tests__/ChannelMonitorView.grok.spec.ts` | `features/admin-channel-monitor/__tests__/ChannelMonitorPage.grok.spec.ts` | 按 L Page 命名映射的 W spec；本轮逐项查找同等覆盖 | 未核对 |
| `frontend/src/views/admin/__tests__/ChannelsView.bedrockCompat.spec.ts` | `features/admin-channels/__tests__/ChannelsPage.bedrockCompat.spec.ts` | 按 L Page 命名映射的 W spec；本轮逐项查找同等覆盖 | 未核对 |
| `frontend/src/views/admin/__tests__/ChannelsView.modelSync.spec.ts` | `features/admin-channels/__tests__/ChannelsPage.modelSync.spec.ts` | 按 L Page 命名映射的 W spec；本轮逐项查找同等覆盖 | 未核对 |
| `frontend/src/views/admin/__tests__/ChannelsView.ultrafastPricing.spec.ts` | `features/admin-channels/__tests__/ChannelsPage.ultrafastPricing.spec.ts` | 按 L Page 命名映射的 W spec；本轮逐项查找同等覆盖 | 未核对 |
| `frontend/src/views/admin/__tests__/ChannelsView.webSearchEmulation.spec.ts` | `features/admin-channels/__tests__/ChannelsPage.webSearchEmulation.spec.ts` | 按 L Page 命名映射的 W spec；本轮逐项查找同等覆盖 | 未核对 |
| `frontend/src/views/admin/__tests__/DashboardView.spec.ts` | `features/admin-dashboard/__tests__/DashboardPage.spec.ts` | 按 L Page 命名映射的 W spec；本轮逐项查找同等覆盖 | 未核对 |
| `frontend/src/views/admin/__tests__/GroupsView.codexManifest.spec.ts` | `features/admin-groups/__tests__/GroupsPage.codexManifest.spec.ts` | 按 L Page 命名映射的 W spec；本轮逐项查找同等覆盖 | 跳过 |
| `frontend/src/views/admin/__tests__/GroupsView.columnSettings.spec.ts` | `features/admin-groups/__tests__/GroupsPage.columnSettings.spec.ts` | 按 L Page 命名映射的 W spec；本轮逐项查找同等覆盖 | 未核对 |
| `frontend/src/views/admin/__tests__/GroupsView.compositePlatforms.spec.ts` | `features/admin-groups/__tests__/GroupsPage.compositePlatforms.spec.ts` | 按 L Page 命名映射的 W spec；本轮逐项查找同等覆盖 | 未核对 |
| `frontend/src/views/admin/__tests__/GroupsView.duplicate.spec.ts` | `features/admin-groups/__tests__/GroupsPage.duplicate.spec.ts` | 按 L Page 命名映射的 W spec；本轮逐项查找同等覆盖 | 未核对 |
| `frontend/src/views/admin/__tests__/GroupsView.openaiForcedTier.spec.ts` | `features/admin-groups/__tests__/GroupsPage.openaiForcedTier.spec.ts` | 按 L Page 命名映射的 W spec；本轮逐项查找同等覆盖 | 未核对 |
| `frontend/src/views/admin/__tests__/MonitorFormDialog.accountSelector.spec.ts` | `features/admin-channel-monitor/presentation/widgets/__tests__/MonitorFormDialog.accountSelector.spec.ts` | 按 L Page 命名映射的 W spec；本轮逐项查找同等覆盖 | 未核对 |
| `frontend/src/views/admin/__tests__/PluginsView.spec.ts` | `features/admin-plugins/__tests__/PluginsPage.spec.ts` | 按 L Page 命名映射的 W spec；本轮逐项查找同等覆盖 | 未核对 |
| `frontend/src/views/admin/__tests__/ProxiesView.credentials.spec.ts` | `features/admin-proxies/__tests__/ProxiesPage.credentials.spec.ts` | 按 L Page 命名映射的 W spec；本轮逐项查找同等覆盖 | 未核对 |
| `frontend/src/views/admin/__tests__/ProxiesView.filters.spec.ts` | `features/admin-proxies/__tests__/ProxiesPage.filters.spec.ts` | 按 L Page 命名映射的 W spec；本轮逐项查找同等覆盖 | 未核对 |
| `frontend/src/views/admin/__tests__/ProxiesView.ipv6.spec.ts` | `features/admin-proxies/__tests__/ProxiesPage.ipv6.spec.ts` | 按 L Page 命名映射的 W spec；本轮逐项查找同等覆盖 | 未核对 |
| `frontend/src/views/admin/__tests__/RedeemView.batchUpdate.spec.ts` | `features/admin-redeem/__tests__/RedeemPage.batchUpdate.spec.ts` | 按 L Page 命名映射的 W spec；本轮逐项查找同等覆盖 | 未核对 |
| `frontend/src/views/admin/__tests__/RiskControlView.spec.ts` | `features/admin-risk-control/__tests__/RiskControlPage.spec.ts` | 按 L Page 命名映射的 W spec；本轮逐项查找同等覆盖 | 未核对 |
| `frontend/src/views/admin/__tests__/SettingsView.spec.ts` | `features/admin-settings/__tests__/SettingsPage.spec.ts` | 按 L Page 命名映射的 W spec；本轮逐项查找同等覆盖 | 未核对 |
| `frontend/src/views/admin/__tests__/SubscriptionsView.bulkActions.spec.ts` | `features/admin-subscriptions/__tests__/SubscriptionsPage.bulkActions.spec.ts` | W 的选择、状态、分页和分配重试场景通过，另测刷新后移除不在当前页的选择。 | 完成 |
| `frontend/src/views/admin/__tests__/SubscriptionsView.userUsageLink.spec.ts` | `features/admin-subscriptions/__tests__/SubscriptionsPage.userUsageLink.spec.ts` | 6 个用例涵盖历史筛选、当前用户分配、输入失效、用量链接和名称回退。 | 完成 |
| `frontend/src/views/admin/__tests__/UsageView.spec.ts` | `features/admin-usage/__tests__/UsagePage.spec.ts` | 按 L Page 命名映射的 W spec；本轮逐项查找同等覆盖 | 未核对 |
| `frontend/src/views/admin/__tests__/UsersView.spec.ts` | `features/admin-users/__tests__/UsersPage.spec.ts` | 按 L Page 命名映射的 W spec；本轮逐项查找同等覆盖 | 未核对 |
| `frontend/src/views/admin/__tests__/apiKeyGroupFilterOptions.spec.ts` | `features/admin-groups/__tests__/apiKeyGroupFilterOptionsSignals.spec.ts` | L 已有同 owner 测试；用例级覆盖对照未完成。 | 部分完成 |
| `frontend/src/views/admin/__tests__/channelPlatformOptions.spec.ts` | `features/admin-settings/__tests__/channelPlatformOptions.spec.ts` | 按 L Page 命名映射的 W spec；本轮逐项查找同等覆盖 | 未核对 |
| `frontend/src/views/admin/__tests__/codexFingerprintSignals.spec.ts` | `features/admin-settings/__tests__/codexFingerprintSignals.spec.ts` | 按 L Page 命名映射的 W spec；本轮逐项查找同等覆盖 | 未核对 |
| `frontend/src/views/admin/__tests__/groupModelAllowlist.spec.ts` | `features/admin-groups/__tests__/groupModelAllowlist.spec.ts` | 已覆盖候选、选择、排序、手工输入 trim/空值/大小写重复及任意位置通配；另补 UI 与 create/edit payload 集成覆盖。 | 完成 |
| `frontend/src/views/admin/__tests__/groupModelAllowlistLayout.spec.ts` | `features/admin-settings/__tests__/groupModelAllowlistLayout.spec.ts` | 按 L Page 命名映射的 W spec；本轮逐项查找同等覆盖 | 未核对 |
| `frontend/src/views/admin/__tests__/groupsImagePricing.spec.ts` | `features/admin-settings/__tests__/groupsImagePricing.spec.ts` | 按 L Page 命名映射的 W spec；本轮逐项查找同等覆盖 | 未核对 |
| `frontend/src/views/admin/__tests__/groupsMessagesDispatch.spec.ts` | `features/admin-settings/__tests__/groupsMessagesDispatch.spec.ts` | 按 L Page 命名映射的 W spec；本轮逐项查找同等覆盖 | 未核对 |
| `frontend/src/views/admin/__tests__/groupsOpenAIFast.spec.ts` | `features/admin-settings/__tests__/groupsOpenAIFast.spec.ts` | 按 L Page 命名映射的 W spec；本轮逐项查找同等覆盖 | 未核对 |
| `frontend/src/views/admin/__tests__/groupsProfitControl.spec.ts` | `features/admin-settings/__tests__/groupsProfitControl.spec.ts` | 按 L Page 命名映射的 W spec；本轮逐项查找同等覆盖 | 未核对 |
| `frontend/src/views/admin/__tests__/groupsReasoningEffort.spec.ts` | `features/admin-settings/__tests__/groupsReasoningEffort.spec.ts` | 按 L Page 命名映射的 W spec；本轮逐项查找同等覆盖 | 未核对 |
| `frontend/src/views/admin/__tests__/groupsSupportedModelScopes.spec.ts` | `features/admin-settings/__tests__/groupsSupportedModelScopes.spec.ts` | 按 L Page 命名映射的 W spec；本轮逐项查找同等覆盖 | 未核对 |
| `frontend/src/views/admin/__tests__/groupsVideoModelPricing.spec.ts` | `features/admin-groups/presentation/groupsVideoModelPricing.spec.ts` | 覆盖规范化、可编辑 canonical/future model rows、非负有限价格序列化及未知模型族 round-trip；L 增补显式零价和清空映射测试。 | 完成 |
| `frontend/src/views/admin/__tests__/modelAllowlistCandidates.spec.ts` | `features/admin-groups/__tests__/groupsModelsListCandidatesResolver.spec.ts` | L 已有 stale-response 测试候选；用例级差异未核完。 | 部分完成 |
| `frontend/src/views/admin/__tests__/platformFilterCatalogUsage.spec.ts` | `features/admin-settings/__tests__/platformFilterCatalogUsage.spec.ts` | 按 L Page 命名映射的 W spec；本轮逐项查找同等覆盖 | 未核对 |
| `frontend/src/views/admin/affiliates/AdminAffiliateInvitesView.vue` | `features/affiliate/presentation/pages/AdminAffiliateInvitesPage.vue` | W/L 行数 7/7；逐行未变 6；仅 import 路径差异。 | 完成 |
| `frontend/src/views/admin/affiliates/AdminAffiliateRebatesView.vue` | `features/affiliate/presentation/pages/AdminAffiliateRebatesPage.vue` | W/L 行数 7/7；逐行未变 6；仅 import 路径差异。 | 完成 |
| `frontend/src/views/admin/affiliates/AdminAffiliateRecordsTable.vue` | `features/affiliate/presentation/widgets/AdminAffiliateRecordsTable.vue` | 已逐项核对空态、null 订单字段、withdraw/transfer 类型、刷新与错误态；L feature spec 已覆盖。 | 完成 |
| `frontend/src/views/admin/affiliates/AdminAffiliateTransfersView.vue` | `features/affiliate/presentation/pages/AdminAffiliateTransfersPage.vue` | W/L 行数 7/7；逐行未变 6；仅 import 路径差异。 | 完成 |
| `frontend/src/views/admin/affiliates/AffiliateOfflineWithdrawDialog.vue` | `features/affiliate/presentation/widgets/AffiliateOfflineWithdrawDialog.vue` | W/L 各 357 行，仅 import 路径变化。记录表直接挂载对话框。 | 完成 |
| `frontend/src/views/admin/affiliates/__tests__/AdminAffiliateRecordsTable.spec.ts` | `features/affiliate/__tests__/AdminAffiliateRecordsTable.spec.ts` | W 记录表测试已移植/适配，覆盖非订单返利、提现/转账与成功刷新，并覆盖被邀请人为空时的显示。 | 完成 |
| `frontend/src/views/admin/affiliates/__tests__/AffiliateOfflineWithdrawDialog.spec.ts` | `features/affiliate/presentation/widgets/__tests__/AffiliateOfflineWithdrawDialog.spec.ts` | 225 行，只有两处 mock 路径随本地目录变化。 | 完成 |
| `frontend/src/views/admin/affiliates/__tests__/affiliateWithdrawOperation.spec.ts` | `features/affiliate/__tests__/affiliateWithdrawOperation.spec.ts` | 50 行，仅 import 路径变化。3 个用例通过。 | 完成 |
| `frontend/src/views/admin/affiliates/affiliateWithdrawOperation.ts` | `features/affiliate/presentation/affiliateWithdrawOperation.ts` | 68 行逐字一致。对话框调用该模块生成及复用操作号。 | 完成 |
| `frontend/src/views/admin/apiKeyGroupFilterOptions.ts` | `features/admin-groups/presentation/apiKeyGroupFilterOptionsSignals.ts` | W/L 行数 75/75；内容一致，仅 AdminGroup DTO import owner 路径不同。 | 完成 |
| `frontend/src/views/admin/codexFingerprintSignals.ts` | `features/admin-accounts/presentation/codexFingerprintSignals.ts` | W/L 行数 58/58；逐行未变 58；逐行一致。 | 完成 |
| `frontend/src/views/admin/groupModelAllowlist.ts` | `features/admin-groups/presentation/groupModelAllowlist.ts` | 独立 allowlist helper/state 已补齐并与 models_list_config 分离；后端当前只接受末尾通配符，内部位置 `*` 保存会被拒绝（后端改动不在本子任务范围）。 | 部分完成 |
| `frontend/src/views/admin/groupsImagePricing.ts` | `features/admin-groups/presentation/groupsImagePricingResolver.ts` | L resolver 已包含 W 图像/视频占位规则，并额外支持 multimodal 分支；逐项规则仍需对照。 | 部分完成 |
| `frontend/src/views/admin/groupsMessagesDispatch.ts` | `features/admin-groups/presentation/groupsMessagesDispatchResolver.ts` | W/L 行数 76/76；差异仅 DTO import owner 路径。 | 完成 |
| `frontend/src/views/admin/groupsOpenAIFast.ts` | `features/admin-groups/presentation/groupsOpenAIFast.ts` | L 等价页面/组件（需逐项差异核对） | 未核对 |
| `frontend/src/views/admin/groupsProfitControl.ts` | `features/admin-groups/presentation/groupsProfitControl.ts` | L 等价页面/组件（需逐项差异核对） | 未核对 |
| `frontend/src/views/admin/groupsReasoningEffort.ts` | `features/admin-groups/presentation/groupsReasoningEffort.ts` | L 等价页面/组件（需逐项差异核对） | 未核对 |
| `frontend/src/views/admin/groupsSupportedModelScopes.ts` | `features/admin-groups/presentation/groupsSupportedModelScopesResolver.ts` | W/L 行数 7/7；逐行一致。 | 完成 |
| `frontend/src/views/admin/groupsVideoModelPricing.ts` | `features/admin-groups/presentation/groupsVideoModelPricing.ts` | 按 L GroupEditor 边界重构并保留 W canonical/future family 规范化、编辑行、序列化行为；新增 null/显式 0 与空映射语义测试。 | 完成 |
| `frontend/src/views/admin/modelAllowlistCandidates.ts` | `features/admin-groups/presentation/groupsModelsListCandidatesResolver.ts` | W/L 行为一致；本地仅 owner/type/function 名及 GroupPlatform import 路径适配。 | 完成 |
| `frontend/src/views/admin/ops/OpsDashboard.vue` | `features/admin-ops/presentation/pages/OpsDashboardPage.vue` | W `d6240be522`。详情记录来自请求或错误列表，返回时恢复来源和页码。L 用 getDashboardSnapshotV2 和取消信号刷新仪表盘。 | 完成 |
| `frontend/src/views/admin/ops/components/LogRetentionSelect.vue` | `features/admin-ops/presentation/widgets/LogRetentionSelect.vue` | W `21254ebc38`。两个控件均支持预设与自定义天数，L 增加 disabled 供 redis_only 使用。永久选项取决于 allowForever。 | 完成 |
| `frontend/src/views/admin/ops/components/OpsAlertEventsCard.vue` | `features/admin-ops/presentation/widgets/OpsAlertEventsCard.vue` | W `31551f2bb8`。分页、筛选和旧响应保护对应 pagination.spec。L 使用独立 alert queries/actions 并格式化实际值和阈值。 | 完成 |
| `frontend/src/views/admin/ops/components/OpsAlertRulesCard.vue` | `features/admin-ops/presentation/widgets/OpsAlertRulesCard.vue` | W `6df834fe2a`。组件已有整数持续时间和冷却时间校验，阈值允许小数。分组读取经 adminGroupQueries。 | 完成 |
| `frontend/src/views/admin/ops/components/OpsConcurrencyCard.vue` | `features/admin-ops/presentation/widgets/OpsConcurrencyCard.vue` | W `c7370ab510`。L 在普通维度用 getConcurrencySnapshot 同时取得并发和可用性，用户维度单独查询。紧凑数字另有精确值提示。 | 完成 |
| `frontend/src/views/admin/ops/components/OpsDashboardHeader.vue` | `features/admin-ops/presentation/widgets/OpsDashboardHeader.vue` | W `5eaef8563e`。Toolbar 管本地时间区间，MetricsGrid 展示 output_tps，SystemHealthGrid 展示内存，useOpsRealtimeTraffic 管实时窗口。W 平台选择来自动态平台目录，L 使用静态平台列表。 | 部分完成 |
| `frontend/src/views/admin/ops/components/OpsDashboardSkeleton.vue` | `features/admin-ops/presentation/widgets/OpsDashboardSkeleton.vue` | W `030536096b`。两个 Git blob 相同，保留移动端骨架布局。 | 完成 |
| `frontend/src/views/admin/ops/components/OpsEmailNotificationCard.vue` | `features/admin-ops/presentation/widgets/OpsEmailNotificationCard.vue` | W `0204cbeb93`。告警与报告收件人配置使用独立 settings 查询和保存方法，原有表单和邮件校验保留。 | 完成 |
| `frontend/src/views/admin/ops/components/OpsErrorDetailModal.vue` | `features/admin-ops/presentation/widgets/OpsErrorDetailDialog.vue` | W `8b0dc388f8`。新增上游状态、根因优先、重复与空载荷过滤和返回列表事件。保留 L 的错误查询入口。 | 完成 |
| `frontend/src/views/admin/ops/components/OpsErrorDetailsModal.vue` | `features/admin-ops/presentation/widgets/OpsErrorDetailsDialog.vue` | W `947e942115`。打开新列表时清空筛选，详情返回采用 resumeState 保留现场。错误表启用 summaryFirst，自定义时间经 opsErrorParams。 | 完成 |
| `frontend/src/views/admin/ops/components/OpsErrorDistributionChart.vue` | `features/admin-ops/presentation/widgets/OpsErrorDistributionChart.vue` | W `05818c7c91`。图例现在同时显示分类名称与数量，图表仍按 SLA 数量分类，数字保留精确值提示。 | 完成 |
| `frontend/src/views/admin/ops/components/OpsErrorLogTable.vue` | `features/admin-ops/presentation/widgets/OpsErrorLogTable.vue` | W `90aafd9607`。summaryFirst 仅对运维列表调整时间与响应列顺序，既有用量页列设置和排序事件有独立断言。 | 完成 |
| `frontend/src/views/admin/ops/components/OpsErrorTrendChart.vue` | `features/admin-ops/presentation/widgets/OpsErrorTrendChart.vue` | W `6e07926f69`。请求与上游错误分曲线，使用 SLA 数以及 429/529 的独立序列。L 为坐标轴与提示格式化数量。 | 完成 |
| `frontend/src/views/admin/ops/components/OpsLatencyChart.vue` | `features/admin-ops/presentation/widgets/OpsLatencyChart.vue` | W `c62b3aa973`。按耗时区间绘图和打开明细，L 格式化坐标轴和提示数字。 | 完成 |
| `frontend/src/views/admin/ops/components/OpsOpenAITokenStatsCard.vue` | `features/admin-ops/presentation/widgets/OpsOpenAITokenStatsCard.vue` | W `be099a9763`。platformFilter 为空时不传平台，切换平台刷新并重置分页。L 保留精确值提示和耗时单位。 | 完成 |
| `frontend/src/views/admin/ops/components/OpsRequestDetailsModal.vue` | `features/admin-ops/presentation/widgets/OpsRequestDetailsDialog.vue` | W `8d2d266216`。请求列表返回沿用页码，普通打开恢复第一页。TTFT 用 first_token_ms，其余用 duration_ms。账号名称由分页结果提供。 | 完成 |
| `frontend/src/views/admin/ops/components/OpsRuntimeSettingsCard.vue` | `features/admin-ops/presentation/widgets/OpsRuntimeSettingsCard.vue` | W `82c19f4ffa`。阈值表单与范围验证保留，L 使用 admin.ops.settings 内的阈值文案。 | 完成 |
| `frontend/src/views/admin/ops/components/OpsSettingsDialog.vue` | `features/admin-ops/presentation/widgets/OpsSettingsDialog.vue` | W `2e3d8e470b`。L 优先取 getSettingsSnapshot，旧端回退到四项读取。load 未完成、失败或重新打开读取失败时禁止保存。 | 完成 |
| `frontend/src/views/admin/ops/components/OpsSwitchRateTrendChart.vue` | `features/admin-ops/presentation/widgets/OpsSwitchRateTrendChart.vue` | W `391ab8e12c`。同一切换率绘图逻辑，import 定位到本地 chart 与 formatter owner。 | 完成 |
| `frontend/src/views/admin/ops/components/OpsSystemLogTable.vue` | `features/admin-ops/presentation/widgets/OpsSystemLogTable.vue` | W `3c6c1c2bf6`。配置读失败和非法 retention_days 禁止保存。保留 redis_only。W 的另外两个日志字段见下方后端契约。 后端缺口：运行日志设置 request_retention_days、persist_access_logs。 | 部分完成 |
| `frontend/src/views/admin/ops/components/OpsThroughputTrendChart.vue` | `features/admin-ops/presentation/widgets/OpsThroughputTrendChart.vue` | W `a5fba1a401`。吞吐曲线与图像导出保留。L 为图轴、tooltip 引入紧凑数字与精确数值。 | 完成 |
| `frontend/src/views/admin/ops/components/__tests__/OpsAlertEventsCard.pagination.spec.ts` | `features/admin-ops/__tests__/OpsAlertEventsCard.pagination.spec.ts` | W `6fb5e8702e`。已覆盖筛选切换后旧页成功、失败及翻页竞态。 | 完成 |
| `frontend/src/views/admin/ops/components/__tests__/OpsAlertRulesCard.duration.spec.ts` | `features/admin-ops/__tests__/OpsAlertRulesCard.duration.spec.ts` | W `ea3517627f`。从 fe-ops2 只读来源保留 1.5、0.5 分钟拒绝和 1440、0、1.25 提交断言，清理重复的自动卸载注册。 | 完成 |
| `frontend/src/views/admin/ops/components/__tests__/OpsDashboardHeader.spec.ts` | `features/admin-ops/__tests__/OpsDashboardHeader.spec.ts` | W `6388c35f7c`。新增 per-request P5/P10/P50/平均值、样本量及缺值断言，和请求流量 TPS 分开验证。 | 完成 |
| `frontend/src/views/admin/ops/components/__tests__/OpsDashboardHeader.timezone.spec.ts` | `features/admin-ops/__tests__/OpsDashboardHeader.timezone.spec.ts` | W `838a116e2c`。在实际拥有日期输入的 Toolbar 挂载，覆盖 UTC+8 当天、跨午夜及单次 UTC 转换。 | 完成 |
| `frontend/src/views/admin/ops/components/__tests__/OpsErrorDetailModal.spec.ts` | `features/admin-ops/__tests__/OpsErrorDetailModal.spec.ts` | W `188c150e07`。模拟 502 请求、429 上游状态及重复诊断体，断言根因、状态和两个唯一载荷。 | 完成 |
| `frontend/src/views/admin/ops/components/__tests__/OpsErrorLogTable.spec.ts` | `features/admin-ops/__tests__/OpsErrorLogTable.spec.ts` | W `5f411e1134`。断言运维首列、响应内容、时间排序事件和用量页自选列顺序。 | 完成 |
| `frontend/src/views/admin/ops/components/__tests__/OpsErrorScopeCharts.spec.ts` | `features/admin-ops/__tests__/OpsErrorScopeCharts.spec.ts` | W `b7a6590fc3`。保留 SLA 分类、空态和明细按钮断言，另验证可见图例带分类名与数量。 | 完成 |
| `frontend/src/views/admin/ops/components/__tests__/OpsOpenAITokenStatsCard.spec.ts` | `features/admin-ops/__tests__/OpsOpenAITokenStatsCard.spec.ts` | W `e9791677c8`。全平台模型共显、切到 Anthropic/Gemini 后从第二页返回第一页。 | 完成 |
| `frontend/src/views/admin/ops/components/__tests__/OpsRequestDetailsModal.spec.ts` | `features/admin-ops/__tests__/OpsRequestDetailsModal.spec.ts` | W `25099077f0`。已有 TTFT 查询与显示，新增 duration、账号名及 ID 回退、从详情恢复和普通重开回到第一页。 | 完成 |
| `frontend/src/views/admin/ops/components/__tests__/OpsSettingsDialog.loading.spec.ts` | `features/admin-ops/__tests__/OpsSettingsDialog.loading.spec.ts` | W `f3ff1f4d3c`。使用本地查询/动作 owner，覆盖 pending、失败、失败后重开再成功三条路径。 | 完成 |
| `frontend/src/views/admin/ops/components/__tests__/OpsSystemLogTable.spec.ts` | `features/admin-ops/__tests__/OpsSystemLogTable.spec.ts` | W `0c842aa662`。已测操作日志天数保存、读失败及 NaN、0、1.5、3651 拒绝。永久选项通用行为由 LogRetentionSelect.spec.ts 测试。 后端缺口：运行日志设置 request_retention_days、persist_access_logs。 | 部分完成 |
| `frontend/src/views/admin/ops/components/__tests__/OpsThroughputTrendChart.spec.ts` | `features/admin-ops/__tests__/OpsThroughputTrendChart.spec.ts` | W `87063e9856`。保留吞吐图表行为测试，仅组件引用路径变化。 | 完成 |
| `frontend/src/views/admin/ops/types.ts` | `features/admin-ops/presentation/opsTypeSignals.ts` | W `a856fe3793`。ChartState 和告警、日志、设置重导出集中在 opsTypeSignals.ts，另有 OpsRequestDetailsPreset。 | 完成 |
| `frontend/src/views/admin/ops/utils/__tests__/errorDetailResponse.spec.ts` | `features/admin-ops/__tests__/errorDetailResponse.spec.ts` | W `3b809d0fa4`。保留响应体优先顺序与空值测试，指向本地 resolver。 | 完成 |
| `frontend/src/views/admin/ops/utils/__tests__/opsErrorParams.spec.ts` | `features/admin-ops/__tests__/opsErrorParams.spec.ts` | W `d4b8c296c0`。预设范围、完整自定义和不完整自定义回退均有断言。 | 完成 |
| `frontend/src/views/admin/ops/utils/__tests__/opsFormatters.spec.ts` | `features/admin-ops/__tests__/opsFormatters.spec.ts` | W `56b121b37f`。新增零、非法、低于及达到 1024 MB 的格式断言，保留 L 原紧凑数字用例。 | 完成 |
| `frontend/src/views/admin/ops/utils/accountNameMap.ts` | `features/admin-ops/presentation/widgets/OpsRequestDetailsDialog.vue` | W `c69b36e987`。W 客户端逐页取账号表建索引。L 分页 SQL 直接关联账号并返回 account_name，accountLabel 缺名回退 #id。 | 完成 |
| `frontend/src/views/admin/ops/utils/errorDetailResponse.ts` | `features/admin-ops/presentation/errorDetailResponseResolver.ts` | W `8fd9aed9c8`。原客户端响应与上游载荷解析，保留顺序及空对象处理，仅 DTO 路径调整。 | 完成 |
| `frontend/src/views/admin/ops/utils/opsErrorParams.ts` | `features/admin-ops/presentation/opsErrorParams.ts` | W `d994b229fc`。buildOpsErrorTimeParams 的本地实现处理显式时间和不完整 custom 回退。 | 完成 |
| `frontend/src/views/admin/ops/utils/opsFormatters.ts` | `features/admin-ops/presentation/opsFormatter.ts` | W `9c96b0b021`。增加 formatMemorySizeMB，零显示 0 MB，负数及非有限值显示横线，其余与本地 formatBytes 共用单位换算。 | 完成 |
| `frontend/src/views/admin/orders/AdminOrdersView.vue` | `features/admin-orders/presentation/pages/AdminOrdersPage.vue` | L 等价页面/组件（需逐项差异核对） | 未核对 |
| `frontend/src/views/admin/orders/AdminPaymentDashboardView.vue` | `features/admin-orders/presentation/pages/AdminPaymentDashboardPage.vue` | L 等价页面/组件（需逐项差异核对） | 未核对 |
| `frontend/src/views/admin/orders/AdminPaymentPlansView.vue` | `features/admin-orders/presentation/pages/AdminPaymentPlansPage.vue` | L 等价页面/组件（需逐项差异核对） | 未核对 |
| `frontend/src/views/admin/orders/PlanEditDialog.vue` | `features/admin-orders/presentation/widgets/PlanEditDialog.vue` | L 同名等价组件；需差异核对 | 未核对 |
| `frontend/src/views/admin/orders/__tests__/AdminPaymentPlansView.spec.ts` | `features/admin-orders/__tests__/AdminPaymentPlansPage.spec.ts` | 计划：按本地 Page 命名移植 spec | 部分完成 |
| `frontend/src/views/admin/orders/__tests__/PlanEditDialog.spec.ts` | `features/admin-orders/__tests__/PlanEditDialog.spec.ts` | L 已有同名 spec（需核对覆盖） | 未核对 |
| `frontend/src/views/admin/settings/EmailTemplateEditor.vue` | `features/admin-settings/presentation/widgets/EmailTemplateEditor.vue` | L 同名等价组件；需差异核对 | 未核对 |
| `frontend/src/views/admin/settings/OpenAIFastPolicyUserSelector.vue` | `features/admin-settings/presentation/widgets/OpenAIFastPolicyUserSelector.vue` | L 同名等价组件；需差异核对 | 未核对 |
| `frontend/src/views/admin/settings/__tests__/OpenAIFastPolicyUserSelector.spec.ts` | `features/admin-settings/__tests__/OpenAIFastPolicyUserSelector.spec.ts` | L 已有同名 spec（需核对覆盖） | 未核对 |

## `api/admin`

| W 文件（328db26f4） | L 对应位置/计划位置 | 对照/适配备注 | G8 状态 |
| `frontend/src/api/admin/accounts.ts` | `features/admin-accounts/data/datasources/adminAccountQueries.ts + adminAccountActions.ts + adminAccountOAuthActions.ts` | 已有拆分 datasource；账号基础/OAuth 对照未核完，W OpenCode Go usage functions 因后端路由缺失未实现 | 部分完成 |
| `frontend/src/api/admin/adminAccessKeys.ts` | `features/admin-settings/data/datasources/adminAccessKeysDatasource.ts` | W/L 行数 38/38；逐行未变 37；仅 import 路径差异。 | 完成 |
| `frontend/src/api/admin/affiliates.ts` | `features/affiliate/data/datasources/adminAffiliatesDatasource.ts` | 清单查询与线下提现接口齐备。fc2b8274b 对齐可空被邀请人字段。L 额外保留可选债务字段。 | 完成 |
| `frontend/src/api/admin/announcements.ts` | `features/announcements/data/datasources/adminAnnouncementsDatasource.ts` | W/L 行数 86/86；逐行未变 85；仅 import 路径差异。 | 完成 |
| `frontend/src/api/admin/antigravity.ts` | `features/admin-accounts/data/datasources/antigravityDatasource.ts` | L 拆分 datasource（需接口逐项核对） | 未核对 |
| `frontend/src/api/admin/apiKeys.ts` | `features/admin-usage/data/datasources/apiKeysDatasource.ts` | W/L 行数 33/33；逐行未变 32；仅 import 路径差异。 | 完成 |
| `frontend/src/api/admin/audit.ts` | `features/admin-audit/data/datasources/adminAuditDatasource.ts` | W/L 行数 82/82；逐行未变 81；仅 import 路径差异。 | 完成 |
| `frontend/src/api/admin/backup.ts` | `features/admin-backup/data/datasources/adminBackupDatasource.ts` | 月度归档配置、记录和删除请求已对齐 W，包含显式 `delete_archived=true`。其他函数待逐项核对 | 部分完成 |
| `frontend/src/api/admin/channelMonitor.ts` | `features/admin-channel-monitor/data/datasources/adminChannelMonitorDatasource.ts` | L 拆分 datasource（需接口逐项核对） | 未核对 |
| `frontend/src/api/admin/channelMonitorTemplate.ts` | `features/admin-channel-monitor/data/datasources/adminChannelMonitorTemplateDatasource.ts` | W/L 行数 137/137；逐行未变 135；仅 import 路径差异。 | 完成 |
| `frontend/src/api/admin/channels.ts` | `features/admin-channels/data/datasources/adminChannelsDatasource.ts` | L 拆分 datasource（需接口逐项核对） | 未核对 |
| `frontend/src/api/admin/claudeResetCredits.ts` | `features/admin-accounts/data/datasources/claudeResetCreditsDatasource.ts` | 后端 reset-credits 管理路由当前不存在；不新增不可用 datasource | 跳过 |
| `frontend/src/api/admin/cnProviders.ts` | `features/admin-accounts/data/datasources/cnProviderDatasource.ts` | L 拆分 datasource（需接口逐项核对） | 未核对 |
| `frontend/src/api/admin/compliance.ts` | `features/admin-settings/data/datasources/complianceDatasource.ts` | W/L 行数 42/42；逐行未变 41；仅 import 路径差异。 | 完成 |
| `frontend/src/api/admin/dashboard.ts` | `features/admin-dashboard/data/datasources/dashboard.ts` | L 拆分 datasource（需接口逐项核对） | 未核对 |
| `frontend/src/api/admin/dataManagement.ts` | `features/admin-backup/data/datasources/dataManagementDatasource.ts` | W/L 行数 332/332；逐行未变 331；仅 import 路径差异。 | 完成 |
| `frontend/src/api/admin/errorPassthrough.ts` | `features/admin-settings/data/datasources/errorPassthroughDatasource.ts` | W/L 行数 137/137；逐行未变 136；仅 import 路径差异。 | 完成 |
| `frontend/src/api/admin/gemini.ts` | `features/admin-accounts/data/datasources/geminiDatasource.ts` | L 拆分 datasource（需接口逐项核对） | 未核对 |
| `frontend/src/api/admin/grok.ts` | `features/admin-accounts/data/datasources/grokDatasource.ts` | L 拆分 datasource（需接口逐项核对） | 未核对 |
| `frontend/src/api/admin/groups.ts` | `features/admin-groups/data/datasources/adminGroupsDatasource.ts` | 已有 group datasource；Codex pinned manifest schema/config 未落地，其他函数仍需逐项核对 | 部分完成 |
| `frontend/src/api/admin/index.ts` | `api/admin/index.ts (legacy compatibility barrel; no runtime owner)` | L 兼容 barrel；实现 owner 已迁入 feature | 未核对 |
| `frontend/src/api/admin/ops.ts` | `features/admin-ops/data/datasources/adminOpsDatasource.ts` | W `f4c1b3740d`。W 的 38 个 /admin/ops/ 路径字面量均见于 L 数据层。读写按主题拆分，实时订阅另有 owner。两项运行日志字段缺后端承载。 后端缺口：运行日志设置 request_retention_days、persist_access_logs。 | 部分完成 |
| `frontend/src/api/admin/payment.ts` | `features/admin-orders/data/datasources/adminPaymentQueries.ts + adminPaymentActions.ts` | L 拆分 datasource（需接口逐项核对） | 未核对 |
| `frontend/src/api/admin/plugins.ts` | `features/admin-plugins/data/datasources/adminPluginsDatasource.ts` | L 拆分 datasource（需接口逐项核对） | 未核对 |
| `frontend/src/api/admin/promo.ts` | `features/admin-promo/data/datasources/adminPromoDatasource.ts` | W/L 行数 75/75；逐行未变 74；仅 import 路径差异。 | 完成 |
| `frontend/src/api/admin/proxies.ts` | `features/admin-proxies/data/datasources/adminProxiesDatasource.ts` | L 拆分 datasource（需接口逐项核对） | 未核对 |
| `frontend/src/api/admin/redeem.ts` | `features/admin-redeem/data/datasources/adminRedeemDatasource.ts` | L 拆分 datasource（需接口逐项核对） | 未核对 |
| `frontend/src/api/admin/riskControl.ts` | `features/admin-risk-control/data/datasources/adminRiskControlDatasource.ts` | L 拆分 datasource（需接口逐项核对） | 未核对 |
| `frontend/src/api/admin/scheduledTests.ts` | `features/admin-accounts/data/datasources/scheduledTestsDatasource.ts` | W/L 行数 85/85；逐行未变 84；仅 import 路径差异。 | 完成 |
| `frontend/src/api/admin/settings.ts` | `features/admin-settings/data/datasources/adminSettingsQueries.ts + adminSettingsActions.ts` | L 拆分 datasource（需接口逐项核对） | 未核对 |
| `frontend/src/api/admin/subscriptions.ts` | `features/admin-subscriptions/data/datasources/adminSubscriptionsDatasource.ts` | 已逐行比对 W，仅 client 导入路径、注释有差异。 | 完成 |
| `frontend/src/api/admin/system.ts` | `features/admin-settings/data/datasources/systemDatasource.ts` | L 拆分 datasource（需接口逐项核对） | 未核对 |
| `frontend/src/api/admin/tlsFingerprintProfile.ts` | `features/admin-settings/data/datasources/tlsFingerprintProfileDatasource.ts` | W/L 行数 98/98；逐行未变 97；仅 import 路径差异。 | 完成 |
| `frontend/src/api/admin/usage.ts` | `features/admin-usage/data/datasources/usage.ts` | L 拆分 datasource（需接口逐项核对） | 未核对 |
| `frontend/src/api/admin/userAttributes.ts` | `features/admin-users/data/datasources/userAttributesDatasource.ts` | W/L 行数 131/131；逐行未变 130；仅 import 路径差异。 | 完成 |
| `frontend/src/api/admin/users.ts` | `features/admin-users/data/datasources/adminUsersDatasource.ts` | L 拆分 datasource（需接口逐项核对） | 未核对 |

## `components/admin`

| W 文件（328db26f4） | L 对应位置/计划位置 | 对照/适配备注 | G8 状态 |
| `frontend/src/components/admin/AdminComplianceDialog.vue` | `features/admin-settings/presentation/widgets/AdminComplianceDialog.vue` | L 同名候选（需差异核对） | 未核对 |
| `frontend/src/components/admin/BackupArchiveSettings.vue` | `features/admin-backup/presentation/widgets/BackupArchiveSettings.vue` | `048b8ca49` 完成归档设置。与 W 的差异仅有两处 import 路径，组件从系统设置的备份页签进入。 | 完成 |
| `frontend/src/components/admin/ErrorPassthroughRulesModal.vue` | `features/admin-settings/presentation/widgets/ErrorPassthroughRulesModal.vue` | 计划：缺失 feature widget | 部分完成 |
| `frontend/src/components/admin/TLSFingerprintProfilesModal.vue` | `features/admin-settings/presentation/widgets/TLSFingerprintProfilesModal.vue` | 计划：缺失 feature widget | 部分完成 |
| `frontend/src/components/admin/__tests__/ErrorPassthroughRulesModal.toggle.spec.ts` | `features/admin-settings/__tests__/ErrorPassthroughRulesModal.toggle.spec.ts` | 计划：按 feature owner 移植 spec | 部分完成 |
| `frontend/src/components/admin/account/AccountActionMenu.vue` | `features/admin-accounts/presentation/widgets/AccountActionMenu.vue` | L 同名候选（需差异核对） | 未核对 |
| `frontend/src/components/admin/account/AccountBulkActionsBar.vue` | `features/admin-accounts/presentation/widgets/AccountBulkActionsBar.vue` | L 同名候选（需差异核对） | 未核对 |
| `frontend/src/components/admin/account/AccountStatsModal.vue` | `features/admin-accounts/presentation/widgets/AdminAccountStatsDialog.vue` | L 等价组件；需按 W 行为核对 | 未核对 |
| `frontend/src/components/admin/account/AccountTableActions.vue` | `features/admin-accounts/presentation/widgets/AccountTableActions.vue` | W/L 行数 22/22；逐行未变 21；仅 import 路径差异。 | 完成 |
| `frontend/src/components/admin/account/AccountTableFilters.vue` | `features/admin-accounts/presentation/widgets/AccountTableFilters.vue` | L 同名候选（需差异核对） | 未核对 |
| `frontend/src/components/admin/account/AccountTestModal.vue` | `features/admin-accounts/presentation/widgets/AdminAccountTestDialog.vue` | L 等价组件；需按 W 行为核对 | 未核对 |
| `frontend/src/components/admin/account/ImportDataModal.vue` | `features/admin-accounts/presentation/widgets/ImportDataDialog.vue` | L 等价组件；需按 W 行为核对 | 未核对 |
| `frontend/src/components/admin/account/ReAuthAccountModal.vue` | `features/admin-accounts/presentation/widgets/AdminReAuthAccountDialog.vue` | L 等价组件；需按 W 行为核对 | 未核对 |
| `frontend/src/components/admin/account/ScheduledTestsPanel.vue` | `features/admin-accounts/presentation/widgets/ScheduledTestsPanel.vue` | L 同名候选（需差异核对） | 未核对 |
| `frontend/src/components/admin/account/__tests__/AccountActionMenu.position.spec.ts` | `features/admin-accounts/__tests__/AccountActionMenu.position.spec.ts` | W/L 行数 152/152；逐行未变 151；仅 import 路径差异。 | 完成 |
| `frontend/src/components/admin/account/__tests__/AccountActionMenu.spark_shadow.spec.ts` | `features/admin-accounts/__tests__/AccountActionMenu.spark_shadow.spec.ts` | 已定位 L 对应 spec 候选；需测试覆盖逐项核对 | 未核对 |
| `frontend/src/components/admin/account/__tests__/AccountBulkActionsBar.spec.ts` | `features/admin-accounts/__tests__/AccountBulkActionsBar.spec.ts` | 已定位 L 对应 spec 候选；需测试覆盖逐项核对 | 未核对 |
| `frontend/src/components/admin/account/__tests__/AccountTestModal.spec.ts` | `features/admin-accounts/__tests__/AdminAccountTestDialog.spec.ts` | 已定位 L 对应 spec 候选；需测试覆盖逐项核对 | 未核对 |
| `frontend/src/components/admin/account/__tests__/ReAuthAccountModal.grok.spec.ts` | `features/admin-accounts/__tests__/ReAuthAccountModal.grok.spec.ts` | 已定位 L 对应 spec 候选；需测试覆盖逐项核对 | 未核对 |
| `frontend/src/components/admin/account/__tests__/ScheduledTestsPanel.results.spec.ts` | `features/admin-accounts/__tests__/ScheduledTestsPanel.results.spec.ts` | 已定位 L 对应 spec 候选；需测试覆盖逐项核对 | 未核对 |
| `frontend/src/components/admin/announcements/AnnouncementReadStatusDialog.vue` | `features/announcements/presentation/widgets/AnnouncementReadStatusDialog.vue` | L 同名候选（需差异核对） | 未核对 |
| `frontend/src/components/admin/announcements/AnnouncementTargetingEditor.vue` | `features/announcements/presentation/widgets/AnnouncementTargetingEditor.vue` | W/L 行数 408/408；逐行未变 405；仅 import 路径差异。 | 完成 |
| `frontend/src/components/admin/announcements/__tests__/AnnouncementReadStatusDialog.spec.ts` | `features/announcements/__tests__/AnnouncementReadStatusDialog.spec.ts` | L 已有同名 spec（需核对覆盖） | 未核对 |
| `frontend/src/components/admin/channel/IntervalRow.vue` | `features/admin-channels/presentation/widgets/IntervalRow.vue` | L 同名候选（需差异核对） | 未核对 |
| `frontend/src/components/admin/channel/ModelTagInput.vue` | `features/admin-channels/presentation/widgets/ModelTagInput.vue` | L 同名候选（需差异核对） | 未核对 |
| `frontend/src/components/admin/channel/PricingEntryCard.vue` | `features/admin-channels/presentation/widgets/PricingEntryCard.vue` | L 同名候选（需差异核对） | 未核对 |
| `frontend/src/components/admin/channel/TimePricingSection.vue` | `features/admin-channels/presentation/widgets/TimePricingSection.vue` | L 同名候选（需差异核对） | 未核对 |
| `frontend/src/components/admin/channel/__tests__/IntervalRow.spec.ts` | `features/admin-channels/__tests__/IntervalRow.spec.ts` | W 区间 token 边界 spec 已移植到 admin-channels，科学计数法/数值/空值覆盖。 | 完成 |
| `frontend/src/components/admin/channel/__tests__/ModelTagInput.keyboard.spec.ts` | `features/admin-channels/__tests__/ModelTagInput.keyboard.spec.ts` | L 已有同名 spec（需核对覆盖） | 未核对 |
| `frontend/src/components/admin/channel/__tests__/PricingEntryCard.modelDefaultPrice.spec.ts` | `features/admin-channels/presentation/widgets/__tests__/PricingEntryCard.modelDefaultPrice.spec.ts` | L 已有同名 spec（需核对覆盖） | 未核对 |
| `frontend/src/components/admin/channel/__tests__/PricingEntryCard.timePricing.spec.ts` | `features/admin-channels/presentation/widgets/__tests__/PricingEntryCard.timePricing.spec.ts` | L 已有同名 spec（需核对覆盖） | 未核对 |
| `frontend/src/components/admin/channel/__tests__/TimePricingSection.spec.ts` | `features/admin-channels/presentation/widgets/__tests__/TimePricingSection.spec.ts` | W/L 行数 206/206；逐行未变 205；仅 import 路径差异。 | 完成 |
| `frontend/src/components/admin/channel/__tests__/types.spec.ts` | `features/admin-channels/__tests__/types.spec.ts` | L 已有同名 spec（需核对覆盖） | 未核对 |
| `frontend/src/components/admin/channel/types.ts` | `features/admin-channels/presentation/widgets/types.ts` | 计划：缺失 feature widget | 部分完成 |
| `frontend/src/components/admin/group/CodexManifestAccountsField.vue` | `features/admin-groups/presentation/widgets/CodexManifestAccountsField.vue` | 跳过：分组 pinned manifest 配置 CRUD/schema 未落入基点 | 跳过 |
| `frontend/src/components/admin/group/GroupI18nField.vue` | `features/admin-groups/presentation/widgets/GroupI18nField.vue` | W/L 行数 179/179；逐行未变 176；仅 import 路径差异。 | 完成 |
| `frontend/src/components/admin/group/GroupRPMOverridesModal.vue` | `features/admin-groups/presentation/widgets/GroupRPMOverridesDialog.vue` | L Dialog 为架构命名适配；已核对分组归属、迟到请求、失败抑制、切换和卸载行为。 | 完成 |
| `frontend/src/components/admin/group/GroupRateMultipliersModal.vue` | `features/admin-groups/presentation/widgets/GroupRateMultipliersDialog.vue` | L 等价组件；仅 Modal/Dialog 命名差异，需核对行为 | 未核对 |
| `frontend/src/components/admin/group/ReasoningEffortPolicyFields.vue` | `features/admin-groups/presentation/widgets/ReasoningEffortPolicyFields.vue` | 已核对 W pairs 模型与 L 扁平映射模型的等价协议语义；none/source、deny/target、范围及新增行有 spec。 | 完成 |
| `frontend/src/components/admin/group/__tests__/CodexManifestAccountsField.spec.ts` | `features/admin-groups/__tests__/CodexManifestAccountsField.spec.ts` | 计划：按 feature owner 移植 spec | 跳过 |
| `frontend/src/components/admin/group/__tests__/GroupI18nField.spec.ts` | `features/admin-groups/__tests__/GroupI18nField.spec.ts` | W spec 已移植并覆盖语言切换、默认内容、保留同语言字段、焦点与外部关闭。 | 完成 |
| `frontend/src/components/admin/group/__tests__/GroupModal.cleanup.spec.ts` | `features/admin-groups/__tests__/GroupModal.cleanup.spec.ts` | 计划：按 feature owner 移植 spec | 部分完成 |
| `frontend/src/components/admin/group/__tests__/GroupRPMOverridesModal.edit.spec.ts` | `features/admin-groups/__tests__/GroupRPMOverridesModal.edit.spec.ts` | 计划：按 feature owner 移植 spec | 部分完成 |
| `frontend/src/components/admin/group/__tests__/GroupRPMOverridesModal.requests.spec.ts` | `features/admin-groups/__tests__/GroupRPMOverridesModal.requests.spec.ts` | W 请求竞态 spec 已移植到 L Dialog owner，5 tests 通过。 | 完成 |
| `frontend/src/components/admin/group/__tests__/GroupRPMOverridesModal.spec.ts` | `features/admin-groups/__tests__/GroupRPMOverridesModal.spec.ts` | 计划：按 feature owner 移植 spec | 部分完成 |
| `frontend/src/components/admin/group/__tests__/GroupRateMultipliersModal.edit.spec.ts` | `features/admin-groups/__tests__/GroupRateMultipliersModal.edit.spec.ts` | 计划：按 feature owner 移植 spec | 部分完成 |
| `frontend/src/components/admin/group/__tests__/GroupRateMultipliersModal.requests.spec.ts` | `features/admin-groups/__tests__/GroupRateMultipliersModal.requests.spec.ts` | 计划：按 feature owner 移植 spec | 部分完成 |
| `frontend/src/components/admin/group/__tests__/GroupRateMultipliersModal.spec.ts` | `features/admin-groups/__tests__/GroupRateMultipliersModal.spec.ts` | 计划：按 feature owner 移植 spec | 部分完成 |
| `frontend/src/components/admin/group/__tests__/ReasoningEffortPolicyFields.spec.ts` | `features/admin-groups/__tests__/ReasoningEffortPolicyFields.spec.ts` | W 行为 spec 已按 L 协议适配，3 tests 通过。 | 完成 |
| `frontend/src/components/admin/monitor/MonitorActionsCell.spec.ts` | `features/admin-channel-monitor/__tests__/MonitorActionsCell.spec.ts` | L 同名候选（需差异核对） | 未核对 |
| `frontend/src/components/admin/monitor/MonitorActionsCell.vue` | `features/admin-channel-monitor/presentation/widgets/MonitorActionsCell.vue` | L 同名候选（需差异核对） | 未核对 |
| `frontend/src/components/admin/monitor/MonitorAdvancedRequestConfig.vue` | `features/admin-channel-monitor/presentation/widgets/MonitorAdvancedRequestConfig.vue` | L 同名候选（需差异核对） | 未核对 |
| `frontend/src/components/admin/monitor/MonitorFiltersBar.vue` | `features/admin-channel-monitor/presentation/widgets/MonitorFiltersBar.vue` | L 同名候选（需差异核对） | 未核对 |
| `frontend/src/components/admin/monitor/MonitorFormDialog.vue` | `features/admin-channel-monitor/presentation/widgets/MonitorFormDialog.vue` | L 同名候选（需差异核对） | 未核对 |
| `frontend/src/components/admin/monitor/MonitorKeyPickerDialog.vue` | `features/admin-channel-monitor/presentation/widgets/MonitorKeyPickerDialog.vue` | L 同名候选（需差异核对） | 未核对 |
| `frontend/src/components/admin/monitor/MonitorPrimaryModelCell.vue` | `features/admin-channel-monitor/presentation/widgets/MonitorPrimaryModelCell.vue` | L 同名候选（需差异核对） | 未核对 |
| `frontend/src/components/admin/monitor/MonitorRunResultDialog.vue` | `features/admin-channel-monitor/presentation/widgets/MonitorRunResultDialog.vue` | L 同名候选（需差异核对） | 未核对 |
| `frontend/src/components/admin/monitor/MonitorTemplateApplyPickerDialog.vue` | `features/admin-channel-monitor/presentation/widgets/MonitorTemplateApplyPickerDialog.vue` | L 同名候选（需差异核对） | 未核对 |
| `frontend/src/components/admin/monitor/MonitorTemplateManagerDialog.vue` | `features/admin-channel-monitor/presentation/widgets/MonitorTemplateManagerDialog.vue` | L 同名候选（需差异核对） | 未核对 |
| `frontend/src/components/admin/monitor/__tests__/MonitorPrimaryModelCell.spec.ts` | `features/admin-channel-monitor/__tests__/MonitorPrimaryModelCell.spec.ts` | 计划：按 feature owner 移植 spec | 部分完成 |
| `frontend/src/components/admin/monitor/__tests__/MonitorTemplateApplyPickerDialog.spec.ts` | `features/admin-channel-monitor/__tests__/MonitorTemplateApplyPickerDialog.spec.ts` | 计划：按 feature owner 移植 spec | 部分完成 |
| `frontend/src/components/admin/monitor/__tests__/MonitorTemplateManagerDialog.requests.spec.ts` | `features/admin-channel-monitor/presentation/widgets/__tests__/MonitorTemplateManagerDialog.requests.spec.ts` | L 已有同名 spec（需核对覆盖） | 未核对 |
| `frontend/src/components/admin/payment/AdminOrderDetail.vue` | `features/admin-orders/presentation/widgets/AdminOrderDetail.vue` | L 同名候选（需差异核对） | 未核对 |
| `frontend/src/components/admin/payment/AdminOrderTable.vue` | `features/admin-orders/presentation/widgets/AdminOrderTable.vue` | L 同名候选（需差异核对） | 未核对 |
| `frontend/src/components/admin/payment/AdminRefundDialog.vue` | `features/admin-orders/presentation/widgets/AdminRefundDialog.vue` | L 同名候选（需差异核对） | 未核对 |
| `frontend/src/components/admin/payment/DailyRevenueChart.vue` | `features/admin-orders/presentation/widgets/DailyRevenueChart.vue` | L 同名候选（需差异核对） | 未核对 |
| `frontend/src/components/admin/payment/OrderStatsCards.vue` | `features/admin-orders/presentation/widgets/OrderStatsCards.vue` | L 同名候选（需差异核对） | 未核对 |
| `frontend/src/components/admin/payment/PaymentMethodChart.vue` | `features/admin-orders/presentation/widgets/PaymentMethodChart.vue` | L 同名候选（需差异核对） | 未核对 |
| `frontend/src/components/admin/payment/TopUsersLeaderboard.vue` | `features/admin-orders/presentation/widgets/TopUsersLeaderboard.vue` | W/L 行数 68/68；逐行未变 67；仅 import 路径差异。 | 完成 |
| `frontend/src/components/admin/payment/__tests__/AdminRefundDialog.balance.spec.ts` | `features/admin-orders/__tests__/AdminRefundDialog.balance.spec.ts` | W 余额告警 spec 已移植到 admin-orders，4 tests 通过。 | 完成 |
| `frontend/src/components/admin/payment/__tests__/orderCurrencyDisplay.spec.ts` | `features/admin-orders/__tests__/orderCurrencyDisplay.spec.ts` | W/L 行数 153/153；逐行未变 148；仅 import 路径差异。 | 完成 |
| `frontend/src/components/admin/proxy/ImportDataModal.vue` | `features/admin-proxies/presentation/widgets/ImportDataDialog.vue` | L 等价组件；仅 Modal/Dialog 命名差异，需核对行为 | 未核对 |
| `frontend/src/components/admin/settings/AdminAccessKeysSettings.vue` | `features/admin-settings/presentation/widgets/settings-tabs/SettingsAdminAccessKeysPanel.vue` | L 等价设置面板；需核对 W 操作覆盖 | 未核对 |
| `frontend/src/components/admin/settings/RechargeBonusTierEditor.vue` | `features/admin-settings/presentation/widgets/RechargeBonusTierEditor.vue` | L 同名候选（需差异核对） | 未核对 |
| `frontend/src/components/admin/settings/RegistrationEmailBlacklistEditor.vue` | `features/admin-settings/presentation/widgets/RegistrationEmailBlacklistEditor.vue` | L 同名候选（需差异核对） | 未核对 |
| `frontend/src/components/admin/settings/__tests__/AdminAccessKeysSettings.i18n.spec.ts` | `features/admin-settings/__tests__/AdminAccessKeysSettings.i18n.spec.ts` | 计划：按 feature owner 移植 spec | 部分完成 |
| `frontend/src/components/admin/settings/__tests__/AdminAccessKeysSettings.spec.ts` | `features/admin-settings/__tests__/AdminAccessKeysSettings.spec.ts` | 计划：按 feature owner 移植 spec | 部分完成 |
| `frontend/src/components/admin/settings/__tests__/RegistrationEmailBlacklistEditor.spec.ts` | `features/admin-settings/__tests__/RegistrationEmailBlacklistEditor.spec.ts` | L 已有同名 spec（需核对覆盖） | 未核对 |
| `frontend/src/components/admin/subscription/BulkSubscriptionActionDialog.vue` | `features/admin-subscriptions/presentation/widgets/BulkSubscriptionActionDialog.vue` | W 确认、有效期和额度校验、部分结果、超时幂等重试由本地对话框与操作模块负责。 | 完成 |
| `frontend/src/components/admin/subscription/__tests__/BulkSubscriptionActionDialog.spec.ts` | `features/admin-subscriptions/__tests__/BulkSubscriptionActionDialog.spec.ts` | 确认与失败重试等对话框场景，20 个测试通过。 | 完成 |
| `frontend/src/components/admin/subscription/__tests__/bulkSubscriptionOperation.spec.ts` | `features/admin-subscriptions/__tests__/bulkSubscriptionOperation.spec.ts` | W 操作键测试只更换导入路径，3 个用例均通过 | 完成 |
| `frontend/src/components/admin/subscription/bulkSubscriptionOperation.ts` | `features/admin-subscriptions/presentation/widgets/bulkSubscriptionOperation.ts` | 与 W 仅导入路径不同，幂等键按管理员及规范化请求隔离 | 完成 |
| `frontend/src/components/admin/usage/UsageCleanupDialog.vue` | `features/admin-usage/presentation/widgets/UsageCleanupDialog.vue` | L 同名候选（需差异核对） | 未核对 |
| `frontend/src/components/admin/usage/UsageExportProgress.vue` | `features/admin-usage/presentation/widgets/UsageExportProgress.vue` | W/L 行数 16/16；逐行未变 15；仅 import 路径差异。 | 完成 |
| `frontend/src/components/admin/usage/UsageFilters.vue` | `features/admin-usage/presentation/widgets/UsageFilters.vue` | L 同名候选（需差异核对） | 未核对 |
| `frontend/src/components/admin/usage/UsageStatsCards.vue` | `features/admin-usage/presentation/widgets/UsageStatsCards.vue` | L 同名候选（需差异核对） | 未核对 |
| `frontend/src/components/admin/usage/UsageTable.vue` | `features/admin-usage/presentation/widgets/UsageTable.vue` | L 同名候选（需差异核对） | 未核对 |
| `frontend/src/components/admin/usage/UserTokenRanking.vue` | `features/admin-usage/presentation/widgets/UserTokenRanking.vue` | W/L 行数 172/172；逐行未变 168；仅 import 路径差异。 | 完成 |
| `frontend/src/components/admin/usage/__tests__/UsageCleanupDialog.spec.ts` | `features/admin-usage/presentation/widgets/__tests__/UsageCleanupDialog.spec.ts` | L 已有同名 spec（需核对覆盖） | 未核对 |
| `frontend/src/components/admin/usage/__tests__/UsageFilters.spec.ts` | `features/admin-usage/__tests__/UsageFilters.spec.ts` | L 已有同名 spec（需核对覆盖） | 未核对 |
| `frontend/src/components/admin/usage/__tests__/UsageStatsCards.spec.ts` | `features/admin-usage/__tests__/UsageStatsCards.spec.ts` | L 已有同名 spec（需核对覆盖） | 未核对 |
| `frontend/src/components/admin/usage/__tests__/UsageTable.spec.ts` | `features/admin-usage/__tests__/UsageTable.spec.ts` | L 已有同名 spec（需核对覆盖） | 未核对 |
| `frontend/src/components/admin/usage/__tests__/UserTokenRanking.spec.ts` | `features/admin-usage/__tests__/UserTokenRanking.spec.ts` | L 已有同名 spec（需核对覆盖） | 未核对 |
| `frontend/src/components/admin/user/BulkEditUserModal.vue` | `features/admin-users/presentation/widgets/BulkEditUserDialog.vue` | L 等价组件；仅 Modal/Dialog 命名差异 | 未核对 |
| `frontend/src/components/admin/user/GroupReplaceModal.vue` | `features/admin-users/presentation/widgets/GroupReplaceDialog.vue` | L 等价组件；仅 Modal/Dialog 命名差异 | 未核对 |
| `frontend/src/components/admin/user/UserAllowedGroupsModal.vue` | `features/admin-users/presentation/widgets/UserAllowedGroupsDialog.vue` | L 等价组件；仅 Modal/Dialog 命名差异 | 未核对 |
| `frontend/src/components/admin/user/UserApiKeysModal.vue` | `features/admin-users/presentation/widgets/UserApiKeysDialog.vue` | L 等价组件；仅 Modal/Dialog 命名差异 | 未核对 |
| `frontend/src/components/admin/user/UserBalanceHistoryModal.vue` | `features/admin-users/presentation/widgets/UserBalanceHistoryDialog.vue` | L 等价组件；仅 Modal/Dialog 命名差异 | 未核对 |
| `frontend/src/components/admin/user/UserBalanceModal.vue` | `features/admin-users/presentation/widgets/UserBalanceDialog.vue` | L 等价组件；仅 Modal/Dialog 命名差异 | 未核对 |
| `frontend/src/components/admin/user/UserCreateModal.vue` | `features/admin-users/presentation/widgets/UserCreateDialog.vue` | L 等价组件；仅 Modal/Dialog 命名差异 | 未核对 |
| `frontend/src/components/admin/user/UserEditModal.vue` | `features/admin-users/presentation/widgets/UserEditDialog.vue` | L 等价组件；仅 Modal/Dialog 命名差异 | 未核对 |
| `frontend/src/components/admin/user/UserPlatformQuotaModal.vue` | `features/admin-users/presentation/widgets/UserPlatformQuotaDialog.vue` | L 等价组件；仅 Modal/Dialog 命名差异 | 未核对 |
| `frontend/src/components/admin/user/__tests__/BulkEditUserModal.spec.ts` | `features/admin-users/__tests__/BulkEditUserModal.spec.ts` | 已定位 L 对应 spec 候选；需测试覆盖逐项核对 | 未核对 |
| `frontend/src/components/admin/user/__tests__/GroupReplaceModal.spec.ts` | `features/admin-users/__tests__/GroupReplaceDialog.spec.ts` | 已定位 L 对应 spec 候选；需测试覆盖逐项核对 | 未核对 |
| `frontend/src/components/admin/user/__tests__/UserAllowedGroupsModal.spec.ts` | `features/admin-users/__tests__/UserAllowedGroupsDialog.spec.ts` | 已定位 L 对应 spec 候选；需测试覆盖逐项核对 | 未核对 |
| `frontend/src/components/admin/user/__tests__/UserApiKeysModal.spec.ts` | `features/admin-users/__tests__/UserApiKeysDialog.spec.ts` | 已定位 L 对应 spec 候选；需测试覆盖逐项核对 | 未核对 |
| `frontend/src/components/admin/user/__tests__/UserBalanceHistoryModal.spec.ts` | `features/admin-users/__tests__/UserBalanceHistoryDialog.spec.ts` | 已定位 L 对应 spec 候选；需测试覆盖逐项核对 | 未核对 |
| `frontend/src/components/admin/user/__tests__/UserBalanceModal.spec.ts` | `features/admin-users/__tests__/UserBalanceDialog.spec.ts` | 已定位 L 对应 spec 候选；需测试覆盖逐项核对 | 未核对 |
| `frontend/src/components/admin/user/__tests__/UserEditModal.spec.ts` | `features/admin-users/__tests__/UserEditDialog.spec.ts` | 已定位 L 对应 spec 候选；需测试覆盖逐项核对 | 未核对 |
| `frontend/src/components/admin/user/__tests__/UserPlatformQuotaModal.spec.ts` | `features/admin-users/__tests__/UserPlatformQuotaModal.spec.ts` | 已定位 L 对应 spec 候选；需测试覆盖逐项核对 | 未核对 |

## `F7 quota/referral supplemental`

| W 文件（328db26f4） | L 对应位置/计划位置 | 对照/适配备注 | G8 状态 |
| `frontend/src/api/__tests__/admin.accounts.opencodeGoUsage.spec.ts` | `features/admin-accounts/__tests__/admin.accounts.opencodeGoUsage.spec.ts` | 后端路由已在当前基线存在；L 用 supplementalAccountApis.spec.ts 覆盖请求参数、响应和错误契约。 | 完成 |
| `frontend/src/components/account/AccountQuotaInfo.vue` | `features/admin-accounts/presentation/widgets/AccountQuotaInfo.vue` | W/L 行数 198/198；逐行未变 198；逐行一致。 | 完成 |
| `frontend/src/components/account/CNProviderQuotaCell.vue` | `features/admin-accounts/presentation/widgets/CNProviderUsageCell.vue` | L 重命名等价候选（需核对行为） | 未核对 |
| `frontend/src/components/account/ClaudeResetCreditsCell.vue` | `features/admin-accounts/presentation/widgets/ClaudeResetCreditsCell.vue` | Claude reset API 已补齐，但对应完整 W UI 组件尚未迁移；当前不伪造 UI 完成。 | 部分完成 |
| `frontend/src/components/account/GrokQuotaProbeCell.vue` | `features/admin-accounts/presentation/widgets/GrokQuotaProbeCell.vue` | L 同名组件（需逐项差异核对） | 未核对 |
| `frontend/src/components/account/OpenAIQuotaResetCell.vue` | `features/admin-accounts/presentation/widgets/OpenAIQuotaResetCell.vue` | 账号用量列已有额度查询、窗口用量、重置卡次数与到期时间、确认后手动重置。阶段 8 待读取 `codex_auto_reset_credit_state`，在自动用卡开启且状态有效时展示 `checking`、`available`、`resetting`、`success`、`no_credit`、`failed` 的本地化标签，并按返回值显示 `trigger_window`、`checked_at`、`error_code`。 | 部分完成 |
| `frontend/src/components/account/OpenAIReferralCell.vue` | `features/admin-accounts/presentation/widgets/OpenAIReferralCell.vue` | 已嵌入账号额度卡，可刷新邀请资格和剩余名额，确认邮箱后经 `openAIReferralDatasource` 发送邀请。 | 完成 |
| `frontend/src/components/account/OpenCodeGoProtocolRulesEditor.vue` | `features/admin-accounts/presentation/widgets/OpenCodeProtocolRulesEditor.vue` | L 重命名等价候选（需核对行为） | 部分完成 |
| `frontend/src/components/account/OpenCodeGoUsageCell.vue` | `features/admin-accounts/presentation/widgets/OpenCodeGoUsageCell.vue` | OpenCode Go usage API 已补齐，但对应完整 W UI 组件尚未迁移；当前不伪造 UI 完成。 | 部分完成 |
| `frontend/src/components/account/QuotaBadge.vue` | `features/admin-accounts/presentation/widgets/QuotaBadge.vue` | W/L 行数 49/49；逐行未变 49；逐行一致。 | 完成 |
| `frontend/src/components/account/QuotaDimensionRow.vue` | `features/admin-accounts/presentation/widgets/QuotaDimensionRow.vue` | W/L 行数 126/126；逐行未变 125；仅 import 路径差异。 | 完成 |
| `frontend/src/components/account/QuotaLimitCard.vue` | `features/admin-accounts/presentation/widgets/QuotaLimitCard.vue` | W/L 行数 246/246；逐行未变 245；仅 import 路径差异。 | 完成 |
| `frontend/src/components/account/QuotaNotifyToggle.vue` | `features/admin-accounts/presentation/widgets/QuotaNotifyToggle.vue` | W/L 行数 54/54；逐行未变 53；仅 import 路径差异。 | 完成 |
| `frontend/src/components/account/__tests__/CNProviderQuotaCell.spec.ts` | `features/admin-accounts/presentation/widgets/__tests__/CNProviderQuotaCell.spec.ts` | 计划/缺失 spec | 未核对 |
| `frontend/src/components/account/__tests__/ClaudeResetCreditsCell.spec.ts` | `features/admin-accounts/presentation/widgets/__tests__/ClaudeResetCreditsCell.spec.ts` | 计划/缺失 spec | 跳过 |
| `frontend/src/components/account/__tests__/GrokQuotaProbeCell.spec.ts` | `features/admin-accounts/__tests__/GrokQuotaProbeCell.spec.ts` | L 已有同名 spec（需核对） | 未核对 |
| `frontend/src/components/account/__tests__/OpenAIQuotaResetCell.spark_shadow.spec.ts` | `features/admin-accounts/__tests__/OpenAIQuotaResetCell.spark_shadow.spec.ts` | 已覆盖影子账号禁用手动重置、卡到期时间及缓存回显。阶段 8 待补六种自动用卡状态的展示、关闭开关时隐藏历史状态，以及不暴露卡 ID 的断言。 | 部分完成 |
| `frontend/src/components/account/__tests__/OpenAIReferralCell.spec.ts` | `features/admin-accounts/presentation/widgets/__tests__/OpenAIReferralCell.spec.ts` | L 已有同名 spec（需核对） | 完成 |
| `frontend/src/components/account/__tests__/OpenAIReferralCell.transport.spec.ts` | `features/admin-accounts/presentation/widgets/__tests__/OpenAIReferralCell.transport.spec.ts` | L 已有同名 spec（需核对） | 完成 |
| `frontend/src/components/account/__tests__/OpenCodeGoProtocolRulesEditor.spec.ts` | `features/admin-accounts/presentation/widgets/__tests__/OpenCodeGoProtocolRulesEditor.spec.ts` | 计划/缺失 spec | 部分完成 |
| `frontend/src/components/account/__tests__/OpenCodeGoUsageCell.spec.ts` | `features/admin-accounts/presentation/widgets/__tests__/OpenCodeGoUsageCell.spec.ts` | 计划/缺失 spec | 跳过 |
| `frontend/src/composables/useQuotaNotifyState.ts` | `features/admin-accounts/presentation/composables/useQuotaNotifyState.ts` | L 同名候选（需差异核对） | 未核对 |
| `frontend/src/types/openaiReferrals.ts` | `features/admin-accounts/data/dtos/openAIReferralDtos.ts` | W/L 行数 25/25；逐行未变 25；逐行一致。 | 完成 |
| `frontend/src/utils/accountQuota.ts` | `features/admin-accounts/presentation/accountQuota.ts` | L 已有同名语义 helper；类型签名按本地 AccountType 约定收敛 | 完成 |
