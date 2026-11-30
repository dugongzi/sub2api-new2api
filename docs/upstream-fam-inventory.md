# F4/F6/F7/F8 后端移植清单与 W/L 盘点

- 盘点日期：2026-12-01
- L 工作树：`F:/p7wt/fam`，分支 `p7/fam`
- W 基准：`328db26f4`
- 本文件只保存任务证据，不修改 `docs/PORT_PROGRESS.md`。
- 路径映射：W `internal/service` → L `internal/application/service`；W `internal/handler` → L `internal/transport/http/handler`；W `internal/repository` → L `internal/infrastructure/repository`。

## F4 Grok 扩展

| W 文件 | L 现状 | W/L 偏差与处置 |
| --- | --- | --- |
| `service/grok_audio.go` | `application/service/grok_audio.go` 已有 | 主题能力已覆盖；保留 L 的媒体/CLI 网关适配，禁止整文件覆盖。 |
| `service/grok_free_quota_gate.go` | 同名 L 文件已有 | 能力已接入 OpenAI scheduler 与 Gateway 路径；继续核验筛选、槽位、释放。 |
| `service/grok_upstream_failure.go` | 同名 L 文件已有 | L 有 decoder compatibility failover 增量；按 L 有意的故障分类保留，并补缺口测试而非回退到 W。 |
| `service/grok_model_quota_block.go` | 同名 L 文件已有 | 行为主体一致；仅保留本地适配差异。 |
| `service/grok_spending_reauth.go` | 同名 L 文件已有 | 规范化后与 W 一致。 |
| `service/grok_search_count.go` | 同名 L 文件已接入 | W 搜索计数与出口回填已在 L 完成；不重复移植。 |
| `service/grok_team_rate_limit.go` | 同名 L 文件已接入 | 本批按 W `openai_account_scheduler.go:552-564,1314-1324` 将 team+model 与 account+model 临时门控接入共用 eligibility；legacy/advanced、sticky、请求级失败排除和 slot 释放均有回归测试。 |
| `service/grok_stream_idle.go` | 同名 L 文件已有 | L 增加 `GatewayFailureScopeRequest`，属于本地故障作用域增强；保留。 |
| `service/grok_upstream_headers.go` | 同名 L 文件已有 | `CLIUserAgent` → `CLIUserAgentForVersion` 是 L 共享 xai API 适配；行为目标相同。 |
| `service/grok_observed_models.go` | L 无同名文件；Grok OAuth 已由 `OAuthModelSyncService` 纳入周期同步，持久化到 `upstream_model_metadata` 并复用 `modules/modelcatalog` | **L 有意分叉/等价替代**：不引入 W `grok_observed_models` 第二套快照。W 的请求触发单飞/TTL/失败尝试状态只服务于冻结的 Grok diagnostics/catalog 状态机；L 明确选择现有 modelcatalog。 |
| `repository/account_repo_grok_models.go` | L 无同名文件；catalog 持久化由 `account_repo_model_catalog.go` 提供身份/CAS 保护 | **L 有意分叉/等价替代**：复用 L `UpdateUpstreamModelCatalog`，不增加只服务于冻结 observed-model 状态机的 CAS 列。 |
| `grok_model_catalog_store.go` | L 无同名文件 | **冻结，不做**；L 已采用 `internal/modules/modelcatalog`。 |
| `grok_model_diagnostics.go` | L 无同名文件 | **冻结，不做**；L 已采用 `modelcatalog.EvaluateGrok`。 |
| `handler/admin/grok_media_eligibility_handler.go` | L 已有 | P4 已补薄 handler/路由/测试；本批不重复。 |

## F8 平台目录与调度阈值

| W 文件/能力 | L 现状 | W/L 偏差与处置 |
| --- | --- | --- |
| Command Code/Cline 协议、用量、余额、429/403 冷却 | L `modules/commandcode`、`modules/cline` 与 application 适配已存在 | L 按模块化设计落地，不引入 W `provider_profile` 抽象。 |
| `account_scheduling_threshold_reason.go` | L 已有 | W 的纯原因载荷已落地；L 增加中文注释。 |
| `account_scheduling_threshold_eval.go` | L 已有 | W 的时间解析/CN provider helper 拆到 L `cn_provider_scheduling.go`；Grok 快照源由 W 响应头键适配为 L `grok_billing_snapshot`。这是有意架构适配，不整文件覆盖。 |
| F8 调度接线 | L scheduler 已有账号筛选、并发槽位、失败排除、sticky 命中失效清理、`ReleaseFunc`/等待计划 | 本批对 legacy 与 advanced 两条路径做定向补测；不改变 sticky 释放语义。 |
| `service/platform_catalog.go` | L 无同名文件 | **冻结，不做**；依赖 W provider profile 与前端 builtin catalog。 |

