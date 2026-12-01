import { flushPromises, shallowMount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { nextTick } from 'vue'
import { expect, it, vi } from 'vitest'
import App from '@/App.vue'
import { useAppStore } from '@/core/stores/appStore'
import { useAuthStore } from '@/features/auth/presentation/stores/authStore'
import { useSubscriptionStore } from '@/features/subscriptions/presentation/stores/subscriptionsStore'
import { useAnnouncementStore } from '@/features/announcements/presentation/stores/announcementsStore'
import type { PublicSettings, User } from '@/types'

vi.mock('vue-router', async (original) => ({
  ...await original<typeof import('vue-router')>(),
  useRouter: () => ({ afterEach: vi.fn() }),
  useRoute: () => ({ path: '/dashboard', fullPath: '/dashboard', params: {}, meta: {} }),
}))
vi.mock('@/features/setup/data/datasources/setupDatasource', () => ({
  getSetupStatus: async () => ({ needs_setup: false }),
}))
vi.mock('@/features/support-chat/presentation/composables/useSupportUnreadPolling', () => ({ useSupportUnreadPolling: vi.fn() }))
vi.mock('@/features/support-chat/presentation/composables/useSupportBrowserNotifications', () => ({ useSupportBrowserNotifications: vi.fn() }))

it('starts and clears subscription sync as authenticated public settings change', async () => {
  const pinia = createPinia()
  setActivePinia(pinia)
  const app = useAppStore()
  const auth = useAuthStore()
  const subscriptions = useSubscriptionStore()
  auth.user = { id: 1, role: 'user' } as User
  auth.token = 'test-session'
  app.cachedPublicSettings = { subscription_enabled: false } as PublicSettings
  vi.spyOn(app, 'fetchPublicSettings').mockResolvedValue(app.cachedPublicSettings)
  vi.spyOn(useAnnouncementStore(), 'fetchAnnouncements').mockResolvedValue(undefined)
  const fetch = vi.spyOn(subscriptions, 'fetchActiveSubscriptions').mockResolvedValue([])
  const poll = vi.spyOn(subscriptions, 'startPolling').mockImplementation(() => {})
  const clear = vi.spyOn(subscriptions, 'clear')
  const wrapper = shallowMount(App, { global: { plugins: [pinia] } })
  try {
    await flushPromises()
    expect(fetch).not.toHaveBeenCalled()
    expect(poll).not.toHaveBeenCalled()
    // Older public settings payloads omit the opt-out flag.
    app.cachedPublicSettings = {} as PublicSettings
    await nextTick()
    expect(fetch).toHaveBeenCalledOnce()
    expect(poll).toHaveBeenCalledOnce()
    clear.mockClear()
    app.cachedPublicSettings.subscription_enabled = false
    await nextTick()
    expect(clear).toHaveBeenCalledOnce()
    expect(poll).toHaveBeenCalledOnce()
  } finally {
    wrapper.unmount()
    vi.restoreAllMocks()
  }
})
