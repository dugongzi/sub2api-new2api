package service

import (
	"net/http"

	"github.com/tidwall/gjson"
)

// A workspace network policy can reject a valid bearer with HTTP 401.
// Match only the structured fields used by the desktop client. In particular,
// an error message mentioning an IP must not change the credential policy.
func IsOpenAIWorkspaceIPDenied(account *Account, status int, body []byte) bool {
	return status == http.StatusUnauthorized && isOpenAIOAuthAccount(account) &&
		!account.IsOpenAIAgentIdentity() && IsOpenAIWorkspaceIPResponse(status, body)
}

// IsOpenAIWorkspaceIPResponse is also used during authorization, before an
// account has been created.
func IsOpenAIWorkspaceIPResponse(status int, body []byte) bool {
	if status != http.StatusUnauthorized || !gjson.ValidBytes(body) {
		return false
	}
	detail := gjson.GetBytes(body, "error")
	if detail.Get("type").String() == "ip_not_authorized" {
		return true
	}
	switch detail.Get("code").String() {
	case "ip_not_authorized", "validate_whitelist_failed", "workspace_ip_not_authorized":
		return true
	}
	return false
}
