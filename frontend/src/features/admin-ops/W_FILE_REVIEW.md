# Admin Ops 逐文件核对

W `328db26f4`，L 基线 `d3a147298`。表内 W 相对 `frontend/src/`，L 相对 `frontend/src/features/admin-ops/`。W blob 前缀可用 `git show <blob>` 查看原文。

| W 路径 | W blob | L 路径 | 判定 | 差异证据 |
|---|---|---|---|---|
| `views/admin/ops/OpsDashboard.vue` | `d6240be522` | `presentation/pages/OpsDashboardPage.vue` | 修复 | 详情记录来自请求或错误列表，返回时恢复来源和页码。L 用 getDashboardSnapshotV2 和取消信号刷新仪表盘。 |
| `views/admin/ops/components/LogRetentionSelect.vue` | `21254ebc38` | `presentation/widgets/LogRetentionSelect.vue` | 适配 | 两个控件均支持预设与自定义天数，L 增加 disabled 供 redis_only 使用。永久选项取决于 allowForever。 |
| `views/admin/ops/components/OpsAlertEventsCard.vue` | `31551f2bb8` | `presentation/widgets/OpsAlertEventsCard.vue` | 已有 | 分页、筛选和旧响应保护对应 pagination.spec。L 使用独立 alert queries/actions 并格式化实际值和阈值。 |
| `views/admin/ops/components/OpsAlertRulesCard.vue` | `6df834fe2a` | `presentation/widgets/OpsAlertRulesCard.vue` | 补测 | 组件已有整数持续时间和冷却时间校验，阈值允许小数。分组读取经 adminGroupQueries。 |
| `views/admin/ops/components/OpsConcurrencyCard.vue` | `c7370ab510` | `presentation/widgets/OpsConcurrencyCard.vue` | 适配 | L 在普通维度用 getConcurrencySnapshot 同时取得并发和可用性，用户维度单独查询。紧凑数字另有精确值提示。 |
| `views/admin/ops/components/OpsDashboardHeader.vue` | `5eaef8563e` | `presentation/widgets/OpsDashboardHeader.vue` | 适配，有边界 | Toolbar 管本地时间区间，MetricsGrid 展示 output_tps，SystemHealthGrid 展示内存，useOpsRealtimeTraffic 管实时窗口。W 平台选择来自动态平台目录，L 使用静态平台列表。 |
| `views/admin/ops/components/OpsDashboardSkeleton.vue` | `030536096b` | `presentation/widgets/OpsDashboardSkeleton.vue` | 一致 | 两个 Git blob 相同，保留移动端骨架布局。 |
| `views/admin/ops/components/OpsEmailNotificationCard.vue` | `0204cbeb93` | `presentation/widgets/OpsEmailNotificationCard.vue` | 适配 | 告警与报告收件人配置使用独立 settings 查询和保存方法，原有表单和邮件校验保留。 |
| `views/admin/ops/components/OpsErrorDetailModal.vue` | `8b0dc388f8` | `presentation/widgets/OpsErrorDetailDialog.vue` | 修复 | 新增上游状态、根因优先、重复与空载荷过滤和返回列表事件。保留 L 的错误查询入口。 |
| `views/admin/ops/components/OpsErrorDetailsModal.vue` | `947e942115` | `presentation/widgets/OpsErrorDetailsDialog.vue` | 修复 | 打开新列表时清空筛选，详情返回采用 resumeState 保留现场。错误表启用 summaryFirst，自定义时间经 opsErrorParams。 |
| `views/admin/ops/components/OpsErrorDistributionChart.vue` | `05818c7c91` | `presentation/widgets/OpsErrorDistributionChart.vue` | 修复 | 图例现在同时显示分类名称与数量，图表仍按 SLA 数量分类，数字保留精确值提示。 |
| `views/admin/ops/components/OpsErrorLogTable.vue` | `90aafd9607` | `presentation/widgets/OpsErrorLogTable.vue` | 修复 | summaryFirst 仅对运维列表调整时间与响应列顺序，既有用量页列设置和排序事件有独立断言。 |
| `views/admin/ops/components/OpsErrorTrendChart.vue` | `6e07926f69` | `presentation/widgets/OpsErrorTrendChart.vue` | 适配 | 请求与上游错误分曲线，使用 SLA 数以及 429/529 的独立序列。L 为坐标轴与提示格式化数量。 |
| `views/admin/ops/components/OpsLatencyChart.vue` | `c62b3aa973` | `presentation/widgets/OpsLatencyChart.vue` | 适配 | 按耗时区间绘图和打开明细，L 格式化坐标轴和提示数字。 |
| `views/admin/ops/components/OpsOpenAITokenStatsCard.vue` | `be099a9763` | `presentation/widgets/OpsOpenAITokenStatsCard.vue` | 补测 | platformFilter 为空时不传平台，切换平台刷新并重置分页。L 保留精确值提示和耗时单位。 |
| `views/admin/ops/components/OpsRequestDetailsModal.vue` | `8d2d266216` | `presentation/widgets/OpsRequestDetailsDialog.vue` | 修复 | 请求列表返回沿用页码，普通打开恢复第一页。TTFT 用 first_token_ms，其余用 duration_ms。账号名称由分页结果提供。 |
| `views/admin/ops/components/OpsRuntimeSettingsCard.vue` | `82c19f4ffa` | `presentation/widgets/OpsRuntimeSettingsCard.vue` | 适配 | 阈值表单与范围验证保留，L 使用 admin.ops.settings 内的阈值文案。 |
| `views/admin/ops/components/OpsSettingsDialog.vue` | `2e3d8e470b` | `presentation/widgets/OpsSettingsDialog.vue` | 补测 | L 优先取 getSettingsSnapshot，旧端回退到四项读取。load 未完成、失败或重新打开读取失败时禁止保存。 |
| `views/admin/ops/components/OpsSwitchRateTrendChart.vue` | `391ab8e12c` | `presentation/widgets/OpsSwitchRateTrendChart.vue` | 适配 | 同一切换率绘图逻辑，import 定位到本地 chart 与 formatter owner。 |
| `views/admin/ops/components/OpsSystemLogTable.vue` | `3c6c1c2bf6` | `presentation/widgets/OpsSystemLogTable.vue` | 部分 | 配置读失败和非法 retention_days 禁止保存。保留 redis_only。W 的另外两个日志字段见下方后端契约。 |
| `views/admin/ops/components/OpsThroughputTrendChart.vue` | `a5fba1a401` | `presentation/widgets/OpsThroughputTrendChart.vue` | 适配 | 吞吐曲线与图像导出保留。L 为图轴、tooltip 引入紧凑数字与精确数值。 |
| `views/admin/ops/components/__tests__/OpsAlertEventsCard.pagination.spec.ts` | `6fb5e8702e` | `__tests__/OpsAlertEventsCard.pagination.spec.ts` | 已有 | 已覆盖筛选切换后旧页成功、失败及翻页竞态。 |
| `views/admin/ops/components/__tests__/OpsAlertRulesCard.duration.spec.ts` | `ea3517627f` | `__tests__/OpsAlertRulesCard.duration.spec.ts` | 补测 | 从 fe-ops2 只读来源保留 1.5、0.5 分钟拒绝和 1440、0、1.25 提交断言，清理重复的自动卸载注册。 |
| `views/admin/ops/components/__tests__/OpsDashboardHeader.spec.ts` | `6388c35f7c` | `__tests__/OpsDashboardHeader.spec.ts` | 补测 | 新增 per-request P5/P10/P50/平均值、样本量及缺值断言，和请求流量 TPS 分开验证。 |
| `views/admin/ops/components/__tests__/OpsDashboardHeader.timezone.spec.ts` | `838a116e2c` | `__tests__/OpsDashboardHeader.timezone.spec.ts` | 补测 | 在实际拥有日期输入的 Toolbar 挂载，覆盖 UTC+8 当天、跨午夜及单次 UTC 转换。 |
| `views/admin/ops/components/__tests__/OpsErrorDetailModal.spec.ts` | `188c150e07` | `__tests__/OpsErrorDetailModal.spec.ts` | 补测 | 模拟 502 请求、429 上游状态及重复诊断体，断言根因、状态和两个唯一载荷。 |
| `views/admin/ops/components/__tests__/OpsErrorLogTable.spec.ts` | `5f411e1134` | `__tests__/OpsErrorLogTable.spec.ts` | 补测 | 断言运维首列、响应内容、时间排序事件和用量页自选列顺序。 |
| `views/admin/ops/components/__tests__/OpsErrorScopeCharts.spec.ts` | `b7a6590fc3` | `__tests__/OpsErrorScopeCharts.spec.ts` | 补测 | 保留 SLA 分类、空态和明细按钮断言，另验证可见图例带分类名与数量。 |
| `views/admin/ops/components/__tests__/OpsOpenAITokenStatsCard.spec.ts` | `e9791677c8` | `__tests__/OpsOpenAITokenStatsCard.spec.ts` | 补测 | 全平台模型共显、切到 Anthropic/Gemini 后从第二页返回第一页。 |
| `views/admin/ops/components/__tests__/OpsRequestDetailsModal.spec.ts` | `25099077f0` | `__tests__/OpsRequestDetailsModal.spec.ts` | 补测 | 已有 TTFT 查询与显示，新增 duration、账号名及 ID 回退、从详情恢复和普通重开回到第一页。 |
| `views/admin/ops/components/__tests__/OpsSettingsDialog.loading.spec.ts` | `f3ff1f4d3c` | `__tests__/OpsSettingsDialog.loading.spec.ts` | 补测 | 使用本地查询/动作 owner，覆盖 pending、失败、失败后重开再成功三条路径。 |
| `views/admin/ops/components/__tests__/OpsSystemLogTable.spec.ts` | `0c842aa662` | `__tests__/OpsSystemLogTable.spec.ts` | 部分 | 已测操作日志天数保存、读失败及 NaN、0、1.5、3651 拒绝。永久选项通用行为由 LogRetentionSelect.spec.ts 测试。 |
| `views/admin/ops/components/__tests__/OpsThroughputTrendChart.spec.ts` | `87063e9856` | `__tests__/OpsThroughputTrendChart.spec.ts` | 适配 | 保留吞吐图表行为测试，仅组件引用路径变化。 |
| `views/admin/ops/types.ts` | `a856fe3793` | `presentation/opsTypeSignals.ts` | 适配 | ChartState 和告警、日志、设置重导出集中在 opsTypeSignals.ts，另有 OpsRequestDetailsPreset。 |
| `views/admin/ops/utils/__tests__/errorDetailResponse.spec.ts` | `3b809d0fa4` | `__tests__/errorDetailResponse.spec.ts` | 适配 | 保留响应体优先顺序与空值测试，指向本地 resolver。 |
| `views/admin/ops/utils/__tests__/opsErrorParams.spec.ts` | `d4b8c296c0` | `__tests__/opsErrorParams.spec.ts` | 适配 | 预设范围、完整自定义和不完整自定义回退均有断言。 |
| `views/admin/ops/utils/__tests__/opsFormatters.spec.ts` | `56b121b37f` | `__tests__/opsFormatters.spec.ts` | 补测 | 新增零、非法、低于及达到 1024 MB 的格式断言，保留 L 原紧凑数字用例。 |
| `views/admin/ops/utils/accountNameMap.ts` | `c69b36e987` | `presentation/widgets/OpsRequestDetailsDialog.vue` | 替代实现 | W 客户端逐页取账号表建索引。L 分页 SQL 直接关联账号并返回 account_name，accountLabel 缺名回退 #id。 |
| `views/admin/ops/utils/errorDetailResponse.ts` | `8fd9aed9c8` | `presentation/errorDetailResponseResolver.ts` | 适配 | 原客户端响应与上游载荷解析，保留顺序及空对象处理，仅 DTO 路径调整。 |
| `views/admin/ops/utils/opsErrorParams.ts` | `d994b229fc` | `presentation/opsErrorParams.ts` | 适配 | buildOpsErrorTimeParams 的本地实现处理显式时间和不完整 custom 回退。 |
| `views/admin/ops/utils/opsFormatters.ts` | `9c96b0b021` | `presentation/opsFormatter.ts` | 修复 | 增加 formatMemorySizeMB，零显示 0 MB，负数及非有限值显示横线，其余与本地 formatBytes 共用单位换算。 |
| `api/admin/ops.ts` | `f4c1b3740d` | `data/datasources/adminOpsDatasource.ts` | 部分 | W 的 38 个 /admin/ops/ 路径字面量均见于 L 数据层。读写按主题拆分，实时订阅另有 owner。两项运行日志字段缺后端承载。 |

## 后端契约与来源工作树

`backend/internal/application/service/ops_log_runtime.go` 校验 `retention_days` 为 1 至 3650。`rg -n "request_retention_days|persist_access_logs" backend` 在基线无匹配。前端仅提交服务支持的字段。

`backend/internal/infrastructure/repository/ops_repo_request_details.go` 在请求分页查询中选取 `a.name AS account_name`。W 的账号表辅助文件由此替代。

`F:/p7wt/fe-ops2` 的源改动为 feature README 和 duration spec。README 的整分钟契约及日志字段边界分别收录在本地 README 和本表，测试采用本地组件和 datasource。

## 验证

从 `frontend/` 运行 `pnpm exec vitest run src/features/admin-ops`、`pnpm run typecheck` 和 `pnpm exec eslint src/features/admin-ops src/core/i18n/locales/en/admin/ops.ts src/core/i18n/locales/zh/admin/ops.ts`。
