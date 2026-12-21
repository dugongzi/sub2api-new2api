# 原生压缩、用量与上游请求 ID 复验

2026-12-21。冻结 N 为 bf5be384a8，后端归档 ef7262cff1 叠加本轮的 openai_gateway_record_usage_test.go、usage_log_repo_integration_test.go。缓存基准另叠加 gateway_cache_control_paths_test.go。前端导出补丁见 61ae745e1e。逐项以 `git diff --no-ext-diff --no-renames --binary --abbrev=10 <sha>^1 <sha> --` 的字节输出核对 RESOLUTIONS.json，12 个 SHA-256 全部匹配，表中仅列前缀。

| 来源 | SHA-256 前缀 | 行为和本地证据 |
| --- | --- | --- |
| ad66dda9be | e0ffd26740b4e5 | TestUsageLogPersistentUpstreamFieldsPersistence 实测四条写入路径，分别有值和无值。新增 TestListWithFilters_NativeCompactionV2 实测 PostgreSQL 未筛选为两条、true 和 false 分别为一条且保留流式属性。管理员和用户筛选、聚合、缓存隔离与 WS 逐轮和故障转移标记通过。 |
| a584e02da2 | 1766b078494368 | 中英文 dashboard.ts 的 usage.nativeCompactionV2 为共享文案。UsageTable 和 UsageDetailDialog 测试覆盖标记有无，UsagePage 读取真实生成的工作簿核对 yes/no 列。 |
| ec6772fdbe | 7ff3a9a5be03b0 | UsageCleanupDialog 和 UsageCleanupPreview 确认不向清理接口发送压缩筛选，列表原有筛选保留。 |
| 6a3e093ea7 | 51e6e72b32b51a | handler 在异步写入前捕获请求标记。TestRecordCyberPolicyUsageLog_BillsRealUpstreamTokens 补流式拒绝记录带标记，NonStreamZeroTokensZeroCost 补非流式不带标记，原扣费断言保留。 |
| 0695957907 | 71cee23f959c6f | TestAPIContracts 的 GET /api/v1/usage (paginated) 与 stats 通过，列表契约含 native_compaction_v2。 |
| f748d64463 | 88f0b66639f857 | 管理员创建和编辑账号只接受有效响应头配置，未配置不记录。TestOpenAIForwardToRecordUsagePersistsUpstreamRequestID 及四条数据库写入路径通过。用量表、详情和导出区分本地及上游 ID。 |
| f3c6db015f | a3244db425ba6b | TestUsageUpstreamRequestIDPtrDropsInvalidUTF8 和 TestUpstreamRequestIDHeaderPatchPreservesClear 验证清除无效字节和空白配置。 |
| 8291169430 | ca71bdf1f57a9d | HTTP 转发、嵌入、Chat、原生 Chat、Messages 和透传源码核对 UpstreamHeaders，转发与记录用例以模拟响应验证上游 ID 不从客户端响应头提取。WS 无 HTTP 响应头时为空。 |
| 9cf9fd85c3 | 01ad7f016b26ba | TestBindRequestedReasoningEffortCapturesValueBeforePolicyRewrite、逐轮 WS 记录、请求与有效值保存、用户 DTO 只暴露请求强度及管理端导出双列验证。 |
| a69d36833a | b5e9184750c752 | composite_platform.go 两条兼容入口使用 pending 上下文，策略实际改写后才发布。TestPendingRequestedReasoningEffortRequiresRewrite 和 TestGatewayRecordUsage_UpstreamFields 通过。 |
| e2631bbb38 | 3ab32add070a27 | gateway_cache_control_json.go 的 Claude Code 压缩写 5m，非压缩仍 1h。CompactionUses5m、NonCompactionStill1h、TrailingSystem 与 OnlyLastUserMessageCounts 均通过。补齐中英文管理设置遗漏的 5m 例外。 |
| 833cfcc2fb | 107abfd853907e | 非转义且缺少 1h 字面量时直接返回块数校验结果，省去 TTL 顺序遍历。含转义仍规范化。补带 thinking 和四个断点的两种 32 KiB 基准。 |

## 后端

Go 1.27.5，GOMAXPROCS=2。独立的 PostgreSQL 18 和 Redis 8 通过 Docker 内部网络运行。初次运行 usage-more-1.log 遇到 Docker Desktop 重启，unexpected EOF。恢复后在 backend 运行以下命令。

~~~sh
go test -p 2 -tags=integration ./internal/infrastructure/repository -run 'TestUsageLogPersistentUpstreamFieldsPersistence|TestUsageLogRepoSuite/TestListWithFilters_NativeCompactionV2' -count=1 -v
go test -p 2 -tags=unit ./internal/application/service ./internal/infrastructure/repository ./internal/transport/http/handler ./internal/transport/http/handler/admin ./internal/transport/http/handler/dto ./internal/transport/http/server -run 'NativeCompaction|RecordCyberPolicyUsageLog|CacheControlTTL|EnforceCacheControlLimit|IsClaudeCodeCompaction|Usage.*RequestType|UpstreamFields|UpstreamRequestID|RequestedReasoningEffort|UsageLog.*DTO|APIContracts|Usage.*Compaction|Compaction.*Usage|Usage.*Breakdown' -count=1 -v
go test -tags=unit ./internal/application/service -run EnforceCacheControlLimit -bench BenchmarkCacheControlThinkingTTL -benchtime=100x -count=1
~~~

usage-more-2.log 退出 0，98 个顶层 PASS。仓储集成 4.644s，单测 service 0.678s、repository 0.100s、handler 0.157s、admin 0.092s、dto 0.057s、server 0.054s。

usage-more-bench.log 退出 0。各 100 次，no1h 为 125089 ns/op、272 B/op 和 9 allocs/op，with1h 为 233035 ns/op、882 B/op 和 30 allocs/op。这是两种请求路径在本机的测量结果，不是版本间性能对比。

## 前端

导出中途调整筛选会影响后续页。usage-more-red.log 在第 2 页复现预期 false 却收到 true。61ae745e1e 固定导出开始时的筛选、排序和文件日期，保留界面后续修改。frontend 下运行以下命令。

~~~powershell
.\node_modules\.bin\vitest.cmd run src/features/admin-usage src/features/usage src/features/admin-accounts/__tests__/UpstreamRequestIdHeaderField.spec.ts src/features/admin-accounts/__tests__/CreateAccountModal.spec.ts src/features/admin-accounts/__tests__/EditAccountModal.spec.ts --maxWorkers=3
.\node_modules\.bin\eslint.cmd src/features/admin-usage/__tests__/UsagePage.spec.ts src/features/admin-usage/presentation/pages/UsagePage.vue
.\node_modules\.bin\vue-tsc.cmd --noEmit
.\node_modules\.bin\eslint.cmd src/core/i18n/locales/zh/admin/settings.gateway-forwarding.ts src/core/i18n/locales/en/admin/settings.gateway-forwarding.ts
.\node_modules\.bin\vitest.cmd run src/features/admin-settings/__tests__/settingsGatewayResilienceModularization.spec.ts src/core/i18n --maxWorkers=2
~~~

usage-more-green.log 为 20 文件 266 项通过，19.52s。用量页 ESLint 和类型检查退出 0。补充设置文案后，设置及 i18n 测试为 16 文件 82 项通过，22.04s，文案 ESLint 退出 0。以上未访问真实供应商，未对生产记录做任何清理。
