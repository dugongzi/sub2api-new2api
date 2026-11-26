# batch-04 上游能力缺口甄别

- W（只读真源）：`C:\Users\mkbk\AppData\Local\Temp\sub2api-w`，冻结 SHA `328db26f450edbdf9f8d4344a3ea903ac6396842`
- L（本地）：`f:\Programming_projects\IdeaProjects\sub2api-new2api`
- 映射：`backend/internal/service/` → `backend/internal/application/service/`；`backend/internal/repository/` → `backend/internal/infrastructure/repository/`
- 纪律说明：以下每条结论均来自实际 Read（W 全文）与实际 Grep（L `backend/` 全域），"本地对应" 中的检索词即实际执行过的模式。

---

### backend/internal/repository/http_upstream_keepalive_linux.go

- verdict: REAL_GAP
- W 能力点：`upstreamDialControl`（+ 私有常量 `tcpUserTimeout = 0x12`）：Linux 上对每个上游 socket 在 connect 前 `setsockopt(TCP_USER_TIMEOUT)`，取值 = `upstreamKeepAliveIdle(15s) + upstreamKeepAliveInterval(5s)*upstreamKeepAliveCount(3)` = 30s，使对端失联的 TCP 连接在 30s 内被内核中止（对比 Go 默认 KeepAlive 30s/interval 15s/count 9 的 165s）。失败仅告警不阻断 dial。同族 `_other.go`（`//go:build !linux`）把 `upstreamDialControl` 声明为 nil 变量，`http_upstream_keepalive.go`（无 build tag，两平台共用）定义四个常量，并被 `http_upstream.go::newUpstreamDialer` 以 `KeepAliveConfig{Idle,Interval,Count}` + `Control: upstreamDialControl` 挂到 `Transport.DialContext`。
- 本地对应：REAL_GAP。实际检索词：`http_upstream_keepalive*`（Glob `backend/internal/infrastructure/repository/` 与 `backend/internal/repository/` 均无该文件族）、`KeepAlive|keepalive|TCP_USER_TIMEOUT|tcpUserTimeout|DialControl|upstreamDialControl`、`net.Dialer`、`SetsockoptInt`。证据：L 的 `http_upstream.go:1665-1668` `newUpstreamDialer()` 只设 `Timeout` + `KeepAlive: defaultUpstreamDialKeepAlive`（`http_upstream.go:67` = 30s），无 `KeepAliveConfig{Idle/Interval/Count}`、无 `Control`；`http_upstream.go:1708 buildUpstreamTransportWithDialer` 仅挂 `DialContext`。`TCP_USER_TIMEOUT`/`SetsockoptInt` 在 L 仅出现于 `platform/egress/freebind_linux.go:14`（IPV6_FREEBIND），与本能力无关。L 无任何 keepalive 调优文件 → 未以"无 build-tag 单文件覆盖两平台"。
- 缺失率来源：N=2（常量 + 控制函数），M=0
- 依赖阻塞：W 的共享常量文件 `http_upstream_keepalive.go`（四个常量）与 `_other.go`（nil 变量）不在本批清单内；移植须与 `newUpstreamDialer` 的 `KeepAliveConfig`/`Control` 一起改，否则 3 个文件落地也无法生效。
- 建议动作：按 W 三文件结构引入（常量 + linux 实现 + !linux nil 变量），并在 L `newUpstreamDialer()` 设置 `KeepAliveConfig`、`Control: upstreamDialControl`；同步检查 `buildUpstreamTransport` 的另一条 TLS 指纹/代理 dialer 分支。
- 置信度：high

---

### backend/internal/service/anthropic_models_list.go

