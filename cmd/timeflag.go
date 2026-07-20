package cmd

import (
	"fmt"
	"strings"
	"time"

	"github.com/Mahrat22/logsift/internal/parser"
)

// formatAuto is the default --format value: auto-detect per line.
const formatAuto = "auto"

// timeInputLayouts lists the formats accepted by --since/--until, tried in
// order. Layouts without a date default to today (in Local) via the
// relevant time.Parse/time.ParseInLocation call below.
var timeInputLayouts = []string{
	time.RFC3339,
	"2006-01-02T15:04:05",
	"2006-01-02 15:04:05",
	"2006-01-02",
}

var timeOnlyLayouts = []string{
	"15:04:05",
	"15:04",
}

// parseTimeFlag parses a --since/--until style flag value into a time.Time,
// returning a descriptive error (naming the flag) on failure so the CLI can
// surface exactly what was wrong and what's expected.
func parseTimeFlag(flagName, value string) (time.Time, error) {
	value = strings.TrimSpace(value)
	for _, layout := range timeInputLayouts {
		if t, err := time.ParseInLocation(layout, value, time.Local); err == nil {
			return t, nil
		}
	}
	now := time.Now()
	for _, layout := range timeOnlyLayouts {
		if t, err := time.ParseInLocation(layout, value, time.Local); err == nil {
			return time.Date(now.Year(), now.Month(), now.Day(), t.Hour(), t.Minute(), t.Second(), 0, time.Local), nil
		}
	}
	return time.Time{}, fmt.Errorf(
		"invalid --%s value %q (expected e.g. \"2024-01-02T15:04:05Z\", \"2024-01-02 15:04:05\", \"2024-01-02\", or \"15:04:05\")",
		flagName, value,
	)
}

// parseFormatFlag validates and converts a --format flag value.
func parseFormatFlag(value string) (parser.Format, error) {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "", formatAuto:
		return "", nil
	case "json":
		return parser.FormatJSON, nil
	case "plain", "text":
		return parser.FormatPlain, nil
	default:
		return "", fmt.Errorf("invalid --format value %q (expected one of: auto, plain, json)", value)
	}
}
