import { beforeEach, describe, expect, it, vi } from 'vitest'

const requests = vi.hoisted(() => ({ get: vi.fn(), post: vi.fn(), put: vi.fn(), delete: vi.fn() }))

vi.mock('@/core/networks/client', () => ({ apiClient: requests }))

import * as datasource from '../data/datasources/adminAccessKeysDatasource'

const base = '/admin/settings/admin-api-keys'

 describe('F6 管理员密钥 datasource', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    for (const method of Object.values(requests)) method.mockResolvedValue({ data: { result: true } })
  })

  it('将六项操作路由到复数 F6 接口并编码密钥 ID', async () => {
    const input = {
      name: 'Test key', description: '', enabled: true, expires_at: null,
      allowed_ips: [], policy: { rules: [], global_permissions: [] },
    }

    await datasource.list()
    await datasource.create(input)
    await datasource.update('key/with space', input)
    await datasource.rotate('key/with space')
    await datasource.revoke('key/with space')
    await datasource.deleteRecord('key/with space')

    expect(requests.get).toHaveBeenCalledWith(base)
    expect(requests.post).toHaveBeenNthCalledWith(1, base, input)
    expect(requests.put).toHaveBeenCalledWith(`${base}/key%2Fwith%20space`, input)
    expect(requests.post).toHaveBeenNthCalledWith(2, `${base}/key%2Fwith%20space/rotate`)
    expect(requests.delete).toHaveBeenNthCalledWith(1, `${base}/key%2Fwith%20space`)
    expect(requests.delete).toHaveBeenNthCalledWith(2, `${base}/key%2Fwith%20space/record`)
  })
})
