# JSON、SSE、WebSocket 与视频验收复核

固定本地 `128c08f5a6`。只读检查该提交的实现与测试，另核对本目录历史日志。下表的“覆盖”指存在对应测试，不能据此推定固定提交已经运行或通过。本次未运行 Go、不改源码。路径简写均相对 `backend/internal/`，S 为 `application/service`，H 为 `transport/http/handler`，R 为 `transport/http/server/routes`，V 为 `shared/openaivideo`。

## 验收判断

| 项目 | 快照中的覆盖 | 未闭合的证据或行为 |
|---|---|---|
| JSON 普通及兼容响应 | `shared/jsonx/jsonx_test.go` 检查类型错误、已填充目标合并。`shared/apicompat/jsonx_equivalence_test.go:101,121,176` 比较协议类型、转换结果和深层非法工具树。`TestDirectBridge_NonStreamingMatchesDoubleConversion` 及变体检查缓存写入与空 choices。 | jsonx 默认 goccy，`jsonx_std` 为标准库后端。旧全量日志没有 jsonx 包，需两种构建各跑一次。 |
| SSE 帧及流内失败 | `shared/apicompat` 的 TestStream_SSEWireComplete、TestChatChunkToSSE、TestResponsesAnthropicEventToSSE。S/openai_stream_failed_temp_unsched_rule_test.go 的 TestCompatTerminalAccountCooldown 覆盖 Chat 和 Messages 各自缓冲、流式，TestCompatTerminalChatAfterOutputDoesNotSwitchAccount 检查已输出后不换账号。 | 不是所有视频客户端工具负载都走过 Chat/Responses 双协议真实客户端。服务端 video_read 是 Responses 路径，不应把普通 Chat 测试计为视频验收。 |
| HTTP 断连收尾 | S/openai_gateway_service_test.go 的 TestOpenAIStreamingClientDisconnectDrainsUpstreamUsage 和透传变体，H/gateway_nonstream_drain_messages_test.go 检查非流式断连、超时、关闭选项和上游错误。H/openai_gateway_responses.go:736–740 对 WS/视频部分结果继续走结算。 | 模拟仓储或部分用量返回无法证明真实数据库事务与重试幂等。 |
| WS 模型、策略、计费继承 | S/openai_ws_forwarder_ingress_session_test.go:601 的 FollowupCreateCanOmitModel，H/openai_gateway_handler_test.go 的 PassthroughTracksModelPerTurn、CtxPoolAppliesPerTurnMappingAndPreservesRequestedModel、FailoverPreservesPerTurnUsageAttribution。H/openai_gateway_ws_group_pricing_test.go 检查费率变化、换组或刷新失败、上一轮计费身份保留，H/openai_gateway_usage_context_test.go 区分轮次与重试。 | 旧日志无逐条结果，尤其 `128c08f5a6` 新拆的定价与计费身份须在固定提交重跑。 |
| WS 断连、重放和预留 | S/openai_ws_forwarder_client_cancel_test.go 的写后、读取中取消和 UsageDrainBound。S/openai_ws_v2/passthrough_relay_test.go 的 DrainCapturesLateUsage。S/openai_ws_overload_failover_test.go 区分创建帧和语义输出，S/openai_ws_size_recovery_test.go 验证重放安全。H/openai_gateway_handler_test.go 的 ReleasesFirstReservationBeforeNextTurn 验证双模式首轮释放。 | 首轮释放不能外推到每次后续重连或排队中断。需检查取消等待、重复回调、下一轮重试无双扣和持久化用量。 |
| 服务端视频默认关闭与继承 | `platform/config/defaults_gateway.go:57` 和 `deploy/config.example.yaml:361` 默认 false。R/gateway_video_read_test.go:22 未鉴权 401、已鉴权关闭时 POST/DELETE 404。S/codex_video_read_bridge_test.go 的 FeatureGatePrecedence 验证账号优先于渠道、渠道优先于全局、API Key 不能启用服务端暂存；S/codex_video_read_limits_test.go 覆盖显式 nil、负缓存失效。 | S/codex_video_read_policy.go:204,245,461 的 CodexVideoReadStagingDisabled 硬关闭未找到直接命名该字段的测试。应补全局启用且账号覆盖启用时仍被硬关闭。 |
| 客户端 video_read | V/client_test.go 的 TestClientReadDoesNotStage 验证客户端工具识别、同名普通函数排除、缺引用及审核帧上限。H/openai_gateway_responses.go:154–177,427–428 分离 client/server；S/account.go:2372–2373 要求原生 Responses API Key。 | 客户端不受服务端暂存开关直接控制。未找到客户端工具专属 HTTP JSON/SSE 全链路测试，需覆盖工具结果透传、不上传、混合池资格、错误码、请求体限制及超额审核。未见 WS 视频读取专用链路，不能以 WS 通用用例替代。 |
| 服务端视频上传、重放、审核 | R/gateway_video_read_test.go 的生命周期和混合池、复合池、Spark 与别名、提帧审核、阻塞上传。:295–398 明确允许上传前 429 换账号，上传后 finalize 429、模型 401、MCP 502 不跨账号重放。V/turn_test.go 覆盖真实形态回放、引用替换与篡改、终态和 TTL。 | 模拟 HTTP 上游不证明生产上传协议。未见两个独立实例间错路由、实例重启后内存文件丢失及会话亲和验证。V/README.md 引用 docs/VIDEO_UNDERSTANDING.md，固定提交中该文档不存在。 |
| 视频轮次计费与中途断连 | S/codex_video_read_billing_test.go 检查逐轮长上下文、Priority/Flex 分价、失败轮 usage 和 cyber_policy。S/codex_video_read_replay_test.go:233–300 明确断连后只派发一轮、保留 210 输入和 25 输出、不继续抽帧；另覆盖无用量失败保留原档位、部分 SSE 和空完成帧。S/codex_video_read_bridge_test.go 覆盖 FullLoop、IncrementalSSE。 | 断连测试断言的是 partial result，计费测试另调 RecordUsage。未见同一断连请求贯通 handler、异步结算、账本单次写入、余额与预留回零的联合断言。 |
| 视频额度、内存及并发槽位 | V/files_test.go 覆盖跨 Key 聚合、并行持有、租约释放、滴流超时、工作内存上限；V/remote_test.go 覆盖取消、远端关闭、读取超时。R/gateway_video_read_test.go:775 起验证首请求预留、第二并发请求余额不足 403、排队不占其他用户执行槽。H/openai_gateway_responses.go:177,355 有资源与余额释放 defer。 | 并发案例在首请求 200 后结束，未再次断言第三次准入及 Redis 余额预留确已清空。需覆盖取消、上传超时、审核拒绝、失败轮的统一释放和幂等。FFmpeg 不可用时 V/files_test.go:75 会跳过真实容器夹具。 |

