# 上游能力缺口甄别 · batch-02

- W 真源：`C:\Users\mkbk\AppData\Local\Temp\sub2api-w`（冻结 SHA 328db26f450edbdf9f8d4344a3ea903ac6396842）
- L 本地：`f:\Programming_projects\IdeaProjects\sub2api-new2api`
- 方法：逐个 Read W 全文 → 枚举导出符号 + 关键私有函数/方法 → Grep 本地 `backend/` 同名符号与同义关键词（每文件 ≥3 组）→ 判定。
- 映射前提：W `service/` → L `application/service/`；W `repository/` → L `infrastructure/repository/`；W `handler/` → L `transport/http/handler/`。

### backend/internal/service/sse_transport_limits.go
- verdict: PARTIAL
- W 能力点：
  - `defaultSSEQueueMaxBytes`：队列字节预算默认 8MiB
  - `defaultSSEEventMaxLines`：单个 SSE 事件默认行数上限 4096
  - `sseQueueBudget`：单生产者/单消费者队列字节预算（CAS 占用 + 出队释放）
  - `newSSEQueueBudget`：按 `Gateway.SSEQueueMaxBytes` 构造预算
  - `(*sseQueueBudget).weight`：单次占用按整预算封顶
  - `(*sseQueueBudget).acquire`：阻塞式获取预算，可被请求取消
  - `(*sseQueueBudget).release`：出队释放并唤醒等待者
  - `errSSETransportLimit`：SSE 传输限额错误基线
  - `sseEventLimits`：事件级字节/行数状态
  - `newSSEEventLimits`：按配置构造事件限额
  - `(*sseEventLimits).observe`：按空行分隔累计事件字节与行数
  - `(*sseEventLimits).exceeded`：包装为 `bufio.ErrTooLong` 的 response_too_large 错误
  - `newBoundedSSESplit`：在 SplitFunc 层强制完整事件上限（防上游不发空行绕过单行上限）
  - `boundedSSELineReader`：保留原始字节的限长行读取器
  - `newBoundedSSELineReader`：按 `Gateway.MaxLineSize` 构造
  - `(*boundedSSELineReader).ReadLine`：单行限长 + 事件级限额校验
  - `(*boundedSSELineReader).ReadLineString`：零拷贝交给字符串调用方
  - `(*AntigravityGatewayService).antigravitySSEConfig`：取 Antigravity 的运行时配置
- 本地对应：L `backend/internal/application/service/gemini_sse_line.go::boundedSSELineReader`、`::newBoundedSSELineReader`、`::(*boundedSSELineReader).ReadLineString`（仅单行 `MaxLineSize` 上限，无事件级/队列级预算）；实际调用点 `gemini_messages_stream.go:67`、`gemini_native_stream.go:65`、`gemini_messages_compat_service.go:2074`、`gemini_chat_completions_compat_service.go:669`
- 缺失能力点：事件字节上限 `SSEEventMaxBytes`、事件行数上限 `SSEEventMaxLines`、`newBoundedSSESplit` 事件边界强制、`sseQueueBudget` 队列字节预算与背压、`errSSETransportLimit`/`bufio.ErrTooLong` 复合错误、读取侧 `ReadLine` 的逐行事件观察、配置项 `Gateway.SSEQueueMaxBytes/SSEEventMaxBytes/SSEEventMaxLines`（本地 `config_gateway_types.go` 仅有 `MaxLineSize`）
- 本地实际检索词：`sseQueueBudget|boundedSSELineReader|newBoundedSSESplit|sseEventLimits|SSEQueueMaxBytes|SSEEventMaxBytes|ReadLineString|defaultSSEEventMaxLines`（仅命中 `gemini_sse_line.go` 三符号与调用点）、`queueBudget|SSEQueue|sseQueue|Gateway\.SSE`（仅命中 `openai_gateway_response_handling.go` 的 `semaphore.NewWeighted(openAIStreamScanQueueByteLimit)`，属响应扫描队列，与 SSE 传输队列无关）
- 缺失率来源：N=18，M=15（缺失 83%）
- 依赖阻塞：无（`config.Config`、`bufio` 均在本地可用；新增 3 个 Gateway 配置字段需同步 defaults/validation/deploy 示例）
- 建议动作：先补 `sseEventLimits` + `newBoundedSSESplit`（纯 SplitFunc 层，风险最低，可立即覆盖“上游不发空行绕过单行上限”），再评估 `sseQueueBudget` 背压接入点（本地对应扫描循环在 gemini 流式与 antigravity 流式多处）
- 置信度：high

