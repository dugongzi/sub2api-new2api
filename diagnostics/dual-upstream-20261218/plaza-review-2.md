# 模型广场、密钥模板和风控页面二次复核

对 N 六项分别执行 `git diff --no-ext-diff --no-renames --binary --abbrev=10 <sha>^1 <sha> --`，原始字节 SHA-256 与 RESOLUTIONS.json 均相同。表中显示前 12 位。检查点 ca396d46cd，`git diff --name-only afaa22d1da HEAD -- frontend` 为空。复用 afaa22d1da 的 front-306.log，`pnpm --dir frontend exec vitest run --maxWorkers=3` 通过 644 文件、4496 项。本次未运行 Docker 或访问线上服务。

| N 来源 | 哈希前缀 | 前端证据和未覆盖范围 |
| --- | --- | --- |
| 433abb4614 | e6a130d898a6 | 来源 17 个前端路径本地均在。ModelPlazaWorkbench.spec.ts 的 12 项含来源新增 7 项，覆盖 compact 目录还原、20 组同名模型合并、混合币种与媒体倍率、服务端偏移时段、描述清洗、单分组挂载及深链接。KeyGroupBindingsEditor.spec.ts 的 8 项含预选非 Anthropic 分组时切换供应商。八项前端行为可确认，后端缓存失效、并发重建和目录体积需单独验证。 |
| 3808b10c3b | 1972a3e0dab0 | UseKeyDialog.spec.ts 20 项通过。第 405–421、458–463、526–539 行验证模型、百万上下文、goals 和按 API Key 模式添加图片头与开关。clientTemplatesResolver.spec.ts 4 项验证 Chatbox 默认 claude-sonnet-4-5。UseKeyDialog.vue 按目录选择，回退 gpt-6.1-sol，与来源固定 gpt-5.6-sol 不同。建议保留本地选择策略并明确差异，后端统计口径另查。 |
| 4ec5728811 | 0d43a29fd163 | 前端变更 165 个路径，143 个本地同名。adminAccessKeysPermissions 16 项、SettingsAdminAccessKeysPanel 6 项、EditAccountModal 85 项、BulkEditAccountModal 42 项通过。结合 ui-more-proof.md、admin-more-proof.md，仍缺跨页面交互与授权逐项对照。路径变化本身不能证明功能缺失。 |
| 0d41f2a1f2 | 9576830e3c5d | RiskControlPage 15 项、riskControlValidation 5 项、useRiskControlPolling 2 项、RiskControlExcludedAccountsSelector 2 项通过。RiskControlPage.vue 第 616、627、631 行的开关与封禁阈值、违规窗口输入没有禁用联动，页面也未找到 tablist。来源的批量分组、乱序日志和单文件沙盒交互仍需行为验证。 |
| b67923d8c8 | 13962362f028 | riskControlEngineProfiles 4 项验证默认值、深拷贝、阈值换算和非活动引擎空替换保护。RiskControlPage.vue 第 1199–1201 行兼容旧配置，但第 1297–1311 行遍历并写入两个引擎。来源 moderationEngineDrafts.ts 的 inactiveEnginePayload 仅在需要时携带备用引擎。CNProviderUsageCell 25 项、modelRoutedProvider 2 项和 geminiExplicitCache 5 项通过，仍不能证明专用面板和未编辑备用引擎的保存语义等价。 |
| 645c32ba98 | 4b595698c050 | 复核 ui-more-proof.md。EditAccountModal.grokUpstream 13 项、geminiExplicitCache 5 项、riskControlFormResolvers 3 项及 RiskControlPage 15 项通过。延用本地结构调整结论，未新增处置条目。 |

表内测试存在交叉，不能相加作为全量计数。只确认第一项的前端行为和最后一项已有结构适配，其他差异不据本轮日志标记完整。

## ca396d46cd 之后的风控修补

- 0d41f2a1f2 的自动封禁联动已修复。RiskControlPage.vue 关闭自动封禁时，同时禁用 cyber_policy 排除开关、封禁阈值和违规窗口，并显示已有中英文提示。重新开启保留原值。新增页面测试使用实际 Toggle 和两个数值输入，验证关闭和重开。
- b67923d8c8 的备用引擎保存已修复。riskControlEngineProfiles.ts 按可写请求字段比较备用引擎与已保存配置，旧版仅有顶层字段时从原引擎还原。仅编辑主配置、切换后撤销改动均省略备用引擎，已编辑的两个引擎仍分别发送各自阈值。页面测试覆盖这三种情况。保留本站在 engine_configs 内显式发送活动引擎的协议。
- frontend 下运行 `./node_modules/.bin/vitest.cmd run src/features/admin-risk-control/__tests__ --maxWorkers=2`，risk-recheck-2.log 记录 9 个文件、43 项通过，8.51 秒。首次 ESLint 检查提示页面 1507 行超过 1500 行上限，已将请求构造移至引擎配置模块。复跑 `./node_modules/.bin/eslint.cmd src/features/admin-risk-control/__tests__/RiskControlPage.spec.ts src/features/admin-risk-control/presentation/pages/RiskControlPage.vue src/features/admin-risk-control/presentation/composables/riskControlEngineProfiles.ts` 退出 0。未据此关闭上表其他待复核行为。
