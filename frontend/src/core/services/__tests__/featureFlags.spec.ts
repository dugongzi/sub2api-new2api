import { describe, it, expect, beforeEach } from 'vitest'
import { setActivePinia, createPinia } from 'pinia'
import { useAppStore } from '@/core/stores/appStore'
import { getChannelMonitorRefreshIntervalSeconds, isChannelMonitorV1Mode, isChannelMonitorV2Mode, isChannelMonitorThroughputHidden, isChannelMonitorQuotaVisible, isChannelMonitorUserRankingHidden, FeatureFlags, isFeatureFlagEnabled, makeSidebarFlag, resolveFeatureFlag } from '@/core/services/featureFlags'
import type { PublicSettings } from '@/types'

describe('FeatureFlags.subscription', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    delete (window as any).__APP_CONFIG__
  })

  it('reads subscription_enabled as an opt-out flag: visible before settings load', () => {
    expect(FeatureFlags.subscription.key).toBe('subscription_enabled')
    expect(FeatureFlags.subscription.mode).toBe('opt-out')
    expect(useAppStore().cachedPublicSettings).toBeNull()
    expect(isFeatureFlagEnabled(FeatureFlags.subscription)).toBe(true)
  })

  it('hides only when the backend explicitly sends false', () => {
    const store = useAppStore()
    const sidebarFlag = makeSidebarFlag(FeatureFlags.subscription)

    store.cachedPublicSettings = { subscription_enabled: false } as PublicSettings
    expect(sidebarFlag()).toBe(false)

    store.cachedPublicSettings = { subscription_enabled: true } as PublicSettings
    expect(sidebarFlag()).toBe(true)

    store.cachedPublicSettings = {} as PublicSettings
    expect(sidebarFlag()).toBe(true)
  })
})

describe('resolveFeatureFlag', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
  })

  it('reads an explicit boolean from the given settings object', () => {
    expect(resolveFeatureFlag({ subscription_enabled: false } as PublicSettings, FeatureFlags.subscription)).toBe(false)
    expect(resolveFeatureFlag({ subscription_enabled: true } as PublicSettings, FeatureFlags.subscription)).toBe(true)
    expect(resolveFeatureFlag({ available_channels_enabled: true } as PublicSettings, FeatureFlags.availableChannels)).toBe(true)
  })

  it('falls back to the declared mode when settings are missing or the key is absent', () => {
    expect(resolveFeatureFlag(undefined, FeatureFlags.subscription)).toBe(true)
    expect(resolveFeatureFlag(null, FeatureFlags.subscription)).toBe(true)
    expect(resolveFeatureFlag({} as PublicSettings, FeatureFlags.subscription)).toBe(true)
    expect(resolveFeatureFlag({} as PublicSettings, FeatureFlags.availableChannels)).toBe(false)
  })

  it('backs isFeatureFlagEnabled with the same resolution', () => {
    useAppStore().cachedPublicSettings = { subscription_enabled: false } as PublicSettings
    expect(isFeatureFlagEnabled(FeatureFlags.subscription)).toBe(false)
  })
})

describe('FeatureFlags.mcp', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    delete (window as any).__APP_CONFIG__
  })

  it('stays hidden unless the deployment explicitly enables MCP', () => {
    expect(FeatureFlags.mcp.key).toBe('mcp_enabled')
    expect(FeatureFlags.mcp.mode).toBe('opt-in')
    expect(isFeatureFlagEnabled(FeatureFlags.mcp)).toBe(false)
    expect(resolveFeatureFlag({} as PublicSettings, FeatureFlags.mcp)).toBe(false)
    expect(resolveFeatureFlag({ mcp_enabled: false } as PublicSettings, FeatureFlags.mcp)).toBe(false)
    expect(resolveFeatureFlag({ mcp_enabled: true } as PublicSettings, FeatureFlags.mcp)).toBe(true)
  })
})

describe('channel monitor display settings', () => {
  it('uses v1 and the default interval until v2 is enabled explicitly', () => {
    setActivePinia(createPinia())
    const store = useAppStore()
    store.cachedPublicSettings = { channel_monitor_enabled: true } as PublicSettings
    expect(isChannelMonitorV1Mode()).toBe(true)
    expect(isChannelMonitorV2Mode()).toBe(false)
    expect(getChannelMonitorRefreshIntervalSeconds()).toBe(60)
    store.cachedPublicSettings = { ...store.cachedPublicSettings, channel_monitor_mode: 'v2',
      channel_monitor_default_interval_seconds: 90, channel_monitor_show_quota: true,
      channel_monitor_hide_user_ranking: true, channel_monitor_hide_throughput: true }
    expect(isChannelMonitorV2Mode()).toBe(true)
    expect(isChannelMonitorV1Mode()).toBe(false)
    expect(getChannelMonitorRefreshIntervalSeconds()).toBe(90)
    expect(isChannelMonitorQuotaVisible()).toBe(true)
    expect(isChannelMonitorThroughputHidden()).toBe(true)
    expect(isChannelMonitorUserRankingHidden()).toBe(true)
  })
})
