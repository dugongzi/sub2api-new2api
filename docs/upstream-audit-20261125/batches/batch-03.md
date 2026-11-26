# batch-03 上游能力缺口甄别

- W（只读真源）：`C:\Users\mkbk\AppData\Local\Temp\sub2api-w`，冻结 SHA `328db26f450edbdf9f8d4344a3ea903ac6396842`
- L（本地）：`f:\Programming_projects\IdeaProjects\sub2api-new2api`
- 映射：`service/`→`application/service/`，`repository/`→`infrastructure/repository/`，`handler/`→`transport/http/handler/`
- 缺失率口径：M/N，N=W 文件内导出/关键符号数，M=本地确认缺失的符号数（PARTIAL 的人工等价物不重复计入 M）

### backend/internal/service/upstream_protocol_routing.go

- verdict: PARTIAL
- W 能力点：`resolveUpstreamProtocol(account,inbound,model,catalog)`：`/v1/responses`、`/v1/chat/completions`、`/v1/messages` 共用唯一上游协议判定（按模型分流 → adaptive → 显式 anthropic → raw chat 回落 → 默认 Responses）；`(*Account).resolveModelRoutedProtocolFor(model,inbound,catalog)`、`(*Account).modelProtocolSet( model,catalog)`、`(*Account).supportedCatalogProtocols(catalog)`：以上游模型目录（catalog）过滤原生协议；`upstreamRoutingModel(account,body,defaultMappedModel)`：取出参与分流的模型名；`(*OpenAIGatewayService).convertResponsesShapedChatBody(body)`：把 Responses 形状的 chat 请求体转为 Chat Completions（带 `ReasoningContentByID` 选项）。
- 本地对应：`backend/internal/application/service/command_code_routing.go::resolveAccountUpstreamProtocol`（只覆盖 routesByModel + Cline，其他平台返回空串交回各入口既有分支）；`command_code_routing.go::(*Account).resolveModelRoutedProtocolFor(model,inbound)`（2 参，无 catalog）；`backend/internal/application/service/openai_gateway_chat_completions.go::(L137-166 内联)` 用 `apicompat.ResponsesToChatCompletionsRequest`（无 Options/ReasoningContentByID）完成 Responses 形状转换。检索 `resolveUpstreamProtocol`（仅注释命中）、`modelProtocolSet`、`supportedCatalogProtocols`、`upstreamRoutingModel`、`convertResponsesShapedChatBody`、`model_protocol_catalog`、`resolveMappedUpstreamModel` 均 0 命中。
- 缺失率来源：N=7，M=5
- 依赖阻塞：无（但 catalog 依赖 W 侧 `model_protocol_catalog.go` / `provider_profile.go` 的端点能力，属另一主题，本地无 provider profile 抽象层）
- 建议动作：若需支持"按模型目录决定协议/同协议直通"完整语义，补 catalog 入参与统一判定函数；否则维持现状并在入口注释固化边界（adaptive/anthropic/raw-chat 分支仍分散在 `openai_gateway_chat_completions.go` 等入口）。
- 置信度：high

### backend/internal/repository/channel_monitor_v2_aggregation.go

