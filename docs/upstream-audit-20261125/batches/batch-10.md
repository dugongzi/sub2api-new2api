# Batch-10 上游能力缺口甄别

- W 真源：`C:\Users\mkbk\AppData\Local\Temp\sub2api-w`（冻结 SHA 328db26f450edbdf9f8d4344a3ea903ac6396842）
- L 本地：`f:\Programming_projects\IdeaProjects\sub2api-new2api`
- 映射：`service/`→`application/service/`；`repository/`→`infrastructure/repository/`；`handler/`→`transport/http/handler/`

### backend/internal/service/grok_upstream_headers.go
- verdict: PARTIAL
- W 能力点：`applyDefaultGrokUpstreamHeaders` 强制写入固定 Grok CLI 身份头（User-Agent + x-grok-client-version + x-grok-client-identifier，禁止透传 Claude Code/Codex/浏览器 UA）；`applyGrokTLSProfileHeaders` 在 TLS-only profile 下仍强制 CLI 身份；`applyGrokRuntimeHeaders` 先应用 Originator 再强制 CLI UA（防路由层泄漏 Codex 身份）；`resolveGrokUpstreamUserAgent` 始终返回钉死的 CLI UA；`openAITLSFingerprintRuntime` 结构体；`defaultGrokUpstreamUserAgent`。
- 本地对应：核心行为 EQUIV 分散实现：
  - `backend/internal/application/service/openai_gateway_grok.go:1247` `applyGrokCLIHeaders`（设置 UA + X-Grok-Client-Version/Mode/Identifier）
  - `backend/internal/application/service/openai_gateway_grok.go:35` `grokUpstreamUserAgent = xai.CLIUserAgentForVersion(...)`
  - `backend/internal/infrastructure/repository/http_upstream.go:676` `applyGrokCLIProxyHeaders` → `backend/internal/shared/xai/cli_identity.go:80` `ApplyCLIProxyHeaders`（在共享传输边界按 cli-chat-proxy 主机强制 CLI 身份，覆盖 Responses/CC/media/quota/test）
  - Originator 由 `openai_gateway_scheduling.go:220` `resolveOpenAIUpstreamOriginator` 单独设置
  - 缺：`openAITLSFingerprintRuntime` 类型、`applyGrokTLSProfileHeaders` / `applyGrokRuntimeHeaders` / `resolveGrokUpstreamUserAgent` 三个 W 专有包装函数（本地以 applyGrokCLIHeaders + 传输层统一强制替代）。
- 缺失率来源：N=7，M=2
- 依赖阻塞：无（`shared/xai` CLI 身份包已存在）
- 建议动作：能力已达成，无需移植；若上游调用方（本批之外的 W 文件）依赖 `openAITLSFingerprintRuntime`/`applyGrokRuntimeHeaders` 精确符号，再按需补一层薄包装。
- 置信度：high（行为证据充分，仅符号名不一致）

### backend/internal/service/account_test_service_cn_adaptive.go
- verdict: REAL_GAP
- W 能力点：`testCNProviderAdaptiveConnection` 对国产自适应账号依次探测每种原生端点（Chat Completions + Anthropic + 可选 native Responses）；`testCNProviderAdaptiveAnthropicConnection`/`processCNProviderAdaptiveAnthropicStream` 走 `/v1/messages` SSE；`testCNProviderAdaptiveResponsesConnection` 走 `/responses`；`doCNProviderAdaptiveRequest` 带 TLS 代理；`testCNProviderAnthropicConnection` 显式 anthropic 协议的 API-key 探测；`cnAnthropicBaseURLMisconfigHint` base_url 误配提示；`accountTestSuppressCompletionContextKey` 抑制中间完成事件。
- 本地对应：REAL_GAP。实际检索词：`testCNProviderAdaptiveConnection`、`CNProviderAdaptive`、`AdaptiveAnthropic`、`accountTestSuppressCompletionContextKey`、`cnAnthropicBaseURLMisconfigHint`、`GetCNProtocolBaseURL`、`SupportsNativeCNResponses`。本地 `account_test_service.go:280/689` 仅将 CN Provider 路由到 `testOpenAIChatCompletionsConnection`（单端点 Chat Completions），无多端点自适应探测；`account.go:1849` `GetCNProtocolBaseURL`、`account.go:1817` `SupportsNativeCNResponses` 依赖已存在。
- 缺失率来源：N=8，M=8
- 依赖阻塞：W 依赖的 `providerDefaultTestModel` / `providerSupportsProtocol` / `applyOpenCodeUpstreamUserAgent` 在本地均无（`applyOpenCodeSessionHeader`、`setAnthropicAPIKeyAuthHeader` 存在）。移植前需先补这三个辅助函数。
- 建议动作：若确需覆盖国产自适应账号的原生 Anthropic/Responses 连通性校验，按 W 全文移植并先落地三个缺失依赖；否则维持现状（仅测 Chat Completions）。
- 置信度：high

