package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/openai"
)

// The 20261107 desktop report recovers workspace tags 6..18. Keep an exact
// list: an unfamiliar future plan must not acquire workspace compatibility.
// This class only guards credential continuity; it grants no entitlement.
func openAIOAuthPlanClass(plan string) string {
	switch strings.ToLower(strings.TrimSpace(plan)) {
	case "":
		return ""
	case "team", "self_serve_business_prolite", "self_serve_business_usage_based",
		"business", "ent26", "enterprise_cbp_automation", "enterprise_cbp_usage_based",
		"enterprise", "edu", "edu_plus", "edu_pro", "sci", "sci_plus":
		return "workspace"
	default:
		return "non_workspace"
	}
}

func openAIOAuthAccountPlanClass(account *Account) string {
	if account == nil {
		return ""
	}
	if plan := openAIOAuthPlanClass(account.GetCredential("plan_type")); plan != "" {
		return plan
	}
	if claims, err := openai.DecodeIDToken(strings.TrimSpace(account.GetOpenAIAccessToken())); err == nil && claims.OpenAIAuth != nil {
		return openAIOAuthPlanClass(claims.OpenAIAuth.ChatGPTPlanType)
	}
	return ""
}

func openAIOAuthPlanClassesChanged(expected, current string) bool {
	return expected != "" && current != "" && expected != current
}

// JWT decoding can shorten local token use, never extend the stored expiry or
// authenticate a token. Opaque tokens retain their existing expires_at policy.
func openAIOAuthAccessTokenExpiresAt(account *Account, accessToken string) *time.Time {
	expiresAt := account.GetCredentialAsTime("expires_at")
	// A newer cached token is not governed by the selected row's old expiry.
	if strings.TrimSpace(accessToken) != strings.TrimSpace(account.GetOpenAIAccessToken()) {
		expiresAt = nil
	}
	if account.IsOpenAIPersonalAccessToken() {
		return expiresAt
	}
	if claims, err := openai.DecodeIDToken(strings.TrimSpace(accessToken)); err == nil && claims.Exp > 0 {
		tokenExpiry := time.Unix(claims.Exp, 0)
		if expiresAt == nil || tokenExpiry.Before(*expiresAt) {
			return &tokenExpiry
		}
	}
	return expiresAt
}

func validateOpenAIOAuthAccessToken(account *Account, accessToken string) error {
	if err := validateOpenAIOAuthRequestPrincipal(account, accessToken); err != nil {
		return err
	}
	if expiresAt := openAIOAuthAccessTokenExpiresAt(account, accessToken); expiresAt != nil &&
		!time.Now().Before(*expiresAt) && !account.IsOpenAIPersonalAccessToken() {
		return errors.New("openai access_token is expired after refresh attempt")
	}
	return nil
}

// The token cache contains a bearer, not its owner's metadata. On a rotation
// with incomplete claims, bind that bearer to the current credential row
// before accepting it. Identical tokens and complete bindings need no I/O.
func (p *OpenAITokenProvider) cachedTokenOwner(ctx context.Context, account *Account, token string) (*Account, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if token == account.GetOpenAIAccessToken() || account.IsOpenAIPersonalAccessToken() || account.IsOpenAIAgentIdentity() {
		return account, validateOpenAIOAuthRequestPrincipal(account, token)
	}
	expected, actual := openAIExpectedPrincipal(account), openAITokenPrincipal(token)
	if expected.conflicts(actual) {
		return nil, newOpenAIOAuthPrincipalChangedError()
	}
	if p.accountRepo == nil || (expected.workspace != "" && expected.user != "" &&
		actual.workspace != "" && actual.user != "" && (expected.planClass == "" || actual.planClass != "")) {
		return account, nil
	}
	current, err := p.accountRepo.GetByID(ctx, account.ID)
	if ctxErr := ctx.Err(); ctxErr != nil {
		return nil, ctxErr
	}
	if err != nil {
		return nil, errOAuthRefreshAccountRereadFailed
	}
	if err := validateOpenAIOAuthRefreshPrincipal(account, current); err != nil {
		return nil, err
	}
	// Older quota/shadow projections can intentionally carry only a
	// workspace while the bearer lives in the cache. An explicitly removed
	// bearer or a different persisted bearer is not that legacy case.
	persisted := strings.TrimSpace(current.GetOpenAIAccessToken())
	cacheOnly := persisted == "" && strings.TrimSpace(account.GetOpenAIAccessToken()) == "" &&
		expected.workspace != "" && strings.EqualFold(expected.workspace, strings.TrimSpace(current.GetChatGPTAccountID()))
	if !cacheOnly && persisted != strings.TrimSpace(token) {
		return nil, newOpenAIOAuthPrincipalChangedError()
	}
	if err := validateOpenAIOAuthRequestPrincipal(current, token); err != nil {
		return nil, err
	}
	return current, nil
}

func (p *OpenAITokenProvider) validateWaitedToken(ctx context.Context, account *Account, token string) error {
	owner, err := p.cachedTokenOwner(ctx, account, token)
	if err != nil {
		return err
	}
	return validateOpenAIOAuthAccessToken(owner, token)
}

// RefreshIfNeeded rereads the account under the refresh lock. Check that
// snapshot before using its refresh token, even when a forced 401 refresh
// skips the regular expiry check. The coordinator still owns durable rotation.
type openAIRequestRefreshExecutor struct {
	OAuthRefreshExecutor
	expected *Account
}

func (e openAIRequestRefreshExecutor) Refresh(ctx context.Context, current *Account) (map[string]any, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if err := validateOpenAIOAuthRefreshPrincipal(e.expected, current); err != nil {
		return nil, err
	}
	return e.OAuthRefreshExecutor.Refresh(ctx, current)
}
