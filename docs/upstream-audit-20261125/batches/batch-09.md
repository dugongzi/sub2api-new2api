# batch-09 上游能力缺口甄别（只读）

- W（真源）：`C:\Users\mkbk\AppData\Local\Temp\sub2api-w`，冻结 SHA `328db26f450edbdf9f8d4344a3ea903ac6396842`
- L（本地）：`f:\Programming_projects\IdeaProjects\sub2api-new2api`
- 映射：`backend/internal/service/` → `backend/internal/application/service/`；`backend/internal/handler/` → `backend/internal/transport/http/handler/`

---

### backend/internal/handler/admin/custom_admin_key_proxies.go

- verdict: `REAL_GAP`
- W 能力点：
  - `scopedProxyOption` / `scopedProxyDTO`：受限密钥专用代理 DTO，白名单字段（id/name/protocol/host/port/status/expires_at），**不**复用含 username/password 的管理 DTO。
  - `(*ProxyHandler).scopedAdminProxyRead`：校验 `proxies.read` 全局权限；`GET /proxies/:id` 单条；`GET /proxies` 分页（page/page_size 上限校验、size≤100）；`ids` 批量按请求顺序回显且 ≤100；`/proxies/all` 无分页时走 `SampleProxyOptions` 抽样并设置 `X-Total-Count / X-Page / X-Page-Size / X-Total-Pages`、`Cache-Control: no-store`。
  - `scopedProxyOptions`：`ListProxyOptions(ctx,page,size,search)` 端口适配。
  - 路由入口：W `proxy_handler.go:60 / :92 / :127` 三个 handler 首行调用 `scopedAdminProxyRead` —— `GET /api/v1/admin/proxies`、`GET /api/v1/admin/proxies/all`、`GET /api/v1/admin/proxies/:id`。
- 本地对应：`REAL_GAP`（无任何等价符号）。实际检索词：`scopedAdminProxyRead|scopedProxyOption|ListProxyOptions|SampleProxyOptions|GetProxiesByIDs`。命中仅 `GetProxiesByIDs`：`backend/internal/application/service/admin_service.go:127`、`admin_proxy.go:54`、`transport/http/handler/admin/account_data.go:656`、`proxy_data.go:305`（供账号数据用，与 scoped 无关）。`ListProxyOptions` / `SampleProxyOptions` 在本地不存在。
  - 已核路由清单（`backend/internal/transport/http/server/routes/admin.go`）：`694 proxies.GET("", h.Admin.Proxy.List)`、`695 proxies.GET("/all", h.Admin.Proxy.GetAll)`、`702 proxies.GET("/:id", h.Admin.Proxy.GetByID)`。
  - 已核本地 handler（`transport/http/handler/admin/proxy_handler.go`）：`List`(127)、`GetAll`(156)、`GetByID`(188) 三个方法体内**没有** `adminaccess.RestrictedFromContext` 分支（全仓 `RestrictedFromContext` 仅 11 处，均不在 proxy handler：custom_admin_key_statistics.go / custom_admin_key_openai.go / custom_admin_key_accounts.go / custom_admin_key_statistics.go(service)）。
  - 语义证据（越权泄露）：`backend/internal/shared/adminaccess/catalog.go:49` 把 `proxies.read` 描述为"不含认证凭证"并放行 `GET /proxies`、`GET /proxies/all`、`GET /proxies/:id`；但本地这三个 handler 返回 `dto.ProxyFromServiceAdmin`，其 `AdminProxy` 定义 `transport/http/handler/dto/types.go:417-420` 含 `Password string \`json:"password,omitempty"\``，`dto/mappers.go:549-561` 明确填充 `Password: p.Password`（username 在 `dto.Proxy` 中同样返回）。即受限密钥可读到代理账号口令。
