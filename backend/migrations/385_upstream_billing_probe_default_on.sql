-- Upstream billing probing is on by default for probe-eligible API key accounts so the
-- upstream-declared rate is available as the cost reference. Accounts whose probe was
-- explicitly turned off are left alone. This does not enable rate sync and never
-- touches accounts.rate_multiplier.
UPDATE accounts
SET extra = COALESCE(extra, '{}'::jsonb) || '{"upstream_billing_probe_enabled": true}'::jsonb,
    updated_at = NOW()
WHERE deleted_at IS NULL
  AND type = 'apikey'
  AND platform IN ('openai', 'anthropic', 'gemini', 'antigravity', 'grok', 'typesafe')
  AND COALESCE(extra -> 'upstream_billing_probe_enabled', 'null'::jsonb) <> 'false'::jsonb
  AND NOT COALESCE(extra, '{}'::jsonb) @> '{"upstream_billing_probe_enabled": true}'::jsonb;
