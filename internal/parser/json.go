package parser

import (
	"encoding/json"
	"strconv"
	"strings"
	"time"
)

// timestampFields lists the JSON object keys checked (in order) for an
// entry's timestamp.
var timestampFields = []string{"timestamp", "time", "ts", "@timestamp", "datetime"}

// levelFields lists the JSON object keys checked (in order) for an entry's
// severity.
var levelFields = []string{"level", "lvl", "severity", "loglevel", "log_level"}

// messageFields lists the JSON object keys checked (in order) for an entry's
// human-readable message.
var messageFields = []string{"message", "msg", "text", "event"}

// looksLikeJSON is a cheap pre-check so plain-text lines don't pay the cost
// of a failed json.Unmarshal attempt.
func looksLikeJSON(trimmed string) bool {
	return strings.HasPrefix(trimmed, "{") && strings.HasSuffix(trimmed, "}")
}

// parseJSONLine attempts to decode line as a JSON object and map well-known
// fields onto an Entry. ok is false when the line is not valid JSON, in
// which case the caller should fall back to plain-text parsing.
func parseJSONLine(line string) (Entry, bool) {
	trimmed := strings.TrimSpace(line)
	if !looksLikeJSON(trimmed) {
		return Entry{}, false
	}

	var fields map[string]interface{}
	if err := json.Unmarshal([]byte(trimmed), &fields); err != nil {
		return Entry{}, false
	}

	e := Entry{
		Raw:    line,
		Level:  LevelUnknown,
		Fields: fields,
		Format: FormatJSON,
	}

	for _, key := range timestampFields {
		if v, ok := fields[key]; ok {
			if t, ok := parseAnyTimestamp(v); ok {
				e.Timestamp = t
				e.HasTimestamp = true
				break
			}
		}
	}

	for _, key := range levelFields {
		if v, ok := fields[key]; ok {
			if s, ok := v.(string); ok {
				if lvl, ok := NormalizeLevel(s); ok {
					e.Level = lvl
					break
				}
			}
		}
	}

	for _, key := range messageFields {
		if v, ok := fields[key]; ok {
			if s, ok := v.(string); ok {
				e.Message = s
				break
			}
		}
	}
	if e.Message == "" {
		// No recognized message field; fall back to the raw JSON so the
		// entry still participates in text search.
		e.Message = trimmed
	}

	return e, true
}

// parseAnyTimestamp accepts either a JSON string (tried against a list of
// common layouts) or a JSON number (interpreted as a Unix timestamp, in
// seconds, milliseconds, or nanoseconds depending on magnitude).
func parseAnyTimestamp(v interface{}) (time.Time, bool) {
	switch val := v.(type) {
	case string:
		return parseTimeString(val)
	case float64:
		return unixFromFloat(val), true
	case json.Number:
		f, err := val.Float64()
		if err != nil {
			return time.Time{}, false
		}
		return unixFromFloat(f), true
	default:
		return time.Time{}, false
	}
}

func unixFromFloat(f float64) time.Time {
	switch {
	case f > 1e17: // nanoseconds
		return time.Unix(0, int64(f)).UTC()
	case f > 1e14: // microseconds
		return time.Unix(0, int64(f)*int64(time.Microsecond)).UTC()
	case f > 1e11: // milliseconds
		return time.Unix(0, int64(f)*int64(time.Millisecond)).UTC()
	default: // seconds
		sec := int64(f)
		nsec := int64((f - float64(sec)) * 1e9)
		return time.Unix(sec, nsec).UTC()
	}
}

// timeLayouts is tried in order when parsing a string timestamp, covering
// the formats most log producers emit.
var timeLayouts = []string{
	time.RFC3339Nano,
	time.RFC3339,
	"2006-01-02T15:04:05.999999999",
	"2006-01-02T15:04:05",
	"2006-01-02 15:04:05.999999999",
	"2006-01-02 15:04:05.999",
	"2006-01-02 15:04:05",
	"2006/01/02 15:04:05",
	"01/02/2006 15:04:05",
	"Jan 02 15:04:05",
	"Jan _2 15:04:05",
	time.RFC1123Z,
	time.RFC1123,
}

func parseTimeString(s string) (time.Time, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return time.Time{}, false
	}
	// A bare Unix epoch encoded as a string, e.g. "1700000000".
	if n, err := strconv.ParseFloat(s, 64); err == nil && !strings.ContainsAny(s, "-:/T") {
		return unixFromFloat(n), true
	}
	for _, layout := range timeLayouts {
		if t, err := time.Parse(layout, s); err == nil {
			return t, true
		}
	}
	return time.Time{}, false
}