- 缺失率来源：N=4（scopedProxyOption、scopedProxyDTO、scopedAdminProxyRead、scopedProxyOptions）+3 个路由入口，M=0
- 依赖阻塞：需 application 层新增 `ListProxyOptions` / `SampleProxyOptions` 端口及 repository 实现（本地均无）；其余无阻塞。
- 建议动作：**最高优先级（安全）**。可先做最小止血：三个 handler 增加 `RestrictedFromContext != nil` 分支，改用白名单 DTO 并校验 id/ids/page_size；随后再补 options/抽样端口以对齐 W 的 100 条上限与 `/all` 抽样。
- 置信度：high

---

### backend/internal/handler/admin/scoped_admin_content_response.go

- verdict: `REAL_GAP`
- W 能力点：
  - `scopedPromoUsageResponse` + `adminPromoUsagesResponse`：受限密钥时把 `dto.PromoCodeUsage` 裁成 id/promo_code_id/user_id/bonus_amount/used_at，**剔除 `User` 资料**（调用点 W `promo_handler.go:210`）。
  - `scopedAnnouncementReadResponse` + `adminAnnouncementReadResponse`：受限密钥时把 `service.AnnouncementUserReadStatus` 裁成 user_id/eligible/read_at，**剔除 email/username/balance**（调用点 W `announcement_handler.go:255`）。
- 本地对应：`REAL_GAP`。实际检索词：`scopedPromoUsageResponse|adminPromoUsagesResponse|adminAnnouncementReadResponse|scopedAnnouncementReadResponse` → 0 命中。
  - 已核路由清单（`routes/admin.go`）：`740 promoCodes.GET("/:id/usages", h.Admin.Promo.GetUsages)`；`617 announcements.GET("/:id/read-status", h.Admin.Announcement.ListReadStatus)`。
  - 已核本地 handler：`admin/promo_handler.go:187-210 GetUsages` 直接 `response.Paginated(c, out, ...)`；`admin/announcement_handler.go:225-255 ListReadStatus` 直接 `response.Paginated(c, items, ...)`，均无受限分支。
  - 可达性证据：`adminaccess/catalog.go:71`（`announcements.read` → `GET /announcements/:id/read-status`）、`:74`（`promo.read` → `GET /promo-codes/:id/usages`），受限密钥可被授予。
  - 泄露内容证据：`dto.PromoCodeUsage` 含 `User *User \`json:"user,omitempty"\``（`handler/dto/types.go:763-771`）；`service.AnnouncementUserReadStatus` 含 `Email/Username/Balance`（`application/service/announcement_service.go:62-69`）。
- 缺失率来源：N=4，M=0
- 依赖阻塞：无（纯 handler 层响应裁剪）。
- 建议动作：高优先级（安全、改动面小）；补两个辅助构造函数并在两个 handler 内按 `RestrictedFromContext` 分支调用。
- 置信度：high

---

### backend/internal/service/content_moderation_typesafe.go

- verdict: `REAL_GAP`
- W 能力点：
  - `TypeSafeModerationRulesVersion`（`content-audit-13-zh-v1`）与 `typeSafeModerationRules`：13 类（harassment…violence/graphic）中文判定规则表。
  - `typeSafeModerationQuestions`：把规则转成 `typesafe.Question{Type:"noul"}` 集合。
  - `typeSafeText`：从 `string` 或 `[]moderationAPIInputPart` 抽取文本并统计被跳过的图片数。
  - `(*ContentModerationService).callTypeSafeModeration`：调用 `typesafe.Evaluate`，产出 `CategoryScores` 与 `ContentModerationEngineMeta{Engine: typesafe, Model, RulesVersion, SkippedImages}`。
  - `moderationAttemptMeta`：Attempt 阶段的引擎元信息。
  - 所属子系统（提供 `ContentModerationEngineTypeSafe` / `ContentModerationConfig.Engine` / `EngineConfigs` / `TypeSafe` / `EngineMeta`）：W `content_moderation_engines.go`。
