import { describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import OpenCodeProtocolRulesEditor from '../presentation/widgets/OpenCodeProtocolRulesEditor.vue'
import type { OpenCodeProtocolRule } from '../presentation/openCodeProtocolRules'

vi.mock('vue-i18n', async () => {
  const actual = await vi.importActual<typeof import('vue-i18n')>('vue-i18n')
  return { ...actual, useI18n: () => ({ t: (key: string) => key }) }
})

function mountEditor(rows: OpenCodeProtocolRule[]) {
  return mount(OpenCodeProtocolRulesEditor, {
    props: { rows, plan: 'go' },
    global: { stubs: { Icon: true } },
  })
}

describe('OpenCodeProtocolRulesEditor protocol sets', () => {
  it('toggles additional protocols and preserves the preferred protocol', async () => {
    const rows: OpenCodeProtocolRule[] = [{ pattern: 'gpt-*', protocol: 'responses' }]
    const wrapper = mountEditor(rows)

    const chat = wrapper.get('[data-testid="opencode-protocol-extra-0-chat_completions"]')
    expect(chat.attributes('aria-pressed')).toBe('false')
    await chat.trigger('click')

    expect(rows[0]).toEqual({ pattern: 'gpt-*', protocol: 'responses', extraProtocols: ['chat_completions'] })
    expect(wrapper.get('[data-testid="opencode-protocol-extra-0-chat_completions"]').attributes('aria-pressed'))
      .toBe('true')
  })

  it('switches preferred protocol within the set without removing supported protocols', async () => {
    const rows: OpenCodeProtocolRule[] = [{
      pattern: 'gpt-*',
      protocol: 'responses',
      extraProtocols: ['chat_completions', 'anthropic'],
    }]
    const wrapper = mountEditor(rows)

    await wrapper.get('[data-testid="opencode-protocol-value-0"]').setValue('chat_completions')

    expect(rows[0]).toEqual({
      pattern: 'gpt-*',
      protocol: 'chat_completions',
      extraProtocols: ['responses', 'anthropic'],
    })
  })
})