### backend/internal/repository/custom_group_usage_rollup_repo.go
- verdict: PARTIAL
- W 能力点：
  - `groupUsageRollupSnapshot`：含 valid/closedBefore/retainedDate/tailStart 的水位快照
  - `(*usageLogRepository).readGroupUsageRollupSnapshot`：Go 侧判定水位有效性并叠加 `expired_before` 下界
  - `(*usageLogRepository).getAllGroupUsageSummaryFromRollups`：日桶 + 尾段聚合（尾段起点作为 SQL 参数走索引）
  - `groupUsageRollupBuildLockSQL` / `groupUsageRollupBuildUnlockSQL`：会话级 advisory lock
  - `groupUsageRollupBuildMaxRounds`：脏区间重算最多 3 轮
  - `errGroupUsageRollupBuildPreempted`：登记被替换的中断错误
  - `groupUsageRollupBuildPlan`：一轮重建区间描述
  - `groupUsageRollupTxRunner`：事务执行器抽象
  - `(*dashboardAggregationRepository).SyncGroupUsageRollups`：加锁 + 多轮三阶段同步入口
  - `releaseGroupUsageRollupBuildLock` / `discardGroupUsageRollupBuildConn`：释放失败时丢弃物理连接避免锁回池
  - `groupUsageRollupsUpToDate`：无锁快速判定是否已发布到今日
  - `syncGroupUsageRollupRounds`：登记/计算/发布三事务循环
  - `beginGroupUsageRollupBuild`：FOR UPDATE 登记 `building_until`、`retained_from`、时区变更重算、`expired_before` 下界
  - `buildGroupUsageRollups`：FOR KEY SHARE 下重算日桶并清理越界桶
  - `publishGroupUsageRollups`：按 `build_dirty_from` 推进水位并清登记
  - `expireGroupUsageRollupsBefore`：推进保留/过期下界
  - `invalidateGroupUsageRollupsAt`：调用 SQL 函数 `invalidate_group_usage_rollups_at($1,$2)` 失效当日及之后日桶
- 本地对应：L `backend/internal/infrastructure/repository/group_usage_rollup_repo.go::(*dashboardAggregationRepository).SyncGroupUsageRollups`、`::syncGroupUsageRollupsInTx`、`::groupUsageRollupsNeedSync`、`::waitForGroupUsageInsertBarrier`、`::invalidateGroupUsageRollupsAt`；L `backend/internal/infrastructure/repository/usage_log_repo_group_rollup.go::groupUsageRollupSnapshot`、`::(*usageLogRepository).readGroupUsageRollupSnapshot`、`::(*usageLogRepository).getAllGroupUsageSummaryFromRollups`
- 缺失能力点：`expired_before` 保留下界（快照与重算均未读取该列）、`building_until` 重建登记与抢占检测（`errGroupUsageRollupBuildPreempted`）、`build_dirty_from` 脏区间与最多 3 轮收敛、advisory lock 单实例重建、`discardGroupUsageRollupBuildConn` 物理连接丢弃、`expireGroupUsageRollupsBefore`、分阶段事务（登记/计算/发布）与计算阶段不阻塞写入、`groupUsageRollupBuildPlan`/`groupUsageRollupTxRunner` 抽象
- 本地实际检索词：`usage_group_daily_rollups|SyncGroupUsageRollups|groupUsageRollup|invalidate_group_usage_rollups_at|getAllGroupUsageSummaryFromRollups|usage_group_rollup_state`、`expired_before|building_until|build_dirty_from|invalidate_group_usage_rollups_at`（migrations 无任何命中）
- 缺失率来源：N=19，M=13（缺失 68%；`groupUsageRollupsNeedSync` 仅近似覆盖 `groupUsageRollupsUpToDate`，本地版本缺 `building_until IS NULL` 判定）
- 依赖阻塞：有。`usage_group_rollup_state` 缺列 `expired_before`、`building_until`、`build_dirty_from`，且缺 SQL 函数 `invalidate_group_usage_rollups_at(text...)`；本地 migrations 222/223 只建 `closed_before/retained_from/timezone_name` 与 `invalidate_group_usage_rollup_state*` 触发器。移植需先加前向迁移（并处理已有水位数据回填）。
- 建议动作：按“迁移列 + SQL 函数 → 三阶段事务 + advisory lock → 脏区间多轮 → 过期下界”顺序拆两步；若不引入 `expired_before`，至少先补 advisory lock 与抢占保护，避免多实例并用例重算互相覆盖
- 置信度：high

