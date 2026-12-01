//go:build unit

package service

import (
	"context"
	"testing"

	infraerrors "github.com/DR-lin-eng/sub2api-no2api/internal/shared/errors"
	"github.com/stretchr/testify/require"
)

func TestAuthService_Register_BlacklistedEmailAliasRejected(t *testing.T) {
	repo := &userRepoStub{nextID: 9}
	svc := newAuthService(repo, map[string]string{
		SettingKeyRegistrationEnabled:        "true",
		SettingKeyRegistrationEmailBlacklist: `["spam.user@gmail.com"]`,
	}, nil, nil)

	_, _, err := svc.Register(context.Background(), "SpamUser+1@googlemail.com", "password")
	require.ErrorIs(t, err, ErrEmailBlocked)
	require.Equal(t, "EMAIL_BLOCKED", infraerrors.FromError(err).Reason)
	require.Empty(t, repo.created)
}

func TestAuthService_Register_BlacklistOverridesSuffixWhitelist(t *testing.T) {
	repo := &userRepoStub{nextID: 9}
	svc := newAuthService(repo, map[string]string{
		SettingKeyRegistrationEnabled:              "true",
		SettingKeyRegistrationEmailSuffixWhitelist: `["@gmail.com"]`,
		SettingKeyRegistrationEmailBlacklist:       `["blocked@gmail.com"]`,
	}, nil, nil)

	_, _, err := svc.Register(context.Background(), "blocked@gmail.com", "password")
	require.ErrorIs(t, err, ErrEmailBlocked)
	require.Empty(t, repo.created)

	_, user, err := svc.Register(context.Background(), "allowed@gmail.com", "password")
	require.NoError(t, err)
	require.Equal(t, "allowed@gmail.com", user.Email)
}

func TestAuthService_SendVerifyCode_BlacklistedEmailRejected(t *testing.T) {
	svc := newAuthService(&userRepoStub{}, map[string]string{
		SettingKeyRegistrationEnabled:        "true",
		SettingKeyEmailVerifyEnabled:         "true",
		SettingKeyRegistrationEmailBlacklist: `["blocked@example.com"]`,
	}, nil, nil)

	require.ErrorIs(t, svc.SendVerifyCode(context.Background(), "blocked@example.com"), ErrEmailBlocked)
	_, err := svc.SendVerifyCodeAsync(context.Background(), "blocked@example.com")
	require.ErrorIs(t, err, ErrEmailBlocked)
}

func TestAuthService_ValidateRegistrationEmailPolicy_BlacklistedEmailRejected(t *testing.T) {
	svc := newAuthService(&userRepoStub{}, map[string]string{
		SettingKeyRegistrationEmailBlacklist: `["bind.target@gmail.com"]`,
	}, nil, nil)

	require.ErrorIs(t, svc.validateRegistrationEmailPolicy(context.Background(), "bindtarget@gmail.com"), ErrEmailBlocked)
	require.NoError(t, svc.validateRegistrationEmailPolicy(context.Background(), "someone@gmail.com"))
}

type signupQuotaTestRepo struct {
	*userRepoStub
	usedDomain string
}

func (r *signupQuotaTestRepo) CountUsersByEmailDomain(_ context.Context, domain string) (int, error) {
	if r.usedDomain == domain {
		return 1, nil
	}
	return 0, nil
}
func (r *signupQuotaTestRepo) CreateWithEmailAliasGuardAndDomainLimit(ctx context.Context, user *User, domain string) error {
	if r.usedDomain == domain {
		return ErrEmailDomainRegistrationLimit
	}
	r.usedDomain = domain
	return r.CreateWithEmailAliasGuard(ctx, user)
}

func TestSettingsFlagsQuotaSignupAndBinding(t *testing.T) {
	ctx := context.Background()
	repo := &signupQuotaTestRepo{userRepoStub: &userRepoStub{nextID: 8}}
	svc := newAuthService(repo.userRepoStub, map[string]string{
		SettingKeyRegistrationEnabled:                 "true",
		SettingKeyRegistrationEmailSuffixWhitelist:    `["@listed.example"]`,
		SettingKeyRegistrationEmailDomainQuotaEnabled: "true",
		SettingKeyRegistrationEmailBlacklist:          `["blocked@third.example"]`,
	}, nil, nil)
	svc.userRepo = repo
	require.ErrorIs(t, svc.validateRegistrationEmailPolicy(ctx, "bind@new.example"), ErrEmailSuffixNotAllowed)
	_, _, err := svc.Register(ctx, "blocked@third.example", "password")
	require.ErrorIs(t, err, ErrEmailBlocked)
	_, _, err = svc.Register(ctx, "first@shop.example.co.uk", "password")
	require.NoError(t, err)
	require.Equal(t, "example.co.uk", repo.usedDomain)
	_, _, err = svc.Register(ctx, "next@another.example.co.uk", "password")
	require.ErrorIs(t, err, ErrEmailDomainRegistrationLimit)
	repo.usedDomain = "listed.example"
	require.NoError(t, svc.validateRegistrationEmailQuota(ctx, "listed@listed.example"))
	require.NoError(t, svc.validateRegistrationEmailQuota(ctx, "listed@listed.example."))
	require.ErrorIs(t, svc.validateRegistrationEmailQuota(ctx, "malformed"), ErrEmailSuffixNotAllowed)
}
