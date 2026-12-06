-- Per-membership model narrowing: which models an account serves inside one group.
-- NULL or an empty array inherits the account's own model support.
ALTER TABLE account_groups ADD COLUMN IF NOT EXISTS models JSONB;
