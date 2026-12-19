import { expect, it } from 'vitest'
import { createManualRefreshTracker } from '../presentation/composables/manualRefreshTracker'

it('warns per account for a rolling minute without sharing state between pages', () => {
  const repeated = createManualRefreshTracker()
  expect(repeated(1, 0)).toBe(false)
  expect(repeated(2, 500)).toBe(false)
  expect(repeated(1, 59_999)).toBe(true)
  expect(repeated(1, 60_000)).toBe(true)
  expect(createManualRefreshTracker()(1, 61_000)).toBe(false)
  expect(repeated(1, 120_000)).toBe(false)
})
