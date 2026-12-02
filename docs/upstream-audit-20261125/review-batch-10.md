# 附录 D 逐行复核 · batch-10

比对 W `328db26f4` 与 L `6b01de95f`，下表同时标明本次任务分支的修补。文件根按 README 分层映射。

| W 文件 | 结论 | 源码差异及生产调用 |
| --- | --- | --- |
| `backend/internal/service/grok_upstream_headers.go` | 本地分叉 | 公共 xai 包用 CLIUserAgentForVersion 读取既有版本字符串。部分 W 调用点属于已登记的独立 Grok 观测模型路径，L 使用本地目录。此批未改上游身份策略。 |
| `backend/internal/service/account_test_service_cn_adaptive.go` | 本地适配 | 候选模型、协议和测试请求走本地分层。L 新增共享 Chat 探测的封装，Claude 默认头是变量，OpenAI 测试 payload 带 prompt。按模型路由的 /v1 去重逻辑也在实际原生转发 URL 构造中。 |
| `backend/internal/handler/admin/account_opencode_go_usage.go` | 一致 | 仅 service 与 response import 路径不同。查询、刷新、开关和设置的 5 个入口均已注册。 |
| `backend/internal/handler/admin/grok_media_eligibility_handler.go` | 一致 | 查询和设置均有管理路由，OAuth 账号筛选和 DTO 与 W 一致。 |
| `backend/internal/service/openai_responses_ingress_compat.go` | 补齐调用 | 兼容转换函数仅有 import 差异。L 原来只有普通 HTTP 入口调用，本批按 W 补入 Responses 转 Anthropic 及 OAuth 类账号的 WS 路径。native input 优先，API Key WS 保留原处理。 |
| `backend/internal/service/ratelimit_service_ollama_429.go` | 一致 | 限流识别与 probe 调度正文一致，Wire 注入 scheduler，429 分支调用。 |
| `backend/internal/repository/account_repo_opencode_go_usage.go` | 一致 | 仓储接口、分组锁、快照更新及自动刷新设置实现与 W 一致，服务依赖与后台筛选调用已检查。 |
| `backend/internal/service/grok_team_rate_limit.go` | 本地适配 | L 把团队模型限流与模型配额条件合并为同一个调度谓词。在共享账号资格及调度器调用，两个上游错误处理入口记录限流。 |
| `backend/internal/service/openai_gateway_ollama_cloud_cc_reasoning.go` | 拆文件等价 | 账户条件及 usage extra 判断移至 ollama_cloud_raw_chat_completions_account.go。原始 Chat 请求、非流式回包、SSE 行均进入对应转换。 |
| `backend/internal/service/openai_ws_execution_scope.go` | 本地扩展 | 增加本地 header 名常量；HTTP 与 WebSocket 均构建执行作用域，preemption 入口解析 lane。 |

## 调用方定位

以下行号固定到比对提交。每个有外部生产引用的符号最多列两处。`#` 后数字是文件外匹配行数，包括同名方法。调用方的判断见上表。

