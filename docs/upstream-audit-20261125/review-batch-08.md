# 附录 D 逐行复核 · batch-08

比对 W `328db26f4` 与 L `6b01de95f`，下表同时标明本次任务分支的修补。文件根按 README 分层映射。

| W 文件 | 结论 | 源码差异及生产调用 |
| --- | --- | --- |
| `backend/internal/service/gateway_upstream_transport_error.go` | 一致 | 仅 logger 迁至 shared。九个传输错误处理调用与 Gemini 冷却调用均存在。 |
| `backend/internal/service/openai_gateway_deepseek_anthropic_thinking.go` | 本地扩展与补齐 | Anthropic 原生 thinking 修复由 Messages 入口在转发前调用。L 将官方主机判定放在此文件。相邻 Chat 路径按 W 限定为官方 DeepSeek 或 OpenCode 的 DeepSeek 模型，避免仅凭任意上游的模型名改写历史。 |
| `backend/internal/service/openai_responses_input_compat.go` | 补齐调用 | W 的截断函数在两侧均保留原文。HTTP 正常链与 WS 均清理 orphan 输出。WS 兼容函数在 L 合入本文件，现补接 legacy ingress，然后以规范化输入做 orphan 检查。 |
| `backend/internal/service/openai_ws_search_activation.go` | 一致 | 首个 response.create 后在连接锁内记录 tools 或 additional_tools 的搜索声明。forwarder 两处消费与 W 对应。 |
| `backend/internal/service/setting_openai_apikey_health.go` | 一致 | 归一化配置与服务配置入口一致，breaker 从该方法读取设置。 |
| `backend/internal/handler/admin/claude_reset_handler.go` | 本地扩展 | setter 搬至 account_handler.go，Wire 仍注入。账户重置查询、兑换均在 admin 路由，L 的受限管理面复用相同服务。 |
| `backend/internal/handler/admin/custom_admin_key_codex_import.go` | 本地扩展 | 服务事务成功提交后再失效旧 token 缓存。受限导入仍经原有 scopedAdminImportCodexSession 调用及授权。 |
| `backend/internal/handler/admin/custom_admin_key_group_models.go` | 本地扩展 | 管理路由通过原处理器筛选可见分组。L 同时保留旧 models-list-candidates 和新 model-allowlist-candidates 路径，委托同一读取逻辑。 |

## 调用方定位

以下行号固定到比对提交。每个有外部生产引用的符号最多列两处。`#` 后数字是文件外匹配行数，包括同名方法。调用方的判断见上表。

```text
gateway_upstream_transport_error.go
  handleUpstreamTransportError | service/gateway_anthropic_passthrough.go:117 service/gateway_bedrock.go:212 #9 | application/service/gateway_anthropic_passthrough.go:117 application/service/gateway_bedrock.go:212 #9
  tempUnscheduleAccountForTransportError | service/gemini_upstream_transport_error.go:49 #1 | application/service/gemini_upstream_transport_error.go:49 #1
  tempUnscheduleTransportError |  #0 |  #0
openai_gateway_deepseek_anthropic_thinking.go
  anthropicBodyThinkingEnabled |  #0 |  #0
  ensureDeepSeekAnthropicThinkingBlocks | service/openai_gateway_messages_anthropic_native.go:84 #1 | application/service/openai_gateway_messages_anthropic_native.go:88 #1
  shouldRepairDeepSeekAnthropicThinking | service/openai_gateway_messages_anthropic_native.go:83 #1 | application/service/openai_gateway_messages_anthropic_native.go:87 #1
  targetsDeepSeekAPIHost | service/openai_gateway_request_body.go:195 service/openai_gateway_responses_chat_fallback.go:484 #2 |  #0
openai_responses_input_compat.go
  normalizeOpenAIResponsesWebSocketCompatibilityBody |  #0 |  #0
  normalizeOpenAIResponsesWebSocketCompatibilityBodyWithConfig | service/openai_ws_forwarder_ingress.go:278 service/openai_ws_v2_passthrough_adapter.go:750 #3 | application/service/openai_ws_forwarder_ingress.go:440 application/service/openai_ws_v2_passthrough_adapter.go:751 #3
  openAIResponsesInputMayNeedTruncation | service/openai_gateway_forward.go:728 service/openai_gateway_request_body.go:1741 #2 | application/service/openai_gateway_forward.go:650 #1
  sanitizeOpenAIResponsesOrphanToolOutputs | service/openai_gateway_forward.go:720 service/openai_gateway_request_body.go:1748 #2 | application/service/openai_gateway_forward.go:641 #1
  truncateOpenAIResponsesInputText | service/openai_gateway_forward.go:733 service/openai_gateway_request_body.go:1756 #2 | application/service/openai_gateway_forward.go:655 #1
openai_ws_search_activation.go
  initializedWithoutWebSearch | service/openai_ws_forwarder_ingress.go:1271 service/openai_ws_forwarder_ingress.go:1710 #2 | application/service/openai_ws_forwarder_ingress.go:1645 application/service/openai_ws_forwarder_ingress.go:2087 #2
  openAIWSWebSearchDeclared | service/openai_ws_forwarder_ingress.go:1710 #1 | application/service/openai_ws_forwarder_ingress.go:2087 #1
  recordInitialWebSearch | service/openai_ws_pool.go:607 #1 | application/service/openai_ws_pool.go:551 #1
setting_openai_apikey_health.go
  GetOpenAIAPIKeyHealthBreakerSettings | service/openai_apikey_health_breaker.go:61 #1 | application/service/openai_apikey_health_breaker.go:63 #1
  normalizeOpenAIAPIKeyHealthBreakerSettings |  #0 |  #0
claude_reset_handler.go
  ClaudeResetCredits | server/routes/admin.go:375 service/claude_reset_credits.go:34 #4 | application/service/claude_reset_credits.go:38 application/service/claude_reset_credits.go:195 #5
  RedeemClaudeResetCredit | server/routes/admin.go:377 #1 | transport/http/handler/admin/custom_admin_key_statistics.go:138 transport/http/server/routes/admin.go:550 #2
  SetClaudeResetCreditService | handler/wire.go:58 #1 | transport/http/handler/wire.go:75 #1
custom_admin_key_codex_import.go
  importScopedCodexSessions |  #0 |  #0
  scopedAdminImportCodexSession | handler/admin/custom_admin_key_accounts.go:101 #1 | transport/http/handler/admin/custom_admin_key_accounts.go:103 #1
  validateScopedCodexRequest |  #0 |  #0
custom_admin_key_group_models.go
  GetGroupModelAllowlistCandidates | server/routes/admin.go:341 #1 | transport/http/server/routes/admin.go:497 #1
  ScopedAdminKeyGroupModels | server/routes/admin.go:333 #1 | transport/http/server/routes/admin.go:489 #1
  scopedAdminGroupModelsDTO |  #0 |  #0
  scopedAdminGroupReadDTO |  #0 |  #0
  scopedAdminListGroupModels |  #0 |  #0
```
