import { afterEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createMemoryHistory, createRouter, RouterView } from 'vue-router'
import appRouter from '@/core/routes'

const state = vi.hoisted(() => ({
  settings: { site_name: 'Example', login_agreement_documents: [
    { id: 'terms', title: 'Terms', content_md: '**Read this** <script>unwanted()</script>' },
    { id: 'empty', title: 'Empty agreement', content_md: ' ' },
  ] },
  fetchPublicSettings: vi.fn(),
}))
vi.mock('@/core/stores/appStore', () => ({ useAppStore: () => ({ cachedPublicSettings: state.settings, fetchPublicSettings: state.fetchPublicSettings }) }))
vi.mock('vue-i18n', async importOriginal => ({ ...await importOriginal<typeof import('vue-i18n')>(), useI18n: () => ({ t: (key: string) => key }) }))

async function open(path: string) {
  const router = createRouter({ history: createMemoryHistory(), routes: appRouter.options.routes })
  await router.push(path)
  const page = mount(RouterView, { global: { plugins: [router], stubs: { Icon: true } } })
  await flushPromises()
  return { page, router }
}
afterEach(() => vi.restoreAllMocks())

describe('public page routes', () => {
  it('resolves the catch-all, goes back, and links to the dashboard', async () => {
    const { page, router } = await open('/missing-public-page')
    expect(router.currentRoute.value.name).toBe('NotFound')
    expect(page.get('a[href="/dashboard"]').text()).toBe('home.goToDashboard')
    const back = vi.spyOn(router, 'back').mockImplementation(() => {})
    await page.get('button').trigger('click')
    expect(back).toHaveBeenCalledOnce()
    page.unmount()
  })

  it('renders a sanitized agreement, empty document, missing document and built-in notice by route ID', async () => {
    state.fetchPublicSettings.mockResolvedValue(state.settings)
    const { page, router } = await open('/legal/terms')
    expect(router.currentRoute.value.meta.requiresAuth).toBe(false)
    expect(page.get('article strong').text()).toBe('Read this')
    expect(page.find('article script').exists()).toBe(false)
    await router.push('/legal/empty')
    expect(page.text()).toContain('legal.empty')
    await router.push('/legal/missing')
    expect(page.text()).toContain('legal.notFound')
    await router.push('/legal/admin-compliance')
    expect(page.get('article .legal-document-content').text().length).toBeGreaterThan(100)
    page.unmount()
  })

  it('shows a loading failure when public settings cannot be retrieved', async () => {
    state.fetchPublicSettings.mockResolvedValue(null)
    const { page } = await open('/legal/terms')
    expect(page.get('h1').text()).toBe('legal.loadFailed')
    page.unmount()
  })
})
