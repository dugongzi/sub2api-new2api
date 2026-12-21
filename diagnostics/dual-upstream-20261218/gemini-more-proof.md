# Gemini 显式缓存、Vertex 与 Carbon 补验

本地 3cdfcc486a，对照冻结 N bf5be384a8。逐条核验 `git diff --no-ext-diff --no-renames --binary --abbrev=10 <sha>^1 <sha> --` 的字节 SHA-256 与 RESOLUTIONS.json 一致，表中列前 12 位。生产逻辑本批未改动。历史测试对应具体检查点，新测试按当前快照另记。

## 缓存与计费

| 来源 | 摘要 | 适配与边界 |
| --- | --- | --- |
| b735da0b83 | 7d1abbc9f86e | 保留本站默认值。e8c35c19e9 在本地 269 至 271 迁移上增加容量限制。TestGeminiCachedContentConcurrentCapacity 对同一 Key 8 次并发创建，上限 2，仅 2 次成功，另一 Key 与到期后不受影响。 |
| 8356e95126 | 6576ed9fc271 | 保留本站默认值。TestGeminiCachedContentCreationStorageBounds 验证按获准有效期计算存储，关闭时返回零。TestGeminiCachedContentConfiguration 验证配置覆盖。与 N 的默认关闭不同。 |
| 506fcd7daf | 9ecc8ea73b92 | TestGeminiCacheStorageAliasAndExtension 对纯延期使用 200 万 token 小时、别名、1.5 倍、按次价 100，实际总价 9、实扣 13.5，不另收按次费。有输入时合计 10、实扣 15。缺失上游名回退请求模型。 |
| ad86982f8f | bb42d38db716 | 新建和编辑 Gemini 自定义地址账号，保存 explicit_cache_upstream 和 TTL 上限，关闭清除两字段。gcache-fe2.log 8 项筛选通过，另外 122 项未运行。full-front-255.log 覆盖 EditAccountModal 85 项与 geminiExplicitCache 5 项。 |
| 964d85c0d7 | 37d67c0e2cc5 | 五个路由注册在 gateway.go，创建后保存 Key、组、账号、模型和渠道快照，保存失败调用清理。新增 handler 测试覆盖直接与嵌套引用改写、跨 Key 和跨组、过期、模型不匹配、冲突引用、游标分页及隐藏供应商资源名。已有删除与更新租约冲突测试。 |
| b426408008 | b33dce4717a3 | docs/FEATURES.md 和 docs/REQUEST_LIFECYCLES.md 补服务入口、上游支持范围、存储计费、归属与变更租约，按本地默认值记录。 |
| 980790fd1e | f62e1586e56f | TestGeminiExplicitCacheBoundChannelRestriction 走实际排除集与 SelectAccountWithLoadAwareness，按请求名和上游映射名各验允许、拒绝。禁止时返回 ErrNoAvailableAccounts，不会改选另一个账号。handler 还核对最终账号 ID，不匹配时释放已取槽位。 |

本地沿用 gateway.gemini_cached_content.enabled=true、storage_billing_enabled=true、max_active_per_api_key=0 以及平铺的 gateway.gemini_cached_content_max_ttl_seconds=86400。N 末态两个开关均为 false，数量默认 100，TTL 使用嵌套键。保留差异不等于已采用上游默认部署策略。

## Vertex、模型能力与请求语义

