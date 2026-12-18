package service

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"
)

const OpenAIWorkspaceIPDeniedReason GatewayFailureReason = "ip_not_authorized"
const OpenAIWorkspaceIPDeniedMessage = "The upstream workspace does not authorize this network"
const openAIWorkspaceIPErrorJSON = `{"code":"ip_not_authorized","type":"permission_error","message":"` + OpenAIWorkspaceIPDeniedMessage + `"}`

// Keep the original status for diagnostics. The gateway client authenticated
// successfully and cannot resolve a workspace policy by replacing its API key.
func openAIWorkspaceIPFailure(account *Account, status int, headers http.Header, body []byte) *UpstreamFailoverError {
	if !IsOpenAIWorkspaceIPDenied(account, status, body) {
		return nil
	}
	return newOpenAIWorkspaceIPFailure(headers)
}

func newOpenAIWorkspaceIPFailure(headers http.Header) *UpstreamFailoverError {
	safe := make(http.Header)
	if seconds := OpenAIAuthRetryAfterSeconds(headers); seconds > 0 {
		safe.Set("Retry-After", strconv.Itoa(seconds))
	}
	return &UpstreamFailoverError{
		StatusCode: http.StatusUnauthorized, ResponseHeaders: safe,
		ResponseBody:       []byte(`{"error":` + openAIWorkspaceIPErrorJSON + `}`),
		UpstreamRetryAfter: openAIRequestScopedUpstreamRetryDelay(safe, nil),
		Scope:              GatewayFailureScopeRequest, Reason: OpenAIWorkspaceIPDeniedReason,
		NextAccountAction: NextAccountStop,
		ClientStatusCode:  http.StatusForbidden, ClientMessage: OpenAIWorkspaceIPDeniedMessage,
	}
}

func openAIWSDialWorkspaceIPFailure(account *Account, err error) *UpstreamFailoverError {
	var dial *openAIWSDialError
	if errors.As(err, &dial) && dial != nil {
		return openAIWorkspaceIPFailure(account, dial.StatusCode, dial.ResponseHeaders, dial.ResponseBody)
	}
	return nil
}

// WS events can omit the HTTP status. An explicit contradictory status
// always wins over a semantic error code, including during warmup.
func openAIWSEventStatus(raw []byte) int {
	status := openAIWSPayloadStatusCode(raw)
	if status == 0 {
		status = int(gjson.GetBytes(raw, "status").Int())
	}
	if status == 0 {
		status = int(gjson.GetBytes(raw, "status_code").Int())
	}
	return status
}

func openAIEventWorkspaceIPFailure(account *Account, raw []byte, headers http.Header) *UpstreamFailoverError {
	if !isOpenAIWorkspaceIPEvent(account, raw) {
		return nil
	}
	return newOpenAIWorkspaceIPFailure(headers)
}

func isOpenAIWorkspaceIPEvent(account *Account, raw []byte) bool {
	if !isOpenAIOAuthAccount(account) || !gjson.ValidBytes(raw) {
		return false
	}
	status := openAIWSEventStatus(raw)
	if status == 0 {
		status = http.StatusUnauthorized
	}
	if gjson.GetBytes(raw, "response.error").IsObject() {
		raw = []byte(gjson.GetBytes(raw, "response").Raw)
	}
	return IsOpenAIWorkspaceIPDenied(account, status, raw)
}

// After output has started we can only send a terminal event. Rebuild it
// from public fields so upstream network details never reach the client.
// Callers collect usage from the original event before replacing it.
func openAIWorkspaceIPClientEvent(raw []byte) []byte {
	if gjson.GetBytes(raw, "type").Str != "response.failed" {
		return []byte(`{"type":"error","error":` + openAIWorkspaceIPErrorJSON + `}`)
	}
	safe := []byte(`{"type":"response.failed","response":{"object":"response","status":"failed","error":` + openAIWorkspaceIPErrorJSON + `}}`)
	if id := gjson.GetBytes(raw, "response.id"); id.Type == gjson.String {
		if withID, err := sjson.SetBytes(safe, "response.id", id.Str); err == nil {
			return withID
		}
	}
	return safe
}

func OpenAIAuthRetryAfterSeconds(headers http.Header) int {
	values := headers.Values("Retry-After")
	if len(values) != 1 || len(values[0]) > 128 || strings.ContainsAny(values[0], "\r\n") {
		return 0
	}
	raw := strings.TrimSpace(values[0])
	const maxDelay = 7 * 24 * time.Hour
	if seconds, err := strconv.ParseUint(raw, 10, 32); err == nil && seconds <= uint64(maxDelay/time.Second) {
		return int(seconds)
	}
	if until, err := http.ParseTime(raw); err == nil {
		if delay := time.Until(until); delay > 0 && delay <= maxDelay {
			return int((delay + time.Second - 1) / time.Second)
		}
	}
	return 0
}
