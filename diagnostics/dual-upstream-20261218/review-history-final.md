# 历史来源后端核对

冻结上游 bf5be384a8，本地基线 14dff12661。每行列出已有本地实现或修复前基线。本次未提交。大型合并的证据限定到已检查的文件和行为，不代表每个源提交的所有能力已验收。

| 来源 | 本地 SHA | 实现、专项验证及边界 |
| --- | --- | --- |
| 2d942457c6 | 826bd3efef | OAuth 请求压缩回退、ChatGPT 图像发送前检查及主体一致性已在本地实现。专项匹配 OAuthCompression、ChatGPTAppImages 和 RequestCurrentCheck。未联调桌面设备证明、真实图片请求及传输指纹。 |
| b1e93ec1c8 | cbe0418fc8 | 本地已有 Gemini 重试时间、代理回退、工具模式及消息兼容处理。专项匹配 GeminiRetry、ProxyFallback 及 ToolSchema。源涉及 47 个后端文件，本轮未逐条验证账号、配额、设置、前端或仓储语义。 |
| 641b484f58 | 3232546931、14dff12661 | 本次补充嵌套 response.error 的 message、type 和 param 回退，保留顶层优先及已有 code 提取。确定性 400 响应新增断言并通过。未回退 go.mod 依赖版本。 |
| 570e181a1b | 7cac83ab67、2d9834e652 | 流式工具名称还原、审核队列和粘性绑定有本地适配，专项匹配 ToolNameStreamRestorer、LazyQueue 及 GatewayService_BindStickySession。未重跑全部管理代理、渠道统计及部署配置。 |
| 9494105c7e | 8e9d57b3c6、14dff12661 | 源为中间回退，冻结 N 的 application/update/update_service.go 和本地 update_service.go 均要求 checksums.txt。保持校验，不重放该回退。仅静态核对，未执行升级。 |
| fa392150a3 | 37700ef7fa、cf6ba5aadc、fe4a418bde | 共享协议转换已有终态和工具参数处理，专项匹配 ChatBridgeTerminal、ResponsesInputItem。未对全量网关重试、Antigravity 配额和媒体审核做端到端验证。 |
| 1e5c349a56 | 8ff23c6a80、907712e6d7 | 仅涉及 UsageStatsCards 和 channelCreationWizard 前端测试，源无后端 diff。未修改前端或运行该两项测试。 |
| e73e93c4c9 | 9634859490、e7083aae27、d21db27a65 | 本次补齐流式及非流式失败响应中重复或转义的 misalignment 删除、已过期额度卡回退、Vertex 参数长度和原有 anyOf 保留。专项匹配 SafetyReview、ManualReset、ResetCredit、ToolSchema、GeminiCompatForward 及 GeminiChatCompletions。仅检查所列协议分支，未覆盖全部 WS、搜索提供商与调度缓存。 |
| 2571751d1a | c9fde89e18、14dff12661 | 本次补充 Vertex propertyNames 同名属性断言与 Redis MSET 键隔离。TestPrefixHookMSetOnlyPrefixesKeys 验证字符串键、字节键、幂等和原值保留。仓储测试仅编译通过，运行交由统一集成验收。 |

## 独立快照验收

使用 Go 1.27.5，在 14dff12661 的 backend 快照中覆盖本轮 12 个 Go 文件。

```sh
go test -p 1 -tags=unit ./internal/application/service ./internal/shared/apicompat -run 'ResetCredit|ManualReset|SafetyReview|UpstreamClientError|Deterministic400|ToolSchema|GeminiCompatForward|GeminiChatCompletions|OAuthCompression|ImageRequestIdentity|ServerSideSearch|ChatGPTAppImages|RequestCurrentCheck|ChatBridgeTerminal|ResponsesInputItem|ToolNameStreamRestorer|LazyQueue|FailedEvent|ResetCredit|GeminiRetry|ProxyFallback|GatewayService_BindStickySession' -count=1
go test -c -p 1 -tags=integration -o /tmp/repository.test ./internal/infrastructure/repository
```

首条命令返回 service 1.167s、apicompat 0.043s，两包均为 ok。第二条命令退出码为 0，未启动数据库。改动文件的 git diff --check 通过。
