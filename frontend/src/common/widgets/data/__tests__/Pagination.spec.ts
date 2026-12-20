import { mount } from '@vue/test-utils'
import { expect, it, vi } from 'vitest'
import Pagination from '../Pagination.vue'

vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))

it('honors caller page sizes and rejects invalid changes', () => {
  const wrapper = mount(Pagination, {
    props: { total: 99, page: 1, pageSize: 7, pageSizeOptions: [13, -2, 7, 7, 1.5] },
    global: { stubs: { Select: true, Icon: true } },
  })
  const select = wrapper.getComponent({ name: 'Select' })
  expect(select.props('options')).toEqual([{ value: 7, label: '7' }, { value: 13, label: '13' }])
  select.vm.$emit('update:modelValue', -1)
  expect(wrapper.emitted('update:pageSize')).toBeUndefined()
  select.vm.$emit('update:modelValue', '13')
  expect(wrapper.emitted('update:pageSize')).toEqual([[13]])
  wrapper.unmount()
})