### backend/internal/repository/billing_inflight_cache.go
- verdict: REAL_GAP
- W 能力点：
  - `billingInflightKeyPrefix` / `billingInflightAmtKeyPrefix`：余额维度 ZSET+HASH key 前缀（同 hash tag）
  - `billingInflightKeys`：按 userID 生成成对 key
  - `billingInflightScopeKeyPrefix` / `billingInflightScopeAmtKeyPrefix` / `billingInflightScopeKeys`：订阅/API Key 维度成对 key
  - `reserveInflightBalanceScript`：Lua 原子清理过期→校验 `balance - sum(inflight) >= amount`→登记预留
  - `renewInflightBalanceScript`：XX 续期并拒绝复活已过期成员、同步延长两 key TTL
  - `releaseInflightBalanceScript`：幂等释放（ZREM+HDEL）
  - `reserveInflightScopeScript`：scope 维度登记并返回登记前在途合计
  - `(*billingCache).ReserveInflightBalance`：实现 `service.InflightBalanceReservationCache`
  - `(*billingCache).ReleaseInflightBalance`：同上
  - `(*billingCache).RenewInflightBalance`：实现 `service.InflightBalanceReservationRenewer`
  - `(*billingCache).ReserveInflightScope`：实现 `service.InflightScopeReservationCache`
  - `(*billingCache).ReleaseInflightScope`：同上
  - 三个编译期接口断言 `service.InflightBalanceReservationCache` / `InflightBalanceReservationRenewer` / `InflightScopeReservationCache` = `(*billingCache)(nil)`
  （符号粒度：5 个 key 常量 + 3 个 key 函数 + 4 个 Lua 脚本 + 5 个方法 + 1 个断言块 = N=18）
- 本地对应：REAL_GAP（本文件 18 项在 `infrastructure/repository` 全部缺失）。本地实际检索词：`billing:inflight`（0 命中）、`ReserveInflightBalance|ReserveInflightScope|RenewInflightBalance|inflight`（repository 内仅命中 `batch_image_queue.go` 的 `batch_image:queue:inflight:` 锁键，无关）、`ZSET|PEXPIRE|ZREMRANGEBYSCORE|HVALS`（命中 `concurrency_cache*.go`、`batch_image_queue.go`、`api_key_auth_bloom_cache.go`、`gateway_cache_codex_session.go`，均非计费预留）、`func .*ReserveInflight|func .*ReleaseInflight|func .*RenewInflight|type billingCache`（仅 `billing_cache.go:160` 结构体与测试桩）
- 关键发现（线索核验结论“不成立”）：本地**只有消费侧**——`backend/internal/application/service/billing_inflight_reservation.go` 定义端口 `InflightBalanceReservationCache`/`InflightScopeReservationCache`/`InflightBalanceReservationRenewer` 并实现 `InflightReservation`（引用计数、续期协程、估算 `EstimateInflightReservation`、fail-open 策略），但 `BillingCacheService.cache` 的类型断言 `s.cache.(InflightBalanceReservationCache)` 在本地**没有任何生产实现**（唯一实现是测试桩 `handlerInflightCache`，见 `backend/internal/transport/http/handler/upstream_sync_fixture_test.go:77`）。因此计费在途预留在本地实际恒为 fail-open，功能形同关闭。
- 缺失率来源：N=18，M=18（缺失 100%，就本文件符号而言；能力层仅端口/编排存在）
- 依赖阻塞：无技术阻塞（`redis.NewScript`、`strconv`、`service` 包均已可用）；但需注意本地 `billingCache` 在 `billing_cache.go`，`service` 包路径为 `github.com/DR-lin-eng/sub2api-no2api/internal/application/service`（与 W 的 import 不同，需改包名）
- 建议动作：**最高优先级**。直接移植 5 个 Redis 方法与 4 段 Lua（key 语义与本地 `InflightReservation` 完全对齐），并在 `billingCache` 上加三个接口断言做编译期校验；补充 Redis 集成测试覆盖过期清理、续期不复活、scope 合计返回
- 置信度：high

