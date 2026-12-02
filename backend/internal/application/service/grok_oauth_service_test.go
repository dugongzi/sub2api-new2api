//go:build unit

package service

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/DR-lin-eng/sub2api-no2api/internal/platform/config"
	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/xai"
	"github.com/stretchr/testify/require"
)

type grokOAuthClientStub struct {
	refreshResponse  *xai.TokenResponse
	ssoResponse      *xai.TokenResponse
	exchangeResponse *xai.TokenResponse
	exchangeCalls    int
	loginResult      *GrokPasswordLoginResult
	loginEmail       string
	loginPassword    string
	loginCalls       int
}

func (s *grokOAuthClientStub) ExchangeCode(context.Context, string, string, string, string, string) (*xai.TokenResponse, error) {
	s.exchangeCalls++
	return s.exchangeResponse, nil
}

func (s *grokOAuthClientStub) RefreshToken(context.Context, string, string, string) (*xai.TokenResponse, error) {
	return s.refreshResponse, nil
}

func (s *grokOAuthClientStub) ConvertSSOToBuild(context.Context, string, string) (*xai.TokenResponse, error) {
	return s.ssoResponse, nil
}

func (s *grokOAuthClientStub) LoginWithPassword(_ context.Context, email, password, _ string) (*GrokPasswordLoginResult, error) {
	s.loginCalls++
	s.loginEmail = email
	s.loginPassword = password
	return s.loginResult, nil
}

func TestGrokOAuthServiceRefreshTokenPreservesOriginalRefreshTokenWhenNotRotated(t *testing.T) {
	svc := NewGrokOAuthService(nil, &grokOAuthClientStub{
		refreshResponse: &xai.TokenResponse{
			AccessToken: "new-access-token",
			TokenType:   "Bearer",
			ExpiresIn:   3600,
		},
	})
	defer svc.Stop()

	info, err := svc.RefreshToken(context.Background(), "original-refresh-token", "", "client-id")
	require.NoError(t, err)
	require.Equal(t, "new-access-token", info.AccessToken)
	require.Equal(t, "original-refresh-token", info.RefreshToken)
	require.Equal(t, "client-id", info.ClientID)
}

func TestGrokOAuthServiceRefreshAccountTokenUsesFreshJWTSubscriptionTier(t *testing.T) {
	svc := NewGrokOAuthService(nil, &grokOAuthClientStub{
		refreshResponse: &xai.TokenResponse{
			AccessToken: makeGrokOAuthJWT(map[string]any{"tier": 0}),
			TokenType:   "Bearer",
			ExpiresIn:   3600,
		},
	})
	defer svc.Stop()

	info, err := svc.RefreshAccountToken(context.Background(), &Account{
		Platform: PlatformGrok,
		Type:     AccountTypeOAuth,
		Credentials: map[string]any{
			"refresh_token":     "refresh-token",
			"subscription_tier": "supergrok_heavy",
		},
	})
	require.NoError(t, err)
	require.Equal(t, "free", info.SubscriptionTier)
}

func TestGrokOAuthServiceExchangeCodeAllowsCorrectedCallbackAfterMissingState(t *testing.T) {
	client := &grokOAuthClientStub{exchangeResponse: &xai.TokenResponse{AccessToken: "synthetic"}}
	svc := NewGrokOAuthService(nil, client)
	defer svc.Stop()

	auth, err := svc.GenerateAuthURL(context.Background(), nil, "")
	require.NoError(t, err)

	_, err = svc.ExchangeCode(context.Background(), &GrokExchangeCodeInput{
		SessionID: auth.SessionID,
		Code:      "http://127.0.0.1:56121/callback?code=code-without-state",
	})
	require.Error(t, err)
	require.Contains(t, err.Error(), "GROK_OAUTH_STATE_REQUIRED")
	require.Zero(t, client.exchangeCalls)

	_, err = svc.ExchangeCode(context.Background(), &GrokExchangeCodeInput{
		SessionID: auth.SessionID,
		Code:      "code-with-state",
		State:     auth.State,
	})
	require.NoError(t, err)
	require.Equal(t, 1, client.exchangeCalls)
}

func TestGrokBrowserCallbackBinding(t *testing.T) {
	for _, tc := range []struct {
		name, query, supplied, redirect string
		valid                           bool
	}{
		{"complete", "code=example&state=STATE", "", "", true},
		{"missing original", "code=example", "STATE", "", false},
		{"different original", "code=example&state=other", "STATE", "", false},
		{"ambiguous", "code=example&state=STATE&state=other", "", "", false},
		{"missing code", "state=STATE", "STATE", "", false},
		{"redirect differs", "code=example&state=STATE", "", "https://different.example/callback", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client := &grokOAuthClientStub{exchangeResponse: &xai.TokenResponse{AccessToken: "synthetic"}}
			svc := NewGrokOAuthService(nil, client)
			t.Cleanup(svc.Stop)
			auth, err := svc.GenerateAuthURL(context.Background(), nil, "")
			require.NoError(t, err)
			input := &GrokExchangeCodeInput{SessionID: auth.SessionID, Code: "http://localhost/callback?" + strings.ReplaceAll(tc.query, "STATE", auth.State), State: strings.ReplaceAll(tc.supplied, "STATE", auth.State), RedirectURI: tc.redirect}
			result, err := svc.ExchangeCode(context.Background(), input)
			if !tc.valid {
				require.Error(t, err)
				require.Nil(t, result)
				require.Zero(t, client.exchangeCalls)
				return
			}
			require.NoError(t, err)
			require.Equal(t, "synthetic", result.AccessToken)
			_, err = svc.ExchangeCode(context.Background(), input)
			require.Error(t, err)
			require.Equal(t, 1, client.exchangeCalls)
		})
	}
}

