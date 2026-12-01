//go:build unit

package admin

import (
	"context"
	"errors"
	"testing"
	"time"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"github.com/DATA-DOG/go-sqlmock"
	dbent "github.com/DR-lin-eng/sub2api-no2api/ent"
	"github.com/DR-lin-eng/sub2api-no2api/internal/application/service"
	"github.com/stretchr/testify/require"
)

type codexCommitInvalidator struct {
	ids                 []int64
	transactionContexts int
}

func (s *codexCommitInvalidator) InvalidateToken(ctx context.Context, account *service.Account) error {
	s.ids = append(s.ids, account.ID)
	if dbent.TxFromContext(ctx) != nil {
		s.transactionContexts++
	}
	return nil
}

type codexCommitMemoryService struct {
	*codexImportMemoryAdminService
	fresh *service.Account
}

func (s *codexCommitMemoryService) ScopedAdminCodexCandidates(context.Context, service.ScopedCodexIdentity) ([]service.Account, error) {
	return s.accounts, nil
}
func (s *codexCommitMemoryService) ScopedAdminCreateCodex(ctx context.Context, input *service.CreateAccountInput) (*service.Account, error) {
	return s.CreateAccount(ctx, input)
}
func (s *codexCommitMemoryService) ScopedAdminUpdateCodex(ctx context.Context, id int64, input *service.UpdateAccountInput, prepare func(*service.Account, *service.UpdateAccountInput) error) (*service.Account, error) {
	current := s.fresh
	if current == nil {
		var err error
		current, err = s.GetAccount(ctx, id)
		if err != nil {
			return nil, err
		}
	}
	if err := prepare(current, input); err != nil {
		return nil, err
	}
	return s.UpdateAccount(ctx, id, input)
}

func TestScopedAdminCodexUpdatesInvalidateOnlyAfterCommit(t *testing.T) {
	for _, mode := range []string{"commit", "rollback", "commit_failure", "identity_changed"} {
		t.Run(mode, func(t *testing.T) {
			db, mock, err := sqlmock.New()
			require.NoError(t, err)
			defer db.Close()
			client := dbent.NewClient(dbent.Driver(entsql.OpenDB(dialect.Postgres, db)))
			mock.ExpectBegin()
			tx, err := client.Tx(context.Background())
			require.NoError(t, err)
			token := buildCodexAccessToken(t, "account", "user", time.Now().Add(time.Hour))
			existing := service.Account{ID: 7, Platform: service.PlatformOpenAI, Type: service.AccountTypeOAuth, Credentials: map[string]any{"access_token": token, "auth_mode": service.OpenAIAuthModePersonalAccessToken}}
			memory := &codexCommitMemoryService{codexImportMemoryAdminService: newCodexImportMemoryAdminService([]service.Account{existing})}
			if mode == "identity_changed" {
				memory.fresh = &service.Account{ID: 7, Credentials: map[string]any{"access_token": "changed-private"}}
			}
			cache := &codexCommitInvalidator{}
			h := &AccountHandler{adminService: memory, tokenCacheInvalidator: cache}
			req := scopedCodexSessionImportRequest{CodexSessionImportRequest: CodexSessionImportRequest{Content: token, GroupIDs: []int64{1}}}
			entries, err := parseCodexSessionImportEntries(req.CodexSessionImportRequest)
			require.NoError(t, err)
			result, err := h.importScopedCodexSessions(dbent.NewTxContext(context.Background(), tx), memory, req, entries)
			require.NoError(t, err)
			require.Empty(t, cache.ids)
			if mode == "rollback" || mode == "identity_changed" {
				mock.ExpectRollback()
				require.NoError(t, tx.Rollback())
			} else if mode == "commit_failure" {
				mock.ExpectCommit().WillReturnError(errors.New("提交失败"))
				require.Error(t, tx.Commit())
			} else {
				mock.ExpectCommit()
				require.NoError(t, tx.Commit())
			}
			if mode == "commit" {
				require.Equal(t, []int64{7}, cache.ids)
			} else {
				require.Empty(t, cache.ids)
			}
			if mode == "identity_changed" {
				require.Equal(t, 1, result.Failed)
			} else {
				require.Equal(t, 1, result.Updated)
				require.Equal(t, service.OpenAIAuthModePersonalAccessToken, memory.updatedAccounts[0].input.Credentials["auth_mode"])
			}
			require.Zero(t, cache.transactionContexts)
			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}
