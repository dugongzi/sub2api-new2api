# batch-06 冻结提交逐文件复核

`verdicts.csv` 第 42–49 行覆盖 8 个文件，原判为 6 个 `REAL_GAP`、2 个 `PARTIAL`。按下表所列文件的职责和生产调用复核，L 已覆盖 6 项，1 项缺少 WebSocket 前置检查，1 项为 Grok 观测目录的明确分叉。冻结版本的结论来自源码和测试断言。第 45 项另附当前工作树的定向回归结果。

| CSV 行 | W 文件 | 原判 | 本次生产能力结论 |
|---:|---|---|---|
| 42 | `backend/internal/service/openai_codex_tool_names.go` | REAL_GAP | 已覆盖。OAuth 工具改名及 HTTP、SSE、WS 回程还原均有调用 |
| 43 | `backend/internal/service/openai_gateway_grok_model_input.go` | PARTIAL | 已覆盖。历史输入清洗已进入请求转换链 |
| 44 | `backend/internal/handler/admin/scoped_admin_usage_response.go` | REAL_GAP | 已覆盖。管理用量列表按身份选择投影，测试粒度有差异 |
| 45 | `backend/internal/handler/openai_cyber_allowlist.go` | REAL_GAP | 部分覆盖。WS 后续轮次少一处前置检查 |
| 46 | `backend/internal/handler/seedance.go` | PARTIAL | 已覆盖。原生任务入口及按实际用量结算已接线 |
| 47 | `backend/internal/repository/account_repo_grok_models.go` | REAL_GAP | 明确分叉。L 使用 modelcatalog，W 的观测快照存储已冻结 |
| 48 | `backend/internal/repository/custom_admin_key_group_models.go` | REAL_GAP | 已覆盖。受限分组查询和事务内写入均已接线 |
| 49 | `backend/internal/repository/custom_proxy_options.go` | REAL_GAP | 已覆盖。分页投影及全池抽样均已接线 |

以下行号属于冻结的 Git 对象。W 为 `328db26f450edbdf9f8d4344a3ea903ac6396842`，L 为 `6b01de95f5894fdce268060df23d6544eca84774`。路径均在 `backend/internal/` 下。下文以 `S`、`H`、`R`、`T` 分别表示 service、handler、repository、server/routes。W 的目录为 `service/`、`handler/`、`repository/`、`server/routes/`，L 的目录为 `application/service/`、`transport/http/handler/`、`infrastructure/repository/`、`transport/http/server/routes/`。

## 42 · Codex 保留工具名

- **逐行**　W 与 L 的 `S/openai_codex_tool_names.go:1–483` 是同一 Git blob `94b7d8d39b8dd42c692393aa0e17676aa82190ee`。声明和引用统一改名，先检查别名冲突，再更新请求。反向映射区分 WS 会话与当前轮次，响应还原只处理工具协议节点。
- **生产**　W/L 的 `S/openai_codex_transform.go:283/269` 收集映射。L 的 `openai_gateway_forward.go:535–539`、`openai_gateway_chat_completions.go:315–319`、`openai_gateway_messages.go:292–296` 都处理冲突并保存映射。透传请求在 `openai_gateway_passthrough.go:220` 改名，SSE 和 JSON 分别在 `:2382/:2824` 还原。普通 Responses 回程见 `openai_gateway_response_handling.go:709,1737`。WS ingress 和透传均有首帧、会话映射和回程处理，见 `openai_ws_forwarder_ingress.go:374–378,651`、`openai_ws_v2_passthrough_adapter.go:770–774,1129,1158–1162`。W 对应透传点在 `:756,971,1015`。
- **测试**　两侧 `S/openai_codex_tool_names_test.go` 均断言冲突不修改输入、协议外数据和数值保真、WS 会话替换保留当前轮次、SSE 仅凭 event 行也能还原。L `:81–99` 的 OAuth 测试缺少 W 同例的 API key 负向断言，生产 WS 分支仍显式检查 `account.IsOpenAIOAuthLike()`。