### backend/internal/handler/admin/account_opencode_go_usage.go
- verdict: REAL_GAP
- W 能力点：`GetOpenCodeGoUsageSettings` / `UpdateOpenCodeGoUsageSettings`（全局设置）、`GetOpenCodeGoUsage`（账号用量状态）、`SetOpenCodeGoUsageAutoRefresh`、`RefreshOpenCodeGoUsage`、`requireOpenCodeGoUsage`、`openCodeGoUsageAccountID`、请求体类型；路由 `GET/PUT /accounts/opencode-go-usage/settings`、`GET /accounts/:id/opencode-go-usage`、`PUT /accounts/:id/opencode-go-usage/auto-refresh`、`POST /accounts/:id/opencode-go-usage/refresh`。
- 本地对应：REAL_GAP。实际检索词：`GetOpenCodeGoUsage`、`SetOpenCodeGoUsageAutoRefresh`、`RefreshOpenCodeGoUsage`、`opencodeGoUsage`、`opencode-go-usage`、`OpenCodeGoUsage`。本地 `backend/internal/transport/http/server/routes/admin.go` 无 opencode-go-usage 注册；`handler/admin/` 无 `account_opencode_go_usage.go`；仅 `handler/admin/account_ollama_cloud_usage.go` 是同构模板（ollama 版本），`service/cn_provider_quota_service.go:679` 只有 `parseOpenCodeGoUsageTiers` 解析，无持久化/设置/路由。
- 缺失率来源：N=8（+5 条路由），M=8
- 依赖阻塞：Handler 依赖 `h.opencodeGoUsage` 端口与 `service.ErrOpenCodeGoUsageUnavailable`、`service.OpenCodeGoUsageSettings`，本地均无 → 需先实现 service/repository（见下一条）。
- 建议动作：与 `account_repo_opencode_go_usage.go` 作为同一特性整体移植（service 类型 + repo 方法 + handler + routes + wire 装配 + i18n）。
- 置信度：high

### backend/internal/handler/admin/grok_media_eligibility_handler.go
- verdict: PARTIAL
- W 能力点：`GetGrokMediaEligibility` / `UpdateGrokMediaEligibility`（GET/PUT `/api/v1/admin/accounts/:id/grok-media-eligibility`，auto/enabled/disabled 三态映射到 extra 的 `grok_media_eligible`，经 `UpdateAccountExtra` 只改该字段）；`getGrokOAuthAccount`、`ensureGrokOAuthAccount`、`buildGrokMediaEligibilityResponse`、`grokMediaEligibilityModeFromExtra`。
- 本地对应：服务层 EQUIV，HTTP 层缺失：
  - `backend/internal/application/service/admin_account.go:619` `ValidateGrokMediaEligibilityExtra`、`:636` `normalizeGrokMediaEligibilityExtra`、`:649` `normalizeGrokMediaEligibilityUpdateExtra`
  - `backend/internal/application/service/account.go:246` `GrokMediaEligibleExtraKey = "grok_media_eligible"`、`:2303` `GrokMediaGenerationEligibility`
  - 有测试 `account_grok_media_eligibility_test.go`
  - 缺：handler 方法/`getGrokOAuthAccount`/`ensureGrokOAuthAccount`/`buildGrokMediaEligibilityResponse`/`grokMediaEligibilityModeFromExtra`，且 `routes/admin.go` 无 `/:id/grok-media-eligibility` 注册（实际检索：`grok-media-eligibility`、`MediaEligibility`、`GetGrokMediaEligibility`、`getGrokOAuthAccount`、`buildGrokMediaEligibilityResponse` → 均无）。
