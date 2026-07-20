package parser

import (
	"regexp"
	"strings"
)

// plainLineRE decomposes a plain-text log line into an optional leading
// timestamp, an optional level marker (bracketed, colon-terminated, or a
// bare leading word), and the remaining message text.
//
// The level alternatives are tried in this order at each position:
//
//	[LEVEL]      e.g. "[INFO] message"
//	LEVEL:       e.g. "ERROR: message"
//	LEVEL        e.g. "WARN message" (bare word, validated afterwards)
//
// A bare leading word that isn't a recognized level (e.g. "Server started")
// is deliberately still captured here; parsePlain rejects it after the fact
// and folds it back into the message so ordinary sentences aren't mangled.
var plainLineRE = regexp.MustCompile(
	`^(?P<ts>\d{4}-\d{2}-\d{2}[T ]\d{2}:\d{2}:\d{2}(?:\.\d{1,9})?(?:Z|[+-]\d{2}:?\d{2})?)?` +
		`[ \t]*` +
		`(?:\[(?P<lvl1>[A-Za-z]+)\]|(?P<lvl2>[A-Za-z]+):|(?P<lvl3>[A-Za-z]+))?` +
		`[ \t]*(?P<msg>.*)$`,
)

var (
	idxTS   = plainLineRE.SubexpIndex("ts")
	idxLvl1 = plainLineRE.SubexpIndex("lvl1")
	idxLvl2 = plainLineRE.SubexpIndex("lvl2")
	idxLvl3 = plainLineRE.SubexpIndex("lvl3")
)

// parsePlain parses a non-JSON log line on a best-effort basis. It never
// fails: lines that don't match any recognizable structure simply become an
// Entry with LevelUnknown and the full line as the message.
func parsePlain(line string) Entry {
	e := Entry{Raw: line, Level: LevelUnknown, Format: FormatPlain}

	m := plainLineRE.FindStringSubmatchIndex(line)
	if m == nil {
		// Regex is anchored with a trailing .* so this should be
		// unreachable, but degrade gracefully rather than panic.
		e.Message = line
		return e
	}

	tsEnd := 0
	if start := m[2*idxTS]; start != -1 {
		end := m[2*idxTS+1]
		if t, ok := parseTimeString(line[start:end]); ok {
			e.Timestamp = t
			e.HasTimestamp = true
			tsEnd = end
		}
	}

	levelToken := ""
	levelEnd := tsEnd
	switch {
	case m[2*idxLvl1] != -1:
		levelToken = line[m[2*idxLvl1]:m[2*idxLvl1+1]]
		levelEnd = m[2*idxLvl1+1] + 1 // skip closing ']'
	case m[2*idxLvl2] != -1:
		levelToken = line[m[2*idxLvl2]:m[2*idxLvl2+1]]
		levelEnd = m[2*idxLvl2+1] + 1 // skip trailing ':'
	case m[2*idxLvl3] != -1:
		levelToken = line[m[2*idxLvl3]:m[2*idxLvl3+1]]
		levelEnd = m[2*idxLvl3+1]
	}

	if levelToken != "" {
		if lvl, ok := NormalizeLevel(levelToken); ok {
			e.Level = lvl
			e.Message = strings.TrimLeft(line[levelEnd:], " \t")
			return e
		}
	}

	// Either no level token was present, or it didn't match a known level
	// word (e.g. a component name like "[worker]" or a capitalized word
	// that starts an ordinary sentence). Keep it as part of the message
	// rather than silently discarding it.
	e.Message = strings.TrimLeft(line[tsEnd:], " \t")
	return e
}
