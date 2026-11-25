package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCreateAccountValidatesUpstreamRequestIDHeader(t *testing.T) {
	repo := &upstreamBillingProbeAccountRepo{}
	svc := &adminServiceImpl{accountRepo: repo}

	_, err := svc.CreateAccount(context.Background(), &CreateAccountInput{
		Name:                 "invalid-header",
		Platform:             PlatformOpenAI,
		Type:                 AccountTypeAPIKey,
		Credentials:          map[string]any{"api_key": "sk-test"},
		Extra:                map[string]any{AccountExtraUpstreamRequestIDHeader: "X Request ID"},
		SkipDefaultGroupBind: true,
	})

	require.Error(t, err)
	require.Empty(t, repo.accounts)
}

func TestUpdateAccountValidatesUpstreamRequestIDHeader(t *testing.T) {
	const accountID = int64(501)
	repo := &upstreamBillingProbeAccountRepo{accounts: map[int64]*Account{
		accountID: {
			ID:          accountID,
			Platform:    PlatformOpenAI,
			Type:        AccountTypeAPIKey,
			Status:      StatusActive,
			Credentials: map[string]any{"api_key": "sk-test"},
			Extra:       map[string]any{"custom": "preserved"},
		},
	}}
	svc := &adminServiceImpl{accountRepo: repo}

	_, err := svc.UpdateAccount(context.Background(), accountID, &UpdateAccountInput{
		Extra: map[string]any{AccountExtraUpstreamRequestIDHeader: "X Request ID"},
	})

	require.Error(t, err)
	require.Equal(t, "preserved", repo.accounts[accountID].Extra["custom"])
	require.NotContains(t, repo.accounts[accountID].Extra, AccountExtraUpstreamRequestIDHeader)
}
