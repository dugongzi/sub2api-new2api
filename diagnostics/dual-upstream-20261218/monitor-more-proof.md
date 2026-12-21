# 监控查看范围、排行和额度观测复核

2026-12-21。冻结 N 为 bf5be384a8，本地检查点 a92386c3d2。下列五个提交以 `git diff --no-ext-diff --no-renames --binary --abbrev=10 <sha>^1 <sha> --` 原始字节计算 SHA-256，均匹配 RESOLUTIONS.json。

| 来源 | SHA-256 | 结论 |
| --- | --- | --- |
| 28cf6079aa | fff2f2b417e62a964df71ea179ec76a23626e4de40d469aceea3a5fa1bf677cd | 756986779f 实现登录查看范围、被动样本门槛与排行。保留本地默认 5 条，允许显式设为 1。 |
| d4194cbffd | 63e5e31fa17822a4271efe34529b6f24c40228250f375bf81df3b3b7614224a9 | 756986779f 覆盖读取策略失败时限制分组并关闭普通用户排行。 |
| 31104645b7 | 9e834e156d442e29f13cf9e95742e47f0a20d388775b550b24c316a7bfdbc987 | da48517deb 接入设置和登录用户排行，0ac0390d3f 增加七天窗口费用估算。表单和两种语言提示与本地默认 5 一致。 |
| bf3951a59e | 8efe876b5a52f22d2ae7bc2fcca6f04291faafa5350014200daa229bdb377b5b | 13bb974d51 与 eff03a6eaf 保留缓存额度推导的状态。刷新失败本身不把监控改成 error。 |
| e677462549 | ec401b8ae52b9c1482dc1be81862d74d6cb5300746d0256079f9123d7f2d87d7 | eff03a6eaf 与 362bf7f157 保留观测时间和已知窗口，缺少时间显示未知，切换账号后丢弃迟到结果。 |

## 源码及差异

- 冻结 N 将策略和监控拆到 application/settings 与 application/channelmonitor。本地由 application/service 下的 channel_monitor_viewer_policy.go 读取三个设置，wire_providers.go 注入策略和排行仓储。普通用户的列表、详情、看板和排行按可用组限制被动目标，先筛选再聚合。策略读取失败时强制开启范围并关闭普通用户排行。管理员无此查看限制。共享页面不挂载排行。
- 排行仅支持 1h 和 24h，最多 20 条。普通用户看到脱敏身份，管理员可见用户身份。缓存原始排行 60 秒，输出按查看人生成。相比冻结 N，本地另保留 30 秒结算延迟、15 秒查询超时、全模型快照回退和 455076a18c 的共享结果类型检查。MonitorUserRanking.vue、MonitorUserRanking.spec.ts、channel_monitor_user_scope_test.go（HTTP handler）及 channel_monitor_user_ranking_integration_test.go 与冻结 N 内容相同。
- N 的 ChannelMonitorPassiveMinSamplesFallback 为 1。本地沿用 monitorPassiveMinSamples = 5，设置范围为 1 至 10000。前端 settingsForm.ts、settingsSavePayload.ts、SettingsFeaturesTab.vue、channelMonitor.ts 与中英文设置文案匹配。最近 15 分钟的当前健康由独立的 ChannelMonitorBoardRecentMinSamples = 10 判定，不能与历史时间桶和单监控阈值混用。
- OpenAIQuotaResetCell.vue 使用 usageWindowCost.ts 的 estimateWeeklyWindowTotalCost，仅在窗口恰好为 10080 分钟时按费用乘 100 除以利用率估算。非正、非有限或无费用数据不显示。OpenAIQuotaResetCell.spark_shadow.spec.ts 对查询失败、无时间的被动观测和切换账号的迟到错误有独立断言。普通 OpenAI 额度刷新失败返回 quota_refresh_failed，channel_monitor_quota_fetcher.go 依据旧观测判断健康。详见 [额度观测复核](review217b.md)。

## 验收

本轮在 frontend 运行以下命令。monitor-more-ui.log 退出 0，54 files、454 passed，67.85s。包含 MonitorUserRanking 2 项、OpenAIQuotaResetCell 34 项、AccountUsageCell 72 项、usageWindowCost 2 项。

~~~powershell
.\node_modules\.bin\vitest.cmd run src/features/channel-monitor-user src/features/channels-user src/features/admin-settings src/features/admin-accounts/__tests__/OpenAIQuotaResetCell.spark_shadow.spec.ts src/features/admin-accounts/__tests__/AccountUsageCell.spec.ts src/features/admin-accounts/__tests__/usageWindowCost.spec.ts --maxWorkers=2
~~~

后端复用既有结果，本轮没有启动 Docker。7390b662fd 到 a92386c3d2 对以下范围的 `git diff --name-only` 无输出。该范围涵盖本次复核的监控业务、额度读数、仓储和对应 handler，未据此推断其他依赖无变化。

~~~sh
git diff --name-only 7390b662fd a92386c3d2 -- 'backend/internal/application/service/channel_monitor*' 'backend/internal/application/service/account_usage_service*' 'backend/internal/infrastructure/repository/channel_monitor*' 'backend/internal/transport/http/handler/channel_monitor*'
~~~

- 7390b662fd 的 `go test -tags=unit -p 2 -count=1 -v ./...` 见 unit-proof-163.log。已核对 TestChannelMonitorScopeResolverFiltersPassiveTargets、TestChannelMonitorScopedBoardSkipsHiddenPage、TestChannelMonitorUserRankingMasksOtherUsersAndCaches、TestChannelMonitorUserRankingAdminSeesIdentity、TestChannelMonitorUserRankingRespectsScopeAndWindow、TestGetChannelMonitorViewerRuntimeFailsClosedOnReadError、TestPassiveCheckReadsMinimumSamplePolicy、TestParseChannelMonitorPassiveMinSamples 等逐例 PASS。TestQuotaFetcher_OpenAIQuotaRefreshFailureDoesNotFlap 和两项 TestAccountUsageService_GetOpenAIUsage_RefreshFailure 也通过。
- 早期 monitor-n-1.log 的缺字段编译失败已由 monitor-n-3.log 后续六包通过替代。monitor-it-1.log 中 TestChannelMonitorListPassiveUserRankingRunsAgainstSchema 通过，repository 4.298s。该集成用例验证 PostgreSQL 模式下按渠道和分组的查询可执行以及非空切片返回，数据排序和脱敏另由仓储与服务单测验证。
- 本轮未联调真实账号或浏览器，未在生产环境验证排行负载。104abfa06e、9635cb46f9 含其他计费、额度与通知能力，不能因本次监控行为通过而整体闭合。
