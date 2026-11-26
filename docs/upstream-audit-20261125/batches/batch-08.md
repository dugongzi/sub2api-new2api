# batch-08 甄别结果（8 文件）

W 冻结 SHA：`328db26f450edbdf9f8d4344a3ea903ac6396842`
L 根：`f:\Programming_projects\IdeaProjects\sub2api-new2api`

说明：本批 6 个 W 文件中 5 个不含导出符号（全为包内私有函数/方法），一处 `N` 按「导出符号 + 关键私有函数/方法/常量变量 + handler 方法 + 注册路由」计。handler 文件的 `N` 只计 handler 方法/接口，路由 path 单列。

---

### backend/internal/service/gateway_upstream_transport_error.go
- verdict: REAL_GAP
- W 能力点：
  - `gatewayTransportErrorTempUnschedDuration`（const，10 分钟摘号时长）：Anthropic/Bedrock 传输故障的临时不可调度时长。
  - `gatewayTransportFailoverBody`（var，Anthropic 格式 502 体）：failover 耗尽后保持客户端可见 payload 不变。
  - `(*GatewayService).handleUpstreamTransportError`：传输层故障统一处理——Ops 记录（status 0 / kind=request_error / 代理归因）、持久故障摘号、返回 `*UpstreamFailoverError`（客户端取消则原样返回）。
  - `(*GatewayService).tempUnscheduleTransportError`：nil-safe 包装，调用 repo 级实现。
  - `tempUnscheduleAccountForTransportError`：repo 级共享实现，`SetTempUnschedulable` + 两条告警日志（成功/失败），供 Anthropic/Bedrock 与 Gemini 路径共用。
- 本地对应：REAL_GAP。实际 Grep 关键词：`handleUpstreamTransportError`、`tempUnscheduleTransportError`、`tempUnscheduleAccountForTransportError`、`gatewayTransportErrorTempUnschedDuration`、`gatewayTransportFailoverBody`、`UpstreamFailoverError`、`transport error`、`SetTempUnschedulable`、`DoWithTLS` —— 除 `SetTempUnschedulable`（`application/service/account_service.go:283` 接口声明）与 `UpstreamFailoverError`（多处）外全部无命中。
  已核对的本地等价/近似：
  - `application/service/openai_upstream_transport_error.go::handleOpenAIUpstreamTransportError`（`:184`）与 `classifyOpenAITransportError`（`:120`）、`tempUnscheduleOpenAITransportError`（`:268`）——属 `OpenAIGatewayService`，仅覆盖 OpenAI 路径，不是 `GatewayService` 的 Anthropic/Bedrock 版本。
  - 三条 W 调用点在本地的实际行为仍是「内联写 502 + 返回普通 error」，既不 failover 也不摘号：
    - `application/service/gateway_forward.go:419-447`（`c.JSON(502, ...)` + `fmt.Errorf("upstream request failed: ...")`）
    - `application/service/gateway_bedrock.go:201-224`（同上）
    - `application/service/gateway_anthropic_passthrough.go:112-139`（同上，含 `Passthrough: true`）
- 缺失率来源：N=5，M=5（3 个函数 + 1 const + 1 var 全部缺失）
- 依赖阻塞：`AccountRepository.SetTempUnschedulable` 本地已存在（`account_service.go:283`），`UpstreamFailoverError` 已存在；但 W 版依赖的通用分类 `classifyUpstreamTransportError` / `isClientCanceledTransportError`（在 W `openai_upstream_transport_error.go`）本地无同名实现（与 batch-04 结论一致），需一并提供或复用本地 `classifyOpenAITransportError` 的语义泛化。另 `openaiAccountStateUpdateTimeout`、`sanitizeUpstreamErrorMessage`、`setOpsUpstreamError`、`appendOpsUpstreamError`、`opsUpstreamProxyAttribution`、`scheduleOllamaCloudUsageActivity`、`s.deferredService` 本地均存在。
- 建议动作：整文件移植（改名以避与 OpenAI 版混淆），并把 `gateway_forward.go` / `gateway_bedrock.go` / `gateway_anthropic_passthrough.go` 三处内联 502 替换为该 helper；`tempUnscheduleAccountForTransportError` 设计为 repo 级共享函数供 Gemini 复用（与 batch-04 的 gemini 缺口对齐）。**（2026-11-26 已处置：随 P3 移植 `gateway_upstream_transport_error.go`，6 处调用点已替换，分类器泛化为 `classifyUpstreamTransportError`，Ops 代理归因一并落地；Gemini 三路径仍属 batch-04 独立缺口）**
- 置信度：high

