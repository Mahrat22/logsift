package watch

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("writing %s: %v", path, err)
	}
}

func appendFile(t *testing.T, path, content string) {
	t.Helper()
	f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		t.Fatalf("opening %s for append: %v", path, err)
	}
	defer f.Close()
	if _, err := f.WriteString(content); err != nil {
		t.Fatalf("appending to %s: %v", path, err)
	}
}

// collectLines runs Follow in a goroutine and returns a channel receiving
// every line it emits, plus a cancel func to stop it.
func collectLines(t *testing.T, path string, opts Options) (<-chan string, context.CancelFunc) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	lines := make(chan string, 100)

	go func() {
		_ = Follow(ctx, path, opts, func(line string) error {
			select {
			case lines <- line:
			case <-ctx.Done():
			}
			return nil
		})
	}()

	return lines, cancel
}

func expectLine(t *testing.T, ch <-chan string, want string) {
	t.Helper()
	select {
	case got := <-ch:
		if got != want {
			t.Fatalf("got line %q, want %q", got, want)
		}
	case <-time.After(3 * time.Second):
		t.Fatalf("timed out waiting for line %q", want)
	}
}

func expectNoMoreLines(t *testing.T, ch <-chan string) {
	t.Helper()
	select {
	case got := <-ch:
		t.Fatalf("expected no more lines, got %q", got)
	case <-time.After(150 * time.Millisecond):
	}
}

func TestFollow_EmitsNewlyAppendedLines(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "app.log")
	writeFile(t, path, "existing line\n")

	lines, cancel := collectLines(t, path, Options{PollInterval: 20 * time.Millisecond})
	defer cancel()

	// InitialLines defaults to 0 (start at EOF), so the pre-existing line
	// must not be emitted.
	expectNoMoreLines(t, lines)

	appendFile(t, path, "first new line\n")
	expectLine(t, lines, "first new line")

	appendFile(t, path, "second new line\n")
	expectLine(t, lines, "second new line")
}

func TestFollow_EmitsInitialTrailingLinesWhenRequested(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "app.log")
	writeFile(t, path, "a\nb\nc\nd\ne\n")

	lines, cancel := collectLines(t, path, Options{
		PollInterval: 20 * time.Millisecond,
		InitialLines: 3,
	})
	defer cancel()

	expectLine(t, lines, "c")
	expectLine(t, lines, "d")
	expectLine(t, lines, "e")

	appendFile(t, path, "f\n")
	expectLine(t, lines, "f")
}

func TestFollow_HandlesPartialLineThenCompletion(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "app.log")
	writeFile(t, path, "")

	lines, cancel := collectLines(t, path, Options{PollInterval: 20 * time.Millisecond})
	defer cancel()

	// Give Follow a chance to open the file and seek to EOF before we start
	// appending, otherwise it may race and open the file only after
	// "partial" is already written, making a spurious pass here.
	expectNoMoreLines(t, lines)

	// Write a line without a trailing newline yet.
	appendFile(t, path, "partial")
	expectNoMoreLines(t, lines)

	// Now complete it.
	appendFile(t, path, " completed\n")
	expectLine(t, lines, "partial completed")
}

func TestFollow_HandlesTruncationLikeLogRotation(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "app.log")
	writeFile(t, path, "old content that will be truncated\n")

	lines, cancel := collectLines(t, path, Options{PollInterval: 20 * time.Millisecond})
	defer cancel()

	expectNoMoreLines(t, lines)

	// Simulate log rotation: truncate and write fresh content.
	if err := os.Truncate(path, 0); err != nil {
		t.Fatalf("truncate: %v", err)
	}
	appendFile(t, path, "fresh content after rotation\n")

	expectLine(t, lines, "fresh content after rotation")
}

func TestFollow_ReturnsErrorFromCallback(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "app.log")
	writeFile(t, path, "one\n")

	ctx := context.Background()
	errCh := make(chan error, 1)
	go func() {
		errCh <- Follow(ctx, path, Options{
			PollInterval: 20 * time.Millisecond,
			InitialLines: 5,
		}, func(line string) error {
			return errStop
		})
	}()

	select {
	case err := <-errCh:
		if !errors.Is(err, errStop) {
			t.Fatalf("got err %v, want %v", err, errStop)
		}
	case <-time.After(3 * time.Second):
		t.Fatalf("timed out waiting for Follow to return")
	}
}

var errStop = errStopSentinel{}

type errStopSentinel struct{}

func (errStopSentinel) Error() string { return "stop" }

func TestFollow_ErrorsOnMissingFile(t *testing.T) {
	dir := t.TempDir()
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	err := Follow(ctx, filepath.Join(dir, "does-not-exist.log"), Options{}, func(string) error {
		return nil
	})
	if err == nil {
		t.Fatal("expected an error for a missing file, got nil")
	}
}
