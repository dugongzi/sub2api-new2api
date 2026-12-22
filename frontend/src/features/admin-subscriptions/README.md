# Admin Subscriptions

本 feature 提供 `/admin/subscriptions` 的订阅分配、批量分配、延期、撤销、恢复和日/周/月额度重置。

- [data/datasources/adminSubscriptionsDatasource.ts](data/datasources/adminSubscriptionsDatasource.ts)：全站、按用户/分组的订阅查询，以及管理动作。
- [presentation/pages/SubscriptionsPage.vue](presentation/pages/SubscriptionsPage.vue)：筛选列表、详情和操作编排。
- [subscriptionStatus.ts](subscriptionStatus.ts)：订阅状态共享展示入口。

撤销/恢复、延期和额度重置是不同操作；额度窗口重置不等于延长有效期。状态和网关准入仍以后端 subscription service 为准。套餐销售与订单在 [admin-orders](../admin-orders/README.md)，用户进度在 [subscriptions](../subscriptions/README.md)，避免在本 feature 重建支付或账务规则。

## 验证

从 `frontend/` 执行 `corepack pnpm@11.17.0 exec vitest run src/features/admin-subscriptions`。测试覆盖请求参数、幂等重试、部分成功后的选择保留、批量分配、历史筛选和用量记录链接。类型检查使用 `corepack pnpm@11.17.0 run typecheck`。

订阅筛选、排序、分页和路由同步由 `presentation/composables/useAdminSubscriptionsQuery.ts` 管理。筛选栏和分配弹窗共用 `UserSearchSelect.vue` 的键盘导航和过期请求取消。分配只搜索当前用户，历史筛选可包含已删除用户。批量分配保留多选和失败重试。
