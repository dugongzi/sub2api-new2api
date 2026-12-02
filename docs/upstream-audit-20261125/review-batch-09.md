# 附录 D 逐行复核 · batch-09

比对 W `328db26f4` 与 L `6b01de95f`，下表同时标明本次任务分支的修补。文件根按 README 分层映射。

| W 文件 | 结论 | 源码差异及生产调用 |
| --- | --- | --- |
| `backend/internal/handler/admin/custom_admin_key_proxies.go` | 一致 | 仅路径分层变化，列表、详情和选项入口仍用 scopedAdminProxyRead。 |
| `backend/internal/handler/admin/scoped_admin_content_response.go` | 一致 | 公告和推广码使用响应投影，分别从 announcement_handler 和 promo_handler 调用。 |
| `backend/internal/service/content_moderation_typesafe.go` | 一致 | 仅 typesafe import 迁移。引擎请求和审核元数据分别进入 content_moderation_client 与 content_moderation_check。 |
| `backend/internal/service/openai_apikey_health_breaker.go` | 一致 | 仅独立布尔条件顺序调整。凭据失败、请求范围和可原号重试条件均跳过熔断。调度器成功一次、失败两处均保留调用。 |
| `backend/internal/service/openai_json_object_field_edit.go` | 补齐调用 | 文件正文与 W 一致。Ollama 已用批量 JSON 字段写入器，本批补接 DeepSeek Chat 查询历史的 reasoning_content 写入与逐条回退。 |
| `backend/internal/service/openai_codex_models_pinned.go` | 本地扩展 | 合并清单函数导出供 composite_codex_models 复用。钉选账号列表和 manifest 的 handler 调用仍在。 |
| `backend/internal/service/openai_gateway_ollama_cloud_max_tokens.go` | 一致 | 仅 logger 路径变更，raw chat、Responses 转 Chat、native Responses 与 Ollama Messages 的最大 token 边界都有调用。 |
| `backend/internal/service/openai_images_balance.go` | 一致 | 错误分类及冷却正文一致，Images 转发按状态分类后进入冷却和切换错误分支。 |

## 调用方定位

以下行号固定到比对提交。每个有外部生产引用的符号最多列两处。`#` 后数字是文件外匹配行数，包括同名方法。调用方的判断见上表。

```text
custom_admin_key_proxies.go
  scopedAdminProxyRead | handler/admin/proxy_handler.go:60 handler/admin/proxy_handler.go:92 #3 | transport/http/handler/admin/proxy_handler.go:128 transport/http/handler/admin/proxy_handler.go:160 #3
  scopedProxyDTO |  #0 |  #0
  scopedProxyOptions |  #0 |  #0
scoped_admin_content_response.go
  adminAnnouncementReadResponse | handler/admin/announcement_handler.go:255 #1 | transport/http/handler/admin/announcement_handler.go:255 #1
  adminPromoUsagesResponse | handler/admin/promo_handler.go:210 #1 | transport/http/handler/admin/promo_handler.go:210 #1
content_moderation_typesafe.go
  callTypeSafeModeration | service/content_moderation.go:1786 #1 | application/service/content_moderation_client.go:71 #1
  moderationAttemptMeta | service/content_moderation.go:1106 #1 | application/service/content_moderation_check.go:291 #1
  typeSafeModerationQuestions |  #0 |  #0
  typeSafeText |  #0 |  #0
openai_apikey_health_breaker.go
  ObserveOpenAIAPIKeyHealthFailure | service/openai_account_scheduler.go:2568 service/openai_account_scheduler.go:2589 #2 | application/service/openai_account_scheduler.go:3099 application/service/openai_account_scheduler.go:3124 #2
  ObserveOpenAIAPIKeyHealthSuccess | service/openai_account_scheduler.go:2566 #1 | application/service/openai_account_scheduler.go:3097 #1
  classifyOpenAIAPIKeyHealthFailure |  #0 |  #0
  isOpenAIAPIKeyHealthBreakerAccount |  #0 |  #0
openai_json_object_field_edit.go
  appendSJSONString |  #0 |  #0
  jsonObjectHasMembers |  #0 |  #0
  setStringFieldInJSONObjects | service/openai_gateway_ollama_cloud_cc_reasoning.go:103 service/openai_gateway_responses_chat_fallback.go:523 #2 | application/service/openai_gateway_ollama_cloud_cc_reasoning.go:71 #1
openai_codex_models_pinned.go
  FetchPinnedCodexModelsManifest | handler/openai_codex_models_handler.go:42 #1 | transport/http/handler/openai_codex_models_handler.go:61 #1
  MergeCodexModelsManifestBodies |  #0 | transport/http/handler/composite_codex_models.go:49 #1
  fetchPinnedOpenAIModels | service/openai_models_list.go:307 #1 | application/service/openai_models_list.go:718 #1
  isPinnedCodexModelsAccountUsable |  #0 |  #0
  mergeCodexModelsManifestBodies |  #0 |  #0
openai_gateway_ollama_cloud_max_tokens.go
  clampOllamaCloudMaxTokens | service/ollama_cloud_messages_max_tokens.go:27 #1 | application/service/ollama_cloud_messages_max_tokens.go:27 #1
  clampOllamaCloudUpstreamMaxTokens | service/openai_gateway_chat_completions_raw.go:187 service/openai_gateway_responses_chat_fallback.go:109 #2 | application/service/openai_gateway_chat_completions_raw.go:197 application/service/openai_gateway_responses_chat_fallback.go:118 #2
  ollamaCloudMaxTokensCap |  #0 |  #0
  ollamaCloudResponsesMaxOutputTokensClamp | service/openai_gateway_forward.go:663 #1 | application/service/openai_gateway_forward.go:608 #1
  ollamaCloudResponsesUpstreamBaseURL |  #0 |  #0
openai_images_balance.go
  coolOpenAIImagesInsufficientBalance | service/openai_images.go:796 #1 | application/service/openai_images.go:916 #1
  hasOpenAIImagesInsufficientBalance |  #0 |  #0
  isOpenAIImagesErrorContainer |  #0 |  #0
  isOpenAIImagesInsufficientBalance | service/openai_images.go:783 #1 | application/service/openai_images.go:903 #1
  newOpenAIImagesInsufficientBalanceFailoverError | service/openai_images.go:797 #1 | application/service/openai_images.go:917 #1
```
