# Admin Channel Monitor

本 feature 提供 `/admin/channels/monitor` 的监控配置、手动执行、历史结果、复制和请求模板管理。用户只读视图由 [channel-monitor-user](../channel-monitor-user/README.md) 持有。

- [adminChannelMonitorDatasource.ts](data/datasources/adminChannelMonitorDatasource.ts)：监控配置与结果协议，包含 `active`/`passive` 模式、主模型与附加模型。
- [adminChannelMonitorTemplateDatasource.ts](data/datasources/adminChannelMonitorTemplateDatasource.ts)：模板 CRUD、应用到监控和关联查询。
- [presentation/widgets](presentation/widgets/)：请求覆盖参数、表单、Key 选择、过滤与执行结果。
- [ChannelMonitorPage.vue](presentation/pages/ChannelMonitorPage.vue)：列表、选择、请求和弹窗编排。

主动监控默认使用当前站点地址；选择分组后自动创建或复用仅绑定本站点来源的 `check-分组名` Key，并以引用计数回收；目标来源必须匹配服务端配置的站点 origin（`server.frontend_url`，或唯一明确的 CORS origin），不会信任请求头中的 Origin。OpenAI 可选 Chat Completions / Responses，其他平台默认走原生协议，也可改用两种 OpenAI 兼容协议。主模型与附加模型改为从已选分组或渠道关联分组的模型候选列表下拉选择，不再手工输入。被动监控默认跟随分组/渠道可用模型目录，目录读取失败时保留最近一次成功快照；它从真实请求汇总状态，不发探测请求。应区分探测延迟、ping 延迟和可用率；被动渠道/分组名称使用 `[被动]` 前缀。创建配置后再核对手动执行结果与历史状态，不以保存成功代表渠道正常。复制动作保留既有幂等语义。

高级设置里的「流式请求」让主动探测以 SSE 方式发起（OpenAI Chat Completions / Responses 注入 `stream: true`，Gemini 走 `:streamGenerateContent?alt=sse`），开关随监控配置保存，复用 `channel_monitors.extra_headers` 里的内部元数据键，不新增迁移。被动监控只把 `status_code >= 500` 或 `408`/`429` 计为失败；成功样本按 `usage_logs` 全量统计（零价分组同样计入，不再按 `actual_cost` 过滤）；窗口右端回退 30 秒吸收异步落库延迟，样本少于 5 条时状态保持 `unknown`，避免低流量窗口误判为红色。

后端入口为 [channel_monitor_service.go](../../../../backend/internal/application/service/channel_monitor_service.go) 及同前缀 checker、runner、passive 和 repository；共享页面公开性由后端独立控制，不自动公开全部管理员配置。

## 验证

从 `frontend/` 执行 `pnpm exec vitest run src/features/admin-channel-monitor src/features/channel-monitor-user`，覆盖复制、Grok 配置、动作菜单与用户状态展示。探测和模板变更还需对应后端测试。

Full administrators can open notification settings from the monitor action bar.
