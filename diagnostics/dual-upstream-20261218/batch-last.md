# 六条汇总来源的增量复核

以第二上游冻结点 `bf5be384a8` 为准。下表中的摘要取自 [早期审查](early-check.md) 和 [交叉审查](cross-2.md) 的第一父净差异 SHA-256。只记录可定位的实现及证据。

| 来源与摘要 | 已有行为、本轮增补及边界 |
| --- | --- |
| 4598f5701f · 06cbd624abd4 | 本地已有倍率快照、受理确认和计数限长。补全鉴权失效代次隔离，覆盖内存、Redis 和 singleflight。旧请求可收到读到的旧费率，失效后的请求独立读取。新增 httpbody.ReadAllLimited，对钉钉、微信、Gemini OAuth、验证码、Claude 用量等非流式响应限长，价格目录上限 32 MiB、摘要 4 KiB，账号探测的错误体超限仍保留状态码处理。既有批图错误摘要、审核及模型清单继续使用本地独立上限。 |
| 9ebd929ab9 · 40ed1635d62d | 本地服务原有按到期时间比对的数据库修改租约。新增真实 PostgreSQL 测试 TestGeminiCachedContentPatchBillsOnlyNewStorageAcrossInstances，两个仓储和服务实例争用同一记录，持锁和释放后的旧基线均被拒绝，重读后两次续期各计 1000 token-hours。integration-full-380.log 显示该测试 PASS 0.03s，仓储包 4.724s。它验证租约与增量计算，未发送外部 Gemini 请求。 |
| 46e6c44ddf · 021bbc56ef57 | 原有按目标调度及多代理并发。补上进程内多个网关实例共享的实际请求预算，HTTP、WS 和代理路径均在原 15 秒超时内等待。gateway.codex_simulation.probe_concurrency 默认 64，范围 1 至 128。连续两次 429 后并发减半并冷却，成功后逐步恢复。不同进程不共享计数。批写指纹、失败回滚和重叠生产者属独立结算验收。 |
| 51afa4a132 · 3c854dcf577e | 更正 cross-2.md 的中间版本结论，冻结 N 已恢复五个用户槽位等待用例。本地 WebSocket 在 openai_gateway_websocket.go 经 acquireUserSlotWithWaitTimeout 和 OpenAIWSClientAdmissionContext 保留优先级及取消释放。已有即时、等待成功、超时、取消与密钥释放，新增满队列拒绝和兼容错误映射测试。代理变动为按名称或主机搜索，两个列表入口均通过 filteredProxyQuery，ProxySelector、ProxiesPage 普通及批量查询均去空格。unit-proof-163.log 的 TestProxyRepoSearchByNameOrHostSQL 和五项 TestUserRepositoryGetLatestUsedAt 用例通过，后者覆盖 LATERAL 查询、无结果、空输入、复用和错误传播。 |
| 6cfc422529 · 1e3c0c385202 | Exa 原已存在。focus-288.log 中 Exa 名称、请求、默认条数、HTTP 失败、管理器构建和配置验收六项通过。unit-proof-163.log 中 TestForwardAsAnthropic_WebSearchRequestsSources、无工具不请求、错误来源保留终态、Responses 事件和完整响应转 Anthropic 及 TestWebSearchSourcesEntryRules 六项通过。来源的 71 个新增 Go 测试名称在本地均可定位，名称一致本身不代表执行通过。 |
| 93e66aaeec · e65fffadcc5b | focus-360.log 中 ratelimit_bedrock_upstream_regression_test.go 的 15 项通过，含账号封禁整句匹配、防回显误伤、配置优先、模型映射冷却、无模型回退、冷却禁用、过滤错误与流中断用量。分组倍率另见 [仓储审查](rate-sync-proof.md)。本地 Gemini 租户隔离、首个用户轮次、超大整数分别见 gemini_content_session_test.go，RPM 跨组见 billing_cache_service_rpm_test.go，未用上游定价覆盖本地目录。 |

## 专项执行

- 本地 e1da4ccc8a 与 f9cb339380。focus-381.log 捕获旧测试要求默认同时发出 128 次请求，实际新默认 64 次。该断言失败后阻塞拨号还占用容量，导致后续关闭验证超时。修正后独立追踪执行中的目标，防止清空观察列表时提前归还执行名额。focus-383.log 的 TestAutomaticCodexTurnStateSweepRunsTargetsAndAccountRouteAttemptsInParallel 和 TestAutomaticCodexTurnStateShutdownWaitsForInFlightProbes 均通过，清表重建期间保持 32 个活跃目标及 64 个实际请求上限。
- focus-383.log 中 TestAuthLateLookupCannotRefillAfterPriceChange、TestMapCompatClientError、四项 TestCodexProbe、TestPricingRefreshLimitPreservesWorkingCatalog、TestSlogBridgeRequestFieldsAndLevel、TestDingTalkRejectsTruncatedOrOversizedPayload 以及七项 TestAcquireUserSlotWithWait 均通过。此次定向运行 service 5.486s、apicompat 0.051s、config 0.025s、httpbody 0.004s、logger 0.005s、handler 0.300s、repository 0.128s。
- 93e66aaeec 已有同类回归包括 TestBufferedCallContent、TestCodexAgentContextGateCoversStandaloneOutputs、TestAnthropicCompatUpstreamObservation、TestNativeAnthropicResponseObservationReachesUsage、TestKimiQuotaPreservesUnknownAndReplacesMissingWindows 和 TestForward_PerTurnControlMessageOutputConfig。差异核对发现 SSE 事件名与载荷类型冲突、转义字段可能漏过用量解析。本轮仅允许类型匹配的增量、心跳和停止事件使用快速转发，补 TestSyncConservativeSSEFastPath。Hydrogen 仅增加 TestGeminiHydrogenPricingAndDiscovery 核对普通及优先级价卡、模型发现与三种模型名称写法，不改本地价目。

按 `git diff 6cfc422529^ 6cfc422529 -- "*test.go"` 提取新增测试名，对照日志的顶层通过行，按以下次序去重后 71 项全部命中。括号为各日志首次命中数，文件后缀均为 .log。

unit-proof-163（35）、focus-288（6）、focus-308（2）、focus-342（12）、focus-355（1）、focus-360（5）、account-sampling-1（2）、stream-more-3（3）、admin-more-go（2）、fields-245（1）、compat-239（1）、integration-full-386（1）。最后单独确认的 TestOpsRepositoryGetOpenAITokenStats_WeightsRateByDuration 在 integration-full-386.log 中通过，用时 0.11s。计数反映历次验收覆盖，当前树仍以最终全量验证为准。

focus-388.log 中 service 通过，用时 0.941s。TestSyncConservativeSSEFastPath、TestSSEEventNeedsJSONParse、TestGeminiHydrogenPricingAndDiscovery、九个 TestGenerateGeminiContentSessionHash、两项 TestNativeAnthropicResponseObservation、TestAnthropicCompatUpstreamObservation、TestKimiQuotaPreservesUnknownAndReplacesMissingWindows、TestForward_PerTurnControlMessageOutputConfig 和三个 TestPricingStartup 均有通过行。focus-389.log 中 TestBufferedCallContent 和 TestCodexAgentContextGateCoversStandaloneOutputs 通过。另补 HTML 禁缓存头初始值和覆盖旧值测试，覆盖 CDN 旧值时使用 Go 规范化后的键名。

unit-393.log 中同组 RPM 覆盖生效且无需回源、HTML 默认及替换旧 CDN 缓存头通过。批量扣费事务见 billing-last.md。
