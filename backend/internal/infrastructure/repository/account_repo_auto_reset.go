package repository

import (
	"context"
	"encoding/json"

	"github.com/DR-lin-eng/sub2api-no2api/internal/application/service"
)

// ListOpenAIAutoResetCandidates reads only the cursor and raw flag. The worker
// parses legacy values and reloads the account before consuming any credit.
func (r *accountRepository) ListOpenAIAutoResetCandidates(ctx context.Context, after int64, limit int) ([]service.Account, error) {
	if limit <= 0 || limit > 100 {
		limit = 100
	}
	rows, err := clientFromContext(ctx, r.client).QueryContext(ctx, `
 SELECT id, extra->'auto_reset_credit_enabled' FROM accounts
 WHERE id > $1 AND deleted_at IS NULL AND platform = 'openai'
 AND type = 'oauth' AND status = 'active' AND schedulable = true
 AND parent_account_id IS NULL AND extra ? 'auto_reset_credit_enabled'
 AND extra->'auto_reset_credit_enabled' <> 'false'::jsonb
 ORDER BY id LIMIT $2`, after, limit)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	page := make([]service.Account, 0, limit)
	for rows.Next() {
		var id int64
		var raw []byte
		if err := rows.Scan(&id, &raw); err != nil {
			return nil, err
		}
		var flag any
		if err := json.Unmarshal(raw, &flag); err != nil {
			return nil, err
		}
		page = append(page, service.Account{
			ID: id, Platform: service.PlatformOpenAI, Type: service.AccountTypeOAuth,
			Extra: map[string]any{service.OpenAIAutoResetCreditEnabledExtraKey: flag},
		})
	}
	return page, rows.Err()
}
