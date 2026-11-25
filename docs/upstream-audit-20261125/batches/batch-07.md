# batch-07 上游能力缺口甄别（只读）

- W 真源：`C:\Users\mkbk\AppData\Local\Temp\sub2api-w`（冻结 SHA 328db26f450edbdf9f8d4344a3ea903ac6396842）
- 本地 L：`f:\Programming_projects\IdeaProjects\sub2api-new2api`
- 映射：W `backend/internal/service/` → L `backend/internal/application/service/`；W `backend/internal/handler/` → L `backend/internal/transport/http/handler/`
- 说明：N = W 文件内导出符号 + 关键私有函数/方法/类型/常量计数；M = 本地已存在的等价符号数（EQUIV/PARTIAL 均给出 L 路径::符号名）。
- 判定词表：`EQUIV` / `REAL_GAP` / `PARTIAL` / `N/A`。

### backend/internal/service/backup_restore_state.go

- verdict: REAL_GAP
- W 能力点：
  - `beginBackupRestore(ctx, id)`：在备份记录锁内加载 records，只允许 `Status == "completed"` 的备份进入恢复；`RestoreStatus == "running"` 时返回 `ErrRestoreInProgress`；成功时写入 `RestoreStatus="running"`、`RestoreStartedAt=time.Now()`、清空 `RestoreError` 并落库。
  - `saveRestoreRecord(ctx, record)`：恢复状态回写的单写者 CAS。`RestoreStatus != "completed"` 且 `RestoreStartedAt` 已被新恢复覆盖时返回 `infraerrors.Conflict("BACKUP_RESTORE_STATE_CHANGED", ...)`，避免失败/panic 的恢复把已被移除或已被新恢复接管的记录复活；`completed` 时保留数据库中的 `MonthlyArchive`、`ExpiresAt=""`，并在记录被整库恢复回滚删除后重新注册该已完成快照。
- 本地对应：无。检索词：`beginBackupRestore`、`saveRestoreRecord`、`BACKUP_RESTORE_STATE_CHANGED`、`RestoreStartedAt`、`MonthlyArchive`、`lockBackupRecordUpdates`、`loadRecordsLocked`——前三者与后三者（W 侧 `lockBackupRecordUpdates`）无匹配；`RestoreStartedAt`/`MonthlyArchive` 无匹配。
  - 本地只有 `backend/internal/application/service/backup_service.go:45` 的 `ErrRestoreInProgress`，`StartRestore`（`backup_service.go:947-1014`）用进程内 `s.restoring` 布尔做互斥，随后 `record.RestoreStatus="running"` 直接 `saveRecord`；`executeRestore`（`1017-1079`）各分支直接覆盖整条记录。
  - 本地 `saveRecord`（`backup_service.go:1342-1368`）为「按 ID 全量覆盖 + 追加」的 last-writer-wins，无版本/时间戳冲突检测；`BackupRecord`（`backup_service.go:108-126`）字段无 `RestoreStartedAt`、无 `MonthlyArchive`。
- 缺失率来源：N=2（2 私有方法），M=0
- 依赖阻塞：`MonthlyArchive`（月度归档）字段与持久化在本地不存在；若只想补 CAS 单写者语义，需先给 `BackupRecord` 增加 `RestoreStartedAt`，否则无法判定恢复所有权。W 的 `backup_recovery_test.go` 场景本地亦无对应测试。
- 建议动作：先与月度归档功能（其他批次/同步项）确认取舍；独立可做的部分是 `RestoreStartedAt` + `saveRestoreRecord` CAS + `beginBackupRestore` 原子进入，替换 `StartRestore`/`executeRestore` 的 `saveRecord` 直写，并补「并发第二个恢复 / 失败回写不复活记录」回归。
- 置信度：high

### backend/internal/service/custom_admin_key_group_models.go

