# 流式缓冲、断连与容量重试

冻结 N bf5be384a8。按 `git diff --no-ext-diff --no-renames --binary --abbrev=10 <sha>^1 <sha> --` 输出逐项核对 SHA-256。以下 17 项已核实，三项仍待处理的边界列在最后。已在其他批次登记的 Antigravity 和 Gemini 来源不计入本表。

| 来源 | SHA-256 | 实现与验收 |
| --- | --- | --- |
| 6dec647d48 | a5eb48e93e0d8a6c27c1fc415db4ee6a2fe95dcc41c6d5dd7fee78ce3078b355 | Messages 前导事件暂存有上限。TestOpenAIMessagesPreludeHeldBeforeVisibleOutputFailsOver 和 TestOpenAIMessagesPreludeOverCapCommitsInsteadOfGrowing 分别检查未输出时切换和达到上限后提交。 |
| c748a4891b | 67506b13448e31a6eb6b489e96450978181048fc2d7bed083efdc25fd9bcdbd2 | 上游保活在首输出前换成本地帧，失败后仍允许安全重试。三条新增回归均通过，包括同名事件携带其他数据时不吞数据。 |
| b15c820783 | 6b516273aa2941c5ef5e314d0f2d7d6a700edf1016b6d7cafaa1aeb08b446c44 | 九个新增顶层用例均通过。覆盖 HTTP JSON、原生和透传 SSE、WS 转 SSE、WS 到 HTTP 续轮。退避时保持心跳，重试可取消，工具输出后只发一个失败终态，耗尽时不传递长 Retry-After。 |
| b343b203f2 | 6ec5d8bab37e724af361e52e8b770a6681171b092c8fa96c349d3b52d74a18a3 | 三个新增测试通过。容量不足支持重试，已输出内容时保留一次语义结果，客户端收到可重试状态。 |
| 189b336f47 | 5c53297f04d9f513210e93e1edd0b982e2c51582d406ae0ab05d1eba41d824f6 | TestRelayStallsIdleDeadlineTracksLastRead 与 TestRelayStallsIdleFailoverBoundary 通过，按读取时间判断空闲并区分输出边界。 |
| 29809eef09 | 91b2a5aa93404586925b346750441ef62b1292e8b0a940d459873d6303f83a44 | TestRelayStallsIdleFailoverAfterKeepaliveOnly 通过，纯心跳后的换号受首输出切换预算限制。 |
| 824432a6fd | b982441d95999f1e37bc8ec4785db31c339a511d31a8153b55d03ee70fff1364 | 本批 TestOpenAIStreamExperimentalBodyTimeoutUsesReplayGate 通过。unit-proof-163.log 中 CodexExperimentalHTTPClientDisablesTotalTimeoutForOpenAIStream 和 KeepsRedirectOverrideWithStreamTimeoutPolicy 通过，范围含仓储客户端。 |
| de51796426 | 554d872da5525c605a9a806f3a856fea70d924e6b695736def8a12295efae020 | GatewayCCFailoverExhaustedStreamStarted 两项均通过，流已启动时写入错误事件，客户端已离开时不再写入。 |
| 5cbcb1b591 | d1faacf9b66367ab0cc50696055b7315abd34e240cca431754f0c4786c0ee8f9 | Chat Completions 与 Responses 两个 handler 均调用 ReleaseStickySessionAfterCommittedNoContent。验证空流、已提交心跳、超时与已改绑账号。unit-proof-163.log 还有 TestGatewayCacheDeleteSessionAccountIDIfBound。 |
| 4480cd90a4 | 9581d8fd82b57f48c302568778861d64ae656b818045bca6f585bd14373411a4 | HTTP 408 纳入 OpenAI 原生失败切换，保留策略、上下文过长和自定义错误码处理。覆盖原生判断、错误处理和图片 API Key 请求未写出前的切换，3 项通过。 |
| 27b5e79545 | 38589747d4bcecfb1a90d4ba3ac4bf2ae9a7be78124b65c8ae44ff4919be5c83 | 本批 GeminiForwardNative、GeminiForward 和 GeminiForwardAsChatCompletions 的传输异常测试通过。unit-proof-163.log 还覆盖取消不摘号、CountTokens 估算和持久性故障短暂摘号。 |
| 7694f697a2 | 3743eafd3107f79c4fd40f2b4e39cc6e574a71ddb8517ab8807c042d2aa110e0 | 两条入口均无循环开头冗余的 checkedPolicy 清空。保留本地缓存错误分支的显式清空，避免复用上轮策略。按 27b5e79545 复测。 |
| 6945e984ce | 3d3d76f86ed233aa8a3ba545eaef8062e4473ec7095727a1eddf296d3ab09ce4 | unit-proof-163.log 中 TestForwardOpenAIImagesAPIKey_ClassifiesWrappedBalanceBeforeTransientFailover 实测非流式生成和流式编辑。当前批次验证机器可读的余额不足原因及关闭和池模式边界。 |
| c20c868e57 | 3a6dabb8e6f89a62a8bbd7d79dab155669e7bc512ddbc4377ad85d691dbcbec5 | TestOpenAIImagesBalanceExhaustionHonorsPassthroughRule 通过。客户端自定义规则先于内置 402。 |
| 2a3a913e5a | 60a2f6dff5f6d90c0758417a6086e634610a39aaa9d48501a4a29275b67111c6 | 同一测试断言规则映射后保留 Retry-After 41。TestOpenAIImagesBalanceExhaustionRejectsUnsafeRetryAfter 同时拒绝不合法值。 |
| 2d612d1e63 | 198ba52199635c0ac893c15f5416d812b24d7e5df835dfdceb36626fa8f075c3 | 本批验证 Antigravity 兼容入口 499、上游传输取消无错误日志。unit-proof-163.log 中 Gemini 选号与响应前断连、纯客户端 499 过滤、上游先失败的 499 留存通过。Alpha Search 与 Chat、Responses 核对 failoverClientGone 分支。 |
| 733722f8c7 | be0f2fb2d9ef7ae5642329492edeb220053a3f0f0daba13213dbdb986c7d2720 | gateway_messages_forward.go 采用 5 秒独立超时写回，保留已有并发重绑保护。TestGatewayMessagesStickyWritebackAfterForward 覆盖断连后的新建、续期及并发绑定，使用测试替身。 |