```text
grok_upstream_headers.go
  applyDefaultGrokUpstreamHeaders |  #0 |  #0
  applyGrokRuntimeHeaders |  #0 |  #0
  applyGrokTLSProfileHeaders |  #0 |  #0
  defaultGrokUpstreamUserAgent | service/gateway_service.go:1434 service/grok_observed_models.go:143 #3 | application/service/openai_gateway_chat_completions_raw.go:219 #1
  resolveGrokUpstreamUserAgent |  #0 |  #0
account_test_service_cn_adaptive.go
  cnAnthropicBaseURLMisconfigHint |  #0 |  #0
  doCNProviderAdaptiveRequest |  #0 |  #0
  nativeAnthropicMessagesURL | service/openai_gateway_messages_anthropic_native.go:144 #1 |  #0
  processCNProviderAdaptiveAnthropicStream |  #0 |  #0
  testCNProviderAdaptiveAnthropicConnection |  #0 |  #0
  testCNProviderAdaptiveConnection | service/account_test_service.go:395 #1 | application/service/account_test_service.go:383 #1
  testCNProviderAdaptiveResponsesConnection | service/account_test_service.go:479 #1 | application/service/account_test_service.go:458 #1
  testCNProviderAnthropicConnection | service/account_test_service.go:401 service/account_test_service.go:460 #2 | application/service/account_test_service.go:389 application/service/account_test_service.go:446 #2
  testCNProviderChatCompletionsConnection | service/account_test_service.go:399 service/account_test_service.go:464 #2 | application/service/account_test_service.go:387 application/service/account_test_service.go:460 #2
account_opencode_go_usage.go
  GetOpenCodeGoUsage | server/routes/admin.go:394 #1 | transport/http/handler/admin/custom_admin_key_statistics.go:130 transport/http/server/routes/admin.go:571 #2
  GetOpenCodeGoUsageSettings | server/routes/admin.go:372 service/opencode_go_usage.go:448 #2 | application/service/opencode_go_usage.go:450 transport/http/server/routes/admin.go:545 #2
  RefreshOpenCodeGoUsage | server/routes/admin.go:396 #1 | transport/http/handler/admin/custom_admin_key_statistics.go:132 transport/http/server/routes/admin.go:573 #2
  SetOpenCodeGoUsageAutoRefresh | server/routes/admin.go:395 service/opencode_go_usage.go:132 #3 | application/service/opencode_go_usage.go:134 application/service/opencode_go_usage.go:576 #4
  UpdateOpenCodeGoUsageSettings | server/routes/admin.go:373 #1 | transport/http/server/routes/admin.go:546 #1
  openCodeGoUsageAccountID |  #0 |  #0
  requireOpenCodeGoUsage |  #0 |  #0
grok_media_eligibility_handler.go
  GetGrokMediaEligibility | server/routes/admin.go:385 #1 | transport/http/server/routes/admin.go:558 #1
  UpdateGrokMediaEligibility | server/routes/admin.go:386 #1 | transport/http/server/routes/admin.go:559 #1
  buildGrokMediaEligibilityResponse |  #0 |  #0
  ensureGrokOAuthAccount |  #0 |  #0
  getGrokOAuthAccount |  #0 |  #0
  grokMediaEligibilityModeFromExtra |  #0 |  #0
openai_responses_ingress_compat.go
  applyLegacyResponsesTopLevelFields |  #0 |  #0
  convertLegacyResponsesMessages |  #0 |  #0
  hasChatStyleToolChoice |  #0 |  #0
  hasChatStyleTools |  #0 |  #0
  normalizeLegacyResponsesToolChoice |  #0 |  #0
  normalizeOpenAIResponsesLegacyIngress |  #0 |  #0
  normalizeOpenAIResponsesLegacyIngressWithConfig | service/gateway_forward_as_responses.go:40 service/openai_gateway_forward.go:70 #3 | application/service/openai_gateway_forward.go:72 #1
ratelimit_service_ollama_429.go
  SetOllamaCloudUsageProbeScheduler | service/wire.go:525 #1 | application/service/wire.go:638 #1
  applyOllamaCloudUsageImmediateCooldown |  #0 |  #0
  applyOllamaCloudUsageProbeReset |  #0 |  #0
  handleOllamaCloudUsage429 | service/ratelimit_service.go:1274 #1 | application/service/ratelimit_service.go:1372 #1
  scheduleOllamaCloudUsageProbe |  #0 |  #0
account_repo_opencode_go_usage.go
  DisableOpenCodeGoUsageAutoRefresh | service/opencode_go_usage.go:134 service/opencode_go_usage.go:642 #2 | application/service/opencode_go_usage.go:136 application/service/opencode_go_usage.go:644 #2
  ListDueOpenCodeGoUsageAccounts | service/opencode_go_usage.go:135 service/opencode_go_usage.go:616 #2 | application/service/opencode_go_usage.go:137 application/service/opencode_go_usage.go:618 #2
  ListOpenCodeGoUsageGroupAccounts | service/opencode_go_usage.go:131 service/opencode_go_usage.go:492 #3 | application/service/opencode_go_usage.go:133 application/service/opencode_go_usage.go:494 #3
  SetOpenCodeGoUsageAutoRefresh | server/routes/admin.go:395 service/opencode_go_usage.go:132 #3 | application/service/opencode_go_usage.go:134 application/service/opencode_go_usage.go:576 #4
  UpdateOpenCodeGoUsageSnapshot | service/opencode_go_usage.go:133 service/opencode_go_usage.go:854 #2 | application/service/opencode_go_usage.go:135 application/service/opencode_go_usage.go:856 #2
  lockOpenCodeGoUsageGroup |  #0 |  #0
  openCodeGoUsageManagedPayload |  #0 |  #0
  updateOpenCodeGoUsageGroup |  #0 |  #0
grok_team_rate_limit.go
  accountGrokTeamID |  #0 | application/service/scheduler_v2_grok.go:27 #1
  filterGrokTeamModelRateLimitedAccounts | service/openai_account_scheduler.go:1423 #1 |  #0
  grokModelSchedulingBlockReason |  #0 | application/service/openai_account_eligibility.go:54 application/service/openai_account_scheduler.go:729 #3
  grokTeamFingerprint |  #0 | application/service/scheduler_v2_grok.go:27 #1
  grokTeamModelRateLimitKey |  #0 | application/service/scheduler_v2_grok.go:101 #1
  isGrokTeamModelRateLimited | service/openai_account_scheduler.go:559 service/openai_account_scheduler.go:1322 #2 |  #0
  markGrokTeamModelRateLimit | service/openai_gateway_grok.go:188 service/openai_gateway_grok.go:1893 #2 | application/service/openai_gateway_grok.go:1547 application/service/openai_gateway_grok.go:1611 #2
  resolveGrokTeamRateLimitUntil | service/openai_gateway_grok.go:188 service/openai_gateway_grok.go:1893 #2 | application/service/openai_gateway_grok.go:1547 application/service/openai_gateway_grok.go:1611 #2
openai_gateway_ollama_cloud_cc_reasoning.go
  accountHasOllamaCloudUsageExtra |  #0 | application/service/ollama_cloud_raw_chat_completions_account.go:23 #1
  applyOllamaCloudRawChatCompletionsRequest | service/openai_gateway_chat_completions_raw.go:186 #1 | application/service/openai_gateway_chat_completions_raw.go:196 #1
  applyOllamaCloudRawChatCompletionsResponse | service/openai_gateway_chat_completions_raw.go:552 #1 | application/service/openai_gateway_chat_completions_raw.go:569 #1
  applyOllamaCloudRawChatCompletionsSSELine | service/openai_gateway_chat_completions_raw.go:385 #1 | application/service/openai_gateway_chat_completions_raw.go:407 #1
  isOllamaCloudRawChatCompletionsAccount | service/openai_gateway_ollama_cloud_max_tokens.go:35 #1 | application/service/openai_gateway_ollama_cloud_max_tokens.go:35 #1
  jsonNonEmptyString |  #0 |  #0
  normalizeOllamaCloudChatCompletionsRequest |  #0 |  #0
  normalizeOllamaCloudChatCompletionsResponseJSON |  #0 |  #0
  normalizeOllamaCloudChatCompletionsSSELine |  #0 |  #0
openai_ws_execution_scope.go
  codexTurnMetadataThreadID |  #0 |  #0
  openAIWSExecutionScopeSeed |  #0 |  #0
  openAIWSExecutionSubagent |  #0 |  #0
  openAIWSExecutionTurnMetadata |  #0 |  #0
  parseCodexTurnMetadata |  #0 |  #0
  resolveOpenAIWSClientThreadID |  #0 |  #0
  resolveOpenAIWSExecutionLane | service/openai_ws_session_preemption.go:134 #1 | application/service/openai_ws_session_preemption.go:134 #1
  resolveOpenAIWSExecutionScope | service/openai_gateway_forward.go:50 service/openai_ws_forwarder_ingress.go:545 #3 | application/service/openai_gateway_forward.go:58 application/service/openai_ws_forwarder_ingress.go:700 #3
```
