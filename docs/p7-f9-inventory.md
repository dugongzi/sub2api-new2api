# F9 单点清单（主看板汇总用）

W `328db26f4`，L 基线 `a2f8b7f9a`。下表是基线判断，不是完成声明。范围取[移植计划](UPSTREAM_FULL_PORT_PLAN_20261123.md)阶段 3「其余单点」实际点名的 22 个文件，而不是按「约 18」截断。逐个按完整 W 路径与附录 A/B 和 `upstream-audit-20261125/verdicts.csv` 交叉检查：22 项均在 A，无一直接属于 D；同名 handler 不能抵消 service。B 是各族的配套 hunk，不能因为一个通用文件被其他族修改就认定该文件全部一致。

路径缩写：W 列相对 `backend/internal/service/`，L 列相对 `backend/internal/application/service/`；`同名` 表示 L 此目录下的同名文件。

| W 路径 | L 路径 | 判定 | 证据和处理方式 |
| --- | --- | --- | --- |
| `vertex_locations.go` | 同名 | 一致 | 区域选择与倍率文件逐字相同；账号与批图调用见 `26c8858d1`。 |
| `ratelimit_bedrock.go` | 同名 | 一致 | 逐字相同；与 Bedrock 限流调用一起落于 `75f060f87`。 |
| `service_tier_billing.go` | 同名、`openai_gateway_usage.go` | F1，有意分叉 | Anthropic 使用 ForwardResult；OpenAI 在 RecordUsage 按观测档位只降不升。 |
| `upstream_request_id.go` | 同名 | 一致 | 实现差异仅 import；响应头读取、校验和用量采集见 `6b0548601`。 |
| `subscription_bulk_action.go` | service + admin handler/routes | ✅ 后端最小接线已补 | `448297c40`：补 `POST /admin/subscriptions/bulk-action`、请求校验、两分钟执行预算和既有幂等协调；service unit、handler validation、route registration 通过。前端按钮/UI 属阶段 8，不在本次后端单点接线内。 |
| `model_plaza_service.go` | `channel_plaza.go` | F10，有意分叉 | 由 ChannelService.ListPlazaGroups 按登录用户可见范围投影价格；不另建 ModelPlazaService。 |
| `provider_profile.go` | 同名 | 有意分叉 | `4ec1dced2`、`00ae40a72` 已接入端点判断；保留 L 平台。 |
| `seedance.go` | 同名 | 文件一致，链路 PARTIAL | 文件逐字相同；新公共端点和视频结算属任务 6（W `aba34524f`）。 |
| `json_escape_probe.go` | 同名 | 文件一致 | JSON 转义探针逐字相同；不能据此推断每个消费者一致。 |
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
| `openai_models_list.go` | 同名、`openai_codex_models_service.go` | 分叉，待核对 | `fbb4fc99a` 已合并 manifest 缓存，L 还有目录发现；不能按文件名关闭其他差异。 |
| `ollama_cloud_usage_rate_limit_probe.go` | 同名 | 一致 | 差异为来源注释；与 429 和 CAS 后台探测已在 `8b0034ca2`。 |


## 约 18 个工作单元的路径依赖

“约 18 个”按可独立验证的工作单元估算，不按 W 文件名机械计数。下列顺序是依赖顺序；已完成/归属其他族的项保留在清单中，但不重复移植。

