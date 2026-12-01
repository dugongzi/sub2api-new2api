# Pinia stores

`src/stores/index.ts` 保留原有的八个 store 导出。新增调用直接从状态所属的 core 或 feature 导入，Vue 组件在 `setup` 中取得 store。需要解构响应式字段时使用 `storeToRefs`。

| 状态 | 实现与生命周期 |
| --- | --- |
| 登录与权限 | [authStore](../features/auth/presentation/stores/authStore.ts) 管理当前用户。会话恢复与角色确认见 [auth README](../features/auth/README.md)。 |
| 应用 UI 与公开设置 | [appStore](../core/stores/appStore.ts) 管理侧栏、加载计数、toast 和公开设置。`fetchPublicSettings()` 复用服务端注入配置和进行中的请求。 |
| 管理设置 | [adminSettingsStore](../features/admin-settings/presentation/stores/adminSettingsStore.ts) 缓存菜单和监控开关。初次请求失败后，下一次 `fetch()` 会重试。 |
| 管理合规 | [adminComplianceStore](../features/admin-settings/presentation/stores/adminComplianceStore.ts) 持有确认状态。`reset()` 会使旧请求返回的状态失效。 |
| 引导、公告 | [onboardingStore](../core/stores/onboardingStore.ts) 与 [announcementsStore](../features/announcements/presentation/stores/announcementsStore.ts) 分别服务于引导和公告。 |
| 订阅、支付 | [subscriptionsStore](../features/subscriptions/presentation/stores/subscriptionsStore.ts) 和 [paymentStore](../features/billing/paymentStore.ts) 分别由各自 feature 维护。 |

例如在组件中显示保存结果，可以从 `@/core/stores/appStore` 导入 `useAppStore`，在 `setup` 中取得实例后调用 `appStore.showSuccess(message)`。测试在每个用例中用 `setActivePinia(createPinia())` 隔离状态，并对所属模块的数据源进行 mock。公开设置的并发、失败重试和 UI 状态用例见 [appStore.spec.ts](../core/stores/__tests__/appStore.spec.ts)。
