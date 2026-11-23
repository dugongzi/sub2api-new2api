# 源仓库直连同步计划（2026-11-23）

本文件是 `sync/from-source-20261123` 分支的作业单。目标是把**源仓库 Wei-Shaw/sub2api** 中存在、而本地缺失的功能，按批次移植到本地模块化结构。

本计划只覆盖「源有 · no2api 无 · 本地无」的直连移植项。经 no2api 中转过继的增量（GPT-6.2、Gemini 4、Exa、passthrough 过滤等）不在此文件，另走同步流程。

审查覆盖度、已审/未审分层与差异规模实测数字见 `UPSTREAM_DIFF_SCOPE_20261123.md`；本文件只负责移植作业，不宣称覆盖全集。

## 1. 冻结基准（不可改动）

```text
W = 328db26f450edbdf9f8d4344a3ea903ac6396842   Wei-Shaw/sub2api（源仓库，v0.2.24，2026-11-20）
N = 56cc05d2ff16e5d234dc708b3a85d311c90f0ee2   DR-lin-eng/sub2api-no2api（直接上游）
L = 708b2a21febff96174afb595f3c69c0dbb762c95   本地起点（main）
分支 = sync/from-source-20261123
```

校验命令与 2026-11-23 实测结果：

```powershell
git rev-parse --verify "328db26f450edbdf9f8d4344a3ea903ac6396842^{commit}"   # W
git rev-parse --verify "56cc05d2ff16e5d234dc708b3a85d311c90f0ee2^{commit}"   # N
git rev-parse --verify "708b2a21febff96174afb595f3c69c0dbb762c95^{commit}"   # L
git merge-base --is-ancestor W N; echo $LASTEXITCODE                        # 0（W 是 N 的祖先）
git rev-list --count "W..N"                                                 # 1242
git rev-list --count "N..W"                                                 # 0
git rev-list --count "L..N"                                                 # 387
```

## 2. 为什么不能整分支合并

```powershell
git merge-tree --write-tree --name-only L W   # 403 处冲突
git merge-tree --write-tree --name-only L N   # 12 处冲突
```

冲突根源是路径改造，不是语义分歧：

| 源 W | 本地 L |
| --- | --- |
| `backend/internal/service/` | `backend/internal/application/service/` |
| `backend/internal/handler/` | `backend/internal/transport/http/handler/` |
| `backend/internal/repository/` | `backend/internal/infrastructure/repository/` |
| `frontend/src/views/admin/GroupsView.vue` | `frontend/src/features/admin-groups/presentation/pages/GroupsPage.vue` + 拆分组件 |
| `frontend/src/api/admin/channels.ts` | `frontend/src/features/admin-channels/data/datasources/adminChannelsDatasource.ts` |

因此本计划采用**按功能移植 hunk**，不使用 `git merge` / `git cherry-pick` 整提交。

## 3. 现状证据（源有 · 本地无）

`git grep -l <符号> <rev> -- backend frontend/src` 命中文件数：

| 符号 | W | N | L |
| --- | ---: | ---: | ---: |
| `force_openai_fast` | 22 | 0 | 0 |
| `free_openai_fast` | 21 | 0 | 0 |
| `force_openai_ultrafast` | 23 | 0 | 0 |
| `ultrafast_multiplier` | 16 | 0 | 0 |
| `ReasoningEffortMultiplier` | 36 | 0 | 0 |
| `VertexUpstreamPriceMultiplier` | 9 | 0 | 0 |
| `gemini_cached_contents` | 8 | 0 | 0 |
| `channel_monitor_v2` | 13 | 0 | 0 |

> 注：上表为制定计划时的快照。批次 1 交付后 `force_openai_fast` / `free_openai_fast` 在本地已非 0；同日复测 `VertexUpstreamPriceMultiplier` W=6（非 9），差异原因未定位。最新口径见 `UPSTREAM_DIFF_SCOPE_20261123.md` 第 4 节。

本地相关现状（已核）：

