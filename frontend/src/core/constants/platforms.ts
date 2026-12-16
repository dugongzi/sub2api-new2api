import type { AccountPlatform } from '@/types'
import { platformLabel } from '@/core/utils/platformColors'

const concretePlatforms: AccountPlatform[] = [
  'anthropic', 'openai', 'gemini', 'antigravity', 'grok', 'kimi', 'zhipu', 'deepseek',
  'ollama_cloud', 'minimax', 'opencode_go', 'typesafe', 'multimodal', 'command_code', 'cline',
]

export const CONCRETE_PLATFORM_OPTIONS = concretePlatforms.map(value => ({ value, label: platformLabel(value) }))
export const GROUP_PLATFORM_OPTIONS = [...CONCRETE_PLATFORM_OPTIONS, { value: 'composite' as const, label: platformLabel('composite') }]
