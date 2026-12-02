# 任务 7 · 附录 D 逐文件复核 · batch-02

W `328db26f4`，L `6b01de95f`。`verdicts.csv` 筛出 8 行（7 个 PARTIAL、1 个 REAL_GAP）。按两个提交的 Git 对象核对文件全文、生产调用点和测试断言。下表记录固定提交的静态复核结果。工作树修复与定向测试见末节。

**4 个文件有可定位的行为缺口**，分别涉及 OpenAI 流式队列配置、Gemini Messages 同名工具分块、模型集合分流和普通详情错误处理、Codex 工具调用 ID。另 3 个文件的批内能力已接线，1 个分组汇总文件沿用已批准的分叉。

## 逐文件复核

表内路径相对 `backend/internal/`。W 的 `service/`、`repository/`、`handler/` 在 L 分别对应 `application/service/`、`infrastructure/repository/`、`transport/http/handler/`。同一行中的裸文件名沿用对应层级，`routes/gateway.go` 指 L 的 `transport/http/server/routes/gateway.go`。行号均属于表中注明的提交。

| W 文件（原判） | 全文件差异与本次结论 | 生产调用方证据 | 测试证据 |
|---|---|---|---|
| `service/sse_transport_limits.go`（PARTIAL） | **队列配置缺接线**。W 1–196 的队列权重、取消、唤醒、事件字节/行数、空行复位、包装错误、SplitFunc 和 Antigravity 配置访问器均可在 L 同名文件找到。W 145–189 的读行器拆至 L `gemini_sse_line.go:12–52`，逐片限长、保留 CRLF/末行、拒绝截断前缀及零拷贝字符串均保留。L 的默认单行 40 MiB（`gateway_service.go:35`，见 `docs/UPSTREAM_SYNC_20261107.md`），W 为 500 MiB。 | 两侧均覆盖 Bedrock、Antigravity、Anthropic 透传、协议转换、图片及 WS→HTTP。L 的 Gemini 读行入口见 `gemini_native_stream.go:51` 和 `gemini_messages_stream.go:67`。非流式 Antigravity 在 L `antigravity_gateway_upstream.go:127,397` 用本地配置访问器。W `openai_gateway_response_handling.go:899,949` 使用配置预算并在出队时释放。L 同文件 `:923–960` 独用固定信号量，见下文。 | 两侧 `sse_transport_limits_test.go` 各 11 个同名测试，涵盖预算取消、跨行事件、图像完整性和传输失败终态。L `:170` 改为断言本地默认值。`TestSSEQueueBudgetBackpressureAndCancellation` 直接构造预算，不能证明 OpenAI 异步 scanner 使用该配置。 |
| `repository/custom_group_usage_rollup_repo.go`（PARTIAL） | **已登记的有意分叉**。W 31–179 的快照、无效水位降级、日桶和 `$7` 原始尾段落在 L `usage_log_repo_group_rollup.go:23–147`。L 尾段另排除 NULL group，最终仍以 `groups` 左连接。W 183–530 的会话锁、释放失败丢连接、最多三轮登记/计算/发布与脏区间重算，L 以 `group_usage_rollup_repo.go:21,51,79,96` 的快速判定、短事务写入屏障和重建事务替代。W 531–551 的保留下界与失效在 L `:223–252`，清理按配置时区自然日，迁移 295 只取 `expired_before`。决策见 `docs/PORT_PROGRESS.md:912,1152`。 | W `usage_log_repo_trend.go:723`、`dashboard_aggregation_service.go:307` 对应 L `:777`、`:370`。L `dashboard_aggregation_repo.go:271,286,844,859` 及 `usage_cleanup_repo.go:385` 接到清理/失效路径。保留期内修改仍使日桶失效。 | W `group_usage_rollup_nonblocking_integration_test.go` 验三阶段构建。L `group_usage_rollup_repo_test.go` 验快速跳过与短屏障，`group_usage_rollup_integration_test.go` 验日桶加尾段，`group_usage_rollup_expiry_integration_test.go` 验清理保留水位与混合插入屏障。按分叉的实际并发契约验收。 |
| `repository/billing_inflight_cache.go`（REAL_GAP） | **已具备**。W 1–208 与 L 同名文件仅 service import 路径与分组不同。余额和 scope 的双键、清过期项、原子预留、只续现存成员、释放及接口断言均一致，L `:24–43,128–209`。 | W `billing_inflight_reservation.go:135,140,178,289,331` 对应 L `:136,141,179,290,332`，覆盖两种释放、续租、余额预留及定额 scope 预留。L 的 `gemini_cached_contents_handler.go:742` 使用定额入口。 | 两侧 `billing_inflight_cache_test.go` 各 13 个同名用例。L `:44,109,178,203,251,272,290,316` 涵盖并发余额、过期、Redis 故障与脚本错误、流式续期、过期不复活、scope 释放及定额并发。 |
| `service/gemini_tool_call_boundary.go`（PARTIAL） | **Messages 流缺接线**。W/L 的 65 行 blob 相同。辅助函数用名称、上游 ID、累计 JSON 完整性和字符串/对象参数区分增量、最终快照和独立调用。 | W Chat `gemini_chat_completions_compat_service.go:614,752` 与 Messages `gemini_messages_compat_service.go:2223,2404–2436` 都记录边界。L Chat `:613,633,759–786` 已接。L Messages 从 `gemini_messages_compat_service.go:1035` 到 `gemini_messages_stream.go:209–270`，仍只按名字关闭旧块。 | W `gemini_parallel_tools_test.go:16–75` 用同一组输入走 chat、messages 两个真实转换器。L `gemini_tool_call_boundary_test.go:11–49` 验 helper，未移植该双端点测试。 |
| `handler/openai_models_handler.go`（PARTIAL） | **普通集合分流和详情错误有差异**。W 1–109 中 pinned 选择、取消、503、ETag/304、按原始 JSON 返回单模型的实现已移植。W `writeModelsListResponse` 转交 `writeRetrievedModel`。L 在 `gateway_handler_models.go:331–365` 自行解码普通列表详情，与 pinned 的严格 ID 解码有一处可观察差异。 | W `gateway_handler.go:1174` 对应 L `gateway_handler_models.go:50–54`。L 多绑定先取 eligible bindings，再处理平台、allowlist、自定义列表；普通详情复用相同可见目录。W 路由另按 `client_version` 分派集合，L `routes/gateway.go:324–325,491–492,508` 仅专用 Codex 路由进 manifest handler。 | 两侧 `openai_models_handler_test.go` 各 5 个同名测试，覆盖选定账号/ETag、失败与空策略、持久不可用、两种表示的通配符和映射。L `gateway_models_test.go:152` 验多分组。`openai_codex_models_handler_test.go:343–356` 手工注入 key 并直调 handler，未验证普通集合 URL 的真实分派。 |
| `service/openai_responses_item_id.go`（PARTIAL） | **Codex 类型化 call_id 缺接线**。item `id` 的 msg/rs/ws/fc/ctc/tsc 契约与三个非配对类型删除 `call_id` 已有。W 45–127 的清洗拆至 L `openai_gateway_request_body.go:225–240,259–319,403–478`。L 还处理非字符串已知 ID、超长引用、单对象 input、OAuth reasoning 及重复键回退，保留原始 JSON。`custom_tool_call_output.id` 仍取 fc；同一项的 `call_id` 在 W 用 ctc。 | W HTTP `openai_gateway_forward.go:210`、WS `openai_gateway_request_body.go:1698` 对应 L HTTP `openai_gateway_forward.go:133–139`、WS `openai_ws_forwarder_ingress.go:358`；L Messages 另有 `openai_gateway_messages.go:365`。L 标准 OAuth 走已解码 transform。W `openai_codex_transform.go:117–148,1550–1599` 调用类型前缀并建立引用映射，L `:108–131,1602–1624,1643–1659` 仍用通用 fc。 | 两侧 `openai_responses_item_id_test.go` 各 8 项，覆盖 item ID、非配对 call_id、保留引用。**相同输入的相反断言**见 W `openai_codex_transform_test.go:279,299` 与 L `:299,319`。仅查同名测试会漏掉该差异。 |
| `service/openai_gateway_buffered_hosted_items.go`（PARTIAL） | **已接线，保留 L 终态策略**。W 474 行与 L 的可执行语句相同，差异是移植说明及 `apicompat` import。按 item ID、output/content/summary index 与到达顺序恢复；有终态输出时保留原值，failed/error 不回填，仅完成的 web search 进入合成结果。 | W `openai_gateway_messages.go:959,1011` 对应 L `:2184–2223,2249–2294`。EOF 余帧、正常帧均 Observe，再于 usage 合并后补 output。L 调用点包括 Chat `openai_gateway_chat_completions.go:578`、Messages `openai_gateway_messages.go:804` 及 compact `:720,1430`。L 的零值终态 usage 不覆盖已观测用量。 | 两侧 `openai_gateway_buffered_hosted_items_test.go` 各 22 项，核对了 done 优先、缺 index 的到达顺序、reasoning/refusal 分片、失败和取消。L 夹具为本地可见输出守卫增加文本，并用已桥接的 Grok 4.6 覆盖 Chat 计数；W 用 4.7。L 桥接模型表见 `openai_gateway_grok_chat_bridge.go:574–580`。 |
| `service/model_protocol_catalog.go`（PARTIAL） | **已接线**。W 263 行与 L 只差移植注释。两侧按 URL 和账号 ID 隔离缓存，目录仅供启用目录的自适应账号使用，首载等待、过期后台刷新、失败退避、协议解析、带账号凭据的请求及真实转发协议选择均保留。 | W Chat/Responses/Messages 分别在 `openai_gateway_chat_completions.go:168`、`openai_gateway_forward.go:188`、`openai_gateway_messages.go:73`，L 对应 `:131`、`:210`、`:95`。第 4 个调用方 W `account_test_service.go:456` 已对应 L `:440–458`；L `wire.go:299–324` 注入 gateway。看板 `docs/PORT_PROGRESS.md:903` 对探测入口的旧备注已过时。 | 两侧 `model_protocol_catalog_test.go` 各 11 项，覆盖解析、首载共享等待/取消、过期刷新、账号隔离、规则与真实拉取。L 的规则规范化测试调用本地函数，`TestCommandCodeGatewayFetchesModelCatalog` 在 `:390`。 |

