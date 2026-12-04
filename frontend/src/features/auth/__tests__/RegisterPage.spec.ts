import { flushPromises, mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import RegisterView from '@/features/auth/presentation/pages/RegisterPage.vue'

const { getPublicSettingsMock, registerMock, cachedSettings } = vi.hoisted(() => ({
  registerMock: vi.fn(),
  cachedSettings: { promo_code_enabled: false },
  getPublicSettingsMock: vi.fn()
}))

const publicSettings = {
  registration_enabled: true,
  email_verify_enabled: false,
  promo_code_enabled: false,
  invitation_code_enabled: false,
  affiliate_enabled: true,
  turnstile_enabled: true,
  turnstile_site_key: 'site-key',
  site_name: 'Sub2API',
  registration_email_suffix_whitelist: [],
  login_agreement_enabled: false,
  login_agreement_documents: [],
  linuxdo_oauth_enabled: false,
  wechat_oauth_enabled: false,
  oidc_oauth_enabled: false,
  github_oauth_enabled: false,
  google_oauth_enabled: false
}

vi.mock('vue-router', () => ({
  useRouter: () => ({ push: vi.fn() }),
  useRoute: () => ({ query: {} })
}))

vi.mock('vue-i18n', () => ({
  createI18n: () => ({
    global: {
      t: (key: string) => key
    }
  }),
  useI18n: () => ({
    t: (key: string) => key,
    locale: { value: 'en' }
  })
}))

vi.mock('@/features/auth', () => ({
  useAuthStore: () => ({ register: registerMock }),
}))

vi.mock('@/core/stores/appStore', () => ({
  useAppStore: () => ({
    cachedPublicSettings: cachedSettings,
    showError: vi.fn(),
    showSuccess: vi.fn(),
    showWarning: vi.fn()
  })
}))

vi.mock('@/features/auth/data/datasources/authQueries', async () => {
  const actual = await vi.importActual<typeof import('@/features/auth/data/datasources/authQueries')>('@/features/auth/data/datasources/authQueries')
  return {
    ...actual,
    getPublicSettings: (...args: unknown[]) => getPublicSettingsMock(...args)
  }
})

function mountRegister() {
  return mount(RegisterView, {
    global: {
      stubs: {
        AuthLayout: { template: '<div><slot /><slot name="footer" /></div>' },
        Icon: true,
        HumanVerificationWidget: {
          template: '<div data-testid="human-verification-widget" />'
        },
        LoginAgreementPrompt: {
          props: ['visible'],
          emits: ['accept'],
          template: '<button v-if="visible" type="button" data-testid="accept-agreement" @click="$emit(\'accept\')">I agree</button>',
        },
        EmailOAuthButtons: true,
        LinuxDoOAuthSection: true,
        WechatOAuthSection: true,
        OidcOAuthSection: true,
        RouterLink: true,
        transition: false
      }
    }
  })
}

describe('RegisterView invitation layout', () => {
  beforeEach(() => {
    registerMock.mockReset()
    cachedSettings.promo_code_enabled = false
    getPublicSettingsMock.mockReset()
    getPublicSettingsMock.mockResolvedValue(publicSettings)
  })


  it('opens the agreement when a registration field is clicked and restores focus after acceptance', async () => {
    getPublicSettingsMock.mockResolvedValueOnce({
      ...publicSettings,
      login_agreement_enabled: true,
      login_agreement_mode: 'modal',
      login_agreement_revision: 'terms-v1',
      login_agreement_documents: [{ id: 'terms', title: 'Terms' }],
    })

    const wrapper = mountRegister()
    await flushPromises()
    document.body.appendChild(wrapper.element)
    const email = wrapper.get<HTMLInputElement>('#email').element
    expect(email.readOnly).toBe(true)
    await wrapper.get("#email").trigger("click")
    await flushPromises()
    expect(wrapper.find('[data-testid="accept-agreement"]').exists()).toBe(true)

    await wrapper.get('[data-testid="accept-agreement"]').trigger('click')
    await flushPromises()
    expect(email.readOnly).toBe(false)
    expect(document.activeElement).toBe(email)
    wrapper.unmount()
  })

  it('keeps the optional affiliate invitation field before Turnstile', async () => {
    const wrapper = mountRegister()
    await flushPromises()

    const invitationField = wrapper.get('[data-testid="affiliate-invitation-field"]')
    const verification = wrapper.get('[data-testid="registration-human-verification"]')

    expect(invitationField.get('input').attributes('id')).toBe('affiliate_code')
    expect(invitationField.text()).toContain('common.optional')
    expect(
      invitationField.element.compareDocumentPosition(verification.element) &
        Node.DOCUMENT_POSITION_FOLLOWING
    ).toBeTruthy()
    expect(verification.get('[data-testid="human-verification-widget"]').exists()).toBe(true)
  })

  it('uses the mandatory invitation field without duplicating the affiliate field', async () => {
    getPublicSettingsMock.mockResolvedValueOnce({
      ...publicSettings,
      invitation_code_enabled: true
    })

    const wrapper = mountRegister()
    await flushPromises()

    expect(wrapper.find('[data-testid="affiliate-invitation-field"]').exists()).toBe(false)
    expect(wrapper.get('#invitation_code').exists()).toBe(true)
  })

  it('requires an explicit password confirmation field', async () => {
    const wrapper = mountRegister()
    await flushPromises()
    expect(wrapper.get('#confirmPassword').attributes('autocomplete')).toBe('new-password')
    expect(wrapper.get('#confirmPassword').attributes('required')).toBeDefined()
  })

  it.each([
    [true, 'custom.example', true],
    [false, 'custom.example', false],
    [undefined, 'allowed.com', true],
  ] as const)('checks suffix for quota=%s domain=%s', async (quota, domain, permitted) => {
    getPublicSettingsMock.mockResolvedValueOnce({ ...publicSettings,
      turnstile_enabled: false, registration_email_suffix_whitelist: ['allowed.com'],
      registration_email_domain_quota_enabled: quota,
    })
    const wrapper = mountRegister()
    await flushPromises()
    await wrapper.get('#email').setValue(`person@${domain}`)
    await wrapper.get('#password').setValue('secret-123')
    await wrapper.get('#confirmPassword').setValue('secret-123')
    await wrapper.get('form').trigger('submit')
    await flushPromises()
    expect(registerMock).toHaveBeenCalledTimes(permitted ? 1 : 0)
    expect(wrapper.get('#email').classes().includes('input-error')).toBe(!permitted)
    wrapper.unmount()
  })

  it.each([true, false])('uses the cached promo switch on first render (%s)', async (enabled) => {
    cachedSettings.promo_code_enabled = enabled
    const wrapper = mountRegister()
    expect(wrapper.find('#promo_code').exists()).toBe(enabled)
    await flushPromises()
    expect(wrapper.find('#promo_code').exists()).toBe(false)
    wrapper.unmount()
  })
})
