import { describe, it, expect } from 'vitest'
import en from '@/core/i18n/locales/en/activityCenter'
import zh from '@/core/i18n/locales/zh/activityCenter'
import { quotaLabelKeys } from '../presentation/quotaLabels'
describe('quota translation keys', () => {
  it.each([en,zh])('covers all explicit keys', messages => {
    for (const key of Object.values(quotaLabelKeys)) expect(messages).toHaveProperty(key,expect.stringMatching(/\S/))
  })
})
