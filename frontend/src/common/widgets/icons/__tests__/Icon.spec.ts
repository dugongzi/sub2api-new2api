import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'
import Icon from '../Icon.vue'

describe('Icon', () => {
  it('renders the trophy and updates the glyph when switching icons', async () => {
    const wrapper = mount(Icon, { props: { name: 'trophy' } })
    const trophy = wrapper.get('path').attributes('d')
    expect(trophy).toMatch(/^M16\.5 18\.75/)
    await wrapper.setProps({ name: 'mcp' })
    expect(wrapper.get('path').attributes('d')).not.toBe(trophy)
  })
})