- 缺失率来源：N=9，M=5（handler 层 5 个符号，服务层 4 个能力点已 EQUIV）
- 依赖阻塞：无（`adminService.UpdateAccountExtra`、`GetAccount` 已存在）
- 建议动作：仅需补一个薄 handler 文件 + 2 条 routes（复用已有 service 校验/归一化），属低风险移植。**（2026-11-26 已处置：新增 `handler/admin/grok_media_eligibility_handler.go` + `routes/admin.go` 两条注册 + W 3 组 handler 测试）**
- 置信度：high

### backend/internal/service/openai_responses_ingress_compat.go
- verdict: REAL_GAP
- W 能力点：`normalizeOpenAIResponsesLegacyIngress` / `...WithConfig` 将 Chat Completions 形状的 legacy 顶层字段（`messages`/`prompt` 字符串/`commands`）规范化为 Responses `input`；`convertLegacyResponsesMessages`、`hasChatStyleTools`、`hasChatStyleToolChoice`、`normalizeLegacyResponsesToolChoice`、`applyLegacyResponsesTopLevelFields`、`convertedLegacyResponsesMessages`。
- 本地对应：REAL_GAP。实际检索词：`normalizeOpenAIResponsesLegacyIngress`、`LegacyIngress`、`legacyResponses`、`convertLegacyResponsesMessages`、`request["commands"]`、`delete(request, "prompt")`（Responses 路径）。本地仅 `openai_codex_transform.go:1094` 有 `delete(reqBody,"prompt")`（Codex 变换，非 legacy ingress 归一化），`openai_alpha_search.go` 的 `commands` 属于搜索命令解析，均非该能力。
- 缺失率来源：N=8，M=8
- 依赖阻塞：`decodeOpenAIJSONUseNumber`（本地存在，`openai_deepseek_compat.go:334`）、`chatCompletionsToResponses`（本地 `shared/apicompat/chatcompletions_to_responses.go` 存在）——依赖就绪，W 仅缺该归一化入口及其调用点。
- 建议动作：若确需兼容仍发 CC 形状的 Responses 客户端，按 W 移植；注意上游 `.io` 与本地 `shared/apicompat` 包名差异（W 用 `pkg/apicompat`）。
- 置信度：high

### backend/internal/service/ratelimit_service_ollama_429.go
- verdict: REAL_GAP
- W 能力点：`RateLimitService.handleOllamaCloudUsage429` 对真实 Ollama Cloud quota 驱动 429 做永不缩短的即时冷却（Retry-After，否则秒级兜底）、从权威行公告 runtime 调度、异步调度 usage probe（`scheduleOllamaCloudUsageProbe`）；`applyOllamaCloudUsageImmediateCooldown`（用 `SetRateLimitedIfLater`）；`applyOllamaCloudUsageProbeReset`（`SetRateLimitedIfUnchanged` CAS 按 generation 回写，防止过期结果覆盖）；`SetOllamaCloudUsageProbeScheduler` 注入；`ollamaCloudUsageProbeScheduler` / `...RateLimitExtender` / `...SetterIfGeneration` 接口；`ollamaCloudUsageProbeWritebackTimeout`。
- 本地对应：REAL_GAP。实际检索词：`handleOllamaCloudUsage429`、`SetOllamaCloudUsageProbeScheduler`、`ScheduleOllamaCloudUsageRateLimitProbe`、`ollamaCloudUsageProbe`、`OllamaCloudUsageRateLimitProbeCallback` → 全无。本地 `ratelimit_service.go:1344 handle429` 仅对 `IsCNProvider()/IsOpenCodeGo()` 走 `applyCNProviderReactive429`，无 Ollama 分支；`SetRateLimitedIfLater`（`account_repo_scheduling.go:328`）存在，但 `SetRateLimitedIfUnchanged` 全仓无（`Grep SetRateLimitedIfUnchanged` 无结果）；`scheduleOllamaCloudUsageActivity`（`ollama_cloud_usage_scheduling.go:134`）是按请求活动调度刷新，不是 429 驱动的探针回写。
- 缺失率来源：N=9，M=9
- 依赖阻塞：需在 repository 新增 `SetRateLimitedIfUnchanged`（按 UpdatedAt + RateLimitedAt/ResetAt generation 的 CAS），并实现 probe 调度器；`SetRateLimitedIfLater` 已具备。
- 建议动作：若无 Ollama Cloud quota 429 的精确窗口回写诉求可暂缓；若要移植需连同 repository CAS 方法与 probe 服务一起落地（跨层，风险高）。
- 置信度：high

