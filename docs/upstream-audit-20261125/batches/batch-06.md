# batch-06 上游能力缺口甄别（只读）

- W 真源：`C:\Users\mkbk\AppData\Local\Temp\sub2api-w`（冻结 SHA 328db26f450edbdf9f8d4344a3ea903ac6396842）
- 本地 L：`f:\Programming_projects\IdeaProjects\sub2api-new2api`
- 映射：W `backend/internal/service/` → L `backend/internal/application/service/`；W `repository/` → L `infrastructure/repository/`；W `handler/` → L `transport/http/handler/`
- 说明：N = W 文件内导出符号 + 关键私有函数/方法/类型/常量计数；M = 本地已存在的等价符号数（EQUIV/PARTIAL 均给出 L 路径::符号名）。

### backend/internal/service/openai_codex_tool_names.go

- verdict: REAL_GAP
- W 能力点：
  - `codexReservedPythonToolName`/`codexPythonToolAlias`（"python" → "python__sub2api"）：规避 ChatGPT Codex 后端保留工具名；
  - `codexToolNameReverseKey`/`codexToolNameSessionKey`/`codexToolNameField`：别名反查表与会话级隔离；
  - `aliasOpenAIOAuthReservedToolNames`/`aliasOpenAIOAuthReservedToolName`/`collectOpenAIResponsesToolNameFields`/`aliasOpenAIOAuthReservedToolNamesBody`：先全量校验冲突再改写 tools/functions/tool_choice/allowed_tools/session.update/additional_tools/function_call 等所有声明与引用；
  - `containsASCIIFold`：1MiB 级请求体线性大小写折叠查找；
  - `setCodexToolNameReverse`/`storeCodexToolNameReverse`/`mergeCodexToolNameReverse`/`codexToolNameReverseFromContext`/`codexToolNameReverseForKey`/`updateCodexToolNameReverseForWSFrame`/`openAIWSFrameHasExplicitToolDeclarations`/`mergeCodexToolNameReverseMaps`：WS 帧（session.update vs response.create）反查表隔离与合并；
  - `restoreCodexToolNamesInJSON`/`restoreCodexToolNamesFromContext`/`restoreCodexToolNamesFromSSEContext`/`restoreCodexToolNameFields`：回程把 python__sub2api 还原为 python（Responses/Chat/Anthropic 各 envelope）。
- 本地对应：无。检索词：`aliasOpenAIOAuthReservedToolNames`、`codexReservedPythonToolName`、`python__sub2api`、`containsASCIIFold`、`restoreCodexToolNamesInJSON`、`updateCodexToolNameReverseForWSFrame`、`codexToolName|tool_name_reverse|reservedToolName`、service/handler 内 `"python"`（非测试）——均无匹配。唯一相关文件 `backend/internal/application/service/openai_tool_corrector.go::codexToolNameMapping`（第 16 行）是「Codex 原生工具名 → OpenCode 工具名」映射（apply_patch→edit 等），与保留名别名/回程还原无关。
- 缺失率来源：N=22（17 func + 4 const + 1 struct），M=0
- 依赖阻塞：无（依赖 `decodeOpenAIJSONUseNumber`、`firstNonEmptyString`、`openAICompatPayloadWithEventType` 等本地已有 helper）
- 建议动作：整文件移植；重点验证 tools/namespace/tool_choice.allowed_tools/session.update/input.additional_tools/function_call 六类声明点，以及 WS session.update 与 response.create 的隔离语义。
- 置信度：high

### backend/internal/service/openai_gateway_grok_model_input.go