- 本地对应：`REAL_GAP`。实际检索词：`TypeSafeModerationRulesVersion|callTypeSafeModeration|ContentModerationEngineTypeSafe|ContentModerationEngine|EngineMeta|RulesVersion|SkippedImages|EngineProfile|typesafe.Evaluate` → 在 `application/service` 全 0 命中。
  - 本地 `application/service/content_moderation.go` 的 `ContentModerationConfig` 无 `Engine` 字段，仅 OpenAI 形态（`defaultContentModerationBaseURL` + `ContentModerationDefaultThresholds()` 阈值表）；`moderationAPIResult`（`content_moderation_test_input.go:122-125`）只有 Flagged/CategoryScores，无 EngineMeta。
  - 本地 `backend/internal/modules/typesafe`（W 为 `internal/pkg/typesafe`）只有 SystemOne 协议能力：`client.go` 的 `NewSystemOneRequest`/`DecodeSystemOneResponse`、`systemone.go` 的 `ValidateSystemOneRequest`；**无** `Evaluate` / `Question` / `Request` / `Result`（W `pkg/typesafe/client.go:22/27/33/132`）。
  - 易混淆项（不计等价）：本地 `ContentModerationProtocolTypeSafeSystemOne`（`content_moderation.go:46`，测试 `content_moderation_systemone_test.go`）是"对 TypeSafe 平台流量做文本抽取后送 OpenAI 审核"的输入协议，与"用 TypeSafe 当作审核引擎"不同。本地 13 类目清单 `contentModerationCategoryOrder` 与 W 规则键同名，但不含判定规则文本/引擎调用。
- 缺失率来源：N=6，M=0
- 依赖阻塞：单片不可编译。需同时引入 engine profile 子系统（`content_moderation_engines.go`）、setting/DB 配置字段（Engine/EngineConfigs/TypeSafe）、以及 `typesafe.Evaluate/Question/Request/Result`。
- 建议动作：按"内容审核多引擎（typesafe）"整体特性评估，不建议单片移植；若上游确实需要，先落 profile 抽象再落本文件。
- 置信度：high

---

### backend/internal/service/openai_apikey_health_breaker.go

- verdict: `PARTIAL`
- W 能力点：
  - `isOpenAIAPIKeyHealthBreakerAccount`：仅 `PlatformOpenAI + AccountTypeAPIKey + IsPoolMode()`。
  - `classifyOpenAIAPIKeyHealthFailure`：排除 context 取消、凭证失败、`RequestScopedTransient`、`RetryableOnSameAccount`、`Scope==Request/Provider`；仅 429 / ≥500 判为账号健康失败（含 `OpenAIImagesUpstreamError`）。
  - `(*RateLimitService).ObserveOpenAIAPIKeyHealthFailure`：按 `settings.WindowMinutes` 窗口计数 → 达 `FailureThreshold` 写 `TempUnschedState`（reason=`openai_apikey_health_breaker`）+ `accountRepo.SetTempUnschedulable` + `tempUnschedCache.SetTempUnsched` + `notifyAccountSchedulingBlocked`，冷却 `CooldownMinutes`。
  - `ObserveOpenAIAPIKeyHealthSuccess`：不重置窗口（避免热路径多一次 Redis）。
  - 依赖：`OpenAIAPIKeyHealthBreakerSettings`（enabled/window_minutes/failure_threshold/cooldown_minutes，默认 Enabled=false）、`SettingService.GetOpenAIAPIKeyHealthBreakerSettings`、temp_unsched cache `RecordOpenAIAPIKeyHealthFailure`。消费者：W `openai_account_scheduler.go:2568 / :2589`。
- 本地对应：`PARTIAL`（机制相近，语义不同；无等价符号）。实际检索词：`openAIAPIKeyHealth|OpenAIAPIKeyHealth|apikey_health_breaker` → 0 命中；`GetOpenAIAPIKeyHealthBreakerSettings` → 0 命中。
  - 本地近似机制：`application/service/ratelimit_service.go:202-313 ::maybeAutoDisableOpenAIAccountOnFailure` —— 仅 `IsOpenAIOAuth()`（**OAuth**，非 APIKey 池）、只计 429/502、Redis 计数器 `OpenAIFailureCounterCache.IncrementOpenAIFailureCount`（`infrastructure/repository/openai_failure_counter_cache.go`，固定 TTL 30min、**成功即 Reset**、无滑窗/无 cooldown），命中后 `setAccountSchedulableWithReasonAndAutoEnable(..., false, ...)` **永久停调度**（`AccountAutoEnableSourceOpenAIOAuthFailure`）。配置来自 `RateLimit429CooldownSettings.AutoDisable*`（`settings_view.go:691-733`），与 W 的独立 setting key 不同。
  - 健康检查体系对比：本地 `account_usage_service.go` 的 `openAIProbeCache`（用量/vendor 探测 10min TTL）与失败熔断无关；不存在按窗口累计 5xx 并临时冷却的 APIKey 池保护。
