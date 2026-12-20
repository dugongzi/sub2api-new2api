/**
 * Model Plaza API（公开端点，可匿名访问）
 * 以分组为中心的模型价目：分组信息 + 模型渠道定价 + LiteLLM 官方参考价。
 * 带 token 请求时后端会额外返回专属分组与用户专属倍率。
 */

import { apiClient } from '@/core/networks/client'
import type { UserPricingInterval, UserSupportedModelPricing } from '@/features/channels-user/data/datasources/channelsUserDatasource'

/** Some providers send tier multipliers alongside or instead of absolute token prices. */
export interface PlazaPricingInterval extends UserPricingInterval {
  input_multiplier?: number | null
  output_multiplier?: number | null
  cache_write_multiplier?: number | null
  cache_read_multiplier?: number | null
}

type PlazaPricing = Omit<UserSupportedModelPricing, 'intervals'> & { intervals: PlazaPricingInterval[] }

/** LiteLLM 官方参考价（USD per token，字段缺失 = 官方数据未覆盖）。 */
export interface PlazaOfficialPricing {
  currency?: string
  input_price: number | null
  output_price: number | null
  /** 5m 缓存写入（= LiteLLM cache_creation）。 */
  cache_write_price: number | null
  /** 1h 缓存写入（LiteLLM cache_creation_above_1hr），多数模型缺失。 */
  cache_write_1h_price?: number | null
  /** OpenAI 12h 缓存写入价；仅在上游/价卡明确给出时存在。 */
  cache_write_12h_price?: number | null
  cache_read_price: number | null
  /** 官方长上下文阶梯，仅多档模型给出（不受分组开关影响）。 */
  intervals?: UserPricingInterval[]
}

/**
 * 多档时的计价基准：
 * - whole_request：整单按所在档单价计价（目录阶梯、渠道区间）；
 * - marginal：仅超出阈值的部分按该档单价计价（平台旧规则）。
 */
export type PlazaLongContextBasis = 'whole_request' | 'marginal'

/** 分时倍率时段：配置时区当天 [start_time, end_time) 内整单实付乘 multiplier。 */
export interface PlazaTimePricingPeriod {
  start_time: string
  end_time: string
  multiplier: number
}

/** 计费会生效的分时倍率（仅倍率 ≠ 1 的时段，已按开始时间升序）。 */
export interface PlazaTimePricing {
  /** IANA 时区名，如 Asia/Shanghai。 */
  timezone: string
  /** true 时时段仅周一至周五生效，周末整天按标准价计费。 */
  weekdays_only?: boolean
  /** 配置时区内的 YYYY-MM-DD，全天按模型基础价。 */
  off_peak_dates?: string[]
  periods: PlazaTimePricingPeriod[]
}

/** 模型能力元信息（compact=1 顶层去重返回）。 */
export interface PlazaModelCapabilities {
  mode?: string
  supports_prompt_caching?: boolean
  long_context_threshold?: number
  supports_vision?: boolean
  supports_reasoning?: boolean
}

export interface PlazaModel {
  currency?: string
  name: string
  platform: string
  /** 实收口径的展示定价：档位均为标准时段价。 */
  pricing: PlazaPricing | null
  official_pricing: PlazaOfficialPricing | null
  /** 仅多档模型返回。 */
  long_context_basis?: PlazaLongContextBasis
  /** 仅配置了分时倍率的模型返回。 */
  time_pricing?: PlazaTimePricing
}

export interface ModelPlazaGroup {
  id: number
  name: string
  description: string
  platform: string
  /** 'standard' | 'subscription' */
  subscription_type: string
  rate_multiplier: number
  /** 管理端配置的排序优先级（数值越小越靠前）。 */
  sort_order?: number
  /** 登录且管理员为该用户配了专属倍率时返回；生效倍率 = user_rate ?? rate_multiplier。 */
  user_rate_multiplier?: number
  peak_rate_enabled: boolean
  peak_start: string
  peak_end: string
  peak_rate_multiplier: number
  is_exclusive: boolean
  /** 图片计费模型使用独立倍率，不取分组或用户专属倍率。 */
  image_rate_independent: boolean
  image_rate_multiplier: number
  video_rate_independent?: boolean
  video_rate_multiplier?: number
  /** 分组是否启用长上下文阶梯计费；false 时实付列只展示最低档，官方阶梯仅供参考。 */
  long_context_pricing_enabled: boolean
  models: PlazaModel[]
}

