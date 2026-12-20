import { BILLING_MODE_TOKEN } from '@/core/constants/channel'
import { formatPeakRateWindow, hasPeakRate, serverTimezoneLabel } from '@/core/utils/peak-rate'
import type { PlazaTimePricing } from '../../data/datasources/modelPlazaDatasource'
import type { ModelPlazaGroup, PlazaModel } from '../../data/datasources/modelPlazaDatasource'

export interface PeakPricingOptions {
  realtimePeak?: boolean
  serverUtcOffset?: string | null
  now?: Date
}

export interface PeakOffPeakSchedule {
  /** True when group peak_rate or model time_pricing produces distinct time-based pricing. */
  hasPeakOffPeak: boolean
  hasGroupPeak: boolean
  hasTimePricing: boolean
  isGroupPeakActive: boolean
  isTimePricingActive: boolean
  liveTimePricingMultiplier: number
  /** Combined live time-of-day multiplier factor right now (groupPeakFactor * timePricingFactor). */
  liveFactor: number
  /** True when currently in a peak (higher-priced) period. */
  isPeakActiveNow: boolean
  /** True when currently in a discounted (< 1x) off-peak period. */
  isOffPeakDiscountNow: boolean
  /** Lowest recurring factor (off-peak / valley). */
  offPeakFactor: number
  /** Highest recurring factor (peak). */
  peakFactor: number
  groupPeakWindowText: string
  timePricingWindowText: string
  /** Combined human-readable schedule summary. */
  summaryText: string
}

const WEEKEND_SHORT_NAMES = new Set(['sat', 'sun'])

/** Parses "+08:00" / "-05:30" / "Z" into UTC offset minutes. */
export function parseUtcOffsetMinutes(utcOffset?: string | null): number | null {
  if (!utcOffset) return null
  const trimmed = utcOffset.trim().toUpperCase()
  if (trimmed === 'Z' || trimmed === '+00:00' || trimmed === '-00:00') return 0
  const m = /^([+-])(\d{2}):?(\d{2})$/.exec(trimmed)
  if (!m) return null
  const sign = m[1] === '-' ? -1 : 1
  const hours = Number(m[2])
  const mins = Number(m[3])
  if (Number.isNaN(hours) || Number.isNaN(mins) || hours > 14 || mins >= 60) return null
  return sign * (hours * 60 + mins)
}

export function parseHHMMToMinutes(hhmm?: string | null, allowEndMidnight = false): number | null {
  if (!hhmm) return null
  const trimmed = hhmm.trim()
  if (allowEndMidnight && (trimmed === '00:00' || trimmed === '24:00')) {
    return 24 * 60
  }
  const m = /^(\d{1,2}):(\d{2})$/.exec(trimmed)
  if (!m) return null
  const h = Number(m[1])
  const min = Number(m[2])
  if (h < 0 || h > 23 || min < 0 || min > 59) return null
  return h * 60 + min
}

function parsePeriodSeconds(value: string, end = false): number | null {
  if (end && (value === '00:00' || value === '00:00:00')) return 86400
  const match = /^(\d{2}):(\d{2})(?::(\d{2}))?$/.exec(value)
  if (!match) return null
  const [, hours, minutes, seconds = '0'] = match
  if (+hours > 23 || +minutes > 59 || +seconds > 59) return null
  return +hours * 3600 + +minutes * 60 + +seconds
}

function roundFactor(n: number): number {
  return Number(n.toFixed(10))
}

/**
 * Evaluates whether a group's peak window [peak_start, peak_end) is currently active
 * in the server timezone (`server_utc_offset`). Falls back to local time if offset is absent.
 */
export function isPeakRateActiveNow(
  group: Pick<ModelPlazaGroup, 'peak_rate_enabled' | 'peak_start' | 'peak_end' | 'peak_rate_multiplier'>,
  serverUtcOffset?: string | null,
  now: Date = new Date()
): boolean {
  if (!hasPeakRate(group)) return false
  const startMin = parseHHMMToMinutes(group.peak_start)
  const endMin = parseHHMMToMinutes(group.peak_end)
  if (startMin == null || endMin == null || endMin <= startMin) return false

  const offsetMinutes = parseUtcOffsetMinutes(serverUtcOffset)
  let currentMinutes: number
  if (offsetMinutes != null) {
    const shifted = new Date(now.getTime() + offsetMinutes * 60_000)
    currentMinutes = shifted.getUTCHours() * 60 + shifted.getUTCMinutes()
  } else {
    currentMinutes = now.getHours() * 60 + now.getMinutes()
  }
  return currentMinutes >= startMin && currentMinutes < endMin
}

export function modelTimePricing(model?: Pick<PlazaModel, 'pricing' | 'time_pricing'> | null) {
  return model?.time_pricing ?? model?.pricing?.time_pricing
}