| 来源 | 摘要 | 适配与验收 |
| --- | --- | --- |
| 16558e709c | 676dffdbe440 | TestVertexAPIHost 区分 global、us、eu 和普通区域。URL 测试同时核对 Gemini、Anthropic、缓存资源、批量任务及模型目录主机。 |
| b32ad6dfe1 | d2d5791022ed | TestAccountVertexLocationResolvesMultiRegionPerModel 和 TestBuildVertexGeminiAccountURLMultiRegion 覆盖模型支持矩阵、普通区域、显式映射和 global 回退。原生请求优先缓存实际区域，Chat 与 Messages 使用映射模型。模型列表按冻结末态与本地各自的 AI Studio GET 实现核对，未恢复中间版私有方法。 |
| 68071ddde1 | 86d56d566f06 | Vertex 上游倍率沿用后续 2d1c687ce0 的配置化实现，默认 1.1。TestConfiguredVertexCacheLocation 覆盖缓存实际区域，TestVertexAccountStatsOnlyScalesModelFile 验证统计独立计价。 |
| 2164ea4878 | e11a378aab74 | TestUpstreamPriceMultiplierSkipsConfiguredPricing、TestApplyUpstreamPriceFactor 和 TestUpstreamPriceMultiplierScalesTokenCostOnly 验证渠道、分组、按次及纯存储费用不加价。 |
| e9e4a1c38f | b098fe7f5404 | 创建校验 vertexLocationPattern，已绑定资源校验 Vertex 路径，两者复用 vertexAPIHost。TestBuildVertexGeminiURLRejectsInvalidLocation、TestGeminiCachedContentVertexURLsMultiRegion 及 TestAPIContracts 中两个 GET /api/v1/admin/settings 快照均通过，均含 cyber_policy_user_allowlist。 |
| d70a23f84b | 25a4abe74e54 | Carbon 默认目录、模型别名、回退计费、思考预算和档位优先级均有断言。shared/gemini/models.go 与冻结末态一致，HasFallbackModel 遍历 DefaultModels，目录测试含 models/gemini-4-carbon，CLI 模型测试亦包含 Carbon。前端 useModelWhitelist 24 项通过。 |
| 614da4fd7b | 9b6a5c67b73d | N 增加的 23 个顶层回归均在 unit-proof-163.log 中通过。核对 Vertex 流式与非流式输出、签名及回放、空流、结束原因、客户端断开与非 Vertex 路径。 |
| eace62207b | 5ee2a6928745 | 本地转换函数仍被正式代码和签名测试调用，无需按源删除仍在使用的私有入口。stream_transformer.go 未发现源中删除的闲置字段。签名与 lint 通过。 |
| 27b5e79545 | 38589747d4bc | gemini_upstream_transport_error_test.go 覆盖原生临时错误、持续错误、客户端取消、countTokens 估算，以及 Messages 和 Chat 路径的换号。六项本地测试通过。 |
| 7694f697a2 | 3743eafd3107 | 原生与 Chat 重试循环入口均无无效的 checkedPolicy 重置。原生缓存错误的条件清空保留，避免沿用上次策略。 |
| b6c21cd5e7 | be534c9f0e10 | TestGenerateGeminiContentSessionHash 系列 9 项通过，包含源新增 8 项。无显式缓存和 CLI 会话时按 Key、请求模型和首轮稳定内容生成粘性键。计费以 8d57f461ca 后的冻结末态为准。 |
| 8d57f461ca | 1f5955a93269 | 原生 handler 在异步任务前取得 ForceCacheBillingFor(account.ID)，与冻结末态一致。TestFailoverState_ForceCacheBillingFor 验证换号和回到原账号的区别。 |
| ce026a2cbf | 9712e314f367 | gemini_tool_call_boundary.go 按调用 ID 与参数表示方式区分分片、终态快照和独立原生调用。TestGeminiParallelToolStreams、TestGeminiToolCallBoundary、TestGeminiToolCallArgsJSON 均通过。 |

## 复现与证据范围

- backend 下 7390b662fd 的 `go test -tags=unit -p 2 -count=1 -v ./...` 退出 0，见 unit-proof-163.log。两个管理设置快照与对应契约测试从该提交起未变更。8d57c1dcf6 的 make-test-backend-254.log 为 0 issues。
- 本地 df509b46bc 叠加已提交为 c3052c9dbd 的定价实现，详见 [Gemini 定价复验](pricing-more-proof.md)。vertex-more-2.log 六包 787 个顶层 PASS，包含原生、Chat、Messages、缓存和 Vertex。c3052c9dbd 到本批基准的 Gemini、Vertex 所属应用文件及同名 handler 无变更。
- e8c35c19e9 的隔离数据库 `go test -tags=integration ./internal/infrastructure/repository -run GeminiCachedContentConcurrentCapacity -count=3 -v` 通过，0.519s。前端 8d57c1dcf6 完整源码运行 `pnpm --dir frontend exec vitest run --maxWorkers=4`，642 文件 4481 项通过，见 full-front-255.log。
- 3cdfcc486a 叠加 gemini_cached_content_binding_test.go，gem-284.log 的 TestGeminiCachedContentResolveBinding、TestGeminiCachedContentListPagination、TestGeminiCachedContentDeleteSharesPatchLease 均 PASS，handler 0.077s。可在 backend 下用 `go test -tags=unit ./internal/transport/http/handler -run GeminiCachedContent -count=1 -v` 复验。分页使用内存仓储，未调用真实供应商。
- a5565e3eea 叠加 gemini_cached_content_lifecycle_test.go 后，gofmt -l 无输出。life-285.log 的 service 48 项通过，耗时 5.823s，包含 TestGeminiCachedContentUpstreamLifecycle。使用内存 HTTP 记录器验证自定义地址账号开启前后、账号 TTL 上限、模型改写、实际存储量、同一账号创建与更新及删除、缺少 token 数时拒绝。单独复现可在 backend 执行 `go test -tags=unit ./internal/application/service -run GeminiCachedContentUpstreamLifecycle -count=1 -v`。本地未连接真实 Gemini 上游，也未将模拟结果作为真实云端验证。
