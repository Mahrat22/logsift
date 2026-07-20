package cmd

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/Mahrat22/logsift/internal/colorize"
	"github.com/Mahrat22/logsift/internal/parser"
)

// newColorizer builds a colorize.Colorizer for stdout honoring the
// --no-color/--color persistent flags, falling back to TTY auto-detection.
func newColorizer() *colorize.Colorizer {
	return colorize.New(os.Stdout, flags.noColor, flags.forceColor)
}

// formatEntry renders a parsed entry as a single human-readable line:
//
//	2024-01-02T15:04:05Z [ERROR] connection refused
//
// Entries where neither a timestamp nor a level could be extracted are
// printed as their original raw text, since there's nothing structured to
// present, and the original text is the most useful form to show as-is.
func formatEntry(e parser.Entry, c *colorize.Colorizer) string {
	if !e.HasTimestamp && e.Level == parser.LevelUnknown {
		return e.Raw
	}

	var b strings.Builder
	if e.HasTimestamp {
		b.WriteString(c.Dim(e.Timestamp.Format(time.RFC3339)))
		b.WriteByte(' ')
	}
	tag := fmt.Sprintf("[%-5s]", strings.ToUpper(string(e.Level)))
	b.WriteString(c.Level(e.Level, tag))
	b.WriteByte(' ')
	b.WriteString(e.Message)
	return b.String()
}
