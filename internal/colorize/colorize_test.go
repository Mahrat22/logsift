package colorize

import (
	"os"
	"strings"
	"testing"

	"github.com/Mahrat22/logsift/internal/parser"
)

func TestNew_NoColorAlwaysDisables(t *testing.T) {
	c := New(os.Stdout, true, true)
	if c.Enabled() {
		t.Fatal("expected color to be disabled when noColor is true, even with forceColor also true")
	}
}

func TestNew_ForceColorEnablesRegardlessOfTTY(t *testing.T) {
	c := New(nil, false, true)
	if !c.Enabled() {
		t.Fatal("expected color to be enabled when forceColor is true")
	}
}

func TestNew_DefaultsToDisabledForNonTerminal(t *testing.T) {
	// os.Stdout in `go test` is not a TTY, so with neither flag set, color
	// should be disabled (this doubles as the "auto-detect non-TTY output"
	// behavior check).
	c := New(nil, false, false)
	if c.Enabled() {
		t.Fatal("expected color to be disabled for a non-terminal (nil) output")
	}
}

func TestColorizer_LevelWrapsWhenEnabled(t *testing.T) {
	c := New(os.Stdout, false, true)
	out := c.Level(parser.LevelError, "ERROR")
	if !strings.Contains(out, "ERROR") {
		t.Fatalf("expected output to contain the original text, got %q", out)
	}
	if out == "ERROR" {
		t.Fatal("expected color codes to be applied when enabled")
	}
}

func TestColorizer_LevelPassthroughWhenDisabled(t *testing.T) {
	c := New(os.Stdout, true, false)
	out := c.Level(parser.LevelError, "ERROR")
	if out != "ERROR" {
		t.Fatalf("expected passthrough text when color disabled, got %q", out)
	}
}

func TestColorizer_NilColorizerIsSafeAndDisabled(t *testing.T) {
	var c *Colorizer
	if c.Enabled() {
		t.Fatal("nil colorizer should report disabled")
	}
	if got := c.Level(parser.LevelError, "x"); got != "x" {
		t.Fatalf("nil colorizer should pass text through unchanged, got %q", got)
	}
}

func TestLevelColor_DistinctPerSeverity(t *testing.T) {
	seen := map[string]bool{}
	for _, lvl := range []parser.Level{parser.LevelError, parser.LevelWarn, parser.LevelInfo, parser.LevelDebug} {
		color := LevelColor(lvl)
		if color == "" {
			t.Fatalf("expected a color code for level %v", lvl)
		}
		seen[color] = true
	}
	if len(seen) < 3 {
		t.Fatalf("expected at least 3 distinct colors across severities, got %d", len(seen))
	}
}
