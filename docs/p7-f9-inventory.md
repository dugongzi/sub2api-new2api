# F9 单点清单（主看板汇总用）

W `328db26f4`，L 基线 `a2f8b7f9a`。下表是基线判断，不是完成声明。范围取[移植计划](UPSTREAM_FULL_PORT_PLAN_20261123.md)阶段 3「其余单点」实际点名的 22 个文件，而不是按「约 18」截断。逐个按完整 W 路径与附录 A/B 和 `upstream-audit-20261125/verdicts.csv` 交叉检查：22 项均在 A，无一直接属于 D；同名 handler 不能抵消 service。B 是各族的配套 hunk，不能因为一个通用文件被其他族修改就认定该文件全部一致。

路径缩写：W 列相对 `backend/internal/service/`，L 列相对 `backend/internal/application/service/`；`同名` 表示 L 此目录下的同名文件。

| W 路径 | L 路径 | 判定 | 证据和处理方式 |
| --- | --- | --- | --- |
| `vertex_locations.go` | 同名 | 一致 | 区域选择与倍率文件逐字相同；账号与批图调用见 `26c8858d1`。 |
| `ratelimit_bedrock.go` | 同名 | 一致 | 逐字相同；与 Bedrock 限流调用一起落于 `75f060f87`。 |
| `service_tier_billing.go` | 同名、`openai_gateway_usage.go` | F1，有意分叉 | Anthropic 使用 ForwardResult；OpenAI 在 RecordUsage 按观测档位只降不升。 |
| `upstream_request_id.go` | 同名 | 一致 | 实现差异仅 import；响应头读取、校验和用量采集见 `6b0548601`。 |
| `subscription_bulk_action.go` | service + admin handler/routes | ✅ 后端最小接线已补 | `448297c40`：补 `POST /admin/subscriptions/bulk-action`、请求校验、两分钟执行预算和既有幂等协调；service unit、handler validation、route registration 通过。管理端分配及批量操作已在 `e76d51b35` 接入。 |
| `model_plaza_service.go` | `channel_plaza.go` | F10，有意分叉 | 由 ChannelService.ListPlazaGroups 按登录用户可见范围投影价格；不另建 ModelPlazaService。 |
| `provider_profile.go` | 同名 | 有意分叉 | `4ec1dced2`、`00ae40a72` 已接入端点判断；保留 L 平台。 |
| `seedance.go` | 同名 | 文件一致，链路 PARTIAL | 文件逐字相同；新公共端点和视频结算属任务 6（W `aba34524f`）。 |
| `json_escape_probe.go` | `shared/apicompat/codex_call_output_probe.go` + service wrapper | ✅ 已下沉 | `9eadaf25c`：保留 service 兼容入口，实际 escape probe 与 W candidate gate 位于 shared/apicompat。 |
| `content_moderation_engines.go` | `content_moderation*.go` | REAL_GAP，任务 6 | 独立引擎档案与迁移 292 一并交付（W `783a0a983`）。 |
| `credentials_sanitize.go` | 同名 + `account_service.go` | ✅ 核心落库路径已补 | `b26e63265`：`AccountService.Create/Update` 接入 W 清洗；admin create/update/bulk 与 Grok OAuth 路径已有清洗。新增创建/更新落库测试通过。 |
| `command_code.go` | 同名、`command_code_routing.go` | F8 | 本地按分层注册 Command Code；平台和路由归 F8。 |
| `cyber_policy_allowlist.go` | `openai_cyber_policy.go` 等 | REAL_GAP，任务 6 | 新管理设置与 log-only 会改变封禁语义，不是单点（W `6a69dd051`）。 |
| `backup_retention.go` | 同名 | PARTIAL | `052319b2a` 仅移植记录锁，未启用月度归档；月度归档需要新保留策略及配置，W `a9ff66338`。 |
| `opencode_go_usage.go` | 同名 | 一致（适配导入） | 后台刷新、分组共享与 repo/admin 接线已在 `8b0034ca2`。 |
| `openai_ws_session_preemption.go` | `openai_ws_execution_scope.go`、WS ingress | REAL_GAP | 已有线程与 lane 键；没有 owner 注册、原子续租及旧连接取消，不把隔离键当作抢占实现。 |
| `openai_cyber_transcript.go` | 同名、`openai_cyber_session_block.go` | PARTIAL | 前缀 helper 文件相同；需核对实际阻断查询/记录与任务 6 风控边界。 |
| `openai_call_output_probe.go` | `shared/apicompat/codex_call_output_probe.go` + service wrapper | ✅ 最小缺口已补 | `9eadaf25c`：按 W handler:1745-1762 将 JSON ASCII `\u` escape-aware candidate gate 下沉 shared；HTTP Responses、WS ingress 和 service Forward 共用 `NormalizeCodexCallOutputBootstrap`；补 escaped type/name 测试。 |
| `openai_guardian_affinity.go` | 同名 | 一致（适配导入） | HTTP Responses/WS 调度和父线程亲和已在 `3fd5305c3`。 |
| `openai_images_b64_backfill.go` | `openai_images_response_files.go` 等 | PARTIAL | L 强制图片桥接的 URL 转换不等于 W 账号开关。账号设置/UI 和公开目的地下载需一并交付（W `3c53ba01a`、`c227863d5`）。 |
| `openai_models_list.go` | 同名、`openai_codex_models_service.go` | ✅ 一致（L 缓存适配） | W/L 11 个函数逐函数核对，逻辑语句一致；L 额外统一 manifest/API-key cache 与 modelcatalog 适配，生产 handler 和 Codex mapping 均已接线。 |
| `ollama_cloud_usage_rate_limit_probe.go` | 同名 | 一致 | 差异为来源注释；与 429 和 CAS 后台探测已在 `8b0034ca2`。 |


