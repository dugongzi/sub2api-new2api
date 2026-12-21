import { toRaw } from 'vue'
import type {
  ContentModerationAPIKeyStatus,
  ContentModerationConfig,
  ModerationEngine,
  UpdateModerationEngineConfig,
} from '@/features/admin-risk-control/data/datasources/adminRiskControlDatasource'
import {
  buildRiskThresholdPayload,
  parseApiKeys,
  riskThresholdCategories,
  riskThresholdDefaults,
  riskThresholdsFromConfig,
} from '@/features/admin-risk-control/presentation/composables/riskControlFormResolvers'

export interface ModerationEngineDraft {
  base_url: string
  model: string
  proxy_id: number | null
  api_keys_text: string
  api_key_configured: boolean
  api_key_masked: string
  api_key_count: number
  api_key_masks: string[]
  api_key_statuses: ContentModerationAPIKeyStatus[]
  api_keys_mode: 'append' | 'replace'
  clear_api_key: boolean
  timeout_ms: number
  retry_count: number
  thresholds: Record<string, number>
  pendingDeletes: string[]
}

export const moderationEngineOptions = [
  { value: 'openai', label: 'OpenAI' },
  { value: 'typesafe', label: 'TypeSafe AI' },
]

export function moderationEngineLabel(engine: ModerationEngine): string {
  return engine === 'typesafe' ? 'TypeSafe AI' : 'OpenAI'
}

const engineDefaults = {
  openai: { baseURL: 'https://api.openai.com', model: 'omni-moderation-latest' },
  typesafe: { baseURL: 'https://api.typesafe.ai', model: 'jev-latest' },
} as const

export function captureModerationEngineDraft(
  form: Omit<ModerationEngineDraft, 'pendingDeletes'>,
  pendingDeletes: string[],
): ModerationEngineDraft {
  return cloneModerationEngineDraft({
    base_url: form.base_url,
    model: form.model,
    proxy_id: form.proxy_id,
    api_keys_text: form.api_keys_text,
    api_key_configured: form.api_key_configured,
    api_key_masked: form.api_key_masked,
    api_key_count: form.api_key_count,
    api_key_masks: form.api_key_masks,
    api_key_statuses: form.api_key_statuses,
    api_keys_mode: form.api_keys_mode,
    clear_api_key: form.clear_api_key,
    timeout_ms: form.timeout_ms,
    retry_count: form.retry_count,
    thresholds: form.thresholds,
    pendingDeletes,
  })
}

export function cloneModerationEngineDraft(draft: ModerationEngineDraft): ModerationEngineDraft {
  return JSON.parse(JSON.stringify(toRaw(draft))) as ModerationEngineDraft
}

export function createModerationEngineDraft(
  config: Partial<ContentModerationConfig> | undefined,
  engine: ModerationEngine,
): ModerationEngineDraft {
  const fallbackThresholds = Object.fromEntries(riskThresholdCategories.map((key) => [
    key,
    engine === 'typesafe' ? 0.8 : riskThresholdDefaults[key] / 100,
  ]))
  return {
    base_url: config?.base_url || engineDefaults[engine].baseURL,
    model: config?.model || engineDefaults[engine].model,
    proxy_id: config?.proxy_id ?? null,
    api_keys_text: '',
    api_key_configured: config?.api_key_configured ?? false,
    api_key_masked: config?.api_key_masked ?? '',
    api_key_count: config?.api_key_count ?? 0,
    api_key_masks: [...(config?.api_key_masks ?? [])],
    api_key_statuses: [...(config?.api_key_statuses ?? [])],
    api_keys_mode: 'append',
    clear_api_key: false,
    timeout_ms: config?.timeout_ms ?? 3000,
    retry_count: config?.retry_count ?? 2,
    thresholds: riskThresholdsFromConfig({ ...fallbackThresholds, ...config?.thresholds }),
    pendingDeletes: [],
  }
}

export function buildModerationEngineUpdates(
  active: ModerationEngine,
  drafts: Partial<Record<ModerationEngine, ModerationEngineDraft>>,
  saved: ContentModerationConfig | null,
): Partial<Record<ModerationEngine, UpdateModerationEngineConfig>> {
  const updates: Partial<Record<ModerationEngine, UpdateModerationEngineConfig>> = {}
  for (const engine of ['openai', 'typesafe'] as const) {
    const draft = drafts[engine]
    if (!draft) continue
    const profile = buildModerationEngineDraftPayload(draft, engine !== active)
    if (engine !== active) {
      // Compare only writable fields. Key health can change while a draft is open.
      const legacy = (saved?.engine ?? 'openai') === engine ? saved : undefined
      const baseline = createModerationEngineDraft(saved?.engine_configs?.[engine] ?? legacy ?? undefined, engine)
      if (JSON.stringify(profile) === JSON.stringify(buildModerationEngineDraftPayload(baseline))) continue
    }
    updates[engine] = profile
  }
  return updates
}

export function buildModerationEngineDraftPayload(
  draft: ModerationEngineDraft,
  allowEmptyReplace = false,
): UpdateModerationEngineConfig {
  const keys = parseApiKeys(draft.api_keys_text)
  const emptyReplace = !draft.clear_api_key && draft.api_keys_mode === 'replace' && keys.length === 0
  if (emptyReplace && !allowEmptyReplace) {
    throw new Error('empty replacement keys')
  }
  return {
    base_url: draft.base_url,
    model: draft.model,
    proxy_id: draft.proxy_id ?? 0,
    timeout_ms: Number(draft.timeout_ms) || 3000,
    retry_count: Number(draft.retry_count) || 0,
    thresholds: buildRiskThresholdPayload(draft.thresholds),
    clear_api_key: draft.clear_api_key,
    api_keys: keys.length ? keys : undefined,
    api_keys_mode: emptyReplace ? 'append' : draft.api_keys_mode,
    delete_api_key_hashes: draft.pendingDeletes,
  }
}
