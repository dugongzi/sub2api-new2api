# 订阅、模型广场与冻结文件复验

以 bf5be384a8 为来源，ffdd610c4d 为比对点。逐文件比较 git ls-tree -r 输出，以下全部目标文件的完整 blob ID 一致。表内显示前 12 位。下文按行为补充验证。

| N | blob | 本地位置 |
| --- | --- | --- |
| 2c15e62938 | f31cd2d76009 | backend/internal/infrastructure/repository/account_repo_lenovo_attribution_integration_test.go |
| bb1f3f4170 | 8bedd320cce3 | frontend/src/features/dashboard-user/__tests__/DashboardPage.spec.ts |
| bb1f3f4170 | 7d1479a10394 | frontend/src/features/dashboard-user/presentation/pages/DashboardPage.vue |
| c4ffff670b | 6ba933fd9549 | backend/internal/modules/payment/commerce_stats.go |
| 4d2652f7fa | c3544cdb9cd7 | backend/internal/shared/httpclient/pool.go |
| 4d2652f7fa | 22821b604182 | backend/internal/shared/urlvalidator/validator.go |
| 413da18d96 | cc29fd355d58 | frontend/src/common/widgets/data/SubscriptionQuotaBars.vue |
| 1e3156b737 | 7be4ff804b32 | frontend/src/features/admin-subscriptions/presentation/widgets/UserSearchSelect.vue |
| 57c76c3f9f | 7be4ff804b32 | frontend/src/features/admin-subscriptions/presentation/widgets/UserSearchSelect.vue |
| 49627beb73 | 70d4b4046250 | frontend/src/features/admin-subscriptions/presentation/widgets/AdjustSubscriptionModal.vue |
| 1df27f88e7 | 4fac9cb0c3bb | backend/internal/modules/securityaudit/prompt_inline_data.go |
| 1df27f88e7 | 0f0393038857 | backend/internal/modules/securityaudit/prompt_inline_data_test.go |
| 66eeb2145c | 8bec0ebec0cb | frontend/src/features/model-plaza/presentation/widgets/PlazaQuickConnectDrawer.vue |
| 34f4d89ec7 | 53578b0af5dd | frontend/src/features/model-plaza/presentation/utils/plazaHealth.ts |
| 935cfd7b32 | 4896196671a3 | backend/internal/modules/adminnotify/report.go |

## 运行证据

- 354134497b 在 frontend 执行 pnpm exec vitest run src/features/admin-subscriptions/__tests__/SubscriptionModals.spec.ts src/features/model-plaza/__tests__/plazaHealth.spec.ts，7 passed。34f4d89ec7 对相同组及忽略大小写的模型去重。1e3156b737、57c76c3f9f 检查新查询立即清空旧结果以及仅在下拉展开时消费 Escape。49627beb73 以固定时钟测试已过期订阅加七天。
- b22d37806b 在 frontend 执行 pnpm exec vitest run src/features/admin-subscriptions src/features/subscriptions --maxWorkers=3，16 文件 97 passed。89793cfc02 批量操作按选择状态过滤、保留部分失败并复用不确定结果的请求标识。0bb6a3b33b 在没有 randomUUID 时验证重试复用。8d0586fbe0 将三个窗口的翻译改为静态键。63e39d6b7b 和 1450b7f131 断言即将到期筛选的总数 23 及第二页请求，列表直接提供重置时间。后端见 [分页与事务](subscription-db-proof.md)。b125764e63、c5439489f7 验证外部导航后筛选和 currentSortKey、currentSortOrder 同步。bd79feeb53 覆盖支付或订阅禁用时隐藏购买和续订。
- ffdd610c4d 在 frontend 执行 pnpm exec vitest run src/features/model-plaza/__tests__/PlazaQuickConnectDrawer.spec.ts src/features/subscriptions/__tests__/SubscriptionQuotaBars.spec.ts，2 passed。66eeb2145c 断言健康候选排除订阅专用组并选择其余健康组。413da18d96 检查表格三种周期及失效窗口的公共语言键。首次测试缺少 createI18n 和已过期的窗口起点，补齐夹具后通过。以上三轮修改文件的 ESLint、pnpm run typecheck 退出 0。日志 ui-259、ui-260、ui-262。
- 8d57c1dcf6 的 pnpm --dir frontend exec vitest run --maxWorkers=4 通过 4481 项。bb1f3f4170 的 DashboardPage.spec.ts 七项含接近视口时加载、主动刷新时加载。
- 8d57c1dcf6 的 make test-backend 退出 0，golangci-lint 输出 0 issues.。899a8c205c 在 backend 执行 go test -tags=unit ./...、go test -tags=integration ./... 均退出 0，见 make-test-backend-254、unit-258、integration-full-257。2c15e62938 的归属测试清理使用独立 5 秒上下文，仓储 58.941s。c4ffff670b 仅商务统计格式化，payment 0.018s。935cfd7b32 改用格式化写入渠道报告，adminnotify 0.015s。1df27f88e7 包含混合大小写内联数据标识测试，securityaudit 0.412s。4d2652f7fa 固定传输最小 TLS 版本并向解析器传入有效上下文，httpclient 0.024s、urlvalidator 0.012s。

## 账号白名单与模型广场

61ae745e1e 的 make test-frontend 关键用例 350 passed，生产构建 1m 20s，pnpm --dir frontend exec vitest run --maxWorkers=3 结果 644 文件 4487 passed，见 front-269.log。动态键清单已由 8f4a847a52 修正。

- 97705d147、24d77b330、346a7dac0、7e75ee4b6 对应账号模型白名单，不影响分组的通配允许规则。ModelWhitelistSelector.spec.ts 17 项覆盖点击与回车拒绝、保留输入和更正后提交。中英文 accounts.ts 均提供 modelWildcardNotSupported。
- 65be27787 的 AccountActionMenu 有 refreshTokenHint，AccountsPage 按账号调用 createManualRefreshTracker。manualRefreshTracker.spec.ts 覆盖一分钟滚动边界、账号及页面隔离，1 passed。
- f2386f9b2 的 PlazaModelPricingTable.spec.ts 44 项通过，两个布局都检查 copyModelId 按钮与剪贴板收到的完整名称。