- `backend/ent/schema/group.go` 无 `force_openai_fast` / `free_openai_fast` / `force_openai_ultrafast` 三个字段。
- `ChannelModelPricing` 已有 `FastMultiplier` / `FlexMultiplier`，缺 `UltrafastMultiplier`。
- `ModelPricing` 已有 `UltrafastCostMultiplier`（模型级默认 6x），缺渠道级覆盖字段。
- 本地无 `vertex_locations.go`；`vertex_service_account.go` 只有单区域 `%s-aiplatform.googleapis.com`，无 global / 多区域 host。
- 本地迁移最大号 **266**（`266_channel_pricing_tier_multipliers.sql`）。

## 4. 批次划分

### 批次 0（已落地）：档位只降不升计费

来源提交（W）：`75faedda9`（2026-08-23）引入「fast/priority 按上游响应实际档位只降不升计费」，
其后 `3a9070359`、`50ad6e2e5` 收窄 Codex OAuth 例外，`e6d191a83` 补 Ultrafast 档位排序。

本地缺失形态：无 `backend/internal/service/service_tier_billing.go` 的对应实现，
`openai_gateway_usage.go` 直接以 `result.Usage.ServiceTier` 覆盖请求档位，导致上游回传更高档位时会抬高账单。

处理方式：不新增独立文件，在 `openai_gateway_usage.go` 内联
`resolveOpenAIBillingServiceTier` 与 `openAIServiceTierCostRank`，复用已有的
`Result.ServiceTier`（请求档位）与 `Usage.ServiceTier`（上游档位），实现
「只降不升 + Codex OAuth/SetupToken 回传 default 例外」，降档时输出
`billing.service_tier_downgraded` 日志。

与 W 的已知差异：W 用独立字段 `UpstreamResponseServiceTier` 分离出站档位与观测档位；
本地这两个值已分别落在 `Result.ServiceTier` / `Usage.ServiceTier`，故不引入该字段。
请求档位未声明时两端都按基础价计费。

### 批次 1：分组强制 Fast / 免费 Fast

来源提交（W，2026-09-01 引入链）：

```text
aa679efe4 Add the group Fast migration
1cb28fd42 Regenerate Group persistence for Fast mode
7f5e915dd Expose group Fast in admin requests
9fba8ed43 Return group Fast in admin responses
a44a1019f Carry group Fast through auth snapshots
eebf4e3ff Add the free Fast migration
e7caedc22 Regenerate Group persistence for free Fast
636d6be69 Expose free Fast in admin requests
08d6c153b Return free Fast in admin responses
e619ca386 Carry free Fast through auth snapshots
```

> 注：`1e28ef594 feat(codex): pinned-accounts Codex model manifest` 也触及这些文件，但属独立功能（Codex 模型清单），不在本批次。

DDL（W 原样，需改号）：

```sql
ALTER TABLE groups ADD COLUMN IF NOT EXISTS force_openai_fast BOOLEAN NOT NULL DEFAULT FALSE;
ALTER TABLE groups ADD COLUMN IF NOT EXISTS free_openai_fast  BOOLEAN NOT NULL DEFAULT FALSE;
```

落地文件：

| 层 | 本地目标 |
| --- | --- |
| Ent schema | `backend/ent/schema/group.go` |
| 生成代码 | `cd backend && go generate ./ent`（不手改 `backend/ent/**`） |
| 迁移 | 新增 `267_group_force_openai_fast.sql`、`268_group_free_openai_fast.sql` |
| service | `backend/internal/application/service/group.go`、`admin_group.go`、`admin_service.go`、`api_key_auth_cache*.go` |
| repository | `backend/internal/infrastructure/repository/group_repo.go`、`api_key_repo.go` |
| transport | `backend/internal/transport/http/handler/admin/group_handler.go`、`handler/dto/{types,mappers}.go` |
| 前端 | `features/admin-groups/presentation/pages/GroupsPage.vue`、`GroupEditorCoreFields.vue`、`groupsReasoningEffort.ts` 同级新增 Fast/Free 开关；`data/dtos/adminGroupDtos.ts`；`core/i18n/locales/{zh,en}/admin/overview.ts` |

### 批次 2：分组强制 UltraFast

来源提交：`330198321`、`ad9eeedeb`（后者把互斥改成按模型门控，且 `gpt-6.1-sol` 计费由 2x 修正为 6x）。

DDL：`ALTER TABLE groups ADD COLUMN IF NOT EXISTS force_openai_ultrafast BOOLEAN NOT NULL DEFAULT FALSE;` → 本地 `269_group_force_openai_ultrafast.sql`。