- verdict: REAL_GAP
- W 能力点：`(*GatewayService).ExpandAnthropicLongContextModels(ctx, group, models)`：`GET /v1/models` 的 Anthropic 列表扩展——对每个请求模型，遍历可调度 Anthropic 账号，若该账号映射后上游模型 `metadata.ContextWindow >= 900_000`，追加 `model + "[1m]"` 变体（已存在则跳过；已是 `[1m]` 或含 `*` 的模型跳过；考虑 group 路由账号白名单）。调用点为 `handler/gateway_handler.go:1209`。
- 本地对应：REAL_GAP。实际检索词：`ExpandAnthropicLongContextModels`、`claudeCodeLongContextModelSuffix`、`LongContextModels`、`ContextWindow|900000|900_000`、`GetUpstreamModelMetadata`、`Expand[A-Z]\w*Model`、`\[1m\]`。证据：L 只有 `gateway_request.go:136 const claudeCodeLongContextModelSuffix = "[1m]"` 及 `:141-143` 的**剥后缀**逻辑（入站归一），没有任何列表扩展；`gateway_handler_models.go:120-171 apiKeyBindingsAvailableModels` 直接用 `GetAvailableModels` + custom list/allowlist 过滤，无 expansion；`gateway_service.go:1242 GetAvailableModels` 只收集 mapping/snapshot 模型集合，无 `[1m]` 变体。
- 缺失率来源：N=1，M=0
- 依赖阻塞：~~需要"账号级上游模型元数据（context window）"访问器；L 无 `GetUpstreamModelMetadata`。可用替代：`internal/modules/modelcatalog` 的 `Descriptor.context_window`~~ **更正（2026-11-26）**：不采用替代。W 的 `GetUpstreamModelMetadata` 读的就是 `extra["upstream_model_metadata"]`（与本地 `modelcatalog.ExtraKey` 同一字符串），条目字段名同为 `context_window`，直接逐字补齐即可；其余依赖 `Account.IsAnthropic()`（`account.go:1653`）、`Account.IsModelSupported()`（`account.go:1071`）、`Group.GetRoutingAccountIDs()`（`group.go:305`）本地均已有。
- 建议动作：新增等价 Service 方法 + 在 `gateway_handler_models.go` 的 Anthropic 分支调用；元数据先接 modelcatalog descriptor，避免新造 account metadata 层。**（2026-11-26 已处置：新增 `service/anthropic_models_list.go` 逐字实现；W 依赖的 `Account.GetUpstreamModelMetadata` 等 5 个符号已逐字补进 `upstream_models.go`（读同一 extra key），并由 `service/upstream_models_metadata_test.go` 证明本地 `modelcatalog.Snapshot` 写入格式可被该 getter 读取；`gateway_handler_models.go` 的 Anthropic 分支按 W 顺序接入；移植 W 12 子例表驱动测试）**
- 置信度：high

---

### backend/internal/service/chat_completions_metadata.go

- verdict: REAL_GAP
- W 能力点：`withChatCompletionsMetadataUserID(chatBody, anthropicBody)`：把 Chat Completions 请求顶层 `metadata.user_id`（仅当为 string 且 `ParseMetadataUserID` 可解析、SessionID 非空）以原始 JSON token 写入转换后的 Anthropic body 的 `metadata`（其余 metadata key 全丢弃），用于 Anthropic 侧会话亲和。调用点：`gateway_forward_as_chat_completions.go:99`、`openai_gateway_chat_completions_anthropic_native.go:97`。
- 本地对应：REAL_GAP。实际检索词：`withChatCompletionsMetadataUserID`、`ParseMetadataUserID`、`metadata.user_id`、`anthropicBody`、`ChatCompletionsToAnthropic`。证据：L 同名两个调用点文件都在（`gateway_forward_as_chat_completions.go:73-100` 转换后仅做 `validateClaude55Request` → OAuth mimicry → cache control；`openai_gateway_chat_completions_anthropic_native.go:90-103` 同样无此步），且 `gateway_forward_as_chat_completions.go:84-86` 明确只对 OAuth 账号做 metadata 注入（mimicry），APIKey 透传路径的客户端 `metadata.user_id` 完全丢失。`ParseMetadataUserID` 存在（`claude_code_validator.go:152` 等）。
- 缺失率来源：N=1，M=0
- 依赖阻塞：无（`ParseMetadataUserID`、`gjson`/`sjson` 均已在 L 使用）
- 建议动作：新增 helper，并在两个调用点的 marshal 之后、mimicry 之前调用，保持原始字节 token。
- 置信度：high

---

### backend/internal/service/claude55_thinking.go

