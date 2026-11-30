import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import CNBaseUrlPresets from '../presentation/widgets/CNBaseUrlPresets.vue'

describe('CNBaseUrlPresets', () => {
  it('filters endpoint presets by protocol and emits the selected mode and URL', async () => {
    const wrapper = mount(CNBaseUrlPresets, {
      props: { platform: 'kimi', mode: 'payg', protocol: 'chat_completions', currentUrl: 'https://api.moonshot.cn/v1' },
    })
    const buttons = wrapper.findAll('[data-testid="cn-base-url-preset"]')
    expect(buttons).toHaveLength(2)
    expect(wrapper.text()).toContain('Moonshot')
    expect(wrapper.text()).toContain('Kimi For Coding')
    expect(wrapper.text()).not.toContain('Anthropic')

    await buttons[1]!.trigger('click')
    expect(wrapper.emitted('select')?.[0]?.[0]).toEqual({
      mode: 'coding',
      protocol: 'chat_completions',
      label: 'Kimi For Coding',
      url: 'https://api.kimi.com/coding/v1',
    })
  })

  it('preserves the MiniMax China and international presets', () => {
    const wrapper = mount(CNBaseUrlPresets, {
      props: { platform: 'minimax', mode: 'payg', protocol: 'chat_completions' },
    })
    expect(wrapper.text()).toContain('MiniMax CN')
    expect(wrapper.text()).toContain('MiniMax Intl')
  })
})
