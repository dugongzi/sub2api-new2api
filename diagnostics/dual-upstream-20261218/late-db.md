# 冻结 N 后期数据库与管理端复核

比较本地合并前 `c0c7121fc`、冻结 N `bf5be384a8` 及本轮本地适配。网关其余部分见 [late-final.md](late-final.md)。

## 6354081a97 · ada224f0d1ea

- 合并前仅有迁移 193 的旧用量索引。本轮迁移 401 已建 group、legacy、due 三个 v2 索引。[db-next-proof.md](db-next-proof.md) 记录 PostgreSQL 中这三个索引均有效且就绪。
- 逐条比较 N 384 与本地 401 的 `CREATE INDEX CONCURRENTLY`，去掉注释和空行、将版本后缀统一、对 `platform IN` 列表排序后，三条语句完全相同。七个平台均为 openai、anthropic、kimi、zhipu、deepseek、minimax、ollama_cloud。保留本地 v2 名称，避免重复建相同索引。升级策略有差别，401 在新索引建完后删除无版本后缀的旧索引，N 384 仍保留它们。
- 本地 273 的配额和复合路由检查约束仍只有 14 个平台。402 对应 N 385，以 NOT VALID 方式扩大两项检查约束，403 对应 N 386，随后验证这两项和 390 已扩展的两项监控约束。保留 multimodal、command_code 和 cline 等本地已有平台。检查结果与 Ent 自动生成文件无关。
- `integration-full-384.log` 中 `TestOllamaCloudPlatformConstraints` 通过，0.02s。确认实际数据库的四项检查约束均已验证，复制真实配额和路由约束到临时表执行写入，原有 14 个平台和 ollama_cloud 均通过，未知平台触发 23514。
- `unit-proof-163.log` 中 `TestResolveCompositeModelOwnershipFindsOllamaCloudAlias` 和 `TestGenericCompositePool_FailoverExcludesFailedAccountAndSticksToNewPlatform` 均通过。分别覆盖别名归属、跨平台排除与重新绑定，不代表每一种平台组合都已运行。

## 570e181a1b · 5927e2c1e1aa

- 合并前管理端已有 `attachProxyLatency`、`LatencyChecked` 和 DTO 字段 `latency_checked_at`。新增缓存到服务层的时间测试，检查成功、失败、零时间和未命中。原有 `TestProxyCheckTimeJSON` 验证序列化与缺省省略。
- 合并前已有渠道响应模型选项。早期 `unit-proof-163.log` 中 `TestChannelIsResponseModelExposed`、`TestChannelService_ResponseModelExposedChannels` 和 `TestUsageDetailAccessResponseModelScopedByOwnerAndChannel` 均通过，包含未知渠道、不同所有者与授权所有者三种情况。
- 合并前已有账号日统计和批量上游错误数，本轮统一按冻结 N 的条件过滤。仅保留供应商错误，排除业务限制、count_tokens 和 429/529，优先判定上游状态码。继续为未命中的有效账号填零，忽略重复及非正 ID。故障转移后成功的请求仍可记录原始供应商错误。
- `integration-full-384.log` 中 `TestUsageLogRepoSuite/TestAccountUpstreamErrorCounts` 通过，0.01s。覆盖跨日聚合、平台限流、计数请求、上下游状态码冲突、业务限制、账号隔离和零值回填。repository 包合计 4.244s。

在 backend 目录用隔离 PostgreSQL 和 Redis 复验

```sh
go test -tags=integration -p 1 -count=1 -v ./internal/infrastructure/repository -run 'TestOllamaCloudPlatformConstraints|TestUsageLogRepoSuite/TestAccountUpstreamErrorCounts'
```

focus-388.log 中 TestAdminProxyAttachProxyLatencySetsCheckedAt、TestProxyCheckTimeJSON、TestOllamaCloudPlatformConstraintsMigration 和 TestOllamaCloudUsageCNPlatformIndexesMigration 均执行并通过。service 0.941s，dto 0.026s，migrations 0.009s。