---

### backend/internal/service/openai_gateway_deepseek_anthropic_thinking.go
- verdict: REAL_GAP
- W 能力点：
  - `deepSeekAnthropicThinkingPlaceholderBlock`（const）：`{"type":"thinking","thinking":" "}` 占位块。
  - `anthropicBodyThinkingEnabled(body []byte) bool`：判定 Anthropic Messages 请求是否 thinking 模式（thinking.type enabled/adaptive/disabled，缺失时看 output_config.effort==none）。
  - `ensureDeepSeekAnthropicThinkingBlocks(body []byte) []byte`：给「带 tool_use 但缺 thinking」的 assistant 历史消息在 content 首位补占位 thinking 块，gjson 定位 + sjson 单点重写，非法/非数组原样返回。
  - `shouldRepairDeepSeekAnthropicThinking(account *Account, body []byte) bool`：仅 DeepSeek 官方上游（`targetsDeepSeekAPIHost`）且 thinking 启用时生效。
- 本地对应：REAL_GAP。实际 Grep 关键词：`ensureDeepSeekAnthropicThinkingBlocks`、`anthropicBodyThinkingEnabled`、`shouldRepairDeepSeekAnthropicThinking`、`deepSeekAnthropicThinkingPlaceholderBlock`、`targetsDeepSeekAPIHost`、`redacted_thinking`、`thinking.*must be passed` —— W 的 4 个符号与 `targetsDeepSeekAPIHost` 全部无命中。
  本地近似（非等价）：
  - Chat 链有同构先例 `application/service/openai_deepseek_compat.go::ensureDeepSeekChatReasoningPlaceholders`（`:104`，仅 `messages[].reasoning_content`，Chat Completions 体），W 注释也明确它是「同构先例」而非同一实现。
  - `application/service/openai_gateway_messages_anthropic_native.go` 存在（W 调用点 `openai_gateway_messages_anthropic_native.go:84` 的同名文件），但本地该文件只做模型改写、effort 兜底（`:62-67`）、`StripEmptyTextBlocks`、`FilterWebSearchHistoryBlocks`，无 thinking 占位补位。
  - `gateway_request.go` / `gateway_thinking_precheck.go` 的 thinking 处理是「签名错误校正 / thinking→text / 丢弃 redacted_thinking」，方向相反。
- 缺失率来源：N=4，M=4（另 `targetsDeepSeekAPIHost` 亦缺失，作为第 5 个阻塞点）
- 依赖阻塞：无外部包阻塞（gjson/sjson 本地均在用）；需本地补齐 `targetsDeepSeekAPIHost`（可用现有 `isDeepSeekAPIHost`/`isDeepSeekSemanticsChatUpstream` 组合）。
- 建议动作：整文件移植，并在 `openai_gateway_messages_anthropic_native.go` 发送上游前接入 `shouldRepairDeepSeekAnthropicThinking`→`ensureDeepSeekAnthropicThinkingBlocks`。**（2026-11-26 已处置：整文件逐字落地；`targetsDeepSeekAPIHost` 亦为 W 逐字实现（`url.Parse` 双侧 `Hostname()` + `EqualFold`，不加额外 scheme 限制）；已在 `StripEmptyTextBlocks`/`FilterWebSearchHistoryBlocks` 之后、日志与上游构建之前接入；移植 W 3 组测试共 19 子例）**
- 置信度：high

