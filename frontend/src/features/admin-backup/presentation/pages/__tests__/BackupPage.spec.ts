import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'

import { apiClient } from '@/core/networks/client'
import * as backupDatasource from '@/features/admin-backup/data/datasources/adminBackupDatasource'
import SettingsBackupTab from '@/features/admin-settings/presentation/widgets/settings-tabs/SettingsBackupTab.vue'

const {
  getS3Config,
  getImageStorageConfig,
  getSchedule,
  updateSchedule,
  deleteBackup,
  listBackups,
  getDownloadURL,
  testS3Connection,
  testImageStorageConnection,
  stepUpRun,
  showError,
} = vi.hoisted(() => ({
  getS3Config: vi.fn(),
  getImageStorageConfig: vi.fn(),
  updateSchedule: vi.fn(),
  deleteBackup: vi.fn(),
  getSchedule: vi.fn(),
  listBackups: vi.fn(),
  getDownloadURL: vi.fn(),
  testS3Connection: vi.fn(),
  testImageStorageConnection: vi.fn(),
  stepUpRun: vi.fn(),
  showError: vi.fn(),
}))

vi.mock('@/features/auth', () => ({ useAuthStore: () => ({ isAdmin: false }) }))

vi.mock('@/core/networks/client', () => ({ apiClient: { put: vi.fn(), delete: vi.fn() } }))

vi.mock('@/api', () => ({
  adminAPI: {
    backup: {
      getS3Config,
      updateS3Config: vi.fn(),
      testS3Connection,
      getImageStorageConfig,
      updateImageStorageConfig: vi.fn(),
      testImageStorageConnection,
      getSchedule,
      updateSchedule,
      createBackup: vi.fn(),
      listBackups,
      getBackup: vi.fn(),
      deleteBackup,
      getDownloadURL,
      restoreBackup: vi.fn(),
    },
  },
}))

vi.mock('@/stores', () => ({
  useAppStore: () => ({
    showError,
    showSuccess: vi.fn(),
    showWarning: vi.fn(),
  }),
}))

vi.mock('@/core/stores/appStore', () => ({
  useAppStore: () => ({
    showError,
    showSuccess: vi.fn(),
    showWarning: vi.fn(),
  }),
}))

vi.mock('@/features/auth/totpStepUpDialog', () => ({
  default: { name: 'TotpStepUpDialog', template: '<div />' },
}))

vi.mock('@/common/composables/useStepUp', () => ({
  useStepUp: () => ({ run: stepUpRun }),
  isStepUpBlocked: () => false,
  isStepUpCancelled: (error: unknown) => error instanceof Error && error.message === 'cancelled',
  stepUpBlockReason: () => '',
}))

vi.mock('vue-i18n', () => ({
  useI18n: () => ({
    t: (key: string, params?: Record<string, unknown>) =>
      params?.index === undefined ? key : `${key}:${params.index}`,
  }),
}))

const baseRecord = (id: string, parts?: unknown[]) => ({
  id,
  status: 'completed',
  backup_type: 'postgres',
  file_name: `${id}.sql.gz`,
  s3_key: `backups/${id}.sql.gz`,
  parts,
  size_bytes: 10,
  triggered_by: 'manual',
  started_at: '2026-08-09T00:00:00Z',
})

function mountBackupPage() {
  return mount(SettingsBackupTab, {
    global: { stubs: { TotpStepUpDialog: true, ConfirmDialog: true } },
  })
}

