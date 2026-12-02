import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'
import OAuthAuthorizationFlow from '../presentation/widgets/OAuthAuthorizationFlow.vue'

vi.mock('vue-i18n', async () => {
  const actual = await vi.importActual<typeof import('vue-i18n')>('vue-i18n')
  const messages: Record<string, string> = {
    'admin.accounts.oauth.grok.emailPasswordPlaceholder': 'user@example.com----your-password',
    'admin.accounts.oauth.grok.emailPasswordHint': 'One email----password per line.'
  }
  return { ...actual, useI18n: () => ({ t: (key: string) => messages[key] ?? key }) }
})
vi.mock('@/core/stores/appStore', () => ({ useAppStore: () => ({ showSuccess: vi.fn(), showError: vi.fn() }) }))

const mountFlow = (props: Record<string, unknown> = {}) =>
  mount(OAuthAuthorizationFlow, {
    props: { addMethod: 'oauth', platform: 'grok', showCookieOption: false, ...props },
    global: { stubs: { Icon: true } }
  })

describe('Grok email----password authorization input', () => {
  it('hides the email_password option unless the capability flag is on', () => {
    const disabled = mountFlow({ showSsoOption: true, showEmailPasswordOption: false })
    expect(disabled.find('input[value="email_password"]').exists()).toBe(false)
    disabled.unmount()

    const enabled = mountFlow({ showSsoOption: true, showEmailPasswordOption: true })
    expect(enabled.find('input[value="email_password"]').exists()).toBe(true)
    enabled.unmount()
  })

  it('shows the password panel only after selecting the method and emits the raw input', async () => {
    const wrapper = mountFlow({ showSsoOption: true, showEmailPasswordOption: true })
    expect(wrapper.find('textarea[placeholder="user@example.com----your-password"]').exists()).toBe(false)

    await wrapper.get('input[value="email_password"]').setValue(true)
    const textarea = wrapper.get('textarea[placeholder="user@example.com----your-password"]')
    const button = wrapper.get('button')

    expect(button.attributes('disabled')).toBeDefined()
    await textarea.setValue('user@example.com----secret')
    expect(button.attributes('disabled')).toBeUndefined()

    await button.trigger('click')
    expect(wrapper.emitted('authorize-password')).toEqual([['user@example.com----secret']])
    wrapper.unmount()
  })

  it('emits every multiline entry as one raw payload', async () => {
    const wrapper = mountFlow({ showSsoOption: true, showEmailPasswordOption: true })
    await wrapper.get('input[value="email_password"]').setValue(true)
    await wrapper
      .get('textarea[placeholder="user@example.com----your-password"]')
      .setValue('a@example.com----p1\nb@example.com----p2\n  spaced@example.com ---- p3  ')
    await wrapper.get('button').trigger('click')
    expect(wrapper.emitted('authorize-password')).toEqual([
      ['a@example.com----p1\nb@example.com----p2\n  spaced@example.com ---- p3  ']
    ])
    wrapper.unmount()
  })

  it('keeps the password whitespace intact in the emitted payload', async () => {
    const wrapper = mountFlow({ showSsoOption: true, showEmailPasswordOption: true })
    await wrapper.get('input[value="email_password"]').setValue(true)
    await wrapper.get('textarea[placeholder="user@example.com----your-password"]').setValue(' user@example.com ---- p  ')
    await wrapper.get('button').trigger('click')
    expect(wrapper.emitted('authorize-password')).toEqual([[' user@example.com ---- p  ']])
    wrapper.unmount()
  })

  it('does not render any method radio group when only one option is available', () => {
    const wrapper = mountFlow({ showManualOption: false, showEmailPasswordOption: true })
    expect(wrapper.find('fieldset').exists()).toBe(false)
    wrapper.unmount()
  })
})