---

### backend/internal/service/openai_responses_input_compat.go
- verdict: REAL_GAP
- W 能力点：
  - `openAIResponsesInputTextMaxChars`（const 10,000,000）：文本截断阈值常量（现仅作为兼容壳阈值）。
  - `sanitizeOpenAIResponsesOrphanToolOutputs(reqBody, input, hasPreviousResponseID) bool`：在无 `previous_response_id` 时移除「找不到对应 call / item_reference」的 tool-output 项；保留 Codex 的「无名无力 function_call_output（带 name）」原生项；`item_reference` 作为引用来源。
  - `truncateOpenAIResponsesInputText(map[string]any) bool`：显式 no-op（不静默改写客户端/工具输出）。
  - `openAIResponsesInputMayNeedTruncation([]byte) bool`：显式 no-op，避免为「不应发生的改写」解码超大 body。
  W 调用点：`openai_gateway_forward.go:720/728/733`、`openai_gateway_request_body.go:1741/1748/1756`。
- 本地对应：REAL_GAP。实际 Grep 关键词：`sanitizeOpenAIResponsesOrphanToolOutputs`、`truncateOpenAIResponsesInputText`、`openAIResponsesInputMayNeedTruncation`、`openAIResponsesInputTextMaxChars`、`orphan`、`firstNonEmptyString`、`isCodexToolCallOutputItemType`、`isCodexToolCallContextItemType` —— W 的 4 个符号无命中。
  本地存在的相关但非等价机制：
  - `application/service/openai_gateway_request_body.go::sanitizeOpenAIResponsesInputIDs`（`:286`）只处理 id/call_id 压缩与 item_reference 丢弃，不删除孤儿 tool-output。
  - `application/service/openai_ws_forwarder_payload.go::sanitizeOpenAIWSHistoricalReplayToolCalls`（`:632`）方向相反：删孤儿 tool-*call*，非 tool-*output*。
  - `shared/apicompat/codex_bootstrap.go::NormalizeCodexCallOutputBootstrap`（`:21`）把 call-less bootstrap output 改写成 user input，非删除孤儿 output。
  - `firstNonEmptyString` / `isCodexToolCallOutputItemType` / `isCodexToolCallContextItemType` 本地存在（`openai_codex_continuation.go` 等），可直接复用。
- 缺失率来源：N=4，M=4
- 依赖阻塞：与 batch-07 `openai_responses_orphan_precheck.go`（已判 REAL_GAP）成组；本地 HTTP Responses 规范化链路缺接入点（W 的 `openai_gateway_request_body.go:1739-1756` 对应本地无同段代码）。
- 建议动作：整文件移植，并按其 W 调用点接入本地 HTTP 与 WS 规范化链路；两个 no-op 壳可保留以保持调用点对称。
- 置信度：high

---

### backend/internal/service/openai_ws_search_activation.go
- verdict: PARTIAL
- W 能力点：
  - `openAIWSWebSearchDeclared(payload []byte) bool`：判断 response.create payload 是否声明 web_search（顶层 tools 或 input[].additional_tools[].tools）。
  - `(*openAIWSConn).recordInitialWebSearch(value any)`：在 writeMu 下、首个 response.create 写入后记录 `responseCreateSent` 与 `initialWebSearch`（支持 json.RawMessage/[]byte/map 三种载荷）。
  - `(*openAIWSConnLease).initializedWithoutWebSearch() bool`：连接已初始化且首个 response.create 未声明 web_search → 需要重连/不复用。
  - 配套状态：`openAIWSConn.responseCreateSent`、`openAIWSConn.initialWebSearch`（W `openai_ws_pool.go:296-297`）。
  W 调用点：`openai_ws_pool.go:607`、`openai_ws_forwarder_ingress.go:1271,1710`。
