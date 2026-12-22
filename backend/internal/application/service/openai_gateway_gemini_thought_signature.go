package service

import (
	"net/url"
	"strconv"
	"strings"

	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"
)

const geminiAIStudioHost = "generativelanguage.googleapis.com"

// targetsGeminiAIStudio reports whether the account's Chat Completions
// upstream is Google AI Studio's OpenAI-compatible endpoint.
func targetsGeminiAIStudio(account *Account) bool {
	if account == nil {
		return false
	}
	u, err := url.Parse(strings.TrimSpace(account.GetOpenAIBaseURL()))
	if err != nil {
		return false
	}
	return strings.EqualFold(u.Hostname(), geminiAIStudioHost)
}

// ensureGeminiChatThoughtSignatures fills only wholly unsigned assistant batches.
// Preserve provider-signed parallel calls as one batch, including unsigned siblings.
//
// Gemini returns the signature in tool_calls[].extra_content.google, but the
// Responses items Codex keeps have no place for it, so history comes back
// without one and AI Studio answers 400 "Function call is missing a
// thought_signature in functionCall parts". Missing signatures get the
// documented skip_thought_signature_validator value, the same one the native
// Gemini path uses. The "__thought__<signature>" suffix that Unity's LiteLLM
// puts in call ids is deliberately not reused: it comes from a different
// Google backend and AI Studio rejects it as "Corrupted thought signature".
// Existing signatures are kept, and other upstreams get the body unchanged.
func ensureGeminiChatThoughtSignatures(account *Account, body []byte) []byte {
	if !targetsGeminiAIStudio(account) {
		return body
	}
	messages := gjson.GetBytes(body, "messages")
	if !messages.IsArray() {
		return body
	}
	updated := body
	for i, msg := range messages.Array() {
		if msg.Get("role").String() != "assistant" {
			continue
		}
		calls := msg.Get("tool_calls")
		if !calls.IsArray() {
			continue
		}
		batch := calls.Array()
		signed := false
		for _, call := range batch {
			if strings.TrimSpace(call.Get("extra_content.google.thought_signature").Str) != "" {
				signed = true
				break
			}
		}
		if signed {
			continue
		}
		for j, call := range batch {
			if call.Get("type").Str != "function" || call.Get("function.name").Str == "" {
				continue
			}
			path := "messages." + strconv.Itoa(i) + ".tool_calls." + strconv.Itoa(j) + ".extra_content.google.thought_signature"
			next, err := sjson.SetBytes(updated, path, geminiDummyThoughtSignature)
			if err != nil {
				return body
			}
			updated = next
		}
	}
	return updated
}