- 缺失率来源：N=4，M=0（等价 0；参考点 `ratelimit_service.go::maybeAutoDisableOpenAIAccountOnFailure`）
- 依赖阻塞：需新增 setting key `openai_apikey_health_breaker_settings` + SettingService getter/cache + temp_unsched cache 的窗口化 `RecordOpenAIAPIKeyHealthFailure`。batch-08 提到 "#5 setting 依赖本批 #4 的熔断消费者" —— 核实结论：本地确实缺消费者，setting 若单独落地将无调用方（死配置）。
- 建议动作：作为独立"OpenAI APIKey 池健康熔断（窗口计数 + 临时冷却）"特性评估，与 batch-08 的 setting 同批落地；不要用本地 OAuth 自动停用逻辑替代——本地对 pool-mode 账号在 `handleUpstreamInsufficientBalance` 直接 `return false`，无任何 5xx 收敛。
- 置信度：high

---

### backend/internal/service/openai_json_object_field_edit.go

- verdict: `PARTIAL`
- W 能力点：
  - `jsonObjectStringFieldEdit`、`setStringFieldInJSONObjects`：一次复制 body，按 gjson `Index` 绝对偏移批量给数组对象写字符串字段，结果与逐个 `sjson.SetBytes` 逐字节一致；定位不可靠时返回 `ok=false` 让调用方回退。
  - `jsonObjectHasMembers`、`appendSJSONString`：复刻 sjson 的逗号判定与字符串编码。
  - 目的：避免 k 处修改 × body 长度 n 的 O(k·n) 复制（agent 长对话可达上百 MB 复制）。
  - 调用点 W：`openai_gateway_ollama_cloud_cc_reasoning.go:103`（字段 `reasoning`）、`openai_gateway_responses_chat_fallback.go:523`（字段 `reasoning_content`）。
- 本地对应：`PARTIAL`。实际检索词：`setStringFieldInJSONObjects|jsonObjectStringFieldEdit|appendSJSONString|jsonObjectHasMembers` → 0 命中。
  - 本地已有**同语义等价优化**（内联专用实现）：`backend/internal/application/service/openai_deepseek_compat.go:104 ::ensureDeepSeekChatReasoningPlaceholders` —— gjson ForEach 取每个 message 的 Index、单次 splice 拼回，注释明确"Setting every path against the full request repeatedly copied all history (quadratic in the number of assistant turns)"；调用点 `openai_gateway_cc_pipeline.go:219`。字段范围仅 `messages[].reasoning_content`（本地 `openai_gateway_responses_chat_fallback_test.go` 的 reasoning_content 场景已覆盖）。
  - 差异：本地为 reasoning_content 专用，未抽象通用 helper；W 的第二调用点（ollama cloud CC 的 `reasoning` 字段）落在本批 #7 缺失特性内。
- 缺失率来源：N=4，M=1（`ensureDeepSeekChatReasoningPlaceholders` 覆盖主用例；通用 helper 与 `appendSJSONString` 无对应）
- 依赖阻塞：#7 相关调用点随 ollama cloud 特性缺失而缺失。
- 建议动作：无需单独移植（性能目标已由本地实现达成）；若后续移植 #7 或其它多字段批量改写，再考虑抽出通用 helper。**（2026-11-26 已处置：随 P4 D-4 引入 ollama cloud reasoning 归一化，`openai_json_object_field_edit.go` 已按 W 逐字移植并被 `normalizeOllamaCloudChatCompletionsRequest` 使用；`ensureDeepSeekChatReasoningPlaceholders` 的内联实现保留不变）**
- 置信度：high