- verdict: N/A
- W 能力点：`(*channelMonitorV2Repository).RecomputeRange(start,end)`：幂等重算渠道监控 v2 事实表+rollup；`pruneChannelMonitorV2Retention`、`recomputeFixedRollups`、`sameFixedRollupBucket`、`channelMonitorV2RetentionRules/Cutoff/MaxRetention`：1m/5m/1h/12h/1d 分层保留与剪枝；`channelMonitorV2UsageMetricsSQL`、`channelMonitorV2UserMetricsSQL`、`channelMonitorV2HistogramSQL`、`channelMonitorV2HistogramBoundSQL`、`channelMonitorV2ErrorAggregationSQL`、`channelMonitorV2WatermarkSQL`、`channelMonitorV2*RollupSQL`、`channelMonitorV2DateBinExpr`：`channel_monitor_v2_*` 表聚合 SQL。
- 本地对应：（1）本地亦无该实现：全 `backend/` 检索 `channel_monitor_v2`、`channelMonitorV2` 0 命中；`migrations/` 仅 v1 渠道监控（`125_add_channel_monitors.sql`、`126_add_channel_monitor_aggregation.sql` 等，无 v2 建表）；`RecomputeRange` 仅存在于 `backend/internal/infrastructure/repository/dashboard_aggregation_repo.go::(*dashboardAggregationRepository).RecomputeRange`（仪表盘聚合，非渠道监控 v2）。（2）归属 F2 冻结：`docs/UPSTREAM_FULL_PORT_PLAN_20261123.md:218`「F2 冻结记录（2026-11-24，不再 reopen）」列出 `channel_monitor_v2.go`/`_aggregator`/`_error_taxonomy`/`channel_monitor_quota_fetcher`/`repository/channel_monitor_v2_repo.go`；同文件 `:1594` 明确 `channel_monitor_v2_aggregation.go (0.89) # 渠道监控 v2，已冻结`，`:1602` 明确「属 F2 冻结范围，不处理」。
- 缺失率来源：N=14，M=14
- 依赖阻塞：F2 冻结（用户决策不迁移，不归因、不报剩余）
- 建议动作：不处理；保持 N/A，不再进入缺口统计。
- 置信度：high

### backend/internal/service/openai_compact_fallback.go

- verdict: PARTIAL
- W 能力点：`openAICompactFallbackSignal` / `asOpenAICompactFallbackSignal` / `newOpenAICompactFallbackSignal`：携带上游 payload 的 compact 失败信号（仅显式 compact 上下文且判定为模型不可用才生成）；`isExplicitOpenAICompactContext`、`isExplicitOpenAICompactRequest`：显式 compact 判定（`isOpenAIResponsesCompactPath` + `isOpenAINativeCompactionV2` / `HasCompactionTriggerInInput`）；`(*OpenAIGatewayService).resolveOpenAICompactFallbackModel`：优先账号 compact-only 规则 `ResolveCompactMappedModel`，否则回落全局配置 `Gateway.OpenAICompactModel`，并剔除已退役模型；`isOpenAICompactModelFailure`、`isExplicitOpenAIModelAvailabilityMessage`：仅把 400/404 + `model_not_found/unsupported_model`/failed 空壳视为可重试，业务/策略失败原样返回；`prepareOpenAICompactFallbackRetry`：同账号、一次、仅换 model 的安全重试；`appendOpenAICompactFallbackRetryOps`：记录 `compact_model_fallback` 重试运维事件；`applyOpenAIPassthroughCompactFallbackFromSignal`：passthrough 路径据此重试并关闭旧响应体；`openAICompactFallbackErrorResponse`、`normalizeOpenAICompactFallbackHTTPErrorPayload`：把 `response.failed` 终态错误归一为 HTTP 错误体。
- 本地对应：`backend/internal/application/service/openai_compact_body_signal.go::isOpenAINativeCompactionV2`、`::HasCompactionTriggerInInput`；`backend/internal/application/service/openai_gateway_request_body.go::isOpenAIResponsesCompactPath`；`backend/internal/application/service/openai_gateway_messages.go::isOpenAICompactModelUnavailableHTTP`/`::isOpenAICompactUnavailableText`（语义更宽，含 429/5xx，且用于 Anthropic 入站 compact 分块回退而非 HTTP 单次换模型重试）；`backend/internal/application/service/openai_model_mapping.go::resolveOpenAICompactForwardModel`（仅 compact 映射，无全局配置回落）、`::resolveOpenAICompactFallbackForwardModels`（账号多候选模型列表）。检索 `openAICompactFallbackSignal`、`isOpenAICompactModelFailure`、`prepareOpenAICompactFallbackRetry`、`resolveOpenAICompactFallbackModel`、`isExplicitOpenAIModelAvailabilityMessage`、`alreadyRetried`、`Gateway.OpenAICompactModel` 消费点均 0 命中（`OpenAICompactModel` 仅在 `platform/config` 定义与测试中出现，未被业务读取）。
- 缺失率来源：N=14，M=11
- 依赖阻塞：无
- 建议动作：如需 OpenAI `/responses/compact` 显式请求的"模型不可用→同账号换 `openai_compact_model` 重试一次"，需新增信号类型 + 重试编排并消费 `cfg.Gateway.OpenAICompactModel`（当前配置字段为死配置）；Anthropic 入站侧已有分块回退，不要混用。
- 置信度：high

