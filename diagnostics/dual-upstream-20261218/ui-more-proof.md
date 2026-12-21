# N 管理界面与移动卡片复核

冻结 N 为 bf5be384a8，本地对照 e07dcbdb6f。逐个来源执行 `git diff --no-ext-diff --no-renames --binary --abbrev=10 <sha>^1 <sha> --`，对原始输出计算 SHA256，六项完整值均与 RESOLUTIONS.json 一致。表中只显示前 14 位。此前 review-ui-final.md、review-account-inspector.md 的实施范围沿用，以下补充交叉验证和后续变更。

| N | 净差异 | 实现与验收边界 |
| --- | --- | --- |
| 5a4f95abbf | d5bc409f00bf4c | 8563fa7d5a 侧栏与搜索、359ac3077f 商务概览、c90f0373c1 订阅开关、362bf7f157 账号向导。AppSidebar 16 项、AdminCommerceOverviewPage 2 项、StateDiagnosticsPage 2 项覆盖入口与大账号池分页。保留单数 subscription_enabled、站点计费模式和 compact 投影。feature-access 在全量记录中通过 20 项。 |
| ee3fc704d2 | 1ad8874700fc40 | e342d64bb2 的运营锚点与折叠、代理筛选工具栏、用量图表收起、分组操作菜单，OpsAnchorAndSections 2 项、ProxyToolbar 3 项。用量页保留压缩字段、时区和翻页重置，UsageFilters 在全量记录通过 5 项。 |
| 0358840d2d | 87d8c9ad95434a | 5a9db3511a 在 admin.go 注册 /status-summary，汇总独立于分页和状态，账号详情抽屉按最新点击加载并暂停刷新，底部批量栏沿用跨页选择。AccountsPage.lite 19 项、AccountInspectorDrawer 2 项、AccountStatusSummaryBar 2 项、AccountViewSettingsPopover 1 项。运营预设保留本地常用列，未照搬控制器文件划分。 |
| e80de4ea2b | 2fdd6f12901675 | e342d64bb2 增加订单、密钥、错误记录移动卡片，保留桌面表格和托管密钥只读限制。OrderTable 4 项、KeysTable 6 项、UserErrorRequestsTable 2 项。 |
| 645c32ba98 | 4b595698c050fc | 结构调整按本地拆分吸收。Grok OAuth 缓存仅未设置或为 true 时启用，EditAccountDialog 保留内联判断。Gemini 按凭据回显，accountEditUpdatePayload 按平台和非官方地址限制提交并保留 TTL。风控状态样式在 useRiskControlStatusFormat 和 RiskControlRuntimeCards 内。EditAccountModal.grokUpstream 13 项、geminiExplicitCache 5 项、RiskControlPage 15 项。未按 N 文件名或行数重排。 |
| 4ec5728811 | 0d43a29fd16312 | 跨域复核。早期报告中管理密钥缺口后来由 7ed6744234、395a19e3cd 处理。adminAccessKeysPermissions 16 项覆盖 policy.full_access 确认、规则与全局权限、切回受限策略，保留本地 policy.rules 协议。9bae879214 批量并发上限见 admin-more-proof.md，兑换页见 redemption-proof.md。channel_handler.go 返回 cache_write_1h_price、cache_write_12h_price，content_moderation_handler.go 向服务传入 Engine 和 EngineConfigs。全量记录另含 BackupPage 15 项、UserPlatformQuotaModal 19 项、BulkEditKeysDialog 14 项。该项只证明列出的行为，未逐一核验 169 个文件的全部交互或管理密钥服务端鉴权。 |

## 复跑

在 frontend 执行，结果见 ui-more-local.log。

```sh
node node_modules/vitest/vitest.mjs run AppSidebar.spec AdminCommerceOverviewPage.spec StateDiagnosticsPage.spec OpsAnchorAndSections.spec ProxyToolbar.spec AccountInspectorDrawer.spec AccountStatusSummaryBar.spec AccountViewSettingsPopover.spec AccountsPage.lite.spec OrderTable.spec KeysTable.spec UserErrorRequestsTable.spec geminiExplicitCache.spec EditAccountModal.grokUpstream.spec RiskControlPage.spec adminAccessKeysPermissions.spec --maxWorkers=3
```

退出 0，Test Files 16 passed (16)，Tests 110 passed (110)，Duration 15.88s。Node 有 localStorage 实验特性提示。front-287.log 为 f322db3ac1 既有全量结果，Test Files 643 passed (643)，Tests 4489 passed (4489)。其后至 e07dcbdb6f 的前端提交涉及渠道、分组词条、设置导航与转发面板，本轮未把旧日志用作这些变更的验收。未测试真实浏览器布局、后端联调或真实支付。

## 用量快照和页面缓存

- 849aa593d4、e95e9eb748、1772430165。4aefbc6350 将 CNProviderUsageCell 加入关键测试。Gemini 刷新期间保留已有用量，国产账号新版本的同值快照取代手动值，窗口为空时清空。frontend 执行 `vitest run src/features/admin-accounts/__tests__/{AccountUsageCell,CNProviderUsageCell}.spec.ts --maxWorkers=2` 得到 2 文件 98 项通过，三文件 eslint 与 vue-tsc --noEmit 退出 0。
- f1394a1ab4。html_cache_headers.go 与来源仅注释不同，embed_on.go 调用相同策略。embed-79.log 及源码对照见 asset-more-proof.md。仅验证服务输出，未访问外部 CDN。