| 顺序 | 工作单元 | W → L 路径 | 前置依赖 | 当前处理 |
| ---: | --- | --- | --- | --- |
| 1 | 凭据清洗落库 | `service/credentials_sanitize.go` → `application/service/credentials_sanitize.go` | 无 | **当前移植**：创建、更新、OAuth/批量写入路径逐一验证。 |
| 2 | 上游请求 ID | `service/upstream_request_id.go` → 同名 | 账号 Extra、UsageLog 投影 | 已由 `6b0548601` 落地，复验调用链。 |
| 3 | Vertex 区域与计价 | `service/vertex_locations.go` → 同名 | Vertex service-account / cached content | 已一致，保留回归证据。 |
| 4 | Bedrock 限流语义 | `service/ratelimit_bedrock.go` → 同名 | Bedrock gateway error 分类 | 已一致，保留回归证据。 |
| 5 | Service tier 结算 | `service/service_tier_billing.go` → 同名 + `openai_gateway_usage.go` | F1 计费结果、Anthropic ForwardResult | 归 F1；不重复改动。 |
| 6 | Provider profile | `service/provider_profile.go` → 同名 | 平台 profile、端点解析 | 已由 P6 落地；保留 L 平台扩展。 |
| 7 | Command Code 路由/用量 | `service/command_code.go` → 同名及 `command_code_*` | F8 平台常量、协议路由、配额 | 归 F8；不重复改动。 |
| 8 | OpenCode Go 用量 | `service/opencode_go_usage.go` → 同名 + handler/repository | OpenCode 平台、CAS/刷新任务 | 已由 `8b0034ca2` 成组落地，复验即可。 |
| 9 | Ollama Cloud 限流探测 | `service/ollama_cloud_usage_rate_limit_probe.go` → 同名 + reset/CAS | Redis CAS、Ollama usage snapshot | 已由 `8b0034ca2` 成组落地，复验即可。 |
| 10 | Guardian 父线程亲和 | `service/openai_guardian_affinity.go` → 同名 + WS/Responses 调度 | Codex execution scope、账号调度 | 已由 `3fd5305c3` 落地，复验即可。 |
| 11 | Cyber transcript 保护 | `service/openai_cyber_transcript.go` → 同名 + `openai_cyber_session_block.go` | session block key、风险策略 | 先核对生产调用；白名单/log-only 仍归任务 6。 |
| 12 | Function-call output 探针 | `service/openai_call_output_probe.go` → 同名 + Responses handler | Responses input 解析、工具名前缀 | 先补/验证真实消费者，避免仅保留死 helper。 |
| 13 | Codex/上游模型列表 | `service/openai_models_list.go` → 同名 + `openai_codex_models_service.go` | manifest cache、modelcatalog | P6 已改主链；逐调用点复核差异。 |
| 14 | 图片 URL→base64 回填 | `service/openai_images_b64_backfill.go` → 图片响应链 | 账号 Extra 开关、公开目的地下载、SSRF 防护 | 需按 W `3c53ba01a`/`c227863d5` 成组核对；不把强制图片桥接当等价。 |
| 15 | WS 会话抢占 | `service/openai_ws_session_preemption.go` → WS ingress/state store | Redis claim/refresh/delete、execution scope | **REAL_GAP**；先补 cache 端口与最小本地抢占测试，再接 ingress。 |
| 16 | 订阅批量操作 | `service/subscription_bulk_action.go` → 同名 + admin handler/routes | subscription repository、权限目录 | 已有 service；核对 W 管理端端点和权限，缺口独立提交。 |
| 17 | Backup retention 月度归档 | `service/backup_retention.go` → 同名 + backup repo/config | backup records lock、archive metadata、retention settings | 当前仅记录锁；月度归档依赖整功能，暂不伪装成已完成。 |
| 18 | 模型广场/审核/Seedance 边界组 | `service/model_plaza_service.go`、`content_moderation_engines.go`、`seedance.go`、`cyber_policy_allowlist.go` → L 对应 feature | F10、TypeSafe/风控/Seedance 公共 API | 模型广场是 L 有意分叉；其余三项归任务 6 后期整功能，不在本单点拆半移植。 |

因此，F9 的实际执行口径是：先完成 1、11、12、14、15、16 等仍有真实消费者的单点；2–10、13 已由此前族任务落地的只做证据复核；17–18 按整功能边界登记，不将不完整 hunk 标成完成。


## F9 本轮增量证据

| 提交 | 范围 | 验证 | 边界 |
| --- | --- | --- | --- |
| `9eadaf25c` | shared/apicompat 转义安全预检；service wrapper 保留兼容入口 | `go test -tags unit ./internal/shared/apicompat ./internal/application/service -run 'Test(MayContainCodexCallOutputCandidateUnicodeEscapes\|NormalizeCodexCallOutputBootstrapEscapedDiscriminators\|NormalizeCodexPageContextEscapedDiscriminators\|ResponsesInputHasFunctionCallOutputNamed\|JSONMayEscapePlainASCII)$' -count=1`：两包 PASS | 未改 `PORT_PROGRESS.md`；跨层 cyber transcript、图片开关仍留 task6/阶段 8 |
| `448297c40` | 管理端订阅 bulk-action 后端最小接线 | handler validation、route registration、`go test -tags unit ./internal/application/service -run '^TestBulkSubscriptionAction'` 全部 PASS | 前端批量操作 UI 属阶段 8；未伪装成 F9 后端全功能完成 |

本表没有新增冻结项。F2、Grok 目录存储/诊断及 `platform_catalog` 仍归原族冻结，不能拿来关闭 F9 的非冻结缺口。后期整功能不等于已实现。
