package service

import "github.com/DR-lin-eng/sub2api-no2api/internal/shared/apicompat"

// JSONMayEscapePlainASCII reports whether body contains a \u escape that spells a
// printable ASCII character no JSON encoder needs to escape (letters, digits,
// underscore, most punctuation). Only such an escape can hide a keyword made of
// those characters from a literal byte search, so when this returns false a
// bytes.Contains miss for such a keyword is a reliable negative. Keywords that
// contain an ignored character below need their own check.
//
// Escapes that encoders do emit on real traffic are ignored: control
// characters (the ANSI escape in shell output), quote, backslash, apostrophe,
// Go's HTML-safe escapes of <, > and &, and every non-ASCII rune. Large agent
// requests therefore keep their fast paths instead of being fully decoded. A
// malformed or truncated escape is reported as true to stay conservative.
//
// Escapes are consumed pairwise, so an escaped backslash followed by a literal
// u (Windows paths, regexes, code samples) is plain text, not an escape.
func JSONMayEscapePlainASCII(body []byte) bool {
	return apicompat.JSONMayEscapePlainASCII(body)
}