## 确证缺口与落点

1. **OpenAI 异步 SSE 扫描队列未读取 `Gateway.SSEQueueMaxBytes`。** W `openai_gateway_response_handling.go:899` 从配置构造队列，默认 8 MiB。L 同文件 `:27,923,934–937` 取 `gateway_service.go:36` 的固定 64 KiB，显式配置更小或更大在该分支都无效。L 仍有背压，并在处理完成或取消时释放。修正位置是队列创建和单条权重封顶处，应保留 first-output 的逐条确认、取消和释放语义。补该 scanner 的小预算回归，验证等待、解除等待、取消，不更动单行或单事件上限。
2. **Gemini Messages 流可把两次同名调用合成一个 `tool_use`。** L `gemini_messages_stream.go:226–240` 的条件是 `openToolName != name`。两个同名但上游 ID 分别为 `a`、`b` 的完整 functionCall 在这里复用同一块。按 W `gemini_messages_compat_service.go:2291,2343,2404–2436`，在 L 声明边界状态，关闭工具块时复位，使用 `geminiToolCallArgsJSON`、`startsNewBlock` 和 `observe`。用 W `TestGeminiParallelToolStreams` 同时验证两协议，至少断言独立调用有两个块，连续字符串参数和最终快照只有一个块。
3. **模型发现有两处兼容差异。** 其一，W `server/routes/gateway.go:82–91,227–229,405` 仅对带非空 `client_version` 的集合请求选择 Codex manifest；L 普通集合总进 `Gateway.Models`。落点为 L `routes/gateway.go:324,491` 两个已鉴权的集合注册处。复用现有 `Handlers.CodexModels` 及其分组、Composite 和元数据准入检查，多绑定仍限当前 key 的 eligible bindings，单模型继续查当前可见目录。路由级回归应覆盖两种集合表示、单模型、未鉴权和分组不可见模型。其二，普通详情序列化后的条目若缺 `id`，W `openai_models_handler.go` 的 `writeRetrievedModel` 返回 502 `Invalid model catalogue ID`，L `gateway_handler_models.go:349–364` 将缺失字段解为零值并继续，最终可能返回 404。该差异适用于异常目录，正常目录和 pinned 路径已有相同语义。在普通详情序列化成功后复用 L `openai_models_handler.go:67` 的严格解析，补缺 ID、合法但不可见 ID 两个断言。
4. **Codex OAuth 的 call_id 归一化与引用未按工具类型配对。** 同一个 `tool_search_output(call_1)`，W 测试期望 `tsc_1`，L 期望 `fc_1`；`custom_tool_call_output(call_custom)` 分别期望 `ctc_custom` 与 `fc_custom`。修正 L `openai_codex_transform.go:108–131,1602–1624,1643–1659` 的前缀选择、超长压缩和 `item_reference` 映射，采用 W `:117–148,1550–1613` 对已保留 item ID、配对引用和歧义引用的区分。回归采用 W `TestApplyCodexOAuthTransform_NormalizesNativeToolCallPairsByType` 及超长调用对用例，同时保留 L 的 OAuth reasoning、API-key 原始 ID 和合法短 ID 的保留策略。