关键语义（W 提交信息原文要点）：

- 仅对支持 Ultrafast 的模型（GPT-6 Astra、GPT-6.1 Sol）写 `service_tier=ultrafast`；其余模型在同时开启强制 Fast 时写 `priority`，否则跟随客户端。
- 优先级：Ultra Fast > Fast > 客户端。
- 门控与计费共用同一个模型判断函数，避免漂移。

落地文件：同批次 1，额外涉及 `openai_gateway_request_body.go`、`openai_gateway_forward.go`、`billing_service.go`、`billing_openai_ultrafast.go`。

**依赖批次 1**：`ad9eeedeb` 明确建立在 `force_openai_fast` 之上。

### 批次 3：渠道 UltraFast 定价倍率

来源提交：`b36cb244f fix(channels): support configurable Ultra Fast pricing`。

DDL（W 原样，需改号）：

```sql
ALTER TABLE channel_model_pricing ADD COLUMN IF NOT EXISTS ultrafast_multiplier NUMERIC(12,6);
-- 约束：ultrafast_multiplier IS NULL OR ultrafast_multiplier > 0
```

→ 本地 `270_channel_pricing_ultrafast_multiplier.sql`。

集成点（已核，这是移植的关键差异）：

- W：`configuredServiceTierMultiplier` 先取 `pricing.UltrafastMultiplierOverride`（渠道显式），再取 `pricing.UltrafastMultiplier`（模型默认）。
- 本地：只取 `pricing.UltrafastCostMultiplier`（模型默认 6x），无渠道覆盖。

因此本地需要新增渠道级字段并接到现有函数第一个判断位，而不是照抄 W 的结构。

落地文件：

| 层 | 本地目标 |
| --- | --- |
| DDL | `270_channel_pricing_ultrafast_multiplier.sql` |
| service 结构 | `application/service/channel.go`（`ChannelModelPricing` 加字段） |
| 解析 | `application/service/model_pricing_resolver.go`、`billing_service.go`（`configuredServiceTierMultiplier`） |
| repository | `infrastructure/repository/channel_repo_pricing.go`（SELECT/INSERT/UPDATE 三处列清单） |
| transport | `transport/http/handler/admin/channel_handler.go`（请求/响应 DTO，`gt=0` 校验） |
| 前端 | `features/admin-channels/presentation/widgets/PricingEntryCard.vue`、`adminChannelSignals.ts`、`channels` i18n |

**与本地冲突风险**：`PricingEntryCard.vue` 本地已改过（缓存 TTL + fast/flex 倍率），必须叠加而不是覆盖。

### 批次 4：Vertex 多区域端点按实际区域加价 10%

来源提交：`68071ddde feat(gemini): Vertex 多区域端点按实际请求区域加价 10%`（无迁移）。

W 新增 `vertex_locations.go`：`vertexModelLocations` 表、`isVertexMultiRegion`、`vertexAPIHost`、`vertexMultiRegionPriceMultiplier = 1.1`，并把倍数经 `ForwardResult.UpstreamPriceMultiplier` 传入计费。

本地现状：`vertex_service_account.go` 只有 `vertexDefaultLocation = "us-central1"` 与 `%s-aiplatform.googleapis.com`，无 global、无 us/eu 多区域、无加价。

落地文件：`application/service/vertex_locations.go`（新建）、`vertex_service_account.go`、`gateway_service.go`、`gateway_usage_billing.go`、`openai_gateway_usage.go`、`account_stats_pricing.go`、`gemini_chat_completions_compat_service.go`、`gemini_messages_compat_service.go`。

**风险**：改动触及计费聚合（`account_stats_pricing`）与用量记录，必须单独验证账单。

### 批次 5（待定）：推理强度倍率

来源提交：`8249ab37d`、`b8d52fad3`、`e47255715`、`eb2da3448`；迁移 `234_channel_max_reasoning_effort_multiplier.sql`、`239_channel_reasoning_effort_multipliers.sql`。

**未决**：本地已有 `MaxReasoningEffort`（组级上限）与 `groupsReasoningEffort.ts`，与 W 的渠道级倍率是否语义重叠尚未核对。开工前必须先读本地实现，再决定是叠加还是替代。

