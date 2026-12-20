# 调度和模型专项验收

冻结 W 为 bbdd6de938。本轮验证使用 Go 1.27.5，以下命令在 backend 执行。调度账户、传输层与平台由测试替身提供。

## 调度、缓存与流式错误

在 62aaaddbb2 叠加 ca92c75059 的测试文件后运行以下命令。

```sh
go test -tags=unit ./internal/application/service -run 'LegacySchedulerDecision|AdditionalTools|AnthropicCacheControlTTL1h|ClaudeCodeCompactionRequest|StreamFailedTemp|CompatTerminal|Scheduler.*Sticky|Scheduler.*Exclu|Scheduler.*Release' -v -count=1
```

scheduler-189.log 退出 0，63 个顶层 PASS，无跳过，service 0.292s。

| 来源 | 验证依据 |
| --- | --- |
| 313fd60fa | openai_account_scheduler.go 克隆排除集合，归还不兼容候选槽位后排除再选。WebSocketProbePreservesHTTPBinding 覆盖批量、负载失败回退和优先级路径。连续三次不支持的探测保留 HTTP 绑定，支持桥接后新绑定生效。 |
| b13c8634d | openai_gateway_scheduling.go 依据最终 selection.Account 校验传输并绑定。WebSocketDisabledDuringSlotAcquisition 覆盖三条路径的获取成功及等待计划共六例。旧 HTTP 账号探测占用的槽位也须释放，首次测试 scheduler-187.log 漏算了该槽位。修正后精确校验所有释放 ID，等待中的候选不释放，调用者排除集合不变。scheduler-188.log 重复两轮通过。 |
| 96524c6aa | openai_http_additional_tools.go 仅在 HTTP OAuth 路径压缩标准 UUID。WebSocket 兼容处理保留原 ID，HTTP 桥接分别验证 OAuth 与 API Key。 |
| 74d0e9f5f | openai_gateway_passthrough.go 优先使用流内显式错误状态，缺少时使用映射状态。StreamFailedTempUnschedRule 覆盖匹配、不匹配、模型冷却、请求级 403、已有状态分支与读流器。CompatTerminal 覆盖已输出后不换账号。 |
| 3c7625de0 | gateway_cache_control_json.go 每次遇到 user 重置判断，只看最后一个 user 及其后 system 的字符串或文本块。TrailingSystem、OnlyLastUserMessageCounts 及 5 分钟和 1 小时对照均通过。 |

## 模型与账号路由

在 ca92c75059 执行以下命令。

```sh
go test -tags=unit ./internal/application/service ./internal/transport/http/handler -run 'AnthropicClaudeImageCapabilities|GeminiNativeModels|GeminiUpstreamError|CountTokensVertex|SessionHeaderFallback|OpenAIModelsListOAuth' -count=1 -v
```

models-190.log 退出 0，14 个顶层 PASS，无跳过，service 0.213s、handler 0.051s。

| 来源 | 验证依据 |
| --- | --- |
| d1c127dae、6cd4d77e6、20d35cb53 | AnthropicClaudeImageCapabilities 覆盖 Claude 图片声明、Bedrock profile 和非 Claude 文本回退，明确声明与元数据优先。详见[模型回归](w-model-proof.md)。 |
| cb6bbc2d2 | GeminiNativeModelsMixedMappingsUseUnrestrictedSource 验证混合映射时选择未限制账号发现模型。 |
| c4032085a | gemini_messages_compat_service.go 在 Gemini API Key 无现成重置时间时解析亚秒延迟，向上取整。APIKeySubsecondRetryHint 通过。 |
| b3cdc293f | gateway_count_tokens.go 在调用上游前拒绝 Anthropic Vertex 服务账号。直接入口、复合池、Gemini 既有行为和 Sonnet 5.5 校验四例通过。 |
| 3804ed8df | openai_models_list.go 保留合法 context_window 和 max_context_window，按账号限制补充图片模型。OAuth 共享缓存、上下文和固定账号模型三例通过。 |
| 729156503 | gateway_forward_as_chat_completions.go 调用 withClaudeChatSessionFallback，已有用户元数据和 Claude 会话头优先。SessionHeaderFallback 通过。 |

## 同批关联来源

- f80c27712 的 refusal 字段在 shared/apicompat/types.go 中保留，Chat 拒绝文本转换及流式事件零索引由后续 47f4f412d 加强。[协议转换复验](bridge-proof.md) 中 TestChatToResponsesPreservesRefusal 和 TestChatToResponsesStreamsRefusal 均通过。
- 328009bd1 的官方域名限制在 account_test_service.go 的 isOfficialAnthropicAPIBaseURL。provider-proof-3.log 中域名判断、官方与中转端到端、标准 API Key、第三方、OAuth 和覆盖头六项均通过，见[探测复验](provider-proof.md)。
- 8a837060c 的 Gemini 直连请求及重试传入 stripClaudeBillingHeaderLine，仅删除开头的计费行，保留后续正文。antigravity_gateway_compat.go 传 nil 保留原文。unit-proof-163.log 的 TestBuildAntigravityCompatGeminiBody_BillingHeader 和 TestConvertClaudeMessagesToGeminiGenerateContent_BillingHeader 均 PASS。