## 43 · Grok 历史输入转换

- **逐行**　`S/openai_gateway_grok_model_input.go:1–575` 两侧只有第 9 行 `apicompat` 导入路径不同。入口在 `:17`，调用与输出的两遍 ID 配对在 `:349`，结构化工具输出转字符串、提取图片及追加用户图片消息在 `:196–348`。这覆盖了乱序调用与输出、工具历史回放、assistant 内容及图片处理。
- **生产**　W/L 的 `S/openai_gateway_grok.go:601/515` 都在 compact 转换和 `sanitizeGrokResponsesInput` 后调用 `sanitizeGrokResponsesModelInput`，并传播错误。L 继续执行原有 `normalizeGrokAgentMessages`。实际调用包含 `S/openai_gateway_grok_chat_bridge.go:646`、`openai_gateway_messages.go:413`、`openai_ws_http_bridge.go:409,827`。
- **测试**　两侧 `S/openai_gateway_grok_model_input_test.go` 验证乱序 ID 配对、冲突别名、混合历史、结构化输出图片与无效图片。L `:228` 还从请求 patch 入口检查 additional tools 与孤立控制字段。相邻请求字段有单独差异：W `S/openai_gateway_grok.go` 在调用前按模型去掉 `logprobs/top_logprobs`，有 `openai_gateway_grok_test.go:289` 的专测；L 的 `patchGrokResponsesBodyBase` 缺少该分支。该差异属于外层请求字段处理，表中第 43 行统计的是 `input` 转换。

## 44 · 受限管理密钥的用量响应

- **逐行**　W `H/admin/scoped_admin_usage_response.go:12–97` 与 L `:13–98` 的执行代码一致，差异限于导入和注释。先复制记录并清除五个关联对象，再从 DTO 显式选取标量字段。受限身份和完整管理员各自用有类型的空切片构造列表，保留 `[]` 响应。
- **生产**　W/L `H/admin/usage_handler.go:216/217` 将真实查询结果传给 `adminUsageLogResponses` 再分页响应。L `T/admin.go:923` 注册 `GET /admin/usage`，投影分支读取请求上下文里的 `RestrictedFromContext`。
- **测试差异**　W `H/admin/scoped_admin_usage_response_test.go:27,80` 从 HTTP `List` 比较两种身份，断言嵌套数据、源记录不变和空页 `items: []`。L 同名文件 `:10,54` 直接验证允许字段、五个禁止返回的嵌套字段和 nil 记录。L 这两例没有覆盖 HTTP 层对两种身份及空页的选择。

## 45 · Cyber 名单和 WS 检查时机

- **逐行**　W `H/openai_cyber_allowlist.go:8–18` 的两个助手在 L `:14–29` 保留。L 增加 nil 防护，并在同一文件组织会话键相关助手。`S/cyber_policy_allowlist.go:49` 将判断委托给设置服务，按用户 ID 查询。
- **生产**　L `H/openai_gateway_cyber_policy.go:155,304` 处理 HTTP 准入及上游结果，`H/openai_gateway_websocket.go:264,738,848` 处理握手、`BeforeTurn` 和轮次结束。W `H/openai_gateway_handler.go:3080,3148` 在 `BeforeRequest` 和 `BeforeTurn` 均检查连接级拦截状态。L `openai_gateway_websocket.go:687–719` 的 `BeforeRequest` 缺少第一处检查，模型校验、审计等步骤可先于 `:738` 的拒绝执行。L 的 native 与透传调用次序分别见 `S/openai_ws_forwarder_ingress.go:1865–1871` 和 `openai_ws_v2_passthrough_adapter.go:1249–1256`。
- **结论与测试**　确认缺口是后续轮次拒绝的时机。L 仍有握手与 `BeforeTurn` 检查。W `H/openai_cyber_allowlist_test.go:18` 覆盖名单用户继续 WS，L `H/openai_gateway_cyber_test.go:344,378,418,706` 覆盖 HTTP 流式/非流式、普通用户拦截和 WS 继续下一轮。
- **工作树修复与实测**　`H/openai_gateway_websocket.go` 在 `BeforeRequest` 入口拒绝被拦截连接的下一轮。`H/openai_gateway_cyber_test.go` 在同一连接发送第二帧，断言连接关闭、上游仅收到首帧、审计调用总数为 1。与名单用户继续下一轮的正向用例一起运行 `go test -p 2 ./internal/transport/http/handler -run '^TestCyber(TranscriptWebSocketHitWritesPrefixAndBlocksLaterConnection|AllowlistedWebSocketForwardsPolicyEventAndContinuesNextTurn)$' -count=3`，结果为 `ok`。通过临时 Go overlay 仅移除新增检查后，同一回归得到 `expected: 1, actual: 2`。

