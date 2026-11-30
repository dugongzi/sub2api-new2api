import { defineComponent } from 'vue'
import { mount } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'
import LogRetentionSelect from '../presentation/widgets/LogRetentionSelect.vue'

vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string, params?: Record<string, unknown>) =>
  params ? `${key}:${String(params.days)}` : key }) }))

const SelectStub = defineComponent({
  name: 'SelectStub',
  props: {
    modelValue: { type: [String, Number], required: true },
    options: { type: Array, required: true },
    disabled: { type: Boolean, default: false },
    ariaLabel: { type: String, default: '' },
  },
  emits: ['update:modelValue'],
  template: '<div data-test="select-stub" />',
})

const mountSelect = (props: { modelValue: number; label?: string; allowForever?: boolean; disabled?: boolean }) =>
  mount(LogRetentionSelect, {
    props: { label: 'Retention', ...props },
    global: { stubs: { Select: SelectStub } },
  })

describe('LogRetentionSelect', () => {
  it('offers retention presets and emits a selected day count', async () => {
    const wrapper = mountSelect({ modelValue: 30 })
    const select = wrapper.findComponent(SelectStub)
    expect(select.props('modelValue')).toBe(30)
    expect(select.props('options')).toEqual(expect.arrayContaining([
      expect.objectContaining({ value: 7, label: 'admin.ops.systemLogs.retentionDaysOption:7' }),
      expect.objectContaining({ value: 'custom', label: 'admin.ops.systemLogs.retentionDaysCustom' }),
    ]))
    select.vm.$emit('update:modelValue', 7)
    expect(wrapper.emitted('update:modelValue')).toEqual([[7]])
  })

  it('uses the custom field for arbitrary days and can disable editing', async () => {
    const wrapper = mountSelect({ modelValue: 42 })
    const select = wrapper.findComponent(SelectStub)
    expect(select.props('modelValue')).toBe('custom')
    expect(wrapper.get('input').attributes('min')).toBe('1')
    expect(wrapper.get('input').attributes('max')).toBe('3650')
    await wrapper.get('input').setValue('90')
    expect(wrapper.emitted('update:modelValue')?.at(-1)).toEqual([90])

    const disabled = mountSelect({ modelValue: 30, disabled: true })
    expect(disabled.findComponent(SelectStub).props('disabled')).toBe(true)
  })

  it('exposes the forever option only when enabled', () => {
    const wrapper = mountSelect({ modelValue: 0, allowForever: true })
    expect(wrapper.findComponent(SelectStub).props('options')).toEqual(expect.arrayContaining([
      expect.objectContaining({ value: 0, label: 'admin.ops.systemLogs.retentionForever' }),
    ]))
    expect(wrapper.findComponent(SelectStub).props('modelValue')).toBe(0)
  })
})