- verdict: PARTIAL
- W 能力点：
  - `sanitizeGrokResponsesModelInput`：把 OpenAI/Chat 形态的历史回放项转换为 xAI ModelInput 可接受子集（role=tool/function→`function_call_output`、`agent_message`→user message、`text/input_text/output_text`→message、`custom_tool_call`/`tool_search_call`→`function_call`、清洗 assistant 输出、reasoning 去 status/null content、function_call 归并 arguments 与字段删除）；
  - `grokToolOutputImage`/`normalizeGrokToolOutput`/`stripGrokToolOutputImages`/`grokStructuredToolOutputString`/`extractGrokToolOutputImages`/`grokToolOutputImageURL`/`appendGrokToolOutputImageMessage`：xAI 要求 `function_call_output.output` 为字符串，把 read_file/Shell 图片 part 剥离并上浮为后续 user `input_image` 轮次；
  - `pairGrokReplayCallIDs`/`isGrokReplayCallType`/`isGrokReplayOutputType`：两遍配对 call_id，处理 output 先于 call、别名冲突、合成 ID；
  - `firstNonEmptyGrokString`/`firstNonNilGrokJSONValue`/`sanitizeGrokMessageContent`/`grokContentPartHasImageURL`/`grokStringValue`/`grokModelInputString`/`grokIsCompleteOutputMessage`/`collapseGrokAssistantOutputText`：内容清洗与序列化 helper。
- 本地对应（部分）：
  - `backend/internal/application/service/openai_grok_agent_message.go::normalizeGrokAgentMessages`（agent_message→message 单分支）；
  - `backend/internal/application/service/openai_gateway_grok.go::sanitizeGrokResponsesInput`（第 674 行，仅 additional_tools 提升）；
  - `backend/internal/application/service/openai_gateway_grok.go::sanitizeGrokResponsesModelCapabilities`（第 532 行）、`sanitizeGrokResponsesTools`（第 793 行）、`sanitizeGrokResponsesUnsupportedFields`（第 626 行）。
  - 缺失：ModelInput 回放转换主函数、call_id 配对、tool output 图片上浮、custom_tool_call→function_call 等。W 在 `service/openai_gateway_grok.go:601` 调用 `sanitizeGrokResponsesModelInput`，本地同管线（L `openai_gateway_grok.go:452-525`）无该步骤。
- 缺失率来源：N=19（18 func + 1 struct），M=3
- 依赖阻塞：无（`apicompat.AgentMessageText`、`isEmptyBase64DataURI`、`shouldStripOpenAIResponsesNonPairCallID` 本地已有）
- 建议动作：移植主转换函数与其 helper；补齐 `openai_gateway_grok_model_input_test.go` 覆盖（call/output 顺序、别名冲突、图片上浮）。
- 置信度：high

### backend/internal/handler/admin/scoped_admin_usage_response.go

- verdict: REAL_GAP
- W 能力点：
  - `scopedAdminUsageLogResponse(record *service.UsageLog) gin.H`：受限密钥只输出用量/计费快照/请求元数据白名单字段，并在 DTO 转换前把 `User/APIKey/Group/Subscription/Account` 置 nil，避免嵌套 DTO 携带原始密钥、用户余额等；
  - `adminUsageLogResponses(c, records)`：按 `adminaccess.RestrictedFromContext` 分流，受限走 scoped 投影，全权走 `dto.AdminUsageLog`；W `handler/admin/usage_handler.go:216` 使用。
- 本地对应：无。L `backend/internal/transport/http/handler/admin/usage_handler.go:211-215` 的 `List` 无条件 `dto.UsageLogFromServiceAdmin`，无受限分支；全仓 `RestrictedFromContext` 仅出现在 `custom_admin_key_statistics.go`/`custom_admin_key_openai.go`/`custom_admin_key_accounts.go`，usage handler 未参与。
- 路由证据（已核）：`GET /api/v1/admin/usage` 已在 L `backend/internal/transport/http/server/routes/admin.go:903`（`usage.GET("", h.Admin.Usage.List)`）注册；`adminaccess` 目录 `backend/internal/shared/adminaccess/catalog.go:58` 将 `GET /usage` 授予 global `usage.read`，即受限管理密钥可达该路由并拿到完整嵌套 DTO。
- 缺失率来源：N=2，M=0
- 依赖阻塞：需同时确认同族 `scoped_admin_content_response.go` / `scoped_admin_subscription_response.go`（其他批次负责）是否也缺失，避免只补 usage 造成响应族不一致。
- 建议动作：移植该文件并把 `usage_handler.go` 的出参改为 `adminUsageLogResponses(c, records)`；与 F6/F7 scoped 链路（commit a0e7cd4ba）保持同一 `RestrictedFromContext` 判定。
- 置信度：high

