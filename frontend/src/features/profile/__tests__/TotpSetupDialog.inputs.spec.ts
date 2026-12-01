import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import TotpSetupDialog from '../presentation/widgets/TotpSetupDialog.vue'

const mocks = vi.hoisted(() => ({
  showError: vi.fn(), showSuccess: vi.fn(), getVerificationMethod: vi.fn(),
  initiateSetup: vi.fn(), enable: vi.fn(),
}))

vi.mock('@/features/profile/data/datasources/totpDatasource', () => ({
  getVerificationMethod: mocks.getVerificationMethod,
  initiateSetup: mocks.initiateSetup,
  enable: mocks.enable,
  sendVerifyCode: vi.fn(),
}))
vi.mock('@/core/stores/appStore', () => ({
  useAppStore: () => ({ showError: mocks.showError, showSuccess: mocks.showSuccess }),
}))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))
vi.mock('qrcode', () => ({ default: { toDataURL: vi.fn().mockResolvedValue('data:image/png;base64,qr') } }))

enableAutoUnmount(afterEach)

beforeEach(() => {
  vi.resetAllMocks()
  mocks.getVerificationMethod.mockResolvedValue({ method: 'password' })
  mocks.initiateSetup.mockResolvedValue({ secret: 'EXAMPLE', qr_code_url: '', setup_token: 'setup-token' })
  mocks.enable.mockResolvedValue({ success: true })
})

async function openCodeStep() {
  const wrapper = mount(TotpSetupDialog, { attachTo: document.body })
  await flushPromises()
  await wrapper.get('input[type="password"]').setValue('password')
  await wrapper.findAll('button').find((button) => button.text() === 'common.next')!.trigger('click')
  await flushPromises()
  await wrapper.findAll('button').find((button) => button.text() === 'common.next')!.trigger('click')
  const inputs = wrapper.findAll('input[maxlength="1"]')
  for (let i = 0; i < inputs.length; i++) await inputs[i]!.setValue(String(i + 1))
  return wrapper
}

describe('TOTP setup input synchronization', () => {
  it('clears rejected digits, focuses the first cell, and allows a pasted retry', async () => {
    mocks.enable.mockRejectedValueOnce({ message: 'Invalid TOTP code' })
    const wrapper = await openCodeStep()
    await wrapper.get('form').trigger('submit')
    await flushPromises()

    const inputs = wrapper.findAll('input[maxlength="1"]')
    expect(inputs.map((input) => (input.element as HTMLInputElement).value)).toEqual(['', '', '', '', '', ''])
    expect(document.activeElement).toBe(inputs[0]!.element)
    expect(wrapper.get('[type="submit"]').attributes('disabled')).toBeDefined()
    expect(mocks.showError).toHaveBeenCalledWith('Invalid TOTP code')

    await inputs[0]!.trigger('paste', { clipboardData: { getData: () => '654321' } })
    await wrapper.get('form').trigger('submit')
    await flushPromises()
    expect(mocks.enable).toHaveBeenLastCalledWith({ totp_code: '654321', setup_token: 'setup-token' })
    expect(wrapper.emitted('success')).toHaveLength(1)
  })

  it('retains entered digits when returning from the QR-code step', async () => {
    const wrapper = await openCodeStep()
    await wrapper.findAll('button').find((button) => button.text() === 'common.back')!.trigger('click')
    await wrapper.findAll('button').find((button) => button.text() === 'common.next')!.trigger('click')
    expect(wrapper.findAll('input[maxlength="1"]').map((input) => (input.element as HTMLInputElement).value))
      .toEqual(['1', '2', '3', '4', '5', '6'])
    await wrapper.get('form').trigger('submit')
    await flushPromises()
    expect(mocks.enable).toHaveBeenCalledWith({ totp_code: '123456', setup_token: 'setup-token' })
  })

  it('submits normally entered digits', async () => {
    const wrapper = await openCodeStep()
    await wrapper.get('form').trigger('submit')
    await flushPromises()
    expect(mocks.enable).toHaveBeenCalledWith({ totp_code: '123456', setup_token: 'setup-token' })
    expect(wrapper.emitted('success')).toHaveLength(1)
  })
})