- verdict: PARTIAL
- W 能力点：`adaptThinkingToClaude55(body, model)`：对 Claude 5.5 签名思考模型（opus/sonnet/haiku-5-5、fable/mythos-5）在出站前改写被上游拒绝的 thinking 模式——`enabled` → `adaptive` 并删除 `thinking.budget_tokens`；`disabled` 在 Sonnet 5.5 上 → `between_tools`；其余模式留给 `validateClaude55Request` 判定。
- 本地对应：PARTIAL。`f:\Programming_projects\IdeaProjects\sub2api-new2api\backend\internal\application\service\gateway_claude55_policy.go::validateClaude55Request`（只校验，命中 `enabled/disabled` 直接返回 400 错误文案，不修正）；`f:\...\application\service\thinking_display.go::NormalizeAnthropicThinkingDisplay` + `thinkingDisplayOptInPrefixes`（`claude-sonnet-5`、`claude-opus-5` 等前缀，含 5.5）实现了 `enabled`→`adaptive` + 删 `budget_tokens` + 补 `thinking.display=summarized`，但：① 仅在 `GetThinkingDisplayMode(ctx) != "off"` 时生效（`gateway_forward.go:124/393`），而默认解析为 off（`setting_features.go:1311/1345`）；② 完全不含 `disabled`→`between_tools` 分支；③ 无 `isClaude55SignedThinkingModel` 之外的门控（对 sonnet-5 全族生效，非仅 5.5）。实际检索词：`adaptThinkingToClaude55`、`isClaude55SignedThinkingModel`、`between_tools`、`IsSonnet55`、`thinking.type.*adaptive`。
- 缺失率来源：N=1，M=0（enabled→adaptive 分支被另一路径"半覆盖"；`between_tools` 分支完全缺失）
- 依赖阻塞：无（`claude.IsSonnet55`/`IsOpus55`/`IsHaiku55`/`IsFable52`/`IsMythos52` 存在于 `internal/shared/claude/effort_catalog.go`）
- 建议动作：新增 unconditional `adaptThinkingToClaude55`，在 `validateClaude55Request` 之前调用，补 `disabled`→`between_tools`（仅 Sonnet 5.5），避免 5.5 客户端默认 `enabled` 硬 400。
- 置信度：high

---

### backend/internal/service/gemini_compat_response_format.go

- verdict: REAL_GAP
- W 能力点：`applyGeminiChatResponseFormat(geminiReq, responseFormat, upstreamModel)`：把 Chat Completions 的 `response_format` 写进 Gemini `generationConfig`——`json_object` → `responseMimeType=application/json`；`json_schema` 再原样写 `responseJsonSchema`（不转 OpenAPI responseSchema）。跳过：请求带 `tools`（Gemini 2.x 禁同用）、`upstreamModel` 为图片输出模型、非法/缺省/非 object。调用点：`gemini_chat_completions_compat_service.go:109`。
- 本地对应：REAL_GAP。实际检索词：`applyGeminiChatResponseFormat`、`response_format`（service 全域仅 deepseek compat / grok bridge / images 用途）、`generationConfig`（仅 antigravity 路径）、`responseMimeType`（仅 `antigravity_gateway_gemini.go:508 normalizeGeminiResponseSchema` 的反向改写）、`ToGeminiRequest|toGemini|ChatCompletionsToGemini`。证据：L 的调用点文件存在（`gemini_chat_completions_compat_service.go:97-105`：convert → image gate → function-call signature → thinking config），但完全没有 response_format 步骤；`shared/apicompat` 无 gemini 相关文件。
- 缺失率来源：N=1，M=0
- 依赖阻塞：无（`isGeminiImageOutputModel` 存在于 `gemini_image_generation_gate.go:51`；`gjson`/`sjson` 已用）
- 建议动作：新增 helper，并在 `forwardClaudeBodyAsChatCompletions` 的 105 行后以原始 CC body 的 `response_format` 调用。**（2026-11-26 已处置：随 P4 落地 `gemini_compat_response_format.go` + signature 加 `responseFormat` + W 同 commit 的 Code Assist 原字节嵌入 `sjson.SetRawBytes`；测试 4 组）**
- 置信度：high

