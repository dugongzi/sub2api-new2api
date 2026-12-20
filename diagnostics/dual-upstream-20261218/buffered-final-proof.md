# Responses 缓冲重建与上游工具调用验证

在 82e45a8b98 的 backend 快照执行：

```sh
go test -tags=unit ./internal/application/service ./internal/shared/apicompat -run 'Buffered|HostedOutput|ToolUseInput|InvalidToolInput|CustomToolCall|ServerSideSearch' -count=1 -v
```

buffered-202.log 有原 N 主机名通道假设差异，buffered-201.log 是定位运行。修订测试假设后 buffered-202.log 退出 0，90 个顶层 PASS、无跳过，service 0.251s、apicompat 0.019s。逐项核对八条来源父提交新增的 40 个测试名，40/40 通过。

测试入口使用本地真实 Responses 解析器和下游转换器。Chat 测试使用本仓库实际桥接的 grok-4.6。冻结 N 的 grok-4.7 走 raw Chat 端点，不经过 Responses 缓冲重建，因此不能用来证明此 bridge 的行为。Claude Messages 对只有签名、无可见助手输出的 reasoning-only 终态会失败关闭，流式和非流式一致；多 part thinking parity 场景增加可见消息后，检查每个部分顺序、签名和正文。

## 服务端搜索

计数和渲染需合看。4136a738cc 验证重建后的 x_search 在 Chat 和 Messages 中不伪装客户端工具。70ad8365d9 的转换器层区分 xAI server-side search 与自定义客户端调用，实际搜索照常计数，客户端工具保留。唯一命名的 SearchCount 独立回归并入本地 Grok usage 测试。N 每条处置均保留净摘要和 source SHA。

## Anthropic 观测

fa06c514c7 添加 TestAnthropicCompatUpstreamObservation。anthropic-observation-207.log 16 条用例通过，覆盖 Chat 与 Responses、流式与缓冲、model 与 speed 正常/缺失/冲突，以及输出后的部分错误。模型服务层也有 native Anthropic 与 Chat fallback 各自更深的观测回归。用例使用 mock 响应，未触达外部提供方。
