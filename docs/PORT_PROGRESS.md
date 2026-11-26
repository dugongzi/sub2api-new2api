# 上游移植进度看板

> **唯一进度事实源。** 任何时刻想知道「做到哪、还剩什么、下一步做什么」，只看本文件，不必询问代理。
>
> - 真源 W：`Wei-Shaw/sub2api` @ `328db26f4`（VERSION 0.2.24）
> - 本地 L：分支 `sync/from-source-20261123`
> - 详细方案：[源仓库全量移植计划](UPSTREAM_FULL_PORT_PLAN_20261123.md)
> - 缺口甄别：[上游能力缺口逐文件甄别](UPSTREAM_GAP_AUDIT_20261125.md)
> - 最后更新：2026-11-26（P0 代理凭证脱敏、分组敏感字段、跨组导入收口完成；Usage Log 三字段与管理密钥 step-up 已闭环）

## 1. 总量与当前状态

| 工作块 | 规模 | 已完成 | 未开始 | 状态 |
| --- | ---: | ---: | ---: | --- |
| 功能族 F1–F9（原 95 NEW 清单内） | 9 族 | 6 族（含 1 个冻结） | F9 约 18 个单点 | 🟡 进行中 |
| **附录 D 漏列缺口** | **76 个文件**（82 甄别完毕） | **0** | **76** | 🔴 未开始 |
| 阶段 6 迁移重编 | 65 个（276 起） | 0 | 65 | ⚪ 未开始 |
| 阶段 7 Ent schema 差异 | 按字段 | 0 | — | ⚪ 未开始 |
| 阶段 8 前端 | 210 个文件 | 0 | 210 | ⚪ 未开始 |

口径说明：原清单 165（95 NEW / 70 EXISTS）来自 §2.1 符号正则，**结构性漏掉方法与私有函数**，实测另有 82 个文件（附录 D）。真实缺口面 = 165 + 82。

## 2. 功能族明细（F1–F10）

| 族 | 状态 | 说明 / 提交 |
| --- | --- | --- |
| F1 计费与结算 | 🟡 4/5 | `video_billing`(`433cbe673`)、`usage_billing_lane`(`a6bc68717`)、`billing_inflight_reservation`(`807aa0162`)、`service_tier_billing`(`4551389d3`)。`billing_token_cost_request` 归 F10 |
| F2 渠道监控 v2 | ⛔ 冻结 | 用户决策不迁移（见计划文档「F2 冻结记录」） |
| F3 Gemini 缓存 | ✅ 完成 | `062b6078e` |
| F4 Grok 扩展 | 🟡 部分 | `062b6078e`；`grok_model_catalog_store`、`grok_model_diagnostics` 冻结 |
| F5 插件系统 | ✅ 完成 | `38a05f71b`（97 文件；迁移 274/275） |
| F6 自定义管理员密钥 | 🟡 主链完成 | `062b6078e` + F7 补 scoped 链路；**step-up 2FA 全链路已闭合**（`f9a204d09` 后端门控、`67c813950` 前端接入）；**剩 4 个 scoped handler 待补**（见第 3 节安全止血） |
| F7 配额自动重置与推荐返利 | ✅ 后端完成 | `a0e7cd4ba`（38 文件）；前端组件留阶段 8 |
| F8 平台目录与调度阈值 | 🟡 大部分 | `707c42c51`/`951ba6ec3`/`be6ec6a9e`/`53b1619af`/`0ebbad1b0`；`platform_catalog` 冻结 |
| F9 其余单点 | ⚪ 未开始 | 约 18 个文件 |
| F10 推理强度分级定价 | ⚪ 未开始 | 含 `billing_token_cost_request` |

## 3. 下一步任务队列（按优先级）

### P0 — 安全止血（做之前项目即存在越权面）

路由与权限目录已就位、后端未做 scoped 裁剪，受限管理密钥持权限即可经 HTTP API 直接调用。详见 [甄别文档第 6 节](UPSTREAM_GAP_AUDIT_20261125.md)。

