import type { CNAPIProtocol, CNAdaptiveBaseURLs } from '@/core/constants/account'
export type OllamaCloudAccountMode = 'ollama_legacy' | 'ollama_credits'
export interface OllamaCloudAccountSettings {
  mode: OllamaCloudAccountMode
  monthlyCreditUsd: string
  protocol: CNAPIProtocol
  baseURLs: CNAdaptiveBaseURLs
}
export function defaultOllamaCloudSettings(credentials: Record<string, unknown> = {}): OllamaCloudAccountSettings {
 const urls = (credentials.api_base_urls || {}) as Partial<CNAdaptiveBaseURLs>
 return { mode: credentials.account_mode === 'ollama_credits' ? 'ollama_credits' : 'ollama_legacy', monthlyCreditUsd: String(credentials.monthly_credit_usd ?? 60), protocol: ['adaptive','responses','anthropic','chat_completions'].includes(String(credentials.api_protocol)) ? credentials.api_protocol as CNAPIProtocol : 'adaptive', baseURLs: {chat_completions: urls.chat_completions || String(credentials.base_url || 'https://ollama.com/v1'), responses: urls.responses || 'https://ollama.com/v1', anthropic: urls.anthropic || 'https://ollama.com'} }
}
export function applyOllamaCloudCredentials(credentials: Record<string, unknown>, settings: OllamaCloudAccountSettings): boolean {
 const credit = Number(settings.monthlyCreditUsd)
 if (settings.mode === 'ollama_credits' && (!Number.isFinite(credit) || credit <= 0)) return false
 credentials.account_mode = settings.mode
 credentials.api_protocol = settings.protocol
 if (settings.mode === 'ollama_credits') {
   credentials.monthly_credit_usd = credit
   credentials.account_scheduling_threshold = null
 }
 else delete credentials.monthly_credit_usd
 if (settings.protocol === 'adaptive') {
 credentials.api_base_urls = {...settings.baseURLs}
 credentials.base_url = settings.baseURLs.chat_completions.trim()
 } else { delete credentials.api_base_urls }
 return true
}
