# User Channel Monitor

本 feature 提供只读监控组件与 `/monitor/public` 共享页面；登录后的 `/monitor` 页面由 [channels-user](../channels-user/README.md) 组合这些组件。

- [data/datasources/channelMonitorUserDatasource.ts](data/datasources/channelMonitorUserDatasource.ts)：登录 `/channel-monitors/board` 和共享 `/channel-status-share/board` 的 SSE 状态板，以及原有列表、详情和批量状态接口。
- [presentation/composables/useChannelMonitorBoard.ts](presentation/composables/useChannelMonitorBoard.ts)：窗口切换、流式批次接收、取消旧请求及部分结果状态。
- [presentation/widgets/ChannelMonitorBoardGrid.vue](presentation/widgets/ChannelMonitorBoardGrid.vue)：按 provider 展示真实渠道/分组目标卡片，分别显示主动探测和被动请求历史。
- [presentation/composables/useChannelMonitorFormat.ts](presentation/composables/useChannelMonitorFormat.ts)：指标与时间展示。
- [channelMonitorLocale.ts](channelMonitorLocale.ts)：共享文案入口。

共享页面不是管理员数据的匿名版本；共享开关和返回内容由 [公共监控路由](../../../../backend/internal/transport/http/server/routes/channel_monitor_public.go) 及 handler 控制。`unknown`、`error`、`failed` 等状态应分别展示，不把缺失延迟当成 0ms 或健康。

状态板以 provider + 精确目标类型/ID 作为卡片键；渠道目标不和其分组目标合并。服务端以 keyset 分页查询目标，每批最多 20 个并在批次完成后 flush SSE；卡片 key 使用部署 secret 生成的稳定不透明标识。客户端逐批添加，不等待完整结果，并在已有卡片后于瀑布流尾部显示带动画和可访问状态文案的继续加载提示。同一时间窗口的刷新保留已完成卡片，新批次按 key 原位替换，`done` 前不删除旧卡，避免整页闪烁和滚动跳动。断流保留已收到的卡片并明确标记未完成。7/15/30 天控制历史主动/被动时间线；被动历史成功率与独立的最近 15 分钟当前健康分开，当前健康至少需要 10 条合格请求，无样本或样本不足保持 unknown。

管理员通过 `channel_monitor_timeline_points` 配置登录页及共享页卡片的时间线柱数，范围为 1–60 的整数，默认 20。旧服务端缺少该字段或本地缓存无效时使用 20；只影响显示，不改变采样、保留时间、可用率窗口或详情数据。跨 feature 复用格式化能力的稳定入口为 [index.ts](index.ts)。

分享状态继续由后端共享开关、Optional JWT 与公共 IP 限流控制；接口只输出公开状态字段，不包含 endpoint、API Key 或请求模板。倍率采用目标分组的默认值，用户专属倍率不进入状态板。

卡片按不可变对象逐批更新。时间线保留固定高度，在距视口 480px 内挂载柱子，离开后释放，缺少 IntersectionObserver 时直接渲染。连续 60 秒没有收到 meta 或 cards 时取消请求并标记未完成，同窗口刷新失败时恢复上一份完整快照。

从 `frontend/` 执行 `pnpm exec vitest run src/features/channel-monitor-user src/features/channels-user`，并核对后端用户/公共监控测试及 SSE 首批实际到达验收。新增状态需覆盖中英文及未来未知值。

`GET /api/v1/channel-monitors/group-active` 仅供登录用户使用。接口按可绑定的分组 ID 返回近七天主动监控时间线，每个时间桶使用各探针最新记录中最差的已知状态。没有主动监控的分组不返回，未采集的时间桶为 unknown。该接口不读取被动统计，不触发探测。

登录状态页在被动监控详情内挂载 MonitorUserRanking，按一小时或一天查询匿名排名。共享看板不挂载此组件。
