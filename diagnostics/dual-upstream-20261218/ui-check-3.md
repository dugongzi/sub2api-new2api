# 账号、分组与页面第三轮复核

对下表每条 N 来源执行 `git diff --no-ext-diff --no-renames --binary --abbrev=10 SHA^1 SHA --`，原始字节 SHA-256 均与 RESOLUTIONS.json 一致。表中列出前 12 位。账号筛选的有效来源为 `3b95559788`，仓库没有 `3a95559788`。

基准为 9c8649745b 的 front-317.log，`pnpm --dir frontend exec vitest run --maxWorkers=3` 共 644 文件、4498 项通过。后端历史证据取 7390b662fd 的 unit-proof-163.log，`go test -tags=unit -p 2 -count=1 -v ./...`。后续修改另列专项，未以旧全量结果验收新改动。

| N | SHA-256 | 实现与验证 |
| --- | --- | --- |
| b723a1eccb | 4d77abeba8e8 | b5161c1514 的选择器以 lite=1 和 projection=compact 请求精简行，accountSelection.ts 显式传参。TestAccountHandlerListLiteReturnsCompactRows 验证跳过小时统计、返回调度与组信息、ETag 304 及完整列表的独立 ETag。保留普通 lite 列表兼容，不把精简字段强制应用到旧客户端。 |
| f32180e414 | ba0fc630a7d1 | groupsReasoningEffort.spec.ts 20 项通过，覆盖 Anthropic 来源、拒绝目标、作用域与清理。后端 TestNormalizeMaxReasoningEffortForPlatform、TestWithOpenAIReasoningEffortPolicyForMessages、TestAnthropicReasoningEffortPolicyForConcreteAndCompositeTargets 和 TestCompositeCrossFamilyPoolMessagesAppliesReasoningEffortCapToAnthropic 通过。 |
| 62b9e6c257 | d728d903d322 | 47a098f819 等已接入 SubscriptionQuotaBars、SubscriptionProgressMini、独立查询和列设置、用户键盘搜索、过期续期及重置。管理员列表 4 项、用户用量链接 7 项、弹窗 5 项、批量操作 5 项、用户页 5 项和配额 6 项通过。分配仍用本地支持多选的 AssignSubscriptionDialog，未在该弹窗复用 N 的 UserSearchSelect，不能由筛选栏测试推出其键盘和取消行为相同。 |
| 3b95559788 | 9385bb558ffc | 4288868135 把修改透传模型筛选与修改自动透传分开，未勾选时省略筛选字段。勾选后可独立关闭，重新打开弹窗重置状态，切换到混合平台不提交隐藏选项。专项 47 项通过。 |
| b36cb244f3 | 46bf55944e61 | 渠道 Ultra Fast 定价页 4 项、默认价和时段各 5 项通过。TestChannelUltrafastPricingOverridesBothBillingPaths 与 TestConfiguredServiceTierMultiplier_PrefersUltrafastCard 通过，验证显式倍率、普通档位对照、计量与分层路径。迁移 296 已定位，未找到来源的旧卡升级及创建更新替换集成断言，保留数据库复核。 |
| ac666575f7 | a34fc3970c3b | 9aacad2fa6 的首页和路由 SEO、1ed25bda11 的 injectSiteSEOMeta 已接入。embed-79.log 中 `go test -tags=embed ./internal/transport/webassets -count=1` 返回 ok 0.159s，至 4288868135 该包仅 README 有变化。首页响应式 2 项通过。此次删除独立 KeyUsagePage 页脚写死的上游 GitHub 链接，文档入口依站点配置保留，新增回归。见下方 28 项。 |
| ff2d396fdc | d45556d069ea | HomePageLanding 7 项覆盖登录入口和已登录用户不写入推荐码。referralQuery 6 项覆盖参数优先级及回调路径。路由仅对未登录访客捕获，RegisterPage 主动清空后不从存储恢复，authStore 退出清理。注册页 9 项、认证状态 25 项通过。 |
| b0e0c3122d | 93efd9af5d66 | 25bdd7a71b 实装浮动 SettingsSectionMinimap、搜索、目录定位和按标签延迟加载。SettingsNavigationAndLazyLoad 10 项、SettingsPage 87 项通过。保留部分本地布局和测试组织，来源的注册、网关、站点等卡片与独立测试套件未全部拆分。 |
| 8cfb4881e0 | cab503323b4e | UsersPage 使用 useUsersColumnSettings、useUsersFilterPreferences、useUsersUsageSort。保留本站跨页排序与权限组筛选。UsersPage 16 项通过，见 review261b.md。 |
| 6f5a476db0 | df984ef84f65 | 24c68ed9e9 已连接 UsersTable、useUsersModals 和共享配额单元格，usersPageModularization 4 项和上行页面测试通过。 |
| d62d35075b | 039d758e2a9d | KeyEditorDialog 4 项、KeyGroupBindingsEditor 8 项、clientTemplatesResolver 4 项、keysDatasource 6 项、KeysPage 30 项和 UseKeyDialog 20 项为修改前基准。保留本站路由限制，来源独立 UseKeyCodexAuthCard 与 UseKeyDialog.cli.spec.ts 的覆盖仍需单独对照。79e45817b2 的改动晚于 front-317。 |
| 1e5c349a56 | 615404f7451c | channelCreationWizard 的夹具含 expose_response_model 和本站搜索配置，2 项通过。UsageStatsCards 4 项通过，覆盖缓存拆分数字与真实 Teleport 下焦点显示、失焦隐藏及卸载。该来源仅涉及测试。 |
| 2e9fd60612 | d6c156ca672c | 服务 README 已说明方舟取消、视频按量结算与 Gemini 缓存存储定价。账号 README 未完整记录来源的专用说明面板和编辑字段，保留文档差异，未按已实现处理。 |

## 新改动专项

在 frontend 使用本机现有依赖执行以下命令。bulk-ui3.log 的 47 项与 keyusage-ui3.log 的 28 项全部通过。两个 ESLint 命令退出 0，改动目录的 git diff --check 通过。

```sh
./node_modules/.bin/vitest.cmd run src/features/admin-accounts/__tests__/BulkEditAccountModal.spec.ts --maxWorkers=1
./node_modules/.bin/eslint.cmd src/features/admin-accounts/__tests__/BulkEditAccountModal.spec.ts src/features/admin-accounts/presentation/widgets/BulkEditRoutingPolicyFields.vue src/features/admin-accounts/presentation/widgets/BulkEditAccountDialog.vue src/features/admin-accounts/presentation/accountBulkUpdatePayload.ts src/features/admin-accounts/presentation/bulkEditAccountContext.ts
./node_modules/.bin/vitest.cmd run src/features/keys/__tests__/KeyUsagePage.spec.ts src/common/pages/__tests__/HomePageLanding.spec.ts src/core/routes/__tests__/seo.spec.ts src/core/utils/__tests__/referralQuery.spec.ts --maxWorkers=2
./node_modules/.bin/eslint.cmd src/features/keys/__tests__/KeyUsagePage.spec.ts src/features/keys/presentation/pages/KeyUsagePage.vue
```
