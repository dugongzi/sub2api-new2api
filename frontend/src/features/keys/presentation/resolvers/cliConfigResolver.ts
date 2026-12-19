export interface FileConfig {
  path: string
  content: string
  hint?: string
  tokens?: Array<{ text: string; className: string }>
}

export function normalizeGatewayBaseUrls(rawBaseUrl: string) {
  const baseUrl = rawBaseUrl || (typeof window !== 'undefined' ? window.location.origin : '')
  const baseRoot = baseUrl.replace(/\/v1\/?$/, '').replace(/\/+$/, '')
  const ensureV1 = (value: string) => {
    const trimmed = value.replace(/\/+$/, '')
    return trimmed.endsWith('/v1') ? trimmed : `${trimmed}/v1`
  }
  const ensureV1Beta = (value: string) => {
    const trimmed = value.replace(/\/+$/, '')
    return trimmed.endsWith('/v1beta') ? trimmed : `${trimmed}/v1beta`
  }

  return {
    baseUrl,
    baseRoot,
    apiBase: ensureV1(baseRoot),
    antigravityRoot: `${baseRoot}/antigravity`,
    antigravityBase: ensureV1(`${baseRoot}/antigravity`),
    antigravityGeminiBase: ensureV1Beta(`${baseRoot}/antigravity`),
    geminiBase: ensureV1Beta(baseRoot)
  }
}
