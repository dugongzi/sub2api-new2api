# 协议兼容和模型筛选复核

本地对照 d91f347a11，冻结 N 为 bf5be384a8。对每项执行 `git diff --no-ext-diff --no-renames --binary --abbrev=10 SHA^1 SHA --`，按原始字节计算 SHA-256。11 项均与 RESOLUTIONS.json 相同。下表仅列前 12 位。默认测试记录来自 unit-proof-163.log 的 Go 单元测试，部分路径使用后续专项。表中的历史结果仅指对应检查点。

| N | 摘要 | 本地实现与验证范围 |
| --- | --- | --- |
| 0c75952f10 | e93142101c05 | gateway_handler_chat_completions.go 在转发前记下 Writer.Size，处理 UpstreamFailoverError 时先检查已写入字节，再检查蒸馏模式，顺序与来源一致。TestGatewayCompatibilityHandlers_UpstreamErrorEventAfterOutputIsNotBilled、StreamUsageRecordedOnceWithTerminalEvent 和 IdleBeforeAnyEventWritesStreamError 分别断言终止标记只出现一次。专属蒸馏分支顺序通过代码比对确认。 |
| 55f6c6a9da | b5c7266414ec | group_model_allowlist.go 对列表候选复用 groupModelAllowlistCandidates。TestGroupModelAllowlistFilterForListingWildcardIntersections 在 ws-more-4.log 通过，覆盖 gpt-*-codex 匹配 gpt-5.3-codex-high 且列表保留原名。 |
| 94c62f62a2 | e13d1c1447b8 | Chat 与 Responses 在 Claude Code 限制组没有回退时提前拒绝，有回退组时调度该组。TestGatewayOpenAICompatibleHandlersClaudeCodeOnlyFallback 验证查询实际分组。图片 OAuth 冷却的 DefaultAndStoredValue、Boundaries、RejectsOverflowingValue、CoolOpenAIImagesOAuthToolUsesConfiguredCooldown 和 OpenAIImagesOAuthUnavailableCooldownHandler 测试均通过。 |
| e42d819a19 | 59b39a2d769e | 与 a40e29f5b8 按冻结 N 的最终语义合并。composite_pool_attempt_policy.go 的 syncSelectionEffectiveGroup 根据选中结果切换调度组。两个 handler 等待复检、绑定与释放粘性均传 schedAPIKey.GroupID。ClaudeCodeOnlyFallback 系列覆盖跨池、Responses 续接拒绝、显式路由失败后第二次尝试。 |
| a40e29f5b8 | 67805c3845b3 | 两个 handler 首次 ResolveChannelMappingAndRestrict 均使用 apiKey.GroupID。回退后为转发重选映射，resolveBillingChannelMappingForAttempt 保留原组的计费渠道，与冻结 N 最终行为相符。TestClaudeCodeOnlyFallback_PreservesPrimaryGroupChannelAttribution 通过。 |
| fe40612b80 | 0de986328ab5 | validate_ops.go 允许 0 或 5 至 30 秒，gateway_helper.go 和 user_msg_queue_helper.go 的发送条件均要求间隔大于零。TestValidateConcurrencyPingInterval、TestConcurrencyWaitPingInterval、TestConcurrencyWaitWithoutPingAcquiresSlot 通过。 |
| 08dfc419f6 | acba08a35541 | TestMappedGPT55LiteCompatibility、TestMappedGPT55LiteBuildersPreserveIngressForFailover 和 TestMappedGPT55LiteBuildersStripMarkerBeforeCompression 均通过。覆盖压缩前清除映射标记与失败切换时保留原始请求。 |
| 9d5fb150b9 | dc4bc4f1372e | Account.IsOpenAIPassthroughModelFilterEnabled 要求透传开启且显式选择过滤。快照保留该键。TestBuildSchedulerMetadataAccount_KeepsOpenAIPassthroughModelFilter、TestOpenAICompositePool_PassthroughStaleMappingSelectionException、TestOpenAIPassthroughChannelModelEligibility 和 TestProjectAccountModelsPassthroughFilterKeepsSourceNames 均通过。保留本地 OAuth 模型边界。创建、编辑和批量表单分别在 front-306.log 通过 46、85、42 项。未逐一移植 N 的按过滤开关比较转发原始正文及分组目录的测试。 |
| b3ab8cccd7 | b4127b3bc351 | 创建、编辑和批量界面均使用可折行标签，CreateAccountAdvancedFields 和 EditAccountAdvancedFields 的容器使用 min-w-0，标签文字使用 break-words，输入框 shrink-0。表单结果见上行。窄屏只比对布局规则，未做截图验证。 |
| e055d7bafc | 7d6258a3cfd8 | antigravity_gateway_compat_stream.go 使用 streamStart 起算首内容等待。quota-283.log 中 TestAntigravityCompatGeminiThinkingConfig、TestAntigravityCompatHeaderWaitExceedingPreContentLimitDoesNotAbortStream、TestAntigravityCompatInterleavedThoughtChunksResetIdleTimeout 通过，交错思考流测试耗时 1.41s。 |
| 8480cb0cd9 | f606ed473bbb | d91f347a11 的 schema_cleaner.go 给数组补 items，但选中非数组类型时未删除 items。本轮补入非数组清理并移植 TestAntigravityCompatToolSchemaItemsMatchSelectedType，检查 Chat、Responses、Messages 转发后的工具参数，覆盖联合类型、嵌套、缺失类型、无效 items 和同名属性。须以新增用例的实际执行结果验收。 |