- verdict: REAL_GAP
- W 能力点：
  - `ScopedAdminUpdateGroupModels(ctx, id, cfg)`：simple-mode 分组操作校验（`ValidateSimpleModeGroupOperation(AdminGroupOperationCompositeRoute)`）；模型数 ≤1024、每个模型 ID 非空且 ≤512；断言 `s.groupRepo` 实现 `ScopedAdminUpdateGroupModels`（否则 503 `SCOPED_GROUP_MODELS_UNAVAILABLE`）；`normalizeGroupModelAllowlist` 归一化后调用仓储；仅仓储提交成功后 `authCacheInvalidator.InvalidateAuthCacheByGroupID`。
  - `ScopedAdminListGroupModels(ctx, params, all, platform, status, search)`：同样的 simple-mode 校验 + 仓储 scoped 分页查询断言，返回仅授权分组范围内的列表与总数。
- 本地对应：无。检索词：`ScopedAdminUpdateGroupModels`、`ScopedAdminListGroupModels`、`SCOPED_GROUP_MODELS`、`ValidateSimpleModeGroupOperation`、`AdminGroupOperationCompositeRoute`——全仓无匹配。
  - 本地具备可复用的类型与 helper：`backend/internal/domain/model_allowlist.go::GroupModelAllowlist`、`backend/internal/application/service/group_model_allowlist.go:28::normalizeGroupModelAllowlist`、`backend/internal/application/service/admin_service.go:692::authCacheInvalidator` 与 `backend/internal/application/service/admin_group.go:1083/1207::InvalidateAuthCacheByGroupID`；但无 scoped 入口，`backend/internal/transport/http/handler/admin/group_handler.go` 也完全没有 `RestrictedFromContext` 分支（受限密钥走通用 `PUT /groups/:id`，不校验分组归属）。
  - 仓储层 `ScopedAdminUpdateGroupModels`/`ScopedAdminListGroupModels` 本地亦不存在（与 batch-06 #47 结论一致）。
- 缺失率来源：N=2（2 个 scoped 方法），M=0
- 依赖阻塞：① W `admin_group.go:26::ValidateSimpleModeGroupOperation` + `AdminGroupOperation`/`AdminGroupOperationCompositeRoute` 枚举本地缺失（属 simple-mode 管理端族，其他批次）；② 仓储 scoped 方法（batch-06 #47 REAL_GAP）；③ W `handler/admin/custom_admin_key_group_models.go`（MANIFEST #64）与路由 `GET /groups/:id/model-allowlist-candidates` 本地缺失。
- 建议动作：与该族一起移植（service + repository + handler + route），否则任一单独文件无消费者；重点补「受限密钥只能看见/修改授权分组」的仓储内过滤与 `groups.models.write` 越权回归。
- 置信度：high

### backend/internal/service/custom_proxy_options.go

- verdict: REAL_GAP
- W 能力点：
  - `ListProxyOptions(ctx, page, pageSize, search)`：为受限管理密钥提供有界、无认证凭证的代理候选分页（断言 `proxyRepo` 实现 `ListOptions`，缺失返回「代理分页查询不可用」）。
  - `SampleProxyOptions(ctx, search)`：为不支持分页的受限客户端提供全池随机候选（断言 `SampleOptions`）。
- 本地对应：无。检索词：`ListProxyOptions`、`SampleProxyOptions`、`ListOptions`、`SampleOptions`、`proxy-options`、`proxies/options`——全仓无匹配。
  - 本地 `backend/internal/application/service/proxy_service.go:17-38::ProxyRepository` 方法集只有 `List`/`ListWithFilters`/`ListWithFiltersAndAccountCount`/`ListActive...`，无 `ListOptions`/`SampleOptions`；仓储实现 `backend/internal/infrastructure/repository/proxy_repo.go:307::List` 亦无选项查询。
  - 受限密钥当前走通用 `GET /proxies`（`backend/internal/transport/http/server/routes/admin.go:692-711`），`backend/internal/transport/http/handler/admin/proxy_handler.go:127-151::List` 无条件输出 `dto.ProxyWithAccountCountFromServiceAdmin`（含 `username`/`password`，见同文件 34-35 行 DTO），且全局无 `RestrictedFromContext` 裁剪。
