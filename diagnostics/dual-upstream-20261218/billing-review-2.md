# 计费、用量与通知复核

N 冻结点 bf5be384a8，工作区基线 ca396d46cd。对每个来源执行 `git diff --no-ext-diff --no-renames --binary --abbrev=10 <sha>^1 <sha> --`，原始字节 SHA-256 与机器台账八项均一致。表中摘要保留前 12 位。历史日志只说明对应检查点，后续变更单独复验。

| N | 摘要 | 结论与验收 |
| --- | --- | --- |
| fa910c1c38 | 006543bd8f69 | f02b2e1271 在 account_repo_scheduling.go 同时写入结束时间与结束前 5 小时。隔离库 integration-five-49.log 的 TestUsageLogRepoSuite/TestActiveFiveHourResetExcludesPreviousWindowCost 通过，0.02s。 |
| e2148a1813 | de033f286604 | 074c2dc891 的 ops_repo_openai_token_stats.go 将相同有效样本的输出与时长分别求和。隔离库 integration-ops-46.log 的 WeightsRateByDuration 返回 repository 3.503s，200 tokens / 5 秒为 40。 |
| 9635cb46f9 | e8b2a5f655b9 | 98f0592a10 装配 adminnotify 与后台工作进程。notify-146.log 的模块 10 项通过，覆盖跨天重试、只重试失败提供方、关闭排空。unit-proof-163.log 的 TestBalanceAlertIsIndependentOfAutoDisable、TestAdminNotificationBalanceProbeRequiresCompletePersistedWallet、推送不跟随重定向、审计脱敏和管理员二次验证均通过。front-306.log 设置通知 4 项、导航 10 项通过。TestAdminNotificationChannelsMonitorsAndRedis 在仓库 integration 标签下，integration-full-277.log 的 repository 通过，69.121s。未对外发送通知。 |
| 5e2a1b171e | 073715606b81 | 9d5f199324 在渠道、用量持久化与定价引入写入时长。unit-proof-163.log 的 TestOpenAICacheWriteTTLRecordUsage 包含 JSON、SSE、透传 JSON 和透传 SSE 的短、长、混合三组，另有无效明细回退和分价测试。integration-full-277.log 的 repository 包含两条 CacheWriteTTL 往返测试。front-306.log 的渠道类型 41 项和表单编解码 12 项通过。WS 与 typed bridge 单独见下一行。 |
| 7dc1a5c3df | 195a2344bd54 | a890d08ebb 的 Messages 已支持分桶累加，unit-proof-163.log 的 TestMessagesCacheWriteLifetimeBuckets 通过。本轮补充 ResponsesUsage 的内部计费字段，保留规范总量优先级且不向客户端输出额外字段。openai_ws_v2 在逐轮及汇总时保留两个桶，并在 adapter 统一转换。新增 TestParseUsageAndAccumulateCacheWriteTTL、TestOpenAIWSRelayUsageCacheWriteTTL、TestResponsesUsageKeepsCacheWriteTTLSplit，0d1c294f9f 在 focus-316.log 中三项均通过。 |
| b08b8ad1fe | dbcc82fed723 | a890d08ebb 在 tryModelFilePricing 传入 pricingAt，9285baeab4 修正高峰计价。unit-proof-163.log 的 WeekdaysOnly 和 TryModelFilePricing 通过，front-306.log 的 TimePricingSection 11 项通过。d91f347a11 对创建和更新统一返回 INVALID_PEAK_RATE_CONFIG 及 HTTP 400。focus-318.log 中 TestAdminGroupInvalidPeakRateConfig 通过，19 项通过，0.282s。 |
| 829bf2cdb9 | 96725cfb903f | 本地 8004ff72e3 使用 expired_before 和短插入屏障，unit-proof-163.log 中 UsesShortInsertBarrier、SkipsBarrierWhenCurrent 通过。但 group_usage_rollup_repo.go 在同一事务中锁行重建，未证明与来源分事务发布、脏区间重算和中断恢复等价。保留复核。 |
| 2101f4f940 | d49912aca033 | 本地 c82e7c0420 删除未接线的合并器，冻结 N 亦未定位到同名 usage_billing_lane.go。现有可靠队列的批次处理与按同一用户合并余额写入是不同验证目标，未取得后者的并发吞吐及逐命令结果证据。保留复核。 |

## 用量与计费补验

- c829317fc5。9e2c87c1cf 在 5 小时窗口切换时只删除过期的周数据。focus-313.log 的 TestUpdateSessionWindow_RolloverKeepsCurrentWeeklyReadings、TestRolloverPassiveUsageClears 通过，服务包专项共 84 项通过。
- f358f0a41a、fa796b309a。6822ae94ef 按有效重置时间计算 5 小时起点，并把窗口起点加入缓存匹配。保留分离的周缓存。focus-316.log 的 ClaudeWindowCosts、MissingOrExpired、IndependentFailure 全过。前端 accountUsageRefresh.ts 跟踪 Claude 被动读数、窗口与 Gemini 变化，AccountUsageCell 对两个窗口显示 window_stats。front-306.log 中刷新键 13 项、用量单元格 73 项、账号页 19 项通过。
- c4ff9b90a9。复核 review217b.md 和 Spark 影子账号测试。focus-316.log 中两个 GetOpenAIUsage_SparkShadow 测试覆盖字符串时间戳、空值与错误后的快照保留。
- focus-316.log 的 service、openai_ws_v2、apicompat 共 66 个顶层用例通过，分别 0.813s、0.007s、0.020s。
