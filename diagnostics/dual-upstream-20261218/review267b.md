# N #267 剩余 10 项复核

以 inventory/n-introductions.json 的 N-unreviewed 为范围。冻结版本 bf5be384a8，本地 5e3b8ac13d。表中本地提交为功能追溯依据，未验证的部分单独标注。

| 源提交 | 本地提交 | 核对结果 |
| --- | --- | --- |
| 51afa4a132 | e47cf46bcf c713e684b0 d21db27a65 | 聚合提交涉及 46 个文件。account_usage_antigravity_auth_test.go 对过期、刷新被拒与成功查询均验证保留证据。其余协议及仓库改动按各自专题核对，本次未覆盖全部文件。 |
| c8593160d2 | 9097f542fb | chat_completions_cache_control.go 为 Claude API Key 上游注入 ephemeral，保留显式 TTL，支持 null 或 false 禁用。两条 Chat 桥接和账号模型门禁测试均通过。 |
| 3a1dcc7cb8 | 94081323ef | openai_codex_transform.go、openai_responses_namespace.go 已有长历史心跳和原生 ExternalMessage namespace 处理。本次未复跑。 |
| beb72783b6 | d964261e0d | openai_ws_message_limit.go 已有按账号协商消息上限及对外声明逻辑。本次未复测上游小于本地预算的边界。 |
| 9e4a10b449 | f57d47baae | WS 续接归属与不完整回放拒绝已有对应实现。本次未复跑失去绑定后的回放测试。 |
| 614da4fd7b | d21db27a65 | gemini_messages_vertex_render_test.go、gemini_messages_vertex_finish_test.go 和 gemini_messages_history_test.go 覆盖流式、非流式、空流、终止原因和工具历史。专项通过。 |
| 63e673dc64 | 6bb4d4423d | openai_canonical_seed_json.go 处理流式会话种子，未重跑分配基准。 |
| eace62207b | d21db27a65 | Vertex 签名测试覆盖历史重放、文本签名、AI Studio 和 Antigravity。相关回归通过。源另有删除未用包装函数及字段的清理，未比对私有结构逐行一致性。 |
| 72afc33ca8 | 9097f542fb d964261e0d | 该中间提交改成显式开启缓存。冻结版本的 application/gateway/chat_completions_cache_control.go 恢复默认注入，本地与最终版本一致。WS 准入独立演进，本次未跑对应测试。 |
| 9981c29c3f | c9fde89e18 c713e684b0 | user_repo_last_used_unit_test.go 已有 pgx 适配和最近用量探测相关变更。该项为测试及历史说明，本次未跑数据库回归。 |

## 验证

在 5e3b8ac13d 独立快照的 backend 目录执行，使用 Go 1.27.5。

```sh
go test -p 1 -tags=unit ./internal/application/service -run 'TopLevelAutoCache|ChatCompletionsAnthropicAutoCache|GeminiCompatForward|ConvertClaudeMessagesToGeminiContents|AntigravityClaudeStream|AntigravityUsage_AuthenticationStatus' -count=1
```

输出为 `ok github.com/DR-lin-eng/sub2api-no2api/internal/application/service 0.417s`。未调用外部模型服务。
