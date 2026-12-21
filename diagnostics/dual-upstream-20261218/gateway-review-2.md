# 网关解析与输入清理复验

本地 c6efab3995。历史 unit-proof-163.log 来自 7390b662fd 的 go test -tags=unit -p 2 -count=1 -v ./...。按用例和当前实现逐项比对。

- d91900a526、844459e785、8d962ba494。Chat Completions 与 Responses 的 handler 先调用 gjson.ValidBytes，再调用 ParseGatewayRequestValidated。TestParseGatewayRequestValidatedMatchesValidatedParse、TestParseGatewayRequestValidatedMatchesValidatingPath、TestImageGenerationIntentValidatedMatchesValidatedVariant、TestOpenAIToolSchemaRegexPrefilter 均通过。
- 0c571e9e27、09840b8027。0dd6419166 的 gateway_request_fields.go 遍历根字段，gateway_request_scan_benchmark_test.go 的 write 函数显式处理 Builder 返回值。TestParseGatewayRequestMatchesLegacy、Randomized 及 FuzzParseGatewayRequestMatchesLegacy 种子均通过。
- cd13a9ebaf。1384db6a05 的 InputItemTypes 对少量类型线性去重，超过阈值建立 seenSet。TestOpenAIRequestBodyIndexInputItemTypesManyDistinct 通过，0.09s。
- 203de719c3。c6efab3995 按原始输入项清理内部元数据，避免每个条目重写完整请求。focus-316.log 的 TestOAuthInputInternalMetadataLargeHistory、PreservesRawContent 和 UnchangedHistory 通过。BenchmarkOAuthInputInternalMetadataHistory 使用 -benchtime=1x -benchmem 跑 1、32、128 项，未作统计性性能承诺。
- 1546c0c18e。dcb14a4328 在 gateway_upstream_response.go 对转发事件使用快速路径。TestSSEEventNeedsJSONParse、TestHandleStreamingResponse_FastPathForwardsDeltaBytesVerbatim、TestReverseToolNamesStringMatchesBytes 均通过。保留对其他协议路径的复核。
- 71ef577054、a8481f0dec、ade20f4e47、64113ee7ba 仍需核对工具数组遍历、基准测试、零拷贝及跨链路复用范围。未凭单个协议通过关闭整组。

## 补充验收

71ef577054、a8481f0dec。c8f4725d96 移植请求 JSON 等价测试和基准，工具和消息改用遍历，按需生成诊断。focus-321.log 的 TestRequestJSONHelpersMatchLegacy、TestToolHelpersMatchLegacy、TestClaudeMimicDebugLineIsLazyAndMatchesEager、TestSyncBillingHeaderVersionMatchesLegacy、随机缓存控制等价测试均通过。
