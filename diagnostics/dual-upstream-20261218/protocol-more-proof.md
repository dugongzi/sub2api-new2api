# 协议字段和并行工具复核

基线 a92386c3d2，backend 下运行以下命令。focus-279.log 共 128 个顶层 PASS，service 5.470s、apicompat 0.036s。未连接真实供应商。

```sh
go test -p 1 -tags=unit -count=1 -v ./internal/application/service ./internal/shared/apicompat -run 'WebSearch|MidConversation|StrictFalse|SealedCall|SealedFunction|GeminiParallelTool|Gemini.*ResponseFormat|CodeAssistKeepsResponseSchemaBytes|Gemini.*ToolCall|Gemini.*TrailingParts'
```

- aa5a020bd1、30152d1b16 验证按工具声明请求来源、流式和普通结果返回来源、open_page 仅完成时返回单页，异常 URL 不丢事件，未完成调用不输出块。
- d085bb1a37 通过 ResponseFormatJsonSchemaDefaultsStrictFalse 和 StrictFalseIsSerialized，缺省值在转换时显式保留。
- 4584dcb392 本地 BufferedResponseAccumulator 收集并在后到的 done 项更新函数调用元数据。TestSealedCallMetadataSurvivesEmptyTerminalAndLateDone 通过。
- 6c79fdfc7a 验证中途 system 消息映射到 developer。
- 5846bfbbfa 的 ApplyGeminiChatResponseFormat、ForwardsResponseFormat、ResponseFormatSkippedWithTools 及 CodeAssistKeepsResponseSchemaBytes 全部通过。
- b0d60a8c86、27a61be4c9 的 GeminiParallelToolStreams、GeminiToolCallBoundary、GeminiToolCallArgsJSON 覆盖同名并行、无 ID 分片、增量与终态快照。断言重复快照只输出一次，独立调用保留各自参数。

## Antigravity

- 44db3dd72b 在 866c04da25 补齐并行工具图像测试，backend 下 go test -p 1 -tags=unit -count=1 -v ./internal/application/service -run ToolResultImages 通过，0.076s。函数响应连续，图片保留次序并进入独立用户消息。
- 3cdfcc486a 在 backend 执行下列命令，quota-283.log 207 个顶层 PASS，service 36.652s、shared/antigravity 0.057s。quota-282.log 首次测试发现本地利用率为浮点数、旧的 429 测试期望两个端点，已按转发规则调整。

```sh
go test -p 1 -tags=unit -count=1 -v ./internal/application/service ./internal/shared/antigravity -run 'FetchQuota|Antigravity|CompatHTTPError|CommittedNoContent|ForwardedCommentFrames|GeminiStreamingResponse|FetchAvailableModelsFromURL|RetrieveUserQuotaSummaryFromURL'
```

- 7ded9ffb46 模型额度和分组窗口绑定转发端点，覆盖 Pro、Ultra、免费及环境覆盖，daily 失败不回退生产端点。735bcb0573 验证 JavaScript SDK 保留注释帧分隔，Go 和 Python SDK 过滤不兼容注释。
- e7a556ff53、747d228a21、26b68da5c5 和 e0328a62ac 的裸 429 在同一次请求只冷却首个账号，其他请求仍生效。有明确原因或重置时间的 429 仍逐账号处理。
- cecfb71260 验证保活前空流可切换，发保活后无内容则按观测归属释放粘性。90aa329adb 验证思考开始后的 invalid-output 终止流。
- 78a96a6a6d 验证 TestAntigravityUsage_AuthenticationStatus。保留本地更严格的恢复依据，单次查询成功也不清除已记录的刷新凭证错误。
- 4191f70218 的 AccountUsageCell 与 useAccountTablePresentation 共用 antigravityQuotaDisplay.getAntigravityTier。43b745805f 的 pnpm --dir frontend exec vitest run --maxWorkers=3 通过 643 文件 4485 项，含 AccountUsageCell 的 72 项。make test-frontend 350 passed，pnpm run build 用时 2m 2s。

## 渠道定价、趋势和目录

- 2dc87a8249 本地迁移 399 对应上游 305。仓储、管理接口、表单双向传递 inherit_catalog_image_prices，旧配置维持原空值行为。TestChannelImagePriceOverrides_DefaultKeepsLegacyContract、IntervalHonorsOptIn、PricingOverrideFile 的合并、未设与热加载及 PricingDeriveLongContextFromCatalog_OptIn 全部通过。前端 channelFormCodec 12 项含显式零价。
- 5a1d39d2c3 的 TestGPT63FrozenPricesAcrossSourcesAndContextBoundary、HealthcareAliasIdentity、IdentityEffortSamplingAndNoUltrafast、PricingAcrossTiersCacheTTLAndLongContext 均通过，白名单 24 项、openCodeConfigResolver 8 项通过。
- 上述后端使用 a5565e3eea 叠加 Gemini 生命周期测试，在 backend 执行 go test -p 1 -tags=unit ./internal/application/service -run 'GeminiCachedContent|ChannelImagePrice|GPT63|PricingOverrideFile|DeepSeekOverridePrices|PricingDeriveLongContext|ListPlazaGroups' -count=1 -v，life-285.log 48 PASS，5.823s。
- 208c900a53 的 DashboardPage 6 项覆盖实际费用切换。3cdfcc486a 叠加缓存归属测试，在 backend 运行 go test -p 1 -tags=unit ./internal/transport/http/handler ./internal/transport/http/handler/admin ./internal/infrastructure/repository -run 'GeminiCachedContent|GetUserUsageTrend_UsesCache|UserTrendMetricRanksBeforeLimit' -count=1 -v。gem-284.log 中管理端 0.060s、仓储 0.054s。实际费用独立缓存，未知维度回落 token，先按维度排序再限制条数。
- 0c7ccc317d 的 TestPlazaDeepSeekOfficialTimePricing、TestPlazaEstimateCacheAndTimeRates 见 unit-proof-163.log。前端 PlazaModelPricingTable 44 项覆盖峰谷分列、时间窗和倍率。上述全部前端测试来自 front-281.log。