### backend/internal/service/gemini_tool_call_boundary.go
- verdict: PARTIAL
- W 能力点：
  - `geminiToolCallBoundary`：独立跟踪 `upstreamID` 与 `stringArgs` 的调用身份
  - `(*geminiToolCallBoundary).startsNewBlock`：按 name/id/已完成 JSON/字符串前缀判定是否开新 tool_use 块
  - `(*geminiToolCallBoundary).observe`：记录首个 ID，并按 args 表示（string vs object）锁定模式
  - `geminiToolCallArgsJSON`：nil/empty→`{}`、string 原样、object 序列化
- 本地对应：L `backend/internal/application/service/gemini_messages_stream.go:209-235`（`openToolName != name` 才关闭并 `seenToolJSON.reset()`）、`gemini_chat_completions_compat_service.go:780-792` 同样模式；args JSON 提取为内联等价实现（`gemini_messages_stream.go:256-268`）；去重/回退由 `backend/internal/application/service/gemini_text_delta.go::(*geminiTextDelta).next`
- 缺失能力点：`upstreamID` 身份跟踪（同函数名但不同 `id` 的独立调用无法分块）、`stringArgs` 模式锁定与“字符串参数重复/回退保留”规则、object 型原生调用“相同调用也应独立成块”的判定、`startsNewBlock`/`observe` 抽象
- 本地实际检索词：`geminiToolCallBoundary|startsNewBlock|geminiToolCallArgsJSON`（0 命中）、`toolCallBoundary|seenJSON|argsJSON|openName|stringArgs`（仅 `seenToolJSON`/`argsJSONText` 内联逻辑）、`type geminiTextDelta|func \(d \*geminiTextDelta\)`（命中 `gemini_text_delta.go`）
- 缺失率来源：N=4，M=3（缺失 75%）
- 依赖阻塞：无
- 建议动作：以 helper 形式落地后替换 4 处调用点（`gemini_messages_stream.go`、`gemini_messages_compat_service.go`、`gemini_chat_completions_compat_service.go`、`gemini_native_stream.go` 若同构），并补“同名同 ID 续块 / 同名异 ID 新块 / 字符串参数重复不新开块”用例
- 置信度：high

### backend/internal/handler/openai_models_handler.go
- verdict: PARTIAL
- W 能力点：
  - `(*GatewayHandler).pinnedOpenAIModels`：代理上游 pinned Codex 模型清单（含集合 ETag、单模型不走集合 ETag、503 无可用账号、ops 选中账号标注）
  - `writeOpenAIModelsError`：OpenAI 风格错误体
  - `writeOpenAIModelsResponse`：按 `:model` 决定单模型检索 / 304 / 200 原始字节
  - `writeModelsListResponse`：集合与检索共用最终目录，保留条目全部字段
  - `writeRetrievedModel`：按 id 在目录中查找并返回原始条目，未命中返回 `model_not_found`