### 批次 6（独立立项，不在本分支）

- `gemini_cached_contents`（迁移 243–245）：涉及缓存生命周期、租约、按 Key/订阅预留，属新持久流程。
- `channel_monitor_v2`（迁移 194–206）：涉及被动聚合、分层保留、只读 API、新权限。
- `sitemigration` / `mediaprotocol`：仅 no2api 有，不属本计划。

## 5. 迁移编号重编

本地已用到 266，且 232/233/251/252 已被其他迁移占用。新迁移一律取 **267 起**，只新增、不修改已应用文件。

| 源 W 文件 | 本地新文件 |
| --- | --- |
| `232_group_force_openai_fast.sql` | `267_group_force_openai_fast.sql` |
| `233_group_free_openai_fast.sql` | `268_group_free_openai_fast.sql` |
| `251_group_force_openai_ultrafast.sql` | `269_group_force_openai_ultrafast.sql` |
| `252_channel_pricing_ultrafast_multiplier.sql` | `270_channel_pricing_ultrafast_multiplier.sql` |
| `234/239_reasoning_effort*` | 批次 5 决定后再分配 |

迁移执行顺序由 `migrations_runner.go` 的 `sort.Strings` 按文件名决定，编号连续即可。

## 6. 每批验收

公共前置：

```powershell
cd backend
go build ./...
```

批次 1 / 2：

```powershell
cd backend
go test ./internal/application/service/ -run 'OpenAIFast|FastPolicy|Group' -count=1 -v
go test ./internal/transport/http/handler/admin/ -run 'Group' -count=1 -v
cd ../frontend
pnpm exec vitest run src/features/admin-groups
pnpm run typecheck
```

批次 3：

```powershell
cd backend
go test ./internal/application/service/ -run 'ServiceTierMultiplier|Cost' -count=1 -v
go test ./internal/infrastructure/repository/ -run 'Pricing' -count=1 -v
cd ../frontend
pnpm exec vitest run src/features/admin-channels
```

批次 4：

```powershell
cd backend
go test ./internal/application/service/ -run 'Vertex|AccountStatsPricing' -count=1 -v
```

每批完成后追加一次复核，确认本地能力未回退：

```powershell
git grep -c 'CacheCreation30m' -- backend | Measure-Object
git grep -c 'cache_write_12h_price' -- backend | Measure-Object
git grep -c 'fast_multiplier' -- backend | Measure-Object
```

数量不得低于批次开始前的值。

## 7. 停止条件

- 不修改任何已应用的迁移文件（含编号、注释）。
- 不整文件覆盖本地已改文件（`PricingEntryCard.vue`、`PlazaModelPricingTable.vue`、`model_pricing_resolver.go`、四个 `gateway_*` 文件）。
- 不引入「必须全绿」「必须零 flake」这类文档外基准。
- 批次 5 未核清语义前不动。
- 批次 6 不在本分支。
- no2api 拉过来的功能另走流程，不并入本分支。

## 8. 未验证项（不得当作已确认）

1. 批次 1–6 的划分依据为 `git grep` / `git tree` / `merge-tree` 的**静态事实**，尚未执行移植；批次 0 已按第 6 节跑过 `go build ./...` 与 `go test ./internal/application/service/`（全包通过），并做了服务启动健康检查。
2. no2api 删除这 8 项的**具体提交与理由未定位**。已确认 `530c5e3a4`（共同祖先）树内有 `force_openai_fast` 与迁移 232，而 N 与 L 都没有；沿 N 的 first-parent 回溯时首个落点异常指向 `34e02de0e`（2026-07-18），时间与路径不符，判定为**未证实**，不作为结论。
3. `vertex_locations.go` 与本地 `gemini` 计费链路的兼容性未核。
4. 批次 5 与本地 `MaxReasoningEffort` 的关系未核。
5. 前端拆分布局（W 单文件 → 本地多组件）的 hunk 归属未逐行映射，需在实施时逐个定位。
6. 批次 0 的差异触发条件由 `openai_service_tier_billing_test.go` 的档位矩阵与 `RecordUsage` 集成用例锁定；真实上游是否会在未请求 Fast 时回传更高档位，无生产样本，未用端到端请求验证。
