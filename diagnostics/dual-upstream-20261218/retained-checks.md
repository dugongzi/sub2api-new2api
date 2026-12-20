# 本地保留功能验收

基准为 `128c08f5a67348927f570cb9ef9653345b24c666`。执行前在仓库根目录运行 `git rev-parse HEAD` 返回该 SHA，`git status --short -- frontend backend` 无输出。专项结束后 `git diff --name-only 128c08f5a6 -- frontend backend` 无输出。稍后并行工作修改了账号 README，未纳入验收。本次只运行前端专项和只读证据检查，没有新跑 Go、写入设置、发起支付或操作数据库。

## 前端本次实跑

在 frontend 执行以下命令，完整输出留在本机临时目录 `$env:TEMP/retained-128c08f5a6.log`。

```powershell
pnpm.cmd exec vitest run src/features/admin-settings/__tests__/SettingsPage.spec.ts src/features/admin-settings/__tests__/settings.authSourceDefaults.spec.ts src/features/admin-settings/__tests__/settingsSaveModules.spec.ts src/features/admin-channel-monitor src/features/channel-monitor-user src/features/channels-user/__tests__/ChannelStatusPage.spec.ts src/features/billing --maxWorkers=4 --reporter=verbose
```

```text
Test Files  50 passed (50)
     Tests  451 passed (451)
  Start at  14:59:30
  Duration  18.89s (transform 5.82s, setup 4.48s, collect 15.63s, tests 12.31s, environment 27.15s, prepare 5.21s)
```

退出码 0。451 是所选测试文件总用例数，含相邻功能。四项业务边界见下表。

| 本地保留项 | 通过的断言 | 尚未验证 |
| --- | --- | --- |
| Ollama Cloud 设置保存，`c0c7121fcd` | `SettingsPage.spec.ts:3523–3548` 挂载页面、打开用户标签、提交表单，断言模拟 updateSettings 收到 default_platform_quotas.ollama_cloud 的 daily 3、weekly 30、monthly 300。另有 `settings.authSourceDefaults.spec.ts` 的配额加载、清洗及 0、null 保留。 | 未经运行中 HTTP 服务验证落库和读回，不能仅凭该结果证明部署实例不会返回 unknown platform。 |
| 多模态监控迁移，`ad467e3c10` | `ChannelMonitorBoardGrid.spec.ts:192` 的平台顺序断言包含 multimodal、ollama_cloud，刷新后保留空选择。 | 前端覆盖监控面板的平台展示，不能证明 PostgreSQL 389/390 迁移成功或真实多模态探测成功。 |
| 支付恢复，`29caf85104`、`dd314c41e3` | `paymentWechatResumeResolver.spec.ts` 校验恢复令牌优先、旧 openid 回退与 URL 清理。`PaymentPage.spec.ts` 检查过期快照清理和 JSAPI 异常。`PaymentResultPage.spec.ts` 检查公开结果覆盖陈旧快照、待支付轮询、order_id 与旧 out_trade_no 回退。 | API 及支付桥均为测试替身，没有微信或其他支付渠道真实回调。 |
| 渠道错误统计，`e00ba535e4` | `ChannelMonitorBoardGrid.spec.ts` 检查主动和被动指标分开展示、概览使用近期健康度。`MonitorUserRanking.spec.ts` 检查请求明细。 | 前端消费统计结果，不能验证非渠道错误在 SQL 中的排除。 |

## 后端既有证据核对

在仓库根目录执行了以下只读检查。日志路径相对本目录。

```powershell
$d='diagnostics/dual-upstream-20261218'
rg -n 'PASS: TestPaymentRecoveryPostgres \(' "$d/payment209-integration.log"
rg -n 'FAIL|^ok\s.*(service|repository|handler)\s' "$d/integration-full-110.log"
Get-Content "$d/monitor-it-1.log" -Tail 5
Get-Content "$d/make-test-backend-121.log" | Select-Object -Index (8..15)
git show 128c08f5a6:backend/internal/transport/http/handler/openai_gateway_websocket_billing.go | Select-String 'strings'
```

关键输出如下。

```text
358:--- PASS: TestPaymentRecoveryPostgres (0.70s)
65:ok  github.com/DR-lin-eng/sub2api-no2api/internal/application/service 178.626s
70:ok  github.com/DR-lin-eng/sub2api-no2api/internal/infrastructure/repository 46.296s
142:ok github.com/DR-lin-eng/sub2api-no2api/internal/transport/http/handler 38.900s
--- PASS: TestChannelMonitorListPassiveUserRankingRunsAgainstSchema (0.01s)
internal/transport/http/handler/openai_gateway_websocket_billing.go:32:5: undefined: strings
FAIL github.com/DR-lin-eng/sub2api-no2api/cmd/server [build failed]
if strings.TrimSpace(requestID) == "" {
```

- 支付有按用例名称记录的历史 PostgreSQL 通过证据，涵盖余额和订阅订单的多种状态与迟到支付。该日志无法证明固定 SHA 已重跑。
- `setting_service_platform_quota_test.go` 的 `TestSystemPlatformQuotas_WriteReadRoundTrip` 写入并读回 Ollama 配额。合并 README 第 167 行记录较早快照 `go test -p 1 -tags=unit ./internal/application/service ./internal/platform/config ./internal/transport/http/handler/admin -run 'Ollama|PlatformQuota' -count=1` 三包通过。当前未找到固定 SHA 上该用例逐项输出。
- `migrations_monitor_provider_compat_test.go` 检查 389 原始摘要和两处约束兼容。`migrations_monitor_provider_integration_test.go` 的 `TestMonitorProviderMigrationUpgrade` 覆盖待执行 389 且已有多模态行、已执行 389 两种状态，重复执行迁移、检查行保留并插入平台。历史 integration 日志仅证实包级通过，未找到该用例的逐项 PASS。
- `channel_monitor_board_repo_test.go:120,199` 的两项真实 PostgreSQL 检查在无 CANVAS_TEST_DSN 时跳过。分类矩阵覆盖不支持模型、余额不足、429、流错误、业务限制及 token 计数请求排除，以及真实 502、503、408 保留。监控排名用例的 PASS 无法替代这些用例。未找到带 DSN 的对应逐项 PASS。
- 固定快照中 WebSocket 计费文件调用 strings.TrimSpace，导入列表缺少 strings，与 make-test-backend-121.log 编译错误一致。不能把旧包级通过结果当作此快照后端整体验收。后续补丁及其回归需另记 SHA。

结论为前端专项通过，后端有部分历史证据，固定 SHA 上四项端到端验收仍不完整。

## 后续复验

7bf7d0550c 补齐 strings 导入。4283f086a4 的独立 PostgreSQL 上执行 integration 标签的仓储专项，retained-pg-130.log 逐项 PASS，包括 TestAggregateStatusBoardPassivePostgresSeparatesRecentRecoveryFromHistory、TestAggregateStatusBoardPassivePostgresFailureClassification、TestPrefixHookMSetOnlyPrefixesKeys、TestMonitorProviderMigrationUpgrade、TestPaymentRecoveryPostgres，耗时 5.523s。retain-133.log 逐项 PASS 包括 TestSystemPlatformQuotas_WriteReadRoundTrip 和 TestSettingHandler_AuthSourcePlatformQuotas_PutGetRoundTrip。未向线上账号发送请求。
