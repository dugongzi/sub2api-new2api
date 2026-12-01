import { mount } from '@vue/test-utils'
import { defineComponent, h } from 'vue'
import { createI18n } from 'vue-i18n'
import { describe, expect, it } from 'vitest'
import { useRegistrationError } from '../presentation/composables/useRegistrationError'

const ErrorText = defineComponent({
  setup() {
    const message = useRegistrationError()
    return () => h('span', message({ reason: 'EMAIL_DOMAIN_REGISTRATION_LIMIT' }, 'fallback'))
  },
})

describe('registration domain quota error', () => {
  it.each([
    ['en', 'This email domain cannot register another account.'],
    ['zh', '该邮箱域名无法注册新账户。'],
  ])('renders the service reason in %s', (locale, expected) => {
    const i18n = createI18n({ legacy: false, locale })
    const wrapper = mount(ErrorText, { global: { plugins: [i18n] } })
    expect(wrapper.text()).toContain(expected)
    wrapper.unmount()
  })
})