- 缺失率来源：N=2（2 个方法），M=0
- 依赖阻塞：① 仓储 `ListOptions`/`SampleOptions` + 搜索谓词（batch-06 #48、batch-03 `proxyOptionSearchPredicate` 均判缺失）；② W `handler/admin/custom_admin_key_proxies.go`（MANIFEST #65）与 `/proxies/options` 路由本地缺失。
- 建议动作：与 repository + handler 同批移植，在受限分支改用选项接口并确保响应剔除认证凭证；补「受限密钥读 /proxies 不应拿到 username/password」的安全回归。
- 置信度：high

### backend/internal/service/grok_stream_idle.go

- verdict: PARTIAL
- W 能力点：
  - `defaultGrokStreamIdleTimeout = 180s`、`grokStreamIdleCooldown = 2min`：当 `gateway.stream_data_interval_timeout == 0` 时给 Grok 单独兜底 180s，避免悬停 SSE 永不释放；空闲失败后冷却 2 分钟而非完整调度冷却。
  - `resolveGrokStreamIdleTimeout(cfgSec)`：>0 用全局配置，否则 Grok 180s 默认。
  - `grokStreamIdleFailoverError(account, idle)`：构造 502 `{"error":{"code":"empty_upstream",...}}` 的 `UpstreamFailoverError`，带 `SafeToFailoverAfterWrite: true`、`RetryableOnSameAccount: account.Platform == PlatformGrok`、`RequestScopedTransient: true`、`SameAccountRetryMax: 1`、`SameAccountRetryDeadline: now+idle`，使同一请求最多同账号重放一次后换号。
- 本地对应（分支内嵌，部分）：`backend/internal/application/service/openai_gateway_response_handling.go:183-190` 计算 `streamInterval`（`s.cfg.Gateway.StreamDataIntervalTimeout > 0` 才启用）、`:930-957` ticker 超时分支（`Stream data interval timeout` 日志 + `rateLimitService.HandleStreamTimeout` + `sendErrorEvent("stream_timeout")` + 返回 error）。
  - 缺失 1：无 Grok 专属兜底——`streamInterval` 仅在配置 >0 时启用，配置 0 时所有平台（含 Grok）完全禁用空闲检测，W 的 180s Grok-only 默认不存在。
  - 缺失 2：失败形状不同——本地返回 `fmt.Errorf("stream data interval timeout")`，不产生 `empty_upstream` 502 与 `SafeToFailoverAfterWrite`。
  - 缺失 3：`UpstreamFailoverError`（`backend/internal/application/service/gateway_service.go:664-680`）无 `RequestScopedTransient`/`SameAccountRetryMax`/`SameAccountRetryDeadline`；同账号重试预算语义无法表达（仅有 `RetryableOnSameAccount`、`SameAccountRetryDelay`、`Scope`）。
  - 缺失 4：WS HTTP bridge 的读循环 `backend/internal/application/service/openai_ws_http_bridge.go:574`（`for scanner.Scan()`）无空闲 ticker，Grok WS 桥接路径不受 `StreamDataIntervalTimeout` 保护。
  - 缺失 5：`grokStreamIdleCooldown` 无对应常量/调用。
- 缺失率来源：N=4（2 const + 1 func + 1 func），M=0（本地同区域只有通用超时分支，非该文件符号）
- 依赖阻塞：需先给 `UpstreamFailoverError` 增加 `RequestScopedTransient`/`SameAccountRetryMax`/`SameAccountRetryDeadline` 并在 handler 侧消费（W `openai_gateway_response_handling.go:186/1021` 调用点本地同文件位置结构不同）。
- 建议动作：在本地 `openai_gateway_response_handling.go` 的分支内把 `resolveGrokStreamIdleTimeout` 与 `grokStreamIdleFailoverError` 作为 Grok 特化接入（保留通用路径），并给 WS bridge 桥接循环补同一空闲预算；同步移植 `grok_stream_idle_test.go`。
- 置信度：high

### backend/internal/service/group_codex_models_manifest.go