- 本地对应：PARTIAL。
  - 已覆盖：web_search 声明检测逻辑存在等价实现，`application/service/openai_oauth_web_search_history.go` 中 `ensureOpenAIOAuthWebSearchToolForHistoryBody`（`:146`，同时扫描 `tools` 与 `input[].additional_tools`）与 `gjsonToolsContainWebSearch`（`:239`）、`openAIAdditionalToolsItemType`（`:27`）——语义覆盖 `openAIWSWebSearchDeclared` 的判定部分（但入口/用途不同，用于历史补声明，非连接能力判定）。
  - 缺失（逐条）：
    1. `openAIWSConn.responseCreateSent` / `initialWebSearch` 字段及 `writeMu` 下的写入（本地 `openai_ws_pool.go:255-284` struct 无此二字段，Grep 无命中）。
    2. `(*openAIWSConn).recordInitialWebSearch`。
    3. `(*openAIWSConnLease).initializedWithoutWebSearch` 及其两处 ingress 复用/重连决策（本地 `openai_ws_forwarder_ingress.go` Grep `web_search|WebSearch|additional_tools` 零命中）。
    4. `openAIWSPayloadStringView`（本地无，可用 `unsafe.String` 等价替代）。
- 缺失率来源：N=5（3 个函数/方法 + 2 个 struct 字段），M=3，另 1 个辅助函数 `openAIWSPayloadStringView` 缺失，声明检测逻辑以另一种形式存在 → 计 PARTIAL
- 依赖阻塞：无外部包阻塞（`gjsonToolsContainWebSearch`、`openAIAdditionalToolsItemType` 已有）。
- 建议动作：补 conn/lease 级激活跟踪（字段 + 2 个方法）与 ingress 两处决策；`openAIWSWebSearchDeclared` 可复用本地 `gjsonToolsContainWebSearch` 实现，不重复造判定逻辑。
- 置信度：high

---

### backend/internal/service/setting_openai_apikey_health.go
- verdict: REAL_GAP
- W 能力点：
  - `openAIAPIKeyHealthBreakerSettingsCacheTTL`（const 30s）：设置缓存 TTL。
  - `cachedOpenAIAPIKeyHealthBreakerSettings`（type）：缓存包装（settings + expiresAt）。
  - `normalizeOpenAIAPIKeyHealthBreakerSettings(*Settings) *Settings`：窗口 1–60 分钟、失败阈值 1–10000、冷却 1–60 分钟归一；nil 回默认。
  - `(*SettingService).GetOpenAIAPIKeyHealthBreakerSettings(ctx)`：读 `SettingKeyOpenAIAPIKeyHealthBreakerSettings`（值 `"openai_apikey_health_breaker_settings"`），JSON 解析失败静默回默认，原子缓存。
- 本地对应：REAL_GAP。实际 Grep 关键词：`GetOpenAIAPIKeyHealthBreakerSettings`、`OpenAIAPIKeyHealthBreakerSettings`、`SettingKeyOpenAIAPIKeyHealthBreakerSettings`、`HealthBreaker`、`health_breaker`、`apikey_health`、`APIKeyHealth`、`FailureThreshold|CooldownMinutes|WindowMinutes` —— 设置族相关全部无命中（`FailureThreshold/CooldownMinutes` 仅命中 billing circuit、ops_alerts、config 等无关结构）。
  本地设施对照：`application/service/setting_service.go` 有同类 `atomic.Value` 缓存模式（如 `openAIQuotaAutoPauseSettingsCache:123`），`settings_view.go` 有 11 个 `*Settings` 结构但无该类型；`domain_constants.go` 无该 setting key。本地 `openai_apikey_*` 仅 `openai_apikey_responses_probe.go`（探针，非健康熔断）。
