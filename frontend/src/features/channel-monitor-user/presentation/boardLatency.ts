import type { ChannelMonitorBoardActiveBucket, ChannelMonitorBoardCard } from '../data/datasources/channelMonitorUserDatasource'

export function latestActive(probe: ChannelMonitorBoardCard['active'][number]): ChannelMonitorBoardActiveBucket | null {
  for (let i = probe.timeline.length - 1; i >= 0; i--) {
    if (probe.timeline[i].checked_at) return probe.timeline[i]
  }
  return null
}