- 本地对应：L `backend/internal/transport/http/handler/gateway_handler_models.go::writeModelsListResponse`（已合并集合 + `:model` 检索，行为等同 W 的 `writeModelsListResponse`+`writeRetrievedModel`）；L `backend/internal/transport/http/handler/openai_codex_models_handler.go::(*OpenAIGatewayHandler).CodexModels`（manifest 代理、If-None-Match/304、failover、`setOpsSelectedAccount`，但走 `FetchCodexModelsManifest` 而非 pinned `/models` 发现）
- 缺失能力点：`pinnedOpenAIModels`（上游 pinned 模型清单代理入口）、`FetchPinnedOpenAIModelsList` 对应的 handler 语义（`ErrNoPinnedCodexModelsAccounts` → 503）、`writeOpenAIModelsResponse` 的 ETag/304 原始字节直出、`writeOpenAIModelsError` 统一错误体（本地散落在 `c.JSON` 内联）
- 本地实际检索词：`pinnedOpenAIModels|writeOpenAIModelsResponse|writeModelsListResponse|writeRetrievedModel|FetchPinnedOpenAIModelsList|ErrNoPinnedCodexModelsAccounts`（仅命中 `gateway_handler_models.go` 的 `writeModelsListResponse`、`gateway_models_test.go`）、`Pinned.*Models|pinnedOpenAI|CodexModels`（命中 `CodexModels`、`GroupCodexModelsManifestConfig`）、`OpenAIModelsResponse|FetchOpenAIModelsList|CodexModelsManifest struct`（仅 `openai_codex_models_service.go:41 CodexModelsManifest`）
- 缺失率来源：N=5，M=3（缺失 60%）
- 依赖阻塞：有。需 service 层 `FetchPinnedOpenAIModelsList`/`OpenAIModelsResponse`（W 在 `openai_models_list.go`，本地未见）；本地 `/v1/models` 为本地目录（`gateway_handler_models.go`），非上游发现
- 建议动作：若产品要求“上游 pinned 目录发现”，需连同 `openai_models_list.go` 服务侧一起移植；若只需补齐响应/错误辅助函数，可先抽出 `writeOpenAIModelsError`/`writeRetrievedModel` 复用，降低重复
- 置信度：medium

### backend/internal/service/openai_responses_item_id.go
- verdict: PARTIAL
- W 能力点：
  - `openAIResponsesInputItemIDPrefix`：按 item type 给出合法 ID 前缀（`msg`/`rs`/`ws`/`ctc`/`tsc`/`fc`）
  - `openAIResponsesToolCallIDPrefix`：工具类前缀映射（`custom_tool_call*`→`ctc`、`tool_search_*`→`tsc`、其余→`fc`）
  - `shouldStripOpenAIResponsesInputItemID`：空/超 64/前缀不符即剥离（重写 ID 会指向错误对象）
  - `shouldStripOpenAIResponsesNonPairCallID`：`message`/`reasoning`/`image_generation_call` 上的 `call_id` 一律剥离
  - `sanitizeOpenAIResponsesInputItemIDs`：遍历 input 数组，按需删除 `id`/`call_id` 并保持原始 JSON（`replaceOpenAIRawInput`）
- 本地对应：L `backend/internal/application/service/openai_gateway_request_body.go::shouldStripOpenAIResponsesInputItemID`（签名多 `idIsString`/`stripAllReasoningIDs`，前缀仅 `rs`/`msg`/`fc`）、`::sanitizeOpenAIResponsesInputIDs`（含超长 `call_id` 压缩 `sanitizeOpenAIResponsesCallID`、`item_reference` 处理与 duplicate-key 回退解码）、`::replaceOpenAIRawInput`（`openai_raw_input_replace.go:23`）
- 缺失能力点：`ctc`/`tsc`/`ws` 前缀映射（本地对 `custom_tool_call`、`tool_search_call`、`web_search_call` 统一按 `fc` 判定，会误剥合法 `ctc_`/`tsc_`/`ws_` ID 或漏剥非法 ID）、`custom_tool_call_output` 走 `fc` 命名空间的特殊规则、`shouldStripOpenAIResponsesNonPairCallID`（本地对 `message`/`reasoning`/`image_generation_call` 的 `call_id` 只压缩不剥离）、W 版“超长即删除而非压缩”的严格策略
- 本地实际检索词：`shouldStripOpenAIResponsesInputItemID|openAIResponsesInputItemIDPrefix|sanitizeOpenAIResponsesInputItemIDs|shouldStripOpenAIResponsesNonPairCallID|openAIResponsesToolCallIDPrefix|replaceOpenAIRawInput`（命中 `openai_gateway_request_body.go`、`openai_codex_transform.go`、`openai_raw_input_replace.go`、`openai_oauth_replay_history.go`、`openai_siwc_gateway.go`）、`ctc|tsc|ws_`（本地无前缀常量）、`sanitizeOpenAIResponsesCallID|sanitizeOpenAIResponsesItemReferenceID`（本地自有策略）
- 缺失率来源：N=5，M=3（缺失 60%）
- 依赖阻塞：无（`gjson`/`sjson`、`replaceOpenAIRawInput` 已在本地）
- 建议动作：把前缀映射抽成 `openAIResponsesInputItemIDPrefix` 并接入现有 sanitizer，保留本地“call_id 超长压缩”策略（对 `custom_tool_call_output` 需确认是否与上游一致）；新增 `shouldStripOpenAIResponsesNonPairCallID` 前需确认是否会破坏本地 `image_generation_call` 回放
- 置信度：high

