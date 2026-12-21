import type {
  AccountStatsPricingRule,
  Channel,
  ChannelModelPricing,
} from '@/features/admin-channels/data/datasources/adminChannelsDatasource'
import {
  apiIntervalsToForm,
  apiTimePricingToForm,
  formIntervalsToAPI,
  formReasoningEffortMultipliersToAPI,
  formTimePricingToAPI,
  mTokToPerToken,
  perTokenToMTok,
  validateReasoningEffortMultipliers,
  type PricingFormEntry,
} from '@/features/admin-channels/presentation/adminChannelSignals'
import type { AdminGroup, GroupPlatform } from '@/types'

export interface FormPricingRule {
  name: string
  group_ids: number[]
  account_ids: number[]
  pricing: PricingFormEntry[]
}

export interface PlatformSection {
  platform: string
  enabled: boolean
  collapsed: boolean
  group_ids: number[]
  model_mapping: Record<string, string>
  model_pricing: PricingFormEntry[]
  web_search_emulation: boolean
  codex_video_read_bridge?: 'inherit' | 'enabled' | 'disabled'
  codex_image_generation_bridge: boolean
  bedrock_cc_compat: boolean
  account_stats_pricing_rules: FormPricingRule[]
}

export interface ChannelAPIFields {
  group_ids: number[]
  model_pricing: ChannelModelPricing[]
  model_mapping: Record<string, Record<string, string>>
  features_config: Record<string, unknown>
}

export const channelPlatformOrder: GroupPlatform[] = [
  'anthropic',
  'openai',
  'gemini',
  'antigravity',
  'grok',
  'kimi',
  'zhipu',
  'deepseek',
  'minimax',
  'ollama_cloud',
  'opencode_go',
  'typesafe',
  'command_code',
  'cline',
  'multimodal',
]

// Keep the channel editor aligned with the platform dimensions it currently
// renders. Unknown dimensions remain preserved in features_config so an older
// UI cannot erase settings written by a newer API client.
export const WEB_SEARCH_EMULATION_PLATFORMS: ReadonlySet<string> = new Set([
  'anthropic',
  'openai',
  'command_code',
  'opencode_go',
  'minimax',
  'zhipu',
])

function pricingFormEntryToAPI(
  entry: PricingFormEntry,
  platform: string,
): ChannelModelPricing {
  return {
    platform,
    models: entry.models,
    billing_mode: entry.billing_mode,
    input_price: mTokToPerToken(entry.input_price),
    output_price: mTokToPerToken(entry.output_price),
    cache_write_price: mTokToPerToken(entry.cache_write_price),
    cache_write_1h_price: mTokToPerToken(entry.cache_write_1h_price),
    cache_write_12h_price: mTokToPerToken(entry.cache_write_12h_price),
    cache_read_price: mTokToPerToken(entry.cache_read_price),
    fast_multiplier:
      entry.fast_multiplier != null && entry.fast_multiplier !== ''
        ? Number(entry.fast_multiplier)
        : null,
    flex_multiplier:
      entry.flex_multiplier != null && entry.flex_multiplier !== ''
        ? Number(entry.flex_multiplier)
        : null,
    // 上游 W frontend/src/views/admin/ChannelsView.vue:1163
    ultrafast_multiplier:
      entry.ultrafast_multiplier != null && entry.ultrafast_multiplier !== ''
        ? Number(entry.ultrafast_multiplier)
        : null,
    reasoning_effort_multipliers: formReasoningEffortMultipliersToAPI(
      entry.reasoning_effort_multipliers,
    ),
    image_input_price: mTokToPerToken(entry.image_input_price),
    image_output_price: mTokToPerToken(entry.image_output_price),
    ...(entry.inherit_catalog_image_prices === true ? { inherit_catalog_image_prices: true } : {}),
    per_request_price:
      entry.per_request_price != null && entry.per_request_price !== ''
        ? Number(entry.per_request_price)
        : null,
    intervals: formIntervalsToAPI(entry.intervals || []),
    time_pricing: formTimePricingToAPI(entry.time_pricing),
  }
}

