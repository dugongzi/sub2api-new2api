import { mount, type VueWrapper } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'
import type { ChannelMonitorBoardCard } from '@/features/channel-monitor-user/data/datasources/channelMonitorUserDatasource'

vi.mock('vue-i18n', async () => ({
  ...await vi.importActual<typeof import('vue-i18n')>('vue-i18n'),
  useI18n: () => ({ t: (key: string, values?: Record<string, unknown>) => values ? `${key}:${JSON.stringify(values)}` : key }),
}))
vi.mock('@/features/channel-monitor-user/presentation/composables/useChannelMonitorFormat', () => ({
  useChannelMonitorFormat: () => ({
    providerLabel: (provider: string) => provider,
    statusLabel: (status: string) => status,
    formatLatencyWithUnit: (value: number | null) => value == null ? '—' : `${value} ms`,
  }),
}))

import ChannelMonitorBoardGrid from '@/features/channel-monitor-user/presentation/widgets/ChannelMonitorBoardGrid.vue'

const wrappers: VueWrapper[] = []
afterEach(() => { for (const wrapper of wrappers.splice(0)) wrapper.unmount() })

function card(id: number, rate: number): ChannelMonitorBoardCard {
  return {
    key: `openai:group:${id}`,
    provider: 'openai',
    target_type: 'group',
    name: `Target ${id}`,
    rate_min: rate,
    rate_max: rate,
    active_configured: true,
    active: [{
      monitor_id: id * 10,
      name: `Probe ${id}`,
      model: `model-${id}`,
      timeline: [
        { status: 'operational', latency_ms: 123, checked_at: '2026-01-01T00:00:00Z' },
        { status: 'unknown', latency_ms: null, checked_at: null },
      ],
    }],
    passive: {
      configured: true,
      monitor_ids: [id * 10 + 1],
      success_count: 99,
      failure_count: 1,
      success_rate: 99,
      status: 'degraded',
      avg_ttft_ms: 800,
      recent_health: {
        window_seconds: 900,
        min_samples: 10,
        status: 'degraded',
        sample_count: 100,
        success_count: 99,
        failure_count: 1,
        success_rate: 99,
        avg_ttft_ms: 800,
      },
      timeline: [{ status: 'degraded', success_count: 99, failure_count: 1, avg_ttft_ms: 800, bucket_start: '2026-01-01T00:00:00Z' }],
    },
  }
}

function mountGrid(cards: ChannelMonitorBoardCard[]) {
  const wrapper = mount(ChannelMonitorBoardGrid, {
    props: { cards, loading: false, incomplete: false },
    global: { stubs: { ProviderIcon: true } },
  })
  wrappers.push(wrapper)
  return wrapper
}