## 约 18 个工作单元的路径依赖

“约 18 个”按可独立验证的工作单元估算，不按 W 文件名机械计数。下列顺序是依赖顺序；已完成/归属其他族的项保留在清单中，但不重复移植。

| 顺序 | 工作单元 | W → L 路径 | 前置依赖 | 当前处理 |
| ---: | --- | --- | --- | --- |
| 1 | 凭据清洗落库 | `service/credentials_sanitize.go` → `application/service/credentials_sanitize.go` | 无 | ✅ `b26e63265`：创建/更新核心落库路径已接入并测试；admin/OAuth/批量路径已有清洗。 |
| 2 | 上游请求 ID | `service/upstream_request_id.go` → 同名 | 账号 Extra、UsageLog 投影 | 已由 `6b0548601` 落地，复验调用链。 |
| 3 | Vertex 区域与计价 | `service/vertex_locations.go` → 同名 | Vertex service-account / cached content | 已一致，保留回归证据。 |
| 4 | Bedrock 限流语义 | `service/ratelimit_bedrock.go` → 同名 | Bedrock gateway error 分类 | 已一致，保留回归证据。 |
| 5 | Service tier 结算 | `service/service_tier_billing.go` → 同名 + `openai_gateway_usage.go` | F1 计费结果、Anthropic ForwardResult | 归 F1；不重复改动。 |
| 6 | Provider profile | `service/provider_profile.go` → 同名 | 平台 profile、端点解析 | 已由 P6 落地；保留 L 平台扩展。 |
| 7 | Command Code 路由/用量 | `service/command_code.go` → 同名及 `command_code_*` | F8 平台常量、协议路由、配额 | 归 F8；不重复改动。 |
| 8 | OpenCode Go 用量 | `service/opencode_go_usage.go` → 同名 + handler/repository | OpenCode 平台、CAS/刷新任务 | 已由 `8b0034ca2` 成组落地，复验即可。 |
| 9 | Ollama Cloud 限流探测 | `service/ollama_cloud_usage_rate_limit_probe.go` → 同名 + reset/CAS | Redis CAS、Ollama usage snapshot | 已由 `8b0034ca2` 成组落地，复验即可。 |
| 10 | Guardian 父线程亲和 | `service/openai_guardian_affinity.go` → 同名 + WS/Responses 调度 | Codex execution scope、账号调度 | 已由 `3fd5305c3` 落地，复验即可。 |
| 11 | Cyber transcript 保护 | `service/openai_cyber_transcript.go` → 同名 + `openai_cyber_session_block.go` | session block key、风险策略 | PARTIAL：W/L helper 一致，但 L 缺 transcript store/query consumer；跨层交任务 6。 |
| 12 | Function-call output 探针 | `service/openai_call_output_probe.go` → shared/apicompat + Responses/WS | Responses input 解析、工具名前缀 | ✅ `9eadaf25c`：shared escape-aware gate；HTTP Responses、WS ingress、Forward 共用。 |
| 13 | Codex/上游模型列表 | `service/openai_models_list.go` → 同名 + `openai_codex_models_service.go` | manifest cache、modelcatalog | ✅ 逐函数核对一致；P6 cache/modelcatalog 适配保留。 |
| 14 | 图片 URL→base64 回填 | `service/openai_images_b64_backfill.go` → 图片响应链 | 账号 Extra 开关、公开目的地下载、SSRF 防护 | PARTIAL：L 有通用回填和 SSRF 防护，但缺 W account Extra 开关/UI；交阶段 8/整功能，不在本轮拆半。 |
| 15 | WS 会话抢占 | `service/openai_ws_session_preemption.go` → WS ingress/state store | Redis claim/refresh/delete、execution scope | **REAL_GAP**；先补 cache 端口与最小本地抢占测试，再接 ingress。 |
| 16 | 订阅批量操作 | `service/subscription_bulk_action.go` → service + admin handler/routes | subscription repository、权限目录 | ✅ `448297c40`：后端端点、校验、幂等和执行预算已接线；`e76d51b35` 补齐管理页，`32708f5c6` 补齐双语文案。 |
| 17 | Backup retention 月度归档 | `service/backup_retention.go` → 同名 + backup repo/config | backup records lock、archive metadata、retention settings | 当前仅记录锁；月度归档依赖整功能，暂不伪装成已完成。 |
| 18 | 模型广场/审核/Seedance 边界组 | `service/model_plaza_service.go`、`content_moderation_engines.go`、`seedance.go`、`cyber_policy_allowlist.go` → L 对应 feature | F10、TypeSafe/风控/Seedance 公共 API | 模型广场是 L 有意分叉；其余三项归任务 6 后期整功能，不在本单点拆半移植。 |

