// Package parser turns raw log lines into structured Entry values.
//
// It supports two input shapes without requiring the caller to say which one
// they have:
//
//   - JSON-lines logs, where every line is a self-contained JSON object with
//     fields such as "timestamp"/"time"/"ts", "level"/"severity" and
//     "message"/"msg".
//   - Plain-text logs with a leading timestamp and an optional level marker,
//     e.g. "2024-01-02T15:04:05Z [INFO] server started" or
//     "2024-01-02 15:04:05 ERROR: connection refused".
//
// Detection happens per line, so a file that mixes both styles (or contains
// the occasional corrupted line) is handled gracefully instead of aborting.
package parser

import "time"

// Level is a normalized, lower-case log severity.
type Level string

// Recognized severities, ordered from least to most severe.
const (
	LevelDebug   Level = "debug"
	LevelInfo    Level = "info"
	LevelWarn    Level = "warn"
	LevelError   Level = "error"
	LevelFatal   Level = "fatal"
	LevelUnknown Level = "unknown"
)

// Format identifies which shape a line was parsed as.
type Format string

const (
	FormatJSON    Format = "json"
	FormatPlain   Format = "plain"
	FormatUnknown Format = "unknown"
)

// Entry is a single parsed log line.
type Entry struct {
	// Raw is the original line, unmodified (no trailing newline).
	Raw string

	// LineNumber is the 1-based position of this line within its source.
	LineNumber int

	// Timestamp is the parsed time of the entry. Only meaningful when
	// HasTimestamp is true.
	Timestamp time.Time

	// HasTimestamp reports whether a timestamp could be extracted.
	HasTimestamp bool

	// Level is the normalized severity, or LevelUnknown if none was found.
	Level Level

	// Message is the human-readable text of the entry: the JSON "message"
	// field for JSON lines, or everything after the timestamp/level prefix
	// for plain-text lines.
	Message string

	// Fields holds the decoded JSON object for FormatJSON entries. It is nil
	// for plain-text entries.
	Fields map[string]interface{}

	// Format records how the line was interpreted.
	Format Format
}

// MatchText returns the text that regex/substring filters should be applied
// against: the message when one was extracted, otherwise the raw line.
func (e Entry) MatchText() string {
	if e.Message != "" {
		return e.Message
	}
	return e.Raw
}
