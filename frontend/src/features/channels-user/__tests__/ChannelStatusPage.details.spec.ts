import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, enableAutoUnmount, shallowMount } from '@vue/test-utils'
import type { StreamChannelMonitorBoardOptions } from '@/features/channel-monitor-user/data/datasources/channelMonitorUserDatasource'
import ChannelStatusPage from '../presentation/pages/ChannelStatusPage.vue'

const mocks = vi.hoisted(() => ({ stream: vi.fn() }))
vi.mock('@/features/channel-monitor-user/data/datasources/channelMonitorUserDatasource', async () => ({
  ...await vi.importActual<typeof import('@/features/channel-monitor-user/data/datasources/channelMonitorUserDatasource')>('@/features/channel-monitor-user/data/datasources/channelMonitorUserDatasource'),
  streamChannelMonitorBoard: (...args: unknown[]) => mocks.stream(...args),
}))
vi.mock('@/core/stores/appStore', () => ({ useAppStore: () => ({ cachedPublicSettings: { channel_monitor_enabled: true }, showError: vi.fn(), showSuccess: vi.fn() }) }))
vi.mock('@/features/auth', () => ({ useAuthStore: () => ({ isAdmin: false }) }))
vi.mock('vue-i18n', async () => ({
  ...await vi.importActual<typeof import('vue-i18n')>('vue-i18n'),
  useI18n: () => ({ t: (key: string) => key }),
}))
enableAutoUnmount(afterEach)
afterEach(() => { vi.useRealTimers(); localStorage.clear() })

const wrapper = () => shallowMount(ChannelStatusPage, {
  global: { stubs: {
    AppLayout: { template: '<div><slot /></div>' },
    MonitorHero: { props: ['loading'], emits: ['update:window', 'refresh'], template: `<div :data-loading="loading">
      <button class="fifteen" @click="$emit('update:window', '15d')">15d</button>
      <button class="thirty" @click="$emit('update:window', '30d')">30d</button>
      <button class="refresh" @click="$emit('refresh')">Refresh</button>
    </div>` },
  } },
})

beforeEach(() => {
  vi.useFakeTimers()
  vi.resetAllMocks()
  localStorage.clear()
  localStorage.setItem('channel-status-auto-refresh', JSON.stringify({ enabled: true, interval_seconds: 30 }))
  mocks.stream.mockImplementation(async (options: StreamChannelMonitorBoardOptions) => {
    options.onMeta?.({ days: options.days, start_at: 'a', end_at: 'b', timeline_points: 20 })
    await options.onCards?.([])
    const result = { target_count: 0, status: 'unknown' as const }
    options.onDone?.(result)
    return result
  })
})

describe('channel monitor window history', () => {
  it('requests the selected 15-day history from the board endpoint', async () => {
    const view = wrapper()
    await flushPromises()
    await view.get('.fifteen').trigger('click')
    await flushPromises()
    expect(mocks.stream).toHaveBeenCalledTimes(2)
    expect(mocks.stream.mock.calls.map(([args]) => args.days)).toEqual([7, 15])
    expect(view.get('[data-loading]').attributes('data-loading')).toBe('false')
  })

  it('does not make a separate legacy detail request when the 30-day window is selected', async () => {
    const view = wrapper()
    await flushPromises()
    await view.get('.thirty').trigger('click')
    await flushPromises()
    expect(mocks.stream).toHaveBeenCalledTimes(2)
    expect(mocks.stream.mock.calls[1][0].days).toBe(30)
  })
})
