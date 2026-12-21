# 图片意图、兼容转发与请求体处理复核

本地对照 81f7231f58，冻结 N bf5be384a8。对每项执行 `git diff --no-ext-diff --no-renames --binary --abbrev=10 SHA^1 SHA --`，原始字节 SHA-256 均与 RESOLUTIONS.json 匹配，下表显示前 12 位。历史 unit-proof-163.log 对应 7390b662fd 的 `go test -tags=unit -p 2 -count=1 -v ./...`。证据范围按具体测试记录，未访问外部服务。

| 来源 | 摘要 | 实现、证据与边界 |
| --- | --- | --- |
| d3716a1730 | 450ace45129b | 4c0d4bec47 的 antigravity_compat_committed_no_content_test.go 包含来源四项。unit-proof-163.log 中 EmptyStreamAfterKeepaliveIsCommittedNoContent、PreContentTimeoutAfterKeepaliveIsCommittedNoContent、EmptyStreamBeforeKeepaliveStaysFailover 和 ReleaseStickySessionAfterCommittedNoContent 均通过。仅释放匹配的粘性绑定。 |
| f42dad9b71 | a3dbbb80dff5 | routes/gateway.go 调用 RewriteCompositeRequestModel，claude55_thinking.go 将 Claude 5.5 的 enabled 改为 adaptive 并移除预算，Sonnet 5.5 的 disabled 改为 between_tools。unit-proof-163.log 的 AdaptThinkingToClaude55、RewriteCompositeRequestModelAdaptsThinking、Claude55NativePolicyMatrix、Claude55AliasesValidateBeforeCredentialsAcrossEntrypoints 与 CompositeTargetPlatformMiddlewareUsesExplicitRouteAndRewritesBody 均通过。证据为分层断言，未逐个重放上游四个端到端组合。 |
| 59645b7bea | 80ea9fea167a | 本轮在端点和显式模型判定后加入字节预检查。复用现有 containsASCIIFold，保留 Unicode 转义和大小写折叠保护，增加 GPT-İMAGE-2 回归。普通与显式入口共享扫描，Grok 忽略被动声明。 |
| 487d42c964 | 32efbde0cc5f | gateway_handler_responses.go 已先验证 JSON 后使用 IsImageGenerationIntentForPlatformValidated 和 IsExplicitImageGenerationIntentValidated，避免同一请求重复校验。保留平台区分。 |
| 62765bb4e7 | e91cd2fa6205 | openAIRequestBodyHasImageGenerationDeclaration 与 openAIRequestBodyImageGenerationToolNeedsNormalization 已加入同一预检查。新增无图正文、转义工具类型、旧 format 参数和非法尾部测试。 |
| fb52c6e136 | f88b38190d6c | 仍需复核。oauth_refresh_api.go 对刷新结果做有界持久化。unit-proof-163.log 的 UpdateOpenAIOAuthCredentialsIfUnchanged 三项覆盖原状态比对、原子 outbox 与失败回滚。RefreshIfNeeded 的锁租期、晚返回、重授权冲突、未成功且取消、持久化失败均通过。未找到来源 EnrichmentTimeoutKeepsRotatedCredentials 和 TokenRefreshService 层三个期限、失败重试、父上下文取消的完整等价断言。 |
| 049e0f41b8 | 269231d6b531 | openai_responses_namespace.go 使用 parseRawJSONView 零拷贝视图，未变化时返回原 body。发生修改时仅分配一次完整输出，按偏移复制前缀、未变片段和后缀。保留本地外部消息与工具调用条件。新增原实现差分用例、3000 次组合、畸形根对象和新旧基准。 |
| 596696356e | 0eebe132eaf8 | 仅调整 N 命名空间等价测试结构体字段的 gofmt。已按该版本移植测试，含 gofmt 后字段对齐。 |
| bcb22d4de8 | f6fd0870ea1c | 仍需复核。openai_gateway_request_body.go 提取文本时使用 strings.Clone，unit-proof-163.log 中请求字段、大输入与重复键测试通过。modules/securityaudit/prompt_snapshot.go 仍使用整段 []rune 转换，未验证异步审计所有权、跳过范围外复制和大输入分配上限。 |
| 570d59e9ac | ed31577104ed | 冻结 N 的 application/gateway/anthropic_long_context_aliases.go 已改为读账号元数据快照，按 900,000 阈值发布别名。原始提交的 matchModelsDevProviderByKnownHost 在冻结 N 下已不存在。本地 anthropic_models_list.go 按账号映射及分组路由读取元数据，阈值相同。unit-proof-163.log 的 GatewayModelsAnthropicLongContextVariants 12 个子项与 AnthropicLongContextAliasesDisabled 均通过。N 默认关闭，本地 defaults_gateway.go 与示例配置默认开启，保留本地策略。 |
| f66984fc5d | a501da6a125a | openai_images_responses.go 在写入 completed 事件前仅对带 CR 或 LF 的合法 usage 做 json.Compact，非流式输出不变。openai_images26_test.go 添加直连图片返回多行 JSON 的模拟上游测试，验证每一行和 usage.output_tokens。 |
| 77ba3346d1 | 111cf9c29d94 | unit-proof-163.log 中 IsModelSupported_OpenAIOAuthPassthroughRejectsForeignModels、PassthroughIgnoresLeftoverMapping 及 OpenAIPassthroughChannelModelEligibility 通过。后者按 OAuth、setup-token、API Key 对照，覆盖外厂来源、目标、白名单和映射残留。API Key 透传保留跨厂商能力。 |
| 2c67844964 | 61c46aad5ab5 | openai_gateway_chat_completions_raw.go 在性能模式用 flushBeforeUpstreamRead 包裹上游读取，openai_stream_read_flush.go 先 flush 再 Read。unit-proof-163.log 的 StreamRawChatCompletionsPerformanceModeFlushesAtReadBoundaries 验证输出相同且单批刷新从 4 次降至 1 次。另补两个显式开启性能模式的断言，一个覆盖同一批次多事件和尾部用量，另一个让上游等待客户端收到第一段后再送第二段。 |
| 4f8e9ae2f1 | f43a027e3fa7 | c6efab3995 已显式接收八处元数据测试夹具 WriteString 与 WriteByte 返回值。focus-316.log 的 OAuthInputInternalMetadataLargeHistory、PreservesRawContent、UnchangedHistory 通过，基准对 1、32、128 项历史各运行一次。 |