| 项 | 文件 | 状态 |
| --- | --- | --- |
| 代理凭证脱敏 | `handler/admin/custom_admin_key_proxies.go`、`service/custom_proxy_options.go`、`repository/custom_proxy_options.go`、`repository/custom_proxy_search.go` | ✅ 已完成 |
| 跨组导入收口 | `handler/admin/custom_admin_key_codex_import.go`、`service/custom_admin_key_codex_import.go`、`repository/custom_admin_key_scope.go`（`ScopedAdminCodexCandidates`/`scopedAdminBindGroups`） | ✅ 已完成 |
| 分组敏感字段 | `handler/admin/custom_admin_key_group_models.go`、`service/custom_admin_key_group_models.go`、`repository/custom_admin_key_group_models.go` + `GET /groups/:id/model-allowlist-candidates` 路由 | ✅ 已完成 |
| 响应字段裁剪 | `handler/admin/scoped_admin_{usage,subscription,content}_response.go` | ✅ 已完成 |
| 用户字段白名单 | `handler/admin/custom_admin_key_users.go` | ✅ 已完成 |
| 分组容量过滤 | `repository/custom_admin_key_group_capacity.go` | ✅ 已完成 |
| 代理自动选择 | `repository/custom_account_proxy_selection.go` + `service/custom_admin_key_proxy_selection.go` 的 `random`/`least_used`（**须按 §4.1 物化 W 原文重做，现为擅自裁剪**） | ⚪ 未开始 |

**P0 第一批（2026-11-25，安全字段裁剪）完成明细**：新增 `scoped_admin_{usage,subscription,content}_response.go`、`custom_admin_key_users.go`、`custom_admin_key_group_capacity.go`；接线 `usage_handler.go`、`subscription_handler.go`（含 `Assign`/`Extend` 幂等缓存的投影，新增 `executeAdminIdempotentJSONWithProjection`）、`promo_handler.go`、`announcement_handler.go`、`user_handler.go`（List/GetByID/UpdateBalance）、`group_capacity_service.go`（scoped 分支）。

§4.1 差异报告（import 归一化后逐行比对）：

| 文件 | W 行 | L 行 | 仅 W 有 | 仅 L 有 | 结论 |
| --- | ---: | ---: | ---: | ---: | --- |
| `scoped_admin_usage_response.go` | 97 | 97 | 0 | 0 | **已补齐 3 字段**（`native_compaction_v2`、`upstream_reasoning_effort`、`upstream_request_id`）。随三个持久字段一并落地：迁移 276/277、`service.UsageLog`/`dto.AdminUsageLog` 字段、四条 INSERT 路径与扫描回填、受限密钥显式 allowlist |
| `scoped_admin_subscription_response.go` | 65 | 65 | 0 | 0 | 完全一致 |
| `scoped_admin_content_response.go` | 47 | 47 | 0 | 0 | 完全一致 |
| `custom_admin_key_users.go` | 47 | 49 | 1 | 0 | 裁剪 `restrict_public_groups`（本地 `service.User` 无该字段）；L 多 2 行为声明注释 |
| `custom_admin_key_group_capacity.go` | 37 | 41 | 8 | 9 | 全为 import 别名（`group`→`groupent`、`predicate`→`dbpredicate`）+ `group.ByID()`→`dbent.Asc(groupent.FieldID)`（本地 ent 无 `ByID` order option） |

三处裁剪均**减少**受限密钥可见字段，不扩大授权面；已在代码注释与上表双重登记。验证：`go build -gcflags=-e ./...` EXIT=0；`go test ./internal/transport/http/... ./internal/infrastructure/repository/... -count=1` 全 ok。

**2026-11-26 更新（Usage Log 三字段闭环）**：`scoped_admin_usage_response.go` 的 3 字段缺口已消除，不再是裁剪项，改为与 W 等价的显式 allowlist。同批完成：

