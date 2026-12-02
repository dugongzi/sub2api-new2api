# 任务 7 · 附录 D · batch-03 逐行复核

W `328db26f4`，L `6b01de95f`。`verdicts.csv` 本批 8 行，筛出 6 个 PARTIAL、1 个 REAL_GAP。余下 `channel_monitor_v2_aggregation.go` 为冻结的 N/A。**在冻结点 L，7 项中有 2 项存在生产行为差异，4 项的生产实现与 W 一致或等价，1 项按已记录的计费架构分叉关闭。** 工作树已修复其中的 Responses 探测分类差异，专项单测待主 agent 运行。三个协议入口已接入统一判定，跨请求推理回放仍须满足下述隔离条件。分组容量专项已在独立数据库验证。

## 复核表

路径均相对于 `backend/internal/`。左列是 W 路径。L 的 `S/`、`R/`、`H/`、`T/` 分别代表 `application/service/`、`infrastructure/repository/`、`transport/http/handler/admin/`、`transport/http/server/routes/`。行号属于所标提交。测试证据来自读取用例及断言，本次未执行 Go 测试。

| W 文件与原判 | 逐行差异及结论 | 生产调用与行为证据 | 测试证据及待修位置（L） |
| --- | --- | --- | --- |
| `service/upstream_protocol_routing.go` · PARTIAL | **冻结点有缺口，工作树已统一入口。** W 1–139 对 L `S/upstream_protocol_routing.go:1–95`。显式协议优先、模型规则、目录过滤及首选顺序均已落地。`resolveModelRoutedProtocolFor` 移至 `S/command_code_routing.go:35`，增加 nil 保护。L 另保留 Cline 固定走 Chat。W 的模型名提取分散在入口，W 的带缓存请求体转换未完整移入。 | W 的 Chat、Responses、Messages 入口分别在 `openai_gateway_chat_completions.go:168`、`openai_gateway_forward.go:188`、`openai_gateway_messages.go:73` 统一判定。L 对按模型分流账号和 Cline 已在同名 `S/` 文件 131、210、95 行调用 `S/model_protocol_catalog.go:263`。账号连接测试 `S/account_test_service.go:442`、Codex 元数据 `S/openai_codex_model_metadata.go:291` 和 `S/openai_codex_models_service.go:1080` 也已接线。其余入口仍各自判定，具体差异见下。 | L `S/upstream_protocol_routing_test.go:24` 测判定函数，`S/model_protocol_catalog_test.go:283,333` 测目录规则及 Command Code 网关。工作树的入口矩阵、模型拒绝与回放边界见下。 |
| `service/openai_compact_fallback.go` · PARTIAL | **冻结点文件实现一致，探测调用方已在工作树修复。** 对 `S/openai_compact_fallback.go` 的 diff 只有文件头说明和 logger 包路径。显式 compact、模型不可用分类、账号映射优先、同模型跳过、同账号只重试一次均保留。 | W 普通转发的流式/非流式信号在 L `S/openai_gateway_forward.go:1319–1357` 合流，HTTP 错误在 1240 行处理。透传 HTTP、流式、非流式分别在 `S/openai_gateway_passthrough.go:505,548,582`，信号产生点在该文件 2429、2860 行及 `S/openai_gateway_response_handling.go:617,1811`。L 初次 legacy compact 先沿用既有映射，普通转发按 billingModel 匹配，见 forward 393–398、passthrough 170–176 的偏差注释。另一个生产调用方是 Responses 端点探测，见下。 | L `S/openai_compact_fallback_test.go:188,262,352,394,432,486` 覆盖 HTTP、两种响应模式、输出前重试和第二次失败。修复位于 `S/openai_apikey_responses_probe.go` 的 `isResponsesProbeModelUnavailable`，同目录 `openai_apikey_responses_probe_model_unavailable_test.go` 新增 `TestResponsesProbe404CapabilityWrite`。 |
| `repository/usage_billing_batch_repo.go` · PARTIAL | **有意采用持久队列。** W 全文件 544 行在 L 无同名文件。W 46–100 单事务执行，101–290 校验同用户、认领请求、核对当前及归档指纹，291–544 分组累加订阅、余额、Key 额度/限流、账号配额，并按命令回填结果。L 的异步队列契约不提供同一组同步逐条返回值。决策依据为 `docs/PORT_PROGRESS.md:306–327`。 | W `service/usage_billing_lane.go:275` 调 `ApplyBatch`。L `backend/cmd/server/wire_gen.go:124` 装配 `R/usage_billing_queue.go:324`，启用队列时 575、615 行批写 PostgreSQL。`R/usage_billing_queue_consumer.go:516–613` 核对命令身份、认领，仅对新认领项结算，冲突项进死信。614–693 行聚合各通道，另计 L 的用户平台配额。关闭队列走同步仓储。 | W `repository/usage_billing_batch_repo_integration_test.go:178,221,256,278–315` 检验批量结果、重复、归档、回滚及非法批。L `R/usage_billing_durable_queue_integration_test.go:46,126,211,256` 检验 Redis 丢失、提交后清理重试、永久失败和并发恰好一次。**无待修生产位置**，保留持久队列。 |
| `handler/admin/custom_admin_key_users.go` · PARTIAL | **投影等价。** L `H/custom_admin_key_users.go:14–47` 仅变更分层 import、注释和 map 写入顺序。完整身份返回管理 DTO。受限身份从 `id` 起步，资料、余额、分组字段分别受独立权限控制，含 `restrict_public_groups`。 | W `handler/admin/user_handler.go:169,245` 与 L `H/user_handler.go:187,263` 分别在受限列表和详情使用同一投影。没有 `groups.read` 时三个分组字段都省略。 | 双方 handler 的 `TestScopedAdminUserResponsePreservesFullAdminResponses` 保留完整管理员行为。L `T/custom_admin_key_users_test.go:91–113` 对比有无分组权限时的响应字段及值。**无待修位置。** |
| `repository/custom_account_proxy_selection.go` · REAL_GAP | **已补齐。** 与 L `R/custom_account_proxy_selection.go:1–46` 归一模块名后零 diff。必须有写事务。候选须 active、未删除且未到期。`least_used` 在事务内取 advisory lock，按有效账号绑定数、代理 ID 排序。`random` 在数据库选一项。 | W/L 的 `custom_admin_key_proxy_selection.go:64` 都调用真实仓储。L `S/custom_admin_key_accounts.go:294,385` 和 `S/custom_admin_key_codex_import.go:157` 传入 `txctx`，选择与写入共享事务。 | W 同名仓储测试 42–124 行。L `R/p0_proxy_selection_integration_test.go:27,49,84` 覆盖两种模式和事务约束，`R/custom_account_proxy_selection_test.go:43,62` 覆盖无候选和并发等待者观察已提交绑定。**无待修位置。** |
| `repository/custom_admin_key_group_capacity.go` · PARTIAL | **生产逻辑等价，已补数据库断言。** L `R/custom_admin_key_group_capacity.go:18–41` 的差异是 import、别名、注释和按 ID 升序的 Ent 写法。每条授权内分组与平台取 AND，各授权间取 OR，再限定 active、未删除。无规则返回空，无身份报错。 | W `service/group_capacity_service.go:84–86` 对应 L `S/group_capacity_service.go:69–90`。受限请求先取授权 ID，再查容量。仓储不支持受限查询时返回不可用。 | W `repository/custom_admin_key_permissions_test.go:57–59,90–91` 用真实查询验证结果仅 `[1,2]` 及无身份报错。L `T/custom_admin_key_statistics_test.go:89,128,180` 使用仓储替身，能验证路由授权，无法发现跨规则拼接。`4fdbbe051` 在真实 PostgreSQL 中验证两条规则的 ID/平台不会交叉授权，并排除 inactive、软删除和仅有列表权限的组。无身份查询返回错误。`go test -tags integration -count=1 -p 1 -run ^TestScopedAdminCapacityGroupIDsRuleIsolation$ ./internal/infrastructure/repository/` → `ok 3.301s`，`EXIT=0`。 |
| `repository/custom_proxy_search.go` · PARTIAL | **已一致。** 对 L `R/custom_proxy_search.go:1–20` 归一模块名后零 diff。名称、主机使用大小写不敏感匹配。正整数加 ID 谓词，1–65535 再加端口谓词，组合为 OR。凭据不参与搜索。 | W `repository/custom_proxy_options.go:19,40` 与 L `R/custom_proxy_options.go:20,41` 都在 `ListOptions` 和 `SampleOptions` 对查询加同一谓词。 | L `R/custom_proxy_options_integration_test.go:54–85` 实际枚举名称、主机、端口、空命中，未单列仅 ID 命中。`R/custom_account_proxy_selection_test.go:17–41` 断言两类身份均无法按凭据搜索。**无待修生产位置。** |

