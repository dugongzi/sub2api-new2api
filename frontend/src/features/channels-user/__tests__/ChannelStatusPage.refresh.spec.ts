import { flushPromises, shallowMount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { StreamChannelMonitorBoardOptions } from '@/features/channel-monitor-user/data/datasources/channelMonitorUserDatasource'
import ChannelStatusPage from '../presentation/pages/ChannelStatusPage.vue'

const { stream } = vi.hoisted(() => ({ stream: vi.fn() }))
vi.mock('@/features/channel-monitor-user/data/datasources/channelMonitorUserDatasource', async () => ({
  ...await vi.importActual<typeof import('@/features/channel-monitor-user/data/datasources/channelMonitorUserDatasource')>('@/features/channel-monitor-user/data/datasources/channelMonitorUserDatasource'),
  streamChannelMonitorBoard: (...args: unknown[]) => stream(...args),
}))
vi.mock('@/core/stores/appStore', () => ({ useAppStore: () => ({ cachedPublicSettings: { channel_monitor_enabled: true }, showError: vi.fn(), showSuccess: vi.fn() }) }))
vi.mock('@/features/auth', () => ({ useAuthStore: () => ({ isAdmin: false }) }))
vi.mock('vue-i18n', async () => ({
  ...await vi.importActual<typeof import('vue-i18n')>('vue-i18n'),
  useI18n: () => ({ t: (key: string) => key }),
}))
const mountView = () => shallowMount(ChannelStatusPage, {
  global: { stubs: {
    AppLayout: { template: '<div><slot /></div>' },
    ChannelMonitorBoardGrid: true,
    MonitorDetailDialog: true,
    MonitorHero: { props: ['autoRefresh'], emits: ['refresh'], template: `<div>
      <button class="interval" @click="autoRefresh.setInterval(120)">120 seconds</button>
      <button class="refresh" @click="$emit('refresh')">Refresh</button>
      <button class="disable" @click="autoRefresh.setEnabled(false)">Disable</button>
    </div>` },
  } },
})
let wrapper: ReturnType<typeof mountView>

beforeEach(() => {
  vi.useFakeTimers()
  localStorage.clear()
  stream.mockReset().mockImplementation(async (options: StreamChannelMonitorBoardOptions) => {
    options.onMeta?.({ days: options.days, start_at: 'a', end_at: 'b', timeline_points: 20 })
    options.onCards?.([])
    const result = { target_count: 0, status: 'unknown' as const }
    options.onDone?.(result)
    return result
  })
})
afterEach(() => { wrapper?.unmount(); vi.useRealTimers(); localStorage.clear() })

describe('channel monitor refresh interval', () => {
  it('keeps automatic refresh disabled after reopening the page', async () => {
    wrapper = mountView(); await flushPromises()
    await wrapper.get('.disable').trigger('click')
    wrapper.unmount()
    wrapper = mountView(); await flushPromises()
    const calls = stream.mock.calls.length
    await vi.advanceTimersByTimeAsync(240000)
    expect(stream).toHaveBeenCalledTimes(calls)
    expect(JSON.parse(localStorage.getItem('channel-status-auto-refresh')!).enabled).toBe(false)
    await wrapper.get('.refresh').trigger('click'); await flushPromises()
    expect(stream).toHaveBeenCalledTimes(calls + 1)
  })

  it('starts automatic refresh for a first visit', async () => {
    wrapper = mountView(); await flushPromises()
    await vi.advanceTimersByTimeAsync(120000)
    expect(stream.mock.calls.length).toBeGreaterThan(1)
  })

  it('refreshes at the selected interval on successive automatic refreshes', async () => {
    wrapper = mountView(); await flushPromises()
    await wrapper.get('.interval').trigger('click')
    await vi.advanceTimersByTimeAsync(119000)
    expect(stream).toHaveBeenCalledTimes(1)
    await vi.advanceTimersByTimeAsync(1000)
    expect(stream).toHaveBeenCalledTimes(2)
    await vi.advanceTimersByTimeAsync(119000)
    expect(stream).toHaveBeenCalledTimes(2)
    await vi.advanceTimersByTimeAsync(1000)
    expect(stream).toHaveBeenCalledTimes(3)
  })

  it('preserves the selected interval after a manual refresh', async () => {
    wrapper = mountView(); await flushPromises()
    await wrapper.get('.interval').trigger('click')
    await wrapper.get('.refresh').trigger('click'); await flushPromises()
    expect(stream).toHaveBeenCalledTimes(2)
    await vi.advanceTimersByTimeAsync(119000)
    expect(stream).toHaveBeenCalledTimes(2)
    await vi.advanceTimersByTimeAsync(1000)
    expect(stream).toHaveBeenCalledTimes(3)
  })

  it('honors a persisted interval after the initial load', async () => {
    localStorage.setItem('channel-status-auto-refresh', JSON.stringify({ enabled: true, interval_seconds: 120 }))
    wrapper = mountView(); await flushPromises()
    await vi.advanceTimersByTimeAsync(119000)
    expect(stream).toHaveBeenCalledTimes(1)
    await vi.advanceTimersByTimeAsync(1000)
    expect(stream).toHaveBeenCalledTimes(2)
    await wrapper.get('.disable').trigger('click')
    await vi.advanceTimersByTimeAsync(120000)
    expect(stream).toHaveBeenCalledTimes(2)
  })
})