| 层 | 内容 | 验证 |
| --- | --- | --- |
| 迁移 | `276_add_usage_log_persistent_fields.sql`（3 列）、`277_add_usage_log_upstream_request_id_index_notx.sql`（部分索引） | 真实 PostgreSQL 应用成功 |
| 实体/服务 | `UsageLog.NativeCompactionV2` / `RequestedReasoningEffort` / `UpstreamRequestID` | 编译通过 |
| 仓储 | 四条 INSERT 路径（single/batch/best-effort/no-result）+ SELECT 扫描回填 | 真实 PG 集成测试 8 子用例全绿 |
| 写入时机 | native 标记在异步 goroutine 前拍成标量（responses + cyber policy）；requested 在策略改写前采集（HTTP、WS ingress、WS v2 passthrough） | 单测 + 真实上游帧行为测试 |
| 上流读取 | `upstream_request_id` 只从账户 `extra.upstream_request_id_header` 指定的直接上游响应头取，WS 不记录 | 端到端落库断言 |
| 账户配置 | `upstream_request_id_header` 在 create/update/bulk-update/批量逐条/apply-oauth 五处写入前校验 | 边界测试 4 组 |
| 权限投影 | 普通用户只见 requested（历史行回退 effective）与 native；全权管理员另见 `upstream_reasoning_effort`（仅规范化后与用户可见值不同才输出）与 `upstream_request_id` | dto/admin 单测 |

**2026-11-26 补充（管理密钥 step-up 2FA 全链路闭合）**：移植时漏掉的两层门控已补回，并与 W 行为对齐。

| 层 | W 原文 | 本地修复 | 提交 |
| --- | --- | --- | --- |
| 路由 | `POST /admin-api-key/regenerate`、`DELETE /admin-api-key` 挂 `gin.HandlerFunc(stepUpAuth)` | 原仅 `AdminSessionOnly()`，现补 `gin.HandlerFunc(stepUpAuth)`；保留本地更严的会话约束，两道并存 | `f9a204d09` |
| Handler | `GetAdminAPIKey` / `RegenerateAdminAPIKey` / `DeleteAdminAPIKey` 首行 `if !requireAdminKeyJWT(c) { return }` | 三个 handler 全部补回；原先直接访问 `c.Request.Context()`，nil 上下文时 panic | `f9a204d09` |
| 前端 | `SettingsView.vue` 用 `settingsStepUp.run(...)` 包裹密钥轮换/删除 | `useSettingsAdminApiKeys` 五处调用（创建/更新/轮换/吊销/删除旧版）全部包进 `stepUp.run()`，catch 识别 `StepUpCancelledError` | `67c813950` |

`step_up_enabled` 默认关闭时（`middleware/step_up.go` 直接放行）行为与修复前一致；开关打开后，上述操作会正确弹出 `TotpStepUpDialog`（`SettingsPage.vue` 已挂载）而非 403 死锁。验证：`go build ./...` EXIT=0；routes / handler/admin / middleware 三个包 unit 全 ok；`pnpm run typecheck` EXIT=0；admin-settings 目录 22 文件 154 用例全绿。

同批顺带修正移植遗留的测试期望值错位（不影响生产逻辑）：Grok 默认模型 14 处断言 `grok-4.5`→`grok-4.6`、设置合并覆盖率测试漏记 `AccountSchedulingThresholds`、StepUp 路由测试缺管理员角色、H1 安全边界按 W 语义收紧旧版密钥状态读取断言。

**2026-11-26 补充（P0 代理凭证脱敏完成）**：补齐上游 4 个文件，堵住受限管理密钥经 `GET /admin/proxies`、`/proxies/all`、`/proxies/:id` 读取代理用户名与密码的实际泄露。

| 层 | 内容 |
| --- | --- |
| Handler | `custom_admin_key_proxies.go`：`scopedProxyOption` 显式 7 字段白名单；`scopedAdminProxyRead` 处理权限校验、分页上限 100、`ids` 批量上限 100、`/all` 无分页时全池随机抽样（`Cache-Control: no-store`）；`List`/`GetAll`/`GetByID` 首行短路接入 |
| Service | `custom_proxy_options.go`：`ListProxyOptions` / `SampleProxyOptions` 通过接口断言转发到 repository（与上游一致，不进 `AdminService` 接口） |
| Repository | `custom_proxy_options.go`：`ListOptions` 用 ent `Select` 只投影 7 列；`SampleOptions` 过滤 active + 未过期后 `ORDER BY RANDOM() LIMIT 50`；`custom_proxy_search.go` 数字关键词同时匹配端口与 ID |

