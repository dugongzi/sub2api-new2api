import { createPinia } from 'pinia'
import { mount } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'

import type { ChannelMonitor } from '@/features/admin-channel-monitor/data/datasources/adminChannelMonitorDatasource'
import MonitorPrimaryModelCell from '../presentation/widgets/MonitorPrimaryModelCell.vue'


vi.mock('vue-i18n', async () => {
  const actual = await vi.importActual<typeof import('vue-i18n')>('vue-i18n')
  return {
    ...actual,
    useI18n: () => ({ t: (key: string) => key }),
  }
})

function makeRow(overrides: Partial<ChannelMonitor> = {}): ChannelMonitor {
  return {
    id: 1,
    name: 'kimi-coding',
    provider: 'kimi',
    api_mode: 'chat_completions',
    endpoint: '',
    api_key_masked: '',
    primary_model: 'live-probe-model',
    extra_models: [],
    group_name: '',
    enabled: true,
    interval_seconds: 60,
    jitter_seconds: 0,
    last_checked_at: null,
    created_by: 1,
    created_at: '2026-08-18T00:00:00Z',
    updated_at: '2026-08-18T00:00:00Z',
    primary_status: 'operational',
    primary_latency_ms: null,
    availability_7d: 100,
    extra_models_status: [],
    template_id: null,
    extra_headers: {},
    body_override_mode: 'off',
    body_override: null,
    ...overrides,
  }
}

function mountCell(row: ChannelMonitor) {
  return mount(MonitorPrimaryModelCell, {
    props: { row },
    global: {
      plugins: [createPinia()],
      stubs: { HelpTooltip: { template: '<div><slot name="trigger" /><slot /></div>' } },
    },
  })
}

describe('active monitor model cell', () => {
  it('displays the recorded primary model and the latest results of its additional models', () => {
    const wrapper = mountCell(makeRow({
      extra_models: ['secondary'],
      extra_models_status: [{ model: 'secondary', status: 'operational', latency_ms: 53 }],
    }))
    expect(wrapper.text()).toContain('live-probe-model')
    expect(wrapper.get('tbody').text()).toContain('secondary')
    expect(wrapper.get('tbody').text()).toContain('53')
  })
})
