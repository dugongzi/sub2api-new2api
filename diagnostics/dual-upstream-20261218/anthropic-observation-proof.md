# Anthropic 兼容响应观测回归

冻结 N 为 bf5be384a8。fa06c514c7 增加跨协议观测测试。为适配本地拆分后的 GatewayService，沿用相同 16 种协议、流式和状态组合，调用 Chat 与 Responses 解析器。

```sh
go test -tags=unit ./internal/application/service -run AnthropicCompatUpstreamObservation -count=1 -v
```

anthropic-observation-207.log 退出 0，16 个子用例通过，service 0.050s。检查上游响应的 model 和 speed，来源情况包括正常、缺失、冲突以及客户端已有输出后的部分错误。保留发送模型、公开模型及冲突标记断言。测试通过模拟响应验证，不访问供应商。