### backend/internal/repository/usage_billing_batch_repo.go

- verdict: PARTIAL
- W 能力点：`(*usageBillingRepository).ApplyBatch(cmds)`：单事务内结算同一用户多条计费命令，结果与逐条 `Apply` 一致；`validateUsageBillingBatch`：混合用户/重复 (request_id,api_key_id)/空命令/非有限金额校验；`claimUsageBillingBatch`：多行 `INSERT ... ON CONFLICT DO NOTHING RETURNING` 去重认领 + 归档表命中判定与认领行回收；`queryUsageBillingFingerprints`、`usageBillingDuplicateOutcome`：指纹相同判已结算、不同判冲突；`groupUsageBillingAmounts`、`usageBillingAmount`、`usageBillingAmountGroup`、`mergeSortedIDs`：按行合并金额、保序推算每条结果；`applyUsageBillingBatchSubscriptions/Balance/APIKeys/APIKeyQuota/AccountQuotas`：合并后按命令顺序反推余额、透支、Key 额度耗尽、账号配额状态并在跨限时写 `SchedulerOutbox`；`accountQuotaDecimalState`/`crossed`/`queryAccountQuotaIncrementDecimal`：精确十进制配额状态。
- 本地对应：`backend/internal/application/service/usage_billing.go::UsageBillingBatchRepository`（接口含 `ApplyBatch`）、`::UsageBillingBatchOutcome`；`backend/internal/application/service/usage_billing_lane.go::(*UsageBillingLaneCombiner).execute/applyBatch`、`::NewUsageBillingLaneCombiner`（按用户分片合并、失败整批回落逐条 Apply）。但 `backend/internal/infrastructure/repository/` 检索 `ApplyBatch`、`BatchOutcome`、`claimUsageBillingBatch` 0 命中 —— 仓储实现完全缺失，`UsageBillingBatchRepository` 无具体类型实现，`NewUsageBillingLaneCombiner` 亦无调用点（合并通道当前是未接线代码）。本地仅逐条 `usage_billing_repo.go::(*usageBillingRepository).Apply` 与 `claimUsageBillingRequest` 可用。
- 缺失率来源：N=18，M=18
- 依赖阻塞：需实现 `UsageBillingBatchRepository`（依赖 `usage_billing_dedup`/`_archive` 表，本地迁移 071/073 已在）；实现后还需在 Wire 装配 `NewUsageBillingLaneCombiner` 并在结算入口切换。
- 建议动作：最高优先级之一。计费是正确性关键路径：要么补齐单事务批量实现并接线（严格对齐 `Apply` 的锁序 user_subscriptions→users→api_keys→accounts 与逐条结果语义），要么删除未使用的接口/通道，避免误以为批量结算已生效。
- 处理结果（2026-11-26）：**已按「删除未接线接口/通道」处置**。本地批量结算由 PostgreSQL WAL 持久队列（`usage_billing_queue*.go`，`billing.queue.enabled` 默认 true）承担：消费侧 `applyJobBatchFast` 单事务批结算，`applyAggregatedUsageBillingEffects` 覆盖订阅/余额/Key 额度/Key 限流/账号配额/用户平台配额全通道。未接线的 `service/usage_billing_lane.go` 与 `UsageBillingBatchRepository`/`UsageBillingBatchOutcome` 已删除（见 `docs/PORT_PROGRESS.md` 第 3 节 P1 收尾）。
- 置信度：high

### backend/internal/handler/admin/custom_admin_key_users.go