### backend/internal/handler/openai_cyber_allowlist.go

- verdict: REAL_GAP
- W 能力点：
  - `cyberPolicyLogOnly(c, apiKey)`：查询 `gatewayService.CyberPolicyLogOnly`，受信任/白名单用户（`cyber_policy_user_allowlist`）只记录不拦截；
  - `findBlockedCyberSessionForAPIKey(c, apiKey, body)`：apiKey 为空或 log-only 时返回空，否则调用 `findBlockedCyberSessionKey` 查会话封禁表。注释明确「HTTP 与 WebSocket 准入对受信任用户跳过既有封禁」。
- 本地对应：无等价实现。L `backend/internal/transport/http/handler/openai_gateway_cyber_policy.go:147::rejectIfCyberSessionBlocked` 只做「启用开关 + `CyberSessionBlockKey` + `IsCyberSessionBlocked` → 403」，不含受信任用户/白名单跳过；全仓检索 `CyberPolicyLogOnly`、`findBlockedCyberSessionKey`、`findBlockedCyberSessionForAPIKey`、`cyber_policy_user_allowlist`、`ParseCyberPolicyUserAllowlist`、`allowlistedUsers` 均无匹配。
- 路由证据：该文件不新增路由，作用于既有网关准入链（W 调用点 `handler/openai_gateway_handler.go:2689/4380/4571`）；本地对应准入函数已挂网关路由，缺的是「log-only/白名单」语义。
- 缺失率来源：N=2，M=0
- 依赖阻塞：需连带移植 W `service/cyber_policy_allowlist.go`（`CyberPolicyLogOnly`、allowlist 解析/缓存）、`SettingKeyCyberPolicyUserAllowlist` 设置项与设置读写 API；否则 handler 无法独立工作。
- 建议动作：作为「cyber 白名单/log-only」整体批次移植（service allowlist + setting + handler 准入），不能只加 handler 两个函数。
- 置信度：high

### backend/internal/handler/seedance.go

- verdict: PARTIAL
- W 能力点：
  - `(*OpenAIGatewayHandler).SeedanceTasks`：暴露 Ark 原生异步视频任务协议（`POST/GET/DELETE .../contents/generations/tasks[/:task_id]`），校验 Content-Type=application/json、要求 OpenAI/Composite 分组，按方法映射 `SeedanceEndpointCreate/Status/Delete` 与 `EndpointSeedanceTasks`（`/api/v3/contents/generations/tasks`），并 `setActualUpstreamEndpoint`；
  - `prepareSeedanceCompletionBilling`：只有上游返回 OutputTokens>0 才结算；用 `LoadGrokVideoPendingBilling`/`ClaimGrokVideoBilling` 认领 pending，合并 model/billing/upstream model，`StableGrokVideoBillingRequestID` 保证重复轮询共用去重键，`GrokVideoE2EDuration` 计 E2E 时长；明确禁止按时长或 Grok 每秒视频价推断 token。
  - 依赖：`service.SeedanceTaskKey`、`EndpointSeedanceTasks`、`GrokMediaEndpoint` 系列。
