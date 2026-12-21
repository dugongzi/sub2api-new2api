package service

import (
	"cmp"
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/openai"
)

func setOpenAIChatGPTAccountHeaders(headers http.Header, account *Account) {
	if headers == nil || account == nil || !account.IsOpenAIOAuth() {
		return
	}
	deleteOpenAIHeaderEqualFold(headers, "chatgpt-account-id")
	deleteOpenAIHeaderEqualFold(headers, "x-openai-fedramp")
	if chatgptAccountID := strings.TrimSpace(account.GetChatGPTAccountID()); chatgptAccountID != "" {
		headers.Set("chatgpt-account-id", chatgptAccountID)
	}
	if account.IsChatGPTAccountFedRAMP() {
		headers.Set("x-openai-fedramp", "true")
	} else {
		headers.Del("x-openai-fedramp")
	}
}

// resolveAndSetOpenAIChatGPTAccountHeaders 解析 spark 影子账号至其母账号（凭据透传），
// 再调用 setOpenAIChatGPTAccountHeaders 写入 chatgpt-account-id / x-openai-fedramp 头。
// 普通账号（非影子）为直通，行为与直接调用 setOpenAIChatGPTAccountHeaders 一致。
func resolveAndSetOpenAIChatGPTAccountHeaders(ctx context.Context, repo AccountRepository, headers http.Header, account *Account) error {
	credAccount, err := resolveCredentialAccount(ctx, repo, account)
	if err != nil {
		return err
	}
	// Validate against the credential owner, including Spark shadow accounts.
	// This boundary also applies when workspace discovery is off or a trusted
	// relay supplies the endpoint. Never include either principal in the error.
	if headers != nil {
		if scheme, token, ok := strings.Cut(headers.Get("Authorization"), " "); ok && strings.EqualFold(scheme, "Bearer") {
			if err := validateOpenAIOAuthRequestPrincipal(credAccount, token); err != nil {
				return err
			}
		}
	}
	setOpenAIChatGPTAccountHeaders(headers, credAccount)
	return nil
}

type openAIOAuthPrincipal struct {
	workspace, user, planClass string
}

func openAITokenPrincipal(token string) openAIOAuthPrincipal {
	claims, err := openai.DecodeIDToken(strings.TrimSpace(token))
	if err != nil || claims.OpenAIAuth == nil {
		return openAIOAuthPrincipal{}
	}
	auth := claims.OpenAIAuth
	return openAIOAuthPrincipal{
		workspace: strings.TrimSpace(auth.ChatGPTAccountID),
		// Use the same claim precedence as fillMissingOpenAITokenInfoFromAccessToken.
		user:      cmp.Or(strings.TrimSpace(auth.ChatGPTUserID), strings.TrimSpace(auth.UserID)),
		planClass: openAIOAuthPlanClass(auth.ChatGPTPlanType),
	}
}

func openAIStoredPrincipal(account *Account) openAIOAuthPrincipal {
	return openAIOAuthPrincipal{
		workspace: strings.TrimSpace(account.GetChatGPTAccountID()),
		user:      strings.TrimSpace(account.GetChatGPTUserID()),
		planClass: openAIOAuthPlanClass(account.GetCredential("plan_type")),
	}
}

// Legacy imports can lack explicit account/user fields. The original token
// can still identify a contradiction when a replacement bearer arrives.
func openAIExpectedPrincipal(account *Account) openAIOAuthPrincipal {
	p := openAIStoredPrincipal(account)
	if p.workspace == "" || p.user == "" || p.planClass == "" {
		token := openAITokenPrincipal(account.GetOpenAIAccessToken())
		p.workspace = cmp.Or(p.workspace, token.workspace)
		p.user = cmp.Or(p.user, token.user)
		p.planClass = cmp.Or(p.planClass, token.planClass)
	}
	return p
}

func (p openAIOAuthPrincipal) conflicts(other openAIOAuthPrincipal) bool {
	return (p.workspace != "" && other.workspace != "" && !strings.EqualFold(p.workspace, other.workspace)) ||
		(p.user != "" && other.user != "" && p.user != other.user) ||
		openAIOAuthPlanClassesChanged(p.planClass, other.planClass)
}

// JWT claims are used only to reject a known contradictory account binding,
// never to authenticate or grant access. Opaque tokens and tokens without an
// account claim retain the existing upstream validation path.
func validateOpenAIOAuthRequestPrincipal(account *Account, accessToken string) error {
	if account == nil || !account.IsOpenAIOAuth() || account.IsOpenAIPersonalAccessToken() || account.IsOpenAIAgentIdentity() {
		return nil
	}
	expected := openAIStoredPrincipal(account)
	if accessToken != account.GetOpenAIAccessToken() {
		expected = openAIExpectedPrincipal(account)
	}
	if expected.conflicts(openAITokenPrincipal(accessToken)) {
		return newOpenAIOAuthPrincipalChangedError()
	}
	return nil
}

// A refresh may persist a newly selected workspace for subsequent requests,
// but it must not replay an existing turn under a different known principal.
func validateOpenAIOAuthRefreshPrincipal(expected, refreshed *Account) error {
	if expected == nil || refreshed == nil || expected.ID != refreshed.ID ||
		!refreshed.IsOpenAIOAuth() || refreshed.IsShadow() ||
		expected.IsOpenAIAgentIdentity() != refreshed.IsOpenAIAgentIdentity() ||
		expected.IsOpenAIPersonalAccessToken() != refreshed.IsOpenAIPersonalAccessToken() ||
		expected.IsOpenAISIWC() != refreshed.IsOpenAISIWC() {
		return newOpenAIOAuthPrincipalChangedError()
	}
	if openAIExpectedPrincipal(expected).conflicts(openAIExpectedPrincipal(refreshed)) {
		return newOpenAIOAuthPrincipalChangedError()
	}
	return validateOpenAIOAuthRequestPrincipal(refreshed, refreshed.GetOpenAIAccessToken())
}

func isOpenAIOAuthPrincipalChangedError(err error) bool {
	var failover *UpstreamFailoverError
	return errors.As(err, &failover) && failover != nil && failover.Reason == "openai_oauth_account_changed"
}

func newOpenAIOAuthPrincipalChangedError() *UpstreamFailoverError {
	return &UpstreamFailoverError{
		StatusCode:        http.StatusConflict,
		Scope:             GatewayFailureScopeAccount,
		Reason:            GatewayFailureReason("openai_oauth_account_changed"),
		NextAccountAction: NextAccountRetry,
		ClientStatusCode:  http.StatusConflict,
		ClientMessage:     "The selected OpenAI OAuth account no longer matches its access token",
		ResponseBody:      []byte(`{"error":{"code":"account_changed","type":"authentication_error","message":"The selected OpenAI OAuth account no longer matches its access token"}}`),
	}
}
