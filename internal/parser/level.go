package parser

import "strings"

// levelTrace is a common alternate spelling for the most verbose level,
// which logsift folds into LevelDebug.
const levelTrace = "trace"

// levelAliases maps the many spellings log producers use onto the small set
// of normalized Level values.
var levelAliases = map[string]Level{
	levelTrace:    LevelDebug,
	"debug":       LevelDebug,
	"dbg":         LevelDebug,
	"info":        LevelInfo,
	"information": LevelInfo,
	"notice":      LevelInfo,
	"warn":        LevelWarn,
	"warning":     LevelWarn,
	"error":       LevelError,
	"err":         LevelError,
	"fatal":       LevelFatal,
	"panic":       LevelFatal,
	"crit":        LevelFatal,
	"critical":    LevelFatal,
}

// NormalizeLevel maps a free-form level token (any case) to a known Level.
// The second return value is false when the token isn't a recognized level
// word at all, letting callers decide whether to treat it as plain text.
func NormalizeLevel(s string) (Level, bool) {
	key := strings.ToLower(strings.TrimSpace(s))
	key = strings.Trim(key, "[]:")
	if lvl, ok := levelAliases[key]; ok {
		return lvl, true
	}
	return LevelUnknown, false
}

// ValidLevel reports whether s (case-insensitive) names one of the
// normalized levels accepted by --level flags, e.g. "info", "WARN".
func ValidLevel(s string) bool {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case string(LevelDebug), string(LevelInfo), string(LevelWarn), string(LevelError), string(LevelFatal):
		return true
	default:
		return false
	}
}