- 本地对应（部分）：
  - Seedance 模型与视频计费能力已存在于 `backend/internal/application/service/multimodal_media.go`：`DefaultMultimodalModelIDs()`（第 112 行，含 seedance/seedance2.0/2.5/dreamina-seedance-* 等 ID，129-141 行）、`MultimodalVideoBillingDurationSeconds`（第 842 行，处理 duration=-1 仅 Seedance）；通用视频端点 `/videos/generations|/videos/edits|/videos/extensions|/videos/:request_id` 已在 `backend/internal/transport/http/server/routes/gateway.go:412-416` 与 `:525-529` 注册，支持 `ResolveCustomModelVideoAPIType`（L `handler/agnes_video.go:35`）。
  - 缺失：Ark 原生 `/contents/generations/tasks` 路由（L routes 全文检索 `contents/generations|generations/tasks|Seedance` 无匹配）、`SeedanceTasks` handler、`EndpointSeedanceTasks`（L `handler/endpoint.go` 只有 EndpointVideos*）、`SeedanceTaskKey`、以及 `LoadGrokVideoPendingBilling`/`ClaimGrokVideoBilling`/`StableGrokVideoBillingRequestID`/`GrokVideoE2EDuration`（全仓无匹配）。
- 路由证据（W）：`backend/internal/server/routes/gateway.go:394-398`，对 `/api/v3`、`/v3`、`/v1`、`` 四个前缀注册 POST/GET/DELETE `/contents/generations/tasks`。本地 routes 无该 path。
- 缺失率来源：N=2（handler 方法 + billing 方法；另有 3 个依赖常量/函数），M=1（通用 Seedance 模型/视频计费路径）
- 依赖阻塞：需连带 `service.SeedanceEndpoint*`/`SeedanceTaskKey` 常量，以及 Grok/Seedance 视频 pending-billing 认领机制；仅加 handler 会编译失败。
- 建议动作：先确认是否需要 Ark 原生任务协议（客户端 compat 需求），再整体移植 endpoint 常量 + handler + pending billing 认领；否则可判定为「形态差异」而非必须缺口。
- 置信度：medium

### backend/internal/repository/account_repo_grok_models.go

- verdict: REAL_GAP
- W 能力点：
  - `errGrokCatalogInvalidJSON`；
  - `CompareAndSwapGrokObservedModels(ctx, id, expected, next)`：以 `UPDATE accounts SET extra = jsonb_set(..., '{grok_observed_models}', ...) WHERE id=$1 AND deleted_at IS NULL AND platform='grok' AND COALESCE(extra->'grok_observed_models','null')=$2` 做 CAS，成功后非事务内 `syncSchedulerAccountSnapshot`；
  - `grokCatalogJSONArg`：空值→`"null"`，非法 JSON 报错；`var _ service.GrokCatalogSnapshotRepository` 断言。
  - 上游依赖：W `service/grok_observed_models.go`（`scheduleGrokObservedModelsSync`、`syncGrokObservedModels`、`parseGrokObservedModels`、6h TTL）、`service/grok_model_catalog_store.go::PersistGrokCatalogObservation`、`service/grok_model_diagnostics.go`，以及 `admin_account.go` 清理该 Extra 键、`account_repo.go` 更新时保留该键。
- 本地对应：无。检索 `CompareAndSwapGrokObservedModels|GrokCatalogSnapshotRepository|grok_observed_models|GrokObservedModels|ObservedModels|observed_models` 全仓无匹配。本地有不同实现：`backend/internal/infrastructure/repository/account_repo_model_catalog.go:17::UpdateUpstreamModelCatalog`（写 `upstream_model_metadata`，generation+gating），`backend/internal/application/service/grok_model_catalog.go:96::GetGrokModelDiagnostics` 读取的是通用 `modelcatalog.ReadSnapshot(account.Extra)`，非 `grok_observed_models`。
- 缺失率来源：N=3（2 func + 1 var），M=0
- 依赖阻塞：强依赖整套 grok observed-models 子系统（service 抓取/合并/TTL/store 接口 + diagnostics 读取 + admin 清理），单独补 repo 方法无消费者。
- 建议动作：按「grok observed models 子系统」立项评估；若本地通用 `upstream_model_metadata` 方案已覆盖诊断需求，可在台账标注为设计差异（而非缺陷），但当前 CAS/平台门控/6h TTL 语义缺失。
- 置信度：high

### backend/internal/repository/custom_admin_key_group_models.go

