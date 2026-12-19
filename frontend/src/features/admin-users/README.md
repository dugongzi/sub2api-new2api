# Admin Users

管理员用户 feature 负责用户列表、属性、分组、余额、平台额度和批量限制。

- `data/dtos/`: 用户身份绑定、批量限制、余额历史和平台额度传输协议。
- `data/datasources/`: 用户管理与属性请求；`adminUsersDatasource.ts` 继续提供 `usersAPI` 兼容出口。
- `presentation/pages/`: 主列表请求、选择状态、二级数据加载和对话框编排。
- `presentation/widgets/`: 表格工具栏及各领域编辑对话框。

`admin-users` presentation 直接依赖用户、属性、分组、用量和 API Key 的明确 datasource owner，不使用 `@/api/admin`。`UsersPage.vue` 继续持有 AbortController、300ms 搜索防抖、50ms 二级数据延迟、列表请求和弹窗事件。列偏好、筛选偏好、服务端用量排序与弹窗状态由 `presentation/composables/` 管理。`UsersTable.vue` 负责表格、分组单元格、行菜单和排序表头，配额组件经 `subscriptions/usageQuotaCells.ts` 导出。工具栏通过 props/emits 同步筛选与列设置，不自行发请求。新增列表字段时同时检查列可见性、批量 secondary-data 条件和旧偏好迁移。

共享分组选择组件必须同时通过用户与管理员路由的中英文词表 scope 验证，禁止把 `admin.*` 翻译键用于普通用户只加载 `user` scope 的界面。

验证入口：

```sh
pnpm exec vitest run src/features/admin-users
pnpm exec vitest run src/common/widgets/data/__tests__/GroupOptionItem.spec.ts src/core/i18n/__tests__/routeLocaleCoverage.spec.ts
pnpm run typecheck
```

`data/datasources/userBlacklistActions.ts` 拥有邮箱匹配查询和批量禁用协议；设置面板在明确用户管理权限下复用。
批量禁用只处理确认的 ID，服务端保护管理员、事务撤销 MCP 并触发原有鉴权缓存失效。

## G8 接口缺口台账（205、311、319）

基线 `d3a147298` 的 `GET /admin/users/:id/platform-quotas` 返回用户的 `platform_quotas` 记录。弹窗按既有 14 个额度平台生成行，用记录中的日、周、月限额填充。已落库的 `0` 算已配置；草稿值不解锁重置操作。

缺口是自动发现后端新支持、但用户尚无额度记录的平台。现有响应描述单个用户的数据，无法枚举所有可配置平台。按第 6 项“后端缺接口或字段的，不补”，维持本地平台列表，额度读写和重置沿用原协议。

回归用例 `__tests__/UserPlatformQuotaModal.spec.ts` 使用原响应形状覆盖 14 行回填、保存、草稿重置保护与零额度重置。
