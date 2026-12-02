# 附录 D 逐行复核 · batch-01

比对 `328db26f4` 和 `6b01de95f`。本批台账有四项 REAL_GAP 或 PARTIAL。路径均相对于 `backend/internal`。

| W 文件 | L 实现、调用与结论 |
| --- | --- |
| `handler/admin/platform_validation.go` | `transport/http/handler/admin/platform_validation.go` 注册同样的两个标签。`group_handler.go` 的 `TargetPlatform` 使用 `concrete_platform`。本地组合媒体路由另接受 `multimodal`，已有原因注释。`TestPlatformValidationTagsRegistered` 覆盖注册及未知平台。 |
| `service/gemini_reasoning_effort.go` | 实现在 `application/service/gemini_compat_thinking.go`。显式等级的大小写、键名变体、预算及缺省值处理与 W 一致。双方各有四个生产调用，来自 Antigravity Gemini、Gemini Chat 及两条 Messages 路径。测试 `TestExtractGeminiReasoningEffortFromBody_ExplicitLevelOnly`。 |
| `service/gateway_profit_control.go` | `application/service/profit_control.go` 的共享函数实现分组解析、用户倍率、冻结时刻峰值、最新账号快照和终检。`gateway_scheduling.go` 的两个选号入口装门。L 增加多组路由和媒体抑制。复核发现 W 第 14 行要求无 token 定价标记或目标组无效时保留原上下文，本地旧逻辑可能清除外组门。本批在 `withGatewayProfitControlGate` 补齐，`TestGatewayProfitControlKeepsInheritedGateOutsideTokenGroup` 覆盖无标记、组 ID 为零的两个边界。 |
| `handler/openai_page_context.go` | `shared/apicompat/codex_page_context.go` 处理相同的候选、重复键、函数调用 ID、拆分页头与快照形状，按 W 保持外部内容的 user 角色。W Responses HTTP handler 调用对应 L `openai_gateway_responses.go` → `NormalizeCodexCallOutputBootstrap` → `NormalizeCodexPageContext`。L 同时在 WebSocket 与共享转发入口复用，允许同一请求包含 bootstrap 及页面消息。`TestNormalizeCodexPageContextEscapedDiscriminators` 覆盖转义候选。 |

Docker Go 专项 `go test -tags unit -count=1 -p 1 -run 'ProfitControl|CodexPageContext|GeminiReasoningEffortFromBody|PlatformValidation' ./internal/application/service ./internal/shared/apicompat ./internal/transport/http/handler/admin`，三个包依次 `ok 0.501s`、`ok 0.062s`、`ok 0.297s`，退出码 0。
