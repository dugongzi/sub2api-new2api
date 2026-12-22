# Admin Risk Control

审核沙盒使用当前引擎草稿，每次最多一张图片。概览与记录面板展示已保存配置，日志只采用最近一次查询的响应。分组批量选择由 `RiskControlGroupScope.vue` 管理，关键词计数由 `RiskControlKeywords.vue` 防抖更新，保存时始终校验最新输入。

保存前通过 `riskControlValidation.ts` 校验各标签页，切换阈值预设只修改当前草稿。放弃修改会恢复已保存配置。状态轮询在页面不可见时暂停，回到前台立即刷新，上一轮未完成时跳过重复请求。图片读取由 `useModerationTestImages.ts` 管理。

风险控制 feature 负责审核配置、入口与边缘防护运行状态、命中记录和管理员解禁操作。

- `data/datasources/`: 风控配置、状态、日志和管理动作协议。
- `presentation/pages/`: 路由级加载、保存、日志刷新和轮询生命周期。
- `presentation/widgets/`: 运行概览、记录表格和输入详情展示。
- `presentation/composables/`: 轮询、表单归一化和选项解析。

页面是请求和状态 owner。记录 widget 只展示并上抛筛选、分页和解禁动作；resolver 必须保持旧配置缺失字段的默认值。入口页同时管理 Cloudflare 持久配置和运行健康：Token 输入只上送、保存后清空，后端只回传 `api_token_configured`。Cloudflare 可选择逐条 Access Rule 或按多个主机名维护多个 WAF Rule 分片；WAF 区展示后端缓存的 24 小时请求与拦截合计及逐主机明细，不在页面刷新时直连 Cloudflare。已配置且启用时默认只显示配置摘要，主配置和高级参数分两级按需展开。健康字段仍必须兼容旧后端缺失字段。扩展配置时同步检查 load/save 双向转换，并保持唯一的 15 秒状态轮询及卸载清理。

内容审核设置为 OpenAI 与 TypeSafe 两套独立草稿；无 `engine` 的旧响应按 OpenAI 处理。保存时分别提交各引擎配置，API Key 明文只随用户主动输入上送，响应仅含掩码和健康信息。TypeSafe 提示必须说明仅审文本、图片不上传，以及其 0.8 初始阈值尚未校准且不能等同 OpenAI 分数；日志详情展示实际审核引擎、模型、规则版本和跳过图片数，并兼容旧记录无元数据。

验证入口：

```sh
pnpm exec vitest run src/features/admin-risk-control
pnpm run typecheck
```
