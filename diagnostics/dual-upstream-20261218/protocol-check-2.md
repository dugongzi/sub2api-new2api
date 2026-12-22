# 协议、网关与传输复核

冻结 N 为 bf5be384a8，初次对照本地 81f7231f58。每项使用 `git diff --no-ext-diff --no-renames --binary --abbrev=10 SHA^1 SHA --` 对原始字节计算 SHA-256。15 项均与 RESOLUTIONS.json 相同。下表显示前 12 位。默认测试名指 unit-proof-163.log 中通过的历史用例，本轮后续修补单独标注。

| N | 摘要 | 实现、测试与边界 |
| --- | --- | --- |
| b0f6f83911 | 692aa81089b7 | gateway_forward.go、gateway_forward_as_chat_completions.go、gateway_forward_as_responses.go 在 401 时通过 rotatedClaudeAccessToken 按 ID 重读，只对启用且可调度的 Anthropic OAuth 账号使用不同的新令牌，单次重试前关闭旧响应。TestRotatedClaudeAccessToken 通过，覆盖判定和缓存失效边界。尚未逐一验证三条接口在流式和非流式下的完整重试次数及冷却副作用。 |
| d850b8e3a2 | 655c44f39d71 | 原先仅在选中池账号后应用策略。本轮 Chat Completions 与 Responses 在解析目标平台后应用 applyOpenAIReasoningEffortPolicyForRequest，池账号后置逻辑保留。TestGatewayCompatibilityHandlersReasoningEffortPolicy 对普通和复合分组检查限幅、映射、拒绝、无策略和省略参数，分别覆盖流式和非流式。 |
| bd89d3d943 | 613f1b64c8f9 | 87837f9eda 在消息级输出配置清理时接受 mid-conversation-output-config 和 per-turn-control 任一 beta。focus-330.log 的 TestForward_PerTurnControlMessageOutputConfig、TestBuildUpstreamRequest_PerTurnControlPolicyFilter 及 ByteNoopWhenBetaPresent 通过。覆盖 OAuth、模拟客户端、API Key 和透传，保留顶层配置。 |
| a0340d4dde | 4632e6d9a901 | 原补丁扩展六个平台，但冻结 N 的 backend/internal/domain/account_transport_options.go 中 GetWebSearchEmulationMode 已回到 Anthropic 与 OpenAI API Key。本站 account.go 同范围。TestGetWebSearchEmulationMode_NonAnthropicPlatform、NonAPIKeyType、OpenAIAPIKey 和旧布尔兼容均通过。原六平台扩展不作为已实现能力。 |
| 2b86d2f6a0 | 1b10aaa764bd | 87837f9eda 的 gateway_count_tokens.go 用 getHeaderRaw 和 setHeaderRaw 读取与填充默认值，gateway_service.go 的调试摘要沿用同一读取方式。focus-330.log 的 TestCountTokensPassthroughSendsOneContentTypeAndVersion、TestBuildClaudeMimicDebugLineReadsRawCasedHeaders 通过。 |
| 1f22424362 | 1c2b5e1b40fc | TestWithChatCompletionsMetadataUserID 的 Carries、KeepsEscapesAndOtherKeysOut、LeavesBodyAlone 以及 TestForwardAsChatCompletions_CarriesMetadataUserID、OAuthAccountKeepsSynthesizedMetadataUserID、TestForwardChatCompletionsViaNativeAnthropic_CarriesMetadataUserID 通过。客户端 ID 与 OAuth 合成 ID 分别验证。 |
| 5854a1db43 | 6c8ae430991d | http_upstream_keepalive.go 配置拨号保活，Linux 通过 http_upstream_keepalive_linux.go 设置 TCP_USER_TIMEOUT。TestUpstreamDialerSetsKeepAliveAndUserTimeoutOnTheSocket 实际读取套接字选项，TestUpstreamDialerRespectsContextCancellation 通过。没有测公网中断的墙钟时间。 |
| 94e56dd192 | eeabc5c45a02 | Linux 设置超时选项失败仅告警。TestUpstreamDialerIgnoresUserTimeoutFailure 通过。 |
| aee71b85b9 | ae3df2166fe3 | composite_platform.go 仅在公开模型与上游模型不同时还原客户端模型。TestCompositeClientModelReportsPublicName 覆盖普通请求、未改名和缺少 model 的情况。本轮另移植三条桥接 JSON 与 SSE 回归。 |
| 7349750c01 | 931ba3121629 | gateway_anthropic_passthrough.go 已检查 message_start 且消息有 model。本轮对 gateway_upstream_response.go 的普通流增加 message_start 限定。移植 TestCompositeRouteStreamRewritesOnlyMessageStartModel 和 TestCompositeRoutePassthroughStreamKeepsMessageStartWithoutModel，验证 ping 内模型不变且不补缺失字段。 |
| 82cd13d1ec | a5c322886181 | 87837f9eda 的 openai_first_output_timeout.go 创建临时文件失败后改为本次只用内存，保留总字节上限。focus-330.log 的 TestOpenAIFirstOutputStageCreateFailurePreservesBoundedBuffer 和 TestOpenAINativeFirstOutputWithUnavailableTempDir 通过。验证 Write、WriteString、溢出原子性、仅一次创建和原始预输出顺序。 |
| 38eb97bd7a | a2e8e90cc5a3 | openai_gateway_messages.go 将未见实质输出的前导暂存并限制总量。TestOpenAIMessagesPreludeHeldBeforeVisibleOutputFailsOver、PreludeOverCapCommitsInsteadOfGrowing、TestForwardAsAnthropic_MissingTerminalBeforeOutputReturnsFailoverAndOps、MissingTerminalAfterOutputRecordsOpsWithoutFailover 和 StreamingBareErrorBeforeOutputFailsOver 通过。仅发 ping 后的二次失败和间隔超时释放未按来源逐例验证。 |
| c1c9d195b3 | 9ed3924a5d16 | openai_gateway_response_handling.go 在首输出暂存期将上游保活转成本地保活，按写入字节单独计数。TestOpenAIStreamUpstreamKeepaliveBeforeFirstOutputUsesLocalFrame、TestOpenAIStreamUpstreamKeepaliveThenFailureStaysReplaySafe、TestOpenAIStreamKeepaliveNameWithOtherPayloadIsNotSwallowed 均通过。保留本地标准化帧，不应推断原始字节相同。 |
| 975b2807d1 | a4bc43be9f61 | openai_gateway_chat_completions_stream.go 与 openai_gateway_messages.go 在输出后处理终止帧时调用 handleOpenAIStreamTerminalAccountSideEffects。TestCompatTerminalAccountCooldown 验证两个协议流式与缓冲路径仅记一次模型范围，TestCompatTerminalChatAfterOutputDoesNotSwitchAccount 验证 Chat 已输出时不重试。Messages 已输出后的副作用次数仍需独立断言。 |
| f1013f177f | 7d15ad902d27 | openai_gateway_messages.go 的耗尽分支调用 ApplyOpenAIStreamFailedFrameRule，缺帧时不匹配。TestApplyOpenAIStreamFailedFrameRuleRequiresFrame、TestOpenAIHandleAnthropicFailoverExhaustedPreservesClientError、TestOpenAIStreamControlDeterministicErrorAfterHeaderKeepalive 通过。缺少保活后第二账号读取、凭据和并发等待失败的完整端到端矩阵。 |

