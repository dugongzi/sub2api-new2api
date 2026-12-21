# Claude 账号连接测试

以冻结 N `bf5be384a8` 为终态。以下两项均已复算 `git diff --no-ext-diff --no-renames --binary --abbrev=10 <sha>^1 <sha> --` 的 SHA-256 并与机器台账核对。

| N 来源 | 净差异 SHA-256 | 本地实现与证据 |
| --- | --- | --- |
| 734b922bd8 | 94888908b8565c9a54a889189a3dbdaab3bfd5a15668565a065cf12f31102548 | `fa1d5a1c54` 在 `backend/internal/shared/claude/constants.go` 将默认探测模型设为 `claude-sonnet-4-6`，与冻结终态一致。`account_test_service.go` 在未指定模型时读取该常量。`unit-proof-149.log` 第 68496 行记录 `TestDefaultModelsKeepActiveTestSelection` 通过，第 68502 行为包级通过。 |
| 75290a9f26 | b71c267c187706e88e566b0c48e8bbf11b92c8ffe82ea5eec973b2b12d2eca7f | 在 `backend/internal/application/service/account_test_service.go` 的 Claude 流式请求与 Bedrock 非流式请求调用 `claude.RejectsTemperature`。拒绝该字段的模型省略 temperature，其他模型保留 1。Bedrock 使用解析后的模型 ID。保留本地官方 API Key 最小探测路径。共享判断与两份测试在调整包名后与冻结终态逐字节一致。 |

## 专项验证

在 Go 1.27.5 容器中对本次三个 Go 文件运行 `gofmt -l` 无输出。以下命令在 backend 目录执行，覆盖请求体构造，未访问供应商。

```sh
go test -tags=unit -p 1 -count=1 -v ./internal/shared/claude ./internal/application/service -run 'RejectsTemperature|CreateTestPayload_Temperature|BuildBedrockTestPayload_Temperature|ClaudeAccountTest'
```

`account-sampling-1.log` 记录退出码 0 对应的 7 项顶层测试通过，含官方 API Key、第三方中转、OAuth、请求头覆盖与三项温度参数测试。包级结果为 `ok internal/shared/claude 0.005s` 和 `ok internal/application/service 0.294s`。
