// Built-in starter model catalogs for the
// model-routed Command Code and Cline platforms. Admins can still add any
// other model; the catalog only seeds the whitelist picker.

export type ModelRoutedProviderPlatform = 'command_code' | 'cline'

export const COMMAND_CODE_MODELS = [
  'claude-sonnet-4-6',
  'gpt-5.5',
  'deepseek/deepseek-v4-flash',
  'deepseek/deepseek-v4-flash-fast',
  'zai-org/GLM-5.3',
]

export const CLINE_MODELS = [
  'deepseek/deepseek-v4-flash',
  'cline-pass/glm-5.3-flash',
  'cline-pass/glm-5.3',
]

export function isModelRoutedProviderPlatform(platform: string): platform is ModelRoutedProviderPlatform {
  return platform === 'command_code' || platform === 'cline'
}

export function modelRoutedProviderModels(platform: ModelRoutedProviderPlatform): string[] {
  return platform === 'command_code' ? COMMAND_CODE_MODELS : CLINE_MODELS
}
