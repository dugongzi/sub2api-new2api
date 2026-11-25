# 附录 D 82 文件甄别 · 批次清单与断点恢复协议

## 目的
对 `docs/UPSTREAM_FULL_PORT_PLAN_20261123.md` 附录 D 的 82 个 W 文件逐个甄别，判定：
本地是「已有另一种等价实现（非缺口）」还是「真实缺口（需补）」，以及缺多少。

## 仓库坐标
- W（唯一真源，只读）：`C:\Users\mkbk\AppData\Local\Temp\sub2api-w`，冻结 SHA `328db26f450edbdf9f8d4344a3ea903ac6396842`
- L（本地）：`f:\Programming_projects\IdeaProjects\sub2api-new2api`
- W 侧路径前缀为 `backend/internal/...`；L 侧同前缀存在，但内部包名已重构。

## W → L 路径映射
| W | L |
| --- | --- |
| `backend/internal/service/` | `backend/internal/application/service/` |
| `backend/internal/repository/` | `backend/internal/infrastructure/repository/` |
| `backend/internal/handler/` | `backend/internal/transport/http/handler/` |
| `backend/internal/pkg/` | `backend/internal/shared/` |
| `backend/internal/server/` | `backend/internal/transport/http/server/` |
| `backend/internal/config/` | `backend/internal/platform/config/` |
| `backend/ent/` | `backend/ent/` |

## 判定词表（必须只用这 4 个）
- `EQUIV`：本地已有**另一种实现**（不同文件名/不同拆分/不同抽象），行为上覆盖了 W 的能力。必须给出本地文件路径 + 具体符号/函数名作为证据。
- `REAL_GAP`：本地完全没有对应能力，需从 W 移植。
- `PARTIAL`：本地有部分，但缺具体能力点。必须逐条列出「缺失能力点」，并给出 W 侧对应函数名。
- `N/A`：不适用 —— 例如 build-tag 平台文件已被本地单文件实现替代、或属 F2 渠道监控冻结范围。

## 每个批次输出文件
`C:\Users\mkbk\AppData\Local\Temp\gap-audit\batch-NN.md`

## 输出格式（严格遵守，便于机器汇总）
每个文件一节：

```
### <W 相对路径>
- verdict: EQUIV | REAL_GAP | PARTIAL | N/A
- W 能力点：<列出该文件内全部导出符号 + 关键私有函数/方法，一行一个，带作用一句话>
- 本地对应：
  - 若 EQUIV: <本地文件路径>::<符号名> —— <如何覆盖，一句话>
  - 若 PARTIAL: 已覆盖 <哪些>；缺失 <哪些，逐条>
  - 若 REAL_GAP: 已用 Grep 检索关键词 <列举实际用过的关键词>，无命中
  - 若 N/A: <原因>
- 依赖阻塞：<该文件 import 的本地不存在的包/符号；无则写「无」>
- 建议动作：<无需动作 | 按需补 <能力点> | 整文件移植 | 归入 F 族/阶段 X>
- 置信度：high | medium | low
```

## 甄别纪律（不得违反）
1. **必须实际读取 W 文件内容**，不得只看文件名猜。
2. **必须实际 Grep 本地代码**搜同名/同义符号，不得凭印象断言 EQUIV 或 REAL_GAP。
3. 不得因为「文件名不同」就判 REAL_GAP；也不得因为「主题相近」就判 EQUIV 而不给证据。
4. PARTIAL 必须给出缺失率分子分母的来源（W 文件内导出符号共 N 个，缺失 M 个）。
5. 结论里不得出现「大概」「可能」；不确定就标 `low` 置信度并写明不确定点。

## 批次分配（10 批，共 82 个文件）

### batch-01（8 个）
1. backend/internal/handler/admin/platform_validation.go
2. backend/internal/service/gemini_reasoning_effort.go
3. backend/internal/service/openai_json_decode.go
4. backend/internal/handler/request_body_read_log.go
5. backend/internal/service/openai_request_raw_input.go
6. backend/internal/service/custom_channel_time_pricing.go
7. backend/internal/service/gateway_profit_control.go
8. backend/internal/handler/openai_page_context.go

### batch-02（8 个）
9. backend/internal/service/sse_transport_limits.go
10. backend/internal/repository/custom_group_usage_rollup_repo.go
11. backend/internal/repository/billing_inflight_cache.go
12. backend/internal/service/gemini_tool_call_boundary.go
13. backend/internal/handler/openai_models_handler.go
14. backend/internal/service/openai_responses_item_id.go
15. backend/internal/service/openai_gateway_buffered_hosted_items.go
16. backend/internal/service/model_protocol_catalog.go