## 复查方式

在 `F:/p7wt/rev` 运行 `git diff W:<原路径> L:<对应路径>`，将 W、L 替换为上方固定提交。对拆分文件用 `git show <提交>:<路径>` 逐段核对，对调用和测试用 `git grep -n <符号> <提交> -- backend`。鉴权边界可直接核对 L `routes/gateway.go:297–305,491–492,497–508` 与 `handler/openai_codex_models_handler.go:17–55`。

## 工作树修复与专项验证

| 修复 | 已落实的源码和边界 | 回归测试 |
|---|---|---|
| OpenAI SSE 队列 | `openai_gateway_response_handling.go` 的异步 scanner 使用配置预算，并在本地完成事件处理后释放。首输出确认和取消等待沿用原路径。 | `TestOpenAIScanQueueConfiguredBytes` 阻塞下游，在 8 B 和 4096 B 两种预算下观察上游读取进度、解除阻塞后的完整输出。 |
| Gemini 工具块 | `gemini_messages_stream.go` 在文本、思考和工具块切换时复位边界，并对每个 functionCall 记录身份和参数表示。 | `gemini_parallel_tools_test.go` 对 Chat 与 Messages 同时验证同名不同 ID、匿名对象、字符串增量及最终快照。 |
| 模型集合 | `routes/gateway.go` 在原有鉴权链末端处理集合的 `client_version`，复用 Codex handler 的平台、分组和元数据准入。多绑定 key 继续使用 eligible bindings 的可见目录。 | `TestGatewayModelCollectionDispatch` 覆盖两种集合 URL、未授权请求、manifest 平台检查、多绑定可见范围及详情路由。 |
| 普通模型详情 | `gateway_handler_models.go` 复用 `writeRetrievedModel` 读取已筛选目录。缺失 ID 返回 502，合法目录中未找到模型返回 404，命中时保留完整条目。 | `TestOrdinaryModelDetailCatalogueID` 与已有 `TestOrdinaryPinnedModels*`。 |
| Codex 工具 ID | `openai_codex_transform.go` 依据工具类型归一化、压缩和配对。引用优先匹配保留的 item ID，再使用无歧义的同轮 call ID 映射。保留模式下合法短 ID 原样传递，普通函数调用继续使用 L 的原值哈希。 | `TestApplyCodexOAuthTransform_*` 覆盖 ctc/tsc/fc 与超长输入，`TestFilterCodexInput_TypedReferences` 覆盖同名冲突、前轮引用和已保留 item。 |

