import { describe, expect, it } from 'vitest'
import { collapseManagedWebKeys, isManagedWebKey } from '../presentation/managedWebKeys'
import type { ApiKey } from '@/types'

describe('managed Web key projection', () => {
  it('keeps a user-created key named Media Studio available for normal use', () => {
    const key = { id: 1, key: 'sk-user-created', name: 'Media Studio' } as ApiKey
    expect(isManagedWebKey(key)).toBe(false)
    expect(collapseManagedWebKeys([key])).toEqual([key])
  })

  it('recognizes explicit managed markers and empty redacted secrets', () => {
    expect(isManagedWebKey({ key: 'hidden', is_managed: true } as ApiKey)).toBe(true)
    expect(isManagedWebKey({ key: '' } as ApiKey)).toBe(true)
  })
})
