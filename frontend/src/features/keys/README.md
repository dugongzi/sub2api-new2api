# API Keys

窄屏通过 `KeysMobileList.vue` 展示密钥卡片，与 `KeysTable.vue` 共用选择状态、托管密钥判定和操作回调。

API Key feature 负责密钥列表、创建编辑、用量刷新和客户端导入。

批量编辑只更新勾选字段。选择密钥分组会替换整个有序绑定列表，并清除原路由方案。首个分组为主分组，每个绑定可单独设置倍率上限。并发上限为非负整数，0 表示不限。部分失败时只重试未成功的密钥。

媒体工坊托管密钥按 Web 额度聚合展示，使用 `aggregated_key_ids` 汇总用量，不展示密钥或提供编辑、复制及批量修改入口。纯聚合规则位于 `presentation/managedWebKeys.ts`。

创建和编辑共用额度、并发上限、到期时间和 IP 限制。创建时如旧节点未保存并发上限，页面使用更新接口补写，并在失败时打开已创建密钥的编辑页。客户端弹窗按分组显示 CLI、GUI、IDE 和 SDK 配置，Claude Code 专用组和 TypeSafe 继续限制客户端选项。

CC Switch 导入按路由方案或所属分组解析平台。复合平台可选 Claude Code、Gemini CLI 和 Codex HTTP，OpenAI 可选 HTTP 或 WebSocket。

- `data/datasources/`: API Key CRUD、用量与待结算查询协议。
- `presentation/pages/`: 列表请求、用量小批次有界并发与失败批次的单 Key 降级、5s/60s 刷新调度、visibility 和弹窗编排。
- `presentation/widgets/`: 表格、创建编辑器、可排序分组绑定、端点说明和使用说明。
- `presentation/resolvers/`: 客户端配置的纯序列化逻辑与 feature-private 静态模型目录。
- `presentation/keysPageContext.ts`: 表格与编辑器消费的有界类型契约。

`KeysPage.vue` 是请求、AbortController、localStorage、轮询和弹窗状态 owner。静态 widget 只消费 typed context，不自行加载数据。扩展字段时同步检查创建/编辑 payload、列偏好版本和 pending usage 刷新条件。

API Key 的 `group_bindings` 是有序路由候选，`group_id` 始终镜像第一项以兼容旧客户端。`KeyGroupBindingsEditor.vue` 负责拖拽/上下移动、搜索添加和每组倍率保护上限；多绑定只允许同平台的标准计费分组，空倍率上限表示不限制。列表里的快速换组会替换第一项并保留仍兼容的后续候选。按分组排序使用第一绑定的名称，由后端在分页前完成；其他绑定次序不变。

验证入口：

```sh
pnpm exec vitest run src/features/keys
pnpm run typecheck
```

OpenAI Codex 导出默认使用 API Key 模式，启用实时搜索、原生图片工具并通过 `env_key` 读取密钥；旧版认证仍可手动选择。目录请求使用网关的 `/backend-api/codex/models`，可下载为本地 JSON，超过 1 MiB 自动切到文件模式。CC Switch 的 provider 配置由 `core/utils/codexAuthConfig.ts` 序列化；

OpenCode 原生 Anthropic 导出包含 Fable/Mythos 5.2 的 adaptive 与 effort variants，Antigravity 使用独立的已验证目录。新模型开放时序见 [升级边界](../../../../docs/UPSTREAM_SYNC_20261112.md)。

新建密钥弹窗打开时，KeysPage 通过 channel-monitor-user 入口读取当前用户可绑定分组的主动监控时间线，关闭时取消请求。状态仅用于展示，不参与分组筛选或提交。