验证：`go build ./...` EXIT=0；handler/admin 全量 unit ok；service 与 repository 的 Proxy 相关 unit ok；真实 PostgreSQL（testcontainers）集成测试 3 组全绿，其中断言库内已存 `secret-user`/`secret-password` 时投影结果仍为空串。

**2026-11-26 补充（P0 分组敏感字段完成）**：补齐上游 3 个文件 + 路由接线，堵住受限管理密钥经 `GET /admin/groups`、`/groups/all`、`/groups/:id`、`PUT /groups/:id` 读取或改写分组备注、倍率等敏感配置。

| 层 | 内容 |
| --- | --- |
| Handler | `custom_admin_key_group_models.go`：`ScopedAdminKeyGroupModels` 挂在 `/admin/groups` 组上，按 `c.FullPath()` 接管列表、详情、候选与 `PUT /:id`；列表/详情只投影 `id/name/platform/status`（+ 命中 `groups.models.read` 时附 `model_allowlist`）；写入口只接受唯一字段 `model_allowlist`（64KB 上限 + `DisallowUnknownFields`） |
| Service | `custom_admin_key_group_models.go`：`ScopedAdminUpdateGroupModels` 先校验模型数量（≤1024）与单项（非空、≤512），再经仓储写库并失效分组鉴权缓存；`ScopedAdminListGroupModels` 仅做接口断言转发 |
| Repository | `custom_admin_key_group_models.go`：更新走事务 + `FOR UPDATE` 行锁，锁内重新校验 `groups.models.write` 与平台，只 `SetModelAllowlist` 并写 `scheduler_outbox`；列表在 SQL 内按 `RulesFor(models.read)`∪`RulesFor(list.read)` 规则构造 predicate，白名单仅为命中 `models.read` 的行二次加载 |
| 路由 | `routes/admin.go` 的 `registerGroupRoutes` 挂 `groups.Use(h.Admin.Group.ScopedAdminKeyGroupModels)`，新增 `GET /:id/model-allowlist-candidates`（旧 `models-list-candidates` 保留给现有前端，候选逻辑复用同一处理器） |

本地适配（不减权限）：省略上游 `isSimpleMode` / `rejectUnsupportedSimpleModeOperation` / `ValidateSimpleModeGroupOperation` 分支 —— 本地 `GroupHandler` 未接入 `RunMode` 配置，simple mode 属尚未移植能力；`group.ByID()` 改成 `dbent.Asc(groupent.FieldID)`；`infraerrors` 走 `internal/shared/errors`。候选接口上游已将 `models-list-candidates` 从受限路径表移除，本地 `adminaccess.RouteAllowed` 同样未登记该旧路径，受限密钥无法经它绕过分组范围。

验证：`go build ./...` EXIT=0；`go test -tags=unit ./internal/transport/http/handler/admin -run TestScopedAdminGroupModels` 5 组全绿；`go test -tags=unit ./internal/transport/http/server/routes -run TestScopedAdmin` 2 组全绿（含真实 `RegisterAdminRoutes` 接线断言）；真实 PostgreSQL（testcontainers）集成测试 4 组全绿（断言写入后备注/倍率不变、outbox 落一条、越权分组 404、列表总数只含授权分组且仅授权行带白名单）。

**2026-11-26 补充（P0 跨组导入收口完成）**：受限管理密钥此前经 `POST /admin/accounts/import/codex-session` 直接落到完整导入器（`ImportCodexSession`），可用 `group_ids` 把账号写进未授权分组，也可借导入改倍率、跳过混合渠道检查。现改为独立受限导入链路。

