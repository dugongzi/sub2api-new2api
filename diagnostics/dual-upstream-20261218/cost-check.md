# 按账号筛选时的实际扣费与账号成本

N `d05e8ef033` 的第一父差异按台账参数复算 SHA-256 为 `0786d8414db35957e149fb4444f6edb95e80e3ab2559bf69d4a8f5c254ea54d9`，与 RESOLUTIONS.json 一致。

## 差异和实现

- 仅筛选账号时，原模型和端点查询把账号成本作为实际扣费返回。现由 `usage_log_repo_trend.go` 和 `usage_log_repo_stats_endpoints.go` 分开计算。入站端点、上游端点及路径汇总也分别累加两列。实际扣费取 `actual_cost`，账号成本取 `COALESCE(account_stats_cost, total_cost) * COALESCE(account_rate_multiplier, 1)`。
- `gemini_quota.go` 和 `usage_log_repo_stats.go` 分别修正逐账号聚合和批量 SQL，两个路径的 Flash、Pro 成本都采用账号口径。
- 保留现有 `EndpointStat.AccountCost` 指针。管理员能区分零值与缺失，用户接口复制端点切片后清空成本、隐藏上游和路径，并单独投影模型字段。管理用量页显式开启成本列，用户页显式关闭。历史 unit-proof-163.log 中 TestUserUsageStatsUsesScopedFilters 与 TestUserUsageDashboardModelsOmitsAccountCost 均 PASS。front-306.log 中 EndpointDistributionChart、管理用量页、用户用量页各 3、18、13 项通过。此次未改上述传输层和页面。

## 回归

新增 SQL 模拟检查账号筛选时模型和端点分别保留 2.4 的实际扣费和 0.9 的账号成本。补充 Gemini 聚合回归。隔离库测试设置两条记录，断言模型、端点、路径和汇总，合计实际扣费 1.2、账号成本 0.4，批量 Gemini 成本也应为 0.4。

以下在 backend 执行。新代码结果待主验收记录，历史结果仅用于未改动的投影和页面。

```sh
go test -tags=unit -p 1 -count=1 -v ./internal/application/service ./internal/infrastructure/repository ./internal/transport/http/handler -run 'GeminiAggregateUsageUsesAccountCost|AccountFilterKeepsActualCost|UserUsageStatsUsesScopedFilters|UserUsageDashboardModelsOmitsAccountCost'
go test -tags=integration -p 1 -count=1 -v ./internal/infrastructure/repository -run 'TestUsageLogRepoSuite/TestGetModelStatsWithFilters'
```

## 补充验收

97a4176b3f 与 81f7231f58。focus-321.log 中上述五项全部通过，三个包分别 5.565s、0.057s、0.071s。integration-full-322.log 中 TestGetModelStatsWithFilters 通过，repository 4.135s。后将两个账号成本单测移到 usage_log_repo_account_cost_test.go。

make-test-backend-328.log 暴露旧 SQLite 断言把单账号实际扣费写成账号成本。6b2c2618ed 明确同时检查实际 5、账号 13 和标准 17，focus-330.log 的 TestEndpointAccountCostBySource 通过。
