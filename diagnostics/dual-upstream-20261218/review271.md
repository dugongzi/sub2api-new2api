# 流式读取与模型广场

- 40e5d6b962 保留本地 SSE 分行上限和队列字节预算，Antigravity 兼容流接入共享读取器，Excel、原始 Chat 和图像读取路径复用缓冲。首次编译发现两个返回值不匹配，分开同步和异步缓冲所有权后，服务层 go test -tags=unit -run 'AntigravityCompat|SSEStreamPump|SSELinePump|SSEScannerLease|ChatCompletionsRaw|ExcelBPS|ImagesChatGPT' -count=1 通过 2.860s。其余原生转发路径待核对。
- 7fd3f9cbab 补上分组价格行健康指标。前端专项 5 文件 66 项通过，类型检查通过。后端沿用 b8a6f6c8e6，cb72ac7eb2 快照下 PlazaHealth|ModelPlaza 服务层、handler、迁移测试各通过 0.112s、0.034s、0.003s，隔离仓储集成 ModelPlazaHealth 通过 3.851s。未做多节点联调。
- 61dc2d3297 创建密钥支持并发限制，客户端 IP 使用鉴权接口 /keys/client-ip。APIKey|SSEStreamPump|SSELinePump|SSEScannerLease 在服务层、handler 和 routes 通过 14.165s、0.546s、0.073s。
- c97271b27a 密钥前端 pnpm.cmd exec vitest run src/features/keys --maxWorkers=4 通过 17 文件 136 项，类型检查及定向 ESLint 通过。未连接旧节点或真实客户端。
- 34ae65f6b3 服务层和 handler 的 go test -tags=unit -run 'Capacity|Overload|ReplayUnsafe' -count=1 首轮发现 Compact 过早期待最终错误、WS 客户端收到原始过载码。补齐分阶段断言和输出副本转换后分别通过 2.000s、12.621s，见 cap-70.log、cap-71.log。