因此，F9 的实际执行口径是：先完成 1、11、12、14、15、16 等仍有真实消费者的单点；2–10、13 已由此前族任务落地的只做证据复核；17–18 按整功能边界登记，不将不完整 hunk 标成完成。


## F9 本轮增量证据

| 提交 | 范围 | 验证 | 边界 |
| --- | --- | --- | --- |
| `9eadaf25c` | shared/apicompat 转义安全预检；service wrapper 保留兼容入口 | `go test -tags unit ./internal/shared/apicompat ./internal/application/service -run 'Test(MayContainCodexCallOutputCandidateUnicodeEscapes\|NormalizeCodexCallOutputBootstrapEscapedDiscriminators\|NormalizeCodexPageContextEscapedDiscriminators\|ResponsesInputHasFunctionCallOutputNamed\|JSONMayEscapePlainASCII)$' -count=1`：两包 PASS | 未改 `PORT_PROGRESS.md`；跨层 cyber transcript、图片开关仍留 task6/阶段 8 |
| `448297c40` | 管理端订阅 bulk-action 后端最小接线 | handler validation、route registration、`go test -tags unit ./internal/application/service -run '^TestBulkSubscriptionAction'` 全部 PASS | 后续 UI 及 API 已在集成点 `04e20c7be` 通过 36 个订阅测试 |


`bddf55543` 把订阅批量操作的两分钟执行期限交给幂等协调器，并将批量分配限制为 1 至 100 个正数用户 ID。`7d1214966` 和 `3a59ef3bf` 补充部分成功、幂等存储故障及请求校验的回归。集成点 `e11a73ed8` 的 5 组 handler 测试全部通过，包耗时 `0.048s`。

## 跨层整功能的基线分工

下表记录 `a2f8b7f9a` 时的交接原因。随后 `5ef97f15e`、`c9823d584` 补齐 transcript 写入和查询，`f0f4b625d` 接通 WS 会话抢占。最新状态见 [主看板 F9 清单](PORT_PROGRESS.md)。

以下项目不在 F9 拆分为半成品：

| 项目 | W/L 证据 | 交接原因 |
| --- | --- | --- |
| Cyber transcript store/query | W `openai_cyber_session_block.go` + handler `buildCyberSessionBlock`；L 只有显式 session block store | 需要 repository 接口、Redis 记录/查询、handler 写入和风控行为一起验证；与 task6 风控白名单/log-only 语义相连。 |
| Images URL→`b64_json` account switch | W `3c53ba01a`/`c227863d5`；L 已有通用响应回填但无 `images_url_to_b64_json` Extra/UI | 需要 account create/edit、前端 en/zh i18n、公开目的地下载和非流式/伪流式行为一起验收。 |
| WS session preemption | W `openai_ws_session_preemption.go` + gateway cache + WS handler；L 只有 execution scope | 需要跨实例 Redis owner、客户端关闭帧、取消/重连和 failover 终态一起验收。 |
| Backup monthly archive | W `backup_retention.go` + `backup_service.go`；L 只有记录写锁 | 需要 BackupRecord/setting/checkpoint/清理策略完整引入，不适合单文件 hunk。 |

本表没有新增冻结项。F2、Grok 目录存储/诊断及 `platform_catalog` 仍归原族冻结，不能拿来关闭 F9 的非冻结缺口。后期整功能不等于已实现。