export interface ModelPlazaResponse {
  /** 管理员配置的全局价格说明（Markdown）。 */
  description: string
  health_enabled?: boolean
  /** compact=1 返回的顶层官方参考价字典（key = lowercase(model.name)）。 */
  official_catalog?: Record<string, PlazaOfficialPricing | null>
  /** compact=1 返回的顶层模型能力字典（key = lowercase(model.name)）。 */
  model_capabilities?: Record<string, PlazaModelCapabilities | null>
  groups: ModelPlazaGroup[]
}

export type PlazaHealthStatus = 'healthy' | 'degraded' | 'unhealthy' | 'idle'

export interface PlazaModelHealth {
  status: PlazaHealthStatus
  success_rate: number | null
  p50_ttft_ms: number | null
  p95_ttft_ms: number | null
  avg_tps: number | null
  avg_duration_ms: number | null
  sample_count: number
  window_used: '15m' | '60m' | string
  buckets_6h: string
}

export interface PlazaGroupHealth {
  status: PlazaHealthStatus
  success_rate: number | null
  p50_ttft_ms: number | null
  sample_count: number
  window_used: '15m' | '60m' | string
  degraded_models: number
  unhealthy_models: number
  buckets_6h: string
  models: Record<string, PlazaModelHealth>
}

export interface PlazaHealthSnapshot {
  updated_at: string
  trend_updated_at?: string
  groups: Record<string, PlazaGroupHealth>
}

/** 将 compact=1 响应中顶层 official_catalog O(1) 还原到每个模型条目的 official_pricing。 */
export function hydrateModelPlazaResponse(raw: ModelPlazaResponse): ModelPlazaResponse {
  const catalog = raw.official_catalog
  if (!catalog) {
    return raw
  }
  const groups = (raw.groups ?? []).map((group) => ({
    ...group,
    models: (group.models ?? []).map((model) => {
      if (model.official_pricing !== undefined) {
        return model
      }
      const key = model.name.trim().toLowerCase()
      return {
        ...model,
        official_pricing: catalog[key] ?? null
      }
    })
  }))
  return {
    ...raw,
    groups
  }
}

/** 获取模型广场数据（默认使用 compact=1 载荷去重模式）。开关未启用时后端返回 404。 */
export async function getModelPlaza(options?: {
  signal?: AbortSignal
  compact?: boolean
}): Promise<ModelPlazaResponse> {
  const useCompact = options?.compact !== false
  const { data } = await apiClient.get<ModelPlazaResponse>('/model-plaza', {
    params: useCompact ? { compact: 1 } : undefined,
    signal: options?.signal
  })
  return hydrateModelPlazaResponse(data)
}

/** 获取模型广场各可见分组/模型的被动健康度与性能快照。 */
export async function getModelPlazaHealth(options?: {
  signal?: AbortSignal
}): Promise<PlazaHealthSnapshot> {
  const { data } = await apiClient.get<PlazaHealthSnapshot>('/model-plaza/health', {
    signal: options?.signal
  })
  return data
}

export const modelPlazaAPI = { getModelPlaza, getModelPlazaHealth }

export default modelPlazaAPI

export interface PlazaEstimateInput {
  count?: number
  duration_seconds?: number
  size_tier?: string
  group_id: number
  model: string
  platform: string
  input_tokens: number
  output_tokens: number
  cache_read_tokens: number
  cache_write_tokens: number
  cache_write_1h_tokens: number
  cache_write_12h_tokens: number
}
export interface PlazaEstimate {
  units?: number
  billing_mode?: string
  input_cost: number
  output_cost: number
  cache_write_cost: number
  cache_read_cost: number
  total_cost: number
  group_rate: number
  peak_multiplier: number
  time_multiplier: number
  context_tokens: number
  context_tier: string
  pricing_at: string
}
export async function estimateModelPlaza(input: PlazaEstimateInput, signal?: AbortSignal): Promise<PlazaEstimate> {
  const { data } = await apiClient.post<PlazaEstimate>('/model-plaza/estimate', input, { signal })
  return data
}
