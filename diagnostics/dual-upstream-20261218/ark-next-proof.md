# 方舟媒体协议、归属和结算复核

N 冻结于 bf5be384a8，本地基准 ef7262cff1。每条来源以 `git diff --no-ext-diff --no-renames --binary --abbrev=10 <sha>^1 <sha> --` 原始字节计算 SHA-256，均匹配 RESOLUTIONS.json，表中显示前 12 位。生产路径本批无修改，补文档和一项候选测试。

| N 来源 | 摘要 | 复核结果 |
| --- | --- | --- |
| 99f978f22f | f55c65b884c9 | 图片生成和编辑、视频提交和查询经 mediaprotocol 驱动。TestNativeMediaThroughGateway 以及 TestForwardMultimodalMediaImageSSE 系列验证 JSON、流式意图、及时刷新、断连后读取用量、拒绝未计价交付。TestMultimodalStreamHeartbeatDuringUpstreamGaps 覆盖保活。 |
| a2a10bc194 | 69634f4b3516 | ark.go、protocol.go 与冻结 N 逐行相同。适配层保持本地 service，协议校验测试和既有 lint 通过。 |
| 405cc708f7 | e240d3029299 | 原生任务保留模型映射与引用角色。TestArkNativeVideoTaskThroughMultimodalOwner 验证网关 ID 替换、冻结绑定、运行状态与完成交付。TestResolveMultimodalVideoTaskOwnerChecksAllAuthority 验证用户、Key、组和账号。保留本站 OpenAI 与复合分组的 Seedance 分流，其他非多模态分组沿用本地 403。 |
| 9f32b5ca17 | eaf9bc96775b | TestMultimodalVideoTokenSettlementRatio、TestMultimodalVideoTokenCaptureUsesReportedTokens 验证用量比例、封顶、缺失用量和日志输出费用。TestArkVideoTokenPriceUsesChannelOutputRate 已验证渠道输出单价、预估量和实际用量。 |
| 0a12c6c559 | 28532a937ca0 | TestArkNativeVideoTaskCancelSettlesBeforeDelete 验证排队取消、重复取消、运行中 409、成功后先结算和失败处理。TestReproP1_8_ReleasedHoldRejectsContentDelivery 阻止退款后交付。删除和结算顺序已有证据。 |
| e4ab787f22 | 3fbd20159ad5 | api_key_auth.go 中原生任务查询和取消使用独立的已有任务准入判断。TestNativeVideoOwnerRequest 覆盖 4 个前缀和 GET、DELETE、POST 以及缺少任务 ID 的情形。归属在业务层另验。 |
| b320a6d1b7 | eeef1e2a65c0 | openai_gateway_usage_costs.go 中 calculateOpenAIVideoCost 在多模态渠道 token 价格下分流到 calculateMultimodalVideoTokenCost，按请求计价另有分支。直接渠道单价测试已通过，未配置模型价格时返回错误。 |
| d4cbe1beb7 | 610881fe46d4 | docs/MEDIA_API.md 与 N 的区别仅为本地章节锚点。中文首页补回示例入口，目录和 .gitignore 中已有对应记录。 |
| 95c9edfd22 | 19ad67b66e46 | docs/CUSTOM_MODELS_AND_MEDIA.md 记录本地分组分流、请求参数、归属、结算顺序和 token 估算。docs/REQUEST_LIFECYCLES.md 及调用示例已有对应说明。 |

## 证据边界

- 本地 7390b662fd 的 backend 目录执行 `go test -tags=unit -p 2 -count=1 -v ./...`，unit-proof-163.log 退出 0。逐一检查上述 N 差异涉及的测试文件在冻结末态的 39 个顶层用例，38 个同名通过。另一个 TestIsArkVideoTaskOwnerRequest 对应本地 TestNativeVideoOwnerRequest，核对实现与路由矩阵后确认通过。
- `git diff --stat 7390b662fd ef7262cff1 -- backend/internal/application/service/multimodal* backend/internal/application/service/video_balance* backend/internal/application/service/openai_gateway_usage_costs.go backend/internal/transport/http/handler/multimodal_media.go backend/internal/transport/http/server/middleware/api_key_auth*.go backend/internal/transport/http/server/routes/gateway.go backend/internal/transport/http/server/routes/ark_native* backend/internal/modules/mediaprotocol` 无输出。冻结 N 的 ark.go、ark_native.go、protocol.go 及两个协议测试文件与本地逐行相同。中间版本 899a8c205c 的 unit-258.log 中 service 327.018s、mediaprotocol cached、handler 85.449s、middleware 0.190s、routes 8.424s 均为 ok。8d57c1dcf6 的 make-test-backend-254.log 报告 0 issues。
- 本轮执行 `bash ./tools/check-docs.sh` 返回 Documentation checks passed.，git diff --check 未报错。未连接厂商或运行真实付费示例。
- 新增 TestArkVideoTokenPriceUsesChannelOutputRate 验证预估、上报 token 单价与未配置价格。Docker 中断导致 ark-next-1.log 出现 unexpected EOF，ark-next-2.log 无法连接 Docker API。恢复后使用 ef7262cff1 的 backend 快照叠加 multimodal_ark_cancel_test.go，在 backend 执行以下命令，ark-next-3.log 退出 0，63 个顶层 PASS。mediaprotocol 0.004s、service 0.796s、handler 0.094s、middleware 0.050s、routes 0.079s。TestAPIKeyAuthMultimodalVideoReadsAfterFullBalanceReservation 与 TestArkVideoTokenPriceUsesChannelOutputRate 均 PASS。

```sh
GOMAXPROCS=2 go test -tags=unit -p 1 -count=1 -v ./internal/modules/mediaprotocol ./internal/application/service ./internal/transport/http/handler ./internal/transport/http/server/middleware ./internal/transport/http/server/routes -run 'Ark|Multimodal|NativeMedia|VideoBalanceHold|VideoTask|NativeTask|ReproP1_|NormalizeInboundEndpoint|DeriveUpstreamEndpoint|MediaStream|VideoOwner'
```