- 缺失率来源：N=4，M=4（另 setting key 常量、`settings_view.go` 类型与 `Default...Settings()`、`setting_service.go` 缓存字段同缺）
- 依赖阻塞：依赖 batch-09 的 W 消费者 `service/openai_apikey_health_breaker.go`（同批清单 #68，本地同样缺失）；无外部包阻塞。
- 建议动作：归入「OpenAI API Key 健康熔断」族整族移植（setter/getter + key 常量 + 默认值 + 消费者），单独移植本文件无运行时效果。
- 置信度：high

---

### backend/internal/handler/admin/claude_reset_handler.go
- verdict: REAL_GAP
- W 能力点：
  - `claudeResetReader`（interface）：`Query`/`Redeem` 抽象。
  - `(*AccountHandler).SetClaudeResetCreditService(*service.ClaudeResetCreditService)`：依赖注入入口。
  - `(*AccountHandler).ClaudeResetCredits(c)`：GET 查询上游 next-reset credit 状态。
  - `(*AccountHandler).RedeemClaudeResetCredit(c)`：POST 消耗一个 upstream reset credit，`Idempotency-Key` 头做幂等。
  - 注册路由（W `server/routes/admin.go:375,377`）：
    - `GET  /api/v1/admin/accounts/:id/claude/reset-credits`
    - `POST /api/v1/admin/accounts/:id/claude/reset-credits/redeem`
- 本地对应：REAL_GAP。
  - 路由是否已注册：**否**。证据文件 `backend/internal/transport/http/server/routes/admin.go` 的 `registerAccountRoutes`（`:529-607`）完整清单中无 `claude/reset-credits`（Grep `reset`/`claude` 在 routes 目录仅命中 `reset-password`、`runtime/logging/reset`、`users/:id/platform-quotas/reset`、`accounts/:id/reset-quota`、`accounts/:id/clear-rate-limit` 等）。
  - Handler 清单：`backend/internal/transport/http/handler/admin/` 下无 `claude_reset_handler.go`（Glob 全清单已核），Grep `ClaudeReset|reset-credit` 在 `handler/admin` 零命中。
  - 近似但不等价端点：`POST /accounts/:id/reset-quota`（`admin.go:574` → `AccountHandler.ResetQuota`）与 `POST /openai/accounts/:id/reset-quota`（`admin.go:651` → `OpenAIOAuth.ResetQuota`）分别重置本地/OpenAI 配额，均不消费 Anthropic 上游 reset credit。
  - Service 侧：本地无 `claude_reset_credits.go` / `claude_reset_redeem.go`（Glob `*reset_credits*.go` 仅命中 OpenAI 的 `openai_quota_reset_credits.go`）。`ClaudeTokenProvider` 存在（`claude_token_provider.go:23`），可作为移植时的 token 依赖。
- 缺失率来源：N=3（handler 方法/注入入口；接口另计），M=3；路由 2 条全缺
- 依赖阻塞：需同时移植 W 的 `service/claude_reset_credits.go`、`service/claude_reset_redeem.go`（含 `IdempotencyCoordinator`、`LeaderLockCache` 依赖）、`handler/wire.go` 注入与 `ClaudeResetCreditService` 类型。属整族移植，非单文件。
- 建议动作：整族移植（handler + 2 个 service 文件 + wire 注入 + 2 条路由）；若暂不排期，应在 F6/配额族文档中标记为未实现能力。
- 置信度：high

---

