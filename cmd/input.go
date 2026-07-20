package cmd

import (
	"fmt"
	"io"
	"os"
)

// multiCloser lets several io.ReadClosers be treated as one for the
// purposes of deferred cleanup.
type multiCloser struct {
	io.Reader
	closers []io.Closer
}

func (m *multiCloser) Close() error {
	var firstErr error
	for _, c := range m.closers {
		if err := c.Close(); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return firstErr
}

// openInputs returns a single reader over the given file paths, in order.
// If paths is empty, or contains exactly "-", it reads from stdin instead,
// which is what lets logsift compose with pipes, e.g.:
//
//	tail -f app.log | logsift filter --level error
//	cat app.log | logsift stats
//
// The returned io.ReadCloser must be closed by the caller; closing it closes
// every underlying file.
func openInputs(paths []string) (io.ReadCloser, error) {
	if len(paths) == 0 || (len(paths) == 1 && paths[0] == "-") {
		return io.NopCloser(os.Stdin), nil
	}

	readers := make([]io.Reader, 0, len(paths))
	closers := make([]io.Closer, 0, len(paths))
	for _, p := range paths {
		if p == "-" {
			readers = append(readers, os.Stdin)
			continue
		}
		f, err := os.Open(p)
		if err != nil {
			// Close anything already opened before surfacing the error.
			for _, c := range closers {
				_ = c.Close()
			}
			if os.IsNotExist(err) {
				return nil, fmt.Errorf("log file not found: %s", p)
			}
			return nil, fmt.Errorf("cannot open %s: %w", p, err)
		}
		readers = append(readers, f)
		closers = append(closers, f)
	}

	return &multiCloser{Reader: io.MultiReader(readers...), closers: closers}, nil
}