## 修复与验证

- stream-more-1.log 复现 8 项顶层失败。透传响应未识别纯文本和 detail 错误，未隔离上游心跳，空增量被视作语义输出，原生与桥接 WS 均有遗漏。
- stream-more-2.log 中 9 项容量新增测试已通过，旧 WS 断言仍要求向客户端传递原始过载文案。按冻结 N 更新为通用 server_error 文案，同时核验原始消息不再透出。
- stream-more-3.log 使用 a92386c3d2 的 backend 归档叠加 20ec99396f 的 21 个 Go 文件。Go 1.27.5、容器 5 GiB、GOMEMLIMIT=3200MiB、GOMAXPROCS=2。在 backend 执行以下命令，退出 0，264 个顶层 PASS，service 51.101s、handler 19.862s。

```sh
go test -p 1 -tags=unit ./internal/application/service ./internal/transport/http/handler -run 'Overload|CapacityRetry|CurrentTurnReplay|FirstFrameSticky|CapacityFailure|CapacityShed|RetryAfter|FailoverExhausted|OpenAIMessagesPrelude|OpenAIStreamUpstreamKeepalive|OpenAIStreamKeepaliveName|RelayStallsIdle|GatewayMessagesStickyWriteback|SSEStreamPump|Bare429|OpenAIWSHTTPBridge|WSIngressCapacity|RequestTimeout|GeminiParallelToolStreams|AntigravityCompatEmptyStream|AntigravityCompatInvalidOutput|OpenAIImagesBalance|ExperimentalHTTPClient|WriteCanonicalSeedJSON|CompactKeepalive|CompactSSEKeepalive|StreamKeepalive|ResponsesSSEKeepalive|HTTP200|OpenAIImagesJSONKeepalive|ShouldFailoverUpstreamError|Gemini.*TransportError|GatewayCCFailover|AttemptBudget|ClientDisconnect|AntigravityCompatPreContent|ReleaseStickySessionAfterCommitted|ExperimentalBodyTimeout' -count=1 -v
```

跨包证据沿用 7390b662fd 运行 `go test -tags=unit -p 2 -count=1 -v ./...` 的 unit-proof-163.log，仅引用已核对当前源码的历史断言，未声称这批补丁后已执行全量验证。使用测试替身、回环 HTTP 和 WebSocket，未接真实供应商。

## 待核对

- 9a1432a328 和 0b52c3c5e3 的共享 SSE 读取器已有取消检查、读时间与有界缓冲测试，其他原生转发点的采用范围和对应文档尚未逐项确认。
- 63e673dc64 的流式 JSON 规范化已接入会话种子，但 normalizeCompatSeedJSON 本地仍直接走解码。两个底层比对测试通过不足以证明完整接线。