func TestGrokOAuthRejectsInvalidTokenResults(t *testing.T) {
	for _, result := range []*xai.TokenResponse{nil, {}, {AccessToken: "   "}} {
		svc := NewGrokOAuthService(nil, &grokOAuthClientStub{refreshResponse: result, exchangeResponse: result})
		t.Cleanup(svc.Stop)
		ctx := context.Background()
		auth, err := svc.GenerateAuthURL(ctx, nil, "")
		require.NoError(t, err)
		info, err := svc.ExchangeCode(ctx, &GrokExchangeCodeInput{SessionID: auth.SessionID, Code: "example", State: auth.State})
		require.Error(t, err)
		require.Nil(t, info)
		info, err = svc.RefreshToken(ctx, "synthetic", "", "")
		require.Error(t, err)
		require.Nil(t, info)
	}
}

func TestGrokOAuthServiceBuildAccountCredentialsDefaultsToSubscriptionProxy(t *testing.T) {
	svc := NewGrokOAuthService(nil, &grokOAuthClientStub{})
	defer svc.Stop()

	credentials := svc.BuildAccountCredentials(&GrokTokenInfo{
		AccessToken: "access-token",
		ExpiresAt:   time.Now().Add(time.Hour).Unix(),
	})

	require.Equal(t, xai.DefaultCLIBaseURL, credentials["base_url"])
}

func TestGrokOAuthServiceConvertFromSSOExtractsBuildClaims(t *testing.T) {
	svc := NewGrokOAuthService(nil, &grokOAuthClientStub{
		ssoResponse: &xai.TokenResponse{
			AccessToken:  makeGrokOAuthJWT(map[string]any{"sub": "user-sub", "team_id": "team-1"}),
			RefreshToken: "refresh-token",
			IDToken:      makeGrokOAuthJWT(map[string]any{"email": "user@example.com"}),
			ExpiresIn:    3600,
		},
	})
	defer svc.Stop()

	info, err := svc.ConvertFromSSO(context.Background(), "sso-token", nil)
	require.NoError(t, err)
	require.Equal(t, "user@example.com", info.Email)
	require.Equal(t, "user-sub", info.Subject)
	require.Equal(t, "team-1", info.TeamID)

	credentials := svc.BuildAccountCredentials(info)
	require.Equal(t, "user@example.com", credentials["email"])
	require.Equal(t, "user-sub", credentials["sub"])
	require.Equal(t, "team-1", credentials["team_id"])
}

func TestGrokOAuthServiceValidateSSOTokenReturnsOAuthTokensWithoutPersistingSSO(t *testing.T) {
	svc := NewGrokOAuthService(nil, &grokOAuthClientStub{
		ssoResponse: &xai.TokenResponse{
			AccessToken:  "access-token",
			RefreshToken: "refresh-token",
			ExpiresIn:    3600,
		},
	})
	defer svc.Stop()

	info, err := svc.ValidateSSOToken(context.Background(), "  sso-cookie  ", nil)
	require.NoError(t, err)
	require.Equal(t, "access-token", info.AccessToken)
	require.Equal(t, "refresh-token", info.RefreshToken)

	credentials := svc.BuildAccountCredentials(info)
	require.NotContains(t, credentials, "sso_token")
}

func TestGrokOAuthServiceAuthorizePasswordUsesLoginThenSSOAuthorize(t *testing.T) {
	client := &grokOAuthClientStub{
		loginResult: &GrokPasswordLoginResult{Email: "user@example.com", SSOToken: "sso-cookie"},
		ssoResponse: &xai.TokenResponse{
			AccessToken:  "access-token",
			RefreshToken: "refresh-token",
			ExpiresIn:    3600,
		},
	}
	svc := NewGrokOAuthService(nil, client, &config.Config{
		Gateway: config.GatewayConfig{Grok: config.GatewayGrokConfig{PasswordAuthEnabled: true}},
	})
	defer svc.Stop()

	info, err := svc.AuthorizePassword(context.Background(), "  user@example.com  ", "  super-secret  ", nil)
	require.NoError(t, err)
	require.Equal(t, "access-token", info.AccessToken)
	require.Equal(t, "user@example.com", info.Email)
	require.Equal(t, 1, client.loginCalls)
	require.Equal(t, "user@example.com", client.loginEmail)
	require.Equal(t, "  super-secret  ", client.loginPassword)
}

func TestGrokOAuthServiceAuthorizePasswordDisabledByDefault(t *testing.T) {
	client := &grokOAuthClientStub{loginResult: &GrokPasswordLoginResult{SSOToken: "sso-cookie"}}
	svc := NewGrokOAuthService(nil, client)
	defer svc.Stop()

	info, err := svc.AuthorizePassword(context.Background(), "user@example.com", "secret", nil)
	require.Error(t, err)
	require.Nil(t, info)
	require.Zero(t, client.loginCalls)

	require.False(t, svc.GetCapabilities().PasswordAuthEnabled)
}

func makeGrokOAuthJWT(claims map[string]any) string {
	payload, _ := json.Marshal(claims)
	return "header." + base64.RawURLEncoding.EncodeToString(payload) + ".signature"
}