- verdict: REAL_GAP
- W 能力点：
  - `maxCodexModelsManifestAccounts = 10`：每组 pinned 账号上限。
  - `normalizeCodexModelsManifestConfig(platform, cfg)`：非 OpenAI 平台落库为零值配置（静默归一而非拒绝）；账号 ID 去重保序、丢弃 ≤0；禁用时保留账号列表以便重新启用不丢选择。
  - `validateCodexModelsManifestConfig(ctx, groupID, cfg)`：启用时要求 ≥1 个账号、≤10 个账号、每个账号必须是该分组内 `IsActive()` 且 `Platform == PlatformOpenAI` 的成员；失败返回 400 `INVALID_CODEX_MODELS_MANIFEST_CONFIG`，永不落库。
- 本地对应：无。检索词：`normalizeCodexModelsManifestConfig`、`validateCodexModelsManifestConfig`、`maxCodexModelsManifestAccounts`、`INVALID_CODEX_MODELS_MANIFEST_CONFIG`、`CodexModelsManifestConfig`、`FallbackToScheduler`、`pinned_account`——仅命中 `backend/internal/domain/codex_models_manifest_config.go:6::GroupCodexModelsManifestConfig`（纯类型声明，全仓无其他引用，属孤立类型），以及 `migrations/033_ops_monitoring_vnext.sql:152` 的无关 `pinned_account_id`。
  - 本地 service `Group`（`backend/internal/application/service/admin_service.go:286` 附近分组输入）无该配置字段，`admin_group.go` 无任何 `Codex|Manifest` 分支，即 pinned-accounts manifest 能力整体未落地。
- 缺失率来源：N=3（1 const + 2 func），M=0
- 依赖阻塞：需 service `Group` 结构体字段 + admin 创建/更新入参与校验调用点 + 上游 `/models` 拉取的 pinned-account 调度实现（W 其他文件）；仅移植本文件会留下无消费者的校验函数。
- 建议动作：先把 `Group` 字段与 admin 请求/响应接线落地，再接 `normalize/validate`；复用现成 `accountRepo.ListByGroup` 做成员校验，并清理或正式启用 domain 中的孤立类型，避免二次定义。
- 置信度：high

### backend/internal/service/openai_responses_orphan_precheck.go

- verdict: REAL_GAP
- W 能力点：
  - `openAIResponsesInputMayNeedOrphanCleanup(body)`：在不解码整包的前提下，用字节级扫描判定「孤儿 tool-output 清洗一定是 no-op」，从而跳过 map 解码/序列化热路径。规则：`input` 必须是数组；非合法 JSON、首键非 `{`、`input` 索引异常 → 保守走解码；`input`/`previous_response_id` 重复或转义键 → 保守；存在非空 `previous_response_id` → 直接 false；否则逐项扫描，仅当存在 `isCodexToolCallOutputItemType` 类型的对象项时返回 true。
  - `visitOpenAIResponsesOrphanPrecheckFields(object, visit)`：不物化无关字符串（含大段转义内容）的对象字段遍历器，转义键直接放弃快速路径。
- 本地对应：无。检索词：`openAIResponsesInputMayNeedOrphanCleanup`、`visitOpenAIResponsesOrphanPrecheckFields`、`sanitizeOpenAIResponsesOrphanToolOutputs`、`openAIResponsesInputMayNeedTruncation`、`openAIWSPayloadStringView`、`MayNeedOrphan`——全仓无匹配；`openAIWSPayloadStringView` 仅 W 使用，本地只有 `skipOpenAIWSJSONSpace`/`scanOpenAIWSJSONString`/`skipOpenAIWSJSONValue`（`backend/internal/application/service/openai_ws_http_bridge.go:139-191`）等底层原语。
  - 本地 WS 入站规范化 `backend/internal/application/service/openai_ws_forwarder_ingress.go:399::normalizeOpenAIOAuthReplayHistoryForAccount` → `backend/internal/application/service/openai_oauth_replay_history.go:13-30` 只做 reasoning content 剥离与 web-search 历史归一，无孤儿 tool-output 清洗。
  - 本地存在但方向不同的孤儿处理：`backend/internal/application/service/openai_ws_forwarder_payload.go:632::sanitizeOpenAIWSHistoricalReplayToolCalls`（丢弃回放历史中无对应 output 的 tool-call 上下文项），`backend/internal/shared/apicompat/responses_to_anthropic_request.go:392`（Responses→Anthropic 翻译时丢弃孤立 tool_result）——均不是本文件所服务的 OAuth Responses 请求体清洗。
