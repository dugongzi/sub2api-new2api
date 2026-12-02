# 任务 8 · OAuth / Setup Token 模型筛选与 P3 断开边界

核对上游 W `328db26f4` 和本地 L `f31306939`。本次修改了账号候选模型筛选，以及通用 Chat Completions、Responses 两个入口对选号错误的处理。

## 模型候选与授权范围

W `backend/internal/handler/openai_gateway_handler.go:588–590,697` 使用渠道映射后的 `forwardModel` 选号。`service/account.go:978–990` 对 OpenAI OAuth 和 Setup Token 先排除异族模型，再按显式启用的透传来源键清单筛选。`service/openai_model_mapping.go:69–83` 按路径最后一段、小写厂商前缀和精确的 `k3`、`k3-256k` 判断。此谓词允许未知别名，模型退役检查另在 `service/openai_model_retirement.go:86–90`。

L 的 `backend/internal/transport/http/handler/openai_gateway_responses.go:212,233,369` 分别生成实际转发体、在上下文保存渠道模型、按 `apiKey.GroupID` 和客户端名选号。`backend/internal/application/service/openai_account_eligibility.go:57` 将请求名和上下文路由名传入候选判定。`account.go:1096` 的旧透传分支只检查请求名。P6 已处理直接请求异族模型的情形，本次修复两种名称不同的情形。

| 条件 | L 基线 | 当前工作树 |
| --- | --- | --- |
| OAuth 或 Setup Token，`public` 路由到 `provider/DeepSeek-v4` 或 `provider/K3-256K` | 原名可服务时账号入选 | 排除账号，包括清单显式列出异族目标的情况 |
| 原名为 `claude-opus-5`，路由到 `gpt-5.4` | 排除账号 | 保留 L 的原名检查，继续排除账号 |
| 开启透传模型过滤，`public` 指向 `private-target`，仅 `public` 是来源键 | 可入选 | 两名均须命中来源键或其通配规则。仅出现在映射值中的目标不能授权 |
| 两名均在清单且属于可服务家族，或没有渠道改名且原名符合规则 | 可入选 | 可入选 |
| OpenAI API Key 访问自定义上游 | 按该账号原有透传规则筛选 | 沿用 API Key 的来源键判断 |

对同一 OAuth 或 Setup Token 候选，新条件是在原条件上增加目标模型检查。请求原名被拒绝时，即使路由后的名字符合规则，候选仍被排除。用户、API Key、分组和候选账号均来自原调度链，补丁只返回当前账号的模型匹配结果。

**计费影响。** 被排除的账号不会为该次尝试产生上游用量。调度若选中同一授权范围内的其他账号，按实际转发结果进入 `openai_gateway_responses.go:650` 的 `RecordUsage`。可用账号集合的变化可能改变实际供应商成本。价格、倍率和结算代码沿用现有实现。

## P3 两项边界

| 范围 | W 与 L 的行为及处置 |
| --- | --- |
| 通用 Chat Completions、Responses 选号期间客户端断开 | W `backend/internal/handler/gateway_handler_chat_completions.go:202–210`、`gateway_handler_responses.go:202–210` 在选号前和选号出错后分别检查客户端。L 基线只有选号前检查，选号期间断开会进入优先级准入错误或无可用账号分类。本次在两个入口的选号错误分支首先调用 `failoverClientGone`。响应尚未提交时标记 499，已提交时保留原状态，两个入口均直接返回。 |
| 已有的 499 处理 | Messages 的两处选号错误检查在 W `handler/gateway_handler.go:353,685`，对应 L `handler/gateway_handler_messages.go:259,612`。Gemini 并发错误对应 W/L `gemini_v1beta_handler.go:987/1146`。Antigravity 的 Claude、兼容、Gemini 三处断开分别使用 499，Google 错误体用 `CANCELLED`。L 的 `ops_error_logger.go:2478` 与 W 的 2514 行均仅在配置忽略取消且无上游错误上下文时过滤纯客户端 499。 |
| 其他传输失败出口 | 对 embeddings 的传输错误，W `service/openai_embeddings.go:109` 与 L `application/service/openai_embeddings.go:107` 均写 502。Anthropic `gateway_count_tokens.go` 和 OpenAI `openai_gateway_count_tokens.go` 的传输错误也沿用各自响应。W 冻结树没有 L `application/service/openai_decisions.go:106` 的同名入口。以上出口保留原策略。 |

**计费影响。** 这次 499 返回发生在选号失败之后、启动下一次上游尝试之前。通用 Chat 和 Responses 已分别在 177、189 行登记释放在途余额预留。此次空尝试直接返回并释放预留。此前已经发出且取得用量的上游尝试仍走现有结算路径，499 本身不充当退款或免单依据。

## 验证记录

- `gofmt -l` 检查本次 5 个 Go 文件，输出为空。范围内 `git diff --check` 通过。
- OAuth 分支轻量 Go 隔离校验复用了工作树的透传谓词、厂商前缀、通配匹配和新增测试数据。9 种请求/目标关系 × OAuth、Setup Token、API Key，旧分支输出 `cases=27 mismatches=8`，补丁输出 `cases=27 mismatches=0`。该校验以测试替身提供账号映射和开关。
- 对两端实际 handler 的顺序检查，Chat 和 Responses 均得到 `328db26f4=True, f31306939=False, working=True`，检查点为选号错误分类之前的客户端断开判断。
- 新增 `TestGatewayHandlerClientDisconnectDuringSelection` 在快照读取中取消请求，两个入口都断言读取一次、未选中账号、499、空响应体。既有 `TestGatewayHandlerPreCancelledCompatibleRequestsDoNotSelectAccount` 断言预先取消时读取零次。`TestFailoverClientGone` 包含正常连接的反例。仓库包级用例待统一运行。

从 `backend/` 运行定向验收：

```sh
go test -tags unit -count=1 -run '^(TestOpenAIPassthroughChannelModelEligibility|TestIsModelSupported_OpenAIOAuthPassthrough.*)$' ./internal/application/service
go test -tags unit -count=1 -run '^(TestGatewayHandlerClientDisconnectDuringSelection|TestGatewayHandlerPreCancelledCompatibleRequestsDoNotSelectAccount|TestFailoverClientGone|TestGatewayEnsureForwardErrorResponse_.*|TestOpsErrorLoggerMiddleware_.*ClientClosed.*)$' ./internal/transport/http/handler
```