从 `backend/` 运行以下专项命令。筛选含 batch-05 的 Grok 搜索计数测试，以复查共享 service 包的测试夹具。

```sh
go test -tags unit -p 1 -count=1 -run 'Test(OpenAIScanQueueConfiguredBytes|SSEQueueBudget|OpenAIResponseFlush_|GeminiParallelToolStreams|ApplyCodexOAuthTransform_|FilterCodexInput_|GatewayModelCollectionDispatch|OrdinaryModelDetail|OrdinaryPinnedModels|BufferedCompat_GrokSearchCount)' ./internal/application/service ./internal/transport/http/handler ./internal/transport/http/server/routes
```

在 Go 1.26.11 上串行运行上述专项，退出码为 0。

```text
ok  github.com/DR-lin-eng/sub2api-no2api/internal/application/service            2.419s
ok  github.com/DR-lin-eng/sub2api-no2api/internal/transport/http/handler         0.040s
ok  github.com/DR-lin-eng/sub2api-no2api/internal/transport/http/server/routes   0.035s
```

共享测试 `TestBufferedCompat_GrokSearchCountFromRebuiltHostedItems` 属于 batch-05 的搜索计数回归。复验时 `openai_gateway_buffered_hosted_items_test.go:291` 已包含第三项 `searchDetails` 的空字符串和第四项 `wantSearches` 的整数 2，随上述 service 专项通过。