## Responses 探测修复（工作树）

W `service/openai_apikey_responses_probe.go:348` 复用 compact 的模型不可用消息分类器。工作树的 `S/openai_apikey_responses_probe.go` 已接入同一分类器，并保留 L 对 `not supported by any configured account` 的识别。400/404 先读结构化错误码，消息判定发生在 `UpdateExtra` 之前。

专项单测 `TestResponsesProbe404CapabilityWrite` 预置已支持的账号，确认探测发向 `/v1/responses`，再检查仓储调用。只有消息 `The model x is unavailable` 的 404 和本地账号池模型不可用消息均应产生零次更新。普通路径 404 应产生一次更新，写入 `openai_responses_supported=false`。从 `backend/` 统一运行的命令如下，执行结果待主 agent 填报。

```sh
go test -tags unit -count=1 -run '^(TestResponsesProbe404CapabilityWrite|TestResponsesProbeModelUnavailableIsInconclusive)$' ./internal/application/service
```

## 三个协议入口的工作树补丁

`S/openai_gateway_forward.go`、`S/openai_gateway_chat_completions.go`、`S/openai_gateway_messages.go` 共用 `resolveUpstreamProtocolFor`。按模型分流时先映射模型并检查 OpenCode 模型准入，再查询目录。Responses 与 Chat 的 Grok 专用路径、Responses 的 DeepSeek 兼容分流以及 Cline 的 Chat 转换沿用本地行为。Chat 的 `input` 形状按 Responses 参与协议选择。

