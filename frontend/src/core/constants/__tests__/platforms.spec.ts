import { describe, expect, it } from 'vitest'
import { CONCRETE_PLATFORM_OPTIONS, GROUP_PLATFORM_OPTIONS } from '../platforms'
import { platformLabel } from '@/core/utils/platformColors'

describe('static platform options', () => {
  it('exposes every account platform in display order, including local Multimodal', () => {
    expect(CONCRETE_PLATFORM_OPTIONS.map(({ value, label }) => [value, label])).toEqual([
      ['anthropic', 'Anthropic'], ['openai', 'OpenAI'], ['gemini', 'Gemini'], ['antigravity', 'Antigravity'],
      ['grok', 'Grok'], ['kimi', 'Kimi'], ['zhipu', 'Zhipu GLM'], ['deepseek', 'DeepSeek'],
      ['ollama_cloud', 'Ollama Cloud'], ['minimax', 'MiniMax'], ['opencode_go', 'OpenCode'], ['typesafe', 'TypeSafe / Jev'],
      ['multimodal', 'Multimodal'], ['command_code', 'Command Code'], ['cline', 'Cline'],
    ])
  })

  it('appends only Composite for group-backed filters', () => {
    expect(GROUP_PLATFORM_OPTIONS).toEqual([...CONCRETE_PLATFORM_OPTIONS, { value: 'composite', label: 'Composite' }])
  })

  it('preserves an unknown identifier and labels an empty identifier API', () => {
    expect(platformLabel('unregistered')).toBe('unregistered')
    expect(platformLabel('')).toBe('API')
  })
})
