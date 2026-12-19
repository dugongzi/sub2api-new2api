import {
  defaultOpenCodeProtocolRules as defaultProtocolRules,
  type CNNativeAPIProtocol,
  type OpenCodeAccountMode,
  type OpenCodeProtocolRule as BaseOpenCodeProtocolRule,
} from '@/core/constants/account'

/** Protocols supported by a model; the preferred protocol is stored separately in `protocol`. */
export type OpenCodeProtocolRule = BaseOpenCodeProtocolRule & {
  extraProtocols?: CNNativeAPIProtocol[]
}

export interface OpenCodeProtocolRuleCredential {
  pattern: string
  protocol: CNNativeAPIProtocol
  protocols?: CNNativeAPIProtocol[]
}

const NATIVE_PROTOCOLS = ['chat_completions', 'anthropic', 'responses'] as const

function isNativeProtocol(value: unknown): value is CNNativeAPIProtocol {
  return typeof value === 'string' && (NATIVE_PROTOCOLS as readonly string[]).includes(value)
}

function normalizeExtraProtocols(
  preferred: CNNativeAPIProtocol,
  protocols: unknown,
): CNNativeAPIProtocol[] {
  if (!Array.isArray(protocols)) return []

  const seen = new Set<CNNativeAPIProtocol>([preferred])
  const extras: CNNativeAPIProtocol[] = []
  for (const value of protocols) {
    const protocol = typeof value === 'string' ? value.trim() : value
    if (!isNativeProtocol(protocol) || seen.has(protocol)) continue
    seen.add(protocol)
    extras.push(protocol)
  }
  return extras
}

export function cloneOpenCodeProtocolRules(rules: OpenCodeProtocolRule[]): OpenCodeProtocolRule[] {
  return rules.map(rule => ({
    ...rule,
    ...(rule.extraProtocols ? { extraProtocols: [...rule.extraProtocols] } : {}),
  }))
}

export function defaultOpenCodeProtocolRules(mode: OpenCodeAccountMode): OpenCodeProtocolRule[] {
  return defaultProtocolRules(mode).map(rule => ({ ...rule }))
}

export function defaultCommandCodeProtocolRules(): OpenCodeProtocolRule[] {
  return [
    { pattern: 'claude-*', protocol: 'anthropic' },
    { pattern: 'gpt-*', protocol: 'responses', extraProtocols: ['chat_completions'] },
    { pattern: 'anthropic/claude-*', protocol: 'anthropic' },
    { pattern: 'openai/gpt-*', protocol: 'responses', extraProtocols: ['chat_completions'] },
  ]
}

/** Hydrate the backend's `protocols` array without losing its order or preferred protocol. */
export function parseOpenCodeProtocolRules(
  raw: unknown,
  mode: OpenCodeAccountMode,
): OpenCodeProtocolRule[] {
  if (!Array.isArray(raw)) return defaultOpenCodeProtocolRules(mode)

  return raw.flatMap((item): OpenCodeProtocolRule[] => {
    if (!item || typeof item !== 'object') return []

    const entry = item as Record<string, unknown>
    const pattern = typeof entry.pattern === 'string' ? entry.pattern.trim() : ''
    const protocols = Array.isArray(entry.protocols)
      ? entry.protocols.map(value => typeof value === 'string' ? value.trim() : value)
      : undefined
    const storedProtocol = typeof entry.protocol === 'string' ? entry.protocol.trim() : entry.protocol
    const protocolValue = storedProtocol == null || storedProtocol === ''
      ? protocols?.[0]
      : storedProtocol
    if (!pattern || !isNativeProtocol(protocolValue)) return []

    const extraProtocols = normalizeExtraProtocols(protocolValue, protocols)
    return [{
      pattern,
      protocol: protocolValue,
      ...(extraProtocols.length > 0 ? { extraProtocols } : {}),
    }]
  })
}

/** Serialize editor rows to the JSON shape accepted by backend credentials.protocol_rules. */
export function normalizeOpenCodeProtocolRules(
  rules: OpenCodeProtocolRule[],
): OpenCodeProtocolRuleCredential[] {
  return rules.flatMap((rule): OpenCodeProtocolRuleCredential[] => {
    const pattern = rule.pattern.trim().toLowerCase()
    if (!pattern || !isNativeProtocol(rule.protocol)) return []

    const extras = normalizeExtraProtocols(rule.protocol, rule.extraProtocols)
    const protocols = [rule.protocol, ...extras]
    return [{
      pattern,
      protocol: rule.protocol,
      ...(protocols.length > 1 ? { protocols } : {}),
    }]
  })
}

export function updateOpenCodeProtocolRuleDefaults(
  current: OpenCodeProtocolRule[],
  previousMode: OpenCodeAccountMode,
  nextMode: OpenCodeAccountMode,
): OpenCodeProtocolRule[] {
  return JSON.stringify(normalizeOpenCodeProtocolRules(current)) ===
    JSON.stringify(normalizeOpenCodeProtocolRules(defaultOpenCodeProtocolRules(previousMode)))
    ? defaultOpenCodeProtocolRules(nextMode)
    : cloneOpenCodeProtocolRules(current)
}