## 历史日志

- `video-billing-3.log` 曾报告 Round5 旧调度期望账号 3 实际 1，Round3 未配置账号未过滤。`video-routes-e2e2.log` 生命周期期望 200 实际 502，`video-routes-zstd.log` 的 Spark 路由期望 200 实际 400，暂存清理期望 400 实际 502。均为历史失败。
- 后续 `unit-full-25.log` 中 service 313.226s、handler 70.947s、routes 7.967s、openaivideo 0.879s 均 ok。`unit-full-37.log` 中 service 316.517s、openai_ws_v2 3.244s、apicompat 0.131s、handler 72.127s、routes 8.323s 均 ok，openaivideo 为 cached。这些日志缺少本快照逐用例记录，不能据早期失败断言现仍失败，也不能据汇总行认定当前已验收。
- `ws-114.log` 为 service 9.802s、handler 4.933s、routes 0.030s，`ws-drain-1.log` 为 service 1.700s，`ws-res-3.log` 为 handler 0.100s，`turn-rates-1.log` 为 service 0.249s、handler 0.071s。`drain-recheck-2.log` 记录 handler 1.971s。均仅包级结果。
- `final-compat-2.log` 为早先独立补丁验证，service 21.299s、config 0.080s、apicompat 0.034s，未覆盖随后 WS 身份拆分。

## 建议统一执行

在固定提交独立副本的 backend 下执行。使用 -count=1 与 -v 保留逐项 PASS、FAIL、SKIP，同步记录 git rev-parse HEAD。共享包不限制测试名，避免漏掉无视频前缀的上传及释放测试。