| 层 | 内容 |
| --- | --- |
| Handler | `custom_admin_key_codex_import.go`：`scopedAdminImportCodexSession` 强制 `group_ids` 非空、禁止 `confirm_mixed_channel_risk`、只放行 `credential_extras` 的 `base_url`/`model_mapping` 与 3 个具名 `extra`；幂等 scope 绑定 KeyID + 策略摘要；响应只回 `index/action/account_id`，不回候选名称或任何已有凭证 |
| Handler 接入 | `custom_admin_key_accounts.go` 的拦截器由 `h.ImportCodexSession(c)` 改为 `h.scopedAdminImportCodexSession(c)`（**这就是越权入口本身**） |
| Service | `custom_admin_key_codex_import.go`：`ScopedAdminCodexAccounts`（Candidates/Create/Update）；`scopedCodexPermissions` 把凭证键、extra 键逐项映射到 `accounts.credentials`/`accounts.schedule`/`accounts.network`；`ScopedAdminCreateCodex` 要求 OAuth + 明确分组 + `rate_multiplier == 1` + 不跳过风险检查，并逐个分组校验 `AllowsGroup`；`ScopedAdminUpdateCodex` 在锁内复查、只接受与现值相同的倍率、分组走 `scopedAdminMergeGroups` 合并 |
| Repository | `custom_admin_key_scope.go` 补 `ScopedAdminCodexCandidates`（只投影 4 个身份字段，逐级匹配 account_user → user → email → access → account，且限定在 `accounts.credentials` 授权范围内）与 `scopedCodexIdentityPredicates`；`BindGroups` 在受限身份下改走 `scopedAdminBindGroups`，只增删变化关联以保留不可操作分组的优先级与创建时间 |

本地适配：`CreateAccountInput` / `UpdateAccountInput` 补 `ProxyMode` 字段（与 W 一致，仅受限写入读取），`scopedAdminCreateTransaction` 随之改回 2 参；`dbaccount.ByID(entsql.OrderDesc())` 改为 `dbent.Desc(dbaccount.FieldID)`（本地 ent 无该 order option）。自动代理选择仍按 P0-4 未移植处理：`random`/`least_used` 返回 `PROXY_AUTO_SELECTION_UNAVAILABLE`，不会静默降级为直连。

验证：`go build ./...` EXIT=0；`go test -tags=unit ./internal/application/service -run TestScopedCodex` 4 组全绿（每个缺失权限、越权/空分组、非 OAuth、非 1 倍率、跳过风险检查、非白名单 extra/凭证字段逐项断言）；`go test -tags=unit ./internal/transport/http/handler/admin -run TestScopedCodexImport` 3 组全绿（含「必须调用受限创建而非完整处理器」与「更新分支不泄露候选凭证」）；真实 PostgreSQL（testcontainers）`TestScopedAdminCodexCandidatesRespectGroupTypeAndPlatformScope` 通过（授权组内 openai oauth 命中、跨组/apikey/anthropic 均不命中、候选不含 refresh_token、无规则时返回空集）。


### P1 — 计费正确性

| 项 | 问题 |
| --- | --- |
| `repository/billing_inflight_cache.go` | 100% 缺失；在途预留全程 fail-open，**透支保护实际不存在** |
| `service/grok_search_count.go` | `OpenAIForwardResult.SearchCount` 是死字段，Grok 多次搜索全按 1 结算（**漏收**） |
| `repository/usage_billing_batch_repo.go` | 接口有、infrastructure 零实现，`NewUsageBillingLaneCombiner` 无调用点 |

### P2 — 上游 400 硬故障

`service/ollama_cloud_messages_max_tokens.go`、`service/openai_gateway_ollama_cloud_max_tokens.go`（DeepSeek 经 ollama.com 走 Anthropic Messages 缺 max_tokens 收敛）

### P3 — 传输可靠性

`repository/http_upstream_keepalive{,_linux,_other}.go`（三文件 + `newUpstreamDialer` 接线）、`service/gateway_upstream_transport_error.go`

### P4 — 其余附录 D 缺口

PARTIAL 33 个按缺失率降序；REAL_GAP 剩余按功能族成组（成组约束见甄别文档第 8 节，26 个文件必须成组落地）。

## 4. 附录 D 缺口分布（76 个需动手）