## 46 · Seedance 原生任务和完成计费

- **逐行**　W `H/seedance.go:15–39` 与 L `:14–38` 均校验提交媒体类型和分组平台，映射创建、查询、删除并转发。W `:43–63` 读取创建时快照、认领正的输出 token，再合并模型、账单模型、上游模型、任务 ID、稳定请求 ID 和端到端耗时。L `:50–63` 将合并移到 `S/seedance_balance.go:79–88`，并将缓存错误返回给调用者。
- **生产**　W `T/gateway.go:395–397` 与 L `:428–436` 均注册三种方法。L `H/grok_media.go:446–476` 创建时绑定快照，状态查询按余额预占或历史任务/订阅分流。预占走 `SettleSeedanceHold`，快照路径清理非计费终态、认领并调用 `RecordUsage`，写入失败时释放认领。W 对应完成计费调用在 `H/grok_media.go:527`。
- **测试**　W `H/seedance_test.go:19` 检查生命周期及归属，`T/seedance_test.go:13,28` 检查路由和平台。L `T/seedance_test.go:13,26` 涵盖前缀及准入，`H/seedance_test.go:68,103,114,143` 验证一次认领、创建时快照、缓存缺失、终态清理及重试。余额生命周期另见 `R/seedance_billing_integration_test.go:17`。

## 47 · Grok 观测快照存储（明确分叉）

- **W 的条件写入**　`R/account_repo_grok_models.go:15–61` 实现 `GrokCatalogSnapshotRepository`。SQL 核对账号 ID、Grok 平台、软删除和指定子键的**期望旧 JSON**，只修改 `extra.grok_observed_models`。空输入规范化为 JSON null，非法 JSON 直接报错，零更新行报告冲突。有调用方事务时复用事务客户端，仅在事务外成功时直接刷新单账号调度快照。
- **W 的生产调用**　`S/grok_observed_models.go:184` 与 `S/upstream_models.go:856` 均调用 `PersistGrokCatalogObservation`。`S/grok_model_catalog_store.go:30–87` 保留本次观测，冲突后重读当前快照、重新合并，最多尝试三次。这使不同尝试的观测可合并到同一快照。
- **分叉依据**　任务 README 第 47 行指定已观测模型沿用 L 的 `modelcatalog`，第 168 行冻结 `grok_model_catalog_store`。`docs/PORT_PROGRESS.md:33,1040` 同样记录这项决定。此项按冻结边界结案。
- **L 的对应实现**　`S/upstream_models.go:168,865` 取发现范围并解析目录，`S/grok_model_catalog.go:96–101` 从通用快照读诊断。`S/upstream_model_catalog.go` 的 `SyncUpstreamModelCatalog` 将成功快照交给 repository。`R/account_repo_model_catalog.go:17–95` 核对账号身份、代理和 generation，原子更新 `upstream_model_metadata`，OAuth 同时更新可用模型，成功后进入 scheduler outbox。这能防止旧的刷新结果覆盖新的结果。L 缺少以当前观测子文档为期望值的 CAS，以及冲突后把同一次观测合并到新状态的调用链。L 生产 Go 源中检索 `CompareAndSwapGrokObservedModels`、`GrokCatalogSnapshotRepository`、`grok_observed_models` 均无命中。
- **测试**　W `R/account_repo_grok_models_test.go:29,82,127,158,197` 分别核对单键 SQL/行数、JSON、调用方事务和成功后刷新。L `modules/modelcatalog/grok_test.go:10,47,54` 验证诊断、清单解析及重复模型元数据。两套写入协议可通过“两个观测读到同一旧值，第二次写入冲突后能否保留并合并两份观测”区分。

