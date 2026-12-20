# Native 与兼容 Anthropic 上游观测

本地复验提交 48ad475c2e，冻结 N 为 bf5be384a8。Docker Go 1.27.5 命令：

```sh
go test -tags=unit ./internal/application/service ./internal/transport/http/handler -run 'AnthropicResponseObservation|ChatFallbackResponseObservation|EndpointDiagnostics|GetUpstreamEndpoint|AnthropicCompatUpstreamObservation|ChatFallback|UpstreamResponseModel|NativeAnthropic|ScanCCStream|ResponseBilling|ServiceTier' -count=1 -v
```

observe-216.log 返回 0，service 与 handler 总计 100 个顶层测试通过，无跳过。TestAnthropicCompatUpstreamObservation 有 16 种协议/流式/元数据组合。NativeAnthropicResponseObservationReachesUsage 检查原生 Messages 的服务档位、model 缺失/冲突和部分输出后读错误。ChatFallbackResponseObservationReachesUsage 覆盖 Chat 回退及计费记录。NativeAnthropicEndpointDiagnostics 覆盖 Messages、Chat Completions、Responses、CN adaptive 的成功和各类失败。三个失败都先在 observe-212/213/214 复现，observe-216 记录修正后完整通过。

改动将 Chat chunk 观察结果接入响应 usage，原生 Messages 结果包含观察到的 speed 服务档位，端点归因纳入 CN 平台的实际 OpenAI-compatible route。状态/用量仍在既有独立字段处理。全部使用模拟上游，不访问供应商。