- 缺失率来源：N=2（2 私有函数），M=0
- 依赖阻塞：本文件是其前置优化门控，真正的清洗器 `sanitizeOpenAIResponsesOrphanToolOutputs` / `openAIResponsesInputMayNeedTruncation`（W `service/openai_responses_input_compat.go`，MANIFEST #59）本地同样缺失；单独移植 precheck 无消费者（W 调用点在 `service/openai_gateway_request_body.go:1739-1755`、`service/openai_gateway_forward.go:720-728`，本地对应管线未落地）。
- 建议动作：与 `openai_responses_input_compat.go` 成组移植，并在本地 WS/HTTP 规范化链路上接入「先 precheck 再解码」；移植 W 的 `openai_responses_orphan_precheck_test.go` + benchmark 以锁定保守回退语义（重复键、转义键、畸形 JSON）。
- 置信度：high

### backend/internal/handler/admin/scoped_admin_subscription_response.go

- verdict: REAL_GAP
- W 能力点：
  - `scopedAdminWriteOnly(c, readPermission)`：受限密钥缺少读权限（不在 `Policy.GlobalPermissions`）时返回 true。
  - `adminSubscriptionResponse(c, data)`：非受限直接原样返回；受限则 `json.Marshal` 后经 `projectSubscriptionJSON` 做字段白名单投影（缓存重放同样受裁剪）。
  - `projectSubscriptionJSON(raw, readable)`：数组递归；批量结果保留 `subscriptions/success_count/created_count/reused_count/failed_count/errors/statuses`；单条订阅始终保留 `id`，仅当有 `subscriptions.read` 才输出 `user_id/group_id/starts_at/expires_at/status/*_window_start/*_usage_usd/created_at/updated_at/revoked_at/assigned_by/assigned_at/notes`，否则只确认订阅 ID。
- 本地对应：无。检索词：`projectSubscriptionJSON`、`adminSubscriptionResponse`、`scopedAdminWriteOnly`、`subscriptions.read`、`UserSubscriptionFromServiceAdmin`——前三个无匹配；`subscriptions.read` 只出现在权限目录 `backend/internal/shared/adminaccess/catalog.go:65`。
  - 本地 `backend/internal/transport/http/handler/admin/subscription_handler.go` 所有出参直接 `dto.UserSubscriptionFromServiceAdmin`（92-99、114、152-168、195、225、258、295、315-317、337-341），无受限分支；DTO `backend/internal/transport/http/handler/dto/types.go:714,726-743` 含 `daily_usage_usd` 等用量以及用户/分组/分配人/备注字段。
  - 路由证据：`backend/internal/transport/http/server/routes/admin.go:879-897` 注册 `GET /subscriptions`、`/subscriptions/:id`、`/subscriptions/:id/progress`、`GET /groups/:id/subscriptions`、`GET /users/:id/subscriptions`；`adminaccess` 将上述路径统一授予 global `subscriptions.read`（catalog.go:65），中间件 `backend/internal/transport/http/server/middleware/admin_auth.go:344` 仅按 `RouteAllowed` 路径放行 → 受限管理密钥可直达并拿到完整订阅 DTO（含用量、user_id、assigned_by、notes）。
  - 本地已有同类 scoped 投影先例可复用：`backend/internal/transport/http/handler/admin/custom_admin_key_statistics.go:135::scopedUsageDTO`（账户用量按权限投影），但未应用于订阅。