### backend/internal/repository/account_repo_opencode_go_usage.go
- verdict: REAL_GAP
- W 能力点：`accountRepository.ListOpenCodeGoUsageGroupAccounts`（按 api_key 解析同组兄弟）、`SetOpenCodeGoUsageAutoRefresh`、`UpdateOpenCodeGoUsageSnapshot`、`DisableOpenCodeGoUsageAutoRefresh`、`updateOpenCodeGoUsageGroup`（事务 + `lockOpenCodeGoUsageGroup` `FOR NO KEY UPDATE` + 身份 CAS + jsonb merge/delete）、`ListDueOpenCodeGoUsageAccounts`（SQL 内 debounce/maxWait/backoff 到期择优）、SQL 常量 `opencodeGoUsageEligibleSQL` 等。
- 本地对应：REAL_GAP。实际检索词：`ListOpenCodeGoUsageGroupAccounts`、`SetOpenCodeGoUsageAutoRefresh`、`UpdateOpenCodeGoUsageSnapshot`、`DisableOpenCodeGoUsageAutoRefresh`、`ListDueOpenCodeGoUsageAccounts`、`opencodeGoUsageEligibleSQL`、`opencode_go_usage` → 本地 `infrastructure/repository/` 全无。本地有高度同构的 ollama 版本 `account_repo_ollama_cloud_usage.go` 可作移植模板；`service/cn_provider_quota_service.go:679 parseOpenCodeGoUsageTiers` 仅解析额度档位，无持久化。
- 缺失率来源：N=10，M=10
- 依赖阻塞：依赖 service 侧 `IsOpenCodeGoUsageAccount`、`OpenCodeGoUsageSnapshot`、`OpenCodeGoUsageAutoRefreshExtraKey`、`OpenCodeGoUsageSnapshotExtraKey`、`ErrOpenCodeGoUsageUnavailable` 等——本地全部缺失（`Grep IsOpenCodeGoUsageAccount/OpenCodeGoUsageSnapshot` 无结果），需先建 service 类型。
- 建议动作：作为 OpenCode Go usage 特性的一部分整体移植（repository + service 类型 + wire）；可参照 ollama 版本的 `updateOllamaCloudUsageGroup`/`lock...` 结构。
- 置信度：high

### backend/internal/service/grok_team_rate_limit.go
- verdict: REAL_GAP
- W 能力点：进程内 team+model 级限流覆盖层：`markGrokTeamModelRateLimit`（team_id 指纹 + model 记冷却，TTL 夹紧 30s~1h，默认 10m）、`isGrokTeamModelRateLimited`、`filterGrokTeamModelRateLimitedAccounts`（同 team 兄弟账号对同一 model 跳过）、`grokTeamFingerprint`、`grokTeamModelRateLimitKey`、`accountGrokTeamID`、`resolveGrokTeamRateLimitUntil`、`grokTeamModelRateLimit(Store)` 类型/全局表 + TTL 常量。
- 本地对应：REAL_GAP。实际检索词：`grokTeamModelRateLimit`、`isGrokTeamModelRateLimited`、`grokTeamFingerprint`、`filterGrokTeamModelRateLimitedAccounts`、`accountGrokTeamID`、`resolveGrokTeamRateLimitUntil` → 生产代码全无（仅 `grok_upstream_failure.go:429` 的 `shouldMarkGrokTeamModelRateLimit` 引用了该语义，但没有任何 team 维度的存储/过滤实现）。本地仅有账号维度的 `grok_model_quota_block.go`（`markGrokModelQuotaBlock`/`isGrokModelQuotaBlocked`/`filterGrokModelQuotaBlockedAccounts`），按 accountID+model，不是 team_id 维度。`team_id` 仅在 `grok_oauth_service.go` 作为凭证字段读写。
- 缺失率来源：N=11，M=11
- 依赖阻塞：`account.IsGrokOAuth()`、`account.GetCredential("team_id")`、`canonicalOpenAIAccountSchedulingModel`（本地均存在）→ 无阻塞，可直接移植。
- 建议动作：若需同 team 账号间共享 model 冷却（镜像 grok2api teamModelRateLimit）则按 W 移植，并在调度过滤链（现有 `filterGrokModelQuotaBlockedAccounts` 旁）接入 `filterGrokTeamModelRateLimitedAccounts`；注意 W 是进程内状态，多实例不共享。
- 置信度：high

