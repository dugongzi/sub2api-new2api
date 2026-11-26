# Admin Routing Schemes

管理分组调度方案 feature 负责方案的列表、创建/编辑、启停、删除，以及方案内多个分组之间的打分权重与策略规则编排。页面入口 `/admin/group-routing-schemes`（`core/routes/index.ts`，路由权限 `groups.manage`）。

- `data/dtos/routingSchemeDtos.ts`：方案、方案项、策略规则（trigger / action）与草稿协议。
- `data/datasources/routingSchemeQueries.ts`：方案 CRUD、任意分组只读打分（`/admin/routing-schemes/group-scores`）与方案分析（`/admin/routing-schemes/:id/analytics`）读取。
- `data/routingRuleCatalog.ts`：触发器与动作的 UI 目录及默认值；新增类型需同时在本目录登记并由后端实现求值。
- `data/routingScorePreview.ts`：只读展示辅助，负责打分百分比归一与配色。
- `presentation/pages/RoutingSchemesPage.vue`：列表查询、筛选、分页与对话框编排。
- `presentation/stores/routingSchemeStore.ts`：模块级方案缓存与 CRUD/toggle 动作。
- `presentation/widgets/`：方案编辑器、规则编辑器、分组选择器与分析对话框。

## 事实边界

- `items` 上的 `score`、`p95_ttft_ms`、`failure_rate`、`failure_count`、`sample_count`、`cold_start` 全部是后端计算的只读投影。编辑器与 store 只写 `group_id` 与 `rules`，不得在前端自行推算或覆盖这些指标。
- 加权只由方案的 `ttft_weight` / `error_weight` 控制，实际排序与调度份额由后端决定；前端的百分比仅用于展示（`scorePercents` 采用最大余数法保证合计恒为 100%）。
- 规则动作只提供 `failover` 与 `cooldown`。历史数据里的 `weight_zero` 在读取时折叠为 `cooldown`，`empty_stream` 触发器因后端不再上报指标而被丢弃（见 `routingSchemeQueries.ts` 的 `toRule`），避免编辑器展示永不触发的规则。
- 方案为整组写入：更新时提交完整方案项列表，不存在字段级 PATCH。
- 后端路由见 `backend/internal/transport/http/server/routes/admin.go` 的 `registerRoutingSchemeRoutes`；用户端只暴露只读摘要 `/api/v1/routing-schemes/available`（`routes/user.go`），不返回内部分组明细。
- 分组选项来自 `admin-groups` 的 `getAllIncludingInactive`，本 feature 不复制分组读取逻辑。

## 验证入口

本目录当前没有独立 Vitest 用例。修改时从 `frontend/` 运行：

```sh
pnpm run typecheck
```

涉及路由可达性或权限时，另跑：

```sh
pnpm exec vitest run src/core/routes/__tests__
```
