# 上游移植进度看板

> **唯一进度事实源。** 任何时刻想知道「做到哪、还剩什么、下一步做什么」，只看本文件，不必询问代理。
>
> - 真源 W：`Wei-Shaw/sub2api` @ `328db26f4`（VERSION 0.2.24）
> - 本地 L：分支 `sync/from-source-20261123`
> - 详细方案：[源仓库全量移植计划](UPSTREAM_FULL_PORT_PLAN_20261123.md)
> - 缺口甄别：[上游能力缺口逐文件甄别](UPSTREAM_GAP_AUDIT_20261125.md)
> - 最后更新：2026-12-02，P7 的 8 项任务全部完成。最终验收交付提交 `bd92116056a2680d1a77fbb6a30cf1961a932e36` 已进入本地 `sync/from-source-20261123`。`6f6862e6a` 上的 Docker 构建、两组 vet、前端类型检查和 lint 均通过，前端全量 582 个文件、3976 个测试通过。后端复验点 `bf0cc45f9` 上有 79 个包通过，整仓退出 1 的唯一原因是 README §5 登记的只读 Ent 用例，同一源码可写副本复验通过（15.601s）。
> - 任务 6 历史验收（2026-12-02）：任务 6 阶段验收通过，前一目标提交为 `d3a147298`。已核对 987 项映射。`74829bb78` 前端全量 580 个文件、3950 个用例通过，类型检查和 lint 通过。`dd1e14437` 修复兑换历史分页契约用例，Docker 构建、两组 vet、可写 Ent schema、三个独立仓储用例通过。后端全量 unit 退出码为 0。任务 6 各命令及结果见第 3 节验收表。
> - 历史记录：2026-12-01（P7 Task4 已按 `git merge --no-ff` 合入 `p7/int`，集成点 `b0ca8a605`；一次性迁移 runner、前端全量 458/2860 与 typecheck/lint 通过；后端全量 unit 仅有 README 已知只读 Ent schema 例外，并在可写 archive 复验通过；目标分支仍为 `fb751277d`，task2–4 待按验收结果快进；未 push。P7 Task 3 F4/F6/F7/F8 已按序集成 `p7/int`，最终集成点 `a22a305be`；Task 2 F9 集成点 `4d0afe2d8`，22 项已逐项处置，完成凭据清洗、escape-aware probe、订阅 bulk-action 后端；Cyber transcript、WS preemption、Backup archive 转任务 6，Images account switch 转阶段 8；任务 2–4 已合入 `p7/int`；`sync/from-source-20261123` 仍为 `fb751277d`，快进待后续全量验收；Task 1 F1 目标分支快进点 `b5a0cfc9d`；统一 token 主链、无 resolver PricingAt/reasoning effort、Anthropic effort policy、none source、按模型 exact/prefix/suffix、SearchCount 附加费、missing-usage 采样告警，以及 admin-groups en/zh 配置 UI；后端全量任务 unit 与前端 typecheck/lint/full vitest 通过；`ent/schema` 按已知只读挂载失败在可写 archive 复验通过。P6 R1–R4 合入：备份恢复预留、guardian 父线程亲和、渠道 Ultra Fast 倍率、线下提现幂等、分组汇总过期下界，迁移 293/295/296；附录 D 无同名文件的 12 个全部处置，3 个转后期整功能移植，见第 3 节「P6」。2026-11-30：P6 G1/G2/G4/G5/G6 与 model_protocol_catalog 已合入 `sync/from-source-20261123`，D-1/D-2/D-3 完成；P0–P3 收口：F6 受限管理密钥的 OpenAI 配额/用量/Grok 探测按 W 补齐范围复查；计费任务接管在途预留；P1-1 的 fork 独有入口 decisions/agnes/multimodal 挂载预留，forced_image 判定无需；P3 `f4f8ff04d`「客户端断开统一标 499」剩余部分移植；支付 flaky 与前端 lint 依赖已修；后端全量单测 79 包、前端 vitest 441 文件 / 2764 例通过。2026-11-29：F10 推理强度分级定价验收完成，含分组超限访问控制；附录 D 计数更正为 31 已处置 / 45 未开始；在下述 2026-11-27 进度基础上，更新 Ops/F6 当前状态及迁移、Ent 静态映射边界；P4：`gemini_messages_compat_service.go` 内容级补漏（Vertex API Key/Express 端点与缓存区域路由、缓存不存在 403、绑定缓存透传契约、ForwardResult 计费字段、第三方上游 429、Vertex 冷却、配额等级短路、尾部 functionResponse 拆轮）、`openai_gateway_passthrough.go` 流式终态状态码/账号副作用/耗尽帧透传、Responses client tool 映射、`upstream_models.go` Vertex SA 模型同步与列表端点回退 已完成；D-4 Ollama Cloud reasoning 归一化、`chat_completions_metadata`、Gemini `response_format`、Grok 媒体资格端点、Anthropic `[1m]` 列表扩展、DeepSeek Anthropic thinking 补位、native Anthropic 直通链内容级补漏、SystemOne 链 + Ops 上游模型归因补齐、Bedrock 链（含新建 `ratelimit_bedrock.go`）补齐、Anthropic passthrough + composite 模型回显（含 `claude55_thinking.go`）补齐、`gateway_forward.go` 8 处 Proxy 归因 + 401 轮换重试、Anthropic Fast mode 服务档位（`speed=fast` → 2x 计费 + 只降不升，含新建 `service_tier_billing.go`）、raw CC Ops 归因 + GPT-6 Sol/Luna 请求门、Gemini chat compat（Vertex 计价倍数 + 自定义错误码 + 工具边界）已完成；D-5 已随 2026-11-29 全量单测通过，其余附录 D 缺口按缺口甄别文档 §7.1 排期；P7 Task 1 F1 已按序合入集成分支 `p7/int`（合入点 `45e0c8a31`），完成 token 主链、F10 范围外 8 项处置及前端分组策略字段；验证结果见 P7 Task 1；目标分支已于 task1 集成点 `38076121b` 按 `--ff-only` 快进，未 push）

## 1. 总量与当前状态

| 工作块 | 规模 | 已完成 | 剩余事项或验收边界 | 状态 |
| --- | ---: | ---: | ---: | --- |
| 功能族 F1–F10 | 10 族 | F2 冻结，其余 9 族的非冻结实现已进入目标分支，含 F6/F7 管理端与 F9 后续交付 | F5/F7 三条隔离 mock E2E 通过。F2 按原决定冻结 | ✅ 完成（F2 冻结） |
| **附录 D 漏列缺口** | **76 个文件**（82 甄别完毕） | **76/76 已逐行复核**（43 项 REAL_GAP、33 项 PARTIAL，逐文件结论见第 4 节） | **0 个未实现整功能** | ✅ 完成逐行复核 |
| 阶段 6 迁移重编 | W/L 固定树间 65 个无同名项 | 65 行逐项处置；24 个异名同 blob、14 个 F2 冻结、27 个语义判定 | 一次性 PostgreSQL 18 空库全量迁移及幂等复跑通过；未连接共享或生产库 | ✅ 处置与隔离验证完成 |
| 阶段 7 Ent schema 差异 | W/L 固定树静态映射 12 项 | 9 个非冻结字段的 Ent/schema、现有迁移、repo/service、管理 API/DTO、鉴权快照与 Admin GroupEditor Create/Edit 已核对闭环；3 个 F2 字段保持冻结 | writable archive `ent/schema` unit 通过；无需 schema 改动或 go generate | ✅ 完成（F2 范围除外） |
| 阶段 8 前端 | G8 304 项 + 用户端 683 项 | G8 完成 302、冻结 2。用户端已核对 683/683，其中非冻结 654、冻结 29。两表均有 0 项部分完成 | 收尾实现及验收记录已进入目标分支，见页首 | ✅ 完成（冻结项除外） |

阶段 6/7 边界：基线审计是冻结 Git 树的静态映射，不表示已连接或迁移任何共享/生产数据库。P7 Task 4 在一次性 PostgreSQL 18 上验证当前迁移集空库执行与幂等；Ent 9 个非冻结字段已在当前 L schema 存在，因此不重复改 schema 或生成代码。逐项映射、差异与运行时证据见下方 P7 Task 4。审计 §5.1 的 13/14/38 是旧冻结基线分类；P7 当前集成树的重新比较为 24/14/27。

口径说明：原清单 165（95 NEW / 70 EXISTS）来自 §2.1 符号正则，**结构性漏掉方法与私有函数**，实测另有 82 个文件（附录 D）。真实缺口面 = 165 + 82。

## 2. 功能族明细（F1–F10）

| 族 | 状态 | 说明 / 提交 |
| --- | --- | --- |
| F1 计费与结算 | ✅ 5/5 | `video_billing`(`433cbe673`)、`billing_inflight_reservation`(`807aa0162`)、`service_tier_billing`(`4551389d3`)、批量结算由本地 PostgreSQL WAL 持久队列承接、`CalculateTokenCostForRequest` 已接入 Gateway/OpenAI token 主链与上下文阶梯查询（P7 commits：`9b11cffcc`、`89b9b6c2f`、`d59402e6f`、`b367b8a2c`、`e681cfe40`、`38fdd2a17`、`42c143f5d`、`e5ca03944`、`477cf5249`） |
| F2 渠道监控 v2 | ⛔ 冻结 | 用户决策不迁移（见计划文档「F2 冻结记录」） |
| F3 Gemini 缓存 | ✅ 完成 | `062b6078e` |
| F4 Grok 扩展 | ✅ 完成（冻结项除外） | `062b6078e` + P7 `32179f55a`：Grok team+model / account+model 调度门控接入 legacy/advanced、sticky、槽位、失败排除、释放路径；`06ca4eb9c` 接入免费额度滚动门控与模型级冷却；`grok_model_catalog_store`、`grok_model_diagnostics` 依用户决定冻结 |
| F5 插件系统 | ✅ 完成 | `38a05f71b`（97 文件；迁移 274/275） |
| F6 自定义管理员密钥 | ✅ 后端与管理端已合入 | `062b6078e` 与 F7 补齐受限账号操作，step-up 2FA 已接通。安全设置页含密钥面板（`9f70758a3`），账号导入传递请求 ID（`69ded32bc`），任务 7 验证分组容量的数据库授权隔离（`4fdbbe051`）。 |
| F7 配额自动重置与推荐返利 | ✅ 后端与管理端已合入，仅 mock 上游端到端验证通过 | `a0e7cd4ba` 接通后端，`d9ae0be2f` 接入邀请资格单元格，`69ded32bc` 接入自动用卡阈值编辑与状态展示。任务 8 的调度原因修正已合入 `2e713c712`。 |
| F8 平台目录与调度阈值 | ✅ 完成（冻结项除外） | 既有 Command Code/Cline、阈值停调与 provider profile 已落地；P7 复核 scheduler 过滤/槽位/sticky/失败排除/release；`06ca4eb9c` 按上游实际请求数与 token 窗口判定停调，兼容旧计费快照；`platform_catalog` 依用户决定冻结 |
| F9 其余单点 | ✅ 22 项已处置 | 任务 5 接通 transcript session-block、WS session preemption、备份月度归档和生图账号回填开关。下表给出最终去向，`docs/p7-f9-inventory.md` 保留任务 2 盘点。 |

**F9 清单（W `328db26f4`，按计划实际点名的 22 个文件逐项判定）**：

| W 路径 | L 路径 | 判定 | 处理方式 / 证据 |
| --- | --- | --- | --- |
| `vertex_locations.go` | 同名 | 一致 | 已有 Vertex/账号计价接线，测试留在既有实现。 |
| `ratelimit_bedrock.go` | 同名 | 一致 | Bedrock gateway 分类与冷却已落地。 |
| `service_tier_billing.go` | 同名 + OpenAI usage | L 有意分叉 | Anthropic 用 ForwardResult；OpenAI 按观测档位只降不升，见 F1/P4。 |
| `upstream_request_id.go` | 同名 | 一致 | 响应头校验与用量字段已由 `6b0548601` 接线。 |
| `subscription_bulk_action.go` | service + admin handler/routes | 已补齐后端 | `448297c40`：接通管理端 bulk-action。`bddf55543` 补齐幂等协调器的两分钟执行预算和批量分配输入边界。`e76d51b35` 接通管理页，见下文 Task 2 的界面、请求契约及 handler 回归。 |
| `model_plaza_service.go` | `channel_plaza.go` | L 有意分叉 | `ChannelService.ListPlazaGroups` 按登录用户可见范围投影，不重复建 ModelPlazaService。 |
| `provider_profile.go` | 同名 | L 有意分叉/适配 | `4ec1dced2`、`00ae40a72` 保留 L 多平台 provider profile。 |
| `seedance.go` | 同名 | 已补齐 | 任务 5 合入 handler、路由、异步结算、终态清理和 token 口径预留；见 P7 Task 5。 |
| `json_escape_probe.go` | `shared/apicompat/codex_call_output_probe.go` + wrapper | 已补齐 | `9eadaf25c`：escape-aware gate 下沉 shared，HTTP Responses/WS/Forward 共用。 |
| `content_moderation_engines.go` | `content_moderation*.go` | 已补齐 | 任务 5 合入独立引擎、engine_meta、迁移 292、管理端/前端 profile 与回归测试。 |
| `credentials_sanitize.go` | 同名 + `account_service.go` | 已补齐核心链路 | `b26e63265`：Create/Update 落库清洗及测试；admin/OAuth/bulk 路径另有清洗。 |
| `command_code.go` | 同名 + routing/probe | F8 | 平台路由与用量补齐归任务 3 F8 清单。 |
| `cyber_policy_allowlist.go` | cyber policy handler/service | 已补齐 | 任务 5 合入白名单、HTTP 流式/非流式、WebSocket 仅记录模式与 transcript block 语义。 |
| `backup_retention.go` | 同名 + backup service/repository/UI | 已补齐 | `c54e61e6f`、`048b8ca49`、`5987e2530` 接入月度归档、独立保留策略和管理页，沿用 L 备份记录存储。 |
| `opencode_go_usage.go` | 同名 + handler/repository | 一致（适配导入） | 后台刷新、分组共享和 repo/admin 接线由 `8b0034ca2` 落地。 |
| `openai_ws_session_preemption.go` | WS ingress/state store | 已补齐 | 任务 5 合入 Redis 原子 owner/claim/refresh/delete、close frame/cancel、failover 与跨实例测试。 |
| `openai_cyber_transcript.go` | 同名 + session-block store | 已补齐 | 任务 5 合入 transcript prefix 写入、长度索引、scope 门控、HTTP/WS 查询与风险白名单接线。 |
| `openai_call_output_probe.go` | shared/apicompat + wrapper | 已补齐 | `9eadaf25c`：ASCII `\u` escape-aware candidate gate，补 HTTP/WS/shared 调用与测试。 |
| `openai_guardian_affinity.go` | 同名 | 一致（适配导入） | HTTP Responses/WS 父线程亲和见 `3fd5305c3`。 |
| `openai_images_b64_backfill.go` | Images response + account settings/UI | 已补齐 | `c8831386f`、`a18b7f48a` 接入账号创建/编辑、调度缓存与 `images_url_to_b64_json`。公网 HTTPS 下载有大小限制，按文件字节识别格式。 |
| `openai_models_list.go` | 同名 + Codex models service | 一致（L cache 适配） | W/L 11 个函数逐函数比较一致，保留 modelcatalog 与 manifest/API-key cache。 |
| `ollama_cloud_usage_rate_limit_probe.go` | 同名 | 一致 | 429/CAS 后台探测由 `8b0034ca2` 落地。 |

| F10 推理强度分级定价 | ✅ 完成 | 渠道/分组定价 `reasoning_effort_multipliers`（`633d5176b`、`bde85480a`）；以下为 `c9b010396`（后端）与 `6385e647e`（前端）：分组超限访问控制 `max_reasoning_effort_over_limit`（`downgrade` / `deny`）与映射目标 `deny`、按次/图片/视频/音频倍率、按最终转发 effort 计费、Gemini effort 提取、账号统计定价倍率、模型广场与可用渠道倍率展示（迁移 280） |