### backend/internal/handler/admin/custom_admin_key_codex_import.go
- verdict: REAL_GAP
- W 能力点：
  - `scopedCodexSessionImportRequest`（type）：在通用 `CodexSessionImportRequest` 上增加 `proxy_mode`、`random_proxy`。
  - `validateScopedCodexRequest`：`NormalizeAccountProxyMode` 校验、强制 `group_ids`（拒绝跳过混合渠道风险确认）、并发/优先级/倍率/负载因子范围、`credential_extras` 仅允许 `base_url`/`model_mapping`、`extra` 仅允许 codex 指纹与 WS 三个字段。
  - `(*AccountHandler).scopedAdminImportCodexSession`：受限密钥入口——`adminaccess.RouteAllowed` 路由授权、按 `principal.Policy` 出 `scope = "scoped.codex:"+KeyID+":"+policyDigest` 的幂等命名空间、调用 `service.ScopedAdminCodexAccounts`。
  - `(*AccountHandler).importScopedCodexSessions`：逐条解析、有效期解析、批内去重、`ScopedAdminCodexCandidates` 候选匹配、`ScopedAdminUpdateCodex`（锁内重匹配身份变更冲突）或 `ScopedAdminCreateCodex`、更新后失效 token 缓存、按条输出 created/updated/skipped/failed。
  W 调用点/路由：W `handler/admin/custom_admin_key_accounts.go:100-101` 在 `POST /api/v1/admin/accounts/import/codex-session` 分派到 `scopedAdminImportCodexSession`。
- 本地对应：REAL_GAP（scoped 能力全缺），但**端点存在**：
  - 路由是否已注册：**是**，`POST /api/v1/admin/accounts/import/codex-session` → `h.Admin.Account.ImportCodexSession`（`backend/internal/transport/http/server/routes/admin.go:544`）。
  - 本地受限密钥分派：`backend/internal/transport/http/handler/admin/custom_admin_key_accounts.go:101-104` 对该路径**直接调用全量 `h.ImportCodexSession(c)`，无 `adminaccess.RouteAllowed`、无按组授权、无 scope 幂等**（对比同函数 `:92-99` 的 default-model-mapping 分支有显式 RouteAllowed）。
  - 实际 Grep 关键词：`ScopedAdminCodex`、`ScopedAdminCreateCodex`、`ScopedAdminUpdateCodex`、`ScopedAdminCodexCandidates`、`scopedCodexSessionImportRequest`、`validateScopedCodexRequest`、`scopedAdminImportCodexSession`、`scoped.codex` —— 全部零命中；本地 service 仅有 `application/service/custom_admin_key_accounts.go:20` 的 `ScopedAdminAccounts` 接口（无 Codex 扩展）。
  - 本地全量导入：`handler/admin/account_codex_import.go::ImportCodexSession`（`:118`），内部无 `adminaccess` 引用。
- 缺失率来源：N=4（1 类型 + 3 函数/方法），M=4；路由 0 缺（端点复用存在）
- 依赖阻塞：W 依赖 `service.ScopedAdminCodexAccounts`、`ScopedCodexIdentity`、`executeAdminIdempotentJSON`、`buildCodexAccountIndex`、`parseCodexSessionImportEntries`、`resolveCodexImportExpiry` 等；本地 `IdempotencyHelper` 存在（`handler/admin/idempotency_helper.go`），Codex 解析/索引在 `account_codex_import.go` 内已有对应私有函数，但 `ScopedAdminCodexAccounts` 端口与 service 实现缺失（F6 族未移植完）。
- 建议动作：最高优先级之一。先补 `service.ScopedAdminCodexAccounts` 端口与实现，再移植本文件；同时**修正 `custom_admin_key_accounts.go:101` 的分派**——当前受限密钥只要 policy 含 `accounts.create`（catalog `catalog.go:36` 把该路径挂在 accounts.create 下）即可调用全量导入，可跨组写账号，属越权路径，需在本批移植中一并收口。
- 置信度：high

---

