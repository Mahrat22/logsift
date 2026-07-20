package parser

import "strings"

// ParseLine parses a single log line, auto-detecting whether it is a
// JSON-lines entry or a plain-text entry. Empty/whitespace-only lines
// produce an Entry with an empty Message and LevelUnknown, but never an
// error: parsing a log file must never abort on a single bad line.
func ParseLine(line string) Entry {
	// bufio.Scanner's default split function already strips the trailing
	// \n, but on files with CRLF endings (common on Windows) a trailing \r
	// remains. Strip it so both line-ending styles parse identically.
	line = stripTrailingCR(line)

	if strings.TrimSpace(line) == "" {
		return Entry{Raw: line, Level: LevelUnknown, Format: FormatUnknown}
	}

	if e, ok := parseJSONLine(line); ok {
		return e
	}

	return parsePlain(line)
}

// ParseLineAs parses line using an explicitly requested format instead of
// auto-detection. format may be FormatJSON, FormatPlain, or "" (equivalent
// to ParseLine). Forcing FormatJSON on a line that isn't valid JSON still
// returns an Entry (never an error) with LevelUnknown and the raw line as
// the message, so a handful of malformed lines in an otherwise JSON-lines
// file don't abort processing.
func ParseLineAs(line string, format Format) Entry {
	line = stripTrailingCR(line)

	switch format {
	case FormatJSON:
		if strings.TrimSpace(line) == "" {
			return Entry{Raw: line, Level: LevelUnknown, Format: FormatUnknown}
		}
		if e, ok := parseJSONLine(line); ok {
			return e
		}
		return Entry{Raw: line, Level: LevelUnknown, Message: line, Format: FormatJSON}
	case FormatPlain:
		if strings.TrimSpace(line) == "" {
			return Entry{Raw: line, Level: LevelUnknown, Format: FormatUnknown}
		}
		return parsePlain(line)
	default:
		return ParseLine(line)
	}
}

func stripTrailingCR(s string) string {
	if len(s) > 0 && s[len(s)-1] == '\r' {
		return s[:len(s)-1]
	}
	return s
}