export function hasModelTimePricing(model?: Pick<PlazaModel, 'pricing' | 'time_pricing'> | null): boolean {
  return Boolean(modelTimePricing(model)?.periods?.length)
}

const formatters = new Map<string, Intl.DateTimeFormat>()

function zonedClockAt(timezone: string, now: Date): { date: string; weekday: string; seconds: number } | null {
  const tz = timezone?.trim()
  if (!tz) return null
  try {
    const fmt = formatters.get(tz) ?? new Intl.DateTimeFormat('en-US', {
      timeZone: tz,
      year: 'numeric', month: '2-digit', day: '2-digit',
      weekday: 'short',
      hour: '2-digit',
      minute: '2-digit',
      second: '2-digit',
      hourCycle: 'h23'
    })
    if (formatters.size < 128) formatters.set(tz, fmt)
    const parts = fmt.formatToParts(now)
    let year = '', month = '', day = ''
    let weekday = ''
    let hour = 0
    let minute = 0
    let second = 0
    for (const part of parts) {
      if (part.type === 'year') year = part.value
      else if (part.type === 'month') month = part.value
      else if (part.type === 'day') day = part.value
      else if (part.type === 'weekday') weekday = part.value.toLowerCase()
      else if (part.type === 'hour') hour = Number(part.value) % 24
      else if (part.type === 'minute') minute = Number(part.value)
      else if (part.type === 'second') second = Number(part.value)
    }
    if (Number.isNaN(hour) || Number.isNaN(minute) || Number.isNaN(second)) return null
    return { date: `${year}-${month}-${day}`, weekday, seconds: hour * 3600 + minute * 60 + second }
  } catch {
    return null
  }
}

/**
 * Evaluates a model's `time_pricing` multiplier at `now` in its configured IANA timezone.
 * Mirrors backend `ChannelTimePricing.MultiplierAt`: half-open [start, end), end=00:00 means 24:00,
 * weekdays_only skips Saturday/Sunday.
 */
export function getTimePricingMultiplierAt(
  tp?: PlazaTimePricing | null,
  now: Date = new Date()
): number {
  if (!tp || !tp.periods?.length) return 1
  const clock = zonedClockAt(tp.timezone, now)
  if (!clock) return 1
  if (tp.off_peak_dates?.includes(clock.date)) return 1
  if (tp.weekdays_only && WEEKEND_SHORT_NAMES.has(clock.weekday)) {
    return 1
  }
  for (const period of tp.periods) {
    const startMin = parsePeriodSeconds(period.start_time)
    const endMin = parsePeriodSeconds(period.end_time, true)
    if (startMin == null || endMin == null || endMin <= startMin) continue
    if (clock.seconds >= startMin && clock.seconds < endMin) {
      return Math.max(0, period.multiplier)
    }
  }
  return 1
}

export function formatOffPeakDates(tp?: PlazaTimePricing | null): string {
  return tp?.off_peak_dates?.length ? ` · ${tp.off_peak_dates.join(', ')} ×1` : ''
}

export function formatTimePricingSummary(
  tp?: PlazaTimePricing | null,
  weekdaysOnlyLabel?: string
): string {
  if (!tp || !tp.periods?.length) return ''
  const periods = tp.periods.map((p) => `${p.start_time}-${p.end_time} ×${p.multiplier}`).join(', ')
  const scope = tp.weekdays_only && weekdaysOnlyLabel ? ` ${weekdaysOnlyLabel}` : ''
  return `${periods} (${tp.timezone})${scope}${formatOffPeakDates(tp)}`
}

// Evaluate the union of boundaries in model-local seconds. Multiplying two
// independent maxima would quote a price that never occurs for disjoint windows.
function combinedBounds(
  tp: PlazaTimePricing,
  group: Pick<ModelPlazaGroup, 'peak_start' | 'peak_end'>,
  groupFactor: number,
  offset: string | null | undefined,
  now: Date
) {
  const clock = zonedClockAt(tp.timezone, now)
  if (!clock) return { min: Math.min(1, groupFactor), max: Math.max(1, groupFactor) }
  const day = 86400
  const localOffset = parseUtcOffsetMinutes(offset) ?? -now.getTimezoneOffset()
  const shift = now.getUTCHours() * 3600 + now.getUTCMinutes() * 60 + now.getUTCSeconds()
    + localOffset * 60 - clock.seconds
  const start = (parseHHMMToMinutes(group.peak_start) ?? 0) * 60
  const end = (parseHHMMToMinutes(group.peak_end) ?? 0) * 60
  const wrap = (n: number) => ((n % day) + day) % day
  const boundaries = new Set([0, wrap(start - shift), wrap(end - shift)])
  const windows = tp.periods.flatMap(period => {
    const from = parsePeriodSeconds(period.start_time)
    const to = parsePeriodSeconds(period.end_time, true)
    if (from == null || to == null || to <= from) return []
    boundaries.add(from)
    boundaries.add(wrap(to))
    return [{ from, to, multiplier: period.multiplier }]
  })
  const hasBaseDay = tp.weekdays_only || !!tp.off_peak_dates?.length
  let min = Infinity
  let max = -Infinity
  for (const t of boundaries) {
    const server = wrap(t + shift)
    const peak = server >= start && server < end ? groupFactor : 1
    const model = windows.find(w => t >= w.from && t < w.to)?.multiplier ?? 1
    min = Math.min(min, peak * model, hasBaseDay ? peak : Infinity)
    max = Math.max(max, peak * model, hasBaseDay ? peak : -Infinity)
  }
  return { min, max }
}

