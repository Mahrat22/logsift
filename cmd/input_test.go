package cmd

import (
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestOpenInputs_ReadsSingleFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "a.log")
	if err := os.WriteFile(path, []byte("hello\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	rc, err := openInputs([]string{path})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	defer rc.Close()

	data, err := io.ReadAll(rc)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "hello\n" {
		t.Fatalf("got %q", data)
	}
}

func TestOpenInputs_ConcatenatesMultipleFilesInOrder(t *testing.T) {
	dir := t.TempDir()
	pathA := filepath.Join(dir, "a.log")
	pathB := filepath.Join(dir, "b.log")
	if err := os.WriteFile(pathA, []byte("one\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(pathB, []byte("two\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	rc, err := openInputs([]string{pathA, pathB})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	defer rc.Close()

	data, err := io.ReadAll(rc)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "one\ntwo\n" {
		t.Fatalf("got %q", data)
	}
}

func TestOpenInputs_MissingFileReturnsClearError(t *testing.T) {
	_, err := openInputs([]string{filepath.Join(t.TempDir(), "does-not-exist.log")})
	if err == nil {
		t.Fatal("expected an error for a missing file")
	}
	if got := err.Error(); got == "" {
		t.Fatal("expected a non-empty error message")
	}
}
