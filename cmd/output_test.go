package cmd

import (
	"strings"
	"testing"
	"time"

	"github.com/Mahrat22/logsift/internal/colorize"
	"github.com/Mahrat22/logsift/internal/parser"
)

func TestFormatEntry_StructuredEntryIncludesTimestampAndLevel(t *testing.T) {
	c := colorize.New(nil, true, false) // color disabled for a deterministic string
	e := parser.Entry{
		HasTimestamp: true,
		Timestamp:    time.Date(2024, 3, 15, 9, 0, 45, 0, time.UTC),
		Level:        parser.LevelError,
		Message:      "connection refused",
	}

	got := formatEntry(e, c)
	if !strings.Contains(got, "2024-03-15T09:00:45Z") {
		t.Fatalf("expected timestamp in output, got %q", got)
	}
	if !strings.Contains(got, "ERROR") {
		t.Fatalf("expected level tag in output, got %q", got)
	}
	if !strings.Contains(got, "connection refused") {
		t.Fatalf("expected message in output, got %q", got)
	}
}

func TestFormatEntry_UnstructuredEntryPrintsRawLine(t *testing.T) {
	c := colorize.New(nil, true, false)
	e := parser.Entry{Raw: "totally unstructured line", Level: parser.LevelUnknown}

	got := formatEntry(e, c)
	if got != "totally unstructured line" {
		t.Fatalf("got %q", got)
	}
}
