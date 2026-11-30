import { describe, expect, it } from 'vitest'
import { normalizeOpenAIEndpointCapabilities, readOpenAIEndpointCapabilities } from '../presentation/accountFormPolicy'

describe('OpenAI Seedance endpoint capability', () => {
  it('keeps legacy defaults opted out while normalizing explicit Seedance values', () => {
    expect(readOpenAIEndpointCapabilities()).toEqual(['chat_completions', 'embeddings', 'decisions'])
    expect(readOpenAIEndpointCapabilities({ openai_capabilities: ['seedance'] })).toEqual(['seedance'])
    expect(readOpenAIEndpointCapabilities({ openai_capabilities: { seedance: true } })).toEqual(['seedance'])
    expect(normalizeOpenAIEndpointCapabilities([])).toEqual(['chat_completions', 'embeddings', 'decisions'])
  })
})