describe('ChannelMonitorBoardGrid', () => {
  it('renders real target labels and distinct active/passive metrics', () => {
    const wrapper = mountGrid([card(1, 1)])
    expect(wrapper.text()).toContain('Target 1')
    expect(wrapper.text()).toContain('model-1')
    expect(wrapper.text()).toContain('123 ms')
    expect(wrapper.text()).toContain('99.00%')
    expect(wrapper.text()).toContain('monitorDetails')
  })

  it('uses recent passive health instead of the long historical window for the headline', async () => {
    const item = card(1, 1)
    item.passive.success_count = 980
    item.passive.failure_count = 20
    item.passive.success_rate = 98
    item.passive.status = 'degraded'
    item.passive.recent_health = {
      window_seconds: 900,
      min_samples: 10,
      status: 'operational',
      sample_count: 14,
      success_count: 14,
      failure_count: 0,
      success_rate: 100,
      avg_ttft_ms: 820,
    }
    const wrapper = mountGrid([item])

    expect(wrapper.text()).toContain('channelStatus.board.recentRequestSuccessRate:{"minutes":15}')
    expect(wrapper.text()).toContain('100.00%')
    expect(wrapper.text()).toContain('channelStatus.board.windowSuccessRate:{"rate":"98.00"}')
    expect(wrapper.text()).toContain('channelStatus.board.windowSuccessRate:{"rate":"98.00"}')
    expect(wrapper.get('.mode.passive').element.parentElement?.className).not.toContain('text-amber')
  })

  it('preserves small upstream multiplier precision instead of rounding to two decimals', () => {
    const wrapper = mountGrid([card(1, 0.055)])

    expect(wrapper.get('.multiplier').text()).toContain('0.055x')
    expect(wrapper.get('.rate-range').text()).toContain('0.055x')
    expect(wrapper.text()).not.toContain('0.06x')
  })

  it('preserves the displayed order while streaming and applies current latency sort after completion', async () => {
    const slow = card(1, 1), fast = card(2, 1)
    slow.active[0].timeline[0].latency_ms = 900
    fast.active[0].timeline[0].latency_ms = 100
    const wrapper = mountGrid([slow, fast])
    await wrapper.setProps({ loading: true })
    const names = () => wrapper.findAll('.channel-card h3').map(node => node.text())
    expect(names()).toEqual(['Target 2', 'Target 1'])
    await wrapper.setProps({ loading: false })
    expect(names()).toEqual(['Target 2', 'Target 1'])
  })

  it('retains card DOM nodes and displayed order while refreshed card data arrives', async () => {
    const first = card(1, 1)
    const second = card(2, 1)
    const wrapper = mountGrid([first, second])
    const originalNodes = wrapper.findAll('.channel-card').map(node => node.element)
    const updatedFirst = { ...first, name: 'Target 1 refreshed' }
    const updatedSecond = { ...second, name: 'Target 2 refreshed' }

    await wrapper.setProps({ cards: [updatedFirst, updatedSecond], loading: true })

    expect(wrapper.findAll('.channel-card').map(node => node.element)).toEqual(originalNodes)
    expect(wrapper.findAll('.channel-card h3').map(node => node.text())).toEqual(['Target 1 refreshed', 'Target 2 refreshed'])

    await wrapper.setProps({ cards: [updatedFirst, updatedSecond] })
    expect(wrapper.findAll('.channel-card').map(node => node.element)).toEqual(originalNodes)
    expect(wrapper.findAll('.channel-card h3').map(node => node.text())).toEqual(['Target 1 refreshed', 'Target 2 refreshed'])
  })

  it('shows an animated end-of-board indicator while more stream batches are loading', async () => {
    const wrapper = mountGrid([card(1, 1)])

    expect(wrapper.find('[data-testid="channel-monitor-stream-loading"]').exists()).toBe(false)
    await wrapper.setProps({ loading: true })

    const indicator = wrapper.get('[data-testid="channel-monitor-stream-loading"]')
    expect(indicator.attributes('role')).toBe('status')
    expect(indicator.text()).toContain('channelStatus.board.loadingMore')
    expect(indicator.find('.stream-spinner').exists()).toBe(true)
  })

  it('sorts cards within each provider by the selected default multiplier', async () => {
    const wrapper = mountGrid([card(1, 0.8), card(2, 1.2)])
    await wrapper.get('button[aria-label="channelStatus.board.sort"]').trigger('click')
    const descending = wrapper.findAll('button').find(button => button.text() === 'channelStatus.board.rateDesc')
    expect(descending).toBeDefined()
    await descending!.trigger('click')
    const targets = wrapper.findAll('article').map(article => article.find('h3').text())
    expect(targets).toEqual(['Target 2', 'Target 1'])
  })

  it('keeps cards with missing observations and displays not-configured separately', () => {
    const missing = card(3, 1)
    missing.active_configured = false
    missing.active = []
    missing.passive.configured = false
    const wrapper = mountGrid([missing])
    expect(wrapper.text()).toContain('channelStatus.board.notConfigured')
    expect(wrapper.text()).toContain('Target 3')
  })

  it('preserves the selected platform while a refreshed stream is still arriving', async () => {
    const rows = [card(1, 1), { ...card(2, 1), provider: 'gemini' as const }]
    const wrapper = mountGrid(rows)
    await wrapper.get('button[data-provider="gemini"]').trigger('click')
    await wrapper.setProps({ cards: [], loading: true })
    await wrapper.setProps({ cards: [rows[0]] })
    await wrapper.setProps({ cards: rows, loading: false })
    expect(wrapper.get('button[data-provider="gemini"]').attributes('aria-pressed')).toBe('true')
    expect(wrapper.findAll('h3').map(node => node.text())).toEqual(['Target 2'])
  })

  it('offers every group platform in canonical order and keeps an empty selection after refresh', async () => {
    const wrapper = mountGrid([])
    expect(wrapper.findAll('button[data-provider]').map(button => button.attributes('data-provider'))).toEqual([
      'anthropic', 'openai', 'gemini', 'antigravity', 'grok', 'kimi', 'zhipu', 'deepseek',
      'ollama_cloud', 'minimax', 'opencode_go', 'typesafe', 'multimodal', 'command_code', 'cline', 'composite',
    ])
    const selected = wrapper.get('button[data-provider="composite"]')
    await selected.trigger('click')
    await wrapper.setProps({ cards: [card(1, 1)], loading: true })
    expect(wrapper.text()).not.toContain('channelStatus.empty.platform')
    await wrapper.setProps({ loading: false })
    expect(selected.attributes('aria-pressed')).toBe('true')
    expect(wrapper.find('article').exists()).toBe(false)
    expect(wrapper.text()).toContain('channelStatus.empty.platform')
  })

  it('marks partial batches as incomplete', () => {
    const wrapper = mount(ChannelMonitorBoardGrid, {
      props: { cards: [card(1, 1)], loading: true, incomplete: true },
      global: { stubs: { ProviderIcon: true } },
    })
    wrappers.push(wrapper)
    expect(wrapper.text()).toContain('channelStatus.board.incomplete')
  })
})

it('mounts only nearby timeline buckets and releases them on exit', async () => {
  let update!: IntersectionObserverCallback
  const unobserve = vi.fn()
  vi.stubGlobal('IntersectionObserver', class {
    constructor(callback: IntersectionObserverCallback) { update = callback }
    observe() {}
    disconnect() {}
    unobserve = unobserve
  })
  try {
    const wrapper = mountGrid(Array.from({ length: 200 }, (_, i) => card(i, 1)))
    expect(wrapper.findAll('.strip > span')).toHaveLength(0)
    const target = wrapper.get('.strip').element
    for (const isIntersecting of [true, false]) {
      update([{ target, isIntersecting } as IntersectionObserverEntry], {} as IntersectionObserver)
      await wrapper.vm.$nextTick()
      expect(wrapper.findAll('.strip > span')).toHaveLength(isIntersecting ? 2 : 0)
    }
    wrapper.unmount()
    wrappers.pop()
    expect(unobserve).toHaveBeenCalledTimes(400)
  } finally {
    vi.unstubAllGlobals()
  }
})