**F10 验收（2026-11-29）**：证据在 `%TEMP%\f10\EVIDENCE.md` Round 1–4，日志在 `%TEMP%\f10\logs\`，逐例证据在 `%TEMP%\f10\cases\`。

| 验证 | 结果 |
| --- | --- |
| `go build ./...`、`go vet`（unit / integration 两套 tag） | 通过 |
| 后端全量单测 `go test -tags unit ./...` | 通过；`ent/schema` 需在可写副本上运行（只读挂载下 `mkdir .entc` 失败） |
| 变异检查（逐条撤销生产修复） | 13 条全部被测试拦住 |
| 仓库集成测试（一次性 PostgreSQL 18 + Redis 8） | `TestGroupRepoSuite`（含新增 `TestReasoningEffortOverLimitPolicyRoundTrip`）、`TestAPIKeyRepoSuite` 通过 |
| 隔离环境真实网关（独立 PostgreSQL / Redis / mock 上游，未使用共享库） | 倍率计费、重放与死信见 Round 1–3；超限拒绝、映射到 `deny`、降档共 12 例见 Round 4：Responses / Chat Completions / Messages / SSE 返回 403，WebSocket 以 1008 关闭，均未请求上游、无用量日志、余额不变；降档按降档后的档位计费 |
| 前端 | 全量 vitest 441 文件 / 2764 例、`vue-tsc`、`eslint` 通过 |

未验证：管理端 HTTP 接口对新字段的真实写入（登录需浏览器凭证流程，管理密钥需合规确认；由 handler/service 单测、API 契约测试与仓库集成测试覆盖）；真实上游；WebSocket 成功轮次（mock 不支持 WebSocket）。

**F10 范围外缺口（P7 Task 1 已逐项处置）**：

| 缺口 | 处置结果 |
| --- | --- |
| 目录阶梯与 `CalculateTokenCostForRequest` | ✅ `9b11cffcc`：接入 Gateway/OpenAI token 主结算及上下文阶梯探针；W gateway 主链语义，流式/非流式金额测试通过。
| 无 resolver 路径的倍率 | ✅ `89b9b6c2f`：无 resolver 回退也应用 PricingAt/service tier/reasoning effort 价卡规则；测试锁定倍率前后金额。
| Anthropic 平台分组策略 | ✅ `b367b8a2c`：Anthropic 分组允许 effort 上限、映射及 downgrade/deny；Messages/Composite target 接线，管理端 en/zh 配置UI完成。
| 映射源 `none` | ✅ `d59402e6f` + `e5ca03944`：后端支持 none 来源并保留为 Max effort 之外的独立映射项；管理端可选并往返序列化。
| 按模型限定的映射 | ✅ `e681cfe40` + `e5ca03944`：exact/prefix/suffix、优先级、重复校验、前端编辑/回填/提交及测试已补齐。
| 账号统计定价的分时定价 | ✅ 已由 P6 G6 commit `763ccda1e` 按 W 拒绝；`TestValidateAccountStatsPricingRulesRejectsTimePricing` 覆盖，P7 复核确认无需重复改动。
| 搜索次数附加费 | ✅ `38fdd2a17`：Gateway/OpenAI token 费用上叠加 SearchCount；包含 search-only、token 价格错误不被掩盖及 stream/non-stream 金额测试。
| `logOpenAISuccessMissingUsage` | ✅ `42c143f5d`：成功终态无 usage 按 W 一分钟采样告警；HTTP JSON/SSE/Chat/Messages/透传接线，计费金额不变。

## 3. 当前任务与历次验收记录

**任务 8/8 验收记录（2026-12-02）**。任务 7 逐行复核附录 D 的 76 项，逐项结论在第 4 节。前七项已随 `f31306939` 本地合入目标分支。下方 P0–P7 记录按当时的集成点保留。

`p7/debt` 的 `f6f767e46` 完成 F5/F7 全量追溯，并修复模型准入、仓储事务和设置回显。`fc24a52af` 对齐 W `328db26f4` 的调度排除原因。普通额度停调、等待查卡、等待消费重置卡分别报告 `quota_auto_pause`、`quota_auto_reset_credit_check`、`quota_auto_reset_pending`，并带额度窗口后缀。`b2adee5b8` 记录账号级插件路由的分叉依据。

配置专项覆盖 7/7 条语句。四包定向测试在 `fc24a52af` 通过，`config 0.057s`、`admin 0.303s`、`handler 0.448s`、`service 0.833s`，`EXIT=0`。调度原因三例全部通过，`service 0.610s`。`6a2b838fb` 的账号恢复在隔离 PG18/Redis8 测过 8 个缓存发布场景及两个运行态阻塞场景，`repository 0.827s`。README 第 8 节还要求核验任务 6 保留的五条前端映射，详见本节任务 6 末尾。

集成点 `2e713c712` 的 `go build -p 2 ./...`、带 `unit` 和 `integration` 标签的两组 `go vet -p 2`、`go test -count=1 ./ent/schema/`、`go test -tags unit -count=1 -p 1 ./...` 全部退出 0。可写 Ent 用时 15.223s。全量 unit 中 service 291.503s、HTTP handler 76.303s、routes 8.357s。前端按相同源码树复用 frozen install、typecheck、lint 和 Vitest 结果，580 个文件、3950 个用例全过。`sh ./tools/check-docs.sh` 输出 `Documentation checks passed.`。

相同后端源码树在 `6a2b838fb` 的仓储集成整包中出现 README §5 列出的三项已知数据污染，分别在独立数据库重跑通过：`TestGroupRepoSuite` 3.325s、`TestProxyAutoAssignmentRebalancesParentsAndKeepsShadowsTogether` 3.737s、`TestProxyHealthThresholdDeactivatesAndMigrates` 3.017s。插件发现与流式网关、邀请、额度重置三条 E2E 均通过，一次性容器、网络、卷清理后数量均为 0。复验入口在 `.bin/p7-handoff/evidence/task8-runtime/run.ps1`。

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
| 代理自动选择 | `repository/custom_account_proxy_selection.go` + `service/custom_admin_key_proxy_selection.go` 的 `random`/`least_used`（**已按 §4.1 物化 W 原文重做**，提交见下方 2026-11-26 记录） | ✅ 已完成 |

**P0 收尾（2026-11-26，scoped 链路与 W 真实逻辑差异全部对齐）**：逐文件 import 归一化后与 W 逐行比对，补齐 4 处此前被我误标为「等价本地适配」的真实逻辑差异，并把 simple 运行模式分组门控补齐到与 W 一致（handler + service 双层）：

1. **令牌缓存失效时机**（`handler/admin/custom_admin_key_accounts.go`）：受限账户更新写凭证后，改为 `service.AfterAccountCommit` 在事务提交后清令牌缓存（原来在事务内清，回滚会发布旧状态）。与 W 逐字一致。
2. **代理自动选择**（P0-4，`repository/custom_account_proxy_selection.go` + `service/custom_admin_key_proxy_selection.go`）：物化 W 原文，`random` 用 `ORDER BY random()`、`least_used` 用 `pg_advisory_xact_lock(742319830125)` + `LEFT JOIN counts ORDER BY COALESCE(c.n,0),p.id`；须在账户写事务内调用。记录/纯逻辑用例 `TestNormalizeAccountProxySelectionConflicts` 已补（W 的 DB 集成用例依赖本地缺省的 `scopedAdminAccountTestDB` 脚手架，未移植）。
3. **simple 模式分组门控**（`handler/admin/group_handler.go`、`service/admin_group.go`、`admin_account.go`、`admin_group_duplicate.go`、`custom_admin_key_group_models.go`）：`GroupHandler` 注入 `cfg` 并逐方法 `rejectUnsupportedSimpleModeOperation`；service 层补 `ValidateSimpleModeGroupOperation`（composite_route/multiplier/rpm_override/sort/duplicate）、`validateSimpleModeGroupAccess`（GetGroup/UpdateGroup/deleteGroup）、`CreateGroup`/`UpdateGroup` 的 composite 拒绝与 `normalize*InputForSimpleMode`、`ValidateAccountGroupBindings`（账户分组绑定 fail-closed）。wire 改 `NewGroupHandlerWithConfig` 注入 cfg 并重生成 `wire_gen.go`。
4. **可用模型响应**（`handler/admin/custom_admin_key_accounts.go` + `account_handler.go`）：受限路径复用已鉴权账号对象 `respondAvailableModels(c, a)`，与 W 结构一致。当时 W 的 OpenAI 优先上游发现依赖本地缺省的 `openai_models_list.go` 子系统，该项已在下方「P0 收尾第三轮」整块移植补齐。

**P0 收尾第二轮（2026-11-26，用户追问「还缺什么」后补齐剩余 5 项）**：把上一轮标注为「仍未物化」的两处，以及复核中新发现的三处一并按 W 原文补齐：

5. **`ListGroups` 的 DB 侧 simple 过滤**：新增 `repository.ListBindableWithFilters`（W `group_repo.go:479`，抽出 `listWithFiltersQuery` 共用），并让 `adminServiceImpl.ListGroups` 在 `RunModeSimple` 时走该仓库方法（W `service/admin_group.go:35-45` 类型断言写法）。分页 `total` 自此与受限可见集合一致。
6. **`DeleteGroupIfEmpty` 原子删除**：新增 `repository.DeleteCascadeIfEmpty`（W `group_repo.go:869`，`deleteCascade(requireEmpty)` 在行锁后加 `EXISTS` 检查）、`service.ErrGroupNotEmpty`（W `group_service.go:14`）、`EmptyGroupDeleteRepository` 接口（W `group_service.go:59`）与 `adminServiceImpl.emptyGroupDeleteRepo`（W `admin_service.go:702/776`）。`deleteGroup` 改用 guarded cascade，消除 TOCTOU 窗口。
7. **`deleteGroup` 的按 Key 缓存失效**：恢复 W `admin_group.go:1228-1234`（删除前 `apiKeyRepo.ListKeysByGroupID` 收集）与 `:1261-1265`（删除后逐 key `InvalidateAuthCacheByKey`）；删掉本地原有的 `InvalidateAuthCacheByGroupID`，与 W 一致。
8. **`GroupHandler.List` simple 投影补过滤**：`isSimpleMode` 分支补回 `service.IsGroupBindableInSimpleMode` 判定（W `group_handler.go:391`），此前遗漏。
9. **Gemini Google One 模型集**：补 `Account.IsGeminiGoogleOne()`（W `service/account.go:350`）、`geminicli.GoogleOneModels` + `GoogleOneModelMapping()`（W `pkg/geminicli/models.go:37-51`），并在 `respondAvailableModels` 的 Gemini OAuth 分支加 GoogleOne 判定（W `handler/admin/account_handler.go:2873-2877`）。

**P0 收尾第三轮（2026-11-26，`openai_models_list.go` 子系统整块移植）**：按用户「整块移植」指令补齐第 4 项残留差异的底层子系统，`respondAvailableModels` 的 OpenAI 分支自此与 W 同构。

| 层 | 内容 | W 依据 |
| --- | --- | --- |
| 服务 | 新增 `application/service/openai_models_list.go`：`OpenAIModelsResponse`、`FetchOpenAIModelsList`（OAuth 走 `FetchCodexModelsManifest` + manifest→标准列表投影；API-Key 走 `buildOpenAIAPIKeyModelsRequest` + `/v1/models`）、`standardOpenAIModelsBody`、`modelCatalogEntries`、`projectAccountModelsBody`、`projectAccountModelAliases`、`filterRetiredOpenAIPublicModelsBody`、`FilterCodexModelIDsForGroup`、`isCodexDedicatedMediaModel`、`codexProviderQualifiedModelID`、`openaiCodexDisplayName`、`codexAutoModelPrefix` | `service/openai_models_list.go:19-276` |
| 缓存 | `openAIModelsRequest`/`openAIModelsCache`（新鲜 60s / 陈旧 5min / 512 条上限 / singleflight 后台刷新）、`fetchCachedOpenAIModels`、`refreshCachedOpenAIModels`、`fetchOpenAIModelsUpstream`、`isRetryableCodexModelsManifestStatus`、`buildOpenAIModelsCacheKey`（含 `standardModelsList` 表示隔离）、`cloneOpenAIModelsResponse`、`openAIModelsResponseForClient` | `service/openai_codex_models_service.go:1637-2042/2622-2661` |
| 请求构造 | `buildOpenAIAPIKeyModelsRequest` 从 `buildOpenAIUpstreamModelsRequest` 抽出并与列表发现共用（base 改用 `GetOpenAIFormatBaseURL()`，Anthropic 协议账号取 OpenAI 格式 base） | `service/upstream_models.go:1216-1249` |
| 账号能力 | `Account.IsOpenAIPassthroughModelFilterEnabled()` + `isModelMappingSupportedForRequest` 的透传过滤分支（`openai_passthrough_model_filter` 显式开启才按来源键收敛） | `service/account.go:969-992` |
| 调用方 | `AccountTestService.SetOpenAIGatewayService`/`FetchOpenAIAccountModels`、`wire.go` 注入、`handler/admin/account_handler.go` 的 `respondAvailableModels` OpenAI 分支优先取上游目录（失败回落本地目录） | `service/account_test_service.go:171-215`、`handler/admin/account_handler.go:2861-2880` |
| 测试 | 新增 `openai_models_list_test.go` 11 例：标准请求与 Codex 缓存隔离、缓存三段时效 + singleflight、上游 ETag 复验、空/畸形目录、冷 304、透传投影两例、codex 媒体别名不可暴露、shadow 凭证解析、表示隔离 | `service/openai_models_list_test.go`（另一 fork 名的 `newCodexModelsOAuthCacheServer`/`expireCodexModelsManifestCache` 改为本地 `newOpenAIModelsListOAuthServer`/`expireOpenAIModelsListCache`） |

**`openai_models_list.go` 子系统还有 3 项未移植——这 3 项不属于 P0**（P0 判据是「存在越权面」，这 3 项分别是功能缺失 / 性能差异 / 路由策略差异，均不扩大授权面）。它们登记到第 4 节附录 D 缺口清单，待 P4 批次处理：

| 项 | 性质 | W 依据 | 本地阻塞点 |
| --- | --- | --- | --- |
| `FetchPinnedOpenAIModelsList`/`ApplyPinnedCodexModelsMapping`/`fetchPinnedOpenAIModels`/`fetchScheduledOpenAIModels`/`orderPinnedCodexModelsBySelection`（137 行） | 功能缺失（缺 pinned manifest 时回落 scheduler，不影响正确性） | `openai_models_list.go:278-418`、`openai_codex_models_pinned.go:114-236` | 依赖 `Group.CodexModelsManifestConfig`：本地无 `codex_models_manifest_config` 列（迁移缺失）、`service.Group` 无该字段、无 admin normalize/validate 接线。属上游独立特性 `1e28ef594`，`docs/UPSTREAM_SOURCE_SYNC_PLAN_20261123.md:111` 已标注不在本批次 |
| OAuth manifest 与模型列表共享同一账号级缓存 | 性能差异（现状 OAuth 的 `/backend-api/codex/models` 无缓存，每次刷新打上游；属本地既有行为，本次未改动） | `openai_codex_models_service.go:1837-1861`（`fetchCachedOpenAIModels` 包裹 OAuth 闭包） | W 已把 `CodexModelsManifest` 并入单一 `OpenAIModelsResponse` + 单一 `openAIModelsCache`；本地 fork 仍是旧的两类型（`rawBody`/`apiKeyUpstream`）+ 两个缓存结构，统一前无法共享 |
| OAuth/Setup Token 透传跳过异族厂商模型 | 路由策略差异（不涉及鉴权边界） | `service/account.go:978-984` | 本地 `openai_oauth_model_support_test.go` 三例显式断言透传放行 `deepseek-v4` 等任意模型（含 #4936 注释），与 W 语义相反。改此项属独立路由策略变更，需同步改这三例 |

**验证（2026-11-26 全量实测，含新增证据）**：

| 验证项 | 命令 | 结果 |
| --- | --- | --- |
| 后端编译 | `go build ./...` | `BUILD=0` |
| 后端单测（全仓） | `go test -tags=unit -count=1 ./internal/...` | 8 例失败，见下表；其余 60+ 包全 ok |
| 后端单测（service 包，排除已登记例外） | `go test -tags=unit -count=1 -skip 'TestOpenAIUsageBackgroundHandshakeLimitAndNoObserverCap' ./internal/application/service/` | `ok`（249.65s） |
| 后端集成（本次增强项） | `go test -tags=integration -count=1 -run 'TestDeleteCascadeIfEmpty_\|TestListBindableWithFilters_\|TestSelectAccountProxy_\|TestGroupRepository_DeleteCascade_PreservesApiKeyGroupID' ./internal/infrastructure/repository/` | 8/8 PASS（真实 `postgres:18.1-alpine3.23` + `redis:8.4-alpine` testcontainers） |
| 后端集成（P0 前几轮） | `go test -tags=integration -count=1 -run 'TestScopedAdminGroupModels\|TestScopedAdminCodexCandidates\|TestScopedProxyOptions\|TestGroupRepository' ./internal/infrastructure/repository/` | `ok` |
| 前端类型 | `pnpm run typecheck` | `EXIT=0` |
| 前端单测 | `pnpm exec vitest run` | 2689 passed / 2696；5 文件 7 例失败，全部为**本次未触碰前端**的既有架构断言（`git status --porcelain frontend/` 为 0 行） |
| 格式 | `gofmt -l`（本次改动文件） | 空 |
| 文档 | `bash tools/check-docs.sh` | `Documentation checks passed` |

后端 8 例失败逐条归类（均非本次改动引入，且前 7 例为 Windows 环境/既有断言）：

| 包 | 用例 | 原因 |
| --- | --- | --- |
| `application/service` | `TestOpenAIUsageBackgroundHandshakeLimitAndNoObserverCap` | 要求 1000 并发握手峰值恰好 1000；本机 loopback 拒绝，本地独有（W 无 `openai_usage_sync*`） |
| `infrastructure/repository` | `TestPgDumperHoldsMigrationLockThroughReaderClose` / `TestPgDumperReleasesMigrationLockWhenProcessFails` / `TestPgDumperReportsUnlockFailureAndDiscardsConnection` | `exec: "sh"` 不在 PATH |
| `infrastructure/repository` | `TestCodexExperimentalDiagnosticIsRateLimitedAndRedacted` | 断言日志文件权限 `0600`，Windows 恒 `0666` |
| `infrastructure/repository` | `TestCodexExperimentalTLSHandshakeConcurrentConnections1600` | 本机 loopback 拒绝 1600 并发连接 |
| `shared/basispoints` | `TestImageRelayStoresPrivateFilesAndRemovesExpiredImages` | 同 `0600` vs `0666` 权限位语义 |
| `shared/xai` | ~~`TestDefaultModelMappingIncludesGrokAliases`~~ | **已修**（见下） |

**本轮顺手修复的既有断言错位（非生产逻辑）**：`shared/xai/oauth_test.go:350` 的 `TestDefaultModelMappingIncludesGrokAliases` 断言仍停留在上一轮 Grok 默认模型升级前的取值——`grok`/`grok-latest` 应为 `grok-4.6`（`DefaultTextModel`）、`grok-build-latest` 应为 `grok-build-0.1`、`grok-imagine`/`grok-imagine-edit` 应为 `grok-imagine-image-quality`。按 `xai/models.go` 现状改正后该包 `ok`。此项与第 128 行记录的「Grok 默认模型 14 处断言 grok-4.5→grok-4.6」属同一批遗漏。

**本轮新增集成测试**（`internal/infrastructure/repository/p0_repository_guards_integration_test.go`，此前 P0 仓储改动只有单测桩、无真实库证据）：

| 用例 | 断言要点 |
| --- | --- |
| `TestDeleteCascadeIfEmpty_EmptyGroupDeletes` | 空分组可按「空」删除，删后 `GetByID` 返回 `ErrGroupNotFound` |
| `TestDeleteCascadeIfEmpty_RejectsGroupWithLiveAccount` | 有活跃账号时返回 `ErrGroupNotEmpty`，分组与 `account_groups` 绑定原样保留 |
| `TestDeleteCascadeIfEmpty_IgnoresSoftDeletedAccount` | 只剩软删账号的分组视为空；证明 EXISTS 只看 `deleted_at IS NULL` |
| `TestListBindableWithFilters_ExcludesCompositeFromItemsAndTotal` | 同一搜索条件下 `ListWithFilters` total=2、`ListBindableWithFilters` total=1，且返回项无 `PlatformComposite` |
| `TestSelectAccountProxy_RandomReturnsEligibleProxy` | `random` 只挑 `status='active'` 且未过期的代理，`disabled` 不被选中 |
| `TestSelectAccountProxy_LeastUsedPrefersFewestBindings` | `least_used` 绑定 2 个账号的代理让位于 0 绑定的代理 |
| `TestSelectAccountProxy_RequiresTransaction` | 无写事务时 `random`/`least_used` 均报错（fail-closed），未知模式报错 |

前端 5 个失败文件（均为架构/边界扫描型断言，与后端改动无关）：`src/__tests__/dynamicHtmlSecurity.spec.ts`（2）、`src/features/auth/__tests__/authProfileModularization.spec.ts`（2）、`src/core/networks/__tests__/client.spec.ts`（1，401 刷新并发）、`src/features/admin-accounts/__tests__/adminAccountsModularization.spec.ts`（1，模块体积目标）、`src/features/admin-orders/__tests__/adminOrdersModularization.spec.ts`（1，跨 feature 私有导出）。

**验证**：`go build ./...` EXIT=0；`go test -tags=unit -run NONE ./internal/...` 编译 EXIT=0；`handler/admin`、`server`、`server/routes`、`server/middleware`、`shared/geminicli` 全 ok；`gofmt -l` 本次改动文件为空；`make check-docs` passed。repository 包 5 例失败均为环境：3 例 `TestPgDumper*`（`exec: "sh"` 不在 PATH）、2 例已登记的 Codex loopback/权限位例外。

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

本地适配（不减权限）：本段最初落库时省略了上游 `isSimpleMode` / `rejectUnsupportedSimpleModeOperation` / `ValidateSimpleModeGroupOperation` 分支（当时 `GroupHandler` 未接入 `RunMode`）；该缺口已在 `15d4d0e5f` 补齐，simple 门控现为 handler + service 双层，本文件 `ScopedAdminKeyGroupModels` 亦已挂上同样的操作校验。`group.ByID()` 改成 `dbent.Asc(groupent.FieldID)`；`infraerrors` 走 `internal/shared/errors`。候选接口上游已将 `models-list-candidates` 从受限路径表移除，本地 `adminaccess.RouteAllowed` 同样未登记该旧路径，受限密钥无法经它绕过分组范围。

验证：`go build ./...` EXIT=0；`go test -tags=unit ./internal/transport/http/handler/admin -run TestScopedAdminGroupModels` 5 组全绿；`go test -tags=unit ./internal/transport/http/server/routes -run TestScopedAdmin` 2 组全绿（含真实 `RegisterAdminRoutes` 接线断言）；真实 PostgreSQL（testcontainers）集成测试 4 组全绿（断言写入后备注/倍率不变、outbox 落一条、越权分组 404、列表总数只含授权分组且仅授权行带白名单）。

**2026-11-26 补充（P0 跨组导入收口完成）**：受限管理密钥此前经 `POST /admin/accounts/import/codex-session` 直接落到完整导入器（`ImportCodexSession`），可用 `group_ids` 把账号写进未授权分组，也可借导入改倍率、跳过混合渠道检查。现改为独立受限导入链路。

| 层 | 内容 |
| --- | --- |
| Handler | `custom_admin_key_codex_import.go`：`scopedAdminImportCodexSession` 强制 `group_ids` 非空、禁止 `confirm_mixed_channel_risk`、只放行 `credential_extras` 的 `base_url`/`model_mapping` 与 3 个具名 `extra`；幂等 scope 绑定 KeyID + 策略摘要；响应只回 `index/action/account_id`，不回候选名称或任何已有凭证 |
| Handler 接入 | `custom_admin_key_accounts.go` 的拦截器由 `h.ImportCodexSession(c)` 改为 `h.scopedAdminImportCodexSession(c)`（**这就是越权入口本身**） |
| Service | `custom_admin_key_codex_import.go`：`ScopedAdminCodexAccounts`（Candidates/Create/Update）；`scopedCodexPermissions` 把凭证键、extra 键逐项映射到 `accounts.credentials`/`accounts.schedule`/`accounts.network`；`ScopedAdminCreateCodex` 要求 OAuth + 明确分组 + `rate_multiplier == 1` + 不跳过风险检查，并逐个分组校验 `AllowsGroup`；`ScopedAdminUpdateCodex` 在锁内复查、只接受与现值相同的倍率、分组走 `scopedAdminMergeGroups` 合并 |
| Repository | `custom_admin_key_scope.go` 补 `ScopedAdminCodexCandidates`（只投影 4 个身份字段，逐级匹配 account_user → user → email → access → account，且限定在 `accounts.credentials` 授权范围内）与 `scopedCodexIdentityPredicates`；`BindGroups` 在受限身份下改走 `scopedAdminBindGroups`，只增删变化关联以保留不可操作分组的优先级与创建时间 |

本地适配：`CreateAccountInput` / `UpdateAccountInput` 补 `ProxyMode` 字段（与 W 一致，仅受限写入读取），`scopedAdminCreateTransaction` 随之改回 2 参；`dbaccount.ByID(entsql.OrderDesc())` 改为 `dbent.Desc(dbaccount.FieldID)`（本地 ent 无该 order option）。自动代理选择当时按 P0-4 未移植处理（返回 `PROXY_AUTO_SELECTION_UNAVAILABLE`）；该缺口已在 `e30737c16` 补齐，现改为在账户写事务内调用真实 `SelectAccountProxy`。

验证：`go build ./...` EXIT=0；`go test -tags=unit ./internal/application/service -run TestScopedCodex` 4 组全绿（每个缺失权限、越权/空分组、非 OAuth、非 1 倍率、跳过风险检查、非白名单 extra/凭证字段逐项断言）；`go test -tags=unit ./internal/transport/http/handler/admin -run TestScopedCodexImport` 3 组全绿（含「必须调用受限创建而非完整处理器」与「更新分支不泄露候选凭证」）；真实 PostgreSQL（testcontainers）`TestScopedAdminCodexCandidatesRespectGroupTypeAndPlatformScope` 通过（授权组内 openai oauth 命中、跨组/apikey/anthropic 均不命中、候选不含 refresh_token、无规则时返回空集）。


### P1 — 计费正确性

| 项 | 文件 | 状态 |
| --- | --- | --- |
| 余额在途预留（透支保护） | `repository/billing_inflight_cache.go` + 17 处 handler 入口 | ✅ 已完成（2026-11-26，见下） |
| Grok 多次搜索计费 | `service/grok_search_count.go` + `shared/apicompat/responses_server_side_search.go` | ✅ 已完成（2026-11-26，见下） |
| 用量计费批量落库 | `repository/usage_billing_batch_repo.go` / 本地 `usage_billing_queue*.go` | ✅ 已由持久队列实现（不接线 W 内存合并器，见下） |

**P1-1 余额在途预留（2026-11-26）**：此前 `billing_inflight_reservation.go`（application 侧 782 行）与 `gateway_inflight_reservation.go`（handler 侧辅助函数）均已存在，但 `BillingCache` 从未实现 `ReserveInflightBalance` 等接口，`reserveInflight` 恒走「缓存不支持 → fail-open」分支返回放行，且各 handler 入口从未调用预留 —— 而配置默认 `billing.inflight_reservation.enabled=true`，即**线上透支保护实际为 0**。本轮两端补齐：

| 层 | 内容 | W 依据 |
| --- | --- | --- |
| 仓储 | 新增 `repository/billing_inflight_cache.go`（208 行）：ZSET + HASH 双 key 同 hash tag（`billing:inflight:{uid}` / `billing:inflight_amt:{uid}`；scope 版同构），4 个 Lua 脚本原子执行「清理过期 → 校验 `balance-sum >= amount` → 登记」，5 个方法（`Reserve/Release/RenewInflightBalance`、`Reserve/ReleaseInflightScope`）+ 3 个接口断言。首请求（`ZCARD==0`）保持旧行为放行；TTL（默认 900s）到期自动失效抗进程崩溃泄漏 | `repository/billing_inflight_cache.go` 全文 |
| handler 接线 | 在 14 个 handler 文件的 `CheckBillingEligibility` 通过之后插入 `reserveInflightBalance(...)` + `defer release()`，与 W 的 17 处调用点一一对应（`gateway_handler.go:277` → 本地 `gateway_handler_messages.go`；`openai_gateway_handler.go:635/1304/2777` → 本地 `openai_gateway_responses.go`/`openai_gateway_messages.go`/`openai_gateway_websocket.go`；`gateway_web_search.go:92` → 本地 `openai_x_search.go`；`gemini_cached_contents_handler.go`/`grok_audio.go` 两处此前已就位） | `handler/*` 17 处 |
| 测试 | 新增 `billing_inflight_cache_test.go` 13 例（并发只放行余额可覆盖者、首请求放行、TTL 到期释放泄漏、开关关闭保持旧行为、订阅不受影响、零估算跳过、Redis 宕机 fail-open、脚本错误上抛、窗口内串行、流式续期、续期不复活过期成员、scope 预留与释放、`ReserveFixedCharge` 并发） | — |

**P1-1 残留（fork 独有入口）— 2026-11-30 已收口**：`openai_decisions.go`（`tokenInflightEstimate`，形状照 W `openai_embeddings.go:111-121`）、`agnes_video.go`（视频口径，内联照 `grokMediaInflightEstimate` 视频分支；状态/内容查询不预留）、`multimodal_media.go`（复用 `grokMediaInflightEstimate`；视频生成已有两段式余额冻结时不叠加预留）已挂载在途预留并各带测试。`openai_forced_image_responses.go` 不改：HTTP 与 WS 两条调用链在其上层已有 W 移植的预留，再挂会重复预留。同轮补齐计费任务接管预留（`wrapUsageRecordTaskContext` 返回 `(task, abandon)` 并 `Acquire`），此前所有预留在 handler 返回时即释放。`gateway_handler_count_tokens.go`、`openai_gateway_count_tokens.go` 为免费计数端点（无 `RecordUsage`）无需预留，与 W 一致；`openai_live.go` 在 W 中亦不预留。

**P1-1 验证（2026-11-26 实测）**：

| 验证项 | 命令 | 结果 |
| --- | --- | --- |
| 后端编译 | `go build ./...` | `BUILD_EXIT=0` |
| 预留仓储单测 | `go test -tags=unit -run 'TestInflight|TestReserveFixedCharge' ./internal/infrastructure/repository/` | `ok 8.977s`，13/13 PASS |
| handler 包单测（含顺序断言 `security_audit_order_test.go`/`count_tokens_admission_order_test.go`） | `go test -tags=unit -count=1 ./internal/transport/http/handler/` | `ok 66.946s` |

**P1-2 Grok 多次搜索计费（2026-11-26）**：此前 `OpenAIForwardResult.SearchCount` 是死字段——所有 Responses 处理器从未统计原生搜索调用数，Grok 一轮多次 web/x/tool search 一律按 1 结算（`CalculateSearchCost` 全程吃 `SearchCount=0`，即**漏收**）。本轮移植 W 的计数子系统并在全部上游出口回填：

| 层 | 内容 | W 依据 |
| --- | --- | --- |
| 判定原语 | 新增 `shared/apicompat/responses_server_side_search.go` 的 `IsServerSideSearchCall(itemType, callID)`：`custom_tool_call` 且 `call_id` 前缀 `xs_`（X Search）/`as_`（附件检索）即视为 xAI 服务端执行的搜索 | `pkg/apicompat/responses_server_side_search.go` |
| 计数子系统 | 新增 `application/service/grok_search_count.go`（283 行，逐字一致）：`countGrokNativeSearchCallsFromJSONBytes`、`countGrokNativeSearchCallsFromSSEBody`、`grokSearchCountFromUsage`（优先取 `usage.server_side_tool_usage_details` 的 web/x/document_search_calls）、`grokSearchCountWithTerminalUsage`、`countGrokNativeSearchCallsInSSEData(Dedup)`、`collectGrokNativeSearchCallKeys`、`countGrokNativeSearchCallsInOutputArray`、`isGrokNativeSearchOutputItem`。dedup 用 call_id，缺 id 时用 `synth:{type}:{name}:{ordinal}` 指纹防 item.done + response.completed 双计费 | `service/grok_search_count.go` 全文 |
| 出口回填 | 6 处 W 调用点：`openai_gateway_chat_completions.go`（buffered + SSE 累加）、`openai_gateway_messages.go`（buffered + SSE 累加）、`openai_gateway_response_handling.go`（SSE 循环累加 + 两条非流式构造 `searchCount:`）、`openai_gateway_forward.go`（`streamResult/nonStreamResult.searchCount` → `forwardResult.SearchCount`）、`openai_gateway_grok.go`（同上）。W 第 7 处 `account_test_service.go:1653` 位于本地不存在的「standalone web_search 探针」，N/A | `service/*` |
| 测试 | 新增 `grok_search_count_test.go` 11 例（JSON/SSE 计数、嵌套优先、去重两条路径、无 id 指纹、多无 id 调用、usage 计数 8 组、terminal usage）、`responses_server_side_search_test.go` 8 例前缀表、`grok_search_billing_forward_test.go` 1 例（`forwardGrokResponses` stream/json 两路均回填 `SearchCount=2`） | — |

**P1-2 验证（2026-11-26 实测）**：

| 验证项 | 命令 | 结果 |
| --- | --- | --- |
| 后端编译 | `go build ./...` | `BUILD_EXIT=0` |
| apicompat 全量 | `go test -tags=unit ./internal/shared/apicompat/` | `ok 2.580s` |
| 计数 + 出口回填 | `go test -tags=unit -run 'TestCountGrokNativeSearch|TestGrokSearchCountFromUsage|TestGrokSearchCountWithTerminalUsage|TestForwardGrokResponsesPropagatesSearchCount' ./internal/application/service/` | `ok`（含 stream/json 各 2 例） |

**P1-3 用量计费批量落库（2026-11-26，架构替代而非缺失）**：W 通过 `UsageBillingBatchRepository.ApplyBatch` + 内存分片 `UsageBillingLaneCombiner` 把同一用户的多条命令合并到一个事务结算。本地 fork **有意不接线该内存合并器**——本地用 PostgreSQL WAL 持久队列 `queuedUsageBillingRepository`（`billing.queue.enabled` 默认 `true`，见 `defaults_billing.go:23`、`usage_billing_queue.go:324`）取代之：入队侧由 `runEnqueueBatcher`/`insertEnqueueBatch` 批量写 WAL，消费侧 `applyJobBatchFast`（`usage_billing_queue_consumer.go:516`）把一批 job 合并进单个事务，再由 `applyAggregatedUsageBillingEffects`（`:614`）覆盖**全部**计费通道——订阅、余额、Key 额度、Key 限流、账号配额、以及 fork 独有的用户平台配额（`:640/:688`）。

不接线 W 内存合并器的两条依据：
1. 内存分片队列在进程崩溃时丢失未结算命令，违反 `AGENTS.md`「计费不得以丢弃、采样或无界内存排队代替可靠结算」；本地持久队列先落 PostgreSQL WAL 再结算，抗崩溃。
2. W 的 `ApplyBatch` 无 `UserPlatformQuotaCost` 通道，若接线会让 fork 独有的用户平台配额在该路径下被静默丢弃（漏收）；本地 `applyAggregatedUsageBillingEffects` 已覆盖该通道。

残留死代码：`service/usage_billing_lane.go`（`UsageBillingLaneCombiner` 全套实现）与 `service/usage_billing.go` 的 `UsageBillingBatchOutcome`/`UsageBillingBatchRepository` 仅被自身引用，无 Wire provider、无调用点。**已按用户决定删除**（见下「P1 收尾」）。

**P1-3 验证（2026-11-26 实测）**：

| 验证项 | 命令 | 结果 |
| --- | --- | --- |
| 持久队列批结算（含 `UserPlatformQuotaCost` 命令、并发 exactly-once） | `go test -tags=integration -run 'TestDurableUsageBillingQueueSurvivesRedisLoss|TestDurableUsageBillingQueueConcurrentConsumersApplyExactlyOnce' ./internal/infrastructure/repository/` | `ok 17.344s` |

**P1 收尾：删除未接线的内存合并器死代码（2026-11-26，用户决定）**：按用户「死代码可删」的指示删除从未装配的 W 内存合并器，缩小计费路径的分叉面：

| 删除项 | 说明 |
| --- | --- |
| `service/usage_billing_lane.go`（311 行） | `UsageBillingLaneCombiner` 全套实现（64 分片、按用户通道、`ApplyBatch` 批结算 + 整批回退）；无 Wire provider、无调用点 |
| `service/usage_billing.go` 的 `UsageBillingBatchOutcome` / `UsageBillingBatchRepository` | 仅被上述文件引用的接口与结果类型；删除后 `UsageBillingRepository` 保持原有 4 方法 |

删除依据：本地以 PostgreSQL WAL 持久队列承担批结算（见 P1-3），该内存实现既不装配也在崩溃时丢单；保留只会误导后续维护者以为存在第二条计费路径。删除后用 `git log --oneline` 与 `Grep` 复核无残留引用（`UsageBillingLane*` / `UsageBillingBatchRepository` / `ApplyBatch` 在 `backend/` 内 0 命中）。

**P1 收尾验证（2026-11-26 实测）**：

| 验证项 | 命令 | 结果 |
| --- | --- | --- |
| 后端编译 | `go build ./...` | `BUILD_EXIT=0` |
| 残留引用 | `Grep 'UsageBillingLaneCombiner\|UsageBillingBatchRepository\|ApplyBatch' backend/` | 0 命中 |
| service 包单测 | `go test -tags=unit -count=1 ./internal/application/service/` | 仅已登记的 Windows 环境例外失败，无新增回归 |

### P2 — 上游 400 硬故障

**P2 Ollama Cloud 输出上限 clamp（2026-11-26 已完成）**：DeepSeek 经 ollama.com 出站时 `max_tokens` / `max_output_tokens` 超过 provider 硬上限（65535）会被上游 400 拒绝（`max_tokens (256000) exceeds model's maximum output tokens (65536)`）。此前两个 clamp 文件在本地**完全缺失**，`openai_gateway_messages_anthropic_native.go` 甚至留下悬空注释（说明调用被漏掉），三条 Anthropic Messages 出站与两条 raw CC 出站、一条原生 Responses 出站均无收敛。

| 层 | 内容 | W 依据 |
| --- | --- | --- |
| 共享实现 | 新增 `service/openai_gateway_ollama_cloud_max_tokens.go`（134 行，逐字）：`OllamaCloudMaxTokensCapExtraKey`（`ollama_max_tokens_cap`，0/负数禁用）、默认 cap 65535、`clampOllamaCloudUpstreamMaxTokens`（raw CC）、`ollamaCloudResponsesUpstreamBaseURL`、`ollamaCloudResponsesMaxOutputTokensClamp`（原生 Responses）、`ollamaCloudMaxTokensCap`、`clampOllamaCloudMaxTokens` | `service/openai_gateway_ollama_cloud_max_tokens.go` 全文 |
| Messages 钩子 | 新增 `service/ollama_cloud_messages_max_tokens.go`（28 行，逐字）：`clampOllamaCloudAnthropicMessagesMaxTokens(account, baseURL, body)`，判定 base 与真实出站 URL 组装同源（TrimRight "/"） | `service/ollama_cloud_messages_max_tokens.go` 全文 |
| 账号判定辅助 | 新增 `service/ollama_cloud_raw_chat_completions_account.go`：`isOllamaCloudRawChatCompletionsAccount` + `accountHasOllamaCloudUsageExtra`（W 中位于 `openai_gateway_ollama_cloud_cc_reasoning.go:16-48`，P2 只需这两个判定函数） | 同上 |
| 接线 | 6 处，与 W 调用点一一对应：`gateway_anthropic_passthrough.go`（:328）、`gateway_upstream_request.go`（:136）、`openai_gateway_messages_anthropic_native.go`（:174，此前只有悬空注释）、`openai_gateway_chat_completions_raw.go`（:190）、`openai_gateway_responses_chat_fallback.go`（:113）、`openai_gateway_forward.go`（:558 原生 Responses） | `handler`/`service` 6 处 |
| 同源依赖修正 | `openai_gateway_forward.go` 的 `!isCodexCLI` 平台 switch：`case PlatformOpenAI:` → `case PlatformOpenAI, PlatformDeepseek:`。W 同样保留 DeepSeek 的 `max_output_tokens`；不修则字段在 clamp 前已被删除，clamp 永不生效（`at cap` 会归零） | `openai_gateway_forward.go:617-620` |
| 测试 | 新增 `openai_gateway_ollama_cloud_max_tokens_test.go`（8 组：cap 取值表、clamp 表、raw CC 端到端、Responses→CC 降级端到端、原生 Responses（5 子例）、Responses base URL 选择（2 子例）、Codex 客户端回归（5 子例））+ `ollama_cloud_messages_max_tokens_test.go`（4 组：builder A/B、builder C 原生 Anthropic、trailing '/' 两例、evil host 反例） | — |

**P2 边界**：`openai_gateway_ollama_cloud_cc_reasoning.go` 的 **reasoning 归一化**（`reasoning`/`thinking` → `reasoning_content` 双向补齐）不在 P2 范围，P2 只移植其账号判定辅助函数与 max_tokens clamp。**该残留已由 P4 D-4 补齐（2026-11-26）**，见下节 P4。

**P2 验证（2026-11-26 实测）**：

| 验证项 | 命令 | 结果 |
| --- | --- | --- |
| 后端编译 | `go build ./...` | `BUILD=0` |
| gofmt | `gofmt -l -w <11 个改动文件>` | `GOFMT=0` |
| clamp 定向用例 | `go test -tags=unit -run 'TestOllamaCloudMaxTokens|TestClampOllamaCloudUpstreamMaxTokens|TestForwardAsRawChatCompletions_DeepseekOllamaCloudClampsMaxTokens|TestForwardResponsesViaRawChatCompletions_DeepseekOllamaCloudClampsMaxTokens|TestForwardResponsesClampsOllamaCloudMaxOutputTokens|TestForwardResponsesClampUsesResponsesUpstreamBaseURL|TestBuildUpstreamRequest_ClampsOllamaCloudDeepSeekMaxTokens|TestBuildUpstreamRequestAnthropicAPIKeyPassthrough_ClampsOllamaCloudDeepSeekMaxTokens|TestBuildNativeAnthropicUpstreamRequest_Clamps' ./internal/application/service/` | `ok 4.371s` |
| service 包全量单测 | `go test -tags=unit -count=1 ./internal/application/service/` | `274.528s`；仅剩已登记的 Windows 环境例外 `TestOpenAIUsageBackgroundHandshakeLimitAndNoObserverCap`，无新增回归 |

**P2 全量复核与既有断言修正（2026-11-26）**：

| 项 | 说明 |
| --- | --- |
| 既有断言修正 | `gateway_anthropic_base_url_test.go:95` 原断言 `max_tokens` 保持 `256000`（修复前旧行为），按 W 同名文件改为 `65535`；该测试其余认证头断言（本地 `X-Api-Key` vs W `Bearer`）是 fork 既有差异，未改动 |
| 既有 flaky（非 P2 引入）— 2026-11-30 已修 | `TestCancelledPaymentRecoveryUsesOrderDeadline` 偶发 `UNIQUE constraint failed: payment_orders.out_trade_no`：首单 out_trade_no 由时间戳生成，Windows 时钟粒度下与恢复单同 tick 撞号。已给首单固定单号（b57474af9） |

### P3 — 传输可靠性

**P3 TCP keep-alive + TCP_USER_TIMEOUT（2026-11-26 已完成）**：上游死连接探测从内核默认（interval 15s / count 9 → 最坏 165s）收敛到「空闲 15s + 3 次 5s 探测 = 30s」，Linux 上另设 `TCP_USER_TIMEOUT=30s`，覆盖 keep-alive 管不到的「对端收包不 ACK」场景。

| 层 | 内容 | W 依据 |
| --- | --- | --- |
| 常量 | 新增 `repository/http_upstream_keepalive.go`（逐字）：`upstreamKeepAliveIdle=15s`、`upstreamKeepAliveInterval=5s`、`upstreamKeepAliveCount=3`、`upstreamTCPUserTimeout=idle+interval*count=30s` | 同名文件 |
| Linux 选项 | 新增 `repository/http_upstream_keepalive_linux.go`（逐字）：`tcpUserTimeout=0x12`（`include/uapi/linux/tcp.h`）+ `upstreamDialControl`；设置失败只 `slog.Warn("upstream_tcp_user_timeout_not_set")`，不阻断拨号 | 同名文件 |
| 非 Linux 桩 | 新增 `repository/http_upstream_keepalive_other.go`（逐字）：`var upstreamDialControl func(...)` 为 nil | 同名文件 |
| 接线 | `newUpstreamDialer` 由 `KeepAlive: 30s` 改为 `KeepAliveConfig{Enable:true, Idle:15s, Interval:5s, Count:3}` + `Control: upstreamDialControl`；`defaultUpstreamDialKeepAlive` 常量不再有引用而删除 | `http_upstream.go:1664-1681` |
| fork 独有分支 | 本地多出的 IPv6 pool 路由（`buildUpstreamTransportForRoute`）与 TLS 指纹路由（`buildUpstreamTransportWithTLSFingerprintForRoute`）原本各自 `KeepAlive: 30s`，W 无对应代码；为避免「只修真链路、fork 路径仍 165s」，同一配置经 `platformegress.DialerOptions` 传入，TLS 指纹直连路径默认改用 `newUpstreamDialer().DialContext` | — |
| platformegress | `DialerOptions` 新增 `KeepAliveConfig *net.KeepAliveConfig` 与 `Control`；`newBaseDialer` 优先用 KeepAliveConfig，`applyDialControls` 串接 FreeBind 与 TCP_USER_TIMEOUT 两个 socket 选项 | — |
| 测试 | 新增 `repository/http_upstream_keepalive_linux_test.go`（W 2 例：从内核读回 SO_KEEPALIVE=1 / TCP_KEEPIDLE=15 / TCP_KEEPINTVL=5 / TCP_KEEPCNT=3 / TCP_USER_TIMEOUT=30000；UDP 上设置失败不得让拨号失败）、`platform/egress/dialer_keepalive_test.go`（4 例：KeepAliveConfig 优先、旧 KeepAlive 回退、control 串行顺序与错误传播、空 control 保持 nil）；`http_upstream_dial_timeout_test.go` 断言改为 `net.KeepAliveConfig` | 同名文件 |

**P3 Anthropic/Bedrock 传输层错误转 failover + 持久故障摘号（2026-11-26 已完成）**：上游 `Do/DoWithTLS` 返回非 HTTP 错误（代理 / DNS / TCP / TLS）时，五条 Anthropic 转发路径与 TypeSafe 路径原先由 service 直接写 502 且不换号，单账号网络故障期间该账号仍被持续调度。

| 层 | 内容 | W 依据 |
| --- | --- | --- |
| 共享 helper | 新增 `service/gateway_upstream_transport_error.go`（逐字）：`gatewayTransportErrorTempUnschedDuration=10m`、`gatewayTransportFailoverBody`（Anthropic 格式 502 体）、`handleUpstreamTransportError`（客户端取消不记 Ops 事件；持久故障调 `tempUnscheduleTransportError`；其余一律返回 `*UpstreamFailoverError`，service 不写响应）、`tempUnscheduleTransportError`、`tempUnscheduleAccountForTransportError`（repo 级共享，供 Gemini 后续复用） | 同名文件全文 |
| 分类器平台无关化 | `openai_upstream_transport_error.go`：`openAITransportErrorClass`→`upstreamTransportErrorClass`、`classifyOpenAITransportError`→`classifyUpstreamTransportError`、`openAIPersistentTransportErrorMarkers`→`persistentUpstreamTransportErrorMarkers`；新增 `isClientCanceledTransportError` 并接在 `handleOpenAIUpstreamTransportError` 首位；同步 `openai_gateway_passthrough.go` 3 处调用点与 2 个测试文件 | 同名文件 |
| Ops 代理归因 | `ops_upstream_context.go` 新增 `ProxyID`/`ProxyName` 字段、`opsProxyNameDirect`/`opsProxyNameUnknown`/`opsProxyNameUnnamed` 哨兵、`opsUpstreamProxyAttribution`/`opsUpstreamProxyID`/`opsUpstreamProxyName`/`setUnknownOpsUpstreamProxy`/`normalizeOpsUpstreamProxyAttribution`，`appendOpsUpstreamError` 内归一化（`proxy_id` 为 null 时 `proxy_name` 必为哨兵）；OpenAI 侧事件同步填这两个字段 | 同名文件（W 独立提交 `e9e3c46cb` / `4c1f920d5`） |
| 调用点替换 | 6 处内联 502 / 本地构造 failover 统一改写：`gateway_forward.go`、`gateway_bedrock.go`、`gateway_anthropic_passthrough.go`（`Passthrough: true`）、`gateway_forward_as_responses.go`、`gateway_forward_as_chat_completions.go`、`gateway_systemone.go`（原 `Kind: "transport_error"` + 自定义 `TypeSafe transport unavailable` 体改为统一 helper） | W 同名 5 处 + systemone |
| 测试 | 新增 `gateway_upstream_transport_error_test.go`（W 5 例：瞬态错误换号不摘号且不写响应、代理归因与调用方字段保留、持久故障摘号 10 分钟、客户端取消不换号不摘号、上游超时仍换号）；`gateway_anthropic_apikey_passthrough_test.go` 断言按 W 改为 `*UpstreamFailoverError` + `c.Writer.Written()==false` | 同名文件 |

**P3 Gemini 传输层错误转 failover（2026-11-26 已完成）**：Gemini 三条转发路径（原生 `ForwardNative` / Claude 兼容 `Forward` / Chat Completions 兼容 `ForwardAsChatCompletions`）此前在同账号上重试 `geminiMaxAttemptsPerAccount()` 次、指数退避（`sleepGeminiBackoff` 用 `time.Sleep` 不感知 ctx，1+2+4+8≈15s），耗尽后由 service 直接写 502 且不换号。

| 层 | 内容 | W 依据 |
| --- | --- | --- |
| 共享实现 | 新增 `service/gemini_upstream_transport_error.go`（逐字）：`geminiTransportFailoverBody`（Google 格式 502 体）+ `(*GeminiMessagesCompatService).handleUpstreamTransportError`，复用 P3 已落地的 `isClientCanceledTransportError` / `classifyUpstreamTransportError` / `tempUnscheduleAccountForTransportError` / `opsUpstreamProxyAttribution` | 同名文件全文 |
| 调用点替换 | 3 处同账号重试环改为单次尝试即返回 `*UpstreamFailoverError`：`gemini_messages_compat_service.go`（`Forward`、`ForwardNative`）、`gemini_chat_completions_compat_service.go`（`forwardClaudeBodyAsChatCompletions`） | W 同名 3 处 |
| countTokens 兜底 | `ForwardNative` 在 `action == "countTokens"` 且返回 failover 错误时改用 `estimateGeminiCountTokens` 本地估算并回 200，不换号 | 同上 |
| handler 一致性 | `gemini_v1beta_handler.go` 非 failover 错误路径补 `failoverClientGone(c)`：service 不再写响应后，客户端断开必须标 499，否则会落成 200 被 ops 记成成功 | W 同名路径（`f4f8ff04d` 中该处） |
| 测试 | 新增 `gemini_upstream_transport_error_test.go`（W 6 例：瞬态不重试不摘号且不写响应、持久故障摘号 10 分钟、客户端断开原样返回、countTokens 本地估算、`Forward` 与 `ForwardAsChatCompletions` 各一例） | 同名文件 |

**P3 边界（明确未做）**：

- `f4f8ff04d` 的「客户端断开统一标 499」其余部分 2026-11-30 已移植（607e3915a）：`ensureForwardErrorResponse` 断开检查、ops 中间件 `shouldSkipOpsClientClosed`（按 `IgnoreContextCanceled`）、gemini 账号槽 `googleConcurrencyError`、Messages 两处选号与 Responses/ChatCompletions 选号前的 `failoverClientGone`、Antigravity 三处 499 与 `writeGoogleError` 的 CANCELLED 映射，及 W 对应测试。`googleapi` 499→CANCELLED 本地此前已有。
- 其它 `upstream request failed` 出口（`openai_embeddings`、`openai_decisions`、count_tokens 等）未被 W 纳入该 helper，保持原样。

**P3 验证（2026-11-26 实测）**：

| 验证项 | 命令 | 结果 |
| --- | --- | --- |
| 后端编译 | `go build ./...` | `BUILD_EXIT=0` |
| gofmt | `gofmt -l -w <23 个改动文件>` | `GOFMT_EXIT=0` |
| vet（Windows） | `go vet ./internal/application/service/ ./internal/infrastructure/repository/ ./internal/platform/egress/` | `VET_EXIT=0` |
| vet（linux/amd64 交叉） | `GOOS=linux CGO_ENABLED=0 go vet ./internal/infrastructure/repository/ ./internal/platform/egress/` | `LINUX_VET_EXIT=0`（覆盖 build tag 文件与 linux-only 测试） |
| repository 单测 | `go test -tags=unit -count=1 ./internal/infrastructure/repository/` | `19.752s`；仅 2 个已登记 Windows 环境例外（`TestCodexExperimentalDiagnosticIsRateLimitedAndRedacted` 0600/0666、`TestCodexExperimentalTLSHandshakeConcurrentConnections1600` 1600 并发 loopback） |
| egress 单测 | `go test -tags=unit -count=1 ./internal/platform/egress/` | `ok 1.146s` |
| service 定向（传输层） | `go test -tags=unit -run 'TestHandleUpstreamTransportError\|TestClassifyUpstreamTransportError\|TestForwardSystemOne\|TestGatewayService_AnthropicAPIKeyPassthrough_ForwardDirect\|TestGatewayService_AnthropicPassthrough\|TestOpenAIUpstreamTransportError' ./internal/application/service/` | `ok 4.238s` |
| service 定向（Gemini） | `go test -tags=unit -run 'TestGeminiForwardNative_\|TestGeminiForward_TransportError\|TestGeminiForwardAsChatCompletions_TransportError' ./internal/application/service/` | `ok 4.160s` |
| service 全量 | `go test -tags=unit -count=1 ./internal/application/service/` | `263.846s`；仅剩已登记环境例外 `TestOpenAIUsageBackgroundHandshakeLimitAndNoObserverCap`（既有 flaky `TestCancelledPaymentRecoveryUsesOrderDeadline` 本轮未复现） |
| handler | `go test -tags=unit -count=1 ./internal/transport/http/handler/` | `ok 68.980s` |

### P4 — 其余附录 D 缺口

PARTIAL 33 个按缺失率降序；REAL_GAP 剩余按功能族成组（成组约束见甄别文档第 8 节，26 个文件必须成组落地）。

**P4 D-4 Ollama Cloud reasoning 双向归一化（2026-11-26 已完成）**：Ollama Cloud 的 OpenAI 兼容 `/v1/chat/completions` 把思维放在 `reasoning` / `thinking`，而 DeepSeek/OpenAI 客户端只认 `reasoning_content`；缺该归一化时客户端拿不到思维内容，回传历史也只有 `reasoning_content` 而 Ollama 侧不认。仅在 raw CC 直转路径做 wire JSON 双向补齐（不改 CC↔Responses / Anthropic / Grok 桥）。

| 层 | 内容 | W 依据 |
| --- | --- | --- |
| 归一化实现 | 新增 `service/openai_gateway_ollama_cloud_cc_reasoning.go`（逐字）：`applyOllamaCloudRawChatCompletionsRequest/Response/SSELine` 三个账号门控钩子 + `normalizeOllamaCloudChatCompletionsRequest`（assistant 消息 `reasoning_content` → 补 `reasoning`）+ `normalizeOllamaCloudChatCompletionsResponseJSON`（`message`/`delta` 的 `reasoning`/`thinking` → 补 `reasoning_content`）+ `normalizeOllamaCloudChatCompletionsSSELine` + `jsonNonEmptyString` | `openai_gateway_ollama_cloud_cc_reasoning.go:50-183` |
| 批量改写 helper | 新增 `service/openai_json_object_field_edit.go`（逐字）：`jsonObjectStringFieldEdit`、`setStringFieldInJSONObjects`（单次复制 + gjson 绝对 Index 定位，结果与逐个 `sjson.SetBytes` 逐字节一致，定位不可靠时 `ok=false` 回退）、`jsonObjectHasMembers`、`appendSJSONString`。避免 k 处修改 × body 长度 n 的 O(k·n) 复制（agent 长对话可达上百 MB） | 同名文件全文（含 batch-09 #5 结论） |
| 调用点接线 | `openai_gateway_chat_completions_raw.go` 三处：出站前 `applyOllamaCloudRawChatCompletionsRequest`（在 `clampOllamaCloudUpstreamMaxTokens` 之前，与 W 同序）、流式逐行 `applyOllamaCloudRawChatCompletionsSSELine`（在 `stripEmptyChatToolCallIdentityFromSSELine` 之前）、非流式 `applyOllamaCloudRawChatCompletionsResponse` | W 同名文件 `:186` / `:385` / `:552` |
| 测试 | 新增 `openai_gateway_ollama_cloud_cc_reasoning_test.go`（W 6 组：账号判定 6 子例、响应 JSON 6 子例、请求归一化、异族账号字节级不变、SSE 行归一化、流式端到端、非流式端到端）；补 `TestApplyOllamaCloudRawChatCompletionsRequestClampsMaxTokens`（P2 遗留，验证 reasoning 钩子与 token clamp 解耦）；同步把 P2 临时命名的 `ollamaRawCCAccountForClampTest` 收回 W 原名 `ollamaCloudRawChatCompletionsTestAccount` | 同名文件 |

**P4 chat_completions_metadata：CC 请求的 `metadata.user_id` 透传到 Anthropic 体（2026-11-26 已完成）**：`ChatCompletionsRequest`/`ResponsesRequest` 都没有 `metadata` 字段，CC → Responses → Anthropic 的转换链因此永远不设 `AnthropicRequest.Metadata`；客户端在 Chat Completions 请求里发的 `metadata.user_id` 到不了上游，Anthropic 侧会话归因随之丢失。

| 层 | 内容 | W 依据 |
| --- | --- | --- |
| 实现 | 新增 `service/chat_completions_metadata.go`（逐字）：`withChatCompletionsMetadataUserID(chatBody, anthropicBody)` —— 只接受 `ParseMetadataUserID` 认可且 `SessionID` 非空的字符串 `user_id`，以**原始 JSON 字符串 token** 写回（字节不变，`device_id` 里的非 ASCII/转义保持客户端原样），其余 metadata 键全部丢弃；任何不满足条件的情况原样返回 | 同名文件全文 |
| 调用点 | 两处，与 W 一致：`gateway_forward_as_chat_completions.go`（仅非 OAuth 账号；OAuth 由下方 mimicry 合成 id）、`openai_gateway_chat_completions_anthropic_native.go`（native Anthropic 端点，无条件） | W `:99` / `:97` |
| 测试 | 新增 `chat_completions_metadata_test.go`，完整移植 W 6 组：纯函数 3 组（携带 JSON/legacy、保留转义且剔除其它键、19 个不改写反例）+ 端到端 3 组（`ForwardAsChatCompletions` 携带、OAuth 账号保留 mimicry 合成 id、`forwardChatCompletionsViaNativeAnthropic` 携带） | 同名文件 |

**P4 D-4 验证（2026-11-26 实测）**：

| 验证项 | 命令 | 结果 |
| --- | --- | --- |
| 后端编译 | `go build ./...` | `BUILD_EXIT=0` |
| gofmt | `gofmt -l -w <6 个改动文件>` | `GOFMT_EXIT=0` |
| Ollama 定向（含新增 8 组） | `go test -tags=unit -run 'TestOllamaCloud\|TestClampOllamaCloud\|TestApplyOllamaCloud\|TestIsOllamaCloudRawChatCompletionsAccount\|TestNormalizeOllamaCloudChatCompletions\|TestForwardAsRawChatCompletions_OllamaCloud\|TestForwardResponsesClamp' ./internal/application/service/` | `ok 4.352s` |
| service 全量 | `go test -tags=unit -count=1 ./internal/application/service/` | `263.795s`；仅剩已登记例外 `TestOpenAIUsageBackgroundHandshakeLimitAndNoObserverCap` 与既有 flaky `TestCancelledPaymentRecoveryUsesOrderDeadline`（后者 2026-11-30 已修，见 §5） |
| handler 全量 | `go test -tags=unit -count=1 ./internal/transport/http/handler/` | `ok 78.074s` |

**P4 chat_completions_metadata 验证（2026-11-26 实测）**：

| 验证项 | 命令 | 结果 |
| --- | --- | --- |
| 后端编译 | `go build ./...` | `BUILD_EXIT=0` |
| vet | `go vet ./internal/application/service/` | `VET_EXIT=0` |
| gofmt | `gofmt -l -w <4 个改动文件>` | `GOFMT_EXIT=0` |
| 新增 6 组定向 | `go test -tags=unit -run 'TestWithChatCompletionsMetadataUserID\|TestForwardAsChatCompletions_CarriesMetadataUserID\|TestForwardAsChatCompletions_OAuthAccountKeepsSynthesized\|TestForwardChatCompletionsViaNativeAnthropic_CarriesMetadataUserID' ./internal/application/service/` | `ok 4.252s` |

**P4 Gemini 兼容入口转发 `response_format`（2026-11-26 已完成，W `5846bfbbf`）**：`/v1/chat/completions` 走 Gemini 账号时，`response_format` 在 chat→Responses→Anthropic 转换中丢失，上游只能靠 prompt 约束 JSON 格式。现在按客户端原始 `response_format` 直接写 Gemini `generationConfig`；同 commit 还把 Code Assist（OAuth + `project_id`）包装从 `Unmarshal→Marshal` 改为原字节嵌入 `request`，否则 schema 属性顺序被重排、`9007199254740993` 这类大整数被截断。

| 层 | 内容 | W 依据 |
| --- | --- | --- |
| 实现 | 新增 `service/gemini_compat_response_format.go`（逐字 50 行）：`applyGeminiChatResponseFormat` —— `json_object` 写 `responseMimeType=application/json`；`json_schema` 另把 `json_schema.schema` 原样写 `responseJsonSchema`（JSON Schema 形态，**不**转 OpenAPI 子集 `responseSchema`）；`text`/缺省/非法/非对象一律不改请求；请求带 `tools` 或上游为图片输出模型时跳过 | 同名文件全文 |
| 接线 | `gemini_chat_completions_compat_service.go`：`ForwardAsChatCompletions` 传 `ccReq.ResponseFormat`；`forwardClaudeBodyAsChatCompletions` 签名在 `claudeBody` 之后加 `responseFormat json.RawMessage`，在 `applyGeminiCompatThinkingConfig` 之后调用 helper（与 W 同序） | W `:70` / `:78` / `:109` |
| Code Assist 字节保真 | 同一函数 OAuth+`project_id` 分支：`json.Valid` 校验后 `json.Marshal{"model","project"}` + `sjson.SetRawBytes(wrapper, "request", geminiReq)`，替代原先 `Unmarshal(geminiReq,&inner)` 再 `"request": inner` | W `:391-405` |
| 测试 | 新增 `gemini_compat_response_format_test.go`（W 4 组）：纯函数 13 子例表驱动（含图片模型跳过、tools 跳过、保持 `contents`/`maxOutputTokens`/`thinkingConfig` 原字节、不写 `responseSchema`）+ 端到端 2 子例（非流式 `json_schema`、流式 `json_object`）+ tools 跳过端到端 + Code Assist 大整数/属性顺序字节保真 | 同名文件 |

**P4 Gemini `response_format` 验证（2026-11-26 实测）**：

| 验证项 | 命令 | 结果 |
| --- | --- | --- |
| 后端编译 | `go build ./...` | `BUILD_EXIT=0` |
| vet | `go vet ./internal/application/service/` | `VET_EXIT=0` |
| gofmt | `gofmt -l -w <3 个改动文件>` | `GOFMT_EXIT=0` |
| 新增 4 组定向 | `go test -tags=unit -count=1 -run 'TestApplyGeminiChatResponseFormat\|TestGeminiForwardAsChatCompletions_' ./internal/application/service/` | `ok 4.113s` |
| service 全量 | `go test -tags=unit -count=1 ./internal/application/service/` | `264.826s`；仅剩已登记环境例外 `TestOpenAIUsageBackgroundHandshakeLimitAndNoObserverCap` |
| handler 全量 | `go test -tags=unit -count=1 ./internal/transport/http/handler/` | `ok 70.638s` |

**P4 Grok 媒体资格管理端点（2026-11-26 已完成）**：服务层 `ValidateGrokMediaEligibilityExtra` / `normalizeGrokMediaEligibilityExtra` / `GrokMediaGenerationEligibility` 早已 EQUIV，但管理端 HTTP 层整块缺失——运营无法查看某 Grok OAuth 账号的媒体路由判定，也无法手工覆盖。现按 W 原文补薄 handler + 2 条路由，写路径只改 `extra.grok_media_eligible` 一个字段（`UpdateAccountExtra` 合并语义，不动其它 extra）。

| 层 | 内容 | W 依据 |
| --- | --- | --- |
| handler | 新增 `handler/admin/grok_media_eligibility_handler.go`（逐字）：`GetGrokMediaEligibility` / `UpdateGrokMediaEligibility`（auto/enabled/disabled ↔ `null`/`true`/`false`）+ `getGrokOAuthAccount`（非法 id → `INVALID_ACCOUNT_ID`）+ `ensureGrokOAuthAccount`（非 Grok OAuth → `GROK_MEDIA_ELIGIBILITY_UNSUPPORTED_ACCOUNT`）+ `buildGrokMediaEligibilityResponse` / `grokMediaEligibilityModeFromExtra` | 同名文件全文 |
| 路由 | `routes/admin.go` 的 `registerAccountRoutes`：`GET/PUT /accounts/:id/grok-media-eligibility`，紧跟 `PUT /accounts/:id`，与 W 位置一致 | W `server/routes/admin.go:385-386` |
| 测试 | 新增 `grok_media_eligibility_handler_test.go`（W 3 组）：GET 返回 mode+reason（含 `billing_inconclusive`）+ extra 保留；PUT 三态往返且不破坏其它 extra；不支持的账号/非法 mode 均 400 | 同名文件 |

**P4 Grok 媒体资格端点 验证（2026-11-26 实测）**：

| 验证项 | 命令 | 结果 |
| --- | --- | --- |
| 后端编译 | `go build ./...` | `BUILD_EXIT=0` |
| gofmt | `gofmt -l -w <3 个改动文件>` | `GOFMT_EXIT=0` |
| vet | `go vet ./internal/transport/http/...` | `VET_EXIT=0` |
| 新增 3 组定向 | `go test -tags=unit -count=1 -run 'TestGrokMediaEligibility' ./internal/transport/http/handler/admin/` | `ok 3.013s` |
| HTTP 全量 | `go test -tags=unit -count=1 ./internal/transport/http/handler/... ./internal/transport/http/server/...` | 全绿：handler `69.910s`、admin `6.739s`、server `4.526s`、routes `12.051s` |

**P4 Anthropic 模型列表补齐 `[1m]` 长上下文变体（2026-11-26 已完成）**：`GET /v1/models` 的 Anthropic 列表只有基础模型名，客户端无法发现 1M 上下文变体（`<model>[1m]`）。W 的做法是遍历该分组的可调度 Anthropic 账号，只有某账号**在上游确实报告 ≥900k 上下文**时才追加变体。

| 层 | 内容 | W 依据 |
| --- | --- | --- |
| 实现 | 新增 `service/anthropic_models_list.go`：`ExpandAnthropicLongContextModels(ctx, group, models)` —— 已含 `[1m]` 或 `*` 的模型跳过；分组有路由规则时只认路由到的账号；`IsAnthropic` + `IsModelSupported` 双重过滤；变体去重；阈值与 W 相同（`metadata.ContextWindow >= 900_000`）。**逐字**：W 依赖的 `Account.GetUpstreamModelMetadata` 本地原本缺失，已在 `upstream_models.go` 逐字补齐 `UpstreamModelMetadata` / `UpstreamModelMetadataSnapshot` / `SetUpstreamModelMetadataSnapshot` / `GetUpstreamModelMetadataSnapshot` / `GetUpstreamModelMetadata`（读同一个 extra key `upstream_model_metadata`，不加内置目录回退） | 同名文件全文 + `upstream_models.go:108-144` |
| 接线 | `gateway_handler_models.go` 的 `Models`：`GetAvailableModels` 之后、allowlist/custom-list 分支之前插入 W 同序的 Anthropic 扩展块（allowlist 开启时 source 用 `modelListingSource` 合并默认目录，与 W 一致） | W `handler/gateway_handler.go:1198-1213` |
| 测试 | 新增 `handler/gateway_models_anthropic_long_context_test.go`（W 12 子例表驱动，使用 W 原名 `UpstreamModelMetadata` / `SetUpstreamModelMetadataSnapshot`）：阈值 900_000/899_999 边界、映射目标优先于源模型、只有 `max_context_window` 不生成变体、已有 `[1m]`/`[1M]` 不重复、allowlist 过滤/选中变体、model routing 命中与排除、非 Anthropic 平台、未映射走默认目录、跨平台账号元数据不生效、`IsModelSupported` 拦截。另加 `service/upstream_models_metadata_test.go` 证明**本地生产写入的 `modelcatalog.Snapshot` 能被 W 版 getter 读出 `context_window`**（同 extra key、同字段名，多余字段忽略） | 同名文件 |

**P4 DeepSeek Anthropic 原生端点 thinking 占位补位（2026-11-26 已完成）**：DeepSeek thinking 模式下，工具续接请求必须把 assistant 历史里的 thinking 块回传；会话里由别家后端生成的 `tool_use` 轮没有 thinking 块，固定到 DeepSeek 官方账号后会被 400 拒绝（`content[].thinking in the thinking mode must be passed back`）。

| 层 | 内容 | W 依据 |
| --- | --- | --- |
| 实现 | 新增 `service/openai_gateway_deepseek_anthropic_thinking.go`（逐字）：`deepSeekAnthropicThinkingPlaceholderBlock`（thinking 填单个空格，signature 省略）、`anthropicBodyThinkingEnabled`（enabled/adaptive 开、disabled 关，缺省看 `output_config.effort` 是否 none）、`ensureDeepSeekAnthropicThinkingBlocks`（gjson 定位 + `sjson.SetRawBytes` 单点重写 `messages.<i>.content`，非法/非数组/无需改动都原样返回同一份 body）、`shouldRepairDeepSeekAnthropicThinking` | 同名文件全文 |
| 局部实现差异 | ~~`targetsDeepSeekAPIHost` 用 `PlatformDeepseek \|\| isDeepSeekAPIHost(...)` 组合并加严 scheme~~ **已撤销替代**：现为 W 逐字实现——`PlatformDeepseek` 短路后 `url.Parse` 两侧取 `Hostname()` 做 `EqualFold`（不加额外 scheme 限制） | W `openai_gateway_responses_chat_fallback.go:433-453` |
| 接线 | `openai_gateway_messages_anthropic_native.go`：在 `StripEmptyTextBlocks` / `FilterWebSearchHistoryBlocks` 之后、日志与上游请求构建之前调用（与 W 相对位置一致） | W `:81-85` |
| 测试 | 新增 `openai_gateway_deepseek_anthropic_thinking_test.go`（W 3 组 19 子例）：占位块插入位置与内容、已有 thinking/仅文本/字符串 content/非数组/非法 JSON/空 body 全部原样返回且同一底层数组、thinking 判定 6 例、账号判定 4 例 | 同名文件 |

**P4 上述两项 验证（2026-11-26 实测）**：

| 验证项 | 命令 | 结果 |
| --- | --- | --- |
| 后端编译 | `go build ./...` | `BUILD_EXIT=0` |
| gofmt（仅改动文件） | `gofmt -l -w <5 个改动文件>` | 改动文件均不在 `gofmt -l` 清单内（清单中的 8 个是既有未格式化文件，未动） |
| vet | `go vet ./internal/application/service/ ./internal/transport/http/handler/` | `VET_EXIT=0` |
| Anthropic 列表定向 | `go test -tags=unit -count=1 -run 'TestGatewayModelsAnthropicLongContextVariants' ./internal/transport/http/handler/` | `ok 3.269s`（12 子例） |
| DeepSeek thinking 定向 | `go test -tags=unit -count=1 -run 'TestEnsureDeepSeekAnthropicThinkingBlocks\|TestAnthropicBodyThinkingEnabled\|TestShouldRepairDeepSeekAnthropicThinking' ./internal/application/service/` | `ok 3.586s`（19 子例） |
| 本地快照可读性定向 | `go test -tags=unit -count=1 -run 'TestAccountUpstreamModelMetadata' -v ./internal/application/service/` | 2 例全 PASS（round-trip + `modelcatalog.Snapshot` 被 W getter 读取） |
| service 全量 | `go test -tags=unit -count=1 ./internal/application/service/` | `272.046s`；仅剩已登记环境例外 `TestOpenAIUsageBackgroundHandshakeLimitAndNoObserverCap` |
| handler 全量 | （同上命令一起跑）`./internal/transport/http/handler/` | `ok 72.787s` |

**P4 native Anthropic 直通链内容级补漏（2026-11-26 已完成 4 项）**：`openai_gateway_messages_anthropic_native.go` 是本地已存在文件，因此永远不在「缺失文件清单」里；但和 W 同名文件逐行 `diff --no-index` 后发现 W 在该文件里新增过 4 处逻辑，本地全缺。这是方法论缺口，已在 `UPSTREAM_GAP_AUDIT_20261125.md` 新增 §5.10 记录方法与全量实测数据。

| 项 | 内容 | W 依据 |
| --- | --- | --- |
| 观测端点 | `forwardAnthropicViaNativeAnthropicEndpoint` 首行补 `SetActualOpenAIUpstreamEndpoint(c, "/v1/messages")` | W `:44` |
| GLM-5.3 thinking | 补 `NormalizeGLM53AnthropicThinking` + `normalizeEffortToken` + `isGLM53Model`（`gateway_request.go`），模型改写后调用；同时把 `NormalizeGLMOpenAIReasoningEffort` 的 glm-5.3 分支从 `strings.EqualFold(raw,"low")` 改为 W 写法 `mapped=="high" && normalizeEffortToken(raw)=="low"` | W `gateway_request.go:1953-2012` |
| Sonnet/Haiku 5.5 toolset beta | 补 `filterSonnet55ToolsetBetaHeader` + `filterSonnet55ToolsetBeta`（`gateway_upstream_request.go`），在 `ApplyHeaderOverrides` 之后调用 | W `gateway_upstream_request.go:462-504` |
| 响应模型观测 | 两个结果结构补 `UpstreamResponseModel` / `UpstreamResponseModelConflict` 赋值（字段与 helper 本地早已存在，只漏赋值） | W `:286` / `:572` |
| 测试 | 新增 `glm53_and_sonnet55_beta_test.go`：GLM-5.3 八子例（high/medium→high、none/disabled→low、enabled→high、max→max、无偏好与异族模型不改写且 `thinking.type` 同步置 enabled）+ 5.5 toolset beta 六子例（sonnet/haiku 命中、Vertex 带 `@` 日期后缀、无目标 toolset 保留、非 5.5 保留、token 缺失不动） | 同名文件 |

**P4 native Anthropic 补漏 验证（2026-11-26 实测）**：

| 验证项 | 命令 | 结果 |
| --- | --- | --- |
| 后端编译 | `go build ./...` | `BUILD_EXIT=0` |
| vet | `go vet ./internal/application/service/` | `VET_EXIT=0` |
| gofmt | `gofmt -l -w <4 个改动文件>` | `GOFMT_EXIT=0` |
| 新增定向 | `go test -tags=unit -count=1 -run 'TestNormalizeGLM53AnthropicThinking\|TestFilterSonnet55ToolsetBetaHeader' -v ./internal/application/service/` | 两函数 14 子例全 PASS，`ok 3.635s` |
| service 全量 | `go test -tags=unit -count=1 ./internal/application/service/` | `270.749s`；仅剩已登记环境例外 `TestOpenAIUsageBackgroundHandshakeLimitAndNoObserverCap` |
| handler 全量 | （同上命令一起跑）`./internal/transport/http/handler/` | `ok 73.109s` |

**本节遗留（已登记 §5.10，非本轮）**：`applyOpenCodeUpstreamUserAgent`（依赖 OpenCode session 子系统）、`newBoundedSSESplit`/`newSSEQueueBudget`（缺口甄别文档 §7.1 已排期）、`nativeAnthropicMessagesURL` 抽取（纯重构，无行为差异）。~~`UpstreamResponseServiceTier`~~ **已核为非缺口**：本地已有等价的 service tier 降档结算（`resolveOpenAIBillingServiceTier` 读 `result.Usage.ServiceTier`，rank 表/OAuth 规则与 W 一致，`RecordUsage` 内降档，`openai_service_tier_billing_test.go` 覆盖），不再重复移植；唯一窄差是 native Anthropic 直通链未从 `usage.speed` 回填观测档位，但该链本就不设置请求档位，纯观测差异、无降档计费影响，见 §5.10。

**P4 SystemOne 链 + Ops 上游模型归因内容级补漏（2026-11-26 已完成）**：`gateway_systemone.go`、`ops_upstream_context.go` 同为本地已存在文件，同样是「文件存在」甄别会漏掉的内容级差异。本轮按 §5.10 方法逐行比对后补齐。

| 文件 | 项 | 内容 | W 依据 |
| --- | --- | --- | --- |
| `gateway_systemone.go` | 模型映射 | 上游请求体 `model` 改为 `firstNonEmpty(account.GetMappedModel(typesafe.JevLatestModel), typesafe.JevLatestModel)`；映射非默认值时用 `sjson.SetBytes(body,"model",mapped)` 重写，并把 `upstreamModel` 记录到结果结构 | W `:47-54` |
| `gateway_systemone.go` | Ops 上游模型归因 | 派发前 `SetOpsUpstreamModel(c, upstreamModel)`；结果结构新增 `UpstreamModel` 字段 | W `:65` / `:105` |
| `gateway_systemone.go` | 上游错误事件归因 | 3 处 `OpsUpstreamErrorEvent` 补 `ProxyID` / `ProxyName` | W `:86-87` / `:139-140` |
| `gateway_systemone.go` | 真实上游错误体 | `handleSystemOneErrorResponse` 改用 `readUpstreamErrorBody` + `extractUpstreamErrorMessage` 读真实上游错误体（删除原先合成的 `policyBody`），并把 `respBody` 传给 `HandleUpstreamError` 与 failover body | W `:134-135` |
| `gateway_systemone.go` | ⛔ 有意保留 | 两处 fork 独有能力保留：① `doAccountHTTPUpstream`（含账号级 TLS 指纹/egress）替代裸 `s.httpUpstream.Do`；② 额外 `account.ApplyHeaderOverrides(req.Header)`（账号级自定义请求头）。二者均为 fork 独有，换回 W 写法会回退能力，**有意保留**（§5.10 已标注） | fork 独有 |
| `ops_upstream_context.go` | key + 读写 | 补 `OpsUpstreamModelKey` 常量 + `SetOpsUpstreamModel` / `ClearOpsUpstreamModel`（派发前写、换号时清，attempt 作用域） | W 同名 |
| `handler/ops_error_logger.go` | key 统一 | `opsUpstreamModelKey = service.OpsUpstreamModelKey`（消除 handler/service 双份字面量漂移）；`setOpsSelectedAccount` 里 `service.ClearOpsUpstreamModel(c)` | — |
| `ops_upstream_model_test.go` | 测试 | 新建 3 组断言：Set/Clear 语义、handler 与 service 共享同一 key、Clear 后归因为空 | — |

**P4 SystemOne + Ops model 验证（2026-11-26 实测）**：

| 验证项 | 命令 | 结果 |
| --- | --- | --- |
| 后端编译 | `go build ./...` | `BUILD_EXIT=0` |
| vet | `go vet ./internal/application/service/ ./internal/transport/http/handler/` | `VET_EXIT=0` |
| gofmt（仅改动文件） | `gofmt -l -w <改动文件>` | 改动文件均不在 `gofmt -l` 清单内 |
| 定向 | `go test -tags=unit -count=1 -run 'TestSetAndClearOpsUpstreamModel\|TestOpsUpstreamModelKeySharedWithHandler\|TestForwardSystemOne' -v ./internal/application/service/` | 15 例全 PASS，`ok 3.142s` |
| service 全量 | `go test -tags=unit -count=1 ./internal/application/service/` | `278.927s`；仅剩已登记环境例外 `TestOpenAIUsageBackgroundHandshakeLimitAndNoObserverCap` |
| handler 全量 | （同上命令一起跑）`./internal/transport/http/handler/` | `ok 68.093s` |

**Ops 当前状态（2026-11-28）**：旧的「上述能力均为遗留」判断已过时。当前实现包含 `OpsStreamError` 的 turn/skip-monitoring/账号/模型/上游错误快照、WS turn 去重与 64 条上限，提供 `BeginOpsStreamTurn` / `GetOpsStreamErrors`，handler 按多条错误记录 Ops；另有 `opsUpstreamWSProxyAttribution`，且 `OpsService.GetErrorLogDetail` 调用 `normalizeOpsUpstreamErrorsJSON`。具名用例 `TestOpenAIWebSocketCredentialFailoverExhaustionSendsCloseAndQueuesOpsFailure` 由代理报告在 WSL、Go 1.26.11、`-tags=unit -count=1` 下 PASS（`ok ... 0.339s`），覆盖凭据故障转移耗尽后的脱敏 close 与 Ops 失败入队；`TestOpsCaptureWriter_ProtocolLevelTerminalFrameDetection` 在 HTTP 200 下识别带空白/CRLF 的 `response.failed`，断言 `service_unavailable_error`、`service_unavailable`、`busy` 与 503；`TestParseOpsSSEFailure_TopLevelErrorsAndUnknownStatus` 覆盖顶层权限 403、不可用 503、未知终态 502 和显式 429，且不继承前次 401。`TestOpenAIResponsesWebSocket_FailoverPreservesPerTurnUsageAttribution` 断言 9902 被限流后切换至 9903，首轮重放与第二轮 usage log 均归 9903。上述 WS 成功切换和成功轮 usage 证据**不证明失败轮 Ops 逐轮账号归属**；该项仍未验证。

**P4 Bedrock 链内容级补漏（2026-11-26 已完成）**：W 的 `gateway_bedrock.go` 依赖整份 `ratelimit_bedrock.go`，本地此前**完全缺该文件**，导致 Bedrock 账号的 400 封号 / 404 用例缺失 / 429 模型级冷却 / 5xx 内容过滤全部没有对应实现。

| 层 | 内容 | W 依据 |
| --- | --- | --- |
| 新建 | `ratelimit_bedrock.go` **逐字**（0 行差异）：4 个错误文案常量、`WithGatewaySchedulingModel`/`bedrockSchedulingModelKey`（选号模型 → 账号映射后作为调度器模型键）、`handleBedrockUpstreamError`（400 整句封号 / 404 用例缺失前缀 / 429 只冷却本次模型）、`applyBedrockModelThrottle`（按 429 回避配置写 `SetModelRateLimit`）、`normalizeBedrockErrorMessage`/`isBedrockAccountBlockedMessage`/`isBedrockContentFilterError` | 同名文件全文 |
| 错误策略 | `ratelimit_service.go` `HandleUpstreamError` 在 Cline 分支后、`switch statusCode` 前接入 `account.IsBedrock()` → `handleBedrockUpstreamError`（handled=false 时交回通用逻辑） | W `ratelimit_service.go:427-431` |
| 模型键 | `forwardBedrock` 错误路径 `bedrockSchedulingModelKey(ctx, account, reqModel)`，替代直接 `GetMappedModel`（渠道映射时以选号模型为准，否则模型级冷却写到调度器不读的键上） | W `gateway_bedrock.go:133` |
| 内容过滤 | `handleBedrockUpstreamErrors` 前置 5xx 拦截：`isBedrockContentFilterError` → 不换号、按普通错误返回客户端（内容过滤由请求内容决定，换号结果相同） | W `:279-287` |
| CC 兼容模型解析 | `ApplyBedrockCCCompat` 先 `ResolveBedrockModelID(account, model)` 再清洗 body——否则账号 `model_mapping` 把客户端模型映射到 Opus 4.7+ 时，`thinking.enabled` 不会被改写成 `adaptive` | W `:28-30` |
| 观测归因 | 3 处 `OpsUpstreamErrorEvent` 补 `ProxyID`/`ProxyName` | W 同名 |
| 流中断计费 | 流式中断时 `partialStreamUsageResult` 返回已观测 usage（本地函数早已存在，仅漏调用） | W `:148-152` |
| 接线 | `handler/gateway_handler_messages.go`：`channelMapping.Mapped` 时 `WithGatewaySchedulingModel(requestCtx, reqModel)` | W `handler/gateway_handler.go:918-921` |
| 测试 | 新建 `ratelimit_bedrock_test.go`（错误文案整句匹配 vs 回显子串、内容过滤状态码集合、模型键解析、429 只冷却本次模型且空键交回兜底、400/404/500 决策表）+ `gateway_bedrock_cc_compat_model_resolution_test.go`（映射到 Opus 4.7+ → adaptive；通道未启用时原样返回） | — |
| ⛔ 有意保留 | `s.httpUpstream.DoWithTLS` vs 本地 `doAccountHTTPUpstreamWithTLS`：fork 版本带账号级 TLS 指纹/egress，换回裸调用会回退 fork 能力 | fork 独有 |

**P4 Bedrock 验证（2026-11-26 实测）**：

| 验证项 | 命令 | 结果 |
| --- | --- | --- |
| 后端编译 | `go build ./...` | `BUILD_EXIT=0` |
| vet | `go vet ./internal/application/service/ ./internal/transport/http/handler/` | `VET_EXIT=0` |
| gofmt（改动文件） | `gofmt -l -w <5 个文件>` | 输出为空 |
| Bedrock 定向 | `go test -tags=unit -count=1 -run 'TestBedrock\|TestHandleBedrockUpstreamErrorDecisionTable' -v ./internal/application/service/` | 全 PASS，`ok 9.683s` |
| CC 兼容模型解析 | `-run 'TestApplyBedrockCCCompatResolvesModelIDBeforeSanitize' -v` | PASS，`ok 3.173s` |
| service 全量 | `go test -tags=unit -count=1 ./internal/application/service/`（完整日志 `F:\go-tmp-sub2api\svc-full-bedrock.log`） | `281.677s`；2 例失败且均与本次改动无关：已登记环境例外 `TestOpenAIUsageBackgroundHandshakeLimitAndNoObserverCap`、新观测 fixture 竞态 `TestCancelledPaymentRecoveryUsesOrderDeadline`（见 §5）（2026-11-30 已修） |
| handler 全量 | `go test -tags=unit -count=1 ./internal/transport/http/handler/` | `ok 75.103s` |
| 逐字比对 | `git diff --no-index` W↔本地 | `ratelimit_bedrock.go` **0/0**；`gateway_bedrock.go` 仅 2 行（import 路径 + fork 独有 TLS 传输） |

**P4 OpenAI 传输错误链核对（2026-11-26 已完成）**：`openai_upstream_transport_error.go` 的 16 行 W 独有差异逐行核对，仅 1 处是实质语义差。

| 项 | 内容 | W 依据 |
| --- | --- | --- |
| 调用方 context 到期 | 早退条件补 `errors.Is(err, context.DeadlineExceeded) && errors.Is(ctx.Err(), context.DeadlineExceeded)`——客户端自身超时不是上游故障，不换号也不冷却；此前本地只判 `context.Canceled`，会把客户端超时当账号故障写 30s `transport_timeout` | W `:221` |
| 其余 15 行 | import 路径、单常量声明（本地为 const 块）、7 行注释 | 非语义 |
| 本地独有 115 行 | passthrough 重试预算、流式响应头超时降级、`openAIOAuthGatewayRateLimitFailover`、`isDistillationGroupRequest`、`scheduleOpenCodeGoUsageActivity`、`globalTempUnschedulableEnabled` | fork 独有，保留 |
| 测试 | 新增 `TestHandleOpenAIUpstreamTransportError_CallerDeadlineExceeded_NoFailoverNoEviction`；原 `..._DeadlineExceeded_StillFailsOver`（非调用方到期仍换号）保持通过 | — |

**验证**：`go build ./...` `BUILD_EXIT=0`；`go test -tags=unit -run 'TestHandleOpenAIUpstreamTransportError' -v` 9 例全 PASS，`ok 3.202s`。

**P4 CC→native Anthropic 链补 2 项（2026-11-26 已完成）**：`openai_gateway_chat_completions_anthropic_native.go` 与 W 同名文件逐行比对，W 有 2 项能力本地缺：

| 项 | 内容 | W 依据 |
| --- | --- | --- |
| 端点归因 | 函数首行 `SetActualOpenAIUpstreamEndpoint(c, "/v1/messages")`，错误路径也有实际端点可归因 | W `:45` |
| 强制回传 usage | 新增 `anthropicChatStreamHasUsage`（逐字自 W `gateway_forward_as_chat_completions.go:598`），流循环里 `ccState.IncludeUsage = ccState.IncludeUsage \|\| anthropicChatStreamHasUsage(&event, payload)`——客户端未开 `stream_options.include_usage` 也能看到 usage | W `:493` |
| 测试 | 新增 `openai_gateway_cc_native_anthropic_usage_test.go`：端点断言 + 「客户端未声明 stream_options 时仍返回 usage」；**红绿验证**——注释掉该行 → FAIL（`usage must be forwarded...`），恢复 → PASS | — |
| 遗留 | `syncAnthropicResponsesUsage`/`normalizeAnthropicEventUsageForResponses` 依赖 W apicompat 缓存明细子系统，本地无，随 apicompat 缺口整体移植（见 §5.10） |

**验证**：`go build ./...` `BUILD_EXIT=0`；`go test -tags=unit -run 'TestForwardChatCompletionsViaNativeAnthropic|TestAnthropicChatStreamHasUsage|TestForwardAsChatCompletions'` 全 PASS，`ok 3.605s`。

**P4 Anthropic passthrough + composite 模型回显内容级补漏（2026-11-26 已完成）**：`gateway_anthropic_passthrough.go` / `gateway_upstream_response.go` / `composite_platform.go` 同为本地已存在文件，逐行比对后发现 3 类内容级缺口：①三处上游错误事件缺 Proxy 归因；②composite 路由改写模型后客户端仍应看到自己请求的公开模型名（流式 `message.model` / 非流式 `model`）；③Claude 5.5 收到会被拒绝的 thinking 模式时未做就地降级。

| 项 | 内容 | W 依据 |
| --- | --- | --- |
| Proxy 归因 | `gateway_anthropic_passthrough.go` 3 处 `OpsUpstreamErrorEvent` 补 `ProxyID` / `ProxyName` | W 同名 |
| composite 公开模型 | `composite_client_model.go` 语义的三个 helper 落到 `composite_platform.go`：`compositeClientModel(ctx, fallback)`（读 `RequestedPublicModelFromContext` + `ResolvedUpstreamModelFromContext`，上游模型与公开模型不同才回显公开名）、`restoreCompositeClientModel(ctx, body)`（非流式 body 的 `model` 回写）、`RewriteCompositeRequestModel(body, modelPath, upstreamModel)`（改写上游模型后立即做 thinking 适配） | W `composite_platform.go` |
| 流式回显 | `gateway_anthropic_passthrough.go` 流循环对 `message_start` 事件的 `message.model` 改写为公开名；`gateway_upstream_response.go` SSE 事件处理在 `needModelReplace` 块之后同样回写 `msg["model"]` | W 同名 |
| 非流式回显 | `gateway_anthropic_passthrough.go` `reverseToolNamesIfPresent` 之前、`gateway_upstream_response.go` `replaceModelInResponseBody` 之后各调 `restoreCompositeClientModel` | W 同名 |
| 桥接模型参数 | `openai_gateway_messages.go` 2 处（`ResponsesToAnthropic` 结果模型名、`state.Model`）、`openai_gateway_messages_chat_fallback.go` 2 处（`ChatCompletionsResponseToAnthropic`、`NewChatCompletionsToAnthropicStreamState`）改用 `compositeClientModel(ctx, originalModel)` | W 同名 |
| thinking 适配 | 新增 `service/claude55_thinking.go`（逐字）：`adaptThinkingToClaude55` —— Claude 5.5 拒绝的模式换成最接近可接受模式（`enabled`→`adaptive` 并删 `budget_tokens`；Sonnet 5.5 的 `disabled`→`between_tools`），其余模式留给 `validateClaude55Request` 判定 | W 同名 |
| 路由接线 | `routes/gateway.go` composite middleware 改用 `service.RewriteCompositeRequestModel(body, "model", upstreamModel)`（改写即适配 thinking），删除不再使用的 `sjson` import | W 同名 |
| 平台识别 | `DetectModelPlatform` 补齐 W 的模型族：`k3` / `k3-256k` → Kimi；`abab5` / `abab6` / `abab7` 前缀 → MiniMax | W 同名 |
| 测试 | 新增 `composite_client_model_test.go`：`TestCompositeClientModelReportsPublicName`、`TestAdaptThinkingToClaude55`（4 子例）、`TestRewriteCompositeRequestModelAdaptsThinking`、`TestDetectModelPlatformCompositeAdditions`（4 例） | — |
| 遗留 | `parseSSEUsagePassthrough` 的 Kimi/GLM/DeepSeek prompt 归一化（`normalizeAnthropicCompatiblePromptUsage` / `normalizeAnthropicPromptTotal` / `mergeRawAnthropicCacheCreationUsage`）**阻塞于 apicompat 共享层**（`shared/apicompat/types.go` 比 W 少 205 行，缺 `AnthropicUsage` presence 机制），属计费语义缺口，随「apicompat 共享层同步」专项整体移植，不加半截字段 | 见 §5.10 |

**P4 Anthropic passthrough + composite 验证（2026-11-26 实测）**：

| 验证项 | 命令 | 结果 |
| --- | --- | --- |
| 后端编译 | `go build ./...` | `BUILD_EXIT=0` |
| vet | `go vet ./internal/application/service/ ./internal/transport/http/server/...` | `VET_EXIT=0` |
| gofmt（改动文件） | `gofmt -l -w <改动文件>` | 输出为空 |
| composite 定向 | `go test -tags=unit -count=1 -run 'TestCompositeClientModelReportsPublicName\|TestAdaptThinkingToClaude55\|TestRewriteCompositeRequestModelAdaptsThinking\|TestDetectModelPlatformCompositeAdditions' -v ./internal/application/service/` | 4 例全 PASS，`ok 3.474s` |
| passthrough/messages 定向 | `go test -tags=unit -count=1 -run 'TestGatewayService_AnthropicPassthrough\|TestForwardMessages' ./internal/application/service/` | `ok 3.384s` |
| routes 全量 | `go test -tags=unit -count=1 ./internal/transport/http/server/routes/` | `ok 10.684s` |
| service 全量 | `go test -tags=unit -count=1 ./internal/application/service/`（日志 `F:\go-tmp-sub2api\svc-full-composite.log`） | `282.506s`；仅剩已登记环境例外 `TestOpenAIUsageBackgroundHandshakeLimitAndNoObserverCap` |

**P4 `gateway_forward.go` 归因 + 401 轮换（2026-11-26 已完成）**：与 W 同名文件逐行比对，`gateway_forward.go` 的 205 行 W 独有差异里除既有判定项（validationModel / isClaudeCode / sseStreamErrorEventFailover / TLS 传输）外，还有两类真缺口：8 处运维事件的 Proxy 归因、以及 401 时的 token 轮换恢复重试。

| 项 | 内容 | W 依据 |
| --- | --- | --- |
| Proxy 归因 | 8 处 `appendOpsUpstreamError(c, OpsUpstreamErrorEvent{...})` 补 `ProxyID` / `ProxyName` | W 同名 8 处 |
| 401 轮换恢复 | 新增 `rotatedClaudeAccessToken(ctx, account, rejectedToken)`（逐字）：仅 Anthropic OAuth + 账号仓库可用 + 拒绝 token 非空 + ctx 未取消时，重读最新账号；只有最新账号仍 Active 且可调度、且快照里的 token 与本次发送的不同才返回；返回前失效本地 token 缓存。三处接入：`Forward` 重试循环（`retriedRotatedToken` 单次）、`forward_as_chat_completions`、`forward_as_responses`（后两者把单次发送包成 `for retriedRotatedToken := false; ; { ... break }`） | W `gateway_forward.go:56` / `gateway_forward_as_chat_completions.go:149` / `gateway_forward_as_responses.go:156` |
| 测试 | 新增 `gateway_forward_rotated_token_test.go`（12 子例）：正常轮换 + 缓存失效、token 未变保留 401 策略、缓存失效失败仍返回、provider 为 nil、nil 账号/仓库、非 OAuth、空拒绝 token、仓库错误、最新账号缺失、ctx 取消不查库、最新账号不可调度 | — |

**P4 `gateway_forward` 归因/401 轮换 验证（2026-11-26 实测）**：

| 验证项 | 命令 | 结果 |
| --- | --- | --- |
| 后端编译 | `go build ./...` | `BUILD_EXIT=0` |
| vet | `go vet ./internal/application/service/` | `VET_EXIT=0` |
| 定向 | `go test -tags=unit -count=1 -run 'TestRotatedClaudeAccessToken' -v ./internal/application/service/` | 12 子例全 PASS，`ok 3.321s` |
| 桥接回归 | `-run 'TestForwardAsChatCompletions\|TestForwardAsResponses\|TestGatewayService_AnthropicPassthrough'` | `ok 3.841s` |

**P4 Anthropic Fast mode 服务档位（speed=fast → 2x 计费 + 只降不升）（2026-11-26 已完成）**：此前本地 `ParsedRequest` 不解析 `speed`、`ForwardResult` 没有 `ServiceTier` / `UpstreamResponseServiceTier`、observer 不记 `usage.speed`、Anthropic 计费路径完全不看档位——客户端用 Anthropic fast mode 时按标准价结算（漏收）。本轮把请求侧档位、上游观测与计费降档整链补齐。

| 层 | 内容 | W 依据 |
| --- | --- | --- |
| 请求解析 | `ParsedRequest.Speed`（`Anthropic speed（当前可计费值为 "fast"）`）；`parseGatewayRequestCurrentBody` 仅在 `domain.PlatformAnthropic` 下读 `speed`（小写 + trim）；`clearGatewayRequestDerivedState` 同步重置 | W `gateway_request.go:375` |
| thinking 判定 | `ThinkingEnabled` 补 `between_tools` 模式与 `(PlatformAnthropic && isClaude55SignedThinkingModel(model))`——Sonnet 5.5 的 `between_tools` 与 Claude 5.5 签名思考模型即使未显式声明 thinking 也算启用 | W `gateway_request.go:370` |
| 结果字段 | `ForwardResult.UpstreamResponseServiceTier`（上游 `usage.speed`）与 `ForwardResult.ServiceTier *string`（请求侧档位） | W `gateway_service.go:694/706` |
| 请求侧档位 | `anthropicSpeedModel` / `anthropicSpeedServiceTier` / `modelSupportsAnthropicFastMode`（逐字）+ `Forward` 具名返回 + `defer` 落 `ServiceTier`；只有 Anthropic 平台、`speed=fast`、非 Bedrock、模型属于 Fable/Mythos 5.2 / Opus 5 / Opus 4.8 才标记 | W `gateway_forward.go:903-949` |
| 上游观测 | `upstreamResponseModelObserver` 新增 `firstTier` / `firstTierConflict` / `terminalTier` + `ObserveServiceTier` / `ServiceTier` / `normalizeObservedOpenAIServiceTier` / `normalizeObservedAnthropicSpeed` / `observedUpstreamResponseServiceTier`；`ObserveOpenAI` / `ObserveAnthropic` 尾段记录档位（Anthropic 读 `message.usage.speed` / `usage.speed`） | W `upstream_response_model.go:28-160` |
| 结算 | 新建 `service_tier_billing.go`：`ServiceTierBillingResolution` / `ResolveBillingServiceTier`（只降不升，rank flex0 / default1 / priority2 / ultrafast3，未知不采信）/ `serviceTierCostRank` / `ApplyForwardServiceTierBillingResolution` / `logServiceTierBillingDowngrade` | W `service_tier_billing.go`（OpenAI 专用 `ResolveOpenAIServiceTierBilling` 不移植，本地 `resolveOpenAIBillingServiceTier` 已等价） |
| 计费接线 | `recordUsageCore`：`ApplyForwardImageBillingResolution` 之后 `logServiceTierBillingDowngrade(... ApplyForwardServiceTierBillingResolution(result))`；`buildRecordUsageLog` 写 `UsageLog.ServiceTier`；`calculateTokenCostWithPricing` 的 `CostInput.ServiceTier = optionalStringValue(result.ServiceTier)`（`fast` → `normalizeBillingServiceTier` → `priority` → 2.0x） | W `gateway_usage_billing.go:783/1313/1365` |
| 观测接线 | `gateway_anthropic_passthrough.go`、`gateway_upstream_response.go` 补 `UpstreamResponseServiceTier`；`gateway_forward_as_chat_completions.go` / `gateway_forward_as_responses.go` 此前完全没接 observer，补 `beginUpstreamResponseModelObservation` + `ObserveAnthropic` + `UpstreamResponseModel`/`Conflict`/`ServiceTier` 三字段（各 2 处） | W 同名文件 |
| helper | `usage_log_helpers.go` 新增生产版 `optionalStringValue`（此前仅测试文件里有一份，已删测试副本） | W `usage_log_helpers.go:13` |
| 测试 | 新增 `service_tier_billing_test.go`（`ResolveBillingServiceTier` 15 子例 + `ApplyForwardServiceTierBillingResolution` 5 子例 + `TestAnthropicFastModeGating` 8 子例）、`gateway_request_speed_test.go`（speed 解析 4 子例 + thinking 判定 6 子例 + observer tier 8 子例） | — |
| 遗留 | `CalculateCostWithLongContext` 分支（Gemini 专用）不带档位；OpenAI 链继续走本地 `resolveOpenAIBillingServiceTier`（读 `result.Usage.ServiceTier`），不改双轨 | 有意 |

**P4 Anthropic Fast 档位 验证（2026-11-26 实测）**：

| 验证项 | 命令 | 结果 |
| --- | --- | --- |
| 后端编译 | `go build ./...` | `BUILD_EXIT=0` |
| vet | `go vet ./internal/application/service/` | `VET_EXIT=0` |
| gofmt（改动文件） | `gofmt -l -w <改动文件>` | 均无输出 |
| 新增定向 | `go test -tags=unit -count=1 -run 'TestResolveBillingServiceTier\|TestApplyForwardServiceTierBillingResolution\|TestAnthropicFastModeGating\|TestParseGatewayRequestAnthropicSpeed\|TestParseGatewayRequestThinkingEnabledModes\|TestObservedUpstreamResponseServiceTier' -v ./internal/application/service/` | 全 PASS，`ok 3.549s` |
| 桥接 + 观测回归 | `-run 'TestForwardAsChatCompletions\|TestForwardAsResponses\|TestGatewayService_AnthropicPassthrough\|...'` | `ok 3.917s` |
| service 全量 | `go test -tags=unit -count=1 ./internal/application/service/`（日志 `F:\go-tmp-sub2api\svc-full-fasttier2.log`） | `281.319s`；仅剩已登记环境例外 `TestOpenAIUsageBackgroundHandshakeLimitAndNoObserverCap` |

**P4 raw CC 归因 + GPT-6 Sol/Luna 请求门（2026-11-26 已完成）**：`openai_gateway_chat_completions_raw.go` 的 W 独有差异主要是 fork 的结构性重构（`sendCCUpstreamRequest` / `streamRawChatCompletions` 拆分、断流检测 `terminal.IsTruncated`、预输出缓冲），但有两项真缺口：Ops 上游模型归因未写、GPT-6 Sol/Luna 的 tool+reasoning 门缺失（chat-only 账号会被上游拒绝而非提前 400）。

| 项 | 内容 | W 依据 |
| --- | --- | --- |
| Ops 归因 | raw CC 派发前补 `SetOpsUpstreamModel(c, upstreamModel)` | W `:101` |
| Sol/Luna 门 | 新增 `isOpenAIGPT6SolOrLunaModel`（逐字译为本地 `openai_compat_tool_model.go`：官方 ID + effort/compact 后缀白名单），在 `requiresResponsesForToolCalls` 门之后加：Sol/Luna + tools/functions 非空 + `reasoning_effort != "none"` → 400 | W `:103-107` |
| 测试 | 新增 `openai_gateway_gpt6_sol_luna_gate_test.go`：Sol/Luna ×（tool+reasoning 400 / reasoning=none 放行到上游）+ `isOpenAIGPT6SolOrLunaModel` 13 例 | — |
| 不移植 | `UpstreamResponseServiceTier` / `resolvedOpenAIUpstreamServiceTier`：本地 `OpenAIForwardResult` 用 `Usage.ServiceTier` 走 `resolveOpenAIBillingServiceTier`（等价） | 有意 |
| D-5 状态 | `validateGPT61CompatRequest` / `validateGPT61RawEffort` 及 `GPT62ModelID` / `ResponsesToolModelID` 已在本地接线；`TestD5MessagesMappedEffort` 覆盖 Messages→Responses/Chat 的非流式与流式映射，并覆盖 compact 允许/拒绝两个方向，Chat compact 的独立 chunk/merge 流式与非流式路径另有具名用例；`TestGPT61ChatOnlyToolGateUsesMappedModel` 覆盖 6.1/6.2 × chat/functions/responses/messages × stream false/true 的 tools/functions 门控。上批三包联合定向绿测另验证默认模型顺序、Codex 模板、fallback metadata 与两个 Ops 回归；不据此推断全部转发路径或 9 处使用点均已独立核实 | 见下 |

**P4 raw CC + Sol/Luna 门 验证（2026-11-26 实测）**：

| 验证项 | 命令 | 结果 |
| --- | --- | --- |
| 后端编译 | `go build ./...` | `BUILD_EXIT=0` |
| gofmt | `gofmt -l -w <3 个改动文件>` | 输出为空 |
| 新增定向 | `go test -tags=unit -count=1 -run 'TestGPT6SolLunaChatOnlyToolGateWithReasoning\|TestIsOpenAIGPT6SolOrLunaModel' -v ./internal/application/service/` | 全 PASS，`ok 3.312s` |
| 既有门回归 | `-run 'TestGPT61ChatOnlyToolGateUsesMappedModel\|TestForwardAsRawChatCompletions\|TestRawChatCompletions'` | `ok 3.492s` |

**P4 Gemini chat compat 补 4 项（2026-11-26 已完成）**：`gemini_chat_completions_compat_service.go` 与 W 逐行比对，除结构性重构外有 4 项缺口，其中 Vertex 计价倍数属**计费**问题。

| 项 | 内容 | W 依据 |
| --- | --- | --- |
| Proxy 归因 | 3 处 `OpsUpstreamErrorEvent` 补 `ProxyID` / `ProxyName` | W 同名 |
| Vertex 计价倍数 | 结果补 `UpstreamPriceMultiplier: VertexUpstreamPriceMultiplier(account, mappedModel, "")`——此前 Vertex Gemini chat 请求丢失按实际端点计价的倍数 | W `gemini_chat_completions_compat_service.go` |
| 池模式自定义错误码 | `ErrorPolicySkipped && IsCustomErrorCodesEnabled` → `recordGeminiCustomCodeSkippedError` + 统一 `geminiCustomCodeSkippedClientMessage`，与 messages 兼容层一致 | W `gemini_messages_compat_service.go:1799` |
| Gemini 工具边界 | 新建 `gemini_tool_call_boundary.go`（逐字）：`geminiToolCallBoundary` / `geminiToolCallArgsJSON`，流式同名 tool call 按 id / 字符串参数 / JSON 快照区分「同一调用增量」与「独立调用」，替代本地仅按函数名切块（同名独立调用会被错误合并成一个 tool_use 块） | W `gemini_tool_call_boundary.go` 全文 |
| 测试 | 新增 `gemini_tool_call_boundary_test.go`（6 + 4 子例） | — |

**P4 Gemini chat compat 验证（2026-11-26 实测）**：

| 验证项 | 命令 | 结果 |
| --- | --- | --- |
| 后端编译 | `go build ./...` | `BUILD_EXIT=0` |
| vet | `go vet ./internal/application/service/` | `VET_EXIT=0` |
| gofmt | `gofmt -l -w <3 个改动文件>` | 输出为空 |
| 定向 | `go test -tags=unit -count=1 -run 'TestGeminiToolCallBoundary\|TestGeminiToolCallArgsJSON\|TestGeminiForwardAsChatCompletions\|TestGeminiChatCompletions' -v ./internal/application/service/` | 全 PASS，`ok 3.347s` |
| service 全量 | `go test -tags=unit -count=1 ./internal/application/service/`（日志 `F:\go-tmp-sub2api\svc-full-geminichat.log`） | `277.644s`；仅剩已登记环境例外 `TestOpenAIUsageBackgroundHandshakeLimitAndNoObserverCap` |

**P4 `openai_gateway_passthrough.go` 流式终态分类（2026-11-27 已完成）**：与 W 逐函数比对后确认，本地流式终态错误的**状态码语义塌陷**是影响面最大的一处：

| 项 | 本地此前行为 | W 语义（已补齐） |
| --- | --- | --- |
| `openAIStreamFailureStatus` | 仅保留 429，其余（401/403/529/503-capacity）全部塌成 502 | 保留 401/403/429/529；503 仅在 capacity shed 时保留；其余 502 |
| `openAIStreamFailedEventSemanticStatus` | 缺少结构化 access-state → 403 分支 | 补 `isOpenAIUpstreamAccessStateError` → 403 |
| `openAIStreamErrorEventShouldFailover` | 整块缺失（裸 `type:error` 事件无专用判定） | 逐字新建：cyber/context-window 不换号；access-state 换号；401/403(凭据信号)/429/529 换号；transient 换号；其余按 temporary/try again/please retry |
| `handleOpenAIStreamTerminalAccountSideEffects` | 整块缺失 → 流内终态失败**从不**驱动账号健康 | 逐字新建：作为 401/403/429/503/529 流内终态的唯一账号副作用入口，403 仅在有结构化凭据信号时才动账号；429 经 `openAIWSSemantic429Headers` 只在 Spark 配额场景保留外层 headers |
| `openAIStreamCredentialAuthFailure` / `openAIStream403AccountFailure` | 缺失 | 逐字新建（凭据失败 vs 请求级 permission 拒绝的判别） |
| `openAIStreamErrorStatusPaths` | 内联匿名数组 | 提为包级变量，供语义状态/凭据判定/access-state 排序复用 |
| `newOpenAIStreamFailoverError` 分类 | 手工构造，丢失 `ClientStatusCode`/`ClientMessage`/`Stage`（容量降载与 access-state 耗尽时回写不出上游消息） | 复用 `applyOpenAIUpstreamAccessAndCapacityClassification`；类型化故障保留原始 payload，其余用通用信封；新增 `StreamFailedFrame` |
| `IsOpenAICapacityShed` | 缺失 | 新建（`Scope==Request && capacity shed`），供 handler 耗尽路径回写上游重载消息 |
| `ApplyOpenAIStreamFailedFrameRule` / `OpenAIStreamFailedFrame` | 缺失 | 逐字新建；CC / Responses / Messages / 通用 failover 耗尽路径接入，使触发 failover 的流内帧在耗尽后仍能命中错误透传规则 |
| 依赖 helper | `isOpenAIUpstreamAccessStateError` / `isOpenAIUpstreamAccessStateCode` / `isOpenAIHTTPUpstreamAccessStateError` / `openAIUpstreamAccessUnavailableClientMessage` / `OpenAIUpstreamAccessStateReason` / `OpenAIHTTPContinuationUnsupportedReason` / `openAICapacityShedClientMessage` / `openAIWSSemantic429Headers` 全部缺失 | 全部按 W 逐字补入 `openai_gateway_upstream_errors.go` 与 `openai_ws_forwarder_support.go`；`handleOpenAIAccountUpstreamError` 增加 access-state 快路径（`handleAuthError` + `BlockAccountScheduling`） |
| 测试 | — | 新增 `openai_stream_terminal_classification_test.go`（14 个测试函数，含多组子例） |

**有意保留的架构差异**：W 的 `newOpenAIAccountFailoverErrorWithClassificationHeaders` 依赖 `RequestScopedTransient` 字段与 `SameAccountRetryDeadline`（OAuth 429 同账号重试截止时间）体系，本地 fork 无该体系；本次以 `Scope == GatewayFailureScopeRequest` 作为等价判据，未引入 W 的 `RequestScopedTransient` 字段。W 的 `nonStreamingTerminalFailureFailover` 在本地由既有 `handleOpenAIResponseFailedBeforeOutput` 等价覆盖（本地该函数还额外做了 capacity 冷却与透传规则顺序判定），故不重复移植。

**P4 `openai_gateway_passthrough.go` 流式终态分类验证（2026-11-27 实测）**：

| 验证项 | 命令 | 结果 |
| --- | --- | --- |
| 后端编译 | `go build ./...` | `BUILD_EXIT=0` |
| vet | `go vet ./internal/application/service/... ./internal/transport/http/handler/...` | `VET_EXIT=0` |
| gofmt | `gofmt -l -w internal/application/service internal/transport/http/handler` | 输出为空 |
| 新增定向 | `go test -count=1 -run 'TestOpenAIUpstreamAccessState\|TestOpenAIHTTPAccessState\|TestOpenAIStreamSemanticStatus\|TestOpenAIStreamCredentialAuthFailure\|TestOpenAIStreamErrorStatusAlias\|TestOpenAIStreamBareError\|TestOpenAIStream403\|TestOpenAIStreamTerminal\|TestOpenAIStreamFailover\|TestApplyOpenAIStreamFailedFrameRule\|TestOpenAIStreamStatusAliases' ./internal/application/service/` | 全 PASS，`ok 3.421s` |
| handler 全量 | `go test -count=1 ./internal/transport/http/handler/...` | 5 包全 `ok`（37.842s / 3.323s / 0.170s / 0.200s / 0.163s） |
| service 全量 | `go test -count=1 ./internal/application/service/`（日志 `F:\go-tmp-sub2api\svc-full-p4-passthrough.log`） | `178.755s`；仅剩已登记环境例外 `TestOpenAIUsageBackgroundHandshakeLimitAndNoObserverCap` |

**P4 Responses client tool 映射（custom / tool_search）补漏（2026-11-27 已完成）**：W 的 `openAIResponsesClientToolMapping` 家族（7 个函数）本地完全缺失，导致 CN 原生 Responses 与透传链无法把客户端 `custom` / `tool_search` 工具降级为上游可接受的 `function`，也无法在响应侧还原成 `custom_tool_call`。

| 项 | 内容 |
| --- | --- |
| 新建 `openai_responses_client_tools.go` | `adaptOpenAIResponsesClientTools` / `needsOpenAIResponsesClientToolAdaptation`（深度扫描工具类型）/ `openAIResponsesClientToolMapping` / `set·clearOpenAIResponsesClientToolMapping` / `restoreOpenAIResponsesClientToolPayload`，逐字 W；复用本地 `apicompat.AdaptResponsesClientTools` / `RestoreResponsesClientToolPayload` |
| 请求侧改写 | `Forward`：CN 原生 Responses（`UsesNativeCNResponses` + APIKey + 非 compact）改写；`forwardOpenAIPassthrough` 顶部 `clear` 复位（failover 换号防脏状态） |
| 响应侧还原 | 原生流式：`resp.Body` 经 `newGrokResponsesClientToolStreamBody` 字节层还原（`response.function_call_arguments.done` → `response.custom_tool_call_input.done` 等）；原生缓冲 / 透传流式 / 透传非流式：`restoreOpenAIResponsesClientToolPayload` 与既有 grok/namespace 还原串联 |
| 有意分歧 | W 还会对 OpenAI API-key **透传**降级 custom 工具；本地 fork 既有用例 `TestOpenAIResponsesPassthroughPreservesNativeCustomTools` 明确要求透传保留原生 custom 工具（本地 `openai_compat` 支持 `custom`），因此保留本地行为并在审计文档标注 |
| 测试 | 新增 `openai_responses_client_tools_test.go`（8 函数）：adapt 语义 / trailing data / tool_search 降级 / mapping 复位 / DeepSeek native 流式与非流式还原 |

**P4 Responses client tool 映射验证（2026-11-27 实测）**：

| 验证项 | 命令 | 结果 |
| --- | --- | --- |
| 后端编译 | `go build ./...` | `BUILD_EXIT=0` |
| vet | `go vet ./internal/application/service/` | `VET_EXIT=0` |
| 定向 | `go test -count=1 -run 'TestAdaptOpenAIResponsesClientTools\|TestNeedsOpenAIResponsesClientToolAdaptation\|TestResponsesFunctionUpstreamsLowerToolSearchDiscoveryOutput\|TestClearOpenAIResponsesClientToolMapping\|TestDeepSeek\|TestOpenAIResponsesPassthroughPreservesNativeCustomTools\|TestResponsesCustomInputHTTPBeforeUpstreamDone'` | 全 PASS，`ok 3.246s` |
| service 全量 | `go test -count=1 ./internal/application/service/`（日志 `F:\go-tmp-sub2api\svc-full-clienttools.log`） | `178.158s`；仅剩已登记环境例外 `TestOpenAIUsageBackgroundHandshakeLimitAndNoObserverCap` |

**P4 `upstream_models.go`（2026-11-27 已完成前两项，余两项有意保留差异）**：与 W 逐函数比对（W 66 函数 / 本地 28 函数），确认以下真实缺口并已补齐：

| 项 | 缺口 | 处理 |
| --- | --- | --- |
| Vertex 服务账号模型同步 | 本地 `buildGeminiUpstreamModelsRequest` 对带 `project_id` 的 OAuth/SA 账号直接返回「Gemini Code Assist model listing is not supported」，**Vertex 账号完全无法同步模型** | 逐字移植 `fetchVertexGeminiUpstreamModels` / `listVertexGeminiPublisherModels` / `buildVertexPublisherModelsURL` + 常量 `vertexPublisherModelsPageSize=300` / `MaxPages=20` / `publishers/google/models/`；在 `fetchUpstreamSupportedModels` 里按 `IsGemini() && IsVertexServiceAccount()` 分发；只保留 `publishers/google/models/gemini-*`，区域端点过滤掉 gemma/veo/automl |
| `UpstreamModelSyncError.StatusCode` | 本地错误不带上游状态码，无法区分「列表端点不存在」与真实故障 | ✅ 加字段并在两处 HTTP 错误构造处填充 |
| `UpstreamModelSyncErrorInternal` | 本地只有 configuration / unsupported / upstream 三类 | ✅ 补 internal 类 + `newUpstreamModelSyncInternalError` |
| `upstreamModelListEndpointUnsupported` / `upstreamModelSyncStatusCode` | 缺失 | ✅ 逐字补（404/405 才视为端点不可用） |
| 配置模型回退 | 本地列表端点 404 时同步直接失败；W 会回退到 `model_mapping` 目标 | ✅ `SyncUpstreamModelCatalog` 增加回退：404/405 + 存在具体映射目标 → 返回仅含 ID 的 catalog（不写 snapshot，避免用无能力元数据覆盖既有快照）；并新增 `configuredUpstreamModelsForCapabilitySync` |
| 翻页途中 404 误判 | — | ✅ 首页之后的状态码清零，避免中途失败触发配置回退（W 语义） |
| 测试 | — | ✅ 新增 `upstream_models_vertex_test.go`（12 函数，含 2 个本地补充用例：配置回退成功 / 无配置时仍失败） |

**有意保留的架构差异（未移植，原因如下）**：

| W 能力 | 本地替代 | 判定依据 |
| --- | --- | --- |
| `fetchModelsDevRegistry` / `upstreamCatalogNeedsRegistry` / `mergeUpstreamModelMetadata` / 完整性判定（models.dev 在线注册表） | `modules/modelcatalog`：`fallbacks.json`（由仓库价格资源生成、`Never fetched on a request path`）+ `modelcatalog.Fill` 在读取侧回填（`openai_codex_known_metadata.go` / `openai_codex_models_metadata.go` / `openai_codex_models_service.go`） | 本地 fork 用编译期目录替代在线注册表；若要移植需同时替换 `Descriptor`↔`UpstreamModelMetadata` 两套元数据模型、snapshot 结构与 admin DTO，属独立工作流 |
| `GrokCatalogObservation` / `PersistGrokCatalogObservation`（同步尝试历史：success/failed/configured_fallback） | `grok_model_catalog.go` + `modelcatalog.EvaluateGrok`（基于 snapshot + mapping + TTL 的 `GrokDiagnostics`） | 本地保留诊断能力但不落「上次尝试」；补此能力需新增存储字段与 admin DTO |
| `capabilitySyncModelIDs`（媒体模型不参与完整性判定） | 本地无完整性判定概念，故无对应 | 随 models.dev 专项一起处理 |

**P4 `upstream_models.go` 验证（2026-11-27 实测）**：

| 验证项 | 命令 | 结果 |
| --- | --- | --- |
| 后端编译 | `go build ./...` | `BUILD_EXIT=0` |
| gofmt | `gofmt -l -w <2 个改动文件>` | 输出为空 |
| 新增定向 | `go test -count=1 -run 'TestBuildVertexPublisherModelsURL\|TestFetchUpstreamSupportedModelsVertex\|TestSyncUpstreamModelCatalogVertex'` | 12 例全 PASS，`ok 2.938s` |
| 模型同步回归 | `-run 'TestFetchUpstreamSupportedModels\|TestSyncUpstreamModelCatalog\|TestUpstreamModel\|TestModelCatalog\|TestGrokCatalog'` | `ok 3.095s` |
| handler 全量 | `go test ./internal/transport/http/handler/...` | 5 包全 `ok` |
| service 全量 | `go test -count=1 ./internal/application/service/`（日志 `F:\go-tmp-sub2api\svc-full-upstream-models.log`） | `175.968s`；仅剩已登记环境例外 `TestOpenAIUsageBackgroundHandshakeLimitAndNoObserverCap` |

`openai_models_list.go` 子系统在 P0 收尾第三轮整块移植后，另余 3 项**非 P0** 差异（详见第 3 节 P0 收尾第三轮末尾的表）：

| # | 项 | 性质 | 归属 |
| --- | --- | --- | --- |
| D-1 | ~~`FetchPinnedOpenAIModelsList` 等 5 个函数（137 行）~~ | ✅ 已完成（P6 G2） | `3938fcb49`：分组 Codex models manifest 配置（schema、迁移 285、repo、DTO、admin）与 pinned / configured 清单分支；随 `c7e8a9532` 合入 |
| D-2 | ~~OAuth manifest 与模型列表共享账号级缓存~~ | ✅ 已完成（P6 G2） | `fbb4fc99a`：`FetchCodexModelsManifest` 直接返回 `*OpenAIModelsResponse`，OAuth 与 API-key 均经 `fetchCachedOpenAIModels`；缓存 TTL/上限随 W 改为 60s/512；随 `c7e8a9532` 合入 |
| D-3 | ~~OAuth/Setup Token 透传跳过异族厂商模型~~ | ✅ 已完成（P6 G2） | `3938fcb49`：OAuth passthrough 可服务模型判定；随 `c7e8a9532` 合入 |
| D-4 | ~~`openai_gateway_ollama_cloud_cc_reasoning.go` reasoning 归一化~~ | ✅ 已完成 | 见本节上文「P4 D-4」；连带 `openai_json_object_field_edit.go` 与 raw CC 三处调用点 |
| D-5 | GPT-6.2 模型族（`GPT62ModelID` / `CodexGPT62{Sol,Astra}Metadata` / `ValidateGPT62ReasoningEffort` / 默认模型列表 / `ResponsesToolModelID` / instructions 模板）+ GPT-6.x 映射后 effort 校验 | 模型族实现已在本地；本次静态核对了 service 层 `validateGPT61CompatRequest` / `validateGPT61RawEffort` 调用点：Responses、Chat Completions（含 raw / native Anthropic）、Messages（含 native Anthropic、Responses 与 Chat fallback）、WS managed ingress 与 passthrough；原生 Anthropic 和两类 WS 均已有映射后拒绝用例，两条 WS 路径均覆盖首轮映射到 GPT-6.1 后续帧省略 model 仍按会话模型拒绝 | `codex_gpt62_{sol,astra}.json`、`shared/openai/constants.go` 与对应接线已存在；`ValidateGPT62ReasoningEffort` 目前仅有定义，service effort 入口通过能识别 GPT-6.2 的 `ValidateGPT61ReasoningEffort` 覆盖；2026-11-29 全量单测中 `TestD5MessagesMappedEffort`、`TestGPT61ChatOnlyToolGateUsesMappedModel` 随 service 包通过；`ValidateGPT62ReasoningEffort` 仍无调用点 |

**P4 `gemini_messages_compat_service.go` 内容级补漏（2026-11-27 已完成 11 项；原「另 1 项待接线」已于同日补齐，见本节末行与下一节）**：该文件在本地已存在（3367 行，W 4144 行），因此不在任何「缺失文件清单」里；逐函数双向比对（W 97 函数 / 本地 84 函数）＋ `git diff --no-index --unified=0`（W 独有 1155 行 / 本地独有 378 行）后确认以下真实缺口并已逐字补齐：

| 项 | 缺口 | W 依据 |
| --- | --- | --- |
| Vertex 请求构造 | 本地 `Forward`/`ForwardNative`/`ForwardChatCompletions` 三处 ServiceAccount 分支直接 `buildVertexGeminiURL(project_id, VertexLocation, …)` + 硬编码 Bearer：**Vertex API Key 账号（`auth_mode=apikey`）必然拼出 `projects//locations/…` 空项目地址**，且不支持 Express mode；引用显式缓存时也不会按缓存所在区域发送 | `buildVertexGeminiAccountURL` / `buildVertexGeminiExpressURL` / `validateVertexGeminiAction` / `setVertexGeminiAuth`（`vertex_service_account.go:341-398`）——本地此前整组缺失，已逐字补入并在三处接线 |
| 缓存透传（循环内） | `cachedContentPassthroughInLoop` 缺失：引用不存在的缓存 / 绑定缓存的 429·5xx 会先被错误策略判成账号故障，写临时不可调度 | `:1502-1519` |
| 缓存透传（错误分支） | `writeGeminiCachedContentNotFound` 缺失：缓存不存在被通用映射成 502，且污染账号健康归因 | `:1364-1375`、`:1432-1442` |
| `boundCacheUpstreamPassthroughError` | 缺失 → `BoundUpstreamPassthrough` 永远不被设置，`handler/gemini_cached_contents_handler.go` 的 `handleGeminiCachedContentFailoverExhausted` 是**死代码** | `:1560-1586` |
| `recordGeminiNativeUpstreamError` / `upstreamErrorDetail` | 缺失（本地内联了部分逻辑但无 ops 归因函数） | `:1524-1558` |
| ForwardResult 计费字段 | `Forward` 与 `ForwardNative` 都漏赋值 `ImageEndpoint` / `UpstreamPriceMultiplier`；`ForwardNative` 另漏 `ReasoningEffort`（`Forward` 有）。Vertex 多区域端点计价倍数因此恒为 1，图片端点标记恒缺 | `:1080-1084`、`:1621-1625` |
| 第三方上游 429 | `Account.IsGeminiThirdPartyAPIKey` + `handleGeminiThirdParty429` 缺失：第三方 API Key 被套用 AI Studio「PST 午夜重置」语义，冷却到次日 | `account.go:354-358`、`:3254-3268` |
| Vertex 429 兜底冷却 | 本地裸用 `time.Minute`，且缺共享容量 429 的「保持可调度」日志与 `geminiVertexFallbackCooldown` 常量 | `:3198-3207` |
| `geminiQuotaTierKeyForAccount` | 缺失 `IsGeminiThirdPartyAPIKey() || IsVertexServiceAccount()` 短路：第三方与 Vertex 按量付费被套用 Google 账号等级模拟配额 | `gemini_quota.go:373-376` |
| 尾部 functionResponse turn 拆分 | 缺失：工具结果后紧跟用户文本时，合并后的末轮以 `functionResponse` 开头却还带其它 part，Gemini 报误导性 `Requests ending with a model turn are not supported.` | `:3683-3710` |
| 429 显式重试解析 | 补 `parseGeminiRetryDelayResetTime`（quotaResetDelay 优先、RetryInfo 15min 上限、regex 回退），供第三方 429 使用 | `:3281-3324` |
| 测试 | 新增 `gemini_upstream_gaps_test.go`（6 组）：Express mode URL / cachedContentLocation 区域路由 / `IsGeminiThirdPartyAPIKey` / 缓存不存在透传重建 / 普通 5xx 不透传 / `BoundUpstreamPassthrough` 契约 / 尾部 functionResponse 拆轮 | 同上 |

**有意保留 / 待接线的差异（明确记录，非等价替代）**：

| 项 | 现状与判定依据 |
| --- | --- |
| `RequestScopedTransient` | 本地无该字段；`boundCacheUpstreamPassthroughError` 以 `Scope = GatewayFailureScopeRequest` 表达同一语义（与 `openai_gateway_upstream_errors.go` 的既有映射一致），且只在 `RetryableOnSameAccount` 为真时设置（与 W 的 `RequestScopedTransient: retryable` 一致），已由 `TestGeminiForwardNative_BoundCacheUpstreamGatewayErrorsRetryablePerPoolModeCodes` 断言 |
| `writeGeminiCustomCodeSkippedError` / `writeGeminiNativeUpstreamError` | ✅ 已按冻结 W 直接移植至 `gemini_pool_failover.go` 并接入 `Forward`、`ForwardNative` 四个出口；原“语义等价”结论撤销。`recordGeminiCustomCodeSkippedError` 仍由 Chat Completions 调用而保留 |

**P4 绑定缓存转发接线 + Antigravity 模型声明（2026-11-27 已完成）**：上一轮把这两项误判为「有意保留」，经复核均为真实缺陷，已按 W 原文补齐。

| 项 | 修复内容 | W 依据 |
| --- | --- | --- |
| 缓存引用解析 | v1beta 转发循环补 `resolveGeminiCachedContentBinding` 调用（body 改写为上游资源名 + 归属/模型校验），放在渠道映射之后、订阅读取之前 | `gemini_v1beta_handler.go:411-414` |
| 会话粘性豁免 | 绑定缓存时跳过 `extractGeminiCLISessionHash` 与内容哈希，`useDigestFallback` 也置否 | `:466-472`、`:498` |
| 账号硬绑定与排除集 | `maxAccountSwitches = 0`、`sessionBoundAccountID = binding.AccountID`、`WithGeminiCachedContentBound(ctx)`、`GeminiExplicitCacheExclusions(ctx, groupID, accountID)`；循环内 `mergeAccountIDSets(exclusions, failed)`，选中账号不符即 `ErrNoAvailableAccounts` | `:563-606` |
| 失败分支 | 选号失败 / 利润否决 / failover 耗尽三处都走 `handleGeminiCachedContentFailoverExhausted`（未绑定时自动回落原路径） | `:599-608`、`:721-725`、`:779-782` |
| `GeminiExplicitCacheExclusions` | 本地早已存在（`gemini_cached_content.go`，此前因 glob 写法无效被误判为缺失） | 同名文件 |
| Antigravity 模型声明 | 逐字移植 `AntigravityGeminiModelIDs` + service 包 `isAntigravityGeminiModel`（`HasPrefix(normalize, "gemini-")`，与既有 `isAntigravityGeminiTextModel` 的「排除 -image」语义不同） | `gemini_messages_compat_service.go:498-522`、`model_rate_limit.go:158-160` |
| 模型列表接线 | ListModels 用实际账号声明替换静态 `antigravity.FallbackGeminiModelsList()`（惰性加载，避免自定义列表路径查账号）；`PrepareGeminiModelsMetadata` 快路径合并 Antigravity 键；上游回退改 `mergeGeminiModelLists(DefaultModels, agModels)`；上游 200 时 `appendUpstreamGeminiModels` 补齐 | `:40-132` |
| 模型详情接线 | GetModel 的声明判定补 `AntigravityGeminiModelIDs` 覆盖（此前只认 Gemini 账号声明，Antigravity 独有模型恒 404） | `:283-290` |
| 模型列表 helper | 新增 `mergeGeminiModelLists` / `appendUpstreamGeminiModels` / `filterUpstreamGeminiModelsBody`（逐字，保留 `nextPageToken` 等信封字段） | `:134-237` |
| 白名单过滤 | 上游 200 时按 `GroupModelAllowlist` 过滤 `models[].name`，仅在有条目被移除时替换响应体 | `:124-130` |
| 测试 | 新增 `gemini_cached_content_not_found_test.go`（W 6 组：缓存不存在 3 动作不罚账号、绕过临时不可调度规则、其他 403 仍罚账号、`isGeminiCachedContentNotFound` 9 子例、Vertex 400/404 三子例、绑定缓存 429/503 两族）；新增 `gemini_antigravity_models_test.go`（3 函数）；新增 `gemini_models_merge_test.go`（3 函数） | 同名文件 |

**P4 绑定缓存 + Antigravity 声明 验证（2026-11-27 实测）**：

| 验证项 | 命令 | 结果 |
| --- | --- | --- |
| 后端编译 | `go build ./...` | `BUILD=0` |
| vet | `go vet ./internal/application/service/ ./internal/transport/http/handler/` | `VET=0` |
| gofmt（仅改动文件） | `gofmt -l -w <10 个改动文件>` | 输出为空 |
| 新增缓存/声明定向 | `go test -tags=unit -run 'TestGeminiForwardNative_CachedContent\|TestIsGeminiCachedContentNotFound\|TestGeminiForwardNative_BoundCache\|TestAntigravityGeminiModelIDs\|TestIsAntigravityGeminiModel'` | 全 PASS |
| 新增 handler helper 定向 | `go test -tags=unit -run 'TestMergeGeminiModelLists\|TestAppendUpstreamGeminiModels\|TestFilterUpstreamGeminiModelsBody'` | 全 PASS |
| handler 全量 | `go test ./internal/transport/http/handler/... -tags=unit -count=1`（日志 `F:\go-tmp-sub2api\handler-full-cache.log`） | 5 包全 `ok`（69.632s / 4.636s / 3.047s / 2.675s / 0.142s） |
| service 全量 | `go test ./internal/application/service/... -tags=unit -count=1`（日志 `F:\go-tmp-sub2api\svc-full-cachewire.log`） | 该批次未留存结果；2026-11-29 全量复跑 `ok`（275.180s） |

**P4 `gemini_messages_compat_service.go` 验证（2026-11-27 实测）**：

| 验证项 | 命令 | 结果 |
| --- | --- | --- |
| 后端编译 | `go build ./...` | `BUILD_EXIT=0` |
| vet | `go vet ./internal/application/service/... ./internal/transport/http/handler/...` | `VET_EXIT=0` |
| gofmt（仅改动文件） | `gofmt -l -w <7 个改动文件>` | 输出为空 |
| 新增 6 组定向 | `go test ./internal/application/service/ -run 'TestBuildVertexGeminiAccountURL\|TestIsGeminiThirdPartyAPIKey\|TestCachedContentPassthroughInLoop\|TestBoundCacheUpstreamPassthroughErrorContract\|TestConvertClaudeMessagesSplitsTrailingFunctionResponseTurn'` | 全 PASS，`ok 3.052s` |
| Gemini/Vertex 回归 | `go test ./internal/application/service/ -run 'Gemini\|Vertex'` | `ok 5.014s` |
| handler 全量 | `go test ./internal/transport/http/handler/...` | 5 包全 `ok`（37.829s / 3.235s / 2.168s / 0.175s / 0.140s） |
| service 全量 | `go test ./internal/application/service/... -count=1`（日志 `F:\go-tmp-sub2api\svc-full-gemini.log`） | `177.293s`；仅剩已登记环境例外 `TestOpenAIUsageBackgroundHandshakeLimitAndNoObserverCap` |

### P6 — 上游分组合入（2026-11-30）

集成分支 `p6/int` 逐组 `git merge --no-ff`，每组合入后全量验证，再 `--ff-only` 推进 `sync/from-source-20261123`。

| 组 | 合入点 | 主要提交 | 内容 | 合入后修正 |
| --- | --- | --- | --- | --- |
| G2 | `c7e8a9532` | `21356276a`、`3938fcb49`、`74e138433`、`fbb4fc99a` | Codex untrusted context 归一化；分组 Codex models manifest（迁移 285）与 pinned 清单；OAuth 账号身份隔离；manifest 账号缓存统一；D-1/D-2/D-3 | 无冲突 |
| G1 | `5103a6e3e` | `e3b0118d6`、`7ac1b6202`、`4c9e64b08`、`229d7a97f`、`1c4650c64`、`900c1f335` | Responses 输入兼容 HTTP/WS 接线、compact 模型 fallback、invalid_encrypted_content lineage、WS 执行作用域、WS web search 激活、buffered hosted items | `9649632d0`：大请求夹具按 W 恢复 `fc_valid` |
| G4 | `18dce9dbe` | `8b0034ca2` | 平台校验、Ollama Cloud 429、OpenAI API-key 健康熔断、CN adaptive 连接测试、OpenCode Go 用量、Claude reset credits | 无冲突 |
| G5 | `bfb6241d5` | `8ee2a6ea0`、`ebc7df799`、`c68f73385` | SSE 传输限额跨路径接线、SSE usage 渐进合并、终止事件全零 usage 守卫 | `d1ef50f02`：测试适配 G1 新增 account 参数 |
| G6 | `9447a1cf6` | `4ec1dced2`、`763ccda1e`、`fc4badbe2` | provider profile 与默认端点判定；账号统计定价拒绝分时定价；concrete_platform 兼容 multimodal | `00ae40a72`：删除 G4 的 L 适配，统一用 provider profile 判定 |
| model_protocol_catalog | `876d73465` | 同左 | 逐字移植 W `model_protocol_catalog.go`；三处按模型分流改用 `resolveUpstreamProtocolFor`；`IsHeaderOverrideEligible`、`GetOpenAIBaseURL` 按 W 改为多协议供应商判定（保留 L 独有 TypeSafe/Multimodal） | 偏差：W `account_test_service.go:456` 未接入（L 无 `testModelRoutedAccountConnection`） |
| 分组模型白名单 | — | `225eeed08` | 逐字移植 W `group_model_allowlist.go` 与测试：`*` 可出现在条目任意位置（G8 白名单编辑依赖） | 偏差：测试用例 `gpt-5.5-codex-high` 改为 `gpt-5.5-high`（L 严格变体匹配把 gpt-5.5-codex 归到 gpt-5.3-codex） |
| G7（已提交子集） | `56656f271` | `7b261f0dc`、`cd6da16c4`、`f79b3fb70`、`cd6da351a` | 分组视频/语音/搜索计价与 `force_openai_ultrafast` 字段（迁移 281–283、294）、`restrict_public_groups`（迁移 288）与鉴权缓存 v33 | 丢弃 G7 `289_group_codex_models_manifest_config.sql`（与 G2 的 285 同一 DDL）；Ent 按合并后 schema 重新生成 |
| G8 | `f3101f8a3` | `783c86029`、`64c122989`、`c08cdf01d`、`572c4c538` | 系统日志保留周期选择器、分组手工模型白名单编辑 | 无冲突 |
| G9 | `26754e9f4` | `9cb799ab2`、`ad7b01b1d`、`bdcff7302`、`9a0f4c85e`、`f1bffa28b`、`ad4b1942b`、`800c75ebd`、`2fc995c5f` | 上游请求 ID、国产平台地址预设、API 密钥批量编辑、MCP 登录回跳、Gemini 第三方显式缓存、OpenCode 多协议规则保留、过期用量请求忽略 | 无冲突 |
| 合入后修正 | — | `cd12ec07b` | 按 W 补齐 `restrict_public_groups` 管理端 Create/Update、AdminUser DTO、受限密钥 `groups.read` 投影与前端类型/文案（字段并入 L 委派权限检查）；G9 lint（prop 修改）；`AccountUsageCell` 用量加载抽到 `useAccountUsageLoader`；`EditAccountDialog` 合并导入；动态文案键登记；P6 改动且引用 unit 辅助的 service 测试加 unit 构建标签 | — |
| R1 | `23832b908` | `052319b2a` | 逐字移植 W `backup_restore_state.go`：恢复开始即写 running 预留（`RestoreStartedAt`），迟到的恢复结果不得重建已删记录或释放新预留，恢复中禁止删除备份；最小依赖 `lockBackupRecordUpdates`（W `backup_retention.go:16-69`，Redis 优先、否则 PG advisory） | 偏差：未移植月度归档分支；写锁 TTL 用 W 的 35 分钟。`recoverStaleRecords` 仍按 L 原逻辑把启动时所有 running 恢复标为失败 |
| R2 | `73e9d5de5` | `3fd5305c3`、`39644f0c5` | 逐字移植 W `openai_guardian_affinity.go`：Codex guardian/review 子请求优先调度到父线程账号，父账号不可用回落常规调度且不删父绑定；接线调度器、利润门与图片溢出绑定、HTTP/WS 入口。`gemini_reasoning_effort.go` 与 L `gemini_compat_thinking.go:206-229` 逐字一致，仅补测试 | 偏差：`selectBySessionHash` 仅在 guardian 父哈希命中或父账号查找时保留失效绑定（W 按 `PreserveStickyBinding` 统一保留），L 故障转移与图片溢出的删除行为不变 |
| R4 | `0727604c9` | `78b2ecd67`、`c0b807685`、`395a47c95` | 渠道 Ultra Fast 倍率（迁移 296）：渠道定价 `ultrafast_multiplier` 覆盖模型默认值，legacy 与统一计费路径一致，管理端 OpenAI 渠道编辑项；管理员登记线下提现（迁移 293）：`Idempotency-Key` 必填、`operation_id` 部分唯一索引、按额度条件原子扣减、重放返回首次结果；`gateway_web_search.go` 对应 L `openai_x_search.go`，补 `action.sources` 非数组守卫 | 偏差：L 保留模型默认 `UltrafastCostMultiplier`，新增渠道覆盖字段 `UltrafastMultiplierOverride`；新列追加在 L 列常量末尾 |
| R3 | `8c8d757b1` | `7bb4b9c2b`、`8004ff72e` | `gateway_profit_control.go` 对应 L `profit_control.go`，补 W `:17-19` 同分组门复用并移植 v2 测试；分组用量日汇总借用 W 251 的 `expired_before`（迁移 295）：保留期清理先推进过期下界再删除，不再把 `closed_before` 拉回导致全量重算，保留期内修改仍失效 | 有意不移植 W 251 的三段式重建、`building_until`/`build_dirty_from` 与触发器行锁：L 223 当天写入只取共享 advisory 锁、不读写状态行。偏差：清理 cutoff 归一到配置时区自然日零点；分区删除按分区内未过期最早记录失效；边界分区内早于 cutoff 的记录不删 |

**验证**：`876d73465` 上容器内 `go build ./...`、`go vet -tags unit ./...` 通过；`go test -tags unit -count=1 -p 1 ./...` 78 包 ok，唯一失败为 `ent/schema` `TestAuthIdentityFoundationSchemas`（只读挂载 `mkdir .entc: read-only file system`，P6 未改 `backend/ent`）。

**附录 D 文件落位**：按 `verdicts.csv` 将 W 路径映射到 L 目录后核对，P6 合入前不存在、合入后出现同名文件的有 22 个。同名文件出现不等于与 W 逐行一致：

- REAL_GAP 13 个：`account_test_service_cn_adaptive.go`、`group_codex_models_manifest.go`、`ollama_cloud_usage_reset.go`、`openai_codex_model_metadata.go`、`openai_codex_models_pinned.go`、`openai_codex_tool_names.go`、`openai_lite_mapped_gpt55.go`、`openai_ws_execution_scope.go`、`ratelimit_service_ollama_429.go`、`setting_openai_apikey_health.go`、repository `account_repo_opencode_go_usage.go`、handler/admin `account_opencode_go_usage.go`、`claude_reset_handler.go`
- PARTIAL 9 个：`model_protocol_catalog.go`、`openai_apikey_health_breaker.go`、`openai_codex_account_identity.go`、`openai_compact_fallback.go`、`openai_encrypted_content_lineage.go`、`openai_gateway_buffered_hosted_items.go`、`openai_ws_search_activation.go`、`upstream_protocol_routing.go`、handler `openai_models_handler.go`

按同一映射仍无同名文件的 REAL_GAP/PARTIAL 有 12 个：`content_moderation_typesafe.go`、`backup_restore_state.go`、handler `openai_cyber_allowlist.go`、repository `account_repo_grok_models.go`（REAL_GAP）；`gemini_reasoning_effort.go`、`gateway_profit_control.go`、handler `openai_page_context.go`、repository `custom_group_usage_rollup_repo.go`、`usage_billing_batch_repo.go`、handler `gateway_web_search.go`、`grok_observed_models.go`、handler `seedance.go`（PARTIAL）。其中 `usage_billing_batch_repo.go` 已以本地等价实现关闭，`openai_page_context.go` 的 untrusted context 已移入 `shared/apicompat/codex_page_context.go`。

R1–R4 合入后这 12 个的处置：
- 新增同名文件：`backup_restore_state.go`。
- 以 L 等价实现关闭：`usage_billing_batch_repo.go`、`openai_page_context.go`、`gemini_reasoning_effort.go`（L `gemini_compat_thinking.go`）、`gateway_profit_control.go`（L `profit_control.go`，已补缺口）、handler `gateway_web_search.go`（L `openai_x_search.go`，已补缺口）、`custom_group_usage_rollup_repo.go`（L `group_usage_rollup_repo.go` + 迁移 295）、`grok_observed_models.go` 与 repository `account_repo_grok_models.go`（L `modules/modelcatalog` 的 `upstream_model_metadata` 快照，由 `OAuthModelSyncService` 定时与手动拉取刷新，诊断 `modelcatalog.EvaluateGrok`；与 W 差异：诊断不记录失败尝试，刷新不挂在 Grok 配额查询之后）。
- 后期整功能移植：`content_moderation_typesafe.go`、handler `openai_cyber_allowlist.go`、handler `seedance.go`（见下方「后期移植」）。

**验证（R1–R4 合入后）**：
- `8c8d757b1` 上容器内 `go build ./...`、`go vet -tags unit ./...`、`go vet -tags integration ./...` 通过；`go test -tags unit -count=1 -p 1 ./...` 仅 `ent/schema` 只读挂载失败，在 `git archive` 可写副本上 `ok`。
- 一次性 PostgreSQL 18 + Redis 8 容器上 `go test -tags integration -count=1 -p 1 ./internal/infrastructure/repository/` 失败 3 个：`TestGroupRepoSuite`、`TestProxyAutoAssignmentRebalancesParentsAndKeepsShadowsTogether`、`TestProxyHealthThresholdDeactivatesAndMigrates`（读到同库其他用例建的分组/代理）。`fc0fc101e` 上同命令同样失败这 3 个；`8c8d757b1` 上单独运行这 3 个 `ok`。属既有测试隔离问题。其余集成测试（含迁移运行器、线下提现、分组汇总过期下界、渠道定价）通过。容器用后删除。
- 前端在 `0727604c9`（R3 未改前端）上 `typecheck`、`lint:check` 通过，vitest 455 文件 / 2850 例全部通过。

**验证（G7/G8/G9 合入后）**：`cd12ec07b` 上容器内 `go build ./...`、`go vet -tags unit ./...`、`go vet -tags integration ./...` 通过；`go test -tags unit -count=1 -p 1 ./...` 78 包 ok，`ent/schema` 只读挂载失败，在 `git archive` 可写副本上 `ok`。前端 `typecheck`、`lint:check` 通过，vitest 453 文件 / 2839 例全部通过。

**迁移编号**：已合入 281、282、283、284、285（G2 manifest）、286、287、288、290、291、293、294、295、296。本轮按 W 移植（`git log` 见「feat(migrations): 移植 W 迁移 220/225/226/236/238」）：

| L 编号 | W 来源 | 内容 | 验证 |
| --- | --- | --- | --- |
| 284 | 220 | 清空非 Grok 分组视频价，先写备份表 `groups_video_price_backup_220`。偏差：额外保留 L 独有 `multimodal` 平台 | 一次性 PG18 上 openai 被清空并入备份，grok/composite/multimodal 保留 |
| 286 | 225 | 回填 Codex 指纹种子（G2 账号身份隔离依赖） | 缺失/非法种子补 UUID，合法种子不变，未开指纹模式与 API Key 账号不动；重跑 0 行 |
| 287 | 226 | usage_logs 按实际请求/上游模型的并发索引；运行器按 W 重跑前删除无效索引 | 两个索引 `indisvalid=t` |
| 290 | 236 | 模型白名单列修复，可重放 | 空库迁移通过 |
| 291 | 238 | 删除三档限额全空的配额行（无记录即不限额） | 全空行删除，配了日限额的行保留 |

`7d21f11e1` 上容器内 build、`vet -tags unit`、`vet -tags integration` 通过，unit 全量 78 包 ok（`ent/schema` 仅只读挂载失败，本轮未改 `backend/ent`）。一次性 PostgreSQL 18 + Redis 8 容器上 `go test -tags integration -run TestMigrationsRunner ./internal/infrastructure/repository/` 通过（空库全量迁移 + 幂等），容器用后删除；未连接任何共享数据库。

**不移植**：W 221 `group_model_pricing`——L 206 已等价建列，W 221 只会把显式 FALSE 改回 TRUE。**随功能移植（R1–R4 已合入）**：293 ← W 240（线下提现 `operation_id`）、295 ← W 251 的 `expired_before` 子集（L 有意不采用其余部分）、296 ← W 252（渠道 ultrafast 倍率）。292 ← W 238b（内容审核 engine_meta）随 TypeSafe 后期移植。289 永久空位，292 预留。

**未合入**：无。阶段 8 的逐页核对与 F2 冻结分别在第 1 节登记。

**后期移植（整功能，待排期）**：

| 功能 | W 来源提交 | 附录 D 文件 | 范围 | 迁移 |
| --- | --- | --- | --- | --- |


### P7 — 按任务顺序集成记录（Task 1，2026-12-01）

**任务 1/8：F1 计费主链接入与 F10 范围外缺口（已完成并集成）**。Task branch `p7/f1` 的提交按 `git merge --no-ff` 合入 `p7/int`，集成点 `45e0c8a31`；目标分支已从 `p7/int` 于 `38076121b` 按 `--ff-only` 快进；未 push。

| 类别 | 调用点 / 处置 | W/L 旧行为与新行为 / 金额例 | 提交 |
| --- | --- | --- | --- |
| 统一 token 计价 | Gateway `calculateRecordUsageCostWithPricing`、OpenAI `calculateOpenAIRecordUsageTokenCost`、上下文阶梯探针 | Gateway 在正常 resolver+group 路径下的旧 bespoke calculator 已用统一 `CalculateCostUnified` 探测目录阶梯；W helper 接入后保持该行为（此调用点示例金额差 `$0`）。OpenAI 的 resolver 分支保持图像倍率、长上下文开关和响应模型定价上下文。无 resolver 或附加 service-tier/effort 的明确金额变化见上方“无 resolver 路径的倍率”。 | `9b11cffcc` |
| Gemini 长上下文 | Gateway `calculateRecordUsageCost`（`gemini-3.1-pro`） | 旧路径取请求级 200,000 token 阈值及 2 倍长上下文倍率，新路径由目录决定是否加价。输入 210,000、输出 100、分组倍率 1.5 时，`TotalCost` 均为 `$0.4212`，`ActualCost` 从 `$0.6618` 变为 `$0.6318`，减少 `$0.0300`。 | `fb751277d` |
| 缓存写入只有分项 | Gateway 扣款及账号成本的上下文档位 | W `gateway_usage_billing.go:1271–1286` 用 5m 与 1h 的非负分项合计补缺失总数，显式正总数优先。普通输入 500、缓存写 300+400、分档边界 1,000、普通输入单价每百万 $1/$3 时，普通输入费用由 `$0.0005` 增至 `$0.0015`。定向测试 `TestGatewayCacheWriteSplitChoosesTokenPricingInterval` 三个用例通过，`ok .../service 0.049s`。 | `4fc4d5888` |
| OpenAI 入口的缓存写入分项 | Messages、Chat、Responses 的原生 Anthropic 转发及 OpenAI JSON/SSE 结算 | 普通输入 10、缓存读 7、5m 写 20、1h 写 30、输出 2，测试单价依次为 $0.001、$0.0001、$0.002、$0.004、$0.002，分组倍率 0.5。原先所有写入按 5m 单价计算，总价 $0.11470、实扣 $0.05735。按 W 分项后，总价 $0.17470、实扣 $0.08735，实扣增加 $0.03000。 | `a49b616d6` |
| 无 resolver 策略 | `CalculateTokenCostForRequest` 无 resolver fallback | 旧 fallback 不应用 reasoning effort；新按目录规则应用。例：GPT-6 Astra 输入 1,000，基价 `$2e-6/token`，high effort 2x，rate multiplier 0.5：Total `$0.002→$0.004`，Actual `$0.001→$0.002`，差 `$+0.002` / `$+0.001`。时点价卡亦按 W `PricingAt` 解析。 | `89b9b6c2f` |
| 搜索附加费 | Gateway/OpenAI usage 结算 | 旧 SearchCount 不计费；新按每千次搜索价叠加。例：每千次 `$4`、3 次、Gateway multiplier 1.5：Total 增 `$0.012`、Actual 增 `$0.018`；OpenAI 搜索倍率 2.5 时 Actual 增 `$0.030`。token 模型无价仍返回原 pricing error，search-only 可单独结算。 | `38fdd2a17` |
| Anthropic/none/模型范围策略 | 管理端分组验证、OpenAI/Anthropic 请求策略、Messages 与 Composite target | 旧 Anthropic policy 被过滤；旧 mapping 不识别 none 且所有来源全局作用。新支持 Anthropic 平台值、none 来源、exact/prefix/suffix，并保持无范围 mapping 的全局兼容；超限 deny/downgrade 行为沿用 W。无费用算法变化，属于请求转发/准入行为变化。 | `d59402e6f`、`b367b8a2c`、`e681cfe40`、`e5ca03944`、`477cf5249` |
| 账号统计分时价校验 | `validateAccountStatsPricingRules` | P7 前已由 G6 `763ccda1e` 按 W 拒绝配置含 periods 的 time pricing；P7 复核其调用链与测试，无重复生产代码变更。 | `763ccda1e` |
| 成功缺 usage 告警 | Responses/Chat/Messages/透传成功终态 | W/L 计费金额相同；新增加成功 HTTP 2xx / WebSocket 101 终态无 token usage 的限频告警，失败和非成功终态不采样。 | `42c143f5d` |

**计价调用点复核（W `328db26f4`）**

| 入口 | W 到 L 的路径和计价输入 |
| --- | --- |
| Anthropic、Bedrock、Antigravity Messages | W `handler/gateway_handler.go` 在转发后提交 `ForwardResult`。L `gateway_handler_messages.go` 同样将 Bedrock 和 Antigravity 的结果传给 `GatewayService.RecordUsage`。共用 `calculateTokenCostWithPricing`，保留缓存读写、模型来源、价格时点、分组倍率、service tier 和 reasoning effort。 |
| Gemini v1beta、Gemini 显式缓存 | W `gemini_v1beta_handler.go` 和 `gemini_cached_contents_handler.go` 都提交给 Gateway。前者按模型目录的长上下文档位，后者另有缓存存储费。Gemini 旧请求级阈值的金额示例见上表。 |
| OpenAI Responses、Chat、WebSocket | W 的 `calculateOpenAIRecordUsageTokenCost` 直接建立 `CostInput`，L 经 `TokenCostRequest` 进入同一类统一计算。L 继续传实际响应模型、独立图片倍率和长上下文开关。W 普通 token 的 `ActualCost` 为总费用乘倍率，L 在图片有独立倍率时拆算图片与非图片，普通 token 计算相同。结算前均无分项取整。 |
| 模型广场 | W/L `ResolveContextPricingSchedule` 都先解析同一价卡，再以各区间的 token 数调用 `CalculateTokenCostForRequest`。这里仅探查价格，无余额结算。 |

`127cdc9c5` 的转发结算及兼容性定向测试共 7 项，输出 `ok .../internal/application/service 0.071s`。`a49b616d6` 的原生 Anthropic、OpenAI 分项回填、30m/12h 及 RecordUsage 回归输出 `ok .../internal/application/service 0.286s`。`74207985a` 可写归档的 `go test -count=1 ./ent/schema/` 输出 `ok .../ent/schema 4.476s`。

本轮复验后，目标分支由 `0a88345a0` 快进至 `3a94178c2`。以下记录对应此次计费修复。

| 验收点 | 命令与实测结果 |
| --- | --- |
| 任务分支 `797e836ba` | `go test -tags unit -count=1 -p 1 ./internal/application/service/... ./internal/transport/http/...` 通过，service `296.656s`，handler `79.018s`。 |
| 集成点 `74207985a` | `go build ./...`、`go vet -tags unit ./...`、`go vet -tags integration ./...` 均通过。`go test -tags unit -count=1 -p 1 ./...` 退出 1，79 个包通过（service `286.018s`，handler `72.053s`，routes `7.833s`），只读 Ent 例外的可写复验见上段。 |
| 前端树 `ad6e73f33` | `corepack pnpm@11.17.0` 下依次运行 `install --frozen-lockfile`、`run typecheck`、`run lint:check`，均退出 0。`exec vitest run --pool=forks --maxWorkers=1` 通过 472 个文件、2924 个测试。 |
| 文档 | `sh ./tools/check-docs.sh` → `Documentation checks passed.` |

**F1/P7 提交**：`9b11cffcc`、`89b9b6c2f`、`d59402e6f`、`b367b8a2c`、`e681cfe40`、`38fdd2a17`、`42c143f5d`、`e5ca03944`、`477cf5249`；集成点 `45e0c8a31`。

**Task branch 验证**：

| 命令 | 实际结果 |
| --- | --- |
| `docker run --rm -v "F:/p7wt/f1/backend:/src:ro" -v f10-gomod:/go/pkg/mod -v f10-gocache:/root/.cache/go-build -w /src -e GOFLAGS=-mod=readonly -e GOTOOLCHAIN=auto golang:1.26.10 sh -c "go test -tags unit -count=1 -p 1 ./internal/application/service/... ./internal/transport/http/..."` | PASS：service `291.284s`，ws_v2 `3.029s`；handler `73.118s`、admin `0.618s`、dto `0.049s`、quotaview `0.044s`、supportchatasset `0.019s`、managementmcp `0.297s`、server `1.840s`、middleware `0.148s`、routes `8.652s`。 |
| `corepack pnpm@11.17.0 install --frozen-lockfile` (`frontend/`) | PASS：lockfile up to date，435 packages installed from cache。 |
| `corepack pnpm@11.17.0 run typecheck` (`frontend/`) | PASS：`vue-tsc --noEmit` exit 0。 |
| `corepack pnpm@11.17.0 run lint:check` (`frontend/`) | PASS：`eslint .` exit 0。 |
| `corepack pnpm@11.17.0 exec vitest run` (`frontend/`) | PASS：455 files / 2853 tests。首次运行 454/455, 2852/2853 因 dynamic locale key gate 失败；静态化 key 后同命令重跑全 PASS。 |
| `corepack pnpm@11.17.0 exec vitest run src/__tests__/dynamicLocaleMapping.spec.ts src/features/admin-groups/__tests__/groupsReasoningEffort.spec.ts` (`frontend/`) | PASS：2 files / 12 tests。 |

**集成分支全量验证（`p7/int` 集成点 `45e0c8a31`，Docker `golang:1.26.10`，只读挂载）**：`go build ./...`、`go vet -tags unit ./...`、`go vet -tags integration ./...` 均通过；`go test -tags unit -count=1 -p 1 ./...` 各测试包通过，唯一 README 已知只读例外 `ent/schema/TestAuthIdentityFoundationSchemas` 报 `mkdir .entc: read-only file system`；按 README 从 `git archive HEAD backend` 解到可写副本后 `go test -tags unit -count=1 ./ent/schema/` 输出 `ok .../ent/schema 4.430s`。除此之外未出现其它失败。

### P7 Task 2 — F9 其余单点（2026-12-01）

**任务分支** `p7/f9` 已以 `git merge --no-ff` 合入 `p7/int`，集成提交 `4d0afe2d8`。F9 共 22 个计划文件/工作单元均在上方 F9 表逐项判定：一致/已有族完成项复核、L 有意分叉、可独立移植缺口均给出证据；跨层功能按手册决策规则转至整功能任务或阶段 8，没有以同名文件冒充完成。主要提交：`11ff42062`、`04dff8a52`、`b26e63265`、`9eadaf25c`、`448297c40`、`bb957250b`、`66e1145aa`、`0dcfa965e`。

| 验收命令 | 实际结果 |
| --- | --- |
| `go test -tags unit ./internal/shared/apicompat ./internal/application/service -run 'Test(MayContainCodexCallOutputCandidateUnicodeEscapes|NormalizeCodexCallOutputBootstrapEscapedDiscriminators|NormalizeCodexPageContextEscapedDiscriminators|ResponsesInputHasFunctionCallOutputNamed|JSONMayEscapePlainASCII)$' -count=1` | `internal/shared/apicompat`、`internal/application/service` 均 PASS。 |
| `go test -tags unit ./internal/transport/http/handler/admin ./internal/transport/http/server/routes` | bulk-action handler 参数校验与 route registration PASS。 |
| `docker run --rm -v "F:/p7wt/int/backend:/src:ro" -v f10-gomod:/go/pkg/mod -v f10-gocache:/root/.cache/go-build -w /src -e GOFLAGS=-mod=readonly -e GOTOOLCHAIN=auto golang:1.26.10 sh -c 'go build ./... && go vet -tags unit ./... && go vet -tags integration ./... && go test -tags unit -count=1 -p 1 ./...'` | `go build`、两套 `go vet` 通过；全包 unit 通过，唯 README 已知只读挂载例外 `ent/schema/TestAuthIdentityFoundationSchemas`（`mkdir .entc: read-only file system`）。从同一集成 HEAD archive 到可写目录重跑 `go test -tags unit -count=1 ./ent/schema/`：`ok .../ent/schema 3.951s`。 |

订阅管理补验集成于 `04e20c7be`。`a3ea0afd7` 对齐 W 的返回类型和幂等请求头，`32708f5c6` 提供中英文文案，`e76d51b35` 接入批量分配、调整有效期、重置配额、撤销与恢复，`789f0675e` 覆盖分配与历史筛选对已删除用户的不同处理。`corepack pnpm@11.17.0 exec vitest run src/features/admin-subscriptions --pool=forks --maxWorkers=1` 输出 `Test Files 5 passed (5)`、`Tests 36 passed (36)`。

集成树在只读 `/src` 上运行 `go build ./... && go vet -tags unit ./... && go vet -tags integration ./... && go test -tags unit -count=1 -p 1 ./...`。构建和两组 vet 通过。全包 unit 退出 1，79 包通过，service `300.612s`、handler `81.482s`、routes `8.052s`。仅 `TestAuthIdentityFoundationSchemas` 遇到 `mkdir .entc: read-only file system`。验证起点 `cb77cd15c` 与 UI 集成点 `04e20c7be` 的后端 Git 树同为 `af17877f5`。从 `git archive 04e20c7be backend` 解出可写副本，`go test -count=1 ./ent/schema/` 输出 `ok .../ent/schema 5.695s`。

对照 W 订阅 handler 的断连场景，`448297c40` 设置的超时只在回调内生效。旧实现中，客户端在延期写入后断连，幂等结果保存返回 `503 IDEMPOTENCY_STORE_UNAVAILABLE`，日志记录 `cause=context canceled`。`bddf55543` 把两分钟 `ExecutionTimeout` 交给协调器，`bulk-assign` 同时限制 1–100 个正数用户 ID。`e11a73ed8` 集成点运行 `go test -tags unit -count=1 -p 1 -v -run ^TestSubscriptionBulk ./internal/transport/http/handler/admin`，5 组通过，`ok .../handler/admin 0.048s`。重放返回相同响应，延期只写一次。相同请求部分成功、幂等存储不可用、ID 非正和超出 100 人的回归均通过。

前端第一次全量执行有 475/476 个文件、2957/2958 个测试通过。唯一失败的 `dynamicLocaleMapping.spec.ts` 报 `expected { …(85) } to deeply equal { …(81) }`。已核对 en/zh 各 4 个操作、4 条提示和 3 个额度窗口键。`31533168b` 登记四处动态调用，集成点 `7640a8f17` 原用例重跑 `1 passed (1)`。

**任务 2 最终复验。** 订阅修复集成点 `e11a73ed8` 的后端树为 `7a78c61a8`，前端树为 `44a1b5d16`。最终验证结果如下。

| 命令 | 实际结果 |
| --- | --- |
| `go build ./...`、`go vet -tags unit ./...`、`go vet -tags integration ./...` | 三条均退出 0。 |
| `go test -tags unit -count=1 -p 1 ./...` | 退出 1，79 个包通过。service `288.584s`、handler `72.316s`、routes `7.740s`。唯一失败是只读 Ent 的 `TestAuthIdentityFoundationSchemas`。 |
| 可写归档 `git archive e11a73ed8 backend` 下 `go test -count=1 ./ent/schema/` | `ok .../ent/schema 5.880s`。 |
| `corepack pnpm@11.17.0 install --frozen-lockfile`、`run typecheck`、`run lint:check`、`exec vitest run --pool=forks --maxWorkers=1` | 四条均退出 0。Vitest 输出 `476 passed (476)`、`2958 passed (2958)`，用时 `753.50s`。 |
| `sh ./tools/check-docs.sh` | `Documentation checks passed.` |

任务 2 历史交接：F9 本次独立单点交付处置完毕；任务 5 已关闭 Cyber transcript store/query 与 WS session preemption；Backup monthly archive 仍待后续任务，Images URL→b64 account switch 的 account Extra/UI 与公网下载策略登记为阶段 8 交叉输入。 两项后续交付见任务 5。

### P7 Task 3 — F4/F6/F7/F8 功能族剩余项（2026-12-01）

**任务分支** `p7/fam` 的证据清单 `64e046987`、Grok 调度门控 `32179f55a`、最终验收证据 `75a481f0c` 已以 `git merge --no-ff` 合入 `p7/int`，最终集成提交 `a22a305be`。W/L 逐项结论：F4 非冻结媒体/额度/搜索/上游头部能力已在 L/P4；新增 team+model、account+model 门控并覆盖 legacy/advanced、sticky、槽位、ExcludedIDs 与 ReleaseFunc；W observed-model/CAS 文件以 L modelcatalog/OAuthModelSyncService 等价替代；F6/F7 后端残留已由 P0/P6 接线，前端留任务 6/阶段 8；F8 平台目录外阈值与协议模块已由既有 P6 能力覆盖；`platform_catalog`、`grok_model_catalog_store`、`grok_model_diagnostics` 继续冻结。

| 验收命令 | 实际结果 |
| --- | --- |
| `go test -tags=unit -count=1 -run "TestGrokTeamModelRateLimit_(AppliedToAdvancedSchedulerStickyAndSlots|AppliedToLegacySchedulerAndMappedModel)|TestGrokTeamModelRateLimit" ./internal/application/service/ -v` | PASS，包 `ok .../internal/application/service 0.508s`；覆盖 team 筛选、sticky 重绑、槽位 acquire/release、ExcludedIDs、public→upstream 映射。 |
| `go test -tags unit -count=1 -p 1 ./internal/application/service/...` | PASS：service `297.229s`，ws_v2 `3.022s`。 |
| `go test -tags unit -count=1 -p 1 ./internal/transport/http/...` | PASS：handler `73.655s`、admin `0.666s`、dto `0.038s`、quotaview `0.036s`、supportchatasset `0.016s`、managementmcp `0.311s`、server `1.808s`、middleware `0.153s`、routes `7.830s`。 |
| `go test ...` F6/F7 repository定向（一次性 PostgreSQL/Redis） | PASS：repository `4.991s`、再次隔离运行 `0.315s`；本任务未修改 repository，既有 P0 接线保持通过。 |

本轮在目标 `740ecd934` 重新比对 F6 后端。`custom_admin_key_codex_import.go`、`custom_admin_key_proxies.go` 和 service 的 `custom_admin_key_group_models.go` 在路径、注释归一化后与 W 行为一致。L 的 group handler 加了一层候选列表方法转发，users handler 调整了同一响应字段的赋值顺序。代理仓储的 SQL 和 W 一致，仅 Ent 导入路径不同。正常入口包括 Codex 导入分派、代理三种读取、用户列表和详情，以及分组模型读取和更新。

| 本轮验证 | 实测结果 |
| --- | --- |
| `517760bbe` 上 `go test -tags unit -count=1 -p 1 -v -run ^TestScopedAdminUserResponsePreservesFullAdminResponses$ ./internal/transport/http/handler/admin` | 用户列表、详情、订阅加载选项通过，`ok .../admin 0.032s`。 |
| `641643e61` 上 `go test -tags unit -count=1 -p 1 -v -run ^TestScopedAdminGroupModelsNormalizeAndInvalidateOnlyOnSuccess$ ./internal/application/service` | 白名单去重、失败回滚与缓存失效时机通过，`ok .../service 0.077s`。 |
| `1817ea162` 上 `go test -p 4 -tags integration -count=1 -v -run '^Test(ProxyOptions\|SelectAccountProxy_\|ScopedAdmin(Update\|List)GroupModels)' ./internal/infrastructure/repository` | 16 个测试在一次性 PostgreSQL/Redis 中通过，`ok .../repository 1.500s`。 |
| `go test -p 4 -tags integration -count=5 -run '^Test(SelectAccountProxy_ConcurrentLeastUsedObservesCommittedBinding\|ScopedAdminUpdateGroupModelsRollsBackOnOutboxFailure)$' ./internal/infrastructure/repository` | 并发绑定与事务回滚分别复跑五次，`ok .../repository 0.531s`。 |

**F4/F8 补验。** `06ca4eb9c` 将 Grok 免费账号滚动额度接入普通网关、OpenAI 高级及旧版调度。普通网关的定向测试验证候选列表和按 ID 复查。OpenAI 高级与旧版调度的公开入口另有获取、释放和排除断言。在这两个调度子测试中，已达阈值的 `889300` 被跳过，`889301` 取得并释放槽位；再排除 `889301` 时返回 `ErrNoAvailableAccounts`。上游模型额度耗尽仅冷却该账号的该模型，其他模型与同团队其他账号仍可选。Chat、Responses 和媒体转发传递有界重试元数据。上游报告 100 次请求剩余 5 次时，90% 阈值触发停调至上游重置时间；只有计费快照的账号继续使用原数据源。

- `go test -tags unit -count=1 -p 1 -run 'Grok|SchedulingThreshold|F8' ./internal/application/service` → `ok .../service 1.371s`。
- `go test -tags unit -count=1 -p 2 ./internal/application/service/... ./internal/transport/http/... ./internal/modules/cline ./internal/modules/commandcode` → 退出 0，service `297.687s`、handler `77.903s`、routes `7.998s`、cline `0.006s`、commandcode `0.008s`。

**F7 补验。** `b82c419ae` 接通管理端额度查询、成功请求和 429 后的自动重置通知，使影子账号的额度观测能唤醒母账号。调度缓存补齐 5h/7d 阈值，以及账号编辑时应当保留的运行状态。定向消费所需的候选卡 ID 仅在后端使用。账号额度卡使用 `codex_credits_snapshot` 和 `credits_cache_persisted` 表示缓存状态。推荐邀请的刷新和发送入口已核对，管理页经 datasource 调用两个路由，服务在发送前检查资格与剩余容量。阈值编辑及自动重置运行状态的前端展示归阶段 8。

- `go test -tags unit -count=1 -p 2 ./internal/application/service/... ./internal/transport/http/...` 通过 11 个包，其中 service `350.173s`、handler `108.829s`、routes `8.409s`。
- `go test -tags integration -count=1 -v -run 'TestSchedulerCacheOpenAIAutoResetProjection|TestResetQuotaUsed' ./internal/infrastructure/repository` 在一次性 PostgreSQL/Redis 上通过 3 项，repository `26.315s`。
- `corepack pnpm@11.17.0 exec vitest run OpenAIReferralCell OpenAIQuotaResetCell` 通过 3 个文件、35 个测试。

**F6 事务复查。** `a0d7d2be7` 将受限 Codex 导入的令牌缓存清理推迟到外层事务提交成功后。先在同一组测试观察到 `Should be empty, but was [7]`，再运行 `go test -mod=readonly -tags unit -count=1 -run '^(TestScopedAdminCodexUpdatesInvalidateOnlyAfterCommit|TestScopedCodexImport.*)$' -v ./internal/transport/http/handler/admin`，七个用例通过，`ok .../admin 0.078s`。F7 的受限推荐接口与 W 一致，502 使用固定消息，受限调用的 429 以 503 脱敏响应。普通管理员仍可获得详细的推荐错误原因。

**集成回归（`d96599de4`）。** `go build ./... && go vet -tags unit ./... && go vet -tags integration ./...` 均退出 0。`go test -tags unit -count=1 -p 1 ./...` 有 79 个包通过，包括 service `291.456s`、handler `83.624s`、routes `8.728s`。只读挂载的 `TestAuthIdentityFoundationSchemas` 输出 `mkdir .entc: read-only file system`，整条命令退出 1。同一提交归档到可写目录后 `go test -count=1 ./ent/schema/` 输出 `ok .../ent/schema 5.138s`。前端 `corepack pnpm@11.17.0` 的安装、typecheck、lint 全部通过，`exec vitest run` 输出 `476 passed (476)`、`2958 passed (2958)`，耗时 `820.97s`。后续入口回归复现了 Grok 同账号重试预算超限，修复后重新全验再快进。

**入口复核与修复。** `ab02a3251` 将同账号重试次数和首个截止时间应用到媒体、Chat、Responses。`750873b4a` 在账号等待槽位后重查免费额度。`aa5ac8b1d` 在 V2 候选分页满额前剔除受限账号。`d65b9b065` 修复粘性复查返回空账号时的回退。`233b68d65` 在整数域计算已用量，避免配置为 20% 时把 100 次剩 80 次舍入成低于阈值，定向 `go test -tags unit -count=1 -run 'TestGrokRolling|TestEvaluateAccountSchedulingThreshold' ./internal/application/service` 通过，`service 6.799s`。多窗口的择取规则依 W `openai_gateway_grok.go:1930–1966`，采用使用率最高窗口的重置时间。

`2ee521d32` 对受限余额更新及幂等重放均按当前权限返回目标 ID，`go test -p 4 -count=1 -v -run '^TestUpdateBalanceResponseProjection$' ./internal/transport/http/handler/admin` 的四个子用例通过，`admin 8.966s`。每项断言首次请求和重放合计仅落账一次。`c4c2adedf` 同步了独立图片调度测试使用的等待接口签名。该提交的可写归档运行 `go test -mod=readonly -count=1 ./ent/schema/`，本机 Go 1.26.11 输出 `ok .../ent/schema 28.161s`。

**任务 3 最终验收**。在 Linux 只读集成树运行 `go build ./... && go vet -tags unit ./... && go vet -tags integration ./... && go test -tags unit -count=1 -p 1 ./...`。前三步通过，单测 79 包通过，service `295.856s`、repository `16.768s`、handler `76.709s`、routes `7.711s`。只读 Ent 用例报 `mkdir .entc: read-only file system`，`c4c2adedf` 的可写归档在 Linux 重跑 `go test -count=1 ./ent/schema/` 通过，`4.244s`。隔离数据库执行 `go test -tags integration -count=1 -p 1 -run 'TestSchedulerCacheSnapshotUsesSlimMetadataButKeepsFullAccount|TestSchedulerCacheOpenAIAutoResetProjection|TestSelectAccountProxy_ConcurrentLeastUsedObservesCommittedBinding|TestScopedAdminUpdateGroupModelsRollsBackOnOutboxFailure' ./internal/infrastructure/repository`，输出 `ok .../repository 1.099s`。前端代码和工具配置与 476 文件、2958 项全绿的版本一致，唯一新增差异是 `PORT_MAP_G8.md`。附加的 Windows 原生全量试跑在 service、repository 和 basispoints 的若干环境敏感用例失败，规定的 Linux 全量覆盖这些包并全部通过。

### P7 Task 4 — 阶段 6 迁移处置与阶段 7 Ent 读写链路（2026-12-01）

**任务分支** `p7/mig`，基线 `948eb88d8`，后端/前端实现及逐项处置已完成；其提交通过 `git merge --no-ff p7/mig` 合入 `p7/int`，集成点 **`b0ca8a605`**。目标分支快进待本次全部验证与进度审计后执行。按 W `328db26f4` 与当前 L Git 树逐文件重算：W 有 305 个 SQL；65 个 W 文件在 L 无同名项，其中 **24 个异名同 blob、14 个具名 F2 冻结、27 个语义映射**。W238b 和 L292 指向同一个 Git blob `c01487944165`。这不是“51 个新迁移”：本任务没有新增 SQL；其余文件映射到已存在的 L 迁移或已交付功能，有意分叉保留原实现。审计范围文档 §5.1 中的 13/14/38 是旧固定 L 基线快照，不是本次当前集成树的分布。

**当前迁移验证（`b0d39e2f0`）。** 对照 W `328db26f4` 与目标 `a3d9df6a3` 的 Git 树，W 有 305 个 SQL，L 有 353 个，236 个同名同内容，4 个同名但内容不同。一次性 PG18/Redis 的 `go test -tags integration -count=1 -p 1 -v -run TestMigrationsRunner ./internal/infrastructure/repository/` 通过并发上锁、幂等重跑、认证与支付 schema 三个测试，`repository 6.418s`。`go test -tags integration -count=1 -p 1 ./internal/infrastructure/repository/` 在 `64.087s` 后列出三个既有的共享测试数据冲突。按原测试名用 `-run` 在三个独立新库复跑，`TestGroupRepoSuite` 通过 `9.993s`，`TestProxyAutoAssignmentRebalancesParentsAndKeepsShadowsTogether` 通过 `30.900s`，`TestProxyHealthThresholdDeactivatesAndMigrates` 通过 `6.592s`。

**65 项迁移逐项处置**（W 文件、判定、L 对应文件及说明）：

| W 文件 | 判定 | L 文件/新编号 | 说明 |
| --- | --- | --- | --- |
| `192_group_profit_control.sql` | 等价语义 | `198_group_profit_control.sql` | 分组利润字段已由 L198 落地；只需确认 SQL 语句效果。 |
| `193_group_profit_control_auth_cache_invalidation.sql` | 等价语义 | `199_group_profit_control_auth_cache_invalidation.sql` | 权限缓存失效已由 L199 落地。 |
| `194_add_usage_log_upstream_response_model.sql` | L 等价实现（异名同 blob） | `202_add_usage_log_upstream_response_model.sql` | SHA-256 blob 相同，编号/名称已在 L 重新排定。 |
| `194_channel_monitor_v2.sql` | 冻结（F2） | `—` | 用户冻结决定，保持不移植。 |
| `195_add_usage_log_upstream_model_mismatch_index_notx.sql` | L 等价实现（异名同 blob） | `203_add_usage_log_upstream_model_mismatch_index_notx.sql` | SHA-256 blob 相同，编号/名称已在 L 重新排定。 |
| `195_channel_monitor_mode.sql` | 冻结（F2） | `—` | 用户冻结决定，保持不移植。 |
| `196_channel_monitor_v2_ignored_error_categories.sql` | 冻结（F2） | `—` | 用户冻结决定，保持不移植。 |
| `197_channel_monitor_v2_seed_popular_models.sql` | 冻结（F2） | `—` | 用户冻结决定，保持不移植。 |
| `198_channel_monitor_v2_health_thresholds.sql` | 冻结（F2） | `—` | 用户冻结决定，保持不移植。 |
| `199_channel_monitor_v2_fixed_rollups.sql` | 冻结（F2） | `—` | 用户冻结决定，保持不移植。 |
| `200_channel_monitor_v2_rollup_permissions.sql` | 冻结（F2） | `—` | 用户冻结决定，保持不移植。 |
| `201_channel_monitor_v2_refresh_5m.sql` | 冻结（F2） | `—` | 用户冻结决定，保持不移植。 |
| `202_channel_monitor_v2_full_table_permissions.sql` | 冻结（F2） | `—` | 用户冻结决定，保持不移植。 |
| `203_channel_monitor_v2_default_ignore_and_cache.sql` | 冻结（F2） | `—` | 用户冻结决定，保持不移植。 |
| `204_channel_monitor_hide_throughput.sql` | 冻结（F2） | `—` | 用户冻结决定，保持不移植。 |
| `205_channel_monitor_v2_reset_factory_cache_thresholds.sql` | 冻结（F2） | `—` | 用户冻结决定，保持不移植。 |
| `206_channel_monitor_v2_privacy_defaults.sql` | 冻结（F2） | `—` | 用户冻结决定，保持不移植。 |
| `217_group_video_model_prices.sql` | 字节一致异名 | `281_group_video_model_prices.sql` | W/L SHA-256 blob 相同；分组模型/分辨率视频价由 L281 直接提供。 |
| `218_group_audio_voice_pricing.sql` | 字节一致异名 | `282_group_audio_voice_pricing.sql` | W/L SHA-256 blob 相同；三种音频分组价由 L282 直接提供。 |
| `219_group_search_price_per_1k.sql` | 字节一致异名 | `283_group_search_price_per_1k.sql` | W/L SHA-256 blob 相同；每千次搜索价由 L283 直接提供。runtime 默认均为 $5/1k，SQL 注释中 $10 为过期说明。 |
| `220_clear_non_grok_video_generation_config.sql` | L 有意分叉 | `284_clear_non_grok_video_generation_config.sql` | L 保留 multimodal 的视频价格，迁移额外排除该平台；同一备份/清空流程保留。 |
| `221_group_model_pricing.sql` | L 有意分叉 | `206_group_model_pricing.sql` | W IS DISTINCT FROM TRUE 会重置显式 false；L 仅修 NULL，保留管理员显式关闭。 |
| `224_user_platform_quotas_add_cn_providers.sql` | 等价扩展 | `243_add_cn_provider_platforms.sql` | L243 包含 Kimi/Zhipu/DeepSeek/MiniMax 的 quota 与 route 值域。 |
| `225_backfill_codex_fingerprint_seed.sql` | 等价语义 | `286_backfill_codex_fingerprint_seed.sql` | 仅 OpenAI OAuth、enabled fingerprint modes、缺失/非法 seed 回填并幂等保留合法 UUID。 |
| `225_channel_model_time_pricing.sql` | 等价语义 | `233_channel_model_time_pricing.sql` | 同一 nullable JSONB time_pricing 列及注释。 |
| `226_add_usage_log_effective_model_indexes_notx.sql` | 字节一致异名 | `287_add_usage_log_effective_model_indexes_notx.sql` | 两条 requested/upstream effective model 并发索引 SQL 一致。 |
| `226_channel_monitor_quota_mode.sql` | 冻结（F2） | `—` | 用户冻结决定，保持不移植。 |
| `227_composite_routes_add_cn_providers.sql` | 等价扩展 | `243_add_cn_provider_platforms.sql` | L243 扩大 composite route platform CHECK，包含 W CN providers 并保留 L 扩展。 |
| `228_channel_pricing_multipliers.sql` | L 等价实现（异名同 blob） | `266_channel_pricing_tier_multipliers.sql` | SHA-256 blob 相同，编号/名称已在 L 重新排定。 |
| `229_plugins.sql` | L 等价实现（异名同 blob） | `274_plugins.sql` | SHA-256 blob 相同，编号/名称已在 L 重新排定。 |
| `230_plugin_artifacts.sql` | L 等价实现（异名同 blob） | `275_plugin_artifacts.sql` | SHA-256 blob 相同，编号/名称已在 L 重新排定。 |
| `231_add_usage_log_native_compaction_v2.sql` | 等价合并迁移 | `276_add_usage_log_persistent_fields.sql` | L276 合并增加 native_compaction_v2。 |
| `231_add_usage_log_requested_reasoning_effort.sql` | 等价合并迁移 | `276_add_usage_log_persistent_fields.sql` | L276 合并增加 requested_reasoning_effort。 |
| `231_user_restrict_public_groups.sql` | 字节一致异名 | `288_user_restrict_public_groups.sql` | restrict_public_groups 已落地。 |
| `232_add_usage_log_upstream_request_id.sql` | 等价合并迁移 | `276_add_usage_log_persistent_fields.sql` | L276 增加 upstream_request_id。 |
| `232_channel_cache_write_1h_pricing.sql` | 等价语义 | `264_cache_write_1h_pricing.sql` | 渠道 cache-write 1h 列已由 L264。 |
| `232_group_force_openai_fast.sql` | 等价语义 | `267_group_force_openai_fast.sql` | 分组 force_openai_fast 列已落地。 |
| `232_group_reasoning_effort_over_limit.sql` | 字节一致异名 | `280_group_reasoning_effort_over_limit.sql` | W/L SHA-256 blob 相同；reasoning effort 超限策略由 L280 直接提供。 |
| `233_add_usage_log_upstream_request_id_index_notx.sql` | L 等价实现（异名同 blob） | `277_add_usage_log_upstream_request_id_index_notx.sql` | SHA-256 blob 相同，编号/名称已在 L 重新排定。 |
| `233_group_free_openai_fast.sql` | 等价语义 | `268_group_free_openai_fast.sql` | 免费 fast 分组配置已落地。 |
| `234_channel_max_reasoning_effort_multiplier.sql` | 字节一致异名 | `278_channel_max_reasoning_effort_multiplier.sql` | W/L SHA-256 blob 相同；渠道倍率由 L278 直接提供。 |
| `234_group_codex_models_manifest_config.sql` | 字节一致异名 | `285_group_codex_models_manifest_config.sql` | W/L SHA-256 blob 相同；manifest 分组设置由 L285 直接提供。 |
| `236_group_model_allowlist_repair.sql` | 等价修复迁移 | `290_group_model_allowlist_repair.sql` | 旧列/双列/缺列回填及 NOT NULL 默认约束修复已落地。 |
| `237_add_minimax_platform.sql` | 等价扩展 | `243_add_cn_provider_platforms.sql` | L243 扩大值域，含 W MiniMax，并加入 L CN provider。 |
| `238_opencode_go_platform.sql` | 等价扩展 | `244_add_opencode_go_platform.sql` | L244 扩大值域，含 OpenCode Go，并保留 L 平台。 |
| `238_purge_unlimited_user_platform_quotas.sql` | 等价 DML | `291_purge_unlimited_user_platform_quotas.sql` | 删除日/周/月限额均 NULL 的记录。 |
| `238b_content_moderation_engine_meta.sql` | L 等价实现（异名同 blob） | `292_content_moderation_engine_meta.sql` | TypeSafe 审核引擎的迁移已在目标分支。 |
| `239_channel_reasoning_effort_multipliers.sql` | 字节一致异名 | `279_channel_reasoning_effort_multipliers.sql` | W/L SHA-256 blob 相同；渠道/账号统计推理倍率由 L279 直接提供。 |
| `240_affiliate_ledger_operation_id.sql` | 等价语义 | `293_affiliate_ledger_operation_id.sql` | L293 的 DDL/DML 与 W 一致，仅增加来源注释。 |
| `241_add_payment_order_bonus_amount.sql` | L 等价实现（异名同 blob） | `247_add_payment_order_bonus_amount.sql` | SHA-256 blob 相同，编号/名称已在 L 重新排定。 |
| `241_add_typesafe_platform.sql` | 等价语义 | `246_add_typesafe_platform.sql` | TypeSafe provider platform 扩展已落地。 |
| `242_drop_platform_check_constraints.sql` | L 有意扩展 | `273_add_command_code_cline_platforms.sql` | L 保留并扩大平台 CHECK 值域至 TypeSafe/Multimodal/Command Code/Cline；W 的 drop-check 设计不适用。 |
| `242_group_i18n.sql` | L 等价实现（异名同 blob） | `248_group_i18n.sql` | SHA-256 blob 相同，编号/名称已在 L 重新排定。 |
| `243_gemini_cached_contents.sql` | L 等价实现（异名同 blob） | `269_gemini_cached_contents.sql` | SHA-256 blob 相同，编号/名称已在 L 重新排定。 |
| `244_gemini_cached_contents_channel_usage.sql` | L 等价实现（异名同 blob） | `270_gemini_cached_contents_channel_usage.sql` | SHA-256 blob 相同，编号/名称已在 L 重新排定。 |
| `245_gemini_cached_contents_mutation_lease.sql` | L 等价实现（异名同 blob） | `271_gemini_cached_contents_mutation_lease.sql` | SHA-256 blob 相同，编号/名称已在 L 重新排定。 |
| `246_enable_gemini_image_generation_groups.sql` | L 等价实现（异名同 blob） | `250_enable_gemini_image_generation_groups.sql` | SHA-256 blob 相同，编号/名称已在 L 重新排定。 |
| `247_scoped_admin_api_keys.sql` | L 等价实现（异名同 blob） | `272_scoped_admin_api_keys.sql` | SHA-256 blob 相同，编号/名称已在 L 重新排定。 |
| `248_group_image_count_billing.sql` | 等价语义 | `251_group_image_count_billing.sql` | 分组图片按张计费字段已落地。 |
| `249_add_usage_logs_api_key_cost_index_notx.sql` | 等价性能扩展 | `257_add_usage_logs_api_key_cost_index_notx.sql` | 相同 api_key_id/created_at 索引；L INCLUDE actual_cost 及 token 列，覆盖更完整。 |
| `249_mcp_oauth.sql` | 等价安全扩展 | `252_mcp_oauth.sql` | 授权表/索引一致；L 增加用户状态/凭证变化时触发撤销授权。 |
| `250_openai_cache_write_ttl.sql` | 等价语义 | `265_openai_cache_write_ttl.sql` | OpenAI cache-write TTL 配置已落地。 |
| `251_group_force_openai_ultrafast.sql` | 字节一致重编号 | `294_group_force_openai_ultrafast.sql` | 分组 force_openai_ultrafast 列已落地。 |
| `251_group_usage_rollup_nonblocking_build.sql` | L 有意分叉/部分 | `295_group_usage_rollup_expired_before.sql` | 仅移植 expired_before 子集；保留 L advisory lock 刷新流程，不引入 W building_until/build_dirty_from 和触发器。 |
| `252_channel_pricing_ultrafast_multiplier.sql` | 等价语义 | `296_channel_pricing_ultrafast_multiplier.sql` | L296 的 SQL 操作与 W 一致，仅增加来源注释。 |

**Ent 字段读写核对**：审计 §5.2 的 9 个非冻结字段在当前 L schema、生成代码和迁移中均已存在；另 3 个 channel monitor 字段属于 F2 冻结范围。本任务没有重复修改 schema 或生成代码。逐项追踪 DTO、管理 Create/Update、service、repository 与业务读取：

| 字段 | Schema/迁移 | 读写核对及处置 |
| --- | --- | --- |
| `video_model_prices` | `group.go` Optional JSONB；L281 | repo 建/改/读与视频计费已存在；补管理 API、DTO 与鉴权快照。修复 group-config 命中判断传入 billing model，使具体模型价优先于渠道价，并补回归测试。 |
| `audio_realtime_price_per_min` | Optional/Nillable/Min(0)/decimal(20,8)；L282 | repo 与 realtime 音频计价已存在；补管理 API、DTO 与鉴权快照。 |
| `audio_tts_price_per_million_chars` | 同上；L282 | repo 与 TTS 计价已存在；补管理 API、DTO 与鉴权快照。 |
| `audio_stt_price_per_hour` | 同上；L282 | repo 与 STT 计价已存在；补管理 API、DTO 与鉴权快照。 |
| `search_price_per_1k` | Optional/Nillable/Min(0)/decimal(20,8)；L283 | repo 与搜索结算已存在；补管理 API、DTO 与鉴权快照。W/L runtime 默认均为 `$5/1k`；SQL 注释中 `$10/1k` 为过期说明，不改运行行为。 |
| `force_openai_ultrafast` | Bool default false；L294 | 补管理 API/DTO、duplicate copy、鉴权快照版本 v34 与转发路径；支持模型 Ultrafast 优先，GPT-6.2 OAuth 受 entitlement/metadata 门控；不支持模型按 Fast/客户端策略继续。 |
| `codex_models_manifest_config` | JSONB 结构体默认；L285 | 已有后端管理 API、仓储、DTO 和运行时回退。`a50d0087d` 补上 OpenAI 分组编辑器的已选账号回显、按选择顺序保存、添加与移除、调度回退开关及空列表校验。 |
| `max_reasoning_effort_over_limit` | MaxLen(20)、default `downgrade`；L280 | 已有管理、repo、DTO 与请求准入策略链路；无缺口。 |
| `restrict_public_groups` | Bool default false；L288 | 已有管理、repo、DTO、授权快照与分组绑定准入链路；无缺口。 |

**本轮增量验证（集成 `7db6fcf67`）。** `085c590e0` 覆盖利润设置失效触发器，`50431650a` 覆盖生图分组设置的回填重放，`1dfd1ccf6` 增加七组带数据的迁移断言。专属 PostgreSQL 18 上执行 `psql -X -q -f /migrations/testdata/w219_240_dml.psql`，七组全部 PASS。`go test -tags integration -count=1 -p 1 -v -run "TestMigration199ProfitControlInvalidationReplay|TestGeminiImageGroupsMigrationReplay|TestMigrationsRunner" ./internal/infrastructure/repository/` 五项通过，`repository 8.852s`。可写归档执行 `go generate ./ent` 后比较 4812 对文件，零差异。 在 `7db6fcf67` 的可写归档执行 `go test -count=1 ./ent/schema/`，结果 `ok .../ent/schema 104.978s`。前端 `install --frozen-lockfile`、`run typecheck`、`run lint:check` 均退出 0。`corepack pnpm@11.17.0 exec vitest run --pool=forks --maxWorkers=2` 通过 477 个文件及 2960 个用例，耗时 558.71s。

在同一集成点，Linux `go build ./...`、`go vet -tags unit ./...`、`go vet -tags integration ./...` 全部通过。`go test -tags unit -count=1 -p 1 ./...` 有 79 包通过（service 301.626s、handler 81.410s、routes 7.831s）。唯一失败为 Ent 的 `mkdir .entc: read-only file system`，可写归档复验通过。`go test -tags integration -count=1 -p 1 ./internal/infrastructure/repository/` 整包 87.388s，退出 1。仅出现 README 所列三项共享测试数据的隔离失败，各自使用新数据库复跑全部通过。`TestGroupRepoSuite` 为 14.723s，`TestProxyAutoAssignmentRebalancesParentsAndKeepsShadowsTogether` 为 6.799s，`TestProxyHealthThresholdDeactivatesAndMigrates` 为 10.872s。

**P7 提交**：`704356faf`（auth cache）、`ad25aed3e`（管理 API/DTO/service 与 duplicate）、`9d608c9ae`（视频模型价优先）、`cdc7d2b8d`（force Ultrafast runtime）、`d21169df7`（API 契约）、`13a79ff61`（Admin GroupEditor UI/types/i18n）、`c8518feee`（本节逐项证据与 PORT_MAP 更新）；按序合入 `p7/int`，集成点 `b0ca8a605`。

**验收（任务分支）**：

| 命令 | 实际结果 |
| --- | --- |
| `go test -tags unit -count=1 -p 1 ./internal/application/service/...`（Docker Go 1.26.10） | PASS：service `291.767s`；`openai_ws_v2` `3.023s`。 |
| `go test -tags unit -count=1 -p 1 ./internal/transport/http/handler/... ./internal/transport/http/managementmcp ./internal/transport/http/server/...` | PASS：handler `72.991s`、admin `0.629s`、dto `0.038s`、quotaview `0.041s`、supportchatasset `0.014s`、managementmcp `0.284s`、server `1.797s`、middleware `0.150s`、routes `7.843s`。首次 server API contract 测试因公开 Group DTO 新增 4 个定价字段未更新期望而失败；更新 JSON fixture 后 server/... 重跑全 PASS。 |
| `go test -tags unit -count=1 ./ent/schema/`（从 task4 HEAD `git archive` 到可写目录） | PASS：`ok .../ent/schema 4.102s`；schema 已有，无需代码生成。 |
| `go test -tags integration -count=1 -p 1 -run TestMigrationsRunner ./internal/infrastructure/repository/`（一次性 PostgreSQL 18 + Redis 8） | PASS：`ok .../repository 5.041s`；空库全量迁移、并发 runner 与幂等验证；数据库 `p7_task4_final` 用后删除。 |
| `go test -tags integration -count=1 -p 1 ./internal/infrastructure/repository/`（一次性 PostgreSQL 18 + Redis 8） | 两个 README 已知整包数据隔离用例失败：`TestProxyAutoAssignmentRebalancesParentsAndKeepsShadowsTogether`（want 9, got 13）、`TestProxyHealthThresholdDeactivatesAndMigrates`（want 3, got 7）；其余 repository integration 用例通过。 |
| `go test -tags unit -count=1 -run '^TestAPIContracts/GET_/api/v1/groups/available$' ./internal/transport/http/server` | PASS：`ok .../server 0.032s`；公开 DTO fixture 已更新。 |
| `go build ./... && go vet -tags unit ./... && go vet -tags integration ./...`（Docker Go 1.26.10） | PASS：整条命令继续进入 `go test`。 |
| `go test -tags unit -count=1 -p 1 ./...`（只读 backend 挂载） | 全包其余单元通过；唯一已知只读例外 `ent/schema/TestAuthIdentityFoundationSchemas`：`mkdir .entc: read-only file system`。可写 archive 的同一 schema 单测通过，故无其它失败。 |
| `corepack pnpm@11.17.0 exec vitest run --pool=forks --maxWorkers=1`（frontend） | PASS：`Test Files 458 passed (458)`；`Tests 2860 passed (2860)`；`Duration 713.33s`。 |
| `corepack pnpm@11.17.0 run typecheck`（frontend） | PASS：`vue-tsc --noEmit` exit 0。 |
| `corepack pnpm@11.17.0 run lint:check`（frontend） | PASS：`eslint .` exit 0。 |
| `corepack pnpm@11.17.0 exec vitest run src/features/admin-groups/presentation/groupsVideoModelPricing.spec.ts src/features/admin-groups/__tests__/groupEditorControllers.spec.ts src/features/admin-groups/__tests__/groupsOpenAIFast.spec.ts src/features/admin-groups/__tests__/groupsEditorModularization.spec.ts src/features/admin-groups/presentation/widgets/__tests__/GroupEditorExplicitPricingFields.spec.ts src/features/admin-groups/presentation/widgets/__tests__/GroupEditorMediaPricingFields.spec.ts` | PASS：6 files / 23 tests。 |

**边界**：未连接共享或生产数据库。迁移映射严格区分文件身份与 DDL/blob 等价；当前无须新增 SQL。W 的 6 字段管理能力已拆入 L Admin GroupEditor 并覆盖 Create/Edit、DTO、字段状态/清空语义；前端 TypeScript、lint 与全量 Vitest 已通过。
**`p7/int` 集成点 `b0ca8a605` 验收**：

| 命令 | 实际结果 |
| --- | --- |
| `docker run ... go build ./... && go vet -tags unit ./... && go vet -tags integration ./... && go test -tags unit -count=1 -p 1 ./...`（Docker Go 1.26.10，只读挂载） | `go build` 与两组 `go vet` 通过；全包单测仅 README 已知 `ent/schema/TestAuthIdentityFoundationSchemas` 报 `mkdir .entc: read-only file system`，其他测试包通过。集成 HEAD 归档到可写副本后 `go test -tags unit -count=1 ./ent/schema/` → `ok .../ent/schema 5.288s`。 |
| 一次性 PostgreSQL 18 + Redis 8 上 `go test -tags integration -count=1 -p 1 -run TestMigrationsRunner ./internal/infrastructure/repository/` | PASS：`ok .../repository 7.518s`；仅使用一次性 `p7_task4_int` 数据库，完成后删除。 |
| `corepack pnpm@11.17.0 exec vitest run --pool=forks --maxWorkers=1`（frontend） | PASS：`458 files / 2860 tests`；`Duration 685.92s`。 |
| `corepack pnpm@11.17.0 run typecheck`；`corepack pnpm@11.17.0 run lint:check` | 均 PASS：`vue-tsc --noEmit` exit 0；`eslint .` exit 0。 |
| `sh ./tools/check-docs.sh` | PASS：`Documentation checks passed.` |

**分支状态**：`p7/int` 集成点为 `b0ca8a605`；`sync/from-source-20261123` 当前仍为 `fb751277d`。尚未对目标分支执行 `--ff-only`，也未 push。主工作树已有 `AGENTS.md` 改动保持未修改。
### P7 Task 5 — 整功能移植与分组残留（2026-12-01）

**任务 5 集成点**：风控白名单与 transcript session-block（`5ef97f15e`、`c9823d584`）、TypeSafe 独立审核引擎及补充验证（`637f2b9cf`、`124c4d3b7`）、Seedance 原生任务与异步计费/终态清理（`690251cea`、`a355d03ff`）、国产账号周期余额检测（`0f5b812ed`）、OpenAI WS session preemption（`f0f4b625d`）。历史代码及前端模块化修复已进入目标分支 `0a88345a0`。

本任务处置：

- 风控用户白名单、`cyber_log_only` / `risk_control_log_only`、管理设置、HTTP 流式/非流式与 WebSocket 仅记录模式已接通；transcript prefix 记录、长度索引、scope 门控和后续拦截已接通。
- TypeSafe 独立引擎、独立阈值/profile、`engine_meta` 持久化、迁移 292、管理端 round-trip 测试、未配置 TypeSafe 回归测试和显式 opt-in live test 已补齐。live test 默认跳过，不使用外部凭证。
- Seedance 创建只预留、不直接结算；成功轮询通过 Redis claim exactly-once；Redis 快照缺失 fail-closed；`failed` / `cancelled` / `expired` 终态清理 pending 快照；创建预留改为输出 token 估算，和最终 token 计费口径一致。`69884ca43` 补上任务级余额预留，创建与终态通过任务 ID 关联持久行。完成时在数据库事务中结算，失败释放，Redis 确认缺失时释放预留，Redis 读取失败则保留预留供重试。
- WS session preemption 按 W 接入 Redis 原子 owner/claim/refresh/delete、close frame/cancel、failover/释放路径和跨实例测试。
- `CNProviderBalanceCheckService` 接入周期余额/额度探测、Ollama Cloud 跳过、阈值临时停调/恢复及 Wire 生命周期；这是从任务 5 分组残留复核发现的相邻真实缺口。
- G7 管理 API 已有。`05bd55ecc` 补上受限用户在模型广场与管理授权编辑器的公开分组可见性；`platform_catalog` 等冻结项保持冻结。

| 验收命令 | 实际结果 |
| --- | --- |
| `docker ... go build ./... && go vet -tags unit ./... && go vet -tags integration ./...`（Docker Go 1.26.10） | PASS，退出码 0。 |
| `go test -tags unit -count=1 -p 1 ./...` | FAIL，日志 `p7wt-int-task5-unit.log` 第 11960 行 `TestBuildSystemSettingsUpdatesGolden` 期望 249 个键，实际 250 个。另有只读 Ent 例外。`7ee322fcf` 验证新增配置默认为空并保留旧键摘要，定向重跑 `ok .../internal/application/service 0.076s`。`0a88345a0` 的可写 archive 上 `go test -count=1 ./ent/schema/` 输出 `ok .../ent/schema 4.719s`。 在 `ad1eaf316`（含修复 `7ee322fcf`）重跑同一全包命令，79 包 `ok`，其中 `internal/application/service 308.349s`。容器退出 1，唯一失败 `ent/schema`，原始错误 `mkdir .entc: read-only file system`。 |
| focused TypeSafe / 风控 / Seedance / WS preemption / CN balance tests（Docker Go） | PASS：TypeSafe service/handler/admin/repository/migration/shared/typesafe；风险与 cyber handler；Seedance/Redis/handler；WS preemption service/cache/handler；CN balance 5 组与 Wire cleanup。 |
| `go test -tags integration -count=1 -p 1 -run TestMigrationsRunner ./internal/infrastructure/repository/`（一次性 PostgreSQL 18 + Redis 8） | PASS：`ok .../repository 1.973s`。 |
| `corepack pnpm@11.17.0 exec vitest run src/features/admin-accounts/__tests__/adminAccountsModularization.spec.ts` | PASS：`1 file / 13 tests`；`BulkEditAccountDialog.vue` 与 `EditAccountDialog.vue` 均已低于 1500 行。 |
| `corepack pnpm@11.17.0 run typecheck` / `lint:check` | PASS：`vue-tsc --noEmit` exit 0；`eslint .` exit 0。 |
| `corepack pnpm@11.17.0 exec vitest run --pool=forks --maxWorkers=1` | PASS：`460 files / 2869 tests`；`Duration 452.04s`。 |
| `sh ./tools/check-docs.sh` | 复验 `Documentation checks passed.` |

**本轮任务 5 集成验证**。在 `90a07fc3c` 的独立 PostgreSQL 18 和 Redis 8 上执行 `go test -tags integration -count=1 -p 1 -v -run 'TestSeedanceBillingLifecycle|TestUsageBilling.*Video' ./internal/infrastructure/repository/`。`TestSeedanceBillingLifecycle` 的 `submit_reserves_only`、`concurrent_completion_once`、`failure_releases_owner_once`、`redis_snapshot_loss` 均通过，包用时 7.469s。

| 任务 5 增量 | 源码与回归提交 |
| --- | --- |
| Seedance 余额预留和终态重试 | `69884ca43`、`082516c3a`，分组与账号同时鉴权，终态缓存读取失败保留下一次计费机会。 |
| 月度备份归档（W `a9ff66338`） | `c54e61e6f`、`048b8ca49`、`5987e2530`。管理页签支持月归档日期、独立保留数量与归档删除确认。后端复用已有备份记录存储。 |
| 生图账号返回格式（W `3c53ba01a`、`c227863d5`） | `c8831386f`、`a18b7f48a`。账号创建、编辑及调度缓存传递 `images_url_to_b64_json`。回填只接受有界的公网 HTTPS 图片下载，依据文件字节识别格式。W 独立批量表单没有此开关，L 的通用批量 API 可提交 extra。 |
| TypeSafe 配置 | `1cd56d7e7`，编辑引擎时仅复制该引擎设置，部分阈值按各自引擎补默认值。 |
| G7 受限分组 | `05bd55ecc`，模型广场和管理端编辑器同时使用公开分组限制和显式授权。 |
| G1、G4、G5、G6 | `b2b6660e1`、`0a18495f7`、`1fb95db6b`，对齐 WebSocket 工具输出、账号熔断、模型探测、Responses 失败事件及大图流式响应。 |

`c54710fa9` 在专属 PG18/Redis 上执行 `go test -tags integration -count=1 -p 1 -v -run 'TestSeedanceBillingLifecycle|TestVideoBalance' ./internal/infrastructure/repository/`，7 个顶层测试通过，耗时 8.667s。完成与取消竞争的用例记录 `terminal=released captures=0 releases=1`。同一后端提交可写归档的 `go test -count=1 ./ent/schema/` 通过，耗时 5.476s。前端源码与 `d2ce9198c` 相同，`corepack pnpm@11.17.0 install --frozen-lockfile`、`run typecheck`、`run lint:check` 均退出 0，`exec vitest run --pool=forks --maxWorkers=2` 通过 478 个文件和 2978 个用例，耗时 387.60s。

在 `c54710fa9` 上，Linux `go build ./...`、`go vet -tags unit ./...` 和 `go vet -tags integration ./...` 全部通过。`go test -tags unit -count=1 -p 1 ./...` 在 Docker 中记录 75 包通过，service 288.179s、handler 75.028s。只读 Ent 报 `mkdir .entc: read-only file system`。Docker API 随后返回 500。在同一提交的可写归档、Linux Go 1.26.11 和离线模块缓存中执行 `go test -tags unit -count=1 -p 1 ./internal/transport/http/server/routes ./internal/transport/webassets ./migrations ./pkg/pluginapi/v1`，结果依次为 7.755s、0.009s、0.007s、0.007s，均通过。总计 79 个普通包通过，Ent 在可写副本通过。首次 WSL 默认缓存出现 go.mod 校验不匹配，离线复验保留仓库 go.sum 及其校验规则。

### P7 Task 6 — 阶段 8 前端首轮核对（2026-12-01）

**当前集成内容**：已将 `p7/fe-ops`（`75cce7881`）、`p7/fe-users`（`06e0e69b8`）、`p7/fe-groups`（`2586a4f30`）以及 `p7/fe-accounts`（`4c1d80a12`、`f8804c85c`）按 `--no-ff` 合入 `p7/int`；用户端非 Admin 台账 `frontend/PORT_MAP_USER.md` 已建立。当前已继续合入 admin-proxies、admin-settings retry、admin-dashboard trend、announcements stale-guard、profile TOTP、admin-users bulk-delete 等明确缺口；仍未完成全部 304 项，不能关闭任务 6。

**首轮已补齐/核对**：

- admin-accounts：OpenCode Go usage、Claude reset credits API 的 DTO/datasource/兼容 facade 与请求契约；quota/referral/codex/scheduled tests 等条目核对；完整 OpenCode/Claude UI 仍部分完成。
- admin-groups：GroupI18n、RPM request 竞态、Reasoning effort policy 行为与测试；其他 groups pricing/allowlist/datasource 条目核对；GroupsPage/Codex manifest 等仍部分完成或跳过。
- admin-ops/admin-channels：Ops alert pagination 与 IntervalRow 边界回归 spec；其余映射仍待逐项核对。
- affiliate/admin-orders：返利记录 null/空态/错误态/刷新行为、退款余额告警；admin-users 批量删除入口仍为明确残留。

| 验收命令 | 实际结果 |
| --- | --- |
| `corepack pnpm@11.17.0 exec vitest run src/features/admin-accounts src/features/admin-groups src/features/admin-ops src/features/admin-channels src/features/admin-users src/features/affiliate src/features/admin-orders src/features/admin-promo src/features/admin-redeem` | PASS：`162 files / 1044 tests`。 |
| 各分轮 focused Vitest | PASS：groups `35 files / 176 tests`；ops/settings/channels `57 files / 346 tests`；users/affiliate/orders/promo/redeem `24 files / 96 tests`；accounts `7 files / 52 tests`。 |
| `corepack pnpm@11.17.0 run typecheck` | PASS，exit 0。 |
| `corepack pnpm@11.17.0 run lint:check` | PASS，exit 0。 |

`cae3899f4` 的前端全量复验通过。`corepack pnpm@11.17.0 install --frozen-lockfile`、`run typecheck` 和 `run lint:check` 退出码均为 0。`corepack pnpm@11.17.0 exec vitest run --pool=forks --maxWorkers=1` 输出 `Test Files 472 passed (472)`、`Tests 2924 passed (2924)`、`Duration 854.04s`。

**本轮集成**。返利清单保留非订单流水和已删除的被邀请人（`fc2b8274b`）。支付恢复、离开支付页时的异步响应和多套餐选择器分别见 `1f510d6cd`、`404eddecb`、`3e6e8b8b7`。运维的 42 行比对见 `frontend/src/features/admin-ops/W_FILE_REVIEW.md`，其中 `request_retention_days` 与 `persist_access_logs` 缺后端承载。注册配额开关 `registration_email_domain_quota_enabled` 缺公开设置字段，注册及验证页保留既有名单预检。账号用量列接通 Claude 重置额度及 OpenCode Go 用量，自动用卡支持窗口、阈值、六态显示与影子账号限制（`b7fb4dd6d`）。

**本轮专项验收**。返利数据库回归通过（8.021s），返利前端 4 个文件、16 个用例通过。认证领域 39 个文件、296 个用例通过。支付分支全量 Vitest 的 480 个文件、2997 个用例通过。`b7fb4dd6d` 的前端全量 Vitest 报告 489 个文件通过，动态翻译键检查失败。已核对两套语言的六个账号自动用卡状态及四个运维错误载荷标签。登记后复跑 `src/__tests__/dynamicLocaleMapping.spec.ts` 通过。管理端订单 8 个文件 28 个用例通过。修复后的集成点 `c2987b118` 全量 Vitest 通过 496 个文件、3161 个用例，耗时 476.64s。`157b335ef` 修复模型广场对官方阶梯缓存价的重复显示，广场 49 个用例通过。

分组管理的 43 行核对见 `frontend/src/features/admin-groups/W_FILE_REVIEW.md`。`7d1693f59` 补齐简易模式分组表单、Codex Manifest 选择器、推理强度映射与对应回归。

`b96e253ba` 补齐代理部分导入后的刷新及重试，8 个文件、31 个用例通过。`300457411` 将用户密钥的网关目录请求接入独立客户端，并复用目录配置解析。两项已集成至 `79fc2be86`。

`eb3434226` 补齐桌面支付宝的待支付主动查单、未知订单状态展示和十二种支付方式的布局回归。桌面查单用例修复前 1 failed，修复后 8 passed。支付专项 27 个文件、192 个用例通过，补充验证 3 个文件、18 个用例通过。`836587312` 用量审计和 `c448134c6` 布局路由已合入。`79fc2be86` 独立全量测试 3377 passed、3 failed，两项是语言键覆盖，一项是账号状态徽标。

`95b174b0d` 接入现有订阅开关解析，补齐待支付订单完成后的结果页跳转、充值与订阅同时关闭的提示、并发刷新及失败重试。购买页和配置仓库 2 个文件的 24 个测试通过。当前后端仍缺公开 `subscription_enabled`。`5c261585f` 恢复普通用户兑换历史原有契约，前端显示最近 25 条，分页总数记入后端缺口。`4106e260f` 已启动前端全量复验。

**集成复验**。`4106e260f` 上，`corepack pnpm@11.17.0 exec vitest run --maxWorkers=2` 输出 `1 failed | 554 passed (555)`、`1 failed | 3664 passed (3665)`。`bb6a832cf` 为 Grok 资格与 Fast 策略补齐 11 项动态词典登记及双语回归。`bb6217d76` 全量 Vitest 输出 `573 passed (573)`，`3780 passed (3780)`，耗时 635.07 秒。支付配置弹窗 26 例、购买页 27 例、订单筛选等 5 个文件 38 例全部通过。

**阶段 8 后端缺口清单**。每个页面、API 和 spec 的证据见 `frontend/PORT_MAP_G8.md`。以下按可单独验收的接口列出，冻结项保留原决定。

| 调用方 | 当前接口与缺口 |
| --- | --- |
| 账号列表与重授权 | 20431ab9b 提供精简账号投影，e976bdef9 对齐常规及 ETag 分页类型。414c9f175 验证编辑映射保存与重载。`1a16b1961` 补齐浏览器回调的一次性状态校验与刷新配置保留。`352dbd16f` 的四个 Docker Go 专项包均通过。当时单个 Grok SSO 与密码授权有接口差异。收尾提交 `7fb8f6566` 已进入 `p7/int`，目标分支状态见页首。 |
| 用量与仪表盘 | 已补齐。`2564d05dc` 接入用量列表、统计、模型、快照和排名的压缩筛选，保留身份范围。`c519f4786` 支持按实际费用或令牌选择趋势榜，并按指标区分缓存。 |
| 运维运行日志 | 已补齐。`36f25a558` 合入请求日志保留配置与访问日志持久化开关，兼容已有 Redis-only 配置。两项合并后，日志面板、仪表盘和用量页面 3 文件 36 用例通过。保留期后端定向单测通过（0.216s）。 |
| 渠道定价与用户配额 | 同步模型按 11 个已支持的平台查询。配额响应只有已保存的 `platform_quotas`，两者都缺可运行时枚举的新平台能力。W `platform_catalog` 保持冻结。 |
| 管理设置及公开配置 | `subscription_enabled`、注册邮箱域名配额、客户端转发 IP 标头、OpenAI TTFT 模式、Grok 文本映射和 URL、Claude 客户端版本同步在 W/L 契约存在差异。监控 v2 配置归 F2 冻结。 |
| 普通用户兑换历史 | d15d57edc 已集成普通用户分页。携带 `page` 或 `page_size` 返回分页与总数，省略时沿用最近 25 项。见 `TestRedeemHistoryHTTPContract`。 |

**分组平台过滤**。分组清单、编辑器和组合路由现复用静态平台选项。分组页选中 Command Code 后按对应值请求列表。分组、订阅和组合路由 3 个文件共 25 例通过。

**渠道、配额和用量复验**。`4c77b648b` 合入渠道同步和用户配额的平台清单，沿用原有管理接口。`ChannelsPage.modelSync.spec.ts`（17）、`UserPlatformQuotaModal.spec.ts`（16）和 `UsagePage.spec.ts`（11）共 44 例通过。`c4e3f310b` 修正请求日志保留设置的默认显示，管理套餐与运行日志的三个文件共 18 例通过。

**协议编辑、双语词条和注册设置**。`c9e2fdd85` 的创建、编辑与协议编辑器共 104 例通过。`013eef9cd` 涉及运行日志、账号测试、密钥帮助、模型提示和中英文插值的 5 个文件共 48 例通过。`3a93df0db` 的订阅和域名设置通过 8 个文件的 141 例。18 份词典的差异和调用位置见 `docs/upstream-audit-20261125/locale-closure-leaves.tsv`。`c4e3f310b` 全量 Vitest 复验为 575 个文件、3814 例通过，耗时 774.03 秒。

**服务等级策略（W `328db26f4`）**。普通 HTTP、透传请求体与 WebSocket `response.create` 原先保留省略的 `service_tier`。现在显式配置 `missing` 和 `force_priority` 并命中用户、账号范围及模型时发出 `priority`。旧 `all` 规则及默认配置继续保留省略值。例：原请求费用为 1 元时，若适用的优先等级费率为普通费率的两倍，则命中后为 2 元，差额 1 元；实际费率随模型及账号配置而变。设置页和双语词典专项共 72 例通过，Go 专项待 Docker 验证。

**账号列表与兑换历史**。`d15d57edc` 的账号详情、兑换页面及数据源共 21 例通过。现有普通用户历史接口按调用者分页，无参保留最近 25 条。大小超过 100 取 100，超过末页返回空列表。`7958f8063` 的奖杯图标测试通过。

**账号筛选与设置**。`a4700c641` 接入 OAuth 调度倍率的空值和显式零、TTFT 口径及可信代理头来源。空倍率采用账号自身倍率，只影响调度排序。`2a26b0f2c` 接入管理员维度端点成本，普通用户接口按副本清除管理端字段。集成树 6 个专项文件 115 例通过。`0f183ce98` 修复轮询旧页覆盖新页，账号列表专项 14 例通过。

**复合分组目录与管理员媒体测试**。`59ceaf2a8` 的五个前端专项文件 71/71 通过。Docker Go 1.26.11 运行服务层、普通及管理员 handler 专项均通过，路由 `TestGatewayRoutesModelsPathsUseDistinctHandlers` 单独执行通过。前端 typecheck 和 lint:check 均 EXIT=0。

**任务 6 集成验证（2026-12-02）**。`4dc08c507` 的 Docker Go build、unit vet 和 integration vet 均返回 0。`56c8cc2c8` 核销中英文设置词典各 14 个键。`286d3d687` 的月账单展示专项 59/59 通过，typecheck 返回 0。`352dbd16f` 已合入管理员只读授权能力查询和一次性浏览器回调校验，前端专项 4 个文件、74/74 通过，锁定依赖安装输出 `Already up to date`。在该历史验证点，密码授权字段返回 `false`，第三方密码授权和单账号会话凭据转换仍属功能差异。收尾提交及受验分支见页首。
**任务 6 验收命令和实际结果**（2026-12-02）。前端源码验证点 `74829bb78`，后端和兑换历史契约修复点 `dd1e14437`。`git diff --name-status d3a147298..dd1e14437` 可列出这一阶段的 622 个改动文件。

| 验收命令 | 输出 |
| --- | --- |
| `corepack pnpm@11.17.0 install --frozen-lockfile` | `Already up to date`，`Done in 589ms using pnpm v11.17.0` |
| `corepack pnpm@11.17.0 exec vitest run --maxWorkers=2` | `Test Files 580 passed (580)`，`Tests 3950 passed (3950)`，`EXIT=0` |
| `corepack pnpm@11.17.0 run typecheck`、`corepack pnpm@11.17.0 run lint:check` | `vue-tsc --noEmit` 和 `eslint .` 均 `EXIT=0` |
| `go build -p 2 ./...`、`go vet -p 2 -tags unit ./...`、`go vet -p 2 -tags integration ./...` | `dd1e14437` 可写 Git 归档，Docker Go 1.26.11，三项均 `EXIT=0` |
| `go test -count=1 ./ent/schema/` | `ok .../ent/schema 22.293s`，`EXIT=0` |
| `go test -tags unit -count=1 -p 1 -run 'TestRedeem.*History.*Contract' ./internal/transport/http/handler` | `ok .../handler 0.494s`。`352dbd16f` 的全量执行曾在旧用例中触发空指针。`dd1e14437` 以未知参数测试旧数组契约，以显式分页参数测试分页响应和调用者隔离。 |
| `go test -tags integration -count=1 -p 1 ./internal/infrastructure/repository/` | `352dbd16f` 整包 `FAIL 45.919s`，三个失败与交接 README 已知名单相符。 |
| 上一命令分别追加 `-run '^TestGroupRepoSuite$'`、`-run '^TestProxyAutoAssignmentRebalancesParentsAndKeepsShadowsTogether$'`、`-run '^TestProxyHealthThresholdDeactivatesAndMigrates$'`（置于包路径前） | `dd1e14437` 的三个独立 PG18/Redis8 环境分别 `ok 3.302s`、`ok 3.232s`、`ok 2.931s`，均 `EXIT=0` |
| `go test -tags unit -count=1 -p 1 ./...` | `dd1e14437` 全量 `EXIT=0`，`ok .../application/service 289.547s`，`ok .../transport/http/handler 75.587s` |

**任务 6 最终验收缺口复核（2026-12-02）**。任务 6 的历史阶段验收记录保留在 `evidence/p7-delivery-and-acceptance.md`。本轮补齐后，管理端映射为完成 302、部分完成 0、冻结 2；用户侧 683 项均核对，部分完成 0、冻结 29。实现包括 capability-gated Grok 密码授权、SSO token 转换和单账号重新授权；相关差异及测试见 `frontend/PORT_MAP_G8.md` 与 `frontend/PORT_MAP_USER.md`。阶段全量回归及最终提交仍待完成，不据此提前宣告 README 第 8 节通过。

## 4. 附录 D 缺口分布（76 个需动手）

| 判定 | 数量 | 处理 |
| --- | ---: | --- |
| REAL_GAP | 43 | 需从 W 移植（service 27 / handler 9 / repository 7） |
| PARTIAL | 33 | 按缺失点补，禁止整文件覆盖 |
| EQUIV | 5 | ✅ 已关闭，无需动作 |
| N/A | 1 | ⛔ F2 冻结 |

**处置进度（2026-12-02）**：已逐行复核 76/76。`19d6d1b5f` 的 service、handler、admin handler、routes 四包专项依次 `ok 5.810s`、`0.314s`、`0.386s`、`0.341s`，`EXIT=0`。前端全量 Vitest `580 files / 3950 tests passed`，typecheck 和 lint 均退出 0。`df0b27156` 的全量 unit 找到两个 WS 会话头旧断言和一个管理密钥降权后余额重放的旧断言。`6df5e5dad` 覆盖出站缓存键、会话头与授权收窄后的 409 响应。仓储整包仅命中 README 第 5 节的三组已知失败，各用独立新库通过（2.888s、2.830s、3.269s）。`4fdbbe051` 的分组容量真实数据库隔离测试通过（3.301s）。`6df5e5dad` 三个失败用例及本地缓存隔离用例复跑，service `ok 0.608s`、admin `ok 0.901s`，`EXIT=0`。

### 逐行复核表（任务 7）

W `328db26f4`，L 起点 `6b01de95f`。以下 76 行对应冻结台账中的 43 个 REAL_GAP 和 33 个 PARTIAL。批次明细附函数、生产调用方及测试依据。

| W 文件 | 结论 | 批次提交与明细 |
| --- | --- | --- |
| `backend/internal/handler/admin/platform_validation.go` | 偏差，支持本地 multimodal | [`8668ace97`](upstream-audit-20261125/review-batch-01.md) |
| `backend/internal/service/gemini_reasoning_effort.go` | 一致，函数在 gemini_compat_thinking | [`8668ace97`](upstream-audit-20261125/review-batch-01.md) |
| `backend/internal/service/gateway_profit_control.go` | 已补齐，无效分组与非计价请求保留原上下文 | [`8668ace97`](upstream-audit-20261125/review-batch-01.md) |
| `backend/internal/handler/openai_page_context.go` | 偏差，公共适配器覆盖 HTTP 与 WS | [`8668ace97`](upstream-audit-20261125/review-batch-01.md) |
| `backend/internal/service/sse_transport_limits.go` | 已补齐，扫描器按配置限制排队字节 | [`fa4a886a0`](upstream-audit-20261125/review-batch-02.md) |
| `backend/internal/repository/custom_group_usage_rollup_repo.go` | 偏差，保留 PostgreSQL 汇总锁策略 | [`fa4a886a0`](upstream-audit-20261125/review-batch-02.md) |
| `backend/internal/repository/billing_inflight_cache.go` | 与 W 一致 | [`fa4a886a0`](upstream-audit-20261125/review-batch-02.md) |
| `backend/internal/service/gemini_tool_call_boundary.go` | 已补齐，Messages 流按调用 ID 分块 | [`fa4a886a0`](upstream-audit-20261125/review-batch-02.md) |
| `backend/internal/handler/openai_models_handler.go` | 已补齐集合及详情，保留多绑定可见范围 | [`fa4a886a0`](upstream-audit-20261125/review-batch-02.md) |
| `backend/internal/service/openai_responses_item_id.go` | 已补齐，类型前缀与调用配对 | [`fa4a886a0`](upstream-audit-20261125/review-batch-02.md) |
| `backend/internal/service/openai_gateway_buffered_hosted_items.go` | 偏差，沿用 L 终态输出策略 | [`fa4a886a0`](upstream-audit-20261125/review-batch-02.md) |
| `backend/internal/service/model_protocol_catalog.go` | 与 W 一致 | [`fa4a886a0`](upstream-audit-20261125/review-batch-02.md) |
| `backend/internal/service/upstream_protocol_routing.go` | 已统一协议选择，推理回放隔离边界见明细 | [`19d6d1b5f`](upstream-audit-20261125/review-batch-03.md) |
| `backend/internal/service/openai_compact_fallback.go` | 已补齐，模型可用性 404 与端点 404 分开判定 | [`19d6d1b5f`](upstream-audit-20261125/review-batch-03.md) |
| `backend/internal/repository/usage_billing_batch_repo.go` | 偏差，L 采用 PostgreSQL 持久化队列 | [`19d6d1b5f`](upstream-audit-20261125/review-batch-03.md) |
| `backend/internal/handler/admin/custom_admin_key_users.go` | 行为一致，按受限权限投影 | [`19d6d1b5f`](upstream-audit-20261125/review-batch-03.md) |
| `backend/internal/repository/custom_account_proxy_selection.go` | 与 W 一致 | [`19d6d1b5f`](upstream-audit-20261125/review-batch-03.md) |
| `backend/internal/repository/custom_admin_key_group_capacity.go` | 生产逻辑一致，数据库专项断言见明细 | [`19d6d1b5f`](upstream-audit-20261125/review-batch-03.md) |
| `backend/internal/repository/custom_proxy_search.go` | 与 W 一致 | [`19d6d1b5f`](upstream-audit-20261125/review-batch-03.md) |
| `backend/internal/repository/http_upstream_keepalive_linux.go` | 与 W 一致 | [`437a81a38`](upstream-audit-20261125/review-batch-04.md) |
| `backend/internal/service/anthropic_models_list.go` | 与 W 一致 | [`437a81a38`](upstream-audit-20261125/review-batch-04.md) |
| `backend/internal/service/chat_completions_metadata.go` | 与 W 一致 | [`437a81a38`](upstream-audit-20261125/review-batch-04.md) |
| `backend/internal/service/claude55_thinking.go` | 已补齐 Bedrock 的 Sonnet 5.5 thinking | [`437a81a38`](upstream-audit-20261125/review-batch-04.md) |
| `backend/internal/service/gemini_compat_response_format.go` | 与 W 一致 | [`437a81a38`](upstream-audit-20261125/review-batch-04.md) |
| `backend/internal/service/gemini_upstream_transport_error.go` | 与 W 一致 | [`437a81a38`](upstream-audit-20261125/review-batch-04.md) |
| `backend/internal/service/ollama_cloud_messages_max_tokens.go` | 与 W 一致 | [`437a81a38`](upstream-audit-20261125/review-batch-04.md) |
| `backend/internal/service/ollama_cloud_usage_reset.go` | 与 W 一致 | [`437a81a38`](upstream-audit-20261125/review-batch-04.md) |
| `backend/internal/service/openai_lite_mapped_gpt55.go` | 与 W 一致 | [`6a182b052`](upstream-audit-20261125/review-batch-05.md) |
| `backend/internal/service/grok_search_count.go` | 已补齐缓冲桥接的权威计数 | [`6a182b052`](upstream-audit-20261125/review-batch-05.md) |
| `backend/internal/handler/gateway_web_search.go` | 已补齐独立搜索按千次计价 | [`6a182b052`](upstream-audit-20261125/review-batch-05.md) |
| `backend/internal/service/openai_codex_account_identity.go` | 偏差，缺少 OAuth 身份时使用本地账号 ID 隔离会话与缓存，不将父账号身份投射到其他账号 | [`df0b27156`](upstream-audit-20261125/review-batch-05.md) |
| `backend/internal/service/openai_encrypted_content_lineage.go` | 行为一致，重放与转发均使用会话摘要 | [`6a182b052`](upstream-audit-20261125/review-batch-05.md) |
| `backend/internal/service/openai_codex_model_metadata.go` | 已补齐，按单组已有可见模型构建清单，复用元数据准入与分组过滤 | [`df0b27156`](upstream-audit-20261125/review-batch-05.md) |
| `backend/internal/service/grok_observed_models.go` | 偏差，按既定决定使用 L modelcatalog | [`6a182b052`](upstream-audit-20261125/review-batch-05.md) |
| `backend/internal/service/openai_codex_tool_names.go` | 与 W 一致 | [`ff9ef37ee`](upstream-audit-20261125/review-batch-06.md) |
| `backend/internal/service/openai_gateway_grok_model_input.go` | 与 W 一致 | [`ff9ef37ee`](upstream-audit-20261125/review-batch-06.md) |
| `backend/internal/handler/admin/scoped_admin_usage_response.go` | 行为一致，管理用量按权限投影 | [`ff9ef37ee`](upstream-audit-20261125/review-batch-06.md) |
| `backend/internal/handler/openai_cyber_allowlist.go` | 已补齐，WS 下一轮请求的权限检查前移 | [`ff9ef37ee`](upstream-audit-20261125/review-batch-06.md) |
| `backend/internal/handler/seedance.go` | 偏差，L 保留异步预留和幂等结算 | [`ff9ef37ee`](upstream-audit-20261125/review-batch-06.md) |
| `backend/internal/repository/account_repo_grok_models.go` | 偏差，已观测模型使用 L modelcatalog | [`ff9ef37ee`](upstream-audit-20261125/review-batch-06.md) |
| `backend/internal/repository/custom_admin_key_group_models.go` | 与 W 一致 | [`ff9ef37ee`](upstream-audit-20261125/review-batch-06.md) |
| `backend/internal/repository/custom_proxy_options.go` | 与 W 一致 | [`ff9ef37ee`](upstream-audit-20261125/review-batch-06.md) |
| `backend/internal/service/backup_restore_state.go` | 与 W 一致 | [`1aacee8e6`](upstream-audit-20261125/review-batch-07.md) |
| `backend/internal/service/custom_admin_key_group_models.go` | 与 W 一致 | [`1aacee8e6`](upstream-audit-20261125/review-batch-07.md) |
| `backend/internal/service/custom_proxy_options.go` | 与 W 一致 | [`1aacee8e6`](upstream-audit-20261125/review-batch-07.md) |
| `backend/internal/service/grok_stream_idle.go` | 已补齐 SSE 顶层错误字段，保留 L 原有嵌套字段 | [`fa4a886a0`](upstream-audit-20261125/review-batch-07.md) |
| `backend/internal/service/group_codex_models_manifest.go` | 生产行为一致，专项覆盖见明细 | [`df0b27156`](upstream-audit-20261125/review-batch-07.md) |
| `backend/internal/service/openai_responses_orphan_precheck.go` | 与 W 一致 | [`1aacee8e6`](upstream-audit-20261125/review-batch-07.md) |
| `backend/internal/handler/admin/scoped_admin_subscription_response.go` | 已补齐，只写额度响应及订阅幂等权限绑定 | [`1aacee8e6`](upstream-audit-20261125/review-batch-07.md) |
| `backend/internal/service/antigravity_bare429_scope.go` | 与 W 一致 | [`1aacee8e6`](upstream-audit-20261125/review-batch-07.md) |
| `backend/internal/service/gateway_upstream_transport_error.go` | 一致。仅 logger 迁至 shared | [`36e4bb59b`](upstream-audit-20261125/review-batch-08.md) |
| `backend/internal/service/openai_gateway_deepseek_anthropic_thinking.go` | 本地扩展与补齐。Anthropic 原生 thinking 修复由 Messages 入口在转发前调用 | [`36e4bb59b`](upstream-audit-20261125/review-batch-08.md) |
| `backend/internal/service/openai_responses_input_compat.go` | 补齐调用。W 的截断函数在两侧均保留原文 | [`36e4bb59b`](upstream-audit-20261125/review-batch-08.md) |
| `backend/internal/service/openai_ws_search_activation.go` | 一致。首个 response.create 后在连接锁内记录 tools 或 additional_tools 的搜索声明 | [`36e4bb59b`](upstream-audit-20261125/review-batch-08.md) |
| `backend/internal/service/setting_openai_apikey_health.go` | 一致。归一化配置与服务配置入口一致，breaker 从该方法读取设置 | [`36e4bb59b`](upstream-audit-20261125/review-batch-08.md) |
| `backend/internal/handler/admin/claude_reset_handler.go` | 本地扩展。setter 搬至 account_handler.go，Wire 仍注入 | [`36e4bb59b`](upstream-audit-20261125/review-batch-08.md) |
| `backend/internal/handler/admin/custom_admin_key_codex_import.go` | 本地扩展。服务事务成功提交后再失效旧 token 缓存 | [`36e4bb59b`](upstream-audit-20261125/review-batch-08.md) |
| `backend/internal/handler/admin/custom_admin_key_group_models.go` | 本地扩展。管理路由通过原处理器筛选可见分组 | [`36e4bb59b`](upstream-audit-20261125/review-batch-08.md) |
| `backend/internal/handler/admin/custom_admin_key_proxies.go` | 一致。仅路径分层变化，列表、详情和选项入口仍用 scopedAdminProxyRead | [`36e4bb59b`](upstream-audit-20261125/review-batch-09.md) |
| `backend/internal/handler/admin/scoped_admin_content_response.go` | 一致。公告和推广码使用响应投影，分别从 announcement_handler 和 promo_handler 调用 | [`36e4bb59b`](upstream-audit-20261125/review-batch-09.md) |
| `backend/internal/service/content_moderation_typesafe.go` | 一致。仅 typesafe import 迁移 | [`36e4bb59b`](upstream-audit-20261125/review-batch-09.md) |
| `backend/internal/service/openai_apikey_health_breaker.go` | 一致。仅独立布尔条件顺序调整 | [`36e4bb59b`](upstream-audit-20261125/review-batch-09.md) |
| `backend/internal/service/openai_json_object_field_edit.go` | 补齐调用。文件正文与 W 一致 | [`36e4bb59b`](upstream-audit-20261125/review-batch-09.md) |
| `backend/internal/service/openai_codex_models_pinned.go` | 本地扩展。合并清单函数导出供 composite_codex_models 复用 | [`36e4bb59b`](upstream-audit-20261125/review-batch-09.md) |
| `backend/internal/service/openai_gateway_ollama_cloud_max_tokens.go` | 一致。仅 logger 路径变更，raw chat、Responses 转 Chat、native Responses 与 Ollama Messages 的最大 token 边界都有调用 | [`36e4bb59b`](upstream-audit-20261125/review-batch-09.md) |
| `backend/internal/service/openai_images_balance.go` | 一致。错误分类及冷却正文一致，Images 转发按状态分类后进入冷却和切换错误分支 | [`36e4bb59b`](upstream-audit-20261125/review-batch-09.md) |
| `backend/internal/service/grok_upstream_headers.go` | 本地分叉。公共 xai 包用 CLIUserAgentForVersion 读取既有版本字符串 | [`36e4bb59b`](upstream-audit-20261125/review-batch-10.md) |
| `backend/internal/service/account_test_service_cn_adaptive.go` | 本地适配。候选模型、协议和测试请求走本地分层 | [`36e4bb59b`](upstream-audit-20261125/review-batch-10.md) |
| `backend/internal/handler/admin/account_opencode_go_usage.go` | 一致。仅 service 与 response import 路径不同 | [`36e4bb59b`](upstream-audit-20261125/review-batch-10.md) |
| `backend/internal/handler/admin/grok_media_eligibility_handler.go` | 一致。查询和设置均有管理路由，OAuth 账号筛选和 DTO 与 W 一致 | [`36e4bb59b`](upstream-audit-20261125/review-batch-10.md) |
| `backend/internal/service/openai_responses_ingress_compat.go` | 补齐调用。兼容转换函数仅有 import 差异 | [`36e4bb59b`](upstream-audit-20261125/review-batch-10.md) |
| `backend/internal/service/ratelimit_service_ollama_429.go` | 一致。限流识别与 probe 调度正文一致，Wire 注入 scheduler，429 分支调用 | [`36e4bb59b`](upstream-audit-20261125/review-batch-10.md) |
| `backend/internal/repository/account_repo_opencode_go_usage.go` | 一致。仓储接口、分组锁、快照更新及自动刷新设置实现与 W 一致，服务依赖与后台筛选调用已检查 | [`36e4bb59b`](upstream-audit-20261125/review-batch-10.md) |
| `backend/internal/service/grok_team_rate_limit.go` | 本地适配。L 把团队模型限流与模型配额条件合并为同一个调度谓词 | [`36e4bb59b`](upstream-audit-20261125/review-batch-10.md) |
| `backend/internal/service/openai_gateway_ollama_cloud_cc_reasoning.go` | 拆文件等价。账户条件及 usage extra 判断移至 ollama_cloud_raw_chat_completions_account.go | [`36e4bb59b`](upstream-audit-20261125/review-batch-10.md) |
| `backend/internal/service/openai_ws_execution_scope.go` | 本地扩展。增加本地 header 名常量；HTTP 与 WebSocket 均构建执行作用域，preemption 入口解析 lane | [`36e4bb59b`](upstream-audit-20261125/review-batch-10.md) |

## 5. 已知风险与技术债

| 项 | 状态 |
| --- | --- |
| F5/F7 交付溯源 | `f6f767e46` 已审计 135 条交付记录（F5 97、F7 38），去重为 127 个路径。原 46 文件抽查保留为首批记录。逐路径结论见 [追溯总表](upstream-audit-20261125/trace-report.csv)。 |
| `validate_plugins.go` 与插件出站路由 | 配置校验为 L 拆文件实现，W 对应规则在 `config.go`。已复核加载入口、默认值、边界和错误顺序，配置专项 7/7 通过。账号级插件和代理沿用本次选中账号，凭据父账号仅提供授权，分叉依据见 `b2adee5b8` 和[逐项记录](upstream-audit-20261125/task8-trace-01.csv)。 |
| `custom_admin_key_scope.go` 缺 82 行 | ✅ 已关闭（2026-11-26）：`ScopedAdminCodexCandidates` / `scopedCodexIdentityPredicates` / `scopedAdminBindGroups` 已随「跨组导入收口」补齐，`BindGroups` 在受限身份下改走差分绑定 |
| `custom_admin_key_openai.go` 缺 32 行 — 2026-11-30 已修 | 原记「路由未注册，属能力缺失非泄露」有误：路由已注册且受限密钥可越权访问配额/用量。已按 W 补齐范围复查与 `scopedQuotaDTO`（65f357c6c） |
| ✅ **已关闭**：UsageLog 缺 3 个 W 字段 | 曾为观测性缺口（非安全）。W `service.UsageLog` 有 `NativeCompactionV2 bool`、`UpstreamRequestID *string`（内存字段，不入 ent schema）；W `dto.AdminUsageLog` 有 `UpstreamReasoningEffort *string`（由 `adminUpstreamReasoningEffort(l)` 派生）。已于 `6b0548601` 随迁移 276/277 与四条 INSERT 路径补齐，全权管理员与受限密钥均可按 W 语义看到对应字段（受限密钥经显式 allowlist） |
| F5/F7 端到端验证 | ✅ 仅 mock 上游端到端。`6a2b838fb` 在一次性 PostgreSQL 18 和 Redis 8 中通过。运行中后端 SHA256 `70c367384571842025954b5c4bdaec17af9125fe03ac6efe62ad7ecd525fadc8`。`run.ps1 Start` 正常登录和 step-up 通过，`run.ps1 Check` 输出 `PASS`。签名插件进入健康状态，实际网关调用一次并成功卸载。推荐邀请一次，余额重置一次，成功幂等记录一条。证据在本地 `.bin/p7-handoff/evidence/task8-runtime/`。 |
| 测试与门禁修复（2026-11-29，`344d13b29`） | 均为测试代码或门禁问题，产品行为未变：① `cmd/server/wire_gen_test.go` 调 `provideCleanup` 少 3 个参数，`cmd/server` 测试包无法编译；② `TestOpenAIModelPricingSyncForwardAndSettlement` 给只接受 low 及以上的 gpt-6.1-sol 发 `none`；③ `TestOpenAIResponsesWS_GPT61MappedEffortNoneRejectedBeforeUpstreamFrame` 的辅助函数未实现 `firstTurnCloseExpected`；④ `gateway_accept_encoding_test.go` 自赋值（vet）；⑤ 前端 9 个模块化门禁 spec 用系统路径分隔符比较，Windows 下必然失败；⑥ `client.spec.ts` 的 401 用例向本机发真实刷新请求；⑦ F6 密钥面板运行时拼接文案键前缀，静态覆盖门禁无法识别，改为完整键；⑧ F7 `OpenAIReferralCell.vue` 的动态文案键未登记审计清单 |
| 前端 `lint:check` 依赖未声明 — 2026-11-30 已修 | `package.json` 已声明 `vue-eslint-parser` 10.4.1；`corepack pnpm@11.17.0 run lint:check` 不需 `NODE_PATH` 即通过 |
| `TestCancelledPaymentRecoveryUsesOrderDeadline` 偶发失败 — 2026-11-30 已修 | 原因是首单 out_trade_no 由时间戳生成，与恢复单同 tick 撞号（原记「固定 `racing-payment` 单号」有误）。已给首单固定单号（b57474af9），后端全量单测通过 |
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


## 2026-12-03 至 12-04 上游增量

上次移植基线 `328db26f4`，本轮上游 `874e1b337`，本地起点 `75b7ff953`。按第一父链核对 113 项，包括 108 个 PR 和 5 个发布、赞助说明或撤回提交。用户指定的目标分支 `main` 在 `707086809` 集成了代码与回归测试。

105 个 PR 已移植到 `main`。#9201 的 x/image 升级已在 `a3cca7f6a` 生效。#7672 被上游撤回，本轮净差异为零。#9085 后续已落在本地提交 `ce9e6679e`，离线定向回归通过。逐项 SHA 和上游净补丁摘要见[本轮台账](../diagnostics/upstream-sync-20261203/UPSTREAM_PRS.json)。

| 验证 | 实际结果 |
| --- | --- |
| Linux/amd64 Go 1.26.11，`GOMAXPROCS=4 GOFLAGS='-p=3 -count=1' make test-unit` | `c08ba25d9` 后端全量 unit 和 MCP OAuth 互操作测试通过，退出 0。该提交与本地合入点的 backend、frontend 目录一致。 |
| `pnpm exec vitest run --maxWorkers=4 --minWorkers=1` | 587 个文件、4,056 项测试全部通过。 |
| `pnpm run typecheck`、`go generate ./cmd/server` | 前端类型检查通过。Wire 生成后文件零差异。 |
| Windows 原生 Go 1.26.11 | 6 个环境相关失败在移植前的 `75b7ff953` 上逐项复现，涉及 `sh`、POSIX 0600 文件权限和 1,600 个回环连接。 |

### 本地 main 后续复核

`9330555b4` 补齐 #9241 的 Responses HTTP 压缩触发器归一化调用。`205bcf5f4` 的转发回归覆盖重复触发器并断言只保留末尾一项，四个转发用例通过。

`b35379c0a` 补齐 #9191 的 Grok WebSearch 和 XSearch 选中账号后的审核，审核在获取并发槽之前执行。`go test -tags=unit ./internal/transport/http/handler -run 'Moderation|XSearch|WebSearch' -count=1` 通过。

#9232 的名称和主机/IP 搜索通过 SQL mock 测试及 11 项前端测试，独立 PostgreSQL 与 Redis 容器中的数据库集成测试通过（2.821s）。#9211 的 GitHub Actions dry-run 仍待验证。

干净工作树 `a3455f210` 在 Linux 容器运行 `go test -tags=unit ./...`，退出码 0。#9211 的本地 dry-run 计划阶段已验证全量与 simple 目标矩阵，GitHub Actions 完整构建仍待验证。

`46a2f8513` 对齐 #9012 的两处 SSE 工具名恢复写入及字符串处理函数。`go test -tags=unit ./internal/application/service -run 'ToolName|ToolRewrite' -count=1` 通过（0.120s）。

`56083e23c` 补齐冻结上游其余五处 Anthropic SSE 字符串恢复调用，合计七处。Anthropic 流式及工具名恢复定向测试通过（0.169s）。`57c5f6e3a` 补齐字符串与字节输出一致性用例及其测试桩，对应回归通过（0.160s）。

`dcb14a432` 补齐 Anthropic SSE 跳过 JSON 解码的上游优化（`1546c0c18`）。本地 composite 模型名回显仍触发解码。补入上游两项回归，验证解码条件、原始 delta 和终态。`go test -tags=unit ./internal/application/service -run 'SSEEventNeedsJSONParse|HandleStreamingResponse|ToolName|Composite' -count=1` 退出码 0（0.264s）。

独立工作树 `98cd58cc4` 上的 Linux 后端 `go test -tags=unit ./...` 退出码 0，包含 SSE 改动。前端在当前工作区运行，`pnpm --dir frontend run test:run` 通过 587 个文件、4,056 项测试，`typecheck` 与 `lint:check` 均退出 0。

干净工作树 `83838eabd` 的前端全量 587 文件、4,056 测试和类型检查通过，ESLint 报三处 `max-lines`。将工作区已有的六文件拆分应用到独立工作树后，风控页面 14 项测试、类型检查和 ESLint 均通过。拆分纳入本地提交 `aed68d70f`，已逐项比对中英文文案和七个函数体。

本地 `main` 当前 `3c8f193b4`：干净 detached worktree 中后端 `go test -tags=unit ./...` 通过；前端同一提交 `vitest run --maxWorkers=4 --minWorkers=1 --silent` 通过 587 文件 / 4,056 测试，`pnpm run typecheck` 与 `pnpm run lint:check` 退出 0。

本地 #9211 Docker dry-run：冻结提交 `0b7a994bf` 前端构建成功（273 资源），5 个 OS/架构二进制交叉编译成功；5 个发布归档 provenance/checksum 通过，Docker Buildx 的 linux/amd64 和 linux/arm64 OCI 输出成功。该复现未执行 GitHub Actions / GoReleaser action，也未签名发布。

当前代码提交 `53be61e70` 的 Docker release dry-run 本地复现：前端产物 273 个文件；Go 1.26.11 编译 linux/amd64、linux/arm64、windows/amd64、darwin/amd64、darwin/arm64 五目标成功；5 个归档通过 SHA256 与 commit/version provenance 校验，Linux image context 验证通过；Buildx 两个 Linux OCI 输出成功且未推送。GitHub Actions / GoReleaser action、签名上传和实际 Release 未运行。

GoReleaser 2.20.4 在 Docker 内验证 `53be61e70`。Linux amd64 的 snapshot 实际完成构建、打包、`collect` 和 `verify --simple`。发布阶段 snapshot 读取五份已验证的归档并生成五条 SHA256 校验记录。`goreleaser check` 因上游已有归档字段被弃用而退出 2，实际 snapshot 退出 0。GitHub Actions 运行待验证。

`eb7533f43` 将 Grok WebSearch 和 XSearch 共用入口的选中账号审核接到 #9191 原有的专用错误响应。专用函数放在本地搜索 handler，函数体与冻结上游一致。Docker 内 `go test -tags=unit ./internal/transport/http/handler -run 'Moderation|XSearch|WebSearch|SecurityAudit' -count=1` 通过（0.098s）。

#9191 的 Grok WebSearch/XSearch 账号级审核已通过 Docker 定向回归；新增测试锁定冻结上游拒绝响应 JSON 的 type/message 与 HTTP 403，`go test -tags=unit ./internal/transport/http/handler -run 'TestWebSearchSecurityAuditError_UpstreamJSON|TestAccountModerationGate' -count=1` 通过（0.205s）。

Docker 干净工作树 `5bd25b6f6` 的后端 `go test -tags=unit ./...` 退出码 0；覆盖 #9191 WebSearch/XSearch 专用拒绝 JSON 测试。前端源码自 `3c8f193b4` 起到该提交无差异；该前端快照的 587 文件/4,056 项全量测试、类型检查、lint 均通过。

GoReleaser 2.20.4 Docker snapshot 于当前 `efcc95163` 对 5 个平台均构建/打包成功；release helper 对归档 checksum/provenance 校验通过并生成 contexts。一次末尾文件清单命令仅因 BusyBox 不支持 `find -printf` 失败，独立 verify/contexts 重跑退出 0。实际 GitHub Actions、签名上传和正式发布未执行。

本地 `main` 提交 `dcc475533` 的干净源码快照在 `golang:1.26.11-bookworm` Docker 容器内执行 `go test -tags=unit ./...`，整仓退出码 0。`ent/schema` 3.151s、`application/service` 301.045s、`infrastructure/repository` 15.207s、`transport/http/handler` 71.595s、`transport/http/server/routes` 7.483s。本次快照不含原工作区的未提交文件。GitHub Release 工作流的 dry-run 仍待远端验证。


## 2026-12-04 暂不支持的上游差异

按本次用户决定，下列事项暂不纳入支持范围。核对基线为本地 `24c1fbf15` 和 Wei-Shaw 上游冻结提交 `874e1b337`。

| 项目 | 暂不支持的范围 |
| --- | --- |
| 渠道监控 V2 | V2 的管理端与用户端接口及页面，包括维度筛选、快照、矩阵、错误统计和用户排行。本地现有渠道监控继续使用。 |
| Grok 语音网关入口 | 上游的 `/tts`、`/stt`、`/custom-voices` 系列接口和 `GET /realtime` WebSocket 入口。 |
| 视频 API 兼容路径 | `POST /videos` 创建别名，以及 `/videos/generations/:request_id`、`/videos/edits/:request_id`、`/videos/extensions/:request_id` 的状态查询与各自的 `/content` 下载别名。本地仍提供 `/videos/:request_id` 及其 `/content` 入口。 |
| 管理员批量查询账号用量 | `POST /admin/accounts/usage/batch`。 |
| OpenAI OAuth 生图冷却设置 | 生图能力不可用时，通过独立管理端接口读取和设置冷却时长。 |
| 平台目录维护机制 | 开发时由后端平台登记及协议配置生成前端内置 JSON，并用测试检查前后端目录一致性。 |


## 2026-12-04 W #7679 与风控拦截证据

W #7679 的白名单能力已由本地提交 `dfee9622a`、`c588447b1` 接入。验收覆盖用户 ID 与多 API Key、配置刷新保留最近有效版本、HTTP 流式和非流式、WS 后续轮次、仅记录事件排除处罚统计。

风控详情通过 `GET /api/v1/admin/risk-control/logs?id=<id>` 读取对应的完整证据文本。列表返回 240 字符摘要。关键词和模型审核保存规则实际使用的文本，上游 cyber_policy 保存对应轮次提取的用户文本和拒绝原因，Prompt Guard 保存触发拦截的送审分块。证据文本保留敏感词与凭据样式的字符串。PostgreSQL TEXT 无法存储的 NUL 写作可见的 \u0000。历史数据保留原存储内容。

- Go 1.26.11 Docker 定向 `go test -tags=unit`，覆盖 securityaudit、application/service、infrastructure/repository、transport/http/handler 及 handler/admin，退出 0，五个包均输出 `ok`。
- 独立 PostgreSQL 18 容器中运行 Prompt Audit 事件原文持久化、拦截分块和写入失败回归，退出 0，输出 `PASS`。
- 风控页、Prompt 审计页及设置页 Vitest 16 文件、80 项通过。`pnpm --dir frontend run typecheck` 退出 0。
- Docker 直接运行 `tools/check-docs.sh` 时 Windows CRLF 使版本匹配失败。只读挂载 LF 版临时 go.mod 后重跑，输出 `Documentation checks passed.`。

## 2026-12-15 upstream sync in progress

Local start `9ef4a3ff1`, upstream range `874e1b337..b0d971761`. The first-parent interval contains 36 PRs and 5 other commits. This is a partial integration. The per-PR ledger is diagnostics/upstream-sync-20261215/UPSTREAM_PRS.json.

- First batch commit `3de6e5960` covers Go 1.27.5, opt-in upstream Gzip, GLM reasoning, MiniMax M4 billing, SSE panic recovery, JSON usage under an SSE content type, WebSocket HTTP bridge continuation, deployment timeout guidance and CLA comment filtering. The pinned Action SHA is retained.
- Docker Go 1.27.5, backend working directory, `go test -tags=unit -run 'Test.*(NonStreaming|Gzip|GZip|NormalizeGLM|MiniMaxM4|MinimaxM4|OpenAIStreamReaderRecoversPanic|HTTPBridge|HttpBridge)' ./internal/application/service ./internal/infrastructure/repository` passed. Service output was `ok 6.768s`, repository output was `ok (cached)`.
- Git Bash `bash tools/check-docs.sh` output was `Documentation checks passed.`.
- DOMPurify 3.5.1 and vue-i18n 11.4.25 already cover #9250 and #9269.
- Temporary worktrees outside the repository disappeared during execution. Only committed changes survived. Work resumed under .bin/upstream-20261215, with per-batch commits to preserve progress. Previously passing uncommitted work must be reconstructed and reverified.

### 2026-12-15 additional adaptation batches

- Commits `cf6ba5aad` through `dc516281c` adapt Antigravity Retry-After, balance notification deduplication, generic custom-key rejection, Grok context errors, Gemini pagination, Codex catalog format, CC Switch transport selection, server-side user usage sorting, responsive usage detail, mapped-model cooldown and custom relay tier handling. Focused logs are retained in the active worktree. Full regression and final integration remain pending.
- `52cb443e2` adds GPT-6.3 Astra normalization, dated snapshots, reasoning ceilings including Persistent mode, sampling cleanup, fallback/catalog pricing, long-context subscription exemptions, Codex metadata and frontend model options. Docker Go 1.27.5 `go test -mod=mod -tags=unit -run TestGPT63 ./internal/shared/openai ./internal/shared/apicompat ./internal/application/service ./internal/transport/http/handler` passed. Actual package output was `ok 0.009s`, `ok 0.011s`, `ok 5.263s`, and `ok 0.061s [no tests to run]`. The command does not cover handler tests without GPT63 in their names.
- Frontend GPT-6.3 configuration and whitelist checks passed with 3 files and 46 tests. `pnpm --dir frontend run typecheck` had exposed the prior tier UI's invalid `form.platform` reference in EditAccountDialog.vue. It now reads `account.platform`, and rerunning typecheck produced no TypeScript errors.
- Reasoning-only completion focused service tests passed with `ok 5.182s`. WebSocket window/delegation changes are under validation. The final target branch has not received these batches and nothing has been pushed.

### 2026-12-15 continued verification

- `4a5310947` covers reasoning-only empty completion handling. `a1d7a9f5b` covers delegated WebSocket window transitions and retry budget diagnostics. Docker focused service tests returned `ok 4.855s`, handler tests returned `ok 0.063s`. The local ordinary OAuth metadata boundary is retained: client window identity controls local replay state and is omitted from the outbound metadata projection.
- `02536075b` handles long capacity retry hints and removes capacity-only delay fields before forwarding errors. Focused service tests returned `ok 0.223s`.
- `132ad1281` exposes zstd overrides. The local default remains enabled for ordinary OAuth accounts, its canonical extra key takes precedence, and the upstream key is accepted for imported settings. Focused service tests returned `ok 0.136s`. Account create/edit Vitest returned `2 files, 121 tests passed`.
- `d9d44abe7` permits verified successful payments to recover expired/cancelled orders without a time limit, preserves amount/provider checks and idempotent fulfillment, and keeps uncertain expiry queries pending for up to one hour. Focused service tests returned `ok 0.453s`. Checkout admission retains its bounded unpaid-order reservation period.
- `f89c8760e` adds independent 5h/7d automatic-reset triggers, configuration refresh checks and scheduler projection fields. Focused service/repository tests returned `ok 0.195s` and `ok 0.078s`. Account editor Vitest returned `80 tests passed`. Typecheck finished without TypeScript errors.
- `7a70f607b` isolates proxy circuit state by account and proxy while retaining local atomic snapshots and stale-observation protection. It adds a bounded 5-second diagnosis cache with singleflight and route-aware keys. `03bb72597` restores prior model reasoning normalization exposed by broader tests. Combined regression tests returned `ok 5.658s`. Shared OpenAI and protocol tests returned `ok 0.010s` and `ok 0.116s`.
- The first broad run failed in shared default-model ordering, JSON replacement-character representation and earlier-model reasoning normalization. These have focused passing reruns. The full service suite must still be rerun against the final tree. Handler suite output was `ok 68.329s`.
- Frontend lint finished without ESLint errors, and Git Bash documentation validation returned `Documentation checks passed.`. Final validation is still required after remaining changes.

### 2026-12-15 Image and Gemini validation

- `35e75a9c2` adapts #9253, preserving the fork's App Images default. Docker `go test -mod=mod -tags=unit -run TestGPTImage26 ./internal/application/service` returned `ok 0.067s` (`backend/verify-images-final.log`).
- `30e85fb20` adapts #9278. Docker `go test -mod=mod -tags=unit -run TestGemini\|TestGPTImage26\|TestAnthropicEventToResponses_AppendTextAnnotations ./internal/shared/apicompat ./internal/application/service ./internal/transport/http/handler ./internal/infrastructure/repository` returned `ok 0.018s`, `ok 14.390s`, `ok 0.069s`, `ok 1.795s` (`backend/verify-gemini5.log`). Earlier PDF-only regression failed because text documents were classified as media. The converter now preserves their text in the function response.
- Added the actual HTTP Responses handler regression. `go test -mod=mod -tags=unit -run TestGatewayHandlerResponses_RoutesGeminiGroupNativelyWithPreviousResponseID ./internal/transport/http/handler` returned `ok 0.039s` (`backend/verify-gemini-handler.log`).
- #7114 and #9274 remain in adaptation. No final integration or push has occurred.

### 2026-12-16 上游 v0.2.29 集成复验

范围为 `874e1b337..b0d971761`，207 个提交、409 个文件。36 个合并 PR 中有 6 个分支明确标注 feat 或 feature。另有 5 个主线提交，CLA 评论过滤已移植，两个赞助条目本地均不存在，版本文件按上游最终值同步。未创建发布标签。按本地分层适配，不将上游旧目录覆盖到现有代码。

- #7114 和 #9274 从 `ffd5a9518` 继续适配。处理 Ollama Cloud 双模式账号、分组候选、上下文归属、HTTP 与 WebSocket 续话、跨组计费归属、按平台限制、额度监控与数据库迁移 389、390。保留本地 Multimodal、监控原生协议与显式渠道定价。原始 PENDING_HUNKS.json 记录首次应用时的冲突，不能作为验收状态。
- 前端第一批提交 `28be79f39`。完整复验在 frontend 执行 `vue-tsc --noEmit`、`eslint .`、`vitest run`、`vite build`，退出码均为 0。602 个文件、4213 项测试通过，ESLint 报告 1 项未使用导入警告。构建输出 `built in 1m 14s`。
- 后端使用 Docker Go 1.27.5，工作目录 backend。`go test -mod=mod -tags=unit ./...` 通过 80 个包，其中 service 371.732s，handler 71.346s，routes 7.559s，repository 15.061s。随后更新预检和媒体平台判断，定向复验 service 6.150s，handler 0.593s，routes 0.400s。`go build -mod=mod -o /tmp/sub2api ./cmd/server` 退出码 0。
- 未执行线上供应商请求、生产数据库迁移或发布。单元测试结果不代表所有上游运行环境均已验收。

最终代码提交 `13bb974d5`。最后一轮 `go test -mod=mod -tags=unit ./...` 退出码 0，80 个包通过，service 304.363s、handler 71.074s、routes 7.714s、repository 15.105s。隔离 PostgreSQL 17 最小表结构连续执行迁移 389 和 390 两次，旧行保留，新增平台可写，查询结果 `providers=2, remaining=7`。前端未使用导入已清理，单文件 ESLint 退出码 0，`vitest run useModelWhitelist.spec.ts` 返回 19 passed。Git Bash `bash tools/check-docs.sh` 返回 `Documentation checks passed.`。本地集成目标为 main，未推送。

### API Key 新建分组主动状态

新建弹窗通过登录接口 `GET /api/v1/channel-monitors/group-active` 读取可绑定分组近七天主动历史。按分组 ID 合并，每个时间桶取各主动探针最新样本中最差的状态。选择前后复用同一份数据，不加载被动统计。前端 keys 和 channel-monitor-user 的 Vitest 结果为 21 files、170 passed，vue-tsc 和 ESLint 退出码为 0。后端 GroupActive、ChannelMonitor、APIContract 定向测试覆盖 service、handler、routes 和 server，均通过。鉴权与关闭开关用例单独通过。未实测浏览器及线上探测。

## 双上游同步 2026-12-18

- 集成分支 `sync/dual-upstream-20261218`，冻结 W `bbdd6de93857a7c3c1a678488f9a963ba4406896` 和 N `bf5be384a8fe050be86a554b4c9f37468a96f8cc`。
- 来源普通提交 W 57、N 973，共同项 57 已关联，语义覆盖仍待逐条核验。
- 代码检查点 `f5048739ef` 已在本地集成分支提交，覆盖媒体工坊、视频、网关、通知、区域资源、pgx 和站间迁移等改动。
- `make test-backend` 返回 0 issues，unit 和隔离 integration 全量通过。前端全量 612 文件、4301 项通过，make test-frontend 343 项通过。生产镜像构建成功，未部署。
- 迁移 391–395 将隔离库已应用记录从 363 增至 368，重复初始化和旧版初始化均未更改原记录。混合版本仓储读写和迁移失败回退已复验通过，详见 mixed-2.log。N #266 后台时间轮已移植到 14ed56c96b，普通测试、lint、unit 及隔离集成测试通过。来源语义核验仍在进行。
- 详见[本轮验收记录](../diagnostics/dual-upstream-20261218/README.md)。未合入 main，未推送。
- 2026-12-19 复验 `9282fd4301`，新增 396–399 及首轮 WebSocket 预留释放。后端普通、lint、串行 unit、隔离 integration、前端 4302 项和生产构建通过。混合驱动演练覆盖 372 条迁移。仍在 7/8。

- 方舟媒体协议已在 672a61f66b 适配，350af6d1f4 拆分响应处理。与冻结 N 对比 mediaprotocol 包无差异，网关仍保留本地路由。方舟专项四包通过，完整协议边界和历史差异继续核验。 后端常规测试、lint、隔离集成、生成检查及镜像构建通过。单测记录对应拆分前的 672a61f66b。
- 至 2f3fcaf032，已补计费持久化确认、管理员分组范围复核、计数接口响应上限、迁移 400 自动重置游标扫描、日志去重缓存上限和方舟余额预留后的任务访问。各项专项通过，新增迁移仍待混合版本复验。
- 迁移 400 的混合版本复验已通过，373 条迁移，失败 DDL 未留回执。8074498550 补齐 Gemini 缓存删除和更新共享租约，handler 专项通过。
- e8c35c19e9 增加 Gemini 显式缓存和存储计费开关、按 Key 并发容量控制。e24d8bb024 统一利润检查、估价和 WebSocket 每轮倍率快照。增量专项通过，最终全量回归待执行。
- 2781de4126 通过根目录后端及前端测试、unit、隔离 integration、前端构建和生产镜像构建。108 个历史 PR 两套补丁摘要均匹配，来源证据见[交叉核对](../diagnostics/dual-upstream-20261218/inventory/README.md)。仍需完成能力核验及本地合入。
- b000cdfbb1 已含连接池、账号页用量缓存、分组模型目录和 Astra 计价适配。根目录前后端检查及前端生产构建通过。仍在第 7 阶段，未合入 main。
- b000cdfbb1 的全量 unit、隔离 integration 和本地生产镜像构建均退出 0。详见本轮验收记录第 7 节。上游语义复核与目标分支合入尚未结束。
- N 的 973 项普通提交已逐条定位引入点。54 项直接映射、57 项共享 W、14 项关联合并证据、167 项关联历史 PR。其余 335 项属于早期 W 历史，346 项需核实 N 变更。归属不代表功能验收，见[引入记录](../diagnostics/dual-upstream-20261218/inventory/README.md)。
- 至 ec4c4d15c4，新关联 24 条来源，含监控权限、归档、价格目录、TCP 探测和流式缓冲限制。N 仍有 322 条及历史 W 335 条待核对。前端检查通过，后端 lint 的类型断言已修正，待复验。
- ec4c4d15c4 的根目录后端回归退出 0，lint 为 0 issues。a9f33f6413 补齐上游 #256 中回退分组与请求头模板一致性，专项通过。
- 至 4fc7289c0c，核对会话租约、复合组、断连、图片余额错误和 Claude 重置等 22 项来源。专项通过，完整检查仍在进行。
- 4fc7289c0c 根目录前后端检查及前端生产构建通过。fe4a418bde 补齐缓存写入用量分摊，ddc77a93d4 处理 OAuth 图片取消和工作区停用。支付隔离回归 22 项通过，10 对历史补丁逐字节匹配。
- 8ac204b963 之前补齐工具参数校验、缓存 TTL 增量和工具级 403 分类，本次增加独立的同工作区联动停用开关。新增 8 条来源映射，仍待核对 N 284 条和历史 W 183 条。
- 至 bba4e9b14b，补齐调度倍率、余额预留、提现、账号紧凑投影、Ultrafast。0616f88253 的全量 unit 通过，后续提交另验。来源台账新增 15 项，历史 W 180 项与 N 273 项待核对。
- 至 2a4aeddd85，已补 Gemini 有效期计费及 Ollama Cloud 可选冷却。平台配额保存载荷 18 项测试通过，未在运行实例写入。
- 至 d7c9064824，新增管理员创建普通用户的可选默认配额、七天成本缓存及迁移 401。混合版本三阶段通过，隔离库 374 条迁移。历史 W 180 项、N 261 项仍待核对。
- d7c9064824 前后端检查及前端构建通过。核实 19 个上游审查记录补丁和 1 个空补丁，不作为功能通过证据。仍有 421 条未映射。

### 2026-12-20 双上游核对

- b370d920b7 后端常规测试和 lint 通过，前端 350 项通过，生产构建 52.30 秒。1384db6a05 新增请求体索引通过服务及接口专项。
- 0c5dcfd44a 后端全量 unit 和前端 4422 项通过。57 条 W 与 973 条 N 的来源归属均已登记，664 条处置记录的净差异摘要全部匹配。4283f086a4 常规后端和隔离集成通过，374 条迁移同库重跑摘要一致，前端全量 4461 项通过。已关联条目的能力状态另见[本轮台账](../diagnostics/dual-upstream-20261218/RESOLUTIONS.json)。未合入 main，未推送。

### 2026-12-20 本地 main 合入记录

- 已将 sync/dual-upstream-20261218 快进合入本地 main，源码提交 f26b05f8757fc20ff1c9b78003cd3f36d75807bb，基线 c0c7121fcda033db5e46a84cc825c13395de5aa7。未推送、发布或部署。
- 通过后端常规与全量 unit、隔离 integration、前端 642 文件 4466 项、生产构建、374 条迁移重跑及混合版本回退。详细命令和日志见[验收记录](../diagnostics/dual-upstream-20261218/README.md)。
- 仍保留独立的能力审查标记。来源关联未清项为 0，不将所有历史适配计为已通过逐项能力验收。国产模型人民币价卡按 N 默认开启，包括未显式配置的旧实例。可用 cn_model_cny_pricing_enabled 关闭，显式渠道价格保留原单位。

### 2026-12-20 双上游合入后的复验

本地 main 从 f26b05f875 继续至 0c0f216cdf。补齐 Compact 回退保护、Claude 图片声明、Codex 指令整理、OAuth 条件写、401 重试次数共享与查询取消隔离、计数错误传播、月度归档边界及可选支付恢复期限。57 条 W 与 973 条 N 已定位，664 条处置记录通过摘要和祖先校验，611 条仍待语义复核。详见[验收记录](../diagnostics/dual-upstream-20261218/README.md)。未推送。

96d091100d 补 OAuth 临时错误分类、计数请求提前停止与凭证响应脱敏。专项 414 项通过，另以隔离 Redis 补验跨节点限流通过。真实外部账号未测。

26c57c39d4、22e2ce0a11、c6c6cc672d 已合入本地 main。请求头变量、取消传播、长对话续接和两种独立搜索预留已复验。另核实三笔 W 小改动。605 条来源处置仍在审查，见[本轮清单](../diagnostics/dual-upstream-20261218/README.md)。

71a3953ea3 增加断连后异步结算预留及媒体查询回归。入口和配置专项 15 项通过，详见[在途预留验证](../diagnostics/dual-upstream-20261218/inflight-proof.md)。

dcafa257b3、7c7700b1e3、03afe4d6ac 已提交到本地 main。修复混用 TTL 时长预留过早失效、未定价备用金额遗漏、用量清理筛选与密钥页面延迟提示。额度、用量及余额预留共闭合八笔来源，剩余 597 条审查中。

ca92c75059、3e87e65643 已在本地 main。扩展旧调度器快照更新和槽位释放验证，收紧 Cline 补充查询主机条件。闭合 22 条 W 来源，剩余 575 条审查中。见[调度与模型复验](../diagnostics/dual-upstream-20261218/scheduler-model-proof.md)。

9b65636bb6、2ded1c9785、bfe86823a2 已在本地 main。补齐用量清理未知计费类型、推理强度全链路回归和非流式断连结算。W 最后一批 25 条已复核，N 仍有 550 条待审查，见[验收记录](../diagnostics/dual-upstream-20261218/README.md)。

827e57c998、82e45a8b98、4136a738cc、fa06c514c7 增补缓存用量、模型广场、缓冲重建与 Anthropic 观测核对。按冻结净差异关闭 37 条 N 记录，剩余 513 条继续审查。

48ad475c2e 补原生/兼容 Anthropic 响应观测及 CN 实际端点诊断，定向 service/handler 100 个测试通过。为七条已映射 N 记录补充端到端观测证据，仍有 513 条待审查。

4b78e4d2fc 修复 Bedrock 内容过滤的响应码。15 项源新增回归全部通过，Bedrock 专项 81 PASS。N 剩余 512 条待复核。

5c96ee4d2 的渠道级 Bedrock 布尔开关已复验，前端 27 项通过。N 仍有 511 条待审查。

a9b7b2befa 补充套餐授权、计价和推理映射回归，12 条 N 来源复验通过，剩余 499 条待审查。见[档位验收](../diagnostics/dual-upstream-20261218/tier-final-proof.md)。

98d46eb85f、e60c37d535、395a19e3cd、9039a56fca 已在本地 main。补管理密钥权限校验和 Kimi 月度额度，复验分组事务、DeepSeek 模型发现与免费 Fast 分时结算。新增关闭 7 条来源，N 余 492 条待核。

9285baeab4、debf7fa802 修正 DeepSeek 高峰价统计，新增按北京时间配置低谷日期，统一广场展示与计价。见[八条来源复验](../diagnostics/dual-upstream-20261218/cn-final-proof.md)，N 余 484 条待审查。

### 2026-12-21 网关与迁移复核

本地 main 到 4f6157b961。本批复核 36 条，34 条适配，保留显式 none 计价与 Fable 提前恢复开关两项差异。N 还剩 448 条 adaptation-under-review。证据见 [网关](../diagnostics/dual-upstream-20261218/gateway-245-proof.md)、[工具 schema](../diagnostics/dual-upstream-20261218/schema-final-proof.md)、[推理倍率](../diagnostics/dual-upstream-20261218/effort-price-proof.md)、[兑换](../diagnostics/dual-upstream-20261218/redemption-proof.md)、[站点迁移](../diagnostics/dual-upstream-20261218/site-final-proof.md) 和上文 Fable 日志。

aab4b1af66 生产镜像构建成功。make-test-backend-246 和 integration-full-249 发现旧 WS 回归允许重复续接 ID。4f6157b961 将合法重试和重复字段拒绝放在同一会话依次断言，go test -tags=unit ./internal/application/service -run PreviousResponseNotFoundRecovery -count=3 -v 通过，0.098s。全量复测另记。

### 2026-12-21 流式用量、启动和分组限速

本地 main 到 a96cf67a7c，新增 22 条适配，N 待复核 426 条。查阅 [路由与流式回归](../diagnostics/dual-upstream-20261218/routing-next-proof.md)、[价格与限速](../diagnostics/dual-upstream-20261218/pricing-next-proof.md)。已核验 664 条摘要和祖先，W 测试引用 189 条。仅按测试名统计的差异为 249 文件 499 项，用于定位后续复核。

前端 make test-frontend 通过，关键测试 350 passed，pnpm run build 用时 1m 50s。首次全量测试的临时快照缺后端权限目录，见 verify-front-251.log。以 8d57c1dcf6 完整源码重跑 pnpm --dir frontend exec vitest run --maxWorkers=4，642 文件 4481 项通过，257.04s，见 full-front-255.log。

### 2026-12-21 订阅、媒体和协议复验

本地 main 到 e61fe1658f。本批从 426 条待审查记录降至 357 条，63 条适配，6 条保留本站范围。参见 [界面](../diagnostics/dual-upstream-20261218/ui-next-proof.md)、[订阅事务](../diagnostics/dual-upstream-20261218/subscription-db-proof.md)、[数据库](../diagnostics/dual-upstream-20261218/db-next-proof.md)、[WS](../diagnostics/dual-upstream-20261218/ws-next-proof.md)、[定价](../diagnostics/dual-upstream-20261218/pricing-more-proof.md)、[媒体](../diagnostics/dual-upstream-20261218/ark-next-proof.md) 与 [工作流](../diagnostics/dual-upstream-20261218/workflow-next-proof.md)。

8d57c1dcf6 的 make test-backend 通过，0 issues.。899a8c205c 的单元和集成全量通过。front-264.log 首次未同步动态语言键清单，已由 8f4a847a52 修正。Docker Desktop 无响应，用户授权重启，263、265、266、267、268 日志均为中断记录，退出 125。重启后四个原有服务全部 healthy。codec-270 双模式已通过。中断前的测试结果不计作新代码验收。

### 2026-12-21 用量、Codex 和支付复验

a92386c3d2 的 make test-backend 退出 0，0 issues.。go test -tags=unit -p 1 ./... 退出 0，service 331.336s。go test -tags=integration -p 2 ./... 在仅限内部的网络上仓储通过 69.121s，TLS 测试因 DNS 失败。使用可出网的专用网络和独立 PostgreSQL、Redis 复跑，TLS 5.735s，仓储缓存命中，整体退出 0。见 make-test-backend-275、unit-276 和 integration-full-277、278。首次布局检查超限见 274，已将选项组装移入准备函数。

本轮 53 项复核，N 尚有 304 条待查。参见 [用量](../diagnostics/dual-upstream-20261218/usage-more-proof.md)、[Codex](../diagnostics/dual-upstream-20261218/ws-more-proof.md)、[支付](../diagnostics/dual-upstream-20261218/payment-more-proof.md)、[风控与窗口](../diagnostics/dual-upstream-20261218/policy-more-proof.md)、[前端](../diagnostics/dual-upstream-20261218/ui-next-proof.md)。61ae745e1e 前端全量 4487 passed。随后补充的压缩文案另有 82 项回归。

### 2026-12-21 模型协议、媒体工坊和重试

本地 main 到 f322db3ac1，本批按来源去重后复核 71 条，N 待复核 233 条。详见 [协议](../diagnostics/dual-upstream-20261218/protocol-more-proof.md)、[媒体工坊](../diagnostics/dual-upstream-20261218/studio-more-proof.md)、[监控](../diagnostics/dual-upstream-20261218/monitor-more-proof.md)、[Gemini](../diagnostics/dual-upstream-20261218/gemini-more-proof.md) 和 [容量重试](../diagnostics/dual-upstream-20261218/stream-more-proof.md)。重新比对 664 条摘要及本地祖先。上游单独出现的 456 个测试名用于排查，不能直接等同能力缺口。

43b745805f 前端 643 文件 4485 项通过，关键测试 350 项，构建用时 2m 2s。3cdfcc486a 的 Antigravity 两包 207 项通过。20ec99396f 的容量及 HTTP 408 定向测试 264 项通过。后续批量编辑和多分组修改另行复验。

### 2026-12-21 调度缓存与管理端复验

本地 main 到 25c67bba4b。新增 25 条复核，N 待复核 208 条。见 [调度和请求超时](../diagnostics/dual-upstream-20261218/scheduler-more-proof.md)、[管理权限及审核](../diagnostics/dual-upstream-20261218/admin-more-proof.md)。5220a37de0 全量 go test -tags=unit -p 1 ./... 退出 0，routes 8.237s。937c5e97f9 的网关专项通过 19 项。f322db3ac1 前端全量 643 文件 4489 项通过，后续 Exa 设置需复验。

## 2026-12-21 双上游专项复验

本地 main 到 0e1e659be9。N 待复核 150 条。见 [管理界面](../diagnostics/dual-upstream-20261218/ui-more-proof.md)、[CI](../diagnostics/dual-upstream-20261218/ci-more-proof.md)、[工作区](../diagnostics/dual-upstream-20261218/workspace-more-proof.md)、[探测](../diagnostics/dual-upstream-20261218/account-more-proof.md)、[向导](../diagnostics/dual-upstream-20261218/provider-more-proof.md)。前端全量 4494 项通过后发生页面卸载异常，8e100fc52f 修复后 KeysPage 30 项通过。后端全量在隐私筛选测试替身触发空指针，5e7c22aa17 修复后 legacy 和 advanced 均通过。全量复验尚未结束。

## 2026-12-21 调度、窗口计费与网关解析

本地 main 到 d91f347a11，N 还有 128 条待复核。新增 22 条处置，见 [调度](../diagnostics/dual-upstream-20261218/scheduler-more-proof.md)、[工作区](../diagnostics/dual-upstream-20261218/workspace-more-proof.md)、[网关解析](../diagnostics/dual-upstream-20261218/gateway-review-2.md)、[费用与用量](../diagnostics/dual-upstream-20261218/billing-review-2.md)、[构建](../diagnostics/dual-upstream-20261218/ci-more-proof.md)。9c8649745b 的 make test-frontend、构建及 Vitest 全量 644 文件 4498 项通过。ca396d46cd 的 go test -tags=unit -p 1 ./... 退出 0，make test-backend 在 lint 检出两处类型断言未检查，8c78283175 已修复。d91f347a11 后端全量与隔离集成仍待收取。

## 2026-12-22 协议与费用专项

本地 main 到 e2c5661d9a。N 待复核 70 条。相对 ee22ee109e 新增 58 条处置，其中保留本地策略的条目仍单列。证据见 [成本](../diagnostics/dual-upstream-20261218/cost-check.md)、[协议](../diagnostics/dual-upstream-20261218/protocol-check.md)、[补充协议](../diagnostics/dual-upstream-20261218/protocol-check-2.md)、[配额](../diagnostics/dual-upstream-20261218/quota-check.md)、[图片与流式](../diagnostics/dual-upstream-20261218/image-check.md)、[页面](../diagnostics/dual-upstream-20261218/ui-check-3.md)、[档位](../diagnostics/dual-upstream-20261218/tier-check-3.md)。d91f347a11 的 make test-backend 返回 0 issues，隔离集成 routes 8.088s。2340bb8cff 前端全量 644 文件 4517 项通过。后续全量复验仍在执行。

### 2026-12-22 双上游复核进度（0df4d83c14）

N 的 664 条记录中 565 条适配、18 条待复核。37 条本地策略、24 条版本保留、19 条审查记录及 1 条空补丁单列。模型广场、用量汇总、持久化结算和重试分类在合并前已经存在。此次补强快照隔离、批量扣费、重建中断恢复及跨协议重试。具体见 [计费](../diagnostics/dual-upstream-20261218/billing-last.md)、[网关](../diagnostics/dual-upstream-20261218/early-last.md)、[广场](../diagnostics/dual-upstream-20261218/plaza-last.md)、[管理与协议](../diagnostics/dual-upstream-20261218/late-final.md)。

- backend 下 go test -tags=unit -p 1 -count=1 -v ./internal/application/service ./internal/transport/http/handler 按工具重试、WS、额度和模型过滤，focus-375 两包通过，19.490s 和 14.282s。
- backend 下 go test -tags=integration -p 1 -count=1 -v ./internal/infrastructure/repository 按汇总、结算和分区索引筛选，integration-full-377 通过，14.720s。Gemini 跨实例缓存增量计费 integration-full-380 通过，4.724s。
- 前端 front-373 类型检查暴露 VueUse 无 cancel 方法，89b92a183d 已改为回调执行前检查卸载状态。全量验收仍在进行。

### 2026-12-22 双上游本地合入与复验

集成点 f26b05f875，后续本地 main 代码与测试到 30de0c3a5a。两个来源均已入账，待分类 0。W 有 56 项适配和 1 项保留版本。N 有 526 项适配，另有 37 条策略和 24 条版本差异、19 条审查记录及 1 条空补丁。57 条共享来源复用 W，不重复记新增。详见[交付记录](../diagnostics/dual-upstream-20261218/delivery.md)。

前端 644 文件、4523 项通过，后端 unit 与隔离集成退出 0。空库与升级均有 376 条迁移回执，故障回滚和旧进程读写通过。生成结果一致，生产镜像仅在本机构建。未推送、发布或部署。

30de0c3a5a 的 `make test-backend` 退出 0，service 184.039s、routes 7.959s、golangci-lint 0 issues。

## 2026-12-24 充值膨胀专项

本节独立于上游移植台账。实施计划见 [充值膨胀](plans/20261224-recharge-inflation.md)。

当前完成设计、奖池门槛替换、充值与兑换共用次数、随机比例、永久本金流水、后台调整审计与导出及用户端预览。活动 PostgreSQL 集成测试（并发、支付重试、跨期与回滚）、前端 426 项及完整 Go unit 已通过。make check-docs、make test-backend（0 issues.）、make test-frontend（375 项）和 Docker 源码构建均已通过。代码合入 sync/from-source-20261123 与 main，发布提交 68e1eeb798。主分支及标签 CI、安全扫描、镜像和 Release 全部 success，已发布 v0.2.30-dugongzi.4（Simple 预发布、linux/amd64 镜像）。正式镜像 digest、版本和独立环境 /ready HTTP 200 已核验，详见同目录计划的验收记录。保留全部历史上游决策。