### batch-03（8 个）
17. backend/internal/service/upstream_protocol_routing.go
18. backend/internal/repository/channel_monitor_v2_aggregation.go   ← F2 渠道监控冻结，预期 N/A，但仍需给证据
19. backend/internal/service/openai_compact_fallback.go
20. backend/internal/repository/usage_billing_batch_repo.go
21. backend/internal/handler/admin/custom_admin_key_users.go
22. backend/internal/repository/custom_account_proxy_selection.go
23. backend/internal/repository/custom_admin_key_group_capacity.go
24. backend/internal/repository/custom_proxy_search.go

### batch-04（8 个）
25. backend/internal/repository/http_upstream_keepalive_linux.go   ← 平台 build-tag 文件，须同时核 W 的 http_upstream_keepalive_other.go 与本地实现
26. backend/internal/service/anthropic_models_list.go
27. backend/internal/service/chat_completions_metadata.go
28. backend/internal/service/claude55_thinking.go
29. backend/internal/service/gemini_compat_response_format.go
30. backend/internal/service/gemini_upstream_transport_error.go
31. backend/internal/service/ollama_cloud_messages_max_tokens.go
32. backend/internal/service/ollama_cloud_usage_reset.go

### batch-05（8 个）
33. backend/internal/service/openai_lite_mapped_gpt55.go
34. backend/internal/service/user_platform_quota_defaults.go
35. backend/internal/service/grok_search_count.go
36. backend/internal/handler/gateway_web_search.go
37. backend/internal/service/openai_codex_account_identity.go
38. backend/internal/service/openai_encrypted_content_lineage.go
39. backend/internal/service/openai_codex_model_metadata.go
40. backend/internal/service/grok_observed_models.go

### batch-06（8 个）
41. backend/internal/service/openai_codex_tool_names.go
42. backend/internal/service/openai_gateway_grok_model_input.go
43. backend/internal/handler/admin/scoped_admin_usage_response.go
44. backend/internal/handler/openai_cyber_allowlist.go
45. backend/internal/handler/seedance.go
46. backend/internal/repository/account_repo_grok_models.go
47. backend/internal/repository/custom_admin_key_group_models.go
48. backend/internal/repository/custom_proxy_options.go

### batch-07（8 个）
49. backend/internal/service/backup_restore_state.go
50. backend/internal/service/custom_admin_key_group_models.go
51. backend/internal/service/custom_proxy_options.go
52. backend/internal/service/grok_stream_idle.go
53. backend/internal/service/group_codex_models_manifest.go
54. backend/internal/service/openai_responses_orphan_precheck.go
55. backend/internal/handler/admin/scoped_admin_subscription_response.go
56. backend/internal/service/antigravity_bare429_scope.go

### batch-08（8 个）
57. backend/internal/service/gateway_upstream_transport_error.go
58. backend/internal/service/openai_gateway_deepseek_anthropic_thinking.go
59. backend/internal/service/openai_responses_input_compat.go
60. backend/internal/service/openai_ws_search_activation.go
61. backend/internal/service/setting_openai_apikey_health.go
62. backend/internal/handler/admin/claude_reset_handler.go
63. backend/internal/handler/admin/custom_admin_key_codex_import.go
64. backend/internal/handler/admin/custom_admin_key_group_models.go

### batch-09（8 个）
65. backend/internal/handler/admin/custom_admin_key_proxies.go
66. backend/internal/handler/admin/scoped_admin_content_response.go
67. backend/internal/service/content_moderation_typesafe.go
68. backend/internal/service/openai_apikey_health_breaker.go
69. backend/internal/service/openai_json_object_field_edit.go
70. backend/internal/service/openai_codex_models_pinned.go
71. backend/internal/service/openai_gateway_ollama_cloud_max_tokens.go
72. backend/internal/service/openai_images_balance.go

### batch-10（10 个）
73. backend/internal/service/grok_upstream_headers.go
74. backend/internal/service/account_test_service_cn_adaptive.go
75. backend/internal/handler/admin/account_opencode_go_usage.go
76. backend/internal/handler/admin/grok_media_eligibility_handler.go
77. backend/internal/service/openai_responses_ingress_compat.go
78. backend/internal/service/ratelimit_service_ollama_429.go
79. backend/internal/repository/account_repo_opencode_go_usage.go
80. backend/internal/service/grok_team_rate_limit.go
81. backend/internal/service/openai_gateway_ollama_cloud_cc_reasoning.go
82. backend/internal/service/openai_ws_execution_scope.go

## 断点恢复协议
1. 恢复时先 `LS C:\Users\mkbk\AppData\Local\Temp\gap-audit`，列出已存在的 `batch-NN.md`。
2. 只重跑缺失的批次号，已存在的批次**不得重跑**。
3. 全部 10 个批次文件齐备后，才进入汇总阶段（合并去重 → 写正式文档）。
4. 单个批次文件中途失败时，该 agent 应先把已完成的小节写入文件，再报告失败，避免整批丢失。