---

### backend/internal/service/gemini_upstream_transport_error.go

- verdict: PARTIAL
- W 能力点：`geminiTransportFailoverBody`（Google 格式 502 体）+ `(*GeminiMessagesCompatService).handleUpstreamTransportError(ctx, c, account, err)`：Gemini 三条转发路径（原生 / Claude 兼容 / Chat Completions 兼容）的传输层失败统一处理——客户端断开（`isClientCanceledTransportError`）原样返回；否则 sanitize + `setOpsUpstreamError(0)` + Ops 事件（status 0，kind=request_error，含代理归属）；`classifyUpstreamTransportError(err).Persistent` 时 `tempUnscheduleAccountForTransportError` 临时摘号；其余返回 `*UpstreamFailoverError{502, geminiTransportFailoverBody}` 交给 handler 换号；不写响应。
- 本地对应：PARTIAL。路径内联实现在 `f:\...\application\service\gemini_messages_compat_service.go:723-742`、`:1281-1311` 与 `gemini_chat_completions_compat_service.go:143-...`：已有 `sanitizeUpstreamErrorMessage` + `appendOpsUpstreamError(status 0, kind=request_error)` + `setOpsUpstreamError`，但 ① 无持久性/瞬时分类，不做临时摘号；② 不做换号，而是同账号 backoff 重试后在耗尽时直接 `writeClaudeError/writeGoogleError` 返回；③ 无 `isClientCanceledTransportError`（只用 `errors.Is(context.Canceled)` 早退）；④ 无 `geminiTransportFailoverBody`。实际检索词：`handleUpstreamTransportError`、`geminiTransportFailoverBody`、`classifyUpstreamTransportError`、`tempUnscheduleAccountForTransportError`、`isClientCanceledTransportError`。
- 缺失率来源：N=2（错误体常量 + 处理方法），M=1（Ops 记录/脱敏已在各路径等价内联；failover + 摘号缺失）
- 依赖阻塞：W 的两个基础件不在本批 —— `classifyUpstreamTransportError`/`isClientCanceledTransportError`（`openai_upstream_transport_error.go:68/98`）与 `tempUnscheduleAccountForTransportError`（`gateway_upstream_transport_error.go:97`），L 均无。L 侧 `Account.TempUnschedulableUntil` 字段存在（`account.go:60`），可承载摘号。
- 建议动作：先移植分类与摘号两个 helper，再抽公共 `handleUpstreamTransportError` 并改三条路径返回 `UpstreamFailoverError`（保留 Google 格式体）。**（2026-11-26 已处置：随 P3 落地 `gemini_upstream_transport_error.go` + 3 处调用点替换 + countTokens 本地估算兜底；分类器/摘号 helper 已在同批 P3 泛化落地）**
- 置信度：high

---

### backend/internal/service/ollama_cloud_messages_max_tokens.go

- verdict: REAL_GAP
- W 能力点：`clampOllamaCloudAnthropicMessagesMaxTokens(account, baseURL, body)`：Anthropic Messages 出站（/v1/messages，含 CC / Responses 桥接与 passthrough）的 max_tokens clamp 钩子——base_url 归一化（TrimRight "/"）后为 ollama.com 且 body 中映射后模型为 DeepSeek 系时，压到 cap；否则原样。底层 clamp 在 `openai_gateway_ollama_cloud_max_tokens.go::clampOllamaCloudMaxTokens`。
- 本地对应：REAL_GAP。实际检索词：`clampOllamaCloudAnthropicMessagesMaxTokens`、`clampOllamaCloudMaxTokens`、`Clamp|clamp`（`internal/application/service/*.go` 0 命中）、`max_tokens`（`*ollama*` 文件 0 命中）、`OllamaCloud`、`isOllamaCloudBaseURL`。证据：L 无 `openai_gateway_ollama_cloud_max_tokens.go`（Glob `**/*ollama*` 无此文件），`application/service` 无任何 clamp 逻辑；现有可用件：`ollama_cloud_usage.go:973 isOllamaCloudBaseURL`、`ollama_cloud_usage.go:965 IsOllamaCloudUsageAccount`、`billing_service.go:270 isDeepSeekModel`。
- 缺失率来源：N=1，M=0
- 依赖阻塞：底层 `clampOllamaCloudMaxTokens` 所在文件不在本批，需一并引入（否则钩子无实现）；`isDeepSeekModel`/`isOllamaCloudBaseURL` 已具备。
- 建议动作：引入 clamp 实现（含 cap 常量/配置来源）与 hook，挂到 Anthropic Messages 出站及桥接路径，base_url 取其实际出站值而非 OpenAI adaptive 地址。
- 置信度：high

