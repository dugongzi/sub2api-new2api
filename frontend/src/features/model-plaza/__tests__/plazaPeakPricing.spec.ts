import { describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { createMemoryHistory, createRouter } from 'vue-router'
import ModelPlazaContent from '../presentation/widgets/ModelPlazaContent.vue'
import PlazaModelPricingTable from '../presentation/widgets/PlazaModelPricingTable.vue'
import {
  buildModelCatalog,
  sortModelCatalog,
  getTimePricingMultiplierAt,
  groupHasAnyPeakActiveNow,
  groupHasAnyPeakPricing,
  resolvePeakOffPeakSchedule
} from '../presentation/utils/plazaPricing'
import type {
  ModelPlazaGroup,
  ModelPlazaResponse,
  PlazaModel
} from '../data/datasources/modelPlazaDatasource'

vi.mock('vue-i18n', async () => {
  const actual = await vi.importActual<typeof import('vue-i18n')>('vue-i18n')
  return {
    ...actual,
    useI18n: () => ({
      t: (key: string, params?: Record<string, unknown>) =>
        params ? `${key}:${JSON.stringify(params)}` : key
    })
  }
})

vi.mock('@/common/composables/useClipboard', () => ({
  useClipboard: () => ({ copyToClipboard: vi.fn().mockResolvedValue(true) })
}))

function makeTokenModel(name: string, platform: string, input: number, output: number, extra: Partial<PlazaModel> = {}): PlazaModel {
  return {
    name,
    platform,
    pricing: {
      billing_mode: 'token',
      input_price: input,
      output_price: output,
      cache_write_price: null,
      cache_read_price: input * 0.1,
      image_input_price: null,
      image_output_price: null,
      per_request_price: null,
      intervals: []
    },
    official_pricing: {
      input_price: input,
      output_price: output,
      cache_write_price: null,
      cache_read_price: input * 0.1
    },
    ...extra
  }
}

function makeGroup(id: number, name: string, platform: string, rate: number, models: PlazaModel[], extra: Partial<ModelPlazaGroup> = {}): ModelPlazaGroup {
  return {
    id,
    name,
    description: `${name} desc`,
    platform,
    subscription_type: 'standard',
    rate_multiplier: rate,
    peak_rate_enabled: false,
    peak_start: '',
    peak_end: '',
    peak_rate_multiplier: 1,
    is_exclusive: false,
    image_rate_independent: false,
    image_rate_multiplier: 1,
    video_rate_independent: false,
    video_rate_multiplier: 1,
    models,
    ...extra
  }
}

describe('plazaPeakPricing & UI peak/off-peak display', () => {
  it('evaluates time_pricing periods with IANA timezone, weekdays_only, and midnight end', () => {
    const deepseekTP = {
      timezone: 'Asia/Shanghai',
      weekdays_only: true,
      periods: [
        { start_time: '09:00', end_time: '12:00', multiplier: 2 },
        { start_time: '14:00', end_time: '18:00', multiplier: 2 }
      ]
    }
    // Wednesday 2026-12-02 02:30 UTC == 10:30 Asia/Shanghai (weekday peak)
    expect(getTimePricingMultiplierAt(deepseekTP, new Date('2026-12-02T02:30:00Z'))).toBe(2)
    // Wednesday 2026-12-02 05:00 UTC == 13:00 Asia/Shanghai (weekday off-peak)
    expect(getTimePricingMultiplierAt(deepseekTP, new Date('2026-12-02T05:00:00Z'))).toBe(1)
    // Saturday 2026-12-05 02:30 UTC == 10:30 Asia/Shanghai (weekend -> off-peak)
    expect(getTimePricingMultiplierAt(deepseekTP, new Date('2026-12-05T02:30:00Z'))).toBe(1)

    // Off-peak discount schedule with end_time = 00:00 (24:00)
    const nightDiscount = {
      timezone: 'Asia/Shanghai',
      weekdays_only: false,
      periods: [{ start_time: '22:00', end_time: '00:00', multiplier: 0.5 }]
    }
    // 15:30 UTC == 23:30 Asia/Shanghai -> 0.5x discount
    expect(getTimePricingMultiplierAt(nightDiscount, new Date('2026-12-02T15:30:00Z'))).toBe(0.5)
  })

  it('computes valley and peak display prices for both group peak_rate and model time_pricing', () => {
    const dsModel = makeTokenModel('deepseek-v4-flash', 'deepseek', 1.5e-7, 6e-7)
    dsModel.pricing!.time_pricing = {
      timezone: 'Asia/Shanghai',
      weekdays_only: true,
      periods: [
        { start_time: '09:00', end_time: '12:00', multiplier: 2 },
        { start_time: '14:00', end_time: '18:00', multiplier: 2 }
      ]
    }
    const dsGroup = makeGroup(1, 'DeepSeek-Official', 'deepseek', 1, [dsModel])
    const subGroup = makeGroup(
      2,
      'Claude-Sub-Peak',
      'anthropic',
      0.5,
      [makeTokenModel('claude-sonnet-4-6', 'anthropic', 3e-6, 1.5e-5)],
      {
        subscription_type: 'subscription',
        peak_rate_enabled: true,
        peak_start: '14:00',
        peak_end: '18:00',
        peak_rate_multiplier: 2
      }
    )

    expect(groupHasAnyPeakPricing(dsGroup)).toBe(true)
    expect(groupHasAnyPeakPricing(subGroup)).toBe(true)

    // Off-peak moment: 2026-12-02 05:00 UTC == 13:00 Asia/Shanghai
    const offPeakNow = new Date('2026-12-02T05:00:00Z')
    const catalog = buildModelCatalog([dsGroup, subGroup], null, {
      realtimePeak: false,
      serverUtcOffset: '+08:00',
      now: offPeakNow,
      weekdaysOnlyLabel: '仅工作日'
    })

    const dsEntry = catalog.find((e) => e.key === 'deepseek-v4-flash')!
    expect(dsEntry.hasPeakOffPeak).toBe(true)
    expect(dsEntry.bestOffer.offPeakRate).toBe(1)
    expect(dsEntry.bestOffer.peakRate).toBe(2)
    expect(dsEntry.bestOffer.offPeakDisplayPrice).toBe('$0.15 / $0.60')
    expect(dsEntry.bestOffer.peakDisplayPrice).toBe('$0.30 / $1.20')
    expect(dsEntry.bestOffer.peakSchedule.summaryText).toContain('09:00-12:00 ×2')
    expect(dsEntry.bestOffer.peakSchedule.summaryText).toContain('仅工作日')

    const claudeEntry = catalog.find((e) => e.key === 'claude-sonnet-4-6')!
    expect(claudeEntry.hasPeakOffPeak).toBe(true)
    expect(claudeEntry.bestOffer.offPeakRate).toBe(0.5)
    expect(claudeEntry.bestOffer.peakRate).toBe(1)
    expect(claudeEntry.bestOffer.offPeakDisplayPrice).toBe('$1.50 / $7.50')
    expect(claudeEntry.bestOffer.peakDisplayPrice).toBe('$3.00 / $15.00')
    expect(claudeEntry.bestOffer.peakSchedule.summaryText).toContain('14:00-18:00 ×2')

    // Peak moment with realtimePeak=true applies time_pricing multiplier directly
    const peakNow = new Date('2026-12-02T02:30:00Z') // 10:30 Asia/Shanghai
    const liveCatalog = buildModelCatalog([dsGroup], null, {
      realtimePeak: true,
      serverUtcOffset: '+08:00',
      now: peakNow
    })
    expect(liveCatalog[0].hasPeakActive).toBe(true)
    expect(liveCatalog[0].bestOffer.effectiveRate).toBe(2)
    expect(liveCatalog[0].bestOffer.displayPrice).toBe('$0.30 / $1.20')
  })

  it('renders valley/peak summary, schedule, and dual prices in Model Catalog and Group Workbench', async () => {
    setActivePinia(createPinia())
    const router = createRouter({
      history: createMemoryHistory(),
      routes: [{ path: '/model-plaza', component: { template: '<div />' } }]
    })
    await router.push('/model-plaza')
    await router.isReady()

    const dsModel = makeTokenModel('deepseek-v4-flash', 'deepseek', 1.5e-7, 6e-7)
    dsModel.pricing!.time_pricing = {
      timezone: 'Asia/Shanghai',
      weekdays_only: true,
      periods: [
        { start_time: '09:00', end_time: '12:00', multiplier: 2 },
        { start_time: '14:00', end_time: '18:00', multiplier: 2 }
      ]
    }
    const response: ModelPlazaResponse = {
      description: '',
      groups: [makeGroup(11, 'DeepSeek-Pool', 'deepseek', 1, [dsModel])]
    }

    const wrapper = mount(ModelPlazaContent, {
      props: { response, loading: false, error: false },
      global: { plugins: [router] }
    })

    // Command bar peak toggle appears even when only model time_pricing is configured
    expect(wrapper.find('[data-testid="plaza-peak-toggle"]').exists()).toBe(true)
    // Summary row shows valley & peak prices right away
    const summaryPrice = wrapper.get('[data-testid="plaza-catalog-valley-peak-summary"]')
    expect(summaryPrice.text()).toContain('$0.15 / $0.60')
    expect(summaryPrice.text()).toContain('$0.30 / $1.20')

    // Expand offers -> shows schedule, valley/peak rate, and valley/peak prices
    await wrapper.get('[data-testid="plaza-catalog-expand-deepseek-v4-flash"]').trigger('click')
    expect(wrapper.get('[data-testid="plaza-offer-peak-schedule"]').text()).toContain('09:00-12:00 ×2')
    expect(wrapper.get('[data-testid="plaza-offer-valley-peak-rate"]').text()).toContain('"valley":1,"peak":2')
    const offerPriceText = wrapper.get('[data-testid="plaza-offer-valley-peak-price"]').text()
    expect(offerPriceText).toContain('$0.15 / $0.60')
    expect(offerPriceText).toContain('$0.30 / $1.20')

    // Group workbench pricing table shows dual valley/peak prices for group peak_rate too
    const tableWrapper = mount(PlazaModelPricingTable, {
      props: {
        models: [makeTokenModel('claude-sonnet-4-6', 'anthropic', 3e-6, 1.5e-5)],
        platform: 'anthropic',
        rateMultiplier: 0.5,
        peakRateEnabled: true,
        peakStart: '14:00',
        peakEnd: '18:00',
        peakRateMultiplier: 2,
        serverUtcOffset: '+08:00'
      }
    })
    const peakOffPeakCell = tableWrapper.get('[data-testid="plaza-peak-offpeak-price"]')
    expect(peakOffPeakCell.text()).toContain('$1.50')
    expect(peakOffPeakCell.text()).toContain('$3.00')
    expect(tableWrapper.text()).toContain('$7.50')
    expect(tableWrapper.text()).toContain('$15.00')

    // Schedule helper sanity check for off-peak discount
    const discountModel = makeTokenModel('nightly-model', 'openai', 2e-6, 8e-6)
    discountModel.pricing!.time_pricing = {
      timezone: 'Asia/Shanghai',
      periods: [{ start_time: '00:00', end_time: '08:00', multiplier: 0.5 }]
    }
    const schedule = resolvePeakOffPeakSchedule(
      { peak_rate_enabled: false, peak_start: '', peak_end: '', peak_rate_multiplier: 1 },
      discountModel,
      { now: new Date('2026-12-02T18:00:00Z') } // 02:00 Asia/Shanghai
    )
    expect(schedule.hasPeakOffPeak).toBe(true)
    expect(schedule.offPeakFactor).toBe(0.5)
    expect(schedule.peakFactor).toBe(1)
    expect(schedule.isOffPeakDiscountNow).toBe(true)
    // Night discount (< 1x) must NOT be misclassified as peak active (> 1x)
    const discountGroup = makeGroup(99, 'Night-Discount', 'openai', 1, [discountModel])
    expect(groupHasAnyPeakActiveNow(discountGroup, { now: new Date('2026-12-02T18:00:00Z') })).toBe(false)
  })
})

it('uses top-level model times, applies both rates once and reorders live offers and models', () => {
  const timed = makeTokenModel('alpha', 'openai', 1e-6, 2e-6, {
    time_pricing: { timezone: 'Asia/Shanghai', periods: [{ start_time: '09:00:10', end_time: '10:00:00', multiplier: 3 }] }
  })
  const group = makeGroup(1, 'Timed', 'openai', 5, [timed], {
    subscription_type: 'subscription', user_rate_multiplier: 0.5,
    peak_rate_enabled: true, peak_start: '01:00', peak_end: '02:00', peak_rate_multiplier: 2
  })
  const fixed = makeGroup(2, 'Fixed', 'openai', 1, [
    makeTokenModel('alpha', 'openai', 2e-6, 4e-6),
    makeTokenModel('beta', 'openai', 1.5e-6, 3e-6),
  ])
  const catalog = (time: string, realtimePeak = true) => sortModelCatalog(
    buildModelCatalog([group, fixed], undefined, {
      realtimePeak, serverUtcOffset: 'Z', now: new Date('2026-12-02T' + time + 'Z')
    }), 'price_asc')
  expect(catalog('01:00:09')[0].bestOffer.effectiveRate).toBe(1)
  const live = catalog('01:00:10')
  expect(live.map(m => m.name)).toEqual(['beta', 'alpha'])
  expect(live[1].offers.map(o => o.group.id)).toEqual([2, 1])
  expect(live[1].offers[1].effectiveRate).toBe(3)
  expect(live[1].offers[1].paidCacheReadPerMillion).toBeCloseTo(0.3)
  expect(catalog('01:00:10', false)[0].bestOffer.effectiveRate).toBe(0.5)
  expect(catalog('02:00:00')[0].bestOffer.effectiveRate).toBe(0.5)
  group.peak_start = '03:00'
  group.peak_end = '05:00'
  const disjoint = resolvePeakOffPeakSchedule(group, timed, { serverUtcOffset: 'Z' })
  expect(disjoint.peakFactor).toBe(3)
  expect(disjoint.offPeakFactor).toBe(1)
})

it('refreshes a live quote on the second boundary without refetching the catalog', async () => {
  setActivePinia(createPinia())
  const router = createRouter({
    history: createMemoryHistory(), routes: [{ path: '/model-plaza', component: { template: '<div />' } }]
  })
  await router.push('/model-plaza?peak=1')
  await router.isReady()
  const model = makeTokenModel('timed', 'openai', 1e-6, 2e-6, {
    time_pricing: { timezone: 'UTC', periods: [{ start_time: '01:00:10', end_time: '01:00:11', multiplier: 2 }] }
  })
  const response = { description: '', groups: [makeGroup(1, 'Test', 'openai', 1, [model])] }
  vi.useFakeTimers()
  vi.setSystemTime(new Date('2026-12-02T01:00:09Z'))
  const wrapper = mount(ModelPlazaContent, {
    props: { response, loading: false, error: false }, global: { plugins: [router] }
  })
  try {
    const price = () => wrapper.get('[data-testid="plaza-catalog-row"] .text-primary-700.tabular-nums').text()
    expect(price()).toContain('$1.00 / $2.00')
    await vi.advanceTimersByTimeAsync(1000)
    expect(price()).toContain('$2.00 / $4.00')
    await vi.advanceTimersByTimeAsync(1000)
    expect(price()).toContain('$1.00 / $2.00')
  } finally {
    wrapper.unmount()
    vi.useRealTimers()
  }
})

it.each([true, false])('applies the base model price for the entire configured local date (weekdays_only=%s)', weekdays => {
  const schedule = {
    timezone: 'Asia/Shanghai',
    weekdays_only: weekdays,
    off_peak_dates: ['2026-10-01'],
    periods: [
      { start_time: '00:00', end_time: '12:00', multiplier: 2 },
      { start_time: '12:00', end_time: '00:00', multiplier: 0.5 }
    ]
  }
  const at = (instant: string) => getTimePricingMultiplierAt(schedule, new Date(instant))
  expect(at('2026-09-30T15:59:59Z')).toBe(0.5)
  expect(at('2026-09-30T16:00:00Z')).toBe(1)
  expect(at('2026-10-01T03:59:59Z')).toBe(1)
  expect(at('2026-10-01T15:59:59Z')).toBe(1)
  expect(at('2026-10-01T16:00:00Z')).toBe(2)
})

it('applies holiday pricing once across both response shapes, without disabling the independent group rate', () => {
  const now = new Date('2026-10-01T01:15:00Z')
  const schedule = {
    timezone: 'Asia/Shanghai', weekdays_only: true, off_peak_dates: ['2026-10-01'],
    periods: [{ start_time: '09:00', end_time: '12:00', multiplier: 2 }]
  }
  const top = makeTokenModel('deepseek-flash', 'deepseek', 1e-6, 2e-6, { time_pricing: schedule, currency: 'CNY' })
  const nested = makeTokenModel('nested', 'deepseek', 1e-6, 2e-6)
  nested.pricing!.time_pricing = schedule
  const group = makeGroup(1, 'Subscriptions', 'deepseek', 5, [top, nested], {
    subscription_type: 'subscription', user_rate_multiplier: 0.5,
    peak_rate_enabled: true, peak_rate_multiplier: 3, peak_start: '09:00', peak_end: '12:00'
  })
  const options = { realtimePeak: true, serverUtcOffset: '+08:00', now }
  const live = buildModelCatalog([group], undefined, options)
  for (const entry of live) {
    expect(entry.bestOffer.effectiveRate).toBe(1.5)
    expect(entry.bestOffer.peakSchedule.liveTimePricingMultiplier).toBe(1)
    expect(entry.bestOffer.peakSchedule.summaryText).toContain('2026-10-01')
  }
  expect(live.find(entry => entry.name === top.name)?.bestOffer.displayPrice).toBe('¥1.50 / ¥3.00')
  group.peak_rate_enabled = false
  expect(groupHasAnyPeakActiveNow(group, options)).toBe(false)
})
