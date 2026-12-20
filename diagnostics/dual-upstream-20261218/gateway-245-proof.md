# 网关控制字段与协议转换

以下命令从 backend 执行。使用本地测试替身，未访问真实供应商。

- 880650a49d 对应 dynamic-237.log，36 个顶层 PASS。Kimi system 工具声明转换为函数，保留原生 Chat 形式，验证 stop 字符串和数组、DeepSeek 工具历史与 Ollama 单遍回填。
- d3a2a44d10 对应 compat-239.log，70 个顶层 PASS。覆盖 Ollama Cloud 默认关闭的 429 快照冷却、缓存与探测回写分支。
- da4d682290 对应 ws-240.log，17 项重复三次通过。第二轮不传模型时记录请求 low 和实际 medium。
- aab4b1af66 对应 fields-245.log，requestmodel、middleware、routes、service 分别通过，耗时 0.394s、0.036s、0.031s、0.267s。HTTP 入口和 WS 首帧、后续帧校验重复控制字段。自由 schema 与图片多文件保留，拒绝歧义 multipart 名称。fields-244.log 首次新增路由用例的 path 作用域错误已修正。

```sh
go test -tags=unit ./internal/application/service ./internal/shared/apicompat -run 'KimiChat|DeepSeekAnthropic|AnthropicBodyThinking|SetStringFieldInJSONObjects|LargeConversation|NormalizeOllamaCloudChatCompletionsRequest|CursorMixedShape|Cursor.*Warmup|ResponsesToChatCompletionsRequest' -count=1 -v
go test -tags=unit ./internal/application/service ./internal/transport/http/handler ./internal/platform/config ./internal/shared/apicompat -run 'Ollama.*429|OllamaCloud.*Platform|ConfigurationUpdate|RequestedReasoningEffort|WS.*Reasoning|Reasoning.*WS|KimiChat|ChatCompletionsRequest|DeepSeekAnthropic|SetStringFieldInJSONObjects' -v -count=1
go test -tags=unit ./internal/application/service -run 'CapturesRequestedReasoningEffortPerTurn|FollowupCreateCanOmitModel|WSPassthroughUsageMeta|WSHTTPBridge.*Turn' -count=3 -v
go test -tags=unit ./internal/shared/requestmodel ./internal/transport/http/server/middleware ./internal/transport/http/server/routes ./internal/application/service -run 'ConflictingField|ValidateJSONModel|ValidateModelFields|GatewayControlFields|FromBodyCandidates|DuplicateModel|DuplicateField|ModelAllowlist|WSClientRead' -count=1 -v
```