| 判定 | 数量 | 处理 |
| --- | ---: | --- |
| REAL_GAP | 43 | 需从 W 移植（service 27 / handler 9 / repository 7） |
| PARTIAL | 33 | 按缺失点补，禁止整文件覆盖 |
| EQUIV | 5 | ✅ 已关闭，无需动作 |
| N/A | 1 | ⛔ F2 冻结 |

## 5. 已知风险与技术债

| 项 | 状态 |
| --- | --- |
| F5/F7 已交付 135 文件未按 §4.1 回溯审计 | 已抽查 46 个 go 文件（A 级 34 / B 级 11 / C 级 1），见 `docs/upstream-audit-20261125/trace-report.csv`；其余待补 |
| `validate_plugins.go`(18 行) | W 无对应文件，100% 本地自写（C 级），需人工审 |
| `custom_admin_key_scope.go` 缺 82 行 | ✅ 已关闭（2026-11-26）：`ScopedAdminCodexCandidates` / `scopedCodexIdentityPredicates` / `scopedAdminBindGroups` 已随「跨组导入收口」补齐，`BindGroups` 在受限身份下改走差分绑定 |
| `custom_admin_key_openai.go` 缺 32 行 | `scopedQuotaDTO` + `scopedOpenAIQuota` 端点未移植（对应路由未注册，故为能力缺失非泄露） |
| ✅ **已关闭**：UsageLog 缺 3 个 W 字段 | 曾为观测性缺口（非安全）。W `service.UsageLog` 有 `NativeCompactionV2 bool`、`UpstreamRequestID *string`（内存字段，不入 ent schema）；W `dto.AdminUsageLog` 有 `UpstreamReasoningEffort *string`（由 `adminUpstreamReasoningEffort(l)` 派生）。已于 `6b0548601` 随迁移 276/277 与四条 INSERT 路径补齐，全权管理员与受限密钥均可按 W 语义看到对应字段（受限密钥经显式 allowlist） |
| F5/F7 端到端验证 | 未做（需真实环境），见计划文档 §6 |
| 既有测试失败复核（2026-11-26） | `go test ./internal/transport/http/...` **已全绿**：`api_contract_test.go` 的 3 例期待值按 W 补齐（`native_compaction_v2`、`plugin_management_enabled`、`default_platform_quotas` 补 `cline`/`command_code`、`account_scheduling_thresholds`）；`TestContentModerationRuntimeSnapshotRefreshFailureKeepsStaleConfig` 按 W `b42157a72` 取回 `Eventually` 闭包内的重复 `Check`。**余 3 例 Windows 环境例外，未改断言**：① `TestOpenAIUsageBackgroundHandshakeLimitAndNoObserverCap` 要求 1000 条并发握手峰值恰好 1000（本地独有，W 无 `openai_usage_sync*`）；② `TestCodexExperimentalTLSHandshakeConcurrentConnections1600` 本机 loopback 拒绝 1600 并发连接；③ `TestCodexExperimentalDiagnosticIsRateLimitedAndRedacted` 断言日志文件权限 `0600`，Windows 恒为 `0666`（`http_upstream_test.go:172`）。三者均需单独立项改为可配并发或按平台跳过 |

## 6. 验证命令

```sh
# 文档校验（仓库根目录）
sh ./tools/check-docs.sh

# 后端（backend/ 目录，容器内执行）
go build ./...
go test ./internal/application/service/... -count=1
go test ./internal/transport/http/... -count=1
go test ./internal/infrastructure/repository/... -count=1

# 移植溯源审计（仓库根目录）
pwsh -File tools/check-port-trace.ps1 -W <W仓库路径> -Sha 328db26f4 -Commits <commit列表>
```

## 7. 更新约定

1. 每批移植提交时同步更新本文件第 1、2、3 节。
2. 状态图例：✅ 完成 / 🟡 进行中 / ⚪ 未开始 / ⛔ 冻结。
3. 「已完成」只按计划文档 §4.1 判定标准计入：差异为 0 或全部登记在 import 映射 + 适配点内；落盘行数少于 W 原文且未声明裁剪的，不得计入。
