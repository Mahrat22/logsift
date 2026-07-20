package main

// This file contains integration-style tests: they build the real logsift
// binary and invoke it as a subprocess against the sample fixture files in
// examples/, then assert on its actual stdout. This exercises the full
// stack (Cobra flag parsing, internal/parser, internal/filter,
// internal/stats, internal/watch, and terminal output formatting) exactly
// as a user would experience it, which the package-level unit tests can't
// verify on their own.

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"
)

var (
	buildOnce sync.Once
	builtBin  string
	buildErr  error
	buildDir  string
)

// TestMain ensures the temporary directory holding the compiled test binary
// is cleaned up after the whole package's tests finish, regardless of which
// individual tests triggered the build.
func TestMain(m *testing.M) {
	code := m.Run()
	if buildDir != "" {
		_ = os.RemoveAll(buildDir)
	}
	os.Exit(code)
}

// buildLogsift compiles the logsift binary once for the whole test binary
// run (subsequent calls reuse the same binary) and returns its path.
func buildLogsift(t *testing.T) string {
	t.Helper()

	buildOnce.Do(func() {
		dir, err := os.MkdirTemp("", "logsift-build-*")
		if err != nil {
			buildErr = err
			return
		}
		buildDir = dir

		name := "logsift"
		if runtime.GOOS == "windows" {
			name += ".exe"
		}
		binPath := filepath.Join(dir, name)

		cmd := exec.Command("go", "build", "-o", binPath, ".")
		var out []byte
		out, buildErr = cmd.CombinedOutput()
		if buildErr != nil {
			buildErr = fmt.Errorf("building logsift binary failed: %w\n%s", buildErr, out)
			return
		}
		builtBin = binPath
	})

	if buildErr != nil {
		t.Fatalf("%v", buildErr)
	}
	return builtBin
}

func runLogsift(t *testing.T, bin string, args ...string) (stdout, stderr string, exitCode int) {
	t.Helper()
	cmd := exec.Command(bin, args...)
	var outBuf, errBuf bytes.Buffer
	cmd.Stdout = &outBuf
	cmd.Stderr = &errBuf
	err := cmd.Run()
	exitCode = 0
	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			exitCode = exitErr.ExitCode()
		} else {
			t.Fatalf("running logsift %v failed to even start: %v", args, err)
		}
	}
	return outBuf.String(), errBuf.String(), exitCode
}

func TestIntegration_FilterByLevelOnPlainTextLog(t *testing.T) {
	bin := buildLogsift(t)

	stdout, _, code := runLogsift(t, bin, "filter", "--no-color", "--level", "error", "examples/sample.log")
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d", code)
	}

	lines := strings.Split(strings.TrimRight(stdout, "\n"), "\n")
	if len(lines) == 0 || lines[0] == "" {
		t.Fatal("expected at least one matching line")
	}
	for _, line := range lines {
		if !strings.Contains(line, "[ERROR]") {
			t.Errorf("expected only ERROR lines, got: %q", line)
		}
	}
	// The fixture has exactly 6 ERROR lines.
	if len(lines) != 6 {
		t.Errorf("expected 6 error lines, got %d:\n%s", len(lines), stdout)
	}
}

func TestIntegration_FilterByMatchPattern(t *testing.T) {
	bin := buildLogsift(t)

	stdout, _, code := runLogsift(t, bin, "filter", "--no-color", "--match", "timeout after \\d+ms", "examples/sample.log")
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d", code)
	}
	if strings.Count(stdout, "\n") == 0 {
		t.Fatal("expected at least one matching line")
	}
	for _, line := range strings.Split(strings.TrimRight(stdout, "\n"), "\n") {
		if !strings.Contains(line, "timeout after") {
			t.Errorf("expected only timeout lines, got: %q", line)
		}
	}
}

func TestIntegration_FilterCountFlag(t *testing.T) {
	bin := buildLogsift(t)

	stdout, _, code := runLogsift(t, bin, "filter", "--no-color", "--level", "error", "--count", "examples/sample.log")
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d", code)
	}
	if strings.TrimSpace(stdout) != "6" {
		t.Errorf("expected count of 6, got %q", stdout)
	}
}