### backend/internal/service/openai_gateway_ollama_cloud_cc_reasoning.go
- verdict: REAL_GAP
- W 能力点：针对 Ollama Cloud 的 OpenAI 兼容 raw `/v1/chat/completions` 直转路径做 reasoning 双向补齐：`isOllamaCloudRawChatCompletionsAccount`（ForceChatCompletions 模式 + ollama extra/base_url 判定）、`applyOllamaCloudRawChatCompletionsRequest`（assistant 消息 `reasoning_content`→补 `reasoning`）、`...Response`/`...SSELine`（响应/流式 `reasoning`/`thinking`→补 `reasoning_content`）、`normalizeOllamaCloudChatCompletionsRequest`、`normalizeOllamaCloudChatCompletionsResponseJSON`、`normalizeOllamaCloudChatCompletionsSSELine`、`jsonNonEmptyString`。
- 本地对应：REAL_GAP。实际检索词：`isOllamaCloudRawChatCompletionsAccount`、`applyOllamaCloudRawChatCompletionsRequest`、`normalizeOllamaCloudChatCompletionsRequest`、`OllamaCloudChatCompletions`、`reasoning_content`（非测试）→ 生产侧仅 `openai_gateway_cc_pipeline.go:219 ensureDeepSeekChatReasoningPlaceholders`（仅 DeepSeek 的 reasoning_content 占位，不含 Ollama 的 reasoning/thinking 双向映射），`openai_gateway_chat_completions_raw.go` 只处理 `reasoning_effort`。无 Ollama 专有的 reasoning↔reasoning_content 归一化。
- 缺失率来源：N=9，M=9
- 依赖阻塞：`openai_compat.ResponsesSupportModeForceChatCompletions` / `NormalizeResponsesSupportMode`（本地 `shared/openai_compat/upstream_capability.go` 存在）、`extractOpenAISSEDataLine`、`setStringFieldInJSONObjects` 需确认存在；`OllamaCloudUsage*ExtraKey` 本地存在（`service` 常量）。
- 建议动作：若 Ollama Cloud（ForceChatCompletions）客户端需要 reasoning_content 兼容，按 W 移植并在 raw CC 请求/响应/SSE 三个挂钩点接入。**（2026-11-26 已处置：随 P4 D-4 整文件移植 `openai_gateway_ollama_cloud_cc_reasoning.go`，raw CC 三处挂钩点已接入；账号判定辅助函数在 P2 已先行落地）**
- 置信度：high

