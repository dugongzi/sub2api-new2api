import { describe, expect, it } from 'vitest'

import en from '../locales/en'
import zh from '../locales/zh'

const parameters = (message: string) => [...message.matchAll(/\{(\w+)\}/g)].map(match => match[1]).sort()

describe.each([['en', en.admin.backup], ['zh', zh.admin.backup]] as const)('%s monthly backup copy', (_, backup) => {
  it('accepts the parameters passed by the retention preview and archive picker', () => {
    expect(parameters(backup.schedule.previewBoth)).toEqual(['count', 'days'])
    expect(parameters(backup.schedule.previewCount)).toEqual(['count'])
    expect(parameters(backup.schedule.previewDays)).toEqual(['days'])
    expect(parameters(backup.archive.preview)).toEqual(['dates', 'retention'])
    expect(parameters(backup.archive.selectedDates)).toEqual(['count'])
    expect(parameters(backup.archive.retainLatest)).toEqual(['count'])
    expect(parameters(backup.archive.day)).toEqual(['day'])
  })

  it('has a dedicated archive deletion confirmation', () => {
    expect(backup.archive.deleteConfirm).toMatch(/permanently delete|永久删除/)
    expect(backup.archive.deleteConfirm).not.toBe(backup.actions.deleteConfirm)
  })
})
