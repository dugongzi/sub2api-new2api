import { describe, expect, it, vi } from 'vitest'

const authStore = vi.hoisted(() => ({
  checkAuth: vi.fn(),
  isAuthenticated: false,
  isAdmin: false,
  isSimpleMode: false,
}))

const appStore = vi.hoisted(() => ({
  siteName: 'Sub2API',
  backendModeEnabled: false,
  cachedPublicSettings: null as null | Record<string, unknown>,
}))

vi.mock('@/features/auth/presentation/stores/authStore', () => ({
  useAuthStore: () => authStore,
}))

vi.mock('@/core/stores/appStore', () => ({
  useAppStore: () => appStore,
}))

vi.mock('@/features/admin-settings/presentation/stores/adminSettingsStore', () => ({
  useAdminSettingsStore: () => ({
    customMenuItems: [],
  }),
}))

vi.mock('@/common/composables/useNavigationLoading', () => ({
  useNavigationLoadingState: () => ({
    startNavigation: vi.fn(),
    endNavigation: vi.fn(),
    isLoading: { value: false },
  }),
}))

vi.mock('@/common/composables/useRoutePrefetch', () => ({
  useRoutePrefetch: () => ({
    triggerPrefetch: vi.fn(),
    cancelPendingPrefetch: vi.fn(),
    resetPrefetchState: vi.fn(),
  }),
}))

import en from '@/core/i18n/locales/en/misc'
import zh from '@/core/i18n/locales/zh/misc'

const statusKeys = ['success', 'subscriptionSuccess', 'processing', 'failed'] as const

describe('/payment/result 浏览器标签标题', () => {
  it('路由标题使用中性 key，而不是成功状态文案', async () => {
    const { default: router } = await import('@/core/routes')
    const record = router.getRoutes().find(route => route.name === 'PaymentResult')

    expect(record?.path).toBe('/payment/result')
    expect(record?.meta.titleKey).toBe('payment.result.title')
    for (const key of statusKeys) {
      expect(record?.meta.titleKey).not.toBe(`payment.result.${key}`)
    }
  })

  it('各语言都提供与状态文案不同的中性标题', () => {
    for (const [locale, messages] of Object.entries({ en, zh })) {
      const title = messages.payment.result.title
      expect(typeof title, `${locale} payment.result.title`).toBe('string')
      expect(title.trim().length, `${locale} payment.result.title`).toBeGreaterThan(0)
      for (const key of statusKeys) {
        expect(title, `${locale} payment.result.title`).not.toBe(messages.payment.result[key])
      }
    }
  })
})