- verdict: REAL_GAP
- W 能力点：
  - `ScopedAdminUpdateGroupModels(ctx, id, cfg)`：事务内 `FOR UPDATE` 锁行，`p.Policy.AllowsGroupConfig("groups.models.write", id, platform)` 校验，**只写 `model_allowlist` 一个字段**（避免完整 Update 覆盖并发变化或改费率），`enqueueSchedulerOutbox(GroupChanged)`；
  - `ScopedAdminListGroupModels(ctx, params, all, platform, status, search)`：在 DB 内按 `groups.models.read` + `groups.list.read` 规则构造 OR 谓词分页，总数只含授权分组；仅对 `groups.models.read` 允许的行二次加载 model_allowlist。
- 本地对应：无。检索 `ScopedAdminUpdateGroupModels|ScopedAdminListGroupModels|ScopedAdminGroupModels` 全仓无匹配；`backend/internal/shared/adminaccess/policy.go:114::AllowsGroupConfig` 存在但无调用者（仅定义）。
- 路由证据（强证据，存在安全风险）：
  - 本地注册 `backend/internal/transport/http/server/routes/admin.go:504` `groups.PUT("/:id", h.Admin.Group.Update)`（完整分组更新，含 `rate_multiplier`/`models_list_config` 等），且 `adminaccess/catalog.go:48` 把 `PUT /groups/:id` 映射到 `groups.models.write`；
  - 本地 `handler/admin` 目录内 `RestrictedFromContext` 仅出现在 `custom_admin_key_statistics.go` / `custom_admin_key_openai.go` / `custom_admin_key_accounts.go`，`group_handler.go` 无任何受限裁剪；
  - 本地注册的是 `GET /groups/:id/models-list-candidates`（`admin.go:494`），而 `catalog.go:47/50/57` 登记的 `GET /groups/:id/model-allowlist-candidates` 在 routes 中**未注册**（routes 全文检索 `model-allowlist` 无匹配）。
  - 结论：持有 `groups.models.write` 的受限管理密钥可调用完整 `PUT /api/v1/admin/groups/:id` 修改费率等敏感字段，缺少 W 的「仅写 model_allowlist」隔离。
- 缺失率来源：N=2，M=0
- 依赖阻塞：需同时移植 W `service/custom_admin_key_group_models.go`（`ScopedAdminUpdateGroupModels`/`ScopedAdminListGroupModels` 服务层 + 归一化校验）与 W handler `handler/admin/custom_admin_key_group_models.go`（`ScopedAdminKeyGroupModels` 路由拦截 + `scopedAdminGroupReadDTO`），以及 W routes 的 `GET /groups/:id/model-allowlist-candidates` 注册。
- 建议动作：最高优先级修复（权限提升面）。三件套一起做：路由注册改名/补齐 + handler 拦截（Abort 后走 scoped 逻辑）+ repository 事务单字段写入。
- 置信度：high

### backend/internal/repository/custom_proxy_options.go

- verdict: REAL_GAP
- W 能力点：
  - `ListOptions(ctx, params, search)`：仅 `status=active`，DB 内分页，只投影 ID/Name/Protocol/Host/Port/Status/ExpiresAt 公开字段（不含认证凭证）；
  - `SampleOptions(ctx, search)`：先过滤「active 且未过期」全池并计数，再由 DB `ORDER BY RANDOM() LIMIT 50` 取候选；注释明确禁止先固定分页再洗牌。