## 补充验收

f4f7d44991 的 focus-332.log 中 service 为 0.886s，handler 为 0.166s。TestGatewayCompatibilityHandlersReasoningEffortPolicy 和 TestCompositeCrossFamilyPoolTextEndpointsApplyReasoningEffortPolicyToAnthropic 通过。TestCompositeRouteRestoresPublicModelOnAnthropicForward、OnResponsesBridge、OnChatCompletionsBridge 流式与非流式均通过。TestRestoreCompositeClientModelOnlyWhenRouteRewroteModel、TestCompositeRouteStreamRewritesOnlyMessageStartModel 和 TestCompositeRoutePassthroughStreamKeepsMessageStartWithoutModel 均通过。

focus-336.log 首次复验发现本地中断测试已有三个同名夹具，已复用。本地服务与冻结 N 的 application/gateway/openai_gateway_messages.go 都在首个可见内容前保留前导并跳过上游空闲计时器的 ping。直接等待上游静默触发 ping 不符合该版本行为，因此原移植的三项 SSE 断言失败。复验改用真实的并发槽等待发出保活注释，断言确实提交 SSE 后再尝试正常转发、耗尽、第二账号读取或凭据失败。服务在发送错误时检查已提交的 SSE 内容类型；handler 仅在本次尝试未输出、且尚未写终止错误时补写兜底事件。未提交时仍输出 JSON。

focus-341.log 的 handler 通过，0.504s。9 项 Messages 回归覆盖仅有保活时切换账号、耗尽、第二账号读取或凭据失败、槽位失败、首帧与非流式失败帧规则及普通 HTTP 错误分流。service 的 TestGatewayService_RotatedClaudeToken 共 66 个子用例通过，覆盖三个协议、两种输出模式和 11 种轮换状态。原生流的 4 组保活测试通过，覆盖首个内容前的标准化帧、切换后续接、输出后顺序及首内容超时不被重置。未提交前导、空终止、间隔超时、已提交 SSE 与 OpenCode 不支持模型的错误格式均通过。

同轮 service 有两项 StreamErrorBeforeOutputCountsOnce 首次失败。975b2807d1 使用裸 error 分支判定，但冻结 N 的 openai_gateway_chat_completions.go:748 和 openai_gateway_messages.go:2451 已调用 openAIStreamFailedEventShouldFailover。openai_stream_failure.go:231 将 invalid_request_error 视作不可重试。复测按两种类型分别断言，invalid_request_error 直接返回错误，authentication_error 保留换号机会，两者均检查账号健康只记录一次。

focus-344.log 复测 178 项顶层测试通过，service 7.411s、handler 0.514s。Chat 与 Messages 的 StreamErrorBeforeOutputCountsOnce 两个用例各自的 invalid_request、authentication_error 分支均通过，覆盖 502 与未输出时换号的分界，轮换测试 66 个子用例再次通过。

2571751d1a 的 MSET 前缀处理见 integration-full-343.log 的 TestPrefixHookMSetOnlyPrefixesKeys。history_final_regression_test.go 对 schema 类型断言先检查 ok，focus-348.log 的 TestVertexToolSchemaRetainsPropertyNamesAndExistingAnyOf 通过。
