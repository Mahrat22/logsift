package cmd

import (
	"strings"
	"testing"
	"time"

	"github.com/Mahrat22/logsift/internal/parser"
)

func TestParseTimeFlag_AcceptsRFC3339(t *testing.T) {
	got, err := parseTimeFlag("since", "2024-03-15T09:00:00Z")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !got.Equal(time.Date(2024, 3, 15, 9, 0, 0, 0, time.UTC)) {
		t.Fatalf("got %v", got)
	}
}

func TestParseTimeFlag_AcceptsSpaceSeparatedDateTime(t *testing.T) {
	got, err := parseTimeFlag("since", "2024-03-15 09:00:00")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.Year() != 2024 || got.Month() != 3 || got.Day() != 15 {
		t.Fatalf("got %v", got)
	}
}

func TestParseTimeFlag_AcceptsDateOnly(t *testing.T) {
	got, err := parseTimeFlag("until", "2024-03-15")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.Hour() != 0 || got.Minute() != 0 {
		t.Fatalf("expected midnight, got %v", got)
	}
}

func TestParseTimeFlag_RejectsGarbageWithClearError(t *testing.T) {
	_, err := parseTimeFlag("since", "not-a-time")
	if err == nil {
		t.Fatal("expected an error for an invalid time string")
	}
	if got := err.Error(); !strings.Contains(got, "--since") {
		t.Fatalf("expected error to mention the flag name, got %q", got)
	}
}

func TestParseFormatFlag(t *testing.T) {
	cases := map[string]parser.Format{
		"":      "",
		"auto":  "",
		"json":  parser.FormatJSON,
		"JSON":  parser.FormatJSON,
		"plain": parser.FormatPlain,
		"text":  parser.FormatPlain,
	}
	for in, want := range cases {
		got, err := parseFormatFlag(in)
		if err != nil {
			t.Fatalf("parseFormatFlag(%q) unexpected error: %v", in, err)
		}
		if got != want {
			t.Fatalf("parseFormatFlag(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestParseFormatFlag_RejectsUnknownFormat(t *testing.T) {
	_, err := parseFormatFlag("xml")
	if err == nil {
		t.Fatal("expected an error for an unrecognized format")
	}
}