---

### backend/internal/service/openai_codex_models_pinned.go

- verdict: `REAL_GAP`
- W 能力点：
  - `ErrNoPinnedCodexModelsAccounts`：无可用的固定 manifest 账号。
  - `isPinnedCodexModelsAccountUsable`：刻意比 `IsSchedulable()` 更窄（忽略优先级/负载/限流窗口/临时冷却，只看 active + Schedulable + 未过期）。
  - `mergeCodexModelsManifestBodies`：首个 body 作 envelope base，`models` 按 slug 首次出现优先合并；无 slug 按原文指纹去重；未变化时返回原 body。
  - `(*OpenAIGatewayService).FetchPinnedCodexModelsManifest`：只用 `group.CodexModelsManifestConfig.AccountIDs` 拉取 → `CompleteAPIKeyCodexModelsManifestForClient` + `ApplyPinnedCodexModelsMapping` → 合并；返回合并 body 与首个成功账号（ops 归因）。
  - `pinnedOpenAIModelsResult`、`fetchPinnedOpenAIModels`：配置序筛选、并发 fanout、部分失败仅告警 `openai_models_pinned_partial_failure`。
  - 消费点 W：`handler/openai_codex_models_handler.go:40-72`（`FetchPinnedCodexModelsManifest` + `FallbackToScheduler` + `MergeGroupConfiguredCodexModels` + `writeOpenAIModelsResponse`）。
- 本地对应：`REAL_GAP`（仅类型脚手架、未接线）。实际检索词：`FetchPinnedCodexModelsManifest|mergeCodexModelsManifestBodies|fetchPinnedOpenAIModels|ErrNoPinnedCodexModelsAccounts|CodexModelsPinned|PinnedCodex|CodexModelsManifestConfig|FallbackToScheduler|MergeGroupConfiguredCodexModels`。
  - 命中仅 `backend/internal/domain/codex_models_manifest_config.go`（`GroupCodexModelsManifestConfig{Enabled, AccountIDs, FallbackToScheduler}`），且 `GroupCodexModelsManifestConfig` 全仓只有该定义自身命中 → **未被任何 service/Group 引用**；`codex_models_manifest_config` JSON tag 在本地 0 命中（service `Group` 无该字段，持久化也无）。
  - `FetchCodexModelsManifest` 本地存在（`openai_codex_models_service.go` 与测试），但本地 handler `openai_codex_models_handler.go:92-100` 只对调度器选出的单个 account 调用，没有 `CodexModelsManifestConfig.Enabled` 分支；`MergeGroupConfiguredCodexModels` 本地 0 命中。
- 缺失率来源：N=6，M=0（domain 类型未接线，不计 M）
- 依赖阻塞：需 Group 模型/持久化承载 `codex_models_manifest_config`、`accountRepo.ListByGroup` 端口、`ApplyPinnedCodexModelsMapping` / `CompleteAPIKeyCodexModelsManifestForClient` / `codexModelsManifestBodyETag` / `MergeGroupConfiguredCodexModels` 等配套（本地多数缺失）。
- 建议动作：中优先级；按"分组级固定 manifest 账号（含回退调度器）"整体特性评估，先确认 domain 类型是否已有迁移/API 契约。
- 置信度：high

---

### backend/internal/service/openai_gateway_ollama_cloud_max_tokens.go

