-- Preserve historical string and numeric opt-ins for application-side parsing.
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_accounts_openai_auto_reset_scan
 ON accounts (id)
 WHERE deleted_at IS NULL AND platform = 'openai'
 AND type = 'oauth' AND status = 'active' AND schedulable = true
 AND parent_account_id IS NULL AND extra ? 'auto_reset_credit_enabled'
 AND extra->'auto_reset_credit_enabled' <> 'false'::jsonb;