### backend/internal/handler/admin/custom_admin_key_group_models.go
- verdict: REAL_GAP
- W 能力点：
  - `scopedAdminGroupModelsDTO`：受限分组的模型白名单视图（id/name/platform/status/model_allowlist）。
  - `(*GroupHandler).ScopedAdminKeyGroupModels`：分组路由中间件——对受限密钥接管 `GET /groups`、`GET /groups/all`、`GET /groups/:id`、`GET /groups/:id/model-allowlist-candidates`、`PUT /groups/:id`；按 `groups.read` / `groups.models.read|write` / `models.defaults.read` + `AllowsGroupConfig` 逐组授权；PUT 仅允许单独提交 `model_allowlist`（MaxBytesReader 64KiB、DisallowUnknownFields）。
  - `(*GroupHandler).scopedAdminListGroupModels`：`ScopedAdminListGroupModels` 端口分页/全量列举（含 status/platform/search 截断）。
  - `scopedAdminGroupReadDTO`：无模型权限时只回 id/name/platform/status。
  W 注册：W `server/routes/admin.go:333` `groups.Use(h.Admin.Group.ScopedAdminKeyGroupModels)`；`:341` `groups.GET("/:id/model-allowlist-candidates", ...)`。
- 本地对应：REAL_GAP。
  - 路由是否已注册：**否（未注册 scoped 中间件，且候选路由不存在）**。证据 `backend/internal/transport/http/server/routes/admin.go:486-512`：`groups := admin.Group("/groups")` 后无任何 `groups.Use(...)`；候选端点本地叫 `GET /:id/models-list-candidates`（`:494` → `GroupHandler.GetModelsListCandidates`，用途是自定义 /v1/models 列表候选），**W 的 `/:id/model-allowlist-candidates` 在本地 routes 中零命中**。
  - Handler 清单：`backend/internal/transport/http/handler/admin/` 无 `custom_admin_key_group_models.go`；Grep `ScopedAdminKeyGroupModels|ScopedAdminListGroupModels|ScopedAdminUpdateGroupModels|model-allowlist-candidates` 在 handler 目录零命中（仅 `shared/adminaccess/catalog.go:47,50,57` 广告了这些权限与路径）。
  - Service 侧：`application/service`仅有 `custom_admin_key_accounts.go:20` 的 `ScopedAdminAccounts`；`ScopedAdminListGroupModels` / `ScopedAdminUpdateGroupModels` 零命中。
  - 本地普通分组处理器具备 `ModelAllowlist` 字段（`group_handler.go:156,227`），但无受限写路径与逐组授权。
- 缺失率来源：N=4（1 权限判定中间件 + 1 列举方法 + 2 DTO 构造），M=4；路由 2 项缺（middleware 挂载 + `model-allowlist-candidates`）
- 依赖阻塞：需 W 的 `service/custom_admin_key_group_models.go`（MANIFEST batch-07 #50）与 `repository/custom_admin_key_group_models.go`（batch-06 #47）先落地；本地 `adminaccess.Policy.AllowsGroupConfig` 已有（`custom_admin_key_accounts.go` 中使用），可直接复用。
- 建议动作：最高优先级之一。当前 `adminaccess.PermissionCatalog()` 已向受限密钥广告 `groups.models.read/write`、`models.defaults.read` 及 `GET /groups/:id/model-allowlist-candidates`，但后端无实现 → 受限密钥在分组模型场景下会 404/无权（能力声明与实现不一致）。需补 service+repo 端口后整文件移植，并按 W 挂载 `groups.Use(...)`。
- 置信度：high

---

## 本批汇总