function pricingAPIEntryToForm(
  entry: ChannelModelPricing,
  cloneModels = false,
): PricingFormEntry {
  return {
    models: cloneModels ? [...(entry.models || [])] : entry.models || [],
    billing_mode: entry.billing_mode,
    input_price: perTokenToMTok(entry.input_price),
    output_price: perTokenToMTok(entry.output_price),
    cache_write_price: perTokenToMTok(entry.cache_write_price),
    cache_write_1h_price: perTokenToMTok(entry.cache_write_1h_price),
    cache_write_12h_price: perTokenToMTok(entry.cache_write_12h_price),
    cache_read_price: perTokenToMTok(entry.cache_read_price),
    fast_multiplier: entry.fast_multiplier,
    flex_multiplier: entry.flex_multiplier,
    // 上游 W frontend/src/views/admin/ChannelsView.vue:1258
    ultrafast_multiplier: entry.ultrafast_multiplier,
    reasoning_effort_multipliers: entry.reasoning_effort_multipliers
      ? { ...entry.reasoning_effort_multipliers }
      : null,
    image_input_price: perTokenToMTok(entry.image_input_price),
    image_output_price: perTokenToMTok(entry.image_output_price),
    inherit_catalog_image_prices: entry.inherit_catalog_image_prices === true,
    per_request_price: entry.per_request_price,
    intervals: apiIntervalsToForm(entry.intervals || []),
    time_pricing: apiTimePricingToForm(entry.time_pricing),
  }
}

export function buildAccountStatsPricingRules(
  sections: PlatformSection[],
): AccountStatsPricingRule[] {
  const rules: AccountStatsPricingRule[] = []
  for (const section of sections) {
    if (!section.enabled) continue
    for (const rule of section.account_stats_pricing_rules) {
      rules.push({
        name: rule.name,
        group_ids: rule.group_ids,
        account_ids: rule.account_ids,
        pricing: rule.pricing
          .filter(entry => entry.models.length > 0)
          .map(entry => pricingFormEntryToAPI(entry, section.platform)),
      })
    }
  }
  return rules
}

export function buildChannelAPIFields(
  sections: PlatformSection[],
  existingFeaturesConfig?: Record<string, unknown>,
): ChannelAPIFields {
  const groupIds: number[] = []
  const modelPricing: ChannelModelPricing[] = []
  const modelMapping: Record<string, Record<string, string>> = {}
  const featuresConfig: Record<string, unknown> = existingFeaturesConfig
    ? { ...existingFeaturesConfig }
    : {}

  for (const section of sections) {
    if (!section.enabled) continue
    groupIds.push(...section.group_ids)

    if (Object.keys(section.model_mapping).length > 0) {
      modelMapping[section.platform] = { ...section.model_mapping }
    }

    for (const entry of section.model_pricing) {
      if (entry.models.length === 0) continue
      modelPricing.push(pricingFormEntryToAPI(entry, section.platform))
    }
  }

  const existingWebSearchEmulation = existingFeaturesConfig?.web_search_emulation
  const webSearchEmulation: Record<string, unknown> =
    existingWebSearchEmulation && typeof existingWebSearchEmulation === 'object'
      ? { ...(existingWebSearchEmulation as Record<string, unknown>) }
      : {}
  let webSearchTouched = false
  const codexImageGenerationBridge: Record<string, boolean> = {}
  for (const section of sections) {
    if (WEB_SEARCH_EMULATION_PLATFORMS.has(section.platform)) {
      webSearchEmulation[section.platform] = section.enabled ? !!section.web_search_emulation : false
      webSearchTouched = true
    }
    if (!section.enabled) continue
    if (section.platform === 'openai') {
      codexImageGenerationBridge[section.platform] = !!section.codex_image_generation_bridge
    }
  }

  if (webSearchTouched || Object.keys(webSearchEmulation).length > 0) {
    featuresConfig.web_search_emulation = webSearchEmulation
  }
  if (Object.keys(codexImageGenerationBridge).length > 0) {
    featuresConfig.codex_image_generation_bridge = codexImageGenerationBridge
  } else {
    delete featuresConfig.codex_image_generation_bridge
  }
  const video = sections.find(section => section.enabled && section.platform === 'openai')?.codex_video_read_bridge
  const previous = featuresConfig.codex_video_read_bridge
  const overrides = previous && typeof previous === 'object' ? { ...previous } as Record<string, unknown> : {}
  if (video === 'enabled' || video === 'disabled') overrides.openai = video === 'enabled'
  else delete overrides.openai
  if (Object.keys(overrides).length) featuresConfig.codex_video_read_bridge = overrides
  else delete featuresConfig.codex_video_read_bridge
  featuresConfig.bedrock_cc_compat = sections.some(section => section.enabled && section.platform === 'anthropic' && section.bedrock_cc_compat)

  return {
    group_ids: Array.from(new Set(groupIds)),
    model_pricing: modelPricing,
    model_mapping: modelMapping,
    features_config: featuresConfig,
  }
}