- 缺失率来源：N=3（3 私有函数），M=0
- 依赖阻塞：无硬阻塞（`adminaccess.RestrictedFromContext`、`adminaccess.Policy.GlobalPermissions` 本地已有）；需与 batch-06 #3 `scoped_admin_usage_response.go`、MANIFEST #66 `scoped_admin_content_response.go` 统一收口，避免只补订阅造成响应族不一致。
- 建议动作：移植本文件并把 `subscription_handler.go` 的 `response.Success` 出参改为 `adminSubscriptionResponse(c, ...)`（批量分配结果同时投影）；补「无 subscriptions.read 的受限密钥只见 id」「批量结果字段白名单」「缓存重放同样裁剪」回归。
- 置信度：high

### backend/internal/service/antigravity_bare429_scope.go

- verdict: PARTIAL
- W 能力点：
  - `antigravityBare429CooledAccountKey`：在请求的 gin context 上记录本请求已为「裸 429」冷却的账号 ID。
  - `isBareAntigravity429(statusCode, body)`：429 且 body 无 `error.details`、无 `ParseGeminiRateLimitResetTime` 可解析重置时间，才算「裸 429」（Google 对单个过大/不可服务请求也回裸 429，不能当成账号被限流）。
  - `claimBare429Cooldown(c, accountID)`：一个请求最多为一个账号因裸 429 冷却；同请求后续命中其他账号的裸 429 只换号不冷却，避免一次请求把共享池全打挂。
  - `(s *AntigravityGatewayService) handleUpstreamErrorAfterRetryLoop(...)`：重试循环交回的响应若是裸 429 且本请求未持有该账号的冷却 claim，则跳过 `handleUpstreamError`（不冷却），否则委托原有处理。
- 本地对应（分支内嵌，但不含该边界语义）：`backend/internal/application/service/antigravity_gateway_retry.go:1187-1268::handleUpstreamError`、`antigravity_gateway_retry.go:1101-1143::handleModelRateLimit`。
  - 本地 429 分支（`antigravity_gateway_retry.go:1219-1258`）对所有 429 一律 `setAntigravityModelRateLimits`（模型级）或 `accountRepo.SetRateLimited`（账号级兜底），无「裸 429」分类，也没有「每请求最多冷却一个账号」的 claim；即 W 要抑制的行为在本地正是默认行为（过度冷却）。
  - context-key claim、`handleUpstreamErrorAfterRetryLoop` 变体本地不存在；检索词 `isBareAntigravity429`、`claimBare429Cooldown`、`handleUpstreamErrorAfterRetryLoop`、`bare429`、`Bare429` 及 glob `backend/**/antigravity_bare429*` 均无匹配。
  - 相近但不同：`antigravity_gateway_retry.go:721-726::isURLLevelRateLimit` 用 `"Resource has been exhausted"` 且不含 `"capacity on this model"` 判 URL 级限流并切换 URL（`:101-116`），不涉及账号冷却抑制。
- 缺失率来源：N=4（1 const + 3 func），M=0
- 依赖阻塞：无外部依赖阻塞（`ParseGeminiRateLimitResetTime`、`gin.Context`、`logger.LegacyPrintf`、`handleModelRateLimitResult` 本地均有）；W 的 `antigravity_bare429_after_loop_test.go`、`antigravity_bare429_request_scope_test.go` 本地不存在，需要一并移植。
- 建议动作：在本地 `handleUpstreamError` 前加裸 429 判定与 claim（context key 存 account ID），并在 compat/Gemini/Claude 三条「重试循环后处理」调用点改用 `handleUpstreamErrorAfterRetryLoop`；重点验证「同一 2MB 请求连续命中多账号时只冷却第一个账号」的回归。
- 置信度：high

## 本批汇总