- verdict: PARTIAL
- W 能力点：`adminUserResponse(c,user)`：受限管理密钥访问用户接口时的字段白名单输出（`users.read` 才给 email/username/role/status/concurrency/rpm/last_active/时间戳，`users.balance.read` 才给 balance/frozen/total_recharged，`groups.read` 才给 allowed_groups/restrict_public_groups/group_rates），非受限走完整 `dto.UserFromServiceAdmin`。W 侧调用点：`handler/admin/user_handler.go:169`（GET /users 列表）、`:245`（GET /users/:id）。
- 本地对应：权限与路由已存在——`backend/internal/shared/adminaccess/catalog.go:52-53` 登记 `users.read`→`GET /users`、`GET /users/:id`、`users.balance.read`→`GET /users/:id/balance-history`，`backend/internal/transport/http/server/middleware/admin_auth.go:344` 用 `RouteAllowed` 做动作准入；但 `backend/internal/transport/http/handler/admin/user_handler.go::(*UserHandler).List`（L190）与 `::GetByID`（L243）无条件返回 `dto.UserFromServiceAdmin`，无 `adminaccess.RestrictedFromContext` 判断。检索 `adminUserResponse`、`scopedAdminUser`、`users.read`（handler 内）均 0 命中。
- 缺失率来源：N=1，M=1
- 依赖阻塞：无（`adminaccess.RestrictedFromContext`、`Policy.GlobalPermissions`、`dto.UserFromServiceAdmin` 均已具备）
- 建议动作：受限管理密钥持 `users.read` 时当前拿到完整用户 DTO（字段白名单缺失，属越权暴露面），建议按 W 语义补字段白名单函数并在 List/GetByID 使用。
- 置信度：high

### backend/internal/repository/custom_account_proxy_selection.go

- verdict: REAL_GAP
- W 能力点：`(*proxyRepository).SelectAccountProxy(ctx,mode)`：在调用方写事务内（`dbent.TxFromContext`）按 `random` / `least_used` 选出单个可用代理；`least_used` 取 `pg_advisory_xact_lock(742319830125)` 后按账户绑定计数升序选最空闲，锁持续到绑定提交，避免并发都看到同一空闲计数。
- 本地对应：无。检索 `SelectAccountProxy`、`pg_advisory_xact_lock`、`least_used`（仅 `backend/internal/application/service/custom_admin_key_proxy_selection.go:31` 的模式校验）——`backend/internal/application/service/custom_admin_key_proxy_selection.go::(*adminServiceImpl).scopedAccountProxySelection` 在 `random`/`least_used` 分支直接返回 400 `PROXY_AUTO_SELECTION_UNAVAILABLE`，注释明写"本地 ProxyRepository 尚无池内自动选择能力（无 SelectAccountProxy 等实现）"。`backend/internal/infrastructure/repository/proxy_auto_assignment_repo.go::SelectLeastLoadedActiveProxy` 是另一语义（settings 游标轮转 + 代理自动分配巡检），不按绑定计数取最空闲，也不接受 mode。
- 缺失率来源：N=1，M=1
- 依赖阻塞：需在 `proxyRepository` 增加事务内选择方法并让受限账户创建路径复用（现有 `scopedAccountProxySelection` 的拒绝分支即为接线点）。
- 建议动作：若管理端创建/更新账户的 `random`/`least_used` 代理模式需可用，补事务内选择实现并去掉 400 拒绝；否则保持显式拒绝并在前端提示不可用（当前行为是静默能力缺失下的显式报错，可接受但仍是能力缺口）。
- 置信度：high

### backend/internal/repository/custom_admin_key_group_capacity.go

- verdict: PARTIAL
- W 能力点：`(*groupRepository).ListScopedAdminCapacityGroupIDs(ctx)`：在数据库内先按 `groups.capacity.read` 的策略规则（AllGroups / GroupIDs / Platforms，多规则 OR）限定分组，再查账户与实时容量；缺 principal 返回 403。目的是受限管理密钥只能看到授权分组容量。
- 本地对应：端点与权限已存在——`backend/internal/transport/http/server/routes/admin.go:491` `groups.GET("/capacity-summary", h.Admin.Group.GetCapacitySummary)`，`backend/internal/shared/adminaccess/catalog.go:33` 登记 `groups.capacity.read`→`GET /groups/capacity-summary`；但 `backend/internal/transport/http/handler/admin/group_handler.go::(*GroupHandler).GetCapacitySummary`（L784）直接调 `h.groupCapacityService.GetAllGroupCapacity(ctx)`，`backend/internal/application/service/group_capacity_service.go::(*GroupCapacityService).GetAllGroupCapacity` 无 policy 入参、全量分组。检索 `ListScopedAdminCapacityGroupIDs`、`CapacityGroupIDs`、`RulesFor("groups.capacity.read")`、`ScopedAdmin.*Capacity` 0 命中。
- 缺失率来源：N=1，M=1
- 依赖阻塞：无（`adminaccess.FromContext` / `Policy.RulesFor` / `group.IDIn/PlatformIn` 均可复用）
- 建议动作：受限密钥调用该端点时当前返回全部分组容量（超出授权分组范围，属暴露面）；建议按 W 语义补仓储层 scoped 分组 ID 查询并让 capacity-summary 按策略分组过滤。
- 置信度：high

