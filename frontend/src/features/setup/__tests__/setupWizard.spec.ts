import { afterEach, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import axios, { type InternalAxiosRequestConfig } from 'axios'

vi.mock('vue-i18n', async importOriginal => ({
  ...await importOriginal<typeof import('vue-i18n')>(), useI18n: () => ({ t: (key: string) => key }),
}))
afterEach(() => { vi.unstubAllGlobals(); vi.useRealTimers(); vi.restoreAllMocks() })

it('checks both connections, enforces password bytes and submits through the root setup client', async () => {
  const requests: InternalAxiosRequestConfig[] = []
  let dbOk = false
  const create = axios.create.bind(axios)
  vi.spyOn(axios, 'create').mockImplementation(config => create({ ...config, adapter: async request => {
    requests.push(request)
    if (request.url === '/setup/test-db' && !dbOk) throw new Error('database unavailable')
    const data = request.url === '/setup/status' ? { needs_setup: true, step: 'welcome' } : { restart: true }
    return { data: { data }, config: request, status: 200, statusText: 'OK', headers: {} }
  } }))
  const { getSetupStatus } = await import('../data/datasources/setupDatasource')
  expect(await getSetupStatus()).toEqual({ needs_setup: true, step: 'welcome' })
  const { default: Page } = await import('../presentation/pages/SetupWizardPage.vue')
  const wrapper = mount(Page, { global: { stubs: { Select: true, Toggle: true, Icon: true } } })
  const button = (key: string) => wrapper.findAll('button').find(b => b.text() === key)!
  const next = () => button('common.next')
  const connect = async () => { await button('setup.status.testConnection').trigger('click'); await flushPromises() }
  expect(next().element.disabled).toBe(true)
  await connect()
  expect(wrapper.text()).toContain('database unavailable')
  expect(next().element.disabled).toBe(true)
  dbOk = true
  await connect()
  await next().trigger('click')
  expect(next().element.disabled).toBe(true)
  await connect()
  await next().trigger('click')
  await wrapper.get('input[type="email"]').setValue('admin@example.test')
  const [password, confirm] = wrapper.findAll('input[type="password"]')
  for (const [value, valid] of [['1234567', false], ['12345678', true], ['界'.repeat(25), false], ['界'.repeat(24), true]] as const) {
    await password!.setValue(value)
    await confirm!.setValue(value)
    expect(next().element.disabled).toBe(!valid)
  }
  await next().trigger('click')
  vi.useFakeTimers()
  const poll = vi.fn().mockResolvedValue({ ok: true, json: async () => ({ data: { needs_setup: false } }) })
  vi.stubGlobal('fetch', poll)
  await button('setup.status.completeInstallation').trigger('click')
  await flushPromises()
  expect(requests.map(r => [r.method, r.url])).toEqual([
    ['get', '/setup/status'], ['post', '/setup/test-db'], ['post', '/setup/test-db'],
    ['post', '/setup/test-redis'], ['post', '/setup/install'],
  ])
  expect(requests.every(r => r.baseURL === window.location.origin && !r.headers.Authorization)).toBe(true)
  const body = JSON.parse(requests.at(-1)!.data)
  expect(body).toMatchObject({ admin: { email: 'admin@example.test', password: '界'.repeat(24) },
    database: JSON.parse(requests[2]!.data), redis: JSON.parse(requests[3]!.data) })
  await vi.advanceTimersByTimeAsync(3000)
  expect(poll).toHaveBeenCalledWith(`${window.location.origin}/setup/status`, expect.objectContaining({ cache: 'no-store' }))
  expect(wrapper.text()).toContain('setup.status.redirecting')
  wrapper.unmount()
})
