/**
 * Stable owner contract for the channel-monitor-user feature.
 *
 * Other features (and their pages) must import shared monitor formatting
 * through this entry instead of reaching into the private presentation layer.
 */
export { useChannelMonitorFormat } from './presentation/composables/useChannelMonitorFormat'
export type { AvailabilityRow } from './presentation/composables/useChannelMonitorFormat'
export { default as ChannelMonitorBoardGrid } from './presentation/widgets/ChannelMonitorBoardGrid.vue'
export { default as MonitorDetailDialog } from './presentation/widgets/MonitorDetailDialog.vue'
export { default as MonitorHero } from './presentation/widgets/MonitorHero.vue'
export type { MonitorWindow, OverallStatus } from './presentation/widgets/MonitorHero.vue'
export { useChannelMonitorBoard } from './presentation/composables/useChannelMonitorBoard'
export { getGroupActiveTimelines } from './data/datasources/channelMonitorUserDatasource'
export type { GroupActiveTimelines, ChannelMonitorBoardActiveBucket } from './data/datasources/channelMonitorUserDatasource'
export { default as GroupActiveTimeline } from './presentation/widgets/GroupActiveTimeline.vue'