### backend/internal/service/openai_ws_execution_scope.go
- verdict: REAL_GAP
- W 能力点：WS 接入执行作用域键派生（用于抢占与会话级状态）：`resolveOpenAIWSExecutionScope`（thread-id → 会话 → 空）、`resolveOpenAIWSClientThreadID`（thread-id → x-codex-turn-metadata → x-codex-window-id → body client_metadata）、`resolveOpenAIWSExecutionLane`（按 request_kind turn/prewarm/compaction 主道，其余各自成道；无 thread 时按 x-openai-subagent 成道）、`parseCodexTurnMetadata`、`codexTurnMetadataThreadID`、`openAIWSExecutionTurnMetadata`、`openAIWSExecutionSubagent`、`openAIWSExecutionScopeSeed`、`codexTurnMetadata` 类型、`openAIWSThreadIDHeader`/`openAIWSWindowIDHeader`/request_kind 常量。
- 本地对应：REAL_GAP。实际检索词：`resolveOpenAIWSExecutionScope`、`resolveOpenAIWSClientThreadID`、`resolveOpenAIWSExecutionLane`、`openAIWSExecutionScopeSeed`、`parseCodexTurnMetadata`、`executionScope`/`ExecutionScope`、`request_kind` → 生产代码无执行作用域/lane 概念。本地仅有 thread-id 解析基础设施（`openai_codex_session_headers.go`、`openai_codex_identity_plan.go:385 codexRequestKindForContext`、`openai_gateway_scheduling.go` + `openai_sticky_compat.go:87 deriveOpenAISessionHashes`），但这些用于上游身份头/粘性会话，不是 WS 抢占作用域。
- 缺失率来源：N=10，M=10
- 依赖阻塞：`deriveOpenAISessionHashes`、`explicitOpenAIRequestSessionID`、`openAISubagentHeader`、`x-codex-turn-metadata` 处理（本地存在）→ 可复用，无硬阻塞。
- 建议动作：若需 codex 多智能体/子请求在 WS 上按线程+key+lane 隔离抢占与共享会话状态，按 W 移植；先确认本地 WS 转发是否存在对应"抢占/在飞轮次切断"语义的挂点，否则该文件只是提供键工具、无调用方。
- 置信度：medium（确认 W 符号缺失，但本地 WS 架构是否已有等价作用域机制未见明确调用点，需后续确认）

## 本批汇总

| # | W 文件 | verdict | N | M | 关键本地证据 / 检索词 |
|---|--------|---------|---|---|------------------------|
| 1 | service/grok_upstream_headers.go | PARTIAL | 7 | 2 | `openai_gateway_grok.go::applyGrokCLIHeaders`、`http_upstream.go::applyGrokCLIProxyHeaders`、`xai::ApplyCLIProxyHeaders`；缺 TLS/runtime 包装与 runtime 结构体 |
| 2 | service/account_test_service_cn_adaptive.go | REAL_GAP | 8 | 8 | 无 `testCNProviderAdaptive*`；仅 `account_test_service.go:689` 走 Chat Completions |
| 3 | handler/admin/account_opencode_go_usage.go | REAL_GAP | 8 | 8 | 无 handler/路由；仅 `cn_provider_quota_service.go:parseOpenCodeGoUsageTiers` |
| 4 | handler/admin/grok_media_eligibility_handler.go | PARTIAL | 9 | 5 | 服务层 `admin_account.go::ValidateGrokMediaEligibilityExtra`/`normalizeGrokMediaEligibilityExtra`、`account.go::GrokMediaGenerationEligibility`；handler+routes 缺失 |
| 5 | service/openai_responses_ingress_compat.go | REAL_GAP | 8 | 8 | 无 `normalizeOpenAIResponsesLegacyIngress` |
| 6 | service/ratelimit_service_ollama_429.go | REAL_GAP | 9 | 9 | 无 `handleOllamaCloudUsage429`/probe；`SetRateLimitedIfUnchanged` 缺失（`SetRateLimitedIfLater` 有） |
| 7 | repository/account_repo_opencode_go_usage.go | REAL_GAP | 10 | 10 | 无 `ListOpenCodeGoUsageGroupAccounts` 等；可参照 `account_repo_ollama_cloud_usage.go` |
| 8 | service/grok_team_rate_limit.go | REAL_GAP | 11 | 11 | 无 team+model 覆盖层；仅 per-account `grok_model_quota_block.go` |
| 9 | service/openai_gateway_ollama_cloud_cc_reasoning.go | REAL_GAP | 9 | 9 | 仅 `ensureDeepSeekChatReasoningPlaceholders`（DeepSeek），无 Ollama reasoning↔reasoning_content |
| 10 | service/openai_ws_execution_scope.go | REAL_GAP | 10 | 10 | 无执行作用域/lane；仅有 thread-id 解析基础设施 |

**计数：EQUIV=0，REAL_GAP=8，PARTIAL=2，N/A=0（共 10 个文件）**