- verdict: `REAL_GAP`
- W 能力点：
  - `OllamaCloudMaxTokensCapExtraKey`（`ollama_max_tokens_cap`）、`ollamaCloudDefaultMaxTokensCap`=65535。
  - `clampOllamaCloudUpstreamMaxTokens`：raw CC 出站钩子（`forwardAsRawChatCompletions` 与 responses→CC 回退共用），按 `GetOpenAIBaseURL` 是否 ollama.com + DeepSeek 模型或 ollama-raw-CC 账号判定。
  - `ollamaCloudResponsesUpstreamBaseURL`、`ollamaCloudResponsesMaxOutputTokensClamp`：原生 `/v1/responses` 路径的 `max_output_tokens` clamp（实测 256000 被上游 400）。
  - `ollamaCloudMaxTokensCap`：extra 取值（float64/int64/int/json.Number，0/负=显式禁用）。
  - `clampOllamaCloudMaxTokens`：把 `max_tokens` / `max_completion_tokens` 单向压到 cap，非法 JSON 原样返回。
  - 调用点 W：`openai_gateway_chat_completions_raw.go:187`、`openai_gateway_forward.go:663`、`openai_gateway_responses_chat_fallback.go:109`。
- 本地对应：`REAL_GAP`（与 batch-04 结论一致）。实际检索词：`ollama_max_tokens_cap|ollamaCloudDefaultMaxTokensCap|clampOllamaCloud|OllamaCloudMaxTokensCapExtraKey`、`ollama\.com`、`isOllamaCloudBaseURL|ollamaCloud|OllamaCloud`。
  - 前两组在 `application/service` 内无命中（`65535` 仅命中 `resources/model-pricing/model_prices_and_context_window.json` 与 `bootstrap/setup/cli.go` 端口校验等噪声）；`ollama.com` 只出现在 `infrastructure/repository/account_repo_ollama_cloud_usage*`（用量抓取的 base_url 匹配），不是 gateway。
  - 本地 `OllamaCloud*` 仅为 admin 用量服务：`account_ollama_cloud_usage.go`、`OllamaCloudUsageService`（routes/admin.go:538-557）。
  - 本地 `openai_gateway_cc_pipeline.go` 全文无 `max_tokens|max_completion_tokens|max_output_tokens` 处理；DeepSeek 识别为 `isDeepSeekModelName`（`openai_deepseek_compat.go:21`），但未与 ollama.com 出站或 token 上限联动。
- 缺失率来源：N=7，M=0
- 依赖阻塞：无（可按 raw CC 出站 + responses 前向两处钩子独立移植）。
- 建议动作：高性价比补齐（属上游 400 硬故障，非可选优化）；移植时注意与 `ensureDeepSeekChatReasoningPlaceholders` 的解耦调用顺序。
- 置信度：high

---

### backend/internal/service/openai_images_balance.go

- verdict: `PARTIAL`
- W 能力点：
  - 常量 `OpenAIImagesInsufficientBalanceReason` / `...Code`(`insufficient_balance`) / `...Message`、`openAIImagesBalanceCooldown`=5min。
  - `isOpenAIImagesInsufficientBalance` + `hasOpenAIImagesInsufficientBalance` + `isOpenAIImagesErrorContainer`：只在结构化字段（`errorkey`/`error_key`/`code` == `insufficient_balance`）于容器键内递归 depth≤6 命中，**避免把回显 prompt 当余额信号**。
  - `(*OpenAIGatewayService).coolOpenAIImagesInsufficientBalance`：写 `openai:image_generation` 模型级限流 5min（reason=同常量）+ 本地快照。
  - `newOpenAIImagesInsufficientBalanceFailoverError`：`ClientStatusCode=402` + `ClientMessage` + `NextAccountRetry`。
- 本地对应：`PARTIAL`（有通用余额检测，无 images 专项冷却/402）。实际检索词：`isOpenAIImagesInsufficientBalance|coolOpenAIImagesInsufficientBalance|OpenAIImagesInsufficientBalance|insufficient_balance` → 无 images 专项符号。
  - 近似能力 1：`application/service/upstream_insufficient_balance.go:19 ::isUpstreamInsufficientBalanceError`（结构化 marker + **message 短语**（含中文、含回显文本路径）→ 语义比 W 宽松，W 正是为规避回显误判才收紧）。
  - 近似能力 2：`ratelimit_service.go:690 ::handleUpstreamInsufficientBalance` —— 命中即 `SetSchedulable(false)` **永久停用**（需账号 `auto_disable_on_upstream_insufficient_balance`），且 `account.IsPoolMode()` 直接 `return false`（pool-mode 账号无保护）。
  - 调用点：`openai_images_responses.go:904` 调 `autoDisableOnUpstreamInsufficientBalance`（`openai_account_runtime_block_fastpath.go:54`），失败后返回 `newOpenAIUpstreamFailoverError`（状态码透传，非 402）。
  - 本地图片冷却键 `openAIImageGenerationRateLimitKey`（`model_rate_limit.go:17`）仅被 429/OAuth-tool-unavailable 路径使用：`openai_images_responses.go:2201 ::coolOpenAIImagesOAuthTool`（30min，reason=`openai_images_oauth_tool_unavailable`），与余额无关。