---

### backend/internal/service/ollama_cloud_usage_reset.go

- verdict: REAL_GAP
- W 能力点：`ollamaCloudUsageExhaustionResetAt(snapshot, now, minFetchedAt)`：纯函数，从 usage snapshot 推导"额度耗尽窗口自然恢复"的时刻——仅 `Status==OK`、`FetchedAt` 不早于 `minFetchedAt`、`UsedPercent >= 100` 的窗口参与；任一耗尽窗口缺未来 `ResetAt` 则整体返回 ok=false；多窗口耗尽取最晚 reset。无 I/O、无路由。
- 本地对应：REAL_GAP。实际检索词：`ollamaCloudUsageExhaustionResetAt`、`ExhaustionReset`、`ResetAt\.After|UsedPercent >= 100`、`[Ee]xhaust`、`func ollamaCloudUsage|func .*OllamaCloudUsage`。证据：L 的 `application/service` 中 ollama 相关函数清单（`ollama_cloud_usage.go`、`ollama_cloud_usage_scheduling.go`、`ollama_cloud_usage_parser.go`）只有 settings/refresh/`ollamaCloudUsageIsAutoRefreshDue`/`ollamaCloudUsageAutoRefreshDueAt`/`maxOllamaCloudUsageGroupLastUsed`/`scheduleOllamaCloudUsageActivity`，无恢复时刻推导；`UsedPercent`/`ResetAt` 仅在 parser 赋值与测试断言中出现，无判定逻辑。
- 缺失率来源：N=1，M=0
- 依赖阻塞：W 的调用方 `ollama_cloud_usage_rate_limit_probe.go:376`（及其 `_test`）在 L 完全缺失；`ratelimit_service.go` 无任何 ollama 引用（Grep `[Oo]llama` 0 命中）→ 单独移植该纯函数无调用点、无行为收益。
- 建议动作：归入"ollama cloud 429 限额探测/恢复时间"整体能力评估，随 `rate_limit_probe` 一并移植；本文件不单独引入。
- 置信度：high

---

## 本批汇总

| # | W 文件 | verdict | N/M | 关键本地证据 | 依赖阻塞 |
| --- | --- | --- | --- | --- | --- |
| 1 | repository/http_upstream_keepalive_linux.go | REAL_GAP | 2/0 | `http_upstream.go:1665 newUpstreamDialer` 仅 Timeout+KeepAlive 30s，无 KeepAliveConfig/Control；无 keepalive 文件族 | W 常量文件与 `_other.go` 不在本批 |
| 2 | service/anthropic_models_list.go | REAL_GAP | 1/0 | 仅 `gateway_request.go:136` 剥 `[1m]` 后缀；`gateway_handler_models.go:120` 无 expansion；无 `GetUpstreamModelMetadata` | 需 context window 元数据源（可用 modelcatalog） |
| 3 | service/chat_completions_metadata.go | REAL_GAP | 1/0 | 两调用点存在但只做 validate/mimicry；`metadata.user_id` 仅 anthropic 入站/mimicry 使用 | 无 |
| 4 | service/claude55_thinking.go | PARTIAL | 1/0 | `gateway_claude55_policy.go:16` 只校验；`thinking_display.go:111` 覆盖 enabled→adaptive 且需非 off 模式，无 between_tools | 无 |
| 5 | service/gemini_compat_response_format.go | REAL_GAP | 1/0 | `gemini_chat_completions_compat_service.go:97-105` 无 response_format 步骤；generationConfig 只在 antigravity 路径 | 无（`isGeminiImageOutputModel` 已有） |
| 6 | service/gemini_upstream_transport_error.go | PARTIAL | 2/1 | 三条路径已内联 Ops 记录/脱敏，但无分类摘号、无 UpstreamFailoverError、无 Google failover 体 | `classifyUpstreamTransportError`/`isClientCanceledTransportError`/`tempUnscheduleAccountForTransportError` 缺失 |
| 7 | service/ollama_cloud_messages_max_tokens.go | REAL_GAP | 1/0 | `application/service` 无任何 clamp；无 `openai_gateway_ollama_cloud_max_tokens.go` | 底层 `clampOllamaCloudMaxTokens` 不在本批 |
| 8 | service/ollama_cloud_usage_reset.go | REAL_GAP | 1/0 | ollama usage 无恢复时刻推导；ratelimit_service 无 ollama 引用 | 消费方 `ollama_cloud_usage_rate_limit_probe.go` 整体缺失 |