func TestIntegration_StatsOnJSONLinesLog(t *testing.T) {
	bin := buildLogsift(t)

	stdout, _, code := runLogsift(t, bin, "stats", "--no-color", "examples/sample.jsonl")
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d", code)
	}
	for _, want := range []string{
		"Log summary",
		"Counts by level",
		"Time range",
		"Top",
		"error",
		"fatal",
	} {
		if !strings.Contains(stdout, want) {
			t.Errorf("expected stats output to contain %q, got:\n%s", want, stdout)
		}
	}
}

func TestIntegration_StatsReadsFromStdin(t *testing.T) {
	bin := buildLogsift(t)

	data, err := os.ReadFile("examples/sample.log")
	if err != nil {
		t.Fatal(err)
	}

	cmd := exec.Command(bin, "stats", "--no-color")
	cmd.Stdin = bytes.NewReader(data)
	var outBuf bytes.Buffer
	cmd.Stdout = &outBuf
	if err := cmd.Run(); err != nil {
		t.Fatalf("stats via stdin failed: %v", err)
	}
	if !strings.Contains(outBuf.String(), "Log summary") {
		t.Fatalf("expected summary output, got:\n%s", outBuf.String())
	}
}

func TestIntegration_FilterRejectsBadRegexWithNonZeroExit(t *testing.T) {
	bin := buildLogsift(t)

	_, stderr, code := runLogsift(t, bin, "filter", "--match", "(unclosed", "examples/sample.log")
	if code == 0 {
		t.Fatal("expected a non-zero exit code for an invalid regex")
	}
	if !strings.Contains(stderr, "invalid regular expression") {
		t.Errorf("expected a clear regex error, got: %q", stderr)
	}
}

func TestIntegration_FilterRejectsMissingFileWithNonZeroExit(t *testing.T) {
	bin := buildLogsift(t)

	_, stderr, code := runLogsift(t, bin, "filter", "does-not-exist.log")
	if code == 0 {
		t.Fatal("expected a non-zero exit code for a missing file")
	}
	if !strings.Contains(stderr, "log file not found") {
		t.Errorf("expected a clear missing-file error, got: %q", stderr)
	}
}

func TestIntegration_TailFollowsAppendedLines(t *testing.T) {
	bin := buildLogsift(t)

	dir := t.TempDir()
	path := filepath.Join(dir, "live.log")
	if err := os.WriteFile(path, nil, 0o644); err != nil {
		t.Fatal(err)
	}

	cmd := exec.Command(bin, "tail", "--no-color", "--lines", "0", "--interval", "20ms", "--max-lines", "2", path)
	var outBuf bytes.Buffer
	cmd.Stdout = &outBuf

	if err := cmd.Start(); err != nil {
		t.Fatalf("starting tail failed: %v", err)
	}

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		// Give the tail process a moment to open the file and start
		// polling before appending.
		time.Sleep(150 * time.Millisecond)
		f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0o644)
		if err != nil {
			return
		}
		defer f.Close()
		_, _ = f.WriteString("2024-03-15T09:00:00Z [ERROR] first live line\n")
		time.Sleep(100 * time.Millisecond)
		_, _ = f.WriteString("2024-03-15T09:00:01Z [INFO] second live line\n")
	}()

	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()

	select {
	case err := <-done:
		// tail should exit cleanly (exit code 0) once --max-lines is hit.
		if err != nil {
			t.Fatalf("tail process exited with error: %v\noutput:\n%s", err, outBuf.String())
		}
	case <-time.After(10 * time.Second):
		_ = cmd.Process.Kill()
		t.Fatal("timed out waiting for tail to stop after --max-lines")
	}
	wg.Wait()

	output := outBuf.String()
	if !strings.Contains(output, "first live line") {
		t.Errorf("expected first appended line in output, got:\n%s", output)
	}
	if !strings.Contains(output, "second live line") {
		t.Errorf("expected second appended line in output, got:\n%s", output)
	}
}
