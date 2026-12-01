import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'
import { PROVIDERS } from '@/core/constants/channelMonitor'
import ProviderIcon from '../presentation/widgets/ProviderIcon.vue'

describe('monitor provider icons', () => {
  it.each(PROVIDERS)('renders a provider path for %s', (provider) => {
    expect(mount(ProviderIcon, { props: { provider } }).get('path').attributes('d')).toBeTruthy()
  })

  it('uses an initial for an unknown provider', () => {
    expect(mount(ProviderIcon, { props: { provider: 'other' } }).text()).toBe('O')
  })
})