## F6 后端残留复核

以下 W 计划残留在当前 L 均已由 P0 安全批次落地，当前只做 W/L 逐字审计和测试，不重复新增：

- `handler/admin/custom_admin_key_codex_import.go`
- `handler/admin/custom_admin_key_group_models.go`
- `handler/admin/custom_admin_key_proxies.go`
- `handler/admin/custom_admin_key_users.go`
- `service/custom_admin_key_group_models.go`
- `repository/custom_account_proxy_selection.go`
- `repository/custom_admin_key_group_models.go`
- `repository/custom_proxy_options.go`
- `repository/custom_proxy_search.go`
- `repository/custom_admin_key_group_capacity.go`

已确认的本地适配包括 Ent 包别名、`group.ByID()` → `dbent.Asc(group.FieldID)`、受限字段白名单、事务内重新校验，以及受限随机/least_used 代理选择。

## F7 后端残留复核

F7 的配额自动重置、推荐返利、仓储、路由和调度热路径在 L 已存在；当前任务范围内未发现新的后端缺失接口。`OpenAIReferralCell` 等前端组件仍由阶段 8 负责，不在本工作树补前端。

## 已实现与验证记录（本工作树）

- F4 Grok scheduler：新增统一 `grokModelSchedulingBlockReason`，在 legacy 账号资格与 advanced scheduler 候选/sticky 判断中排除 team+model 429 和 account+model free-use block。`TestGrokTeamModelRateLimitAppliedToAdvancedSchedulerStickyAndSlots` 覆盖同 team 筛选、sticky 重绑、并发槽获取/释放、ExcludedIDs；`TestGrokTeamModelRateLimitAppliedToLegacySchedulerAndMappedModel` 覆盖 legacy 路径和 public→upstream 模型映射。
- 命令原始结果：`go test -tags=unit -count=1 -run "TestGrokTeamModelRateLimit_(AppliedToAdvancedSchedulerStickyAndSlots|AppliedToLegacySchedulerAndMappedModel)|TestGrokTeamModelRateLimit" ./internal/application/service/ -v` → `PASS`；包 `ok .../internal/application/service 0.508s`。
- 全量范围：`go test -tags=unit -count=1 -p 1 ./internal/application/service/...` → service `297.229s`、`openai_ws_v2 3.022s` 均 `ok`；`go test -tags=unit -count=1 -p 1 ./internal/transport/http/...` → handler `73.655s`、admin `0.666s`、dto `0.038s`、quotaview `0.036s`、supportchatasset `0.016s`、managementmcp `0.311s`、server `1.808s`、middleware `0.153s`、routes `7.830s` 均 `ok`。
- 本次未改 repository；F6 repository 的既有单测/集成覆盖来自 P0 提交，后续继续核对和补测。

## 调度验收清单

每个涉及 scheduler 的改动必须同时覆盖：

1. 账号筛选：平台、模型映射、失败/临时不可调、配额/阈值和 team+model 冷却；
2. 并发槽位：成功 acquire、满槽等待计划、优先级 admission 错误；
3. 失败排除：请求级 `ExcludedIDs`、failover 后不回选失败账号；
4. 粘性会话：命中、账号失效/不兼容/被冷却时清理或按 L guardian 语义保留；
5. 释放路径：`ReleaseFunc`、等待计划取消、sticky 失败重试均不泄漏槽位。

## 当前执行顺序

1. 先提交本清单作为移植证据；
2. 最小真实缺口优先处理 F4 `grok_observed_models` 的 L modelcatalog 兼容接线，避免引入 W 冻结的第二套 catalog 状态机；
3. 再补 F4/F8 调度定向测试与必要代码缺口；
4. 最后跑 service、transport/http unit；涉及 repository 时使用一次性数据库集成测试。
## 最终验收结论（2026-12-01）

