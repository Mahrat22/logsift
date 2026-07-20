package stats

import (
	"regexp"
	"strings"
)

// These patterns are applied in order to fold high-cardinality, per-request
// detail out of a message so that structurally identical log lines group
// together into one "signature" even when the specific numbers/IDs differ.
// For example:
//
//	"request 4821 failed after 512ms" -> "request # failed after #ms"
//	"user f47ac10b-58cc-4372-a567 not found" -> "user # not found"
//
// This is what lets `logsift stats` report a meaningful "top error
// signatures" list instead of treating every line as unique just because it
// embeds a different ID or timing value.
var (
	uuidRE   = regexp.MustCompile(`[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}`)
	hexRE    = regexp.MustCompile(`\b0x[0-9a-fA-F]+\b`)
	numberRE = regexp.MustCompile(`\d+`)
	quotedRE = regexp.MustCompile(`"[^"]*"`)
	spacesRE = regexp.MustCompile(`\s+`)
)

// Signature normalizes a message into a grouping key by replacing volatile
// substrings (UUIDs, hex addresses, numbers, quoted strings) with a
// placeholder and collapsing whitespace. The original, unmodified message is
// preserved separately as MessageCount.Example.
func Signature(message string) string {
	s := uuidRE.ReplaceAllString(message, "#")
	s = hexRE.ReplaceAllString(s, "#")
	s = quotedRE.ReplaceAllString(s, `"#"`)
	s = numberRE.ReplaceAllString(s, "#")
	s = spacesRE.ReplaceAllString(s, " ")
	return strings.TrimSpace(s)
}
