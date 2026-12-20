package service

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

func isOpenAIWorkspaceDeactivatedError(statusCode int, responseBody []byte) bool {
	return statusCode == http.StatusPaymentRequired &&
		extractUpstreamErrorCode(responseBody) == "deactivated_workspace"
}

// An empty token leaves an unsuccessful refresh to the original upstream-error
// policy. A changed principal is different: stop the current attempt before it
// can replay a turn prepared for the previous account/user.
func (s *OpenAIGatewayService) tryRefreshOpenAIRequestToken(ctx context.Context, c *gin.Context, account *Account, stage string) (string, error) {
	if refreshed, err := s.refreshOpenAIAfter401(ctx, c, account, stage); !refreshed {
		return "", err
	}
	token, _, err := s.GetAccessToken(ctx, account)
	return token, err
}

// HTTP fallbacks and shadow accounts share one refresh per credential owner.
func claimOpenAI401Refresh(c *gin.Context, account *Account, stage string) bool {
	if c == nil {
		return true
	}
	key := "openai_oauth_401_attempt:" + strconv.FormatInt(openAIOAuthGatewayRateLimitAccountID(account), 10)
	if c.GetBool(key) {
		return false
	}
	c.Set(key, true)
	appendOpsUpstreamError(c, OpsUpstreamErrorEvent{
		Platform: account.Platform, AccountID: account.ID, UpstreamStatusCode: http.StatusUnauthorized,
		Kind: "auth_retry", Stage: stage, Passthrough: stage == "http_passthrough",
		Message: "Attempting OpenAI OAuth refresh after unauthorized response",
	})
	return true
}

func (s *OpenAIGatewayService) refreshOpenAIAfter401(ctx context.Context, c *gin.Context, account *Account, stage string) (bool, error) {
	if err := checkOpenAIDispatch(ctx); err != nil {
		return false, err
	}
	if !claimOpenAI401Refresh(c, account, stage) {
		return false, nil
	}
	err := s.openAITokenProvider.RefreshAfterUnauthorized(ctx, account)
	if stopped := checkOpenAIDispatch(ctx); stopped != nil {
		return false, stopped
	}
	if isOpenAIOAuthPrincipalChangedError(err) || errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return false, err
	}
	if failure := openAIRefreshFailure(err); failure != nil {
		return false, failure
	}
	return err == nil, nil
}

// shouldRefreshOpenAIOAuth401 identifies an authentication response that may
// be caused by an early access-token expiry. A generic 401/Unauthorized body
// does not prove permanent revocation; give the refresh token one bounded
// attempt before applying the existing account failure policy.
//
// Explicit revocation, disabled-account and API-key-style codes remain
// terminal. A missing refresh token also remains terminal because the account
// cannot recover without user interaction.
func shouldRefreshOpenAIOAuth401(account *Account, statusCode int, responseBody []byte) bool {
	if IsOpenAIWorkspaceIPDenied(account, statusCode, responseBody) {
		return false
	}
	if statusCode != http.StatusUnauthorized || account == nil ||
		!account.IsOpenAIOAuth() || account.IsOpenAIPersonalAccessToken() ||
		strings.TrimSpace(account.GetOpenAIRefreshToken()) == "" {
		return false
	}

	switch strings.ToLower(strings.TrimSpace(extractUpstreamErrorCode(responseBody))) {
	case "token_revoked", "token_invalidated", "invalid_api_key", "account_deactivated", "account_disabled", "organization_deactivated", "invalid_grant", "invalid_refresh_token", "refresh_token_reused", "refresh_token_invalidated":
		return false
	default:
		return true
	}
}

func isOpenAIWSDialAuthRecoveryCandidate(err error, account *Account) bool {
	var dialErr *openAIWSDialError
	if !errors.As(err, &dialErr) || dialErr == nil {
		return false
	}
	return shouldRefreshOpenAIOAuth401(account, dialErr.StatusCode, dialErr.ResponseBody)
}

func isOpenAIWSTokenAuthRecoveryCandidate(payload []byte, account *Account) bool {
	codeRaw, typeRaw, messageRaw := parseOpenAIWSErrorEventFields(payload)
	code := strings.ToLower(strings.TrimSpace(codeRaw))
	typeName := strings.ToLower(strings.TrimSpace(typeRaw))
	message := strings.ToLower(strings.TrimSpace(messageRaw))
	statusCode := openAIWSErrorHTTPStatusFromRaw(codeRaw, typeRaw)
	if code == "token_expired" {
		statusCode = http.StatusUnauthorized
	} else if statusCode != http.StatusUnauthorized &&
		!strings.Contains(typeName, "authentication") &&
		!strings.Contains(code, "unauthorized") &&
		!strings.Contains(message, "unauthorized") &&
		!strings.Contains(message, "authentication") {
		return false
	} else if statusCode != http.StatusUnauthorized {
		statusCode = http.StatusUnauthorized
	}
	return shouldRefreshOpenAIOAuth401(account, statusCode, payload)
}
