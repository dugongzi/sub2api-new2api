import { afterEach, describe, expect, it, vi } from 'vitest'

vi.mock('@/features/auth/presentation/stores/authStore', () => ({ useAuthStore: () => ({ checkAuth: vi.fn(), isAuthenticated: false, isAdmin: false, isSimpleMode: false }) }))
vi.mock('@/core/stores/appStore', () => ({ useAppStore: () => ({ siteName: 'Sub2API', backendModeEnabled: false, cachedPublicSettings: null }) }))
vi.mock('@/features/admin-settings/presentation/stores/adminSettingsStore', () => ({ useAdminSettingsStore: () => ({ customMenuItems: [] }) }))
vi.mock('@/features/admin-settings/presentation/stores/adminComplianceStore', () => ({ useAdminComplianceStore: () => ({}) }))
vi.mock('@/common/composables/useNavigationLoading', () => ({
  useNavigationLoadingState: () => ({ startNavigation: vi.fn(), endNavigation: vi.fn() })
}))
vi.mock('@/common/composables/useRoutePrefetch', () => ({ useRoutePrefetch: () => ({ triggerPrefetch: vi.fn(), cancelPendingPrefetch: vi.fn(), resetPrefetchState: vi.fn() }) }))
vi.mock('@/features/auth/presentation/pages/LoginPage.vue', () => ({ default: { template: '<div>Login</div>' } }))
vi.mock('@/core/routes/title', () => ({ resolveRouteDocumentTitle: () => 'MCP OAuth' }))

afterEach(() => { vi.restoreAllMocks() })

describe('MCP OAuth route', () => {
  it('requires login and preserves the entire authorization query in the login redirect', async () => {
    vi.spyOn(window, 'scrollTo').mockImplementation(() => {})
    const { default: router } = await import('@/core/routes')
    const record = router.getRoutes().find(route => route.name === 'MCPOAuthAuthorize')
    expect(record?.path).toBe('/oauth/mcp/authorize')
    expect(record?.meta.requiresAuth).toBe(true)
    expect(record?.meta.requiresAdmin).toBeFalsy()
    expect(record?.meta.requiresMCP).toBe(true)
    expect(router.resolve('/subscriptions').meta.requiresSubscription).toBe(true)
    const path = '/oauth/mcp/authorize?' + new URLSearchParams({
      response_type: 'code', client_id: 'desktop', redirect_uri: 'http://127.0.0.1:54321/callback',
      resource: 'https://api.example.com/api/v1/mcp', state: 'a+b&x=1',
      code_challenge: 'a'.repeat(43), code_challenge_method: 'S256'
    }).toString()
    await router.push(path)
    expect(router.currentRoute.value.path).toBe('/login')
    expect(router.currentRoute.value.query.redirect).toBe(path)
  })
})