describe('BackupPage split archives', () => {
  beforeEach(() => {
    getS3Config.mockResolvedValue({})
    getImageStorageConfig.mockResolvedValue({ config: {}, secret_configured: false })
    getSchedule.mockResolvedValue({ enabled: false, cron_expr: '', retain_days: 14, retain_count: 10 })
    updateSchedule.mockReset().mockResolvedValue({})
    deleteBackup.mockReset().mockResolvedValue(undefined)
    listBackups.mockReset().mockResolvedValue({ items: [] })
    getDownloadURL.mockReset()
    showError.mockReset()
    stepUpRun.mockReset().mockImplementation((fn: () => unknown) => fn())
    testS3Connection.mockReset().mockResolvedValue({ ok: true })
    testImageStorageConnection.mockReset().mockResolvedValue({ ok: true })
    vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(() => {})
  })

  afterEach(() => {
    vi.restoreAllMocks()
    document.body.innerHTML = ''
  })

  it('shows the part count and ordered download links', async () => {
    listBackups.mockResolvedValue({
      items: [baseRecord('split', [{ index: 1 }, { index: 2 }, { index: 3 }])],
    })
    getDownloadURL.mockResolvedValue({
      parts: [
        { index: 1, size_bytes: 5, url: 'https://example.test/part-1' },
        { index: 2, size_bytes: 6, url: 'https://example.test/part-2' },
        { index: 3, size_bytes: 7, url: 'https://example.test/part-3' },
      ],
    })

    const wrapper = mountBackupPage()
    await flushPromises()
    expect(wrapper.find('tbody tr td:nth-child(5)').text()).toBe('3')

    const button = wrapper.findAll('button').find(item =>
      item.text().includes('admin.backup.actions.download'),
    )
    await button!.trigger('click')
    await flushPromises()

    expect(document.body.textContent).toContain('admin.backup.actions.partLabel:1')
    expect(document.body.textContent).toContain('admin.backup.actions.partLabel:3')
    expect(document.body.querySelector('a[href="https://example.test/part-2"]')).not.toBeNull()
  })

  it('keeps the legacy single URL download flow', async () => {
    listBackups.mockResolvedValue({ items: [baseRecord('legacy')] })
    getDownloadURL.mockResolvedValue({ url: 'https://example.test/legacy.sql.gz' })

    const wrapper = mountBackupPage()
    await flushPromises()
    const button = wrapper.findAll('button').find(item =>
      item.text().includes('admin.backup.actions.download'),
    )
    await button!.trigger('click')
    await flushPromises()

    expect(getDownloadURL).toHaveBeenCalledWith('legacy')
    expect(document.body.textContent).not.toContain('admin.backup.actions.downloadParts')
  })

  it('does not expose delete while a backup is running', async () => {
    listBackups.mockResolvedValue({
      items: [{ ...baseRecord('running'), status: 'running', progress: 'uploading' }],
    })

    const wrapper = mountBackupPage()
    await flushPromises()
    expect(wrapper.find('tbody tr td:nth-child(5)').text()).toBe('-')
    expect(wrapper.findAll('button').some(button => button.text() === 'common.delete')).toBe(false)
  })

  it.each([0, 1])('runs storage connection test %s through step-up', async (index) => {
    listBackups.mockResolvedValue({ items: [] })
    const wrapper = mountBackupPage()
    await flushPromises()
    const buttons = wrapper.findAll('button').filter(button =>
      button.text() === 'admin.backup.s3.testConnection',
    )
    await buttons[index].trigger('click')
    await flushPromises()
    expect(stepUpRun).toHaveBeenCalledOnce()
    expect(index === 0 ? testS3Connection : testImageStorageConnection).toHaveBeenCalledOnce()
  })

  it.each([0, 1])('cancels storage connection test %s without sending it or showing an error', async (index) => {
    listBackups.mockResolvedValue({ items: [] })
    stepUpRun.mockRejectedValueOnce(new Error('cancelled'))
    const wrapper = mountBackupPage()
    await flushPromises()
    const buttons = wrapper.findAll('button').filter(button =>
      button.text() === 'admin.backup.s3.testConnection',
    )
    await buttons[index].trigger('click')
    await flushPromises()
    expect(testS3Connection).not.toHaveBeenCalled()
    expect(testImageStorageConnection).not.toHaveBeenCalled()
    expect(showError).not.toHaveBeenCalled()
    expect(buttons[index].attributes('disabled')).toBeUndefined()
  })

  it('兼容旧配置并保留 0 值，不自动启用月度归档', async () => {
    getSchedule.mockResolvedValue({ enabled: true, cron_expr: '0 4 * * *', retain_days: 0, retain_count: 0 })
    const wrapper = mountBackupPage()
    await flushPromises()
    expect((wrapper.get('[data-testid="backup-retain-days"]').element as HTMLInputElement).value).toBe('0')
    expect((wrapper.get('[data-testid="backup-retain-count"]').element as HTMLInputElement).value).toBe('0')
    expect((wrapper.get('[data-testid="archive-enabled"]').element as HTMLInputElement).checked).toBe(false)
    await wrapper.get('[data-testid="backup-schedule"] .btn-primary').trigger('click')
    await flushPromises()
    expect(updateSchedule).toHaveBeenCalledWith(expect.objectContaining({ retain_days: 0, retain_count: 0, monthly_archive: expect.objectContaining({ enabled: false }) }))
  })

  it('多选日期，手填份数；永久保留隐藏数量并在取消后恢复', async () => {
    const wrapper = mountBackupPage()
    await flushPromises()
    await wrapper.get('[data-testid="archive-enabled"]').setValue(true)
    await wrapper.get('#backup-archive-dates').trigger('click')
    await wrapper.get('#backup-archive-options input[value="15"]').setValue(true)
    await wrapper.get('#backup-archive-options input[value="last"]').setValue(true)
    expect(wrapper.get('#backup-archive-dates').attributes('aria-expanded')).toBe('true')
    expect(wrapper.find('[data-testid="archive-count"]').exists()).toBe(false)
    await wrapper.get('[data-testid="archive-forever"]').setValue(false)
    await wrapper.get('[data-testid="archive-count"]').setValue(17)
    await wrapper.get('[data-testid="archive-forever"]').setValue(true)
    expect(wrapper.find('[data-testid="archive-count"]').exists()).toBe(false)
    expect(wrapper.findComponent({ name: 'BackupArchiveSettings' }).text()).not.toContain('admin.backup.archive.copies')
    await wrapper.get('[data-testid="archive-forever"]').setValue(false)
    expect((wrapper.get('[data-testid="archive-count"]').element as HTMLInputElement).value).toBe('17')
    await wrapper.get('[data-testid="backup-schedule"] .btn-primary').trigger('click')
    await flushPromises()
    expect(updateSchedule).toHaveBeenLastCalledWith(expect.objectContaining({ monthly_archive: { enabled: true, days: [1, 15], include_month_end: true, retain_count: 17 } }))
    await wrapper.get('[data-testid="archive-forever"]').setValue(true)
    await wrapper.get('[data-testid="backup-schedule"] .btn-primary').trigger('click')
    expect(updateSchedule).toHaveBeenLastCalledWith(expect.objectContaining({ monthly_archive: expect.objectContaining({ retain_count: 0 }) }))
  })

  it('归档依赖定时备份，保存后回填规范化的日期和零值', async () => {
    const wrapper = mountBackupPage()
    await flushPromises()
    await wrapper.get('[data-testid="archive-enabled"]').setValue(true)
    expect(wrapper.get('[data-testid="archive-schedule-disabled"]').text()).toBe('admin.backup.archive.scheduleDisabledHint')
    updateSchedule.mockResolvedValueOnce({
      enabled: true, cron_expr: '0 4 * * *', retain_count: 0, retain_days: 0,
      monthly_archive: { enabled: true, days: [15], include_month_end: true, retain_count: 7 },
    })
    await wrapper.get('[data-testid="backup-schedule"] .btn-primary').trigger('click')
    await flushPromises()
    expect(wrapper.find('[data-testid="archive-schedule-disabled"]').exists()).toBe(false)
    expect((wrapper.get('[data-testid="backup-retain-count"]').element as HTMLInputElement).value).toBe('0')
    expect((wrapper.get('[data-testid="archive-count"]').element as HTMLInputElement).value).toBe('7')
    await wrapper.get('#backup-archive-dates').trigger('click')
    for (const day of ['15', 'last']) {
      expect((wrapper.get(`#backup-archive-options input[value="${day}"]`).element as HTMLInputElement).checked).toBe(true)
    }
  })

  it('空日期和非法份数不可保存，输入 0 不会误选永久保留', async () => {
    const wrapper = mountBackupPage()
    await flushPromises()
    await wrapper.get('[data-testid="archive-enabled"]').setValue(true)
    await wrapper.get('#backup-archive-dates').trigger('click')
    await wrapper.get('#backup-archive-options input[value="1"]').setValue(false)
    const save = wrapper.get('[data-testid="backup-schedule"] .btn-primary')
    expect(save.attributes('disabled')).toBeDefined()
    await wrapper.get('#backup-archive-options input[value="15"]').setValue(true)
    await wrapper.get('[data-testid="archive-forever"]').setValue(false)
    for (const value of ['0', '-1', '1.5', '']) {
      await wrapper.get('[data-testid="archive-count"]').setValue(value)
      expect(save.attributes('disabled')).toBeDefined()
      expect((wrapper.get('[data-testid="archive-forever"]').element as HTMLInputElement).checked).toBe(false)
    }
    await save.trigger('click')
    expect(updateSchedule).not.toHaveBeenCalled()
  })

  it('关闭月度归档后不提交隐藏的归档参数，重新启用时保留编辑值', async () => {
    getSchedule.mockResolvedValue({ enabled: true, cron_expr: '0 4 * * *', retain_days: 14, retain_count: 10,
      monthly_archive: { enabled: true, days: [1, 15], include_month_end: false, retain_count: 12 } })
    const wrapper = mountBackupPage()
    await flushPromises()
    await wrapper.get('[data-testid="archive-count"]').setValue(1)
    await wrapper.get('[data-testid="archive-enabled"]').setValue(false)
    expect(wrapper.find('[data-testid="archive-count"]').exists()).toBe(false)
    const save = wrapper.get('[data-testid="backup-schedule"] .btn-primary')
    await save.trigger('click')
    await flushPromises()
    expect(updateSchedule).toHaveBeenLastCalledWith(expect.objectContaining({ monthly_archive: { enabled: false, days: [1, 15], include_month_end: false, retain_count: 12 } }))
    await wrapper.get('[data-testid="archive-enabled"]').setValue(true)
    expect((wrapper.get('[data-testid="archive-count"]').element as HTMLInputElement).value).toBe('1')
    // A hidden invalid count neither blocks saving nor reaches the request.
    await wrapper.get('[data-testid="archive-count"]').setValue('')
    expect(save.attributes('disabled')).toBeDefined()
    await wrapper.get('[data-testid="archive-enabled"]').setValue(false)
    expect(save.attributes('disabled')).toBeUndefined()
    await save.trigger('click')
    await flushPromises()
    expect(updateSchedule).toHaveBeenLastCalledWith(expect.objectContaining({ monthly_archive: { enabled: false, days: [1, 15], include_month_end: false, retain_count: 12 } }))
    await wrapper.get('[data-testid="archive-enabled"]').setValue(true)
    await wrapper.get('[data-testid="archive-count"]').setValue(1)
    await save.trigger('click')
    await flushPromises()
    expect(updateSchedule).toHaveBeenLastCalledWith(expect.objectContaining({ monthly_archive: { enabled: true, days: [1, 15], include_month_end: false, retain_count: 1 } }))
  })

  it('加载归档设置并支持键盘关闭日期选择器', async () => {
    getSchedule.mockResolvedValue({ enabled: true, cron_expr: '0 4 * * *', retain_days: 14, retain_count: 10,
      monthly_archive: { enabled: true, days: [1, 15], include_month_end: true, retain_count: 23 } })
    const wrapper = mountBackupPage()
    await flushPromises()
    expect((wrapper.get('[data-testid="archive-count"]').element as HTMLInputElement).value).toBe('23')
    await wrapper.get('#backup-archive-dates').trigger('keydown', { key: 'ArrowDown' })
    await flushPromises()
    expect(wrapper.find('#backup-archive-options').exists()).toBe(true)
    expect((wrapper.get('#backup-archive-options input[value="15"]').element as HTMLInputElement).checked).toBe(true)
    await wrapper.get('#backup-archive-options').trigger('keydown', { key: 'Escape' })
    expect(wrapper.find('#backup-archive-options').exists()).toBe(false)
  })

  it('sends schedule and deletion requests from the settings backup tab', async () => {
    const put = vi.spyOn(apiClient, 'put').mockResolvedValue({ data: {} })
    const del = vi.spyOn(apiClient, 'delete').mockResolvedValue({ data: {} })
    updateSchedule.mockImplementation(backupDatasource.updateSchedule)
    deleteBackup.mockImplementation(backupDatasource.deleteBackup)
    const archived = { ...baseRecord('monthly'), monthly_archive: { dates: ['2026-09-30'], retain_count: 0 } }
    listBackups.mockResolvedValue({ items: [baseRecord('ordinary'), archived] })
    const wrapper = mountBackupPage()
    await flushPromises()
    await wrapper.get('[data-testid="archive-enabled"]').setValue(true)
    await wrapper.get('[data-testid="backup-schedule"] .btn-primary').trigger('click')
    await flushPromises()
    expect(put).toHaveBeenCalledWith('/admin/backups/schedule', expect.objectContaining({
      monthly_archive: { enabled: true, days: [1], include_month_end: false, retain_count: 0 },
    }))

    const confirm = wrapper.findAllComponents({ name: 'ConfirmDialog' })[0]
    const remove = (id: string) => wrapper.findAll('tbody tr')
      .find(row => row.get('td').text() === id)!.findAll('button')
      .find(button => button.text() === 'common.delete')!.trigger('click')
    await remove('ordinary')
    await flushPromises()
    expect(confirm.props('message')).toBe('admin.backup.actions.deleteConfirm')
    confirm.vm.$emit('confirm')
    await flushPromises()
    expect(del).toHaveBeenLastCalledWith('/admin/backups/ordinary', undefined)
    await remove('monthly')
    await flushPromises()
    expect(confirm.props('message')).toBe('admin.backup.archive.deleteConfirm')
    confirm.vm.$emit('confirm')
    await flushPromises()
    expect(del).toHaveBeenLastCalledWith('/admin/backups/monthly', { params: { delete_archived: true } })
    wrapper.unmount()
  })

  it('归档删除需要单独确认，有限归档不会显示永不过期', async () => {
    listBackups.mockResolvedValue({ items: [{ ...baseRecord('archived'), monthly_archive: { dates: ['2026-09-01', '2026-09-15'], retain_count: 12 } }] })
    const wrapper = mountBackupPage()
    await flushPromises()
    expect(wrapper.text()).toContain('admin.backup.archive.badge')
    expect(wrapper.get('tbody tr td:nth-child(6)').text()).toBe('admin.backup.archive.retainLatest')
    const button = wrapper.findAll('button').find(button => button.text() === 'common.delete')!
    await button.trigger('click')
    const confirm = wrapper.findAllComponents({ name: 'ConfirmDialog' })[0]
    expect(confirm.props('message')).toBe('admin.backup.archive.deleteConfirm')
    confirm.vm.$emit('cancel')
    expect(deleteBackup).not.toHaveBeenCalled()
    await button.trigger('click')
    confirm.vm.$emit('confirm')
    await flushPromises()
    expect(deleteBackup).toHaveBeenCalledWith('archived', true)
  })
})
