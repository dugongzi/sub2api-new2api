# N #229 账号新增与详情复核

冻结源 `bf5be384a8`。范围为管理账号新增、引导、模型选择、Antigravity 等级与编辑详情加载。

| 提交 | 本批处理 |
| --- | --- |
| `4ce3ba6a6e` | `CreateAccountWizard.vue` 先展示本地 15 个平台，包含 Ollama Cloud、Cline、TypeSafe。选定平台后才挂载表单。返回同一平台保留草稿，切换平台重新创建，关闭重开清空。保留创建成功的 ID 数组事件，使用本地 BaseDialog 和原 OAuth、凭据与策略逻辑。增加连接、OpenAI、调度标签和无效字段定位。中英文引导改为先选平台，再填名称和凭据，进入调度页。打开表单时延后自动引导，避免误把标签按钮当成提交。 |
| `4191f70218` | 表格和用量组件共用 `getAntigravityTier`，优先 paidTier，再取 currentTier。保留本地用量精度。 |
| `c3027a8e22` | 已有独立 OpenAI 默认目录。按渠道目录构建选项，使 gpt-reserve 可选，保留本地 gpt-6.3-astra 等 20 项及自定义选择，不设平台时仍显示完整目录。 |
| `6791aba82e` | 详情请求已存在，提取为 `useAccountDetail.ts`，列表与画布共用。保留 lite 列表、重复请求去重、过期结果丢弃、失败提示与重试，避免凭据写回列表或用简表数据打开编辑器。 |

本批仅覆盖上述功能。渠道编辑、共享抽屉样式、上游新增 OpenAI 策略和编辑页整体重构、模型广场及后端仓储改动不在这次验收范围。未做真实浏览器或外部授权验证。

## 验证

在 frontend 下执行。

- `pnpm.cmd exec vitest run src/features/admin-accounts src/core/services/__tests__/useOnboardingTour.spec.ts bodyScrollLock src/__tests__/dynamicLocaleMapping.spec.ts --maxWorkers=4` → Test Files 104 passed (104), Tests 1026 passed (1026)
- `pnpm.cmd run typecheck` → vue-tsc --noEmit，退出 0
- `pnpm.cmd exec eslint` 检查本批新增及修改的 TS/Vue 文件 → 退出 0

仓库根目录 `git diff --check -- frontend/src/core frontend/src/features/admin-accounts` 退出 0，README 有 CRLF 转换提示。Docker golang:1.27.5 运行 `make check-docs` → Documentation checks passed.

## 服务层专项

- 1384db6a05 全量 unit 发现 Messages 转 Chat 的 Ollama DeepSeek 和 GLM 两个输出上限回归，见 unit-92.log。30aff8e15a 在出站前调用账号上限处理，复跑 MessagesChatFallback|OllamaCloud.*MaxTokens|GetIntervalPricing 通过 0.111s，见 ollama-93.log。覆盖区间外顶层单价、显式零缓存写入及未覆盖输出价。
- cad6effd5e 从冻结 N 适配开发者前缀保留。CodexOAuthPreservesDeveloperPrefix|CodexOAuthTransform|CodexInstructions|CacheableDeveloper 在隔离快照通过 0.170s，见 prefix-94.log。
