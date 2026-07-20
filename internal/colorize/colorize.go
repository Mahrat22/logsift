// Package colorize applies ANSI colors to formatted log output based on
// severity level, with support for forcing color on/off and for
// auto-detecting whether stdout is a terminal.
package colorize

import (
	"io"
	"os"

	"github.com/mattn/go-colorable"
	"github.com/mattn/go-isatty"

	"github.com/Mahrat22/logsift/internal/parser"
)

// ANSI escape codes for the small palette logsift uses.
const (
	reset  = "\x1b[0m"
	bold   = "\x1b[1m"
	red    = "\x1b[31m"
	yellow = "\x1b[33m"
	blue   = "\x1b[34m"
	cyan   = "\x1b[36m"
	gray   = "\x1b[90m"
)

// LevelColor returns the ANSI color code associated with a log level.
func LevelColor(lvl parser.Level) string {
	switch lvl {
	case parser.LevelError, parser.LevelFatal:
		return red
	case parser.LevelWarn:
		return yellow
	case parser.LevelInfo:
		return cyan
	case parser.LevelDebug:
		return blue
	default:
		return gray
	}
}

// Colorizer decides, once, whether output should be colorized, then applies
// that decision consistently for the lifetime of a command invocation.
type Colorizer struct {
	enabled bool
}

// New returns a Colorizer for writing to out. Precedence:
//
//  1. If noColor is true, color is always disabled.
//  2. Else if forceColor is true, color is always enabled.
//  3. Else color is enabled only when out is a terminal (so piping logsift's
//     output to a file or another command produces clean, uncolored text).
func New(out *os.File, noColor, forceColor bool) *Colorizer {
	switch {
	case noColor:
		return &Colorizer{enabled: false}
	case forceColor:
		return &Colorizer{enabled: true}
	default:
		return &Colorizer{enabled: isTerminal(out)}
	}
}

func isTerminal(f *os.File) bool {
	if f == nil {
		return false
	}
	fd := f.Fd()
	return isatty.IsTerminal(fd) || isatty.IsCygwinTerminal(fd)
}

// Enabled reports whether this Colorizer will apply color.
func (c *Colorizer) Enabled() bool {
	return c != nil && c.enabled
}

// Level wraps s in the color associated with lvl, if color is enabled.
func (c *Colorizer) Level(lvl parser.Level, s string) string {
	if !c.Enabled() {
		return s
	}
	return LevelColor(lvl) + s + reset
}

// Dim wraps s in a dim/gray color used for secondary text like timestamps,
// if color is enabled.
func (c *Colorizer) Dim(s string) string {
	if !c.Enabled() {
		return s
	}
	return gray + s + reset
}

// Bold wraps s in bold, if color is enabled.
func (c *Colorizer) Bold(s string) string {
	if !c.Enabled() {
		return s
	}
	return bold + s + reset
}

// Writer returns an io.Writer wrapping out that translates ANSI escape
// sequences for legacy Windows consoles that don't understand them
// natively. On platforms where ANSI is already supported, it returns out
// unchanged.
func Writer(out *os.File) io.Writer {
	return colorable.NewColorable(out)
}
