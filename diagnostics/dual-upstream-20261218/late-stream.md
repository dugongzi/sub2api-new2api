# 第二上游的流式、转换和计量复核

与 [首轮核对](late-check.md) 及 [回退和拒答验证](late-final.md) 合看。冻结 N 为 `bf5be384a8`，本地合并前为 `c0c7121fcda`。表中净差异摘要取自首轮记录，仅说明本轮验证范围。

| 来源与摘要 | 既有行为和本轮处理 | 验证 |
| --- | --- | --- |
| 448a64f3ba · 7a5174c362de | 基线已有 Anthropic 工具配对。相邻同角色的消息改为逐项解码、按连续区段一次合并，避免每增加一项就重编前面所有内容。参数不完整的工具不再产生空消息，保留其他工具与普通文本。 | `focus-383.log` 中 `TestAnthropicPairing_` 十项通过，包括 128 个并行工具逆序结果、先返回后调用、重复结果及损坏参数。未据此推算线上性能。 |
| b99f3c4fba · 5d98d8ece381 | 本轮已有 `d9385d9aa0` 按提交余额和八位小数的实际扣款还原通知前余额。增加 0.000000014 向下取整至 0.00000001 的精确断言，未改变本地货币及价格。 | `focus-383.log` 中 `TestResolveBalanceTransition_` 全过，包括向上取整、恰好抵达阈值、充值再穿越和无提交快照回退。这里验证通知边界，数据库提交由集成测试单独覆盖。 |
| 353b840954 · 0bcfe8333ebe | 本轮 `a2d794dfbb` 已将流空闲计时限定在上游读操作。慢下游刷新 1.2 秒时，上游读取超时阈值为 1 秒，仍须保留输出用量 3 与 DONE。 | `focus-383.log` 中 `TestRawChatIdleSlowDownstreamKeepsFinalUsage` 1.20s 通过，`TestChatIdleStalledUpstream` 的 before、after、terminal、responses、messages 各 1.00s 通过。首输出前可切换，首输出后中断不伪造终态，两条桥接路径在中断时仍保留用量。 |
| 353b840954 · 0bcfe8333ebe | 本轮 `76355b67be` 加入可缓存的开发者前缀。本次修复 GPT 6.2 和 6.3 混合图文消息，将图片移入独立用户消息，保留开发者文本及调用方指令，拆分时避免重复使用消息 ID。 | `focus-383.log` 中 `TestCacheableDeveloperPrefixSeparatesImageInput` 和 `TestCacheableDeveloperPrefixKeepsConfigurationOrderAndContinuation` 通过，配置项保持在前，续接不重复加默认指令。 |

在 backend 下可复跑相同子集。主线合并执行的 `focus-383.log` 中 service 为 5.486s，apicompat 为 0.051s。

```sh
go test -tags=unit -count=1 ./internal/application/service ./internal/shared/apicompat -run 'RawChatIdle|ChatIdleStalled|CacheableDeveloperPrefix|ResolveBalanceTransition|AnthropicPairing|OAuthGPT62And63|ResponsesCacheableCodexDefaults|CodexOAuthPreservesDeveloperPrefix|ResponsesToAnthropic|OAuthSplitsMixed'
```

## 448a64f3ba 补充复核

- 站点标题和图标替换在基线已存在。此次 `3874fc4a9a` 将标题、图标、预加载链接和 SEO 更新移到序列化设置注入之前，避免修改设置中自带的 HTML。有效设置只解析一次，单字段类型错误不阻断其他独立字段。保留本地 URL 校验及 CSP nonce。`embed-387.log` 中 webassets 0.243s 通过，包含 `TestInjectSiteBrandingPartialSettings` 和 `TestFrontendServer_InjectBrandingKeepsTemplateAndSettings`。在已构建前端 dist 的 backend 下可用 `go test -tags=embed -count=1 ./internal/transport/webassets` 验证。
- `8c2464bffb` 在 Responses 转 Chat 时改用字符串构建器累积多段文本与拒答，引用偏移按 Unicode 码点计数。双向 SSE 使用公共 JSON 序列化，输出与事件结构逐字节比对，嵌套 JSON 非法时不输出帧。`focus-389.log` 中 `go test -tags=unit -count=1 ./internal/shared/apicompat` 0.456s 通过，包括 `TestConvertedSSEMatchesEventJSON`、`TestConvertedSSEInvalidNestedJSONProducesNoFrame`、`TestChatToResponsesEmptyAndMixedRoles` 和 `TestResponsesToChatCompletions_MultipartTextAndCitations`。
- `f9cb339380` 增加负载选取行为测试。`focus-388.log` 中 service 0.941s 通过，`TestGatewayLoadSelection` 三项分别核对排除已失败粘性账号、保留满载候选进入等待、会话拒绝先释放并发槽再绑定新账号。调度继续使用本地实现，未复制上游的排序迭代器或宣称两者性能相同。复跑命令为 `go test -tags=unit -count=1 ./internal/application/service -run 'GatewayLoadSelection'`。
- `cf3ec87cd7` 补充 V2 混合候选页同时检查窗口费用及 RPM 的测试。设置两个分别超限的 OAuth 账号，要求保留合规 Setup Token 与 API Key 且 RPM 预取排除 API Key。该项独立执行 `go test -tags=unit -count=1 ./internal/application/service -run 'TestGatewayCandidatePageChecksBothLimits'`，不计入上面三项的结果。

unit-393.log 中 TestGatewayCandidatePageChecksBothLimits 和三项 GatewayLoadSelection 通过，service 定向 0.349s。
