# W 断连、流式中断和计费复核

基线 `1ce197a149`，冻结 W `bbdd6de938`。S/ 指 backend/internal/application/service/，H/ 指 backend/internal/transport/http/handler/。以下均通过逐条父提交新增的测试名称比对，第二条还需包含本批修复。

## edd73aa39475c3b00605519f498063081dc30953

fab525bf50，S/openai_gateway_messages.go:2727。输出部分内容后，上游异常读或提前 EOF 发 Anthropic 中断错误，客户端已取消时不补写；委派复合池回归同步验证。

- PASS `TestCompositePoolMessagesDelegatedReadErrorAfterContent`（composite_generic_pool_messages_test.go）
- PASS `TestForwardAsAnthropic_InterruptedAfterContent`（openai_gateway_messages_interruption_test.go）
- PASS `TestForwardAsAnthropic_InterruptedAfterClientCancel`（openai_gateway_messages_interruption_test.go）

## 7703290398fff2aba1cbc3e9b4c01456f6ffdecd

d9385d9aa0 及本轮修复。H/gateway_messages_forward.go:35 已接续跑，基线 H/gateway_handler_chat_completions.go 和 H/gateway_handler_responses.go 缺入口。两者补 prepareNonStreamDisconnectDrain、槽位上下文和结果日志。S/gateway_forward_as_chat_completions.go 与 S/gateway_forward_as_responses.go 按客户端流式标记决定断连策略，避免内部 Anthropic SSE 强制 stream=true 绕过配置的取消与限时。默认 1800 秒，0 关闭，非零允许 30–3600 秒。

- PASS `TestLoad_DefaultNonStreamClientDisconnectTimeout`（nonstream_client_disconnect_config_test.go）
- PASS `TestValidate_NonStreamClientDisconnectTimeout`（nonstream_client_disconnect_config_test.go）
- PASS `TestGatewayMessagesNonStreamClientDisconnect_BillsAfterUpstreamFinishes`（gateway_nonstream_drain_messages_test.go）
- PASS `TestGatewayMessagesNonStreamClientDisconnect_NonPassthroughBillsAfterUpstreamFinishes`（gateway_nonstream_drain_messages_test.go）
- PASS `TestGatewayMessagesNonStreamClientDisconnect_UpstreamErrorAfterDisconnect`（gateway_nonstream_drain_messages_test.go）
- PASS `TestGatewayMessagesNonStreamClientDisconnect_DisabledKeepsOldBehavior`（gateway_nonstream_drain_messages_test.go）
- PASS `TestPrepareNonStreamDisconnectDrain_HoldsSlotsUntilExplicitRelease`（gateway_nonstream_drain_test.go）
- PASS `TestPrepareNonStreamDisconnectDrain_CleanupReleasesForgottenSlots`（gateway_nonstream_drain_test.go）
- PASS `TestPrepareNonStreamDisconnectDrain_StreamAndDisabledKeepOldBehavior`（gateway_nonstream_drain_test.go）
- PASS `TestLogNonStreamDisconnectBilling`（gateway_nonstream_drain_test.go）
- PASS `TestNonStreamDrainTracker_LogsUnbilledOnlyWhenDisconnectedWithoutResult`（gateway_nonstream_drain_test.go）
- PASS `TestClassifyNonStreamUnbilled`（gateway_nonstream_drain_test.go）
- PASS `TestNonStreamDisconnectDrain_ClientCancelKeepsUpstreamAndReturnsUsage`（nonstream_client_disconnect_test.go）
- PASS `TestNonStreamDisconnectDrain_DisabledCancelsUpstreamWithClient`（nonstream_client_disconnect_test.go）
- PASS `TestNonStreamDisconnectDrain_TimeoutCancelsUpstream`（nonstream_client_disconnect_test.go）
- PASS `TestDetachStreamUpstreamContext_NonStreamDrainPolicy`（nonstream_client_disconnect_test.go）
- PASS `TestWithNonStreamDisconnectDrain_DisabledAndDisconnectTime`（nonstream_client_disconnect_test.go）

## 0b162c6e108950c54a498a4e577ebb8ce758c9e2

d9385d9aa0、641d800587。H/failover_loop.go:342–358 按实际服务账号判断。H/gateway_messages_forward.go:133,429,505,904,994 和 H/gemini_v1beta_handler.go:700,979 传入初始绑定及实际账号。绑定账号最终服务时不强制缓存计费，跨账号或绑定未知时沿用现有标志。

- PASS `TestFailoverState_ForceCacheBillingFor`（failover_loop_test.go）
- PASS `TestGatewayMessagesForceCacheBillingFollowsServingAccount`（gateway_bound_cache_billing_test.go）

## 481fad1e73fa82abcd28fc27d2a27b3c4580983b

d9385d9aa0，S/gateway_usage_billing.go:488–516 和 S/balance_notify_service.go:91。按实际提交余额和货币精度量化扣款还原扣前余额，缺少已提交余额时回退快照。验证充值后再次跨阈值。

- PASS `TestResolveBalanceTransition_CrossingUsesCommittedDeduction`（balance_notify_transition_test.go）
- PASS `TestResolveBalanceTransition_FallsBackToSnapshot`（balance_notify_transition_test.go）
- PASS `TestResolveBalanceTransition_RechargeThenDropAlertsAgain`（balance_notify_transition_test.go）

## 兼容入口新增回归

H/gateway_nonstream_drain_messages_test.go 中 TestGatewayCompatNonStreamClientDisconnect 对 Chat Completions、Responses 各测三种结果。收到上游请求后取消下游，续跑期间仍持有用户及账号槽位，请求结束两者各释放一次。成功仅写一次 321 输入、45 输出和正费用的使用记录，billed 日志一次、unbilled 零次。上游 502 不重试，无使用记录，billed 零次、unbilled 一次。禁用时立即取消上游，无计费。普通和委派的用量提交路径通过互斥分支选择。

## 日志与范围

- drain-final-proof-1.log 基线已有 25 项上游回归全部通过。第二轮新增夹具漏返回 error 导致编译失败，修正后 drain-final-proof-3.log 在未补生产逻辑的独立快照上稳定复现两条路由共六项失败，分别为用户槽位提前释放和关闭续跑仍未取消。
- drain-final-proof-4.log 在 Docker Go 1.27.5 解包基线 backend 并覆盖上述五个文件后执行下列命令，退出 0。122 个顶层测试通过，service 1.894s、handler 3.442s、config 0.038s。
- 五文件 gofmt -l 无输出，git diff --check 退出 0，make check-docs 输出 Documentation checks passed.。同一测试使用模拟上游和用量仓储，客户端通过取消请求上下文模拟，不证明真实商户、数据库或网络行为，未提交。

```sh
go test -tags=unit ./internal/application/service ./internal/transport/http/handler ./internal/platform/config -run "CompositePoolMessagesDelegatedReadErrorAfterContent|ForwardAsAnthropic_Interrupted|NonStreamClientDisconnect|NonStreamDisconnect|NonStreamDrain|ClassifyNonStreamUnbilled|ForceCacheBilling|BalanceTransition|BalanceLow|ClientDisconnectDrains|CacheBillingFollows|ForwardAsChatCompletions|ForwardAsResponses" -v -count=1
```