`S/upstream_protocol_routing_entrypoint_matrix_test.go` 经真实入口和记录上游请求的 HTTP 替身检查以下行为。

| 回归 | 断言 |
| --- | --- |
| `TestProtocolRoutingEntrypointMatrix` | 34 个流式或非流式请求组合。Kimi 的三个固定协议覆盖三个入口，并附否定的探针旧值。Kimi 和智谱的 adaptive 账号另覆盖 Responses 形状的 Chat 请求。逐项检查上游路径、请求体、实际账号和认证头。 |
| `TestProtocolRoutingRejectsMappedOpenCodeModelBeforeCatalog` | 四种入站形状均将别名映射为专属模型，返回 400，目录查询和转发请求数均为零。 |
| `TestProtocolRoutingReasoningUsesCurrentRequestOnly` | 在当前请求中传入明文 summary，检查上游 assistant 的 `reasoning_content`。随后复用同一 item ID，分别改变调用者、线程、账号或缺省线程，检查每次发出的请求体。 |

### 推理回放的隔离条件

工作树仅转换当前请求携带的明文。W `service/openai_gateway_responses_chat_fallback.go:339` 的缓存读取只接收 item ID。L `S/openai_gateway_service.go:1222` 可取得认证 API Key ID，账号来自当前调度结果。`S/openai_ws_execution_scope.go:42` 的线程标识来自客户端请求头或请求体。这三个 HTTP 桥接入口尚缺能验证会话归属的服务端绑定。

跨请求回放的启用条件是读写两端都取得经认证的用户及 API Key、服务端验证归属的会话、实际选定的上游账号。缓存键须同时约束这些身份维度和 item ID，任何维度缺失或不匹配均视为未命中。协调范围为 `R/gateway_cache.go` 的作用域存取、`S/openai_gateway_responses_chat_fallback.go` 的流式及非流式写入，以及 `shared/apicompat/chatcompletions_responses_bridge.go` 和 Chat 入口的读取接线。验收应预置真实缓存值，分别变更每个维度验证隔离，再用同一完整作用域验证命中。

主 agent 在 `backend/` 运行定向回归。此次本地检查仅执行 `gofmt -l` 和 `git diff --check`。

```sh
go test -tags unit -count=1 -run '^(TestProtocolRouting.*|TestResolveUpstreamProtocol|TestCommandCodeGatewayPassesThroughCatalogProtocols|TestResponsesProbe404CapabilityWrite|TestResponsesProbeModelUnavailableIsInconclusive)$' ./internal/application/service
```

## 复核方式

在 `F:/p7wt/rev` 读取两端 Git blob，仅先归一 W 的 Go 模块名，再逐段核对 import 重排以外的变化。对于 L 缺同名文件的计费项，另沿 Wire、队列写入、认领和消费事务逐段定位。以下只读命令可复查关键结论。

```powershell
Import-Csv docs/upstream-audit-20261125/verdicts.csv | Where-Object { $_.Batch -eq 'batch-03' -and $_.Verdict -in 'REAL_GAP','PARTIAL' }
git diff 328db26f4:backend/internal/service/upstream_protocol_routing.go 6b01de95f:backend/internal/application/service/upstream_protocol_routing.go
git grep -n 'isExplicitOpenAIModelAvailabilityMessage(' 328db26f4 -- backend/internal/service
git grep -n 'isExplicitOpenAIModelAvailabilityMessage(' 6b01de95f -- backend/internal/application/service
git grep -n 'ListScopedAdminCapacityGroupIDs(' 6b01de95f -- backend
```