计数：EQUIV 0 / REAL_GAP 6 / PARTIAL 2 / N/A 0（共 8）。

---

## build-tag 结论

**W 两个平台文件各做什么**

1. `backend/internal/repository/http_upstream_keepalive_linux.go`（`//go:build linux`）：定义 `const tcpUserTimeout = 0x12` 与 `func upstreamDialControl(network, _, raw syscall.RawConn) error`，在 `raw.Control` 回调里对 fd 设 `IPPROTO_TCP/TCP_USER_TIMEOUT = upstreamTCPUserTimeout.Milliseconds()`（30s）。失败只 `slog.Warn("upstream_tcp_user_timeout_not_set")` 并放行，不阻断 dial。
2. `backend/internal/repository/http_upstream_keepalive_other.go`（`//go:build !linux`）：仅 `var upstreamDialControl func(network, address string, c syscall.RawConn) error`（nil），注释说明 TCP_USER_TIMEOUT 是 Linux 专属，非 Linux 上仅靠 keep-alive 参数约束空闲连接。
3. 同族的 `http_upstream_keepalive.go`（**无 build tag，两平台共用**）：定义 `upstreamKeepAliveIdle=15s`、`upstreamKeepAliveInterval=5s`、`upstreamKeepAliveCount=3`、`upstreamTCPUserTimeout=idle+interval*count`，并解释取值与 Cloudflare / gRPC A18 的依据。
4. 接线点（W `http_upstream.go:1360-1398`）：`newUpstreamDialer()` 组装 `net.Dialer{KeepAliveConfig{Idle,Interval,Count}, Control: upstreamDialControl}`，再挂到 `Transport.DialContext`。

**本地如何覆盖**

完全没有覆盖：L 的 `backend/internal/infrastructure/repository/`（以及旧路径 `backend/internal/repository/`）Glob `http_upstream_keepalive*` 均无文件；`newUpstreamDialer()`（`http_upstream.go:1665`）只设 `Timeout` 与 `KeepAlive: defaultUpstreamDialKeepAlive = 30s`，未使用 `KeepAliveConfig`，无 `Control`；全仓库无 `TCP_USER_TIMEOUT`/`tcpUserTimeout`。L 也没有"用无 build-tag 单文件覆盖两平台"的替代实现，因此按任务规则判 **REAL_GAP**（而非 N/A）。

另注：L 另有一条与 TCP keep-alive 无关的 HTTP/2 健康探测配置 `enableOpenAIHTTP2KeepAlive`（`http_upstream.go:1723/1744`）+ 测试 `http_upstream_http2_keepalive_test.go`，层次不同，不能视为本能力的等价实现。

**是否需引入**

需要。建议按 W 三文件结构引入（常量文件无 tag + linux 实现 + `!linux` nil 变量），并在 `newUpstreamDialer()` 设置 `KeepAliveConfig` 与 `Control`；同时检查 `buildUpstreamTransport` 的另一条 TLS 指纹/代理 dialer 分支（`http_upstream.go:1786-1819` 一带）是否需要同样挂 `Control`，否则代理路径仍按默认 165s 收敛。影响面：仅"对端静默失联"连接的收敛时延（165s → 30s），不改协议与计费。
