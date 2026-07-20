package cmd

import (
	"testing"

	"github.com/Mahrat22/logsift/internal/parser"
)

func TestBuildFilterOptions_SplitsCommaSeparatedLevels(t *testing.T) {
	opts, _, err := buildFilterOptions(filterFlags{
		levels: []string{"error,warn"},
		format: "auto",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !opts.Match(parser.Entry{Level: parser.LevelError}) {
		t.Fatal("expected error level to match")
	}
	if !opts.Match(parser.Entry{Level: parser.LevelWarn}) {
		t.Fatal("expected warn level to match")
	}
	if opts.Match(parser.Entry{Level: parser.LevelInfo}) {
		t.Fatal("expected info level not to match")
	}
}

func TestBuildFilterOptions_PropagatesInvalidLevelError(t *testing.T) {
	_, _, err := buildFilterOptions(filterFlags{levels: []string{"bogus"}, format: "auto"})
	if err == nil {
		t.Fatal("expected an error for an invalid level")
	}
}

func TestBuildFilterOptions_PropagatesInvalidRegexError(t *testing.T) {
	_, _, err := buildFilterOptions(filterFlags{match: "(unclosed", format: "auto"})
	if err == nil {
		t.Fatal("expected an error for an invalid regex")
	}
}

func TestBuildFilterOptions_PropagatesInvalidFormatError(t *testing.T) {
	_, _, err := buildFilterOptions(filterFlags{format: "xml"})
	if err == nil {
		t.Fatal("expected an error for an invalid format")
	}
}

func TestBuildFilterOptions_ParsesTimeWindow(t *testing.T) {
	opts, _, err := buildFilterOptions(filterFlags{
		since:  "2024-03-15 09:00:00",
		until:  "2024-03-15 10:00:00",
		format: "auto",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !opts.HasSince || !opts.HasUntil {
		t.Fatal("expected both since and until to be set")
	}
}
