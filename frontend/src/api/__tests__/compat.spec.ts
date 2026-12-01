import { describe, expect, it } from 'vitest'
import api, * as compat from '@/api'
import { apiClient } from '@/core/networks/client'
import { passkeyAPI, type PasskeyCredentialSummary } from '@/features/passkeys/data/datasources/passkeyDatasource'
import type { PasskeyCredentialSummary as PublicCredential } from '@/api'
import { expectTypeOf } from 'vitest'

describe('compatibility API exports', () => {
  it('exposes the owning client and passkey datasource with their original types', () => {
    expect(api).toBe(apiClient)
    expect(compat.apiClient).toBe(apiClient)
    expect(compat.passkeyAPI).toBe(passkeyAPI)
    expectTypeOf<PublicCredential>().toEqualTypeOf<PasskeyCredentialSummary>()
    for (const name of ['authAPI', 'keysAPI', 'usageAPI', 'userAPI', 'redeemAPI', 'paymentAPI',
      'userGroupsAPI', 'userChannelsAPI', 'batchImageAPI', 'totpAPI', 'announcementsAPI',
      'channelMonitorUserAPI', 'adminAPI', 'isTotp2FARequired'] as const) expect(compat[name]).toBeDefined()
  })
})
