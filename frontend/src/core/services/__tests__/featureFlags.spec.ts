import { describe, it, expect, beforeEach, vi } from 'vitest'
import { setActivePinia, createPinia } from 'pinia'
import { useAppStore } from '@/core/stores/appStore'
import { getChannelMonitorRefreshIntervalSeconds, isChannelMonitorV1Mode, isChannelMonitorV2Mode, isChannelMonitorThroughputHidden, isChannelMonitorQuotaVisible, isChannelMonitorUserRankingHidden, FeatureFlags, isFeatureFlagEnabled, makeSidebarFlag, resolveFeatureFlag } from '@/core/services/featureFlags'
import { apiClient } from '@/core/networks/client'
import type { PublicSettings } from '@/types'

describe('public settings registry', () => {
  it.each([
    ['channelMonitor', 'channel_monitor_enabled', true],
    ['subscription', 'subscription_enabled', true],
    ['payment', 'payment_enabled', true],
    ['availableChannels', 'available_channels_enabled', false],
    ['modelPlaza', 'model_plaza_enabled', false],
    ['pluginManagement', 'plugin_management_enabled', false],
    ['riskControl', 'risk_control_enabled', false],
    ['affiliate', 'affiliate_enabled', false],
    ['mcp', 'mcp_enabled', false],
    ['channelMonitorShare', 'channel_monitor_public_share_enabled', false],
    ['supportChat', 'support_chat_enabled', false],
    ['mediaStudio', 'media_studio_enabled', false],
    ['activityCenter', 'activity_center_enabled', false],
    ['ipv6Egress', 'ipv6_egress_ui_enabled', false],
    ['customModelConfig', 'custom_model_config_enabled', false],
  ] as const)('%s reads %s and defaults to %s', (name, key, fallback) => {
    const flag = FeatureFlags[name]
    expect(flag.key).toBe(key)
    expect(resolveFeatureFlag({}, flag)).toBe(fallback)
    expect(resolveFeatureFlag({ [key]: true }, flag)).toBe(true)
    expect(resolveFeatureFlag({ [key]: false }, flag)).toBe(false)
  })

  it('uses the injected subscription setting and reapplies the public API response on refresh', async () => {
    setActivePinia(createPinia())
    const store = useAppStore()
    const visible = makeSidebarFlag(FeatureFlags.subscription)
    const get = vi.spyOn(apiClient, 'get')
    try {
      window.__APP_CONFIG__ = { subscription_enabled: false } as PublicSettings
      expect(store.initFromInjectedConfig()).toBe(true)
      expect(visible()).toBe(false)
      get.mockResolvedValueOnce({ data: { purchase_subscription_enabled: false } })
      await store.fetchPublicSettings(true)
      expect(get).toHaveBeenCalledWith('/settings/public', expect.objectContaining({ withCredentials: false }))
      expect(visible()).toBe(true)
      get.mockResolvedValueOnce({ data: { subscription_enabled: false, purchase_subscription_enabled: true } })
      await store.fetchPublicSettings(true)
      expect(visible()).toBe(false)
    } finally {
      get.mockRestore()
      delete window.__APP_CONFIG__
    }
  })
})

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