### backend/internal/repository/custom_proxy_search.go

- verdict: PARTIAL
- W 能力点：`proxyOptionSearchPredicate(search)`：代理选项搜索谓词——文本命中 name/host（`ContainsFold`），纯数字关键词同时命中端口（≤65535 `PortEQ`）与 ID（`IDEQ`），参数化；被 `custom_proxy_options.go` 的两个选项查询复用。
- 本地对应：`backend/internal/infrastructure/repository/proxy_repo.go::(*proxyRepository).ListWithFilters`（L321）与 `::ListWithFiltersAndAccountCount`（L359）搜索条件仅为 `proxy.NameContainsFold(search)`；`backend/internal/transport/http/handler/admin/proxy_handler.go::(*ProxyHandler).List` 透传 `search`。检索 `proxyOptionSearchPredicate`、`HostContainsFold`、`proxy.PortEQ`、`proxy.IDEQ` 0 命中；本地 `GET /proxies/all` 走 `ProxyService.ListActive` 无搜索参数。
- 缺失率来源：N=1，M=1
- 依赖阻塞：无（Ent 已生成 `proxy.HostContainsFold`/`PortEQ`/`IDEQ`）
- 建议动作：把代理列表/选项搜索从"仅名称"扩展为 name+host+数字端口/ID；若需管理端账号编辑的代理下拉搜索（W 的 custom_proxy_options 端点），还需一并核对 `/proxies/all` 是否接受 search。
- 置信度：high

## 本批汇总

| # | W 文件 | verdict | 缺失率 M/N | 依赖阻塞 | 优先级 |
| --- | --- | --- | --- | --- | --- |
| 1 | service/upstream_protocol_routing.go | PARTIAL | 5/7 | 无（缺 catalog/provider profile 抽象） | 中 |
| 2 | repository/channel_monitor_v2_aggregation.go | N/A | 14/14 | F2 冻结（不迁移） | — |
| 3 | service/openai_compact_fallback.go | PARTIAL | 11/14 | 无 | 中 |
| 4 | repository/usage_billing_batch_repo.go | PARTIAL | 18/18 | 需实现批量仓储 + Wire 接线 | 高 |
| 5 | handler/admin/custom_admin_key_users.go | PARTIAL | 1/1 | 无 | 高（越权暴露） |
| 6 | repository/custom_account_proxy_selection.go | REAL_GAP | 1/1 | 需新增事务内代理选择 | 中 |
| 7 | repository/custom_admin_key_group_capacity.go | PARTIAL | 1/1 | 无 | 高（越权暴露） |
| 8 | repository/custom_proxy_search.go | PARTIAL | 1/1 | 无 | 低 |

verdict 计数：EQUIV 0，REAL_GAP 1，PARTIAL 6，N/A 1。

未在本地找到任何等价实现的高风险点：
1. 计费批量结算（第 4 项）：接口 `UsageBillingBatchRepository` 与合并通道已就绪但仓储实现为 0，`NewUsageBillingLaneCombiner` 无调用点（死代码）；计费属正确性关键路径，须补齐或显式删除。**（2026-11-26 已处置：确认本地由 PostgreSQL WAL 持久队列承担批结算，未接线的内存合并器与接口已删除）**
2. 受限管理密钥字段/范围裁剪（第 5、7 项）：`users.read` 与 `groups.capacity.read` 已在权限目录开放路由，但本地用户 DTO 与分组容量均未按 principal 裁剪，受限密钥可见超出授权的字段与分组范围。
