# N #261 与 #265 剩余五项复核

冻结源 `bf5be384a8`。以下结论只覆盖所列提交。

| 提交 | 处置和验证范围 |
| --- | --- |
| #261 `8cfb4881e0` | 提取列设置、筛选偏好、用量排序以及分组、操作菜单和排序表头。保留本地服务端跨页排序、权限组和 API Key 分组筛选。列表使用 AbortController 和 50ms 延时，三类二级数据按可见列独立去重。 |
| #261 `6f5a476db0` | 提取 UsersTable 和 useUsersModals，保留批量删除和翻译错误提示。共享单元格改由 subscriptions/usageQuotaCells.ts 导出，删除对应三条 ESLint 旧基线。 |
| #261 `9c6e636935` | 动态文案审计将调度等级的归属迁至 UsersTable.vue。 |
| #265 `b125764e63` | 已有 useAdminSubscriptionsQuery 的路由监听、状态还原及选择清理。保留本地翻页清理和加载后选择校验，新增外部导航回归测试。 |
| #265 `c5439489f7` | DataTable 和管理订阅页已使用 currentSortKey 与 currentSortOrder。新增测试检查路由更新后表格收到的排序属性及列表查询参数。 |

## 验证

在 frontend 下运行，以下命令均退出 0。

- `pnpm.cmd exec vitest run src/features/admin-users src/features/admin-subscriptions src/features/subscriptions src/__tests__/dynamicLocaleMapping.spec.ts DataTable --maxWorkers=4` → 36 files passed, 211 tests passed
- `pnpm.cmd run typecheck` → vue-tsc --noEmit 通过
- `pnpm.cmd exec eslint src/features/admin-users/presentation/composables src/features/admin-users/presentation/pages 'src/features/admin-users/presentation/widgets/User*.vue' src/features/admin-subscriptions/__tests__/SubscriptionsPage.spec.ts src/__tests__/dynamicLocaleMapping.spec.ts src/features/subscriptions/usageQuotaCells.ts` → 无诊断

仓库根目录运行 `git diff --check -- frontend` 通过，Git 提示个别文件将转换为 CRLF。Docker golang:1.27.5 中运行 `make check-docs` 输出 `Documentation checks passed.`。本批未运行浏览器端到端验证。