| # | W 文件 | verdict | N | M | 依赖阻塞 | 本地行为证据 |
| --- | --- | --- | --- | --- | --- | --- |
| 1 | service/backup_restore_state.go | REAL_GAP | 2 | 0 | 需 MonthlyArchive 字段 + RestoreStartedAt（本地 BackupRecord 无） | `application/service/backup_service.go:947-1014` 用进程内布尔 + `saveRecord:1342-1368` last-writer-wins，无 CAS |
| 2 | service/custom_admin_key_group_models.go | REAL_GAP | 2 | 0 | 需 ValidateSimpleModeGroupOperation（W admin_group.go:26）+ 仓储 scoped 方法（batch-06 #47）+ handler/route（#64） | 本地仅有 `normalizeGroupModelAllowlist`（group_model_allowlist.go:28）与通用 `PUT /groups/:id`（group_handler.go，无 RestrictedFromContext） |
| 3 | service/custom_proxy_options.go | REAL_GAP | 2 | 0 | 需仓储 ListOptions/SampleOptions（batch-06 #48）+ handler `custom_admin_key_proxies.go`（#65） | `proxy_service.go:17-38` ProxyRepository 无选项方法；受限密钥走 `proxy_handler.go:127-151` 输出含 username/password |
| 4 | service/grok_stream_idle.go | PARTIAL | 4 | 0 | 需 UpstreamFailoverError 增 RequestScopedTransient/SameAccountRetryMax/Deadline 及 handler 消费 | 通用分支存在：`openai_gateway_response_handling.go:183-190/930-957`；缺 Grok 180s 默认、empty_upstream failover、WS bridge（`openai_ws_http_bridge.go:574`）无 ticker |
| 5 | service/group_codex_models_manifest.go | REAL_GAP | 3 | 0 | 需 service Group 字段 + admin 接线 + pinned-account manifest 拉取链路；仅存孤立 domain 类型 | `domain/codex_models_manifest_config.go:6` 类型无任何引用；`admin_group.go` 无 Codex/Manifest 分支 |
| 6 | service/openai_responses_orphan_precheck.go | REAL_GAP | 2 | 0 | 需 `openai_responses_input_compat.go`（MANIFEST #59）清洗器 + 接入 WS/HTTP 规范化（W openai_gateway_request_body.go:1739-1755） | 本地 `openai_oauth_replay_history.go:13-30` 仅剥 reasoning content；孤儿处理见 `openai_ws_forwarder_payload.go:632`（方向不同） |
| 7 | handler/admin/scoped_admin_subscription_response.go | REAL_GAP | 3 | 0 | 无硬阻塞；需与 #3 usage、#66 content scoped 响应族统一 | `subscription_handler.go:92-99...337-341` 直接输出 `dto.UserSubscriptionFromServiceAdmin`（含 usage/user/notes）；路由 admin.go:879-897 + catalog.go:65 授权受限密钥可达 |
| 8 | service/antigravity_bare429_scope.go | PARTIAL | 4 | 0 | 无（本地 helper 齐备），需一并移植两个 bare429 测试 | `antigravity_gateway_retry.go:1219-1258` 对所有 429 无条件冷却，无 bare 分类/claim/after-loop 变体 |

- verdict 计数：EQUIV 0，REAL_GAP 6，PARTIAL 2，N/A 0。
- 最高优先级缺口：
  1. **#7 scoped_admin_subscription_response.go**（安全/越权信息暴露）：受限管理密钥已可经 `/subscriptions`、`/groups/:id/subscriptions`、`/users/:id/subscriptions` 读取完整 `user_id`/`usage_usd`/`assigned_by`/`notes`；只需 handler 投影即可修复，成本最低、风险最高。
  2. **#2 custom_admin_key_group_models.go + #3 custom_proxy_options.go**（越权写 + 凭证泄露）：本地受限密钥可经通用 `PUT /groups/:id` 修改任意分组配置，且经 `/proxies` 拿到代理 `username/password`；但需与 repository（batch-06 #47/#48）、handler（#64/#65）、路由成组移植，工作量最大。
  3. **#8 antigravity_bare429_scope.go**（可用性/池级误伤）：本地对裸 429 逐账号冷却，单次大请求可持续打挂共享池；分支已存在，接入面清晰。
- 同族关系提示：#4 与 W `openai_gateway_response_handling.go:186/1021` 调用点成组；#5 与 W `admin_group.go` 的分组输入/校验成组；#6 与 MANIFEST #59 `openai_responses_input_compat.go` 成组、并与 #54 之外的正向管线 `openai_gateway_request_body.go` 成组；#1 与月度归档（MonthlyArchive）同批决策。