export function resolvePeakOffPeakSchedule(
  group: Pick<ModelPlazaGroup, 'peak_rate_enabled' | 'peak_start' | 'peak_end' | 'peak_rate_multiplier'>,
  model?: Pick<PlazaModel, 'pricing' | 'time_pricing'> | null,
  options?: PeakPricingOptions,
  weekdaysOnlyLabel?: string
): PeakOffPeakSchedule {
  const mode = model?.pricing?.billing_mode || BILLING_MODE_TOKEN
  const isToken = mode === BILLING_MODE_TOKEN
  const now = options?.now ?? new Date()

  const hasGroupPeak = isToken && hasPeakRate(group)
  const isGroupPeakActive = hasGroupPeak && isPeakRateActiveNow(group, options?.serverUtcOffset, now)
  const groupMult = hasGroupPeak ? Math.max(0, group.peak_rate_multiplier ?? 1) : 1
  const groupOffPeakFactor = hasGroupPeak ? Math.min(1, groupMult) : 1
  const groupPeakFactor = hasGroupPeak ? Math.max(1, groupMult) : 1
  const liveGroupFactor = isGroupPeakActive ? groupMult : 1
  const groupPeakWindowText = hasGroupPeak
    ? formatPeakRateWindow(group, serverTimezoneLabel(options?.serverUtcOffset))
    : ''

  const tp = isToken ? modelTimePricing(model) ?? null : null
  const hasTimePricing = Boolean(tp && tp.periods?.length)
  const liveTimePricingMultiplier = hasTimePricing ? getTimePricingMultiplierAt(tp, now) : 1
  const isTimePricingActive = hasTimePricing && Math.abs(liveTimePricingMultiplier - 1) > 1e-9
  const bounds = hasTimePricing && tp
    ? combinedBounds(tp, group, groupMult, options?.serverUtcOffset, now)
    : { min: groupOffPeakFactor, max: groupPeakFactor }
  const timePricingWindowText = hasTimePricing ? formatTimePricingSummary(tp, weekdaysOnlyLabel) : ''

  const offPeakFactor = roundFactor(bounds.min)
  const peakFactor = roundFactor(bounds.max)
  const liveFactor = roundFactor(liveGroupFactor * liveTimePricingMultiplier)
  const hasPeakOffPeak = (hasGroupPeak || hasTimePricing) && Math.abs(peakFactor - offPeakFactor) > 1e-9

  const isPeakActiveNow = liveFactor > 1 + 1e-9
  const isOffPeakDiscountNow = !isPeakActiveNow && hasPeakOffPeak && liveFactor < 1 - 1e-9

  const parts = [groupPeakWindowText, timePricingWindowText].filter(Boolean)
  return {
    hasPeakOffPeak,
    hasGroupPeak,
    hasTimePricing,
    isGroupPeakActive,
    isTimePricingActive,
    liveTimePricingMultiplier,
    liveFactor,
    isPeakActiveNow,
    isOffPeakDiscountNow,
    offPeakFactor,
    peakFactor,
    groupPeakWindowText,
    timePricingWindowText,
    summaryText: parts.join(' · ')
  }
}

export function groupHasAnyPeakPricing(group: ModelPlazaGroup): boolean {
  if (hasPeakRate(group)) return true
  return (group.models ?? []).some(
    (m) => (m.pricing?.billing_mode || BILLING_MODE_TOKEN) === BILLING_MODE_TOKEN && hasModelTimePricing(m)
  )
}

export function groupHasAnyPeakActiveNow(group: ModelPlazaGroup, options?: PeakPricingOptions): boolean {
  if (!groupHasAnyPeakPricing(group)) return false
  const now = options?.now ?? new Date()
  const peak = isPeakRateActiveNow(group, options?.serverUtcOffset, now) ? group.peak_rate_multiplier : 1
  return group.models.some(model =>
    (model.pricing?.billing_mode || BILLING_MODE_TOKEN) === BILLING_MODE_TOKEN &&
    peak * getTimePricingMultiplierAt(modelTimePricing(model), now) > 1 + 1e-9
  )
}
