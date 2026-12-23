# User Channel Monitor

本 feature 提供只读监控组件与 `/monitor/public` 共享页面；登录后的 `/monitor` 页面由 [channels-user](../channels-user/README.md) 组合这些组件。

- [data/datasources/channelMonitorUserDatasource.ts](data/datasources/channelMonitorUserDatasource.ts)：登录 `/channel-monitors/snapshot` 和共享 `/channel-status-share/snapshot` 的 JSON 状态板，以及原有列表、详情和批量状态接口。
- [presentation/composables/useChannelMonitorBoard.ts](presentation/composables/useChannelMonitorBoard.ts)：窗口切换、版本校验、取消旧请求及失败重试。
- [presentation/widgets/ChannelMonitorBoardGrid.vue](presentation/widgets/ChannelMonitorBoardGrid.vue)：按 provider 展示真实渠道/分组目标卡片，分别显示主动探测和被动请求历史。
- [presentation/composables/useChannelMonitorFormat.ts](presentation/composables/useChannelMonitorFormat.ts)：指标与时间展示。
- [channelMonitorLocale.ts](channelMonitorLocale.ts)：共享文案入口。

共享页面不是管理员数据的匿名版本；共享开关和返回内容由 [公共监控路由](../../../../backend/internal/transport/http/server/routes/channel_monitor_public.go) 及 handler 控制。`unknown`、`error`、`failed` 等状态应分别展示，不把缺失延迟当成 0ms 或健康。

状态板按平台和目标区分卡片。目录与权限每次重新核对，统计由后台生成。pending 显示正在生成，stale 显示上次截止时间。7/15/30 天使用独立快照，近期健康只统计最近 15 分钟。

管理员通过 `channel_monitor_timeline_points` 配置登录页及共享页卡片的时间线柱数，范围为 1–60 的整数，默认 20。旧服务端缺少该字段或本地缓存无效时使用 20；只影响显示，不改变采样、保留时间、可用率窗口或详情数据。跨 feature 复用格式化能力的稳定入口为 [index.ts](index.ts)。

分享状态继续由后端共享开关、Optional JWT 与公共 IP 限流控制；接口只输出公开状态字段，不包含 endpoint、API Key 或请求模板。倍率采用目标分组的默认值，用户专属倍率不进入状态板。

同窗口刷新保留旧数据，版本相同不替换卡片。时间线保留固定高度，在距视口 480px 内挂载柱子，离开后释放，缺少 IntersectionObserver 时直接渲染。请求超时 10 秒，网络异常按 3、10、30 秒退避重试，页面隐藏时暂停重试。401、403、404 清空当前快照。

从 `frontend/` 执行 `pnpm exec vitest run src/features/channel-monitor-user src/features/channels-user`，并核对后端用户/公共监控测试及 快照冷启动、权限回收与重试验收。新增状态需覆盖中英文及未来未知值。

`GET /api/v1/channel-monitors/group-active` 仅供登录用户使用。接口按可绑定的分组 ID 返回近七天主动监控时间线，每个时间桶使用各探针最新记录中最差的已知状态。没有主动监控的分组不返回，未采集的时间桶为 unknown。该接口不读取被动统计，不触发探测。

登录状态页在被动监控详情内挂载 MonitorUserRanking，按一小时或一天查询匿名排名。共享看板不挂载此组件。