### backend/internal/service/openai_gateway_buffered_hosted_items.go
- verdict: PARTIAL
- W 能力点：
  - `openAICompatPartText`（+`write`/`any`/`at`/`unclaimed`）：按 `content_index`/`summary_index` 分片保存 delta 文本
  - `openAICompatOutputSlot`：单个 output item 的 added/done/delta 聚合状态
  - `openAICompatOutputSlots`：整个缓冲流的 item 槽集合（含 `xaiServerSideSearch`）
  - `openAICompatIsToolCallType`：`function_call`/`custom_tool_call` 归并判定
  - `(*openAICompatOutputSlots).Observe`：消费 10 类事件（added/done、text/refusal/reasoning summary+text delta、args/input delta+done）
  - `openAICompatEventItem`：安全解析 `item` 对象
  - `(*openAICompatOutputSlots).slot`：按 id/call_id/output_index/类型/added/done 状态的多级槽匹配（含无 index 的乱序 delta）
  - `(*openAICompatOutputSlots).fillTerminalOutput`：仅在携带结果的终态事件上用槽重建空 output，过滤未完成 `web_search_call`，custom_tool_call 时置 `RenderCustomToolCalls`/`XAIServerSideSearch`
  - `(*openAICompatOutputSlot).build`：按 itemType 分派
  - `buildReasoning`：done 优先、added 补 encrypted_content、summary/content 二选一并在缺失 part 上按 index 回填
  - `buildMessage`：done 优先、按 part 用 `output_text`/`refusal` 回填
  - `completeContentParts`：按 part 位置回填并返回未认领 delta
  - `buildToolCall`：done/added 合并 call_id/name/namespace/encrypted args，参数按 done→argsDone→delta 顺序回退
- 本地对应：L `backend/internal/shared/apicompat/responses_to_chatcompletions.go::BufferedResponseAccumulator`（`ProcessEvent`/`HasContent`/`BuildOutput`/`SupplementResponseOutput`：text/refusal/reasoning 聚合、funcCalls 按 output_index、空 output 重建、空参数回填）；L `backend/internal/application/service/openai_gateway_response_handling.go::responsesStreamOutputItems`（`Observe`/`BuildOutput`，仅 raw `output_item.done`）、`::normalizeResponsesStreamingTerminalOutput`、`::collectRawResponsesOutputItemsFromSSE`
- 缺失能力点：按 `content_index`/`summary_index` 的分片归属（本地 text/reasoning 各自单桶聚合，多 part 会串文本）、`summary_text` 与 `reasoning_text` 的区分与互斥回填（本地合并进 summary）、refusal 多 part 归属、id/call_id 身份槽匹配（本地仅 `outputIndexToFuncIdx`，无 id 维度，无“同名同 index 但独立调用”隔离）、无 index 且先于 added 到达的 delta 归槽、`custom_tool_call` 的 `Input` 与 `RenderCustomToolCalls` 标记、`xaiServerSideSearch` 透传、未完成 `web_search_call` 过滤
- 本地实际检索词：`openAICompatOutputSlots|fillTerminalOutput|openAICompatPartText|completeContentParts|openAICompatOutputSlot`（0 命中）、`output_item.added|outputSlots|terminalOutput|fillTerminal|bufferedHosted|hostedItems`（命中 `responsesStreamOutputItems`、passthrough 事件分支，无槽模型）、`type .*[Oo]utput(Item|Slot|Accumulator|Collector)|func .*[Oo]utputItems|collectOutput`（命中 `responsesStreamOutputItems`、`collectRawResponsesOutputItemsFromSSE`）、`BufferedResponseAccumulator struct|func \(a \*BufferedResponseAccumulator\)`（命中 `responses_to_chatcompletions.go:537/611/618`）
- 缺失率来源：N=17，M=13（缺失 76%）
- 依赖阻塞：无（`apicompat.ResponsesOutput/ResponsesResponse` 本地均在 `internal/shared/apicompat`，注意 import 路径与 `ResponsesResponse` 的 `RenderCustomToolCalls`/`XAIServerSideSearch` 字段是否已存在——本地 grep 未命中这两个字段，需先补类型字段）
- 建议动作：先确认 `apicompat.ResponsesResponse` 是否已有 `RenderCustomToolCalls`/`XAIServerSideSearch`（本地未命中）；若缺失，先补字段再移植槽模型。优先级低于计费与 SSE 限额，但高于纯静态路由目录（影响 buffered→Chat/Anthropic 转换的多 part 文本正确性）
- 置信度：medium

