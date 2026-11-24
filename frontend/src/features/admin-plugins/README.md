# Admin Plugins

本 feature 提供 `/admin/plugins` 的本地进程插件（OAuth 出站传输）管理页。插件运行在独立子进程中，宿主动态管理安装、启停与配置。

- [data/datasources/adminPluginsDatasource.ts](data/datasources/adminPluginsDatasource.ts)：列表、上传、启用/停用、卸载、配置读写、测试、运行状态与隔离 UI 会话。
- [presentation/pages/PluginsPage.vue](presentation/pages/PluginsPage.vue)：插件卡片、流量比例、版本兼容性、运行态与插件配置 iframe（sandbox + bridge）。
- 管理接口从 [admin 路由](../../../../backend/internal/transport/http/server/routes/admin.go) 的 `registerPluginRoutes` 进入；插件 UI 资源走 `/plugin-ui/:token/*path`。
- 侧边栏入口由 `plugin_management_enabled`（`FeatureFlags.pluginManagement`）控制显示，不改变已加载插件的运行状态。

插件的签名校验、兼容性判定和配置规范化都由后端负责；前端展示的 `runtime_healthy` 与 `state` 只是只读快照，不能作为放行依据。

## 验证

从 `frontend/` 运行 `pnpm exec vitest run src/features/admin-plugins` 与 `pnpm run typecheck`。页面测试覆盖 step-up 启停/上传以及配置对话框的会话竞态处理。
