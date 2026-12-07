import { createPinia, setActivePinia } from 'pinia'
import { mount, type VueWrapper } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { ChannelMonitorBoardCard, StreamChannelMonitorBoardOptions } from '@/features/channel-monitor-user/data/datasources/channelMonitorUserDatasource'

vi.mock('vue-i18n', async () => ({
  ...await vi.importActual<typeof import('vue-i18n')>('vue-i18n'),
  useI18n: () => ({ t: (key: string) => key }),
}))

const mocks = vi.hoisted(() => ({
  cachedPublicSettings: { value: {} as Record<string, unknown> | null },
  showError: vi.fn(),
  streamBoard: vi.fn(),
}))
vi.mock('@/core/stores/appStore', () => ({
  useAppStore: () => ({ cachedPublicSettings: mocks.cachedPublicSettings.value, showError: mocks.showError, showSuccess: vi.fn() }),
}))
vi.mock('@/features/auth', () => ({ useAuthStore: () => ({ isAdmin: false }) }))

vi.mock('@/features/channel-monitor-user/data/datasources/channelMonitorUserDatasource', async () => ({
  ...await vi.importActual<typeof import('@/features/channel-monitor-user/data/datasources/channelMonitorUserDatasource')>('@/features/channel-monitor-user/data/datasources/channelMonitorUserDatasource'),
  streamChannelMonitorBoard: (...args: unknown[]) => mocks.streamBoard(...args),
}))

import ChannelStatusPage from '@/features/channels-user/presentation/pages/ChannelStatusPage.vue'

function card(provider: 'openai' | 'anthropic', id: number): ChannelMonitorBoardCard {
  return {
    key: `${provider}:group:${id}`,
    provider,
    target_type: 'group',
    target_id: id,
    name: `Group ${id}`,
    rate_min: 1,
    rate_max: 1,
    active_configured: false,
    active: [],
    passive: { configured: false, monitor_ids: [], success_count: 0, failure_count: 0, success_rate: null, status: 'unknown', avg_ttft_ms: null, timeline: [] },
  }
}

interface MockResponse {
  cards: ChannelMonitorBoardCard[]
  status: 'operational' | 'degraded' | 'unknown'
  complete?: boolean
}
const responses: MockResponse[] = []
const mounted: VueWrapper[] = []

function respond(options: StreamChannelMonitorBoardOptions, payload: MockResponse) {
  options.onMeta?.({ days: options.days, start_at: '2026-01-01T00:00:00Z', end_at: '2026-01-08T00:00:00Z', timeline_points: 20 })
  return Promise.resolve(options.onCards?.(payload.cards)).then(() => {
    if (payload.complete === false) throw new Error('stream interrupted')
    options.onDone?.({ target_count: payload.cards.length, status: payload.status })
    return { target_count: payload.cards.length, status: payload.status }
  })
}

async function flush() {
  await Promise.resolve()
  await new Promise(resolve => setTimeout(resolve, 0))
  await Promise.resolve()
}

function mountPage() {
  const wrapper = mount(ChannelStatusPage, {
    global: {
      plugins: [createPinia()],
      stubs: {
        AppLayout: { template: '<div><slot /></div>' },
        MonitorHero: { props: ['overallStatus', 'autoRefresh'], emits: ['refresh', 'update:window'], template: `<div><output class="overall">{{ overallStatus }}</output><button class="refresh" @click="$emit('refresh')">refresh</button><button class="window" @click="$emit('update:window', '15d')">15d</button></div>` },
        ChannelMonitorBoardGrid: { props: ['cards', 'loading', 'initialLoading', 'incomplete'], emits: ['monitorClick'], template: '<div class="board" :data-loading="loading" :data-incomplete="incomplete" :data-initial-loading="initialLoading" :data-card-keys="cards.map(card => card.key).join(\',\')" :data-card-names="cards.map(card => card.name).join(\',\')">{{ cards.length }}</div>' },
        MonitorDetailDialog: true,
      },
    },
  })
  mounted.push(wrapper)
  return wrapper
}

beforeEach(() => {
  setActivePinia(createPinia())
  mocks.cachedPublicSettings.value = { channel_monitor_enabled: true }
  mocks.showError.mockReset()
  mocks.streamBoard.mockReset().mockImplementation((options: StreamChannelMonitorBoardOptions) => respond(options, responses.shift() ?? { cards: [], status: 'unknown' }))
})
afterEach(() => {
  for (const wrapper of mounted.splice(0)) wrapper.unmount()
  responses.length = 0
  localStorage.clear()
})