| # | W 文件 | verdict | N | M | 路由状态 | 关键本地证据 | 依赖阻塞 |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 1 | service/gateway_upstream_transport_error.go | REAL_GAP | 5 | 5 | n/a | 三条路径内联 `c.JSON(502)`（`gateway_forward.go:440`、`gateway_bedrock.go:217`、`gateway_anthropic_passthrough.go:132`）；OpenAI 版另有 `openai_upstream_transport_error.go::handleOpenAIUpstreamTransportError` | 通用 `classifyUpstreamTransportError`/`isClientCanceledTransportError` 缺（同 batch-04） |
| 2 | service/openai_gateway_deepseek_anthropic_thinking.go | REAL_GAP | 4 | 4 | n/a | 本地 `openai_gateway_messages_anthropic_native.go` 无 thinking 补位；仅 Chat 链 `openai_deepseek_compat.go:104` 先例；`targetsDeepSeekAPIHost` 缺 | 需补 `targetsDeepSeekAPIHost`（可由 `isDeepSeekAPIHost` 组合） |
| 3 | service/openai_responses_input_compat.go | REAL_GAP | 4 | 4 | n/a | 仅 `sanitizeOpenAIResponsesInputIDs`（id/call_id）、WS 反向 `sanitizeOpenAIWSHistoricalReplayToolCalls`、`NormalizeCodexCallOutputBootstrap` | 与 batch-07 `openai_responses_orphan_precheck.go` 成组；缺 HTTP 接入点 |
| 4 | service/openai_ws_search_activation.go | PARTIAL | 5 | 3 | n/a | 声明检测等价于 `openai_oauth_web_search_history.go::gjsonToolsContainWebSearch`；`openAIWSConn`（`openai_ws_pool.go:255`）无 `responseCreateSent/initialWebSearch` | 无 |
| 5 | service/setting_openai_apikey_health.go | REAL_GAP | 4 | 4 | n/a | `settings_view.go` 无该类型；`domain_constants.go` 无 key；`openai_apikey_*` 仅探针 | batch-09 消费者 `openai_apikey_health_breaker.go` 同缺 |
| 6 | handler/admin/claude_reset_handler.go | REAL_GAP | 3 | 3 | **未注册**（`routes/admin.go:529-607` 无 `claude/reset-credits`） | 无 handler 文件；`/:id/reset-quota` 与 OpenAI `reset-quota` 均非该能力；`ClaudeTokenProvider` 可用 | 需整族移植 2 个 service 文件 + wire + 路由 |
| 7 | handler/admin/custom_admin_key_codex_import.go | REAL_GAP | 4 | 4 | **已注册但走全量处理器**（`routes/admin.go:544`；`custom_admin_key_accounts.go:101` 直接调 `ImportCodexSession`，无 RouteAllowed/scope） | 无 `ScopedAdminCodex*` 符号；`ScopedAdminAccounts`（`custom_admin_key_accounts.go:20`）无 Codex 扩展 | 需 `service.ScopedAdminCodexAccounts` 端口与实现 |
| 8 | handler/admin/custom_admin_key_group_models.go | REAL_GAP | 4 | 4 | **未注册**（`routes/admin.go:486-512` 无 `groups.Use`；`/:id/model-allowlist-candidates` 不存在，仅有 `models-list-candidates`） | 无 scoped 分组模型 handler；catalog 已广告 `groups.models.*`（`catalog.go:47-50`） | 需 batch-07 #50 + batch-06 #47 的 service/repo |

**verdict 计数**：EQUIV 0，REAL_GAP 7，PARTIAL 1，N/A 0

**最高优先级缺口（第 7、8 项结论）**：
1. **#7 `custom_admin_key_codex_import.go` — 安全相关 REAL_GAP**：`POST /api/v1/admin/accounts/import/codex-session` 已注册，但受限密钥分派直接落到全量 `ImportCodexSession`，无 `adminaccess.RouteAllowed`、无按组/scope 校验、无 scope 幂等。受限密钥只要持有 `accounts.create`（catalog 明确挂载该路径）即可跨组导入账号，属越权路径，建议与 `service.ScopedAdminCodexAccounts` 一并修复。
2. **#8 `custom_admin_key_group_models.go` — 能力声明与实现不一致的 REAL_GAP**：`adminaccess.PermissionCatalog()` 已广告 `groups.models.read/write`、`models.defaults.read` 与 `GET /groups/:id/model-allowlist-candidates`，但本地没有 scoped 中间件、没有该候选路由（本地是 `models-list-candidates`，语义不同）、没有 `ScopedAdminListGroupModels/ScopedAdminUpdateGroupModels` 端口。受限密钥分组模型能力完全不可用。
3. 次级：#1（Anthropic/Bedrock 传输故障无 failover/摘号）、#6（Claude reset credits 整族缺失，含 2 条路由）。