- 收口基线：`32179f55a`（本任务唯一新增生产代码提交）；`64e046987` 为清单提交。本次只追加本节证据，不修改 `docs/PORT_PROGRESS.md`。
- F4：除冻结的 `grok_model_catalog_store`、`grok_model_diagnostics` 外，媒体、额度门控、搜索计数、上游失败分类、Team+Model 限流、流空闲、上游头部及模型观测能力均已由 L 现有实现覆盖。`grok_observed_models` 使用 L `OAuthModelSyncService` + `modules/modelcatalog` 等价替代，不引入冻结的第二套 catalog/diagnostics 状态机。
- F8：平台目录 `platform_catalog` 严格冻结；Command Code/Cline 协议、用量/余额、冷却和账号用量阈值停调已落地。`32179f55a` 补齐 Grok team+model/account+model 门控，并在 legacy/advanced 两条路径共享 eligibility。
- F6：`codex_import`、`group_models`、`proxies`、`users` handler，以及 `custom_admin_key_group_models`、`custom_account_proxy_selection` 和相关 repository 均已存在并接入 scoped 权限、事务重校验、敏感字段投影和一次性事务 DB 选择；未发现其它后端接口缺口。
- F7：配额自动重置、目标 credit 消费、恢复调度、referral client/service/repository、handler/routes 和调度热路径均已存在；`OpenAIReferralCell` 属前端阶段 8，不是本任务后端缺口。
- 调度验收：账号筛选、模型映射、阈值/临时冷却、并发槽位、请求级 `ExcludedIDs`、sticky 命中失效清理/重绑、等待计划和 `ReleaseFunc` 均有现有实现或本任务回归测试覆盖。
- 最终判断：除上述明确冻结项及 L 有意等价分叉外，没有其它非冻结 F4/F8/F6/F7 生产缺口。

### 最终测试证据

当前 `p7/fam`（`32179f55a`）定向 unit 原始输出：

```text
$ go test -tags=unit -count=1 -p 1 ./internal/application/service -run "Test(GrokTeamModelRateLimit|EvaluateAccountSchedulingThreshold|EvaluateAnthropicFableSchedulingThreshold|IsAccountSchedulingThresholdReason|RateLimitService_ApplyAccountSchedulingThreshold|ScopedCodex|ScopedAdminKey|ScopedAdminQuota|ScopedAdminOpenAI|ScopedAdminUsage|ScopedAdminReferral|ScopedAdminGrok|NormalizeAccountProxySelection)"
ok   github.com/DR-lin-eng/sub2api-no2api/internal/application/service 0.142s
$ go test -tags=unit -count=1 -p 1 ./internal/transport/http/handler/admin -run "Test(Scoped|OpenAIReferral)"
ok   github.com/DR-lin-eng/sub2api-no2api/internal/transport/http/handler/admin 0.104s
```

一次性 PostgreSQL/Redis 上的 repository 定向原始输出：

```text
$ go test -tags integration -count=1 -p 1 ./internal/infrastructure/repository/ -run "Test(ScopedAdminUpdateGroupModels|ScopedAdminListGroupModels|ScopedAdminCodexCandidates|ProxyOptions|SelectAccountProxy)"
ok   github.com/DR-lin-eng/sub2api-no2api/internal/infrastructure/repository 4.991s
$ go test -tags integration -count=1 -p 1 ./internal/infrastructure/repository/ -run "TestAccountRepoSuite/TestAutoEnableOpenAIOAuthAccountsAfterQuotaResetIsScoped"
ok   github.com/DR-lin-eng/sub2api-no2api/internal/infrastructure/repository 0.315s
```

本工作树在 `32179f55a` 上已有的 service/transport 全量 unit 证据：

```text
$ go test -tags=unit -count=1 -p 1 ./internal/application/service/...
ok .../internal/application/service 297.229s
ok .../internal/application/service/openai_ws_v2 3.022s
$ go test -tags=unit -count=1 -p 1 ./internal/transport/http/...
ok .../internal/transport/http/handler 73.655s
ok .../internal/transport/http/handler/admin 0.666s
ok .../internal/transport/http/dto 0.038s
ok .../internal/transport/http/quotaview 0.036s
ok .../internal/transport/http/supportchatasset 0.016s
ok .../internal/transport/http/managementmcp 0.311s
ok .../internal/transport/http/server 1.808s
ok .../internal/transport/http/middleware 0.153s
ok .../internal/transport/http/routes 7.830s
```

本轮再次启动 service 全量命令后被用户中断，未将中断计为新的通过；上面的全量结果是同一工作树、同一生产代码提交 `32179f55a` 的既有通过记录。`git diff --check` 通过，`PORT_PROGRESS` 未修改。