describe('ChannelStatusPage streamed status board', () => {
  it('renders board batches from the initial window without requesting the legacy monitor list', async () => {
    responses.push({ cards: [card('openai', 1), card('anthropic', 2)], status: 'operational' })
    const wrapper = mountPage()
    await flush()
    expect(mocks.streamBoard).toHaveBeenCalledTimes(1)
    expect(mocks.streamBoard.mock.calls[0][0].days).toBe(7)
    expect(wrapper.get('.board').text()).toBe('2')
    expect(wrapper.get('.overall').text()).toBe('operational')
  })

  it('requests a new server window when the 7/15/30 day selector changes', async () => {
    responses.push(
      { cards: [card('openai', 1)], status: 'operational' },
      { cards: [card('openai', 1)], status: 'degraded' },
    )
    const wrapper = mountPage()
    await flush()
    await wrapper.get('.window').trigger('click')
    await flush()
    expect(mocks.streamBoard).toHaveBeenCalledTimes(2)
    expect(mocks.streamBoard.mock.calls[1][0].days).toBe(15)
    expect(wrapper.get('.overall').text()).toBe('degraded')
  })

  it('keeps partial batches marked incomplete and does not publish a final healthy state', async () => {
    responses.push({ cards: [card('openai', 1)], status: 'operational', complete: false })
    const wrapper = mountPage()
    await flush()
    expect(wrapper.get('.board').attributes('data-incomplete')).toBe('true')
    expect(wrapper.get('.overall').text()).toBe('unavailable')
    expect(mocks.showError).toHaveBeenCalledTimes(1)
  })

  it('keeps the completed board visible while a same-window refresh streams replacements', async () => {
    const oldCards = [
      { ...card('openai', 1), key: 'board-openai-group-1' },
      { ...card('anthropic', 2), key: 'board-anthropic-group-2' },
    ]
    const updatedOpenAI = { ...oldCards[0], name: 'Group 1 updated' }
    responses.push({ cards: oldCards, status: 'operational' })
    let releaseRefresh!: () => void
    const refreshReleased = new Promise<void>(resolve => { releaseRefresh = resolve })
    mocks.streamBoard
      .mockImplementationOnce((options: StreamChannelMonitorBoardOptions) => respond(options, responses.shift()!))
      .mockImplementationOnce(async (options: StreamChannelMonitorBoardOptions) => {
        options.onMeta?.({ days: options.days, start_at: '2026-01-01T00:00:00Z', end_at: '2026-01-08T00:00:00Z', timeline_points: 20 })
        options.onCards?.([updatedOpenAI])
        await refreshReleased
        options.onCards?.([{ ...oldCards[1], name: 'Group 2 updated' }])
        const result = { target_count: 2, status: 'operational' as const }
        options.onDone?.(result)
        return result
      })

    const wrapper = mountPage()
    await flush()
    expect(wrapper.get('.board').attributes('data-card-keys')).toBe('board-openai-group-1,board-anthropic-group-2')

    await wrapper.get('.refresh').trigger('click')
    await flush()
    expect(wrapper.get('.board').attributes('data-loading')).toBe('true')
    expect(wrapper.get('.board').attributes('data-initial-loading')).toBe('false')
    expect(wrapper.get('.board').attributes('data-card-keys')).toBe('board-openai-group-1,board-anthropic-group-2')
    expect(wrapper.get('.board').attributes('data-card-names')).toBe('Group 1 updated,Group 2')
    expect(wrapper.get('.overall').text()).toBe('operational')

    releaseRefresh()
    await flush()
    expect(wrapper.get('.board').attributes('data-loading')).toBe('false')
    expect(wrapper.get('.board').attributes('data-card-keys')).toBe('board-openai-group-1,board-anthropic-group-2')
    expect(wrapper.get('.board').attributes('data-card-names')).toBe('Group 1 updated,Group 2 updated')
  })

  it('does not remove a missing card until the stream confirms the complete target count', async () => {
    const oldCards = [
      { ...card('openai', 1), key: 'board-openai-group-1' },
      { ...card('openai', 2), key: 'board-openai-group-2' },
    ]
    responses.push({ cards: oldCards, status: 'operational' })
    let releaseRefresh!: () => void
    const refreshReleased = new Promise<void>(resolve => { releaseRefresh = resolve })
    mocks.streamBoard
      .mockImplementationOnce((options: StreamChannelMonitorBoardOptions) => respond(options, responses.shift()!))
      .mockImplementationOnce(async (options: StreamChannelMonitorBoardOptions) => {
        options.onMeta?.({ days: options.days, start_at: '2026-01-01T00:00:00Z', end_at: '2026-01-08T00:00:00Z', timeline_points: 20 })
        options.onCards?.([{ ...oldCards[1], name: 'Only remaining group' }])
        await refreshReleased
        const done = { target_count: 1, status: 'operational' as const }
        options.onDone?.(done)
        return done
      })

    const wrapper = mountPage()
    await flush()
    await wrapper.get('.refresh').trigger('click')
    await flush()

    expect(wrapper.get('.board').attributes('data-card-keys').split(',')).toHaveLength(2)
    expect(wrapper.get('.board').attributes('data-card-names')).toContain('Only remaining group')

    releaseRefresh()
    await flush()
    expect(wrapper.get('.board').attributes('data-card-keys')).toBe('board-openai-group-2')
  })
})