- 本地对应：无。`backend/internal/infrastructure/repository` 中 `proxyRepository` 方法清单（`proxy_repo.go` + `proxy_auto_assignment_repo.go`）不含 `ListOptions`/`SampleOptions`/`proxyOptionSearchPredicate`；全仓检索 `ListProxyOptions|SampleProxyOptions|proxies/options|proxy-options` 无匹配（W 侧对应 service `custom_proxy_options.go`、handler `custom_admin_key_proxies.go` 亦无本地版本）。
- 路由证据：本地 `backend/internal/transport/http/server/routes/admin.go:692-711` 的 `/proxies` 路由块只有 `GET ""/all/auto-assignment/data/:id/:id/stats/:id/accounts`、`POST/PUT/DELETE` 等，**无 `/proxies/options`**；W 权限测试引用 `GET /api/v1/admin/proxies/options`（W `routes/custom_admin_key_access_test.go:414`）。本地 `adminaccess/catalog.go:49` 只把 `GET /proxies`、`/proxies/all`、`/proxies/:id` 授予 `proxies.read`。
- 缺失率来源：N=2，M=0
- 依赖阻塞：需连带 service `ListProxyOptions`/`SampleProxyOptions`、handler `ScopedAdminKeyProxyOptions`（受限字段裁剪）与 `/proxies/options` 路由注册；否则 repository 方法无调用者。
- 建议动作：作为「受限代理候选」三件套移植；注意分页/抽样语义与凭证字段裁剪，避免受限密钥读到 proxy 认证凭证。
- 置信度：high

## 本批汇总

| # | W 文件 | verdict | N | M | 本地 EQUIV/PARTIAL 落点 | 路由已注册？ |
|---|---|---|---|---|---|---|
| 1 | service/openai_codex_tool_names.go | REAL_GAP | 22 | 0 | 无（`openai_tool_corrector.go` 为无关映射） | 非路由文件 |
| 2 | service/openai_gateway_grok_model_input.go | PARTIAL | 19 | 3 | `openai_grok_agent_message.go::normalizeGrokAgentMessages`；`openai_gateway_grok.go::sanitizeGrokResponsesInput/ModelCapabilities` | 非路由文件 |
| 3 | handler/admin/scoped_admin_usage_response.go | REAL_GAP | 2 | 0 | 无（`usage_handler.go:211` 无受限分支） | 是：`admin.go:903` GET /admin/usage |
| 4 | handler/openai_cyber_allowlist.go | REAL_GAP | 2 | 0 | 无（`rejectIfCyberSessionBlocked` 只拦截不豁免） | 非新增路由（既有网关准入链） |
| 5 | handler/seedance.go | PARTIAL | 2 | 1 | `multimodal_media.go::DefaultMultimodalModelIDs/MultimodalVideoBillingDurationSeconds`（通用视频路径） | 否：无 `/contents/generations/tasks`；本地走 `gateway.go:412-416/525-529` `/videos/*` |
| 6 | repository/account_repo_grok_models.go | REAL_GAP | 3 | 0 | 无（`account_repo_model_catalog.go::UpdateUpstreamModelCatalog` 写 `upstream_model_metadata`，非 `grok_observed_models`） | 非路由文件 |
| 7 | repository/custom_admin_key_group_models.go | REAL_GAP | 2 | 0 | 无（`AllowsGroupConfig` 有定义无调用） | 是：`admin.go:504` PUT /admin/groups/:id（完整更新，无 scoped 拦截）；`model-allowlist-candidates` 未注册 |
| 8 | repository/custom_proxy_options.go | REAL_GAP | 2 | 0 | 无（proxyRepository 无 ListOptions/SampleOptions） | 否：`admin.go:692-711` 无 `/proxies/options` |

- 计数：EQUIV 0 / REAL_GAP 6 / PARTIAL 2 / N/A 0
- 最高优先级：**#7 custom_admin_key_group_models.go** —— 本地 `PUT /api/v1/admin/groups/:id` 已注册且被 `groups.models.write` 授权，但 group handler 无受限拦截，受限管理密钥可越权修改分组费率等敏感配置；其次 **#3 scoped_admin_usage_response.go**（受限密钥经 `/usage` 拿到含关联对象的完整 DTO）。
- 同族关系提示：`scoped_admin_content_response.go` / `scoped_admin_subscription_response.go` 与 #3 同属 scoped 响应族（其他批次负责），建议统一在 `RestrictedFromContext` 判定下收口；#7/#8 与 W `service/custom_admin_key_group_models.go`、`service/custom_proxy_options.go`、`handler/admin/custom_admin_key_group_models.go`、`handler/admin/custom_admin_key_proxies.go` 成组，单独移植任一文件都会编译/无消费者。
