import { describe, expect, it } from 'vitest'
import {
  defaultOpenCodeProtocolRules,
  normalizeOpenCodeProtocolRules,
  parseOpenCodeProtocolRules,
  updateOpenCodeProtocolRuleDefaults,
} from '../presentation/openCodeProtocolRules'

describe('OpenCode protocol rule credential round-trip', () => {
  it('hydrates and serializes preferred and additional protocols in backend shape', () => {
    const hydrated = parseOpenCodeProtocolRules([
      {
        pattern: ' GPT-* ',
        protocol: 'responses',
        protocols: ['responses', 'anthropic', 'chat_completions', 'anthropic'],
      },
      { pattern: 'qwen*', protocols: ['anthropic', 'chat_completions'] },
      { pattern: 'trimmed-*', protocol: ' ', protocols: [' anthropic ', 'chat_completions'] },
      { pattern: 'single-*', protocol: 'chat_completions', protocols: ['chat_completions'] },
    ], 'go')

    expect(hydrated).toEqual([
      { pattern: 'GPT-*', protocol: 'responses', extraProtocols: ['anthropic', 'chat_completions'] },
      { pattern: 'qwen*', protocol: 'anthropic', extraProtocols: ['chat_completions'] },
      { pattern: 'trimmed-*', protocol: 'anthropic', extraProtocols: ['chat_completions'] },
      { pattern: 'single-*', protocol: 'chat_completions' },
    ])
    expect(normalizeOpenCodeProtocolRules(hydrated)).toEqual([
      {
        pattern: 'gpt-*',
        protocol: 'responses',
        protocols: ['responses', 'anthropic', 'chat_completions'],
      },
      { pattern: 'qwen*', protocol: 'anthropic', protocols: ['anthropic', 'chat_completions'] },
      { pattern: 'trimmed-*', protocol: 'anthropic', protocols: ['anthropic', 'chat_completions'] },
      { pattern: 'single-*', protocol: 'chat_completions' },
    ])
  })

  it('uses the backend protocol field as preferred even when the array lists another first', () => {
    const [rule] = parseOpenCodeProtocolRules([
      { pattern: 'gpt-*', protocol: 'responses', protocols: ['chat_completions', 'anthropic'] },
    ], 'go')

    expect(rule).toEqual({
      pattern: 'gpt-*',
      protocol: 'responses',
      extraProtocols: ['chat_completions', 'anthropic'],
    })
    expect(normalizeOpenCodeProtocolRules([rule])).toEqual([{
      pattern: 'gpt-*',
      protocol: 'responses',
      protocols: ['responses', 'chat_completions', 'anthropic'],
    }])
  })

  it('does not discard a custom protocol set when changing the account mode', () => {
    const current = defaultOpenCodeProtocolRules('go')
    current[0].extraProtocols = ['chat_completions']

    expect(updateOpenCodeProtocolRuleDefaults(current, 'go', 'zen')).toEqual(current)
    expect(updateOpenCodeProtocolRuleDefaults(defaultOpenCodeProtocolRules('go'), 'go', 'zen'))
      .toEqual(defaultOpenCodeProtocolRules('zen'))
  })
})