- 缺失率来源：N=8，M=1（检测语义部分重叠，不计等价）
- 依赖阻塞：无（本地已有 model rate limit 端口与 `setAccountModelRateLimitSnapshot`）。
- 建议动作：中优先级；当前 pool-mode 图片账号余额耗尽会反复重试（request-local），且普通账号会被永久停用而非 5min 冷却 —— 与 W 的"短冷却 + 402 换号"体验不同。
- 置信度：high

---

## 本批汇总

| # | W 文件 | verdict | N | M | 优先级 | 关键依据 |
| --- | --- | --- | --- | --- | --- | --- |
| 1 | handler/admin/custom_admin_key_proxies.go | REAL_GAP | 4(+3 路由入口) | 0 | P0（安全） | 本地 `/proxies`、`/all`、`/:id` 三 handler 无 scoped 分支，向受限密钥返回 `AdminProxy.Password`/`username` |
| 2 | handler/admin/scoped_admin_content_response.go | REAL_GAP | 4 | 0 | P0（安全） | `GET /promo-codes/:id/usages`、`GET /announcements/:id/read-status` 无受限裁剪，泄露 `User` 资料与 Email/Username/Balance |
| 3 | service/content_moderation_typesafe.go | REAL_GAP | 6 | 0 | P2 | 本地无 engine profile 子系统；`modules/typesafe` 无 `Evaluate`；13 类目表同名但无引擎调用 |
| 4 | service/openai_apikey_health_breaker.go | PARTIAL | 4 | 0 | P1 | 本地仅有 OAuth 专用、无窗口、永久停用的 `maybeAutoDisableOpenAIAccountOnFailure`；APIKey 池模式无保护 |
| 5 | service/openai_json_object_field_edit.go | PARTIAL | 4 | 1 | P3 | 本地 `ensureDeepSeekChatReasoningPlaceholders` 已单次 splice 等价覆盖；通用 helper 与 `reasoning` 调用点缺 |
| 6 | service/openai_codex_models_pinned.go | REAL_GAP | 6 | 0 | P2 | 仅 `domain.GroupCodexModelsManifestConfig` 定义，未被引用；handler 无固定账号分支，`MergeGroupConfiguredCodexModels`/`FetchPinnedCodexModelsManifest` 缺 |
| 7 | service/openai_gateway_ollama_cloud_max_tokens.go | REAL_GAP | 7 | 0 | P1 | 本地无 ollama.com 出站识别、无 65535 cap、无 `ollama_max_tokens_cap` extra（与 batch-04 一致） |
| 8 | service/openai_images_balance.go | PARTIAL | 8 | 1 | P2 | 本地通用余额检测（含回显文本风险）→ 永久停用/失败即透传；缺结构化-only 检测、5min 冷却与 402 换号 |

- 计数：REAL_GAP = 5（#1 #2 #3 #6 #7）；PARTIAL = 3（#4 #5 #8）；EQUIV = 0；N/A = 0。
- 最高优先级缺口：#1 `custom_admin_key_proxies.go`（受限管理密钥可读取代理口令，属越权/凭证泄露），紧随 #2（受限密钥读取用户邮箱/余额）。
- 交叉核对：batch-04 关于 #7 缺失的结论成立；batch-08 关于 "#5 setting 依赖 #4 熔断消费者" 成立——本地连消费者与 setting 都缺，单独落 setting 会成死配置。
