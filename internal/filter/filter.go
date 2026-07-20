// Package filter decides whether a parsed log entry matches a set of
// criteria: severity level, a time window, and/or a regular expression
// against the message text. It has no knowledge of Cobra, flags, or
// terminal output, so it can be unit tested in isolation and reused by both
// the `filter` and `tail` commands.
package filter

import (
	"regexp"
	"time"

	"github.com/Mahrat22/logsift/internal/parser"
)

// Options describes a single filtering pass. The zero value matches
// everything.
type Options struct {
	// Levels restricts matches to these normalized levels. Empty means no
	// restriction.
	Levels []parser.Level

	// Since/Until restrict matches to entries whose timestamp falls in
	// [Since, Until]. Either bound may be the zero Options is unset via
	// HasSince/HasUntil.
	Since    time.Time
	Until    time.Time
	HasSince bool
	HasUntil bool

	// Pattern, if non-nil, must match the entry's message (or raw line, for
	// entries where no message could be extracted).
	Pattern *regexp.Regexp
}

// New builds Options from raw string inputs, most useful when wiring up the
// CLI layer. levels may be empty; pattern may be an empty string to mean "no
// pattern filter". It returns an error if levels contains an unrecognized
// level name or pattern fails to compile as a regular expression.
func New(levels []string, since, until *time.Time, pattern string) (Options, error) {
	var opts Options

	for _, l := range levels {
		lvl, ok := parser.NormalizeLevel(l)
		if !ok {
			return Options{}, &InvalidLevelError{Level: l}
		}
		opts.Levels = append(opts.Levels, lvl)
	}

	if since != nil {
		opts.Since = *since
		opts.HasSince = true
	}
	if until != nil {
		opts.Until = *until
		opts.HasUntil = true
	}

	if pattern != "" {
		re, err := regexp.Compile(pattern)
		if err != nil {
			return Options{}, &InvalidPatternError{Pattern: pattern, Err: err}
		}
		opts.Pattern = re
	}

	return opts, nil
}

// Match reports whether e satisfies every configured criterion.
func (o Options) Match(e parser.Entry) bool {
	if len(o.Levels) > 0 && !o.levelAllowed(e.Level) {
		return false
	}

	if o.HasSince || o.HasUntil {
		// An entry with no extractable timestamp can't be verified to fall
		// inside a requested window, so it's excluded rather than guessed
		// at either way.
		if !e.HasTimestamp {
			return false
		}
		if o.HasSince && e.Timestamp.Before(o.Since) {
			return false
		}
		if o.HasUntil && e.Timestamp.After(o.Until) {
			return false
		}
	}

	if o.Pattern != nil && !o.Pattern.MatchString(e.MatchText()) {
		return false
	}

	return true
}

func (o Options) levelAllowed(lvl parser.Level) bool {
	for _, l := range o.Levels {
		if l == lvl {
			return true
		}
	}
	return false
}

// IsZero reports whether these Options apply no filtering at all, which
// callers can use to skip the matching pass entirely as a fast path.
func (o Options) IsZero() bool {
	return len(o.Levels) == 0 && !o.HasSince && !o.HasUntil && o.Pattern == nil
}