## 补充验收

72dd3ffe95 的 TestAntigravityCompatToolSchemaItemsMatchSelectedType 已通过。focus-324.log 共 83 个顶层用例通过，service 2.914s、antigravity 0.009s。79e45817b2 对 9d5fb150b9 移植过滤、混合池、正文不变和分组目录四项，focus-327.log 全部通过。连同并发等待及回退验证共 18 项通过，service 0.260s、handler 3.494s。

## 连接生命周期与准入错误

本地 79e45817b2 叠加 87837f9eda 的协议修复及 6b2c2618ed 的成本断言。focus-330.log 中 go test -p 1 -tags=unit -count=1 -v ./internal/application/service ./internal/infrastructure/repository ./internal/transport/http/handler -run 'PerTurnControl|MidConversationOutputConfig|CountTokensPassthroughSends|BuildClaudeMimicDebugLine|FirstOutputStage|UnavailableTempDir|EndpointAccountCostBySource|HTTPUpstream|SSELinePump|SSEStreamPump|SSEScannerLease|WSImage|WSRoutingUsesHardLimit|WSApiKeyBudget|Admission|ImageConcurrencyLimiterReportsQueueFull|ImagesProxyErrorSSEIncludesCode|ReleasesFirstReservationBeforeNextTurn' 共 106 个顶层测试通过，分别 3.000s、0.249s、2.059s。

- ca7d1e698c。http_upstream_body.go 先取消本次请求再关闭。六个生命周期回归覆盖并发提前关闭、正常复用、取消、压缩、HTTP/2 隔离及断连收尾。
- 921da1dd23。配置示例、validate_gateway.go 和 openai_ws_image_compression.go 对应预算与 shadow 模式。四个 PrepareOpenAIWSImagePayload 用例、路由硬上限、API Key 与 OAuth 预算、嵌套及 shadow 均通过。
- 6bb5919ed1、c17b06f842。count_tokens 和 Messages 传入并发错误代码，图片排队和流式错误通过 TestImageConcurrencyLimiterReportsQueueFull、TestOpenAIImagesProxyErrorSSEIncludesCode。27d048a995 的 TestOpenAIResponsesWebSocketReleasesFirstReservationBeforeNextTurn 同样通过。
- 04f5c20d79、9a1432a328 的九项扫描器回归均通过，但通用读取泵仅部分路径接入。保留其余协议及空闲时序复核。
