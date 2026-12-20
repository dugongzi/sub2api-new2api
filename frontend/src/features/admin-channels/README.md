# Admin Channels

本 feature 管理渠道列表、渠道表单、平台模型映射和渠道级定价规则。

OpenAI 渠道的视频读取桥接采用继承、开启、关闭三态。`presentation/channelFormCodec.ts` 读取旧布尔配置和平台映射，保存时保留其他平台的覆盖值。

Token 定价区间不含下界、包含上界。区间外先用显式默认价，未配置时沿用基础价。分时倍率作用于本次费用。图片价留空时，默认将输出按零计价、输入按文本输入价计费。启用 `inherit_catalog_image_prices` 后，默认价和区间价中留空的图片价格都沿用目录价。

## 代码边界

- `presentation/pages/ChannelsPage.vue`：路由页状态、列表请求、对话框编排、校验、账号搜索和生命周期。
- `presentation/channelFormCodec.ts`：渠道表单与 API 结构的纯双向转换，以及账号统计定价规则的平台分发。
- `presentation/adminChannelSignals.ts`：价格单位、区间和模型模式等可复用信号处理。
- `presentation/widgets/`：渠道表单中的定价、模型和区间展示控件。
- `data/datasources/adminChannelsDatasource.ts`：渠道 HTTP 协议和请求入口。

`channelFormCodec.ts` 使用静态 feature-local import，继续归入管理渠道路由 chunk。它不拥有响应式状态、HTTP 请求、watcher、timer 或生命周期；转换时必须保持 API 字段、数组顺序、旧 `features_config` 字段兼容和既有读取语义。

## 验证

从 `frontend/` 执行：

```sh
pnpm exec vitest run src/features/admin-channels/__tests__
pnpm exec eslint src/features/admin-channels
pnpm run typecheck
```

Web Search 的 Anthropic、OpenAI、Command Code、OpenCode Go、MiniMax、Zhipu 平台开关由 codec 的同一集合决定；保存时写显式 true/false，未编辑和未来平台维度保留。后端只对该键按维度合并；其它特性仍遵守原整块替换语义。

## G8 接口缺口台账（37、61、180）

基线 `d3a147298` 的 `GET /admin/channels/pricing/sync-models?platform=…` 接受 `channel_handler.go` 中 `platformToLiteLLMProvider` 的 11 项平台。渠道编辑器按这 11 项显示同步按钮，点击后调用既有接口。手动定价仍覆盖本地渠道平台；已存的其他平台价格和映射由 `channelFormCodec` 回存。

缺口是运行时发现新平台及其定价同步能力。`domain.Platforms()` 属于 Go 进程内登记表，原渠道 HTTP 契约只返回所选平台的模型。按第 6 项“后端缺接口或字段的，不补”，动态发现记为缺口，前端支持清单随原同步接口的变更维护。W 的全局 `platform_catalog` 保持冻结。

回归用例 `__tests__/ChannelsPage.modelSync.spec.ts` 覆盖全部 14 个渠道平台的按钮状态，以及跨平台切换时的请求与结果归属。