export function channelToPlatformSections(
  channel: Channel,
  groups: AdminGroup[],
  platformOrder: readonly string[] = channelPlatformOrder,
): PlatformSection[] {
  const groupPlatformMap = new Map<number, GroupPlatform>()
  for (const group of groups) {
    groupPlatformMap.set(group.id, group.platform)
  }

  const activePlatforms = new Set<string>()
  for (const groupId of channel.group_ids || []) {
    const platform = groupPlatformMap.get(groupId)
    if (platform === 'composite') {
      platformOrder.forEach(candidate => activePlatforms.add(candidate))
    } else if (platform) {
      activePlatforms.add(platform)
    }
  }
  for (const pricing of channel.model_pricing || []) {
    if (pricing.platform) activePlatforms.add(pricing.platform)
  }
  for (const platform of Object.keys(channel.model_mapping || {})) {
    activePlatforms.add(platform)
  }

  const sections: PlatformSection[] = []
  // Keep existing channel data editable when the platform is absent from the local selector.
  for (const platform of new Set([...platformOrder, ...activePlatforms])) {
    if (!activePlatforms.has(platform)) continue

    const groupIds = (channel.group_ids || []).filter(groupId => {
      const groupPlatform = groupPlatformMap.get(groupId)
      return groupPlatform === platform || groupPlatform === 'composite'
    })
    const pricing = (channel.model_pricing || [])
      .filter(entry => (entry.platform || 'anthropic') === platform)
      .map(entry => pricingAPIEntryToForm(entry))
    const featuresConfig = channel.features_config
    const webSearchEmulation = featuresConfig?.web_search_emulation as
      | Record<string, boolean>
      | undefined
    const video = featuresConfig?.codex_video_read_bridge
    const override = typeof video === 'boolean' ? video : (video as Record<string, unknown> | undefined)?.[platform]
    const codexImageGenerationBridge = featuresConfig?.codex_image_generation_bridge as
      | Record<string, boolean>
      | undefined

    sections.push({
      platform,
      enabled: true,
      collapsed: false,
      group_ids: groupIds,
      model_mapping: { ...(channel.model_mapping || {})[platform] },
      model_pricing: pricing,
      web_search_emulation: webSearchEmulation?.[platform] === true,
      codex_video_read_bridge: override === true ? 'enabled' : override === false ? 'disabled' : 'inherit',
      codex_image_generation_bridge: codexImageGenerationBridge?.[platform] === true,
      bedrock_cc_compat: featuresConfig?.bedrock_cc_compat === true,
      account_stats_pricing_rules: [],
    })
  }

  return sections
}

export function distributeAccountStatsPricingRules(
  sections: PlatformSection[],
  apiRules: AccountStatsPricingRule[],
  groups: AdminGroup[],
): void {
  const groupPlatformMap = new Map<number, GroupPlatform>()
  for (const group of groups) {
    groupPlatformMap.set(group.id, group.platform)
  }

  for (const apiRule of apiRules) {
    const platforms = new Set<string>()
    for (const groupId of apiRule.group_ids || []) {
      const platform = groupPlatformMap.get(groupId)
      if (platform && platform !== 'composite') platforms.add(platform)
    }
    if (platforms.size === 0 && apiRule.pricing?.length > 0) {
      const platform = apiRule.pricing[0].platform
      if (platform) platforms.add(platform)
    }
    const targetPlatform = platforms.size >= 1 ? [...platforms][0] : null
    if (!targetPlatform) continue

    const section = sections.find(candidate => candidate.platform === targetPlatform)
    if (!section) continue
    section.account_stats_pricing_rules.push({
      name: apiRule.name || '',
      group_ids: [...(apiRule.group_ids || [])],
      account_ids: [...(apiRule.account_ids || [])],
      pricing: (apiRule.pricing || []).map(entry => pricingAPIEntryToForm(entry, true)),
    })
  }
}

export interface ReasoningEffortMultiplierIssue {
  platform: string
  models: string[]
  error: string
}

/**
 * 找出启用平台中第一个非法的思考等级倍率。倍率同时适用于渠道计价和
 * 独立的账号统计计价规则，因此两类条目都要校验。
 */
export function findReasoningEffortMultiplierError(
  sections: PlatformSection[],
  t: (key: string, params?: Record<string, unknown>) => string,
): ReasoningEffortMultiplierIssue | null {
  for (const section of sections) {
    if (!section.enabled) continue
    const entries = [
      ...section.model_pricing,
      ...section.account_stats_pricing_rules.flatMap(rule => rule.pricing),
    ]
    for (const entry of entries) {
      const error = validateReasoningEffortMultipliers(entry.reasoning_effort_multipliers, t)
      if (error) return { platform: section.platform, models: entry.models, error }
    }
  }
  return null
}