### backend/internal/service/model_protocol_catalog.go
- verdict: PARTIAL
- W 能力点：
  - `modelProtocolCatalogTTL`/`RetryBackoff`/`Timeout`/`FirstLoadWait`/`MaxBodyBytes`：30m TTL、5m 失败退避、15s 刷新超时、2s 冷启动等待、2MiB 响应上限
  - `modelProtocolCatalogEntry`：目录 + fetchedAt/retryAt/refreshing/done/firstLoadDeadline
  - `modelProtocolCatalog`：互斥锁 + 按 key 的条目表
  - `upstreamModelProtocols`：全进程共享目录
  - `(*modelProtocolCatalog).entryLocked`：懒建条目
  - `(*modelProtocolCatalog).lookup`：过期后台刷新、冷启动共享截止等待、失败退避、请求取消
  - `(*modelProtocolCatalog).store`：写回结果 / 失败退避并保留旧目录
  - `modelEndpointProtocol`：`supported_endpoints` 路径 → 协议
  - `parseModelProtocolCatalog`：解析 `/models`，无可识别端点即报错
  - `(*OpenAIGatewayService).modelCatalogProtocols`：按账号+模型查询目录（要求 routesByModel、profile.ModelCatalog、adaptive、CN base URL）
  - `modelProtocolCatalogKey`：`url#account=ID` 隔离
  - `modelProtocolCatalogHeaders`：UA 收敛 + 账号头覆写
  - `(*OpenAIGatewayService).fetchModelProtocolCatalog`：带代理/并发/重定向禁用/大小上限的拉取
  - `(*OpenAIGatewayService).resolveUpstreamProtocolFor`：入口使用的协议解析（带目录协议集）
