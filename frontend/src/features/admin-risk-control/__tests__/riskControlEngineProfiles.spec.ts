import { describe, expect, it } from 'vitest'
import { reactive } from 'vue'
import {
  buildModerationEngineDraftPayload,
  captureModerationEngineDraft,
  createModerationEngineDraft,
} from '@/features/admin-risk-control/presentation/composables/riskControlEngineProfiles'

const keyStatus = {
  index: 0,
  key_hash: 'hash',
  masked: 'sk-...test',
  status: 'ok' as const,
  failure_count: 0,
  success_count: 1,
  last_error: '',
  last_latency_ms: 42,
  last_http_status: 200,
  last_tested: true,
  configured: true,
}

describe('risk control engine profiles', () => {
  it('uses independent defaults and percentage scales for OpenAI and TypeSafe', () => {
    const openAI = createModerationEngineDraft(undefined, 'openai')
    const typeSafe = createModerationEngineDraft(undefined, 'typesafe')

    expect(openAI).toMatchObject({
      base_url: 'https://api.openai.com',
      model: 'omni-moderation-latest',
      thresholds: { harassment: 98, sexual: 65 },
    })
    expect(typeSafe).toMatchObject({
      base_url: 'https://api.typesafe.ai',
      model: 'jev-latest',
      thresholds: { harassment: 80, sexual: 80 },
    })
  })

  it('fills missing TypeSafe thresholds from the selected engine and preserves explicit zero', () => {
    const draft = createModerationEngineDraft({ thresholds: { sexual: 0 } }, 'typesafe')
    expect(draft.thresholds).toMatchObject({ sexual: 0, harassment: 80 })
    expect(buildModerationEngineDraftPayload(draft).thresholds).toMatchObject({ sexual: 0, harassment: 0.8 })
  })

  it('copies reactive profile drafts without retaining nested mutable state', () => {
    const draft = reactive(createModerationEngineDraft(undefined, 'typesafe'))
    draft.api_keys_text = 'typesafe-key'
    draft.api_key_statuses = [keyStatus]
    draft.thresholds.sexual = 71.5

    const captured = captureModerationEngineDraft(draft, ['delete-hash'])
    draft.api_key_statuses[0]!.masked = 'changed'
    draft.thresholds.sexual = 10

    expect(captured).toMatchObject({
      api_keys_text: 'typesafe-key',
      api_key_statuses: [{ masked: 'sk-...test' }],
      thresholds: { sexual: 71.5 },
      pendingDeletes: ['delete-hash'],
    })
  })

  it('serializes thresholds as probabilities and protects inactive empty replacement drafts', () => {
    const draft = createModerationEngineDraft(undefined, 'typesafe')
    draft.thresholds.sexual = 82.5
    draft.api_keys_mode = 'replace'

    expect(() => buildModerationEngineDraftPayload(draft)).toThrow('empty replacement keys')
    expect(buildModerationEngineDraftPayload(draft, true)).toMatchObject({
      api_keys_mode: 'append',
      thresholds: { sexual: 0.825 },
    })
    expect(buildModerationEngineDraftPayload(draft, true).api_keys).toBeUndefined()
  })
})
