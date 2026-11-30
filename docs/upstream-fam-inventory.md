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
| `service/grok_team_rate_limit.go` | 同名 L 文件已接入 | W team+model 内存冷却已存在；继续确认 legacy scheduler 与 sticky/失败排除路径。 |
| `service/grok_stream_idle.go` | 同名 L 文件已有 | L 增加 `GatewayFailureScopeRequest`，属于本地故障作用域增强；保留。 |
| `service/grok_upstream_headers.go` | 同名 L 文件已有 | `CLIUserAgent` → `CLIUserAgentForVersion` 是 L 共享 xai API 适配；行为目标相同。 |
| `service/grok_observed_models.go` | L 无同名文件 | **非冻结真实缺口**：W 的失败落库、账号级单飞、请求路径 TTL 短路需接入 L 现有 `modules/modelcatalog` / OAuth model sync，不新建第二套快照。 |
| `repository/account_repo_grok_models.go` | L 无同名文件 | 与 observed-model CAS 绑定；在 service 端口确定后补最小仓储能力或按 L modelcatalog 仓储等价实现关闭。 |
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