package apicompat

import (
	"bytes"
	"strings"
	"unsafe"

	"github.com/tidwall/gjson"
)

// JSONMayEscapePlainASCII is moved from W
// backend/internal/service/json_escape_probe.go:5-69. It lets byte-literal
// gates stay allocation-free for ordinary client JSON while conservatively
// falling back when a Unicode escape can hide an ASCII keyword.
func JSONMayEscapePlainASCII(body []byte) bool {
	for i := 0; ; {
		j := bytes.IndexByte(body[i:], '\\')
		if j < 0 {
			return false
		}
		next := i + j + 1
		if next >= len(body) {
			return true
		}
		if body[next] != 'u' {
			i = next + 1
			continue
		}
		if next+5 > len(body) {
			return true
		}
		r, ok := codexParseJSONHex4(body[next+1 : next+5])
		if !ok || codexJSONEscapeHidesPlainASCII(r) {
			return true
		}
		i = next + 5
	}
}

func codexParseJSONHex4(b []byte) (rune, bool) {
	var r rune
	for _, c := range b {
		switch {
		case c >= '0' && c <= '9':
			r = r<<4 | rune(c-'0')
		case c >= 'a' && c <= 'f':
			r = r<<4 | rune(c-'a'+10)
		case c >= 'A' && c <= 'F':
			r = r<<4 | rune(c-'A'+10)
		default:
			return 0, false
		}
	}
	return r, true
}

func codexJSONEscapeHidesPlainASCII(r rune) bool {
	if r < 0x20 || r >= 0x7f {
		return false
	}
	switch r {
	case '"', '\\', '<', '>', '&', '\'':
		return false
	}
	return true
}

// ResponsesInputHasFunctionCallOutputNamed is moved from W
// backend/internal/service/openai_call_output_probe.go:9-35. It scans only the
// top-level input array and compares decoded JSON keys and strings without
// copying the request body.
func ResponsesInputHasFunctionCallOutputNamed(body []byte, namePrefixes ...string) bool {
	if len(body) == 0 {
		return false
	}
	input := gjson.Get(unsafe.String(unsafe.SliceData(body), len(body)), "input")
	if !input.IsArray() {
		return false
	}
	found := false
	input.ForEach(func(_, item gjson.Result) bool {
		if !item.IsObject() || item.Get("type").String() != "function_call_output" {
			return true
		}
		name := item.Get("name").String()
		for _, prefix := range namePrefixes {
			if strings.HasPrefix(name, prefix) {
				found = true
				return false
			}
		}
		return true
	})
	return found
}

// mayContainCodexCallOutputCandidate follows W
// backend/internal/handler/openai_gateway_handler.go:1745-1762. The full JSON
// scan runs only when literal tokens may be hidden by an ASCII Unicode escape.
func mayContainCodexCallOutputCandidate(body []byte, namePrefixes ...string) bool {
	if !JSONMayEscapePlainASCII(body) && !containsCodexCallOutputLiterals(body, namePrefixes) {
		return false
	}
	return ResponsesInputHasFunctionCallOutputNamed(body, namePrefixes...)
}

func containsCodexCallOutputLiterals(body []byte, namePrefixes []string) bool {
	if !bytes.Contains(body, []byte("function_call_output")) {
		return false
	}
	for _, prefix := range namePrefixes {
		if bytes.Contains(body, []byte(prefix)) {
			return true
		}
	}
	return false
}

func ResponsesInputHasAgentFunctionCallOutput(body []byte) bool {
	input := gjson.Get(unsafe.String(unsafe.SliceData(body), len(body)), "input")
	if !input.IsArray() {
		return false
	}
	found := false
	input.ForEach(func(_, item gjson.Result) bool {
		if !item.IsObject() || item.Get("type").String() != "function_call_output" || item.Get("namespace").String() != "agent" {
			return true
		}
		if strings.TrimSpace(item.Get("call_id").String()) != "" {
			return true
		}
		found = true
		return false
	})
	return found
}