- 本地对应：L `backend/internal/application/service/command_code_routing.go::resolveAccountUpstreamProtocol`、`::(*Account).resolveModelRoutedProtocolFor`、`::DefaultCommandCodeProtocolRules`、`::(*Account).modelRoutedProtocolRules`（静态规则表：`claude-*`→Anthropic、`gpt-*`→Responses+Chat）；L `backend/internal/modules/modelcatalog` + `infrastructure/repository/account_repo_model_catalog.go::UpdateUpstreamModelCatalog`（上游模型 ID 快照，但不解析 `supported_endpoints`）
- 缺失能力点：动态 `supported_endpoints` 目录（Go 侧零解析；全仓唯一命中是测试夹具 `gpt6_astra_test.go:278`）、进程内 TTL 目录与后台刷新、冷启动共享截止等待、按账号+URL 隔离的失败退避、`modelProtocolCatalogKey`/`Headers`/`fetch`、`resolveUpstreamProtocolFor` 的目录协议集入参（本地用静态规则，模型是否真的提供 `/responses` 无从判断）
- 本地实际检索词：`modelProtocolCatalog|parseModelProtocolCatalog|modelEndpointProtocol|resolveUpstreamProtocolFor|modelCatalogProtocols|upstreamModelProtocols|supported_endpoints`（`*.go` 仅命中 `gpt6_astra_test.go` 测试结构体；其余命中资源 JSON `model_prices_and_context_window.json`）、`resolveUpstreamProtocol\(|routesByModel|ModelCatalog|APIProtocolAdaptive`（命中 `command_code_routing.go`、`account.go`、`oauth_model_sync_service.go`）、`applyOpenCodeUpstreamUserAgent|providerProfile|GetCNProtocolBaseURL|ModelCatalog`（`providerProfile`/`applyOpenCodeUpstreamUserAgent` 缺失，`GetCNProtocolBaseURL` 存在）
- 缺失率来源：N=18，M=17（缺失 94%；唯一“存在”是 `resolveUpstreamProtocolFor` 的静态替代 `resolveAccountUpstreamProtocol`）
- 依赖阻塞：有。本地无 `providerProfile()` 抽象与 `applyOpenCodeUpstreamUserAgent`；需以平台判定（`PlatformCommandCode`/`PlatformOpenCodeGo`）+ 本地 UA 函数替代；`validateUpstreamBaseURL`、`WithHTTPUpstreamRedirectsDisabled`、`buildOpenAIModelsURL` 本地已具备
- 建议动作：作为静态规则的增强而非替换（静态规则保留为目录不可用时的回退，与 W 设计一致）；优先补 `parseModelProtocolCatalog` + `modelEndpointProtocol`（纯函数、可测），再接 TTL 目录与后台刷新
- 置信度：high

## 本批汇总

| # | W 文件 | verdict | N | M | 缺失率 | 本地对应（要点） | 最高风险 |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 1 | service/sse_transport_limits.go | PARTIAL | 18 | 15 | 83% | `application/service/gemini_sse_line.go` 单行限长 reader | 事件级/队列级预算缺失，不能直接照搬 |
| 2 | repository/custom_group_usage_rollup_repo.go | PARTIAL | 19 | 13 | 68% | `repository/group_usage_rollup_repo.go` + `usage_log_repo_group_rollup.go` | 需先加迁移列与 SQL 函数 |
| 3 | repository/billing_inflight_cache.go | REAL_GAP | 18 | 18 | 100% | 仅 application 层端口/编排（`billing_inflight_reservation.go`），无 Redis 实现 | **计费在途预留实际 fail-open，透支风险** |
| 4 | service/gemini_tool_call_boundary.go | PARTIAL | 4 | 3 | 75% | 4 处流式文件的“按名开块”内联逻辑 + `gemini_text_delta.go` | 同名异 ID 调用被合并 |
| 5 | handler/openai_models_handler.go | PARTIAL | 5 | 3 | 60% | `gateway_handler_models.go::writeModelsListResponse`、`openai_codex_models_handler.go::CodexModels` | 上游 pinned 目录发现缺失（依赖 service 侧） |
| 6 | service/openai_responses_item_id.go | PARTIAL | 5 | 3 | 60% | `openai_gateway_request_body.go::sanitizeOpenAIResponsesInputIDs` | `ctc/tsc/ws` 前缀判定误剥/漏剥 |
| 7 | service/openai_gateway_buffered_hosted_items.go | PARTIAL | 17 | 13 | 76% | `apicompat.BufferedResponseAccumulator`、`responsesStreamOutputItems` | 多 part 文本串桶；缺 `RenderCustomToolCalls/XAIServerSideSearch` 字段 |
| 8 | service/model_protocol_catalog.go | PARTIAL | 18 | 17 | 94% | `command_code_routing.go` 静态规则表；`modules/modelcatalog` 仅有 ID 快照 | 无 `supported_endpoints` 动态目录，只能静态猜协议 |

- verdict 计数：PARTIAL 7 / REAL_GAP 1 / EQUIV 0 / N/A 0
- 本批 8 文件合计：N=104，M=85，整体缺失率 81.7%
- 线索核验：`billing_inflight_cache.go` 的“本地已有等价实现”**不成立**——本地只有端口与 `InflightReservation` 编排，Redis 侧 0 实现，生产路径因类型断言失败恒 fail-open；这是本批唯一 REAL_GAP，也是最高优先级。
