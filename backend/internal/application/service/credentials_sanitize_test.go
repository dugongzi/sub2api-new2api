package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

type credentialSanitizeAccountRepo struct {
	AccountRepository
	account *Account
}

func (r *credentialSanitizeAccountRepo) Create(_ context.Context, account *Account) error {
	r.account = account
	return nil
}

func (r *credentialSanitizeAccountRepo) GetByID(context.Context, int64) (*Account, error) {
	return r.account, nil
}

func (r *credentialSanitizeAccountRepo) Update(_ context.Context, account *Account) error {
	r.account = account
	return nil
}

func TestAccountServiceCreateSanitizesStoredCredentials(t *testing.T) {
	repo := &credentialSanitizeAccountRepo{}
	svc := NewAccountService(repo, nil)
	input := map[string]any{
		"access_token": "issued-token",
		"sso_token":    "one-time-sso-token",
		"cookie":       "session-cookie",
	}

	created, err := svc.Create(context.Background(), CreateAccountRequest{
		Platform:    PlatformGrok,
		Type:        AccountTypeOAuth,
		Credentials: input,
	})
	require.NoError(t, err)
	require.Equal(t, "issued-token", created.Credentials["access_token"])
	require.NotContains(t, created.Credentials, "sso_token")
	require.NotContains(t, created.Credentials, "cookie")
	require.Same(t, created, repo.account)
}

func TestAccountServiceUpdateSanitizesStoredCredentials(t *testing.T) {
	existing := &Account{ID: 42, Platform: PlatformGrok, Type: AccountTypeOAuth}
	repo := &credentialSanitizeAccountRepo{account: existing}
	svc := NewAccountService(repo, nil)
	input := map[string]any{
		"access_token": "refreshed-token",
		"password":     "exchange-password",
		"cookie":       "session-cookie",
	}

	updated, err := svc.Update(context.Background(), existing.ID, UpdateAccountRequest{Credentials: &input})
	require.NoError(t, err)
	require.Equal(t, "refreshed-token", updated.Credentials["access_token"])
	require.NotContains(t, updated.Credentials, "password")
	require.NotContains(t, updated.Credentials, "cookie")
	require.Same(t, updated, repo.account)
}

func TestSanitizeStoredCredentials_StripsEphemeralSSOSecrets(t *testing.T) {
	creds := map[string]any{
		"access_token":      "at",
		"refresh_token":     "rt",
		"password":          "secret",
		"sso_token":         "sso",
		"sso":               "cookie-sso",
		"sso-rw":            "rw",
		"clearTextPassword": "plain",
		"cookie":            "jar",
		"base_url":          "https://api.x.ai",
	}
	out := SanitizeStoredCredentials(PlatformGrok, creds)
	require.Equal(t, "at", out["access_token"])
	require.Equal(t, "rt", out["refresh_token"])
	require.Equal(t, "https://api.x.ai", out["base_url"])
	require.NotContains(t, out, "password")
	require.NotContains(t, out, "sso_token")
	require.NotContains(t, out, "sso")
	require.NotContains(t, out, "sso-rw")
	require.NotContains(t, out, "clearTextPassword")
	require.NotContains(t, out, "cookie")
}

func TestSanitizeStoredCredentials_AlwaysStripsCookie(t *testing.T) {
	// Bulk paths may pass empty platform; cookie must never persist next to tokens.
	for _, platform := range []string{PlatformOpenAI, PlatformGrok, ""} {
		creds := map[string]any{
			"cookie":   "session",
			"password": "x",
			"api_key":  "k",
		}
		out := SanitizeStoredCredentials(platform, creds)
		require.Equal(t, "k", out["api_key"], platform)
		require.NotContains(t, out, "password", platform)
		require.NotContains(t, out, "cookie", platform)
	}
}

func TestSanitizeStoredCredentials_NilSafe(t *testing.T) {
	require.Nil(t, SanitizeStoredCredentials(PlatformGrok, nil))
}
