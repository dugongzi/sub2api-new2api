# 前端增量复核

本地基线 c0c7121fcd，检查点 c4f3d21caa 加本轮前端改动。对 N 冻结点 bf5be384a8 的九项逐条执行 `git diff --no-ext-diff --no-renames --binary --abbrev=10 SHA^1 SHA --`，原始字节 SHA-256 与 RESOLUTIONS.json 均匹配。表中只列前 12 位。订阅、密钥、设置、风控和模型广场在合并前已存在。

| N | 摘要 | 本次增量与边界 |
| --- | --- | --- |
| 62b9e6c257 | d728d903d322 | 订阅分配与历史筛选共用 UserSearchSelect。分配仍只查询当前用户，保留多选、上限和失败重试。新测试模拟旧请求晚到、取消、方向键选择、Enter 与 Escape。历史筛选仍能查已删除用户。见 ui-check-3.md 的配额、续期和重置证据。 |
| 0d41f2a1f2 | 9576830e3c5d | 补独立审核沙盒入口、单图选择、键盘标签切换、分组筛选批选、关键词防抖和失焦计数、保存前最新去重值、放弃修改及清空风险哈希二次确认。日志只接受最新请求。概览和记录不显示未保存的分组、引擎及模型过滤草稿。页面测试同时保留自动封禁联动及阈值校验。 |
| b67923d8c8 | 13962362f028 | 9c8649745b 的 riskControlEngineProfiles 按可写字段比较未选引擎，保留引擎切换和旧配置兼容。ModelRoutedProviderSetup.vue 的 PLATFORM_KEYS 显式列出 Command Code 与 Cline 文案，modelRoutedProvider、CNProviderUsageCell 和 EditAccountModal 验证模型标签、官方余额与自定义中转限制、Gemini 显式缓存开关及 TTL。文档组织沿用本站。 |
| d62d35075b | 039d758e2a9d | 对照来源 UseKeyDialog.cli.spec.ts，本站 UseKeyDialog.spec.ts 覆盖各平台 OpenCode 映射、Grok 多协议、Claude Fable、GPT-5.4 Mini、GPT-5.6 和 Terra。增补 GPT-6.2 Sol 的实际渲染档位。独立 Codex 鉴权卡片以本地内联布局实现，覆盖授权模式切换、重开和 WS 保持。另有 KeyEditorDialog、KeyGroupBindingsEditor 与模板测试。后端范围见 review271.md。 |
| b3ab8cccd7 | b4127b3bc351 | 对照原始差异，创建和编辑均将模型筛选标签放在横向开关容器之后，标签使用 min-w-0 与 break-words、复选框 shrink-0。创建、编辑和批量表单用例通过。未做移动真机截图。 |
| b0e0c3122d | 93efd9af5d66 | 设置导航、目录搜索、定位和延迟加载复跑通过。见 ui-check-3.md，保留站点现有卡片划分。未复制上游全部组件拆分。 |
| 433abb4614 | e6a130d898a6 | ModelPlazaWorkbench 和 KeyGroupBindingsEditor 复跑通过，覆盖渠道目录聚合、单组挂载、深链接与预选组。后端目录缓存和并发行为另验。 |
| 3808b10c3b | 1972a3e0dab0 | 继续使用本地目录选取和 gpt-6.1-sol 回退，来源固定 gpt-5.6-sol。保留该差异。后端分组统计不在本轮页面验证范围。 |
| 4ec5728811 | 0d43a29fd163 | 见 plaza-review-2.md、ui-more-proof.md 和 admin-scope-check.md。复测账号创建、编辑、批量操作、密钥、风控和设置导航，但不据此推定 165 个前端路径与全部授权组合已等价。 |

## 复验

在 frontend 使用已有依赖执行以下命令。

```sh
./node_modules/.bin/vitest.cmd run src/features/admin-risk-control src/features/admin-subscriptions src/features/keys src/features/admin-accounts/__tests__/modelRoutedProvider.spec.ts src/features/admin-accounts/__tests__/EditAccountModal.spec.ts src/features/admin-accounts/__tests__/geminiExplicitCache.spec.ts src/features/admin-accounts/__tests__/CNProviderUsageCell.spec.ts src/features/admin-accounts/__tests__/BulkEditAccountModal.spec.ts src/features/admin-accounts/__tests__/CreateAccountModal.spec.ts ModelPlazaWorkbench.spec.ts SettingsNavigationAndLazyLoad.spec.ts --maxWorkers=2
node --max-old-space-size=6144 node_modules/vue-tsc/bin/vue-tsc.js --noEmit
```

最后复跑 Test Files 42 passed (42)，Tests 491 passed (491)，Duration 38.72s。Node 打印 localStorage 实验性警告。改动的 Vue 与 TS 文件运行 eslint.cmd、整个前端 vue-tsc 及 git diff --check 均退出 0。仅运行本地测试，未连接真实供应商。
