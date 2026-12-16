export default {
  codexRequestCompression: 'Codex request compression (zstd)',
  codexRequestCompressionDesc: 'Compress outgoing OAuth Codex requests. Existing accounts keep compression enabled by default. Disable this for relays that reject zstd request bodies.',

        ignoreDefaultServiceTierDowngrade: 'Ignore upstream default service tier downgrade',
        ignoreDefaultServiceTierDowngradeDesc:
          'Off by default. Only applies to custom URLs. For Codex relays that always return service_tier=default, retain outbound Fast / Ultrafast billing. Explicit flex downgrades and no-promotion rules still apply. Direct OpenAI API requests always honor actual downgrades.',
        ignoreDefaultServiceTierDowngradeCustomBaseUrlHint:
          'Custom Base URL detected: if this upstream is backed by a self-hosted or third-party Codex pool, enable this option to prevent Fast / Ultrafast requests from being billed as Standard.',

  flattenNamespaces: 'Flatten Codex namespace tools',
  flattenNamespacesDesc:
    'OAuth compatibility switch for relays that reject namespace tools. Disabled by default so native Codex requests preserve namespace declarations; compact requests always use flattened tools.',
  codexFingerprintMode: 'Codex fingerprint convergence',
  codexFingerprintModeDesc:
    'Opt-in for OpenAI OAuth accounts. Existing and newly created accounts remain off unless an administrator selects a convergence mode.',
  codexFingerprintModeOff: 'Off (preserve client identifiers)',
  codexFingerprintModeDevice: 'Device only',
  codexFingerprintModeSession: 'Device and session',
  codexFingerprintModeFull: 'Device, session, and thread',
  codexPrewarmContinuation: 'Codex account prewarm',
  codexThinkingTagNormalization: 'Normalize Codex thinking tags',
  codexThinkingTagNormalizationDesc:
    'For OpenAI API-key Responses fallback, convert a leading <thinking>...</thinking> block into a Codex reasoning item. Disabled by default.',
}