## 48 · 受限分组模型查询与修改

- **逐行**　W `R/custom_admin_key_group_models.go:16–115` 与 L 同名文件的 `ScopedAdminUpdateGroupModels`、`ScopedAdminListGroupModels` 一一对应。Ent 包别名、格式、注释和 ID 升序的 API 写法有变化。L `:21–52` 在事务中锁行，按分组及平台再次授权，只改白名单与更新时间，调度 outbox 与写入一同提交。`:55` 起先按每条授权规则配对 group/platform，再合并规则，筛选、计数、分页后仅为有模型读取权的分组加载白名单。
- **生产**　W/L `T/admin.go:333/489` 把 `ScopedAdminKeyGroupModels` 挂到 groups 路由组。两侧 `H/admin/custom_admin_key_group_models.go:122,154` 调用管理服务，L `S/custom_admin_key_group_models.go:34,56` 转入上述两个 repository 方法。
- **测试**　W `R/custom_admin_key_group_models_test.go:23` 检查 PostgreSQL 范围与原子写入。L 同名文件 `:18,47,85` 覆盖 outbox 失败回滚、跨页规则配对和删除/平台不匹配，`R/custom_admin_key_group_models_integration_test.go:38,82,111,166` 检查写字段边界及选择性读取，`T/custom_admin_key_group_models_test.go:54` 检查路由接入。

## 49 · 受限代理候选分页与抽样

- **逐行**　W `R/custom_proxy_options.go:16–56` 与 L `:17–57` 的两个方法执行代码相同，仅导入变化。分页查询按 active、搜索条件、ID 倒序做 count/offset/limit。抽样另加有效期条件，对过滤后的全池计数，数据库随机排序后最多取 50 个。两者均投影 ID、名称、协议、主机、端口、状态和有效期。两侧 `R/custom_proxy_search.go:11` 都按名称/主机搜索，数字可匹配端口及 ID。
- **生产**　W/L `T/admin.go:526–527/711–712` 注册列表和 `/all`。L `H/admin/proxy_handler.go:128,160` 先进入受限读取，`H/admin/custom_admin_key_proxies.go:121–135,157–162` 把无分页的 `/all` 交给抽样，其余列表走分页。两侧 `S/custom_proxy_options.go:19,34` 分别调用 `ListOptions`、`SampleOptions`。
- **测试**　W `R/custom_account_proxy_selection_test.go:37,91`、`R/custom_proxy_sample_test.go:43,67–107` 覆盖分页、搜索及全池抽样。L `R/custom_proxy_options_integration_test.go:17,54,87` 检查凭据不进入投影、文本/端口/ID 搜索、排除失效与过期记录及 50 条上限。

## 复核方式

固定两个 Git 对象读取可以避开工作树内其他任务的改动。以第 43 行的逐行对照及第 47 行的生产符号查找为例：

```sh
git diff 328db26f4:backend/internal/service/openai_gateway_grok_model_input.go 6b01de95f:backend/internal/application/service/openai_gateway_grok_model_input.go
git grep -n -E 'CompareAndSwapGrokObservedModels|GrokCatalogSnapshotRepository|grok_observed_models' 6b01de95f -- 'backend/**/*.go' ':!*_test.go'
git show 6b01de95f:backend/internal/infrastructure/repository/account_repo_model_catalog.go
```
