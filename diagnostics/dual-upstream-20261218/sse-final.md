# SSE 读取、取消与转发复验

从本地 e56d231b93 继续核对冻结 N bf5be384a8。以 `git diff --no-ext-diff --no-renames --binary --abbrev=10 SHA^1 SHA --` 输出的原始字节复算 SHA-256，三项均匹配 RESOLUTIONS.json。以下为摘要前 12 位。

| 来源 | 摘要 | 实现与边界 |
| --- | --- | --- |
| 04f5c20d79 | 013ece83a775 | e56d231b93 先将十处独立读循环改为共享读取泵。本次将 Anthropic 原生转换、Responses 异步与透传接入同一个泛型泵。保留本地逐帧确认和队列字节限制，Responses 正常路径仍在处理完成后释放预算，扫描异常继续走原有失败分类。无计时器的同步读取不增加 goroutine。 |
| 9a1432a328 | eecf1ddf6ed7 | 只有需要按读间隔判断超时的路径记录时间。扫描器初始缓冲容量不超过配置行上限。同步读取持有租约，切换到异步模式后将缓冲交给生产者，在生产者退出后归还。保留本地有界分隔器、兼容流读取看门狗、客户端断开后读取结算用量及首输出确认。 |
| 1546c0c18e | 8c25f8d8f08f | gateway_upstream_response.go 对普通 delta 使用 sseEventNeedsJSONParse，非必要时直接转发。gateway_anthropic_passthrough.go、Chat 与 Responses 桥接、原生 Anthropic Chat 和 Messages 使用 reverseToolNamesIfPresentString。涉及用量、模型还原、空增量保活和终止事件时保留相应解析。 |

## 验收证据

- focus-347.log 中 service 854 个顶层测试通过，83.152s，范围为 e56d231b93 的第一批迁移。unit-proof-163.log 的 TestReverseToolNamesStringMatchesBytes 验证字符串与字节实现等价。
- 主代理运行的 focus-355.log 记录 service 1189 个顶层测试通过，109.519s。TestSSECompatReaderTransfersLeaseOnlyForTimedReads 覆盖同步与异步的缓冲归属，TestOpenAIStreamReaderRecoversPanic 覆盖普通与首输出保护路径。TestHandleStreamingResponse_FastPathForwardsDeltaBytesVerbatim 和 TestSSEEventNeedsJSONParse 均通过。该测试启动后又将七个文件中手动借用缓冲的代码改为 newPooledSSEScanner，最终状态需要后续复验。
- 本地静态检查 `git diff --check -- backend/internal/application/service` 无输出。未运行生产负载压测。

focus-355.log 的 handler 另通过 43 项，26.177s。c4f3d21caa 的 go test -tags=unit -p 1 ./... 完整运行退出 0，见 unit-357.log。make-test-backend-356.log 的 errcheck 报告回归测试未处理 Close 返回值，已在 b2a310526a 修正。