## 本轮新测试

focus-331.log 首轮 TestCodexDirectImagesStreamKeepsPrettyPrintedUsageOnOneLine 返回 stream disconnected before image generation completed。N 的 gpt-image-2 模拟数据是直连格式，本地 openai_images_direct.go 的 usesCodexDirectImages 仅选择 GPT Image 2.6。测试调整成 gpt-image-2.6-flare，补充请求路径 /backend-api/codex/images/generations 断言，保留逐行格式、图片数据及 output_tokens 校验，生产模型路由保持原有选择。首轮预检查、声明扫描器、大小写折叠及四个 fuzz 种子均通过。

6616adc24e 的 focus-332.log 复跑返回 service 0.886s、handler 0.166s，共 64 个顶层 PASS。TestCodexDirectImagesStreamKeepsPrettyPrintedUsageOnOneLine、TestImageGenerationIntentValidatedMatchesValidatedVariant、三项 Prefilter 测试、TestContainsASCIIFold 及四个 FuzzImageGenerationIntentPrefilter 种子通过。BenchmarkImageGenerationIntentPrefilter 的单次样本中，普通正文完整扫描 1,471,261 ns/op，带预检查 279,387 ns/op，Codex 已校验入口 143,110 ns/op，均为 0 B/op。单次样本仅证明基准可运行，不代表线上吞吐。

focus-334.log 首轮 TestStreamRawChatCompletions_CoalescesFlushesWithinOneUpstreamRead 在 GetOpenAIFastPolicySettings 出现空指针。测试只设置了性能模式，未配置快速策略所需的设置仓库。两项测试均补上 openAIFastPolicyRepoStub，沿用默认策略，未修改生产配置。

focus-338.log 返回 service 0.554s，15 个顶层 PASS。两项 StreamRawChatCompletions 回归均通过，包含同批刷新一次与上游等待客户端刷新后才返回下一批的场景。InputNamespaces 的表驱动、3000 组差分、畸形根、保留工具和外部消息、fuzz 种子均通过。BenchmarkStripOpenAIResponsesInputNamespaces 单次 8 MiB 样本首尾改写各为 8,396,960 B/op、4 allocs/op，旧实现各为 25,190,720 B/op、8 allocs/op。仅工具声明、嵌套字段、保留工具调用的三个样本均为 0 B/op。