```sh
git rev-parse HEAD
go test -tags=unit -count=1 -v ./internal/application/service ./internal/application/service/openai_ws_v2 ./internal/transport/http/handler ./internal/transport/http/server ./internal/transport/http/server/routes ./internal/infrastructure/repository ./internal/platform/config -run 'VideoRead|ClientRead|OpenAIWS|OpenAIResponsesWebSocket|ProxyResponsesWebSocketFromClient|WSv2|WSPassthrough|ResponsesWS|WSBridge|Relay_.*Disconnect|ClientDisconnect|DisconnectDrain|Inflight|WrapUsageRecordTaskContext|ResponseFailed|CompatTerminal|GeminiForwardAsResponses|GPT63|Replay|StreamingPassthrough|BufferedStreamingResponse|OpenAIStream|AccountSlot|APIContracts|TurnPricing|PerTurnUsage'
go test -race -count=1 -v ./internal/shared/openaivideo ./internal/shared/jsonx ./internal/shared/apicompat
go test -tags='unit jsonx_std' -count=1 -v ./internal/shared/jsonx ./internal/shared/apicompat
```

## 视频缺口追加回归

在独立 Docker Go 1.27.5 容器中以 `7bf7d0550c` 的 backend 归档为基线，仅覆盖 R/gateway_video_read_helpers_test.go 与 R/gateway_video_read_acceptance_test.go。此节是后续测试证据，前文固定快照审查不变。未修改生产源码。

| 新回归 | 实际断言 |
|---|---|
| TestGatewayVideoReadStagingDisabledOverridesOptIn | 全局及账号均开启后再硬关闭，账号和 API Key 判断均为 false，上传 404 且无上游调用。 |
| TestGatewayVideoReadWrongInstanceAndColdRestart | 子测试进程上传后，另一实例持相同凭据仍返回 404，原实例成功。子进程退出后新实例不能使用旧 ID，重传生成不同 ID。服务端暂存模式拒绝 stream=true 并返回 400，非流式请求成功。 |
| TestGatewayVideoReadClientNativeJSONAndSSE | 暂存硬关闭且 OAuth 与原生 API Key 混池时，仅后者接到一次 Responses 请求，包含原始引用和内联帧。分别验证 JSON 与 SSE 终态。file_id 冒充视频 ID 和 65 帧均在出站前返回 400。 |
| TestGatewayVideoReadDisconnectSettlesOnceAndReleases | 同一请求经鉴权与预留，首个内部推理帧后取消下游，再放行上游终态。断言只有一次推理、不继续抽帧，计费仓储 Apply 恰好一次，核对非空请求 ID、用户、Key、账号、210 输入和 25 输出，按 0.0009 扣减模拟余额，预留记录及用户并发槽位回零，释放调用一次。模拟仓储不做去重，重复调用会使测试失败。 |

首轮 video-accept-1.log 暴露了测试把服务端暂存误设为流式的问题。按既有协议改为非流式客户端请求与流式内部推理，并保留错误请求的拒绝断言。最终在 backend 执行下列两条命令，见 video-accept-3.log。

```sh
go test -tags=unit ./internal/transport/http/server/routes -run GatewayVideoRead -v -count=1
# 13 个顶层用例 PASS，routes 0.812s
go test -tags=unit ./internal/transport/http/server/routes -run GatewayVideoReadDisconnectSettlesOnceAndReleases -count=20
# ok routes 0.136s
```

`make check-docs` 输出 Documentation checks passed.。这里使用真实路由、授权、调度和用量服务，测试替身提供上传/推理上游、余额仓储、并发和在途缓存。取消由请求上下文模拟。子进程测试验证内存文件的进程隔离，不涉及部署层负载均衡、真实 Redis/PG 持久化或物理网络断开。

同一独立快照执行 `go test -race -tags=unit ./internal/transport/http/server/routes -run 'GatewayVideoReadStagingDisabled|GatewayVideoReadClientNative|GatewayVideoReadWrongInstance|GatewayVideoReadDisconnect' -v -count=1`，4 个新增顶层测试均 PASS，routes 2.368s，未报告数据竞争，见 video-accept-4.log。
