import { mount } from '@vue/test-utils'
import { nextTick } from 'vue'
import { describe, expect, it, vi } from 'vitest'
import SupportedModelChip from '../presentation/widgets/SupportedModelChip.vue'

vi.mock('vue-i18n', async () => {
  const actual = await vi.importActual<typeof import('vue-i18n')>('vue-i18n')
  return { ...actual, useI18n: () => ({ t: (key: string) => key }) }
})

const videoModel = {
  name: 'video-test',
  platform: 'grok',
  pricing: {
    billing_mode: 'video' as const,
    input_price: null,
    output_price: null,
    cache_write_price: null,
    cache_read_price: null,
    image_input_price: null,
    image_output_price: null,
    per_request_price: 0.05,
    intervals: [
      { tier_label: '480p', min_tokens: 0, max_tokens: null, input_price: null, output_price: null, cache_write_price: null, cache_read_price: null, per_request_price: 0 },
      { tier_label: '720p', min_tokens: 0, max_tokens: null, input_price: null, output_price: null, cache_write_price: null, cache_read_price: null, per_request_price: 0.12 }
    ]
  }
}

describe('SupportedModelChip video pricing', () => {
  it.each(['availableChannels.pricing', 'admin.availableChannels.pricing'])(
    'labels per-second video prices using %s', async (pricingKeyPrefix) => {
      const wrapper = mount(SupportedModelChip, {
        attachTo: document.body,
        props: { model: videoModel, pricingKeyPrefix }
      })
      try {
        await wrapper.find('[tabindex="0"]').trigger('mouseenter')
        await nextTick()
        const tooltip = document.body.querySelector('[role="tooltip"]')
        expect(tooltip?.textContent).toContain(`${pricingKeyPrefix}.billingModeVideo`)
        expect(tooltip?.textContent).toContain(`${pricingKeyPrefix}.videoPrice`)
        expect(tooltip?.textContent).toContain(`$0.05 ${pricingKeyPrefix}.unitPerSecond`)
        expect(tooltip?.textContent).toContain(`$0 ${pricingKeyPrefix}.unitPerSecond`)
        expect(tooltip?.textContent).toContain(`$0.12 ${pricingKeyPrefix}.unitPerSecond`)
        await wrapper.setProps({ model: { ...videoModel, pricing: { ...videoModel.pricing, per_request_price: null } } })
        expect(tooltip?.textContent).not.toContain(`${pricingKeyPrefix}.videoPrice`)
        await wrapper.setProps({ model: { ...videoModel, pricing: { ...videoModel.pricing, per_request_price: 0 } } })
        expect(tooltip?.textContent).toContain(`$0 ${pricingKeyPrefix}.unitPerSecond`)
      } finally {
        wrapper.unmount()
      }
    }
  )

  it.each(['availableChannels.pricing', 'admin.availableChannels.pricing'])(
    'uses the reported platform to label cache lifetimes in %s', async (pricingKeyPrefix) => {
      const model = { ...videoModel, platform: '', pricing: {
        ...videoModel.pricing, billing_mode: 'token' as const, cache_write_price: 0, cache_write_12h_price: 0
      } }
      const wrapper = mount(SupportedModelChip, {
        attachTo: document.body, props: { model, pricingKeyPrefix, platformHint: 'openai' }
      })
      try {
        await wrapper.find('[tabindex="0"]').trigger('mouseenter')
        const tooltip = document.body.querySelector('[role="tooltip"]')
        expect(tooltip?.textContent).toContain(`${pricingKeyPrefix}.cacheWrite30mPrice`)
        expect(tooltip?.querySelector(`[title="${pricingKeyPrefix}.cacheWrite12hHint"]`)).not.toBeNull()
        await wrapper.setProps({ model: { ...model, platform: 'anthropic' } })
        expect(tooltip?.textContent).toContain(`${pricingKeyPrefix}.cacheWrite5mPrice`)
        expect(tooltip?.textContent).not.toContain(`${pricingKeyPrefix}.cacheWrite30mPrice`)
      } finally {
        wrapper.unmount()
      }
    }
  )

  it('shows tier prices derived from base token prices and interval multipliers', async () => {
    const wrapper = mount(SupportedModelChip, {
      attachTo: document.body,
      props: {
        model: {
          name: 'gpt-test',
          platform: '',
          pricing: {
            billing_mode: 'token',
            input_price: 10e-6,
            output_price: 50e-6,
            cache_write_price: null,
            cache_read_price: null,
            cache_write_1h_price: null,
            cache_write_12h_price: null,
            image_input_price: null,
            image_output_price: null,
            per_request_price: null,
            intervals: [{
              min_tokens: 272000,
              max_tokens: null,
              input_price: null,
              output_price: null,
              cache_write_price: null,
              cache_read_price: null,
              cache_write_1h_price: null,
              cache_write_12h_price: null,
              input_multiplier: 2,
              output_multiplier: 1.5,
              per_request_price: null
            }]
          }
        },
        showPlatform: false
      }
    })

    await wrapper.find('[tabindex="0"]').trigger('mouseenter')
    await nextTick()

    expect(document.body.textContent).toContain('$20 / $75')
    wrapper.unmount()
  })
})

it('shows CNY on the channel price and the tier prices without converting amounts', async () => {
  const wrapper = mount(SupportedModelChip, {
    attachTo: document.body,
    props: { model: { ...videoModel, currency: 'CNY' } }
  })
  try {
    await wrapper.find('[tabindex="0"]').trigger('mouseenter')
    await nextTick()
    const text = document.body.querySelector('[role="tooltip"]')?.textContent
    expect(text).toContain('¥0.05')
    expect(text).toContain('¥0.1')
    expect(text).not.toContain('$')
  } finally {
    wrapper.unmount()
  }
})
