import { beforeEach, describe, expect, it, vi } from 'vitest'
import { adminAPI as rootAdmin, userGroupsAPI } from '@/api'
import defaultAdmin, { adminAPI, cnProvidersAPI, pluginsAPI } from '@/api/admin'
import plugins from '@/features/admin-plugins/data/datasources/adminPluginsDatasource'
import { queryCNProviderBalance, queryCNProviderQuota } from '@/features/admin-accounts/data/datasources/cnProviderDatasource'
import * as blacklist from '@/features/admin-settings/data/datasources/registrationEmailBlacklistDatasource'
import * as userBlacklist from '@/features/admin-users/data/datasources/userBlacklistActions'
import groups from '@/features/groups-user/data/datasources/groupsUserDatasource'

const { get, post } = vi.hoisted(() => ({ get: vi.fn(), post: vi.fn() }))
vi.mock('@/core/networks/client', () => ({ apiClient: { get, post }, default: { get, post } }))

describe('API compatibility exports', () => {
  beforeEach(() => vi.resetAllMocks())

  it('exposes the plugin and CN provider owners through the original entries', async () => {
    expect(rootAdmin).toBe(adminAPI)
    expect(defaultAdmin).toBe(adminAPI)
    expect(adminAPI.plugins).toBe(pluginsAPI)
    expect(pluginsAPI).toBe(plugins)
    expect(adminAPI.cnProviders).toBe(cnProvidersAPI)
    expect(cnProvidersAPI.queryQuota).toBe(queryCNProviderQuota)
    expect(cnProvidersAPI.queryBalance).toBe(queryCNProviderBalance)
    get.mockResolvedValue({ data: [{ id: 4 }] })
    post.mockResolvedValueOnce({ data: { tiers: [] } }).mockResolvedValueOnce({ data: { balances: [] } })
    await expect(rootAdmin.plugins.list()).resolves.toEqual([{ id: 4 }])
    await expect(rootAdmin.cnProviders.queryQuota(7)).resolves.toEqual({ tiers: [] })
    await expect(rootAdmin.cnProviders.queryBalance(7)).resolves.toEqual({ balances: [] })
    expect(get).toHaveBeenCalledWith('/admin/plugins')
    expect(post).toHaveBeenNthCalledWith(1, '/admin/accounts/7/cn-provider/quota')
    expect(post).toHaveBeenNthCalledWith(2, '/admin/accounts/7/cn-provider/balance')
  })

  it('exposes the settings and user blacklist methods on their admin namespaces', () => {
    expect(adminAPI.settings.getRegistrationEmailBlacklist).toBe(blacklist.getRegistrationEmailBlacklist)
    expect(adminAPI.settings.updateRegistrationEmailBlacklist).toBe(blacklist.updateRegistrationEmailBlacklist)
    expect(adminAPI.users.findBlacklistedEmailUsers).toBe(userBlacklist.findBlacklistedEmailUsers)
    expect(adminAPI.users.batchDisable).toBe(userBlacklist.batchDisable)
  })

  it('queries available user groups and normalizes only empty rate responses', async () => {
    expect(userGroupsAPI).toBe(groups)
    get.mockResolvedValueOnce({ data: [{ id: 12 }] }).mockResolvedValueOnce({ data: { 12: 0 } }).mockResolvedValueOnce({ data: null })
    await expect(userGroupsAPI.getAvailable()).resolves.toEqual([{ id: 12 }])
    await expect(userGroupsAPI.getUserGroupRates()).resolves.toEqual({ 12: 0 })
    await expect(userGroupsAPI.getUserGroupRates()).resolves.toEqual({})
    expect(get.mock.calls).toEqual([['/groups/available'], ['/groups/rates'], ['/groups/rates']])
  })
})
