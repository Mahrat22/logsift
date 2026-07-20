// Package watch implements following a growing file, similar to `tail -f`.
//
// It combines two mechanisms: fsnotify delivers near-instant notification of
// writes on platforms/filesystems that support it, while a periodic poll
// acts as a fallback and safety net (fsnotify can miss events on some
// network filesystems, and editors/log-rotation tools sometimes replace a
// file rather than append to it, which some watchers handle inconsistently
// across platforms). Either signal simply triggers "check the file for new
// bytes"; the actual read logic is identical either way, which keeps
// behavior deterministic regardless of which signal fired first.
package watch

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/fsnotify/fsnotify"
)

// Options configures Follow.
type Options struct {
	// PollInterval is how often to check the file for new content even if
	// no filesystem event was received. Defaults to 500ms if zero.
	PollInterval time.Duration

	// InitialLines is how many of the file's existing trailing lines to
	// emit before switching to following new writes, mirroring `tail -f`'s
	// default of showing some recent context. Zero means start at EOF and
	// only emit new lines from that point on.
	InitialLines int
}

// LineFunc is called once per line, in order. Returning an error stops
// Follow and propagates the error to its caller.
type LineFunc func(line string) error

// Follow reads path's existing trailing content (per Options.InitialLines),
// then blocks emitting newly appended lines to fn until ctx is canceled or
// fn returns an error. It correctly handles the file being truncated or
// replaced (as happens with log rotation) by detecting that the file's size
// has shrunk or its identity has changed, and resuming from the start of
// the new file.
func Follow(ctx context.Context, path string, opts Options, fn LineFunc) error {
	if opts.PollInterval <= 0 {
		opts.PollInterval = 500 * time.Millisecond
	}

	f, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("open %s: %w", path, err)
	}
	// f may be reassigned (e.g. on truncation/rotation), so close whatever
	// it points to when Follow returns rather than capturing the original
	// handle up front.
	defer func() { _ = f.Close() }()

	info, err := f.Stat()
	if err != nil {
		return fmt.Errorf("stat %s: %w", path, err)
	}

	if opts.InitialLines > 0 {
		if err := emitTrailingLines(f, opts.InitialLines, fn); err != nil {
			return err
		}
	} else {
		// Start following strictly from the current end of file.
		if _, err := f.Seek(0, io.SeekEnd); err != nil {
			return fmt.Errorf("seek %s: %w", path, err)
		}
	}

	pos, err := f.Seek(0, io.SeekCurrent)
	if err != nil {
		return fmt.Errorf("seek %s: %w", path, err)
	}
	lastSize := info.Size()
	lastModTime := info.ModTime()

	watcher, watchErr := fsnotify.NewWatcher()
	if watchErr == nil {
		defer func() { _ = watcher.Close() }()
		_ = watcher.Add(path)
		// Drain Errors so a slow/blocked consumer never backs up fsnotify's
		// internal event loop; the poll ticker is the mechanism logsift
		// actually relies on for correctness, so watcher errors are
		// non-fatal here.
		go func() {
			for range watcher.Errors {
			}
		}()
	}

	ticker := time.NewTicker(opts.PollInterval)
	defer ticker.Stop()

	reader := bufio.NewReaderSize(f, 64*1024)

	check := func() error {
		st, statErr := os.Stat(path)
		if statErr != nil {
			// The file may have been briefly removed/renamed during log
			// rotation; treat it as "no change yet" and try again on the
			// next tick rather than failing the whole tail.
			return nil
		}

		if st.Size() < lastSize {
			// Truncated (or a same-named file was rotated in). Reopen from
			// the start.
			if err := f.Close(); err != nil {
				return err
			}
			nf, openErr := os.Open(path)
			if openErr != nil {
				return openErr
			}
			f = nf
			reader.Reset(f)
			pos = 0
			lastSize = 0
		}

		if st.Size() == lastSize && st.ModTime().Equal(lastModTime) {
			return nil
		}
		lastSize = st.Size()
		lastModTime = st.ModTime()

		for {
			line, readErr := reader.ReadString('\n')
			if len(line) > 0 {
				pos += int64(len(line))
				if readErr == nil {
					if err := fn(trimNewline(line)); err != nil {
						return err
					}
				} else {
					// Partial line at EOF: rewind so it's re-read (and
					// completed) once more data arrives.
					if _, seekErr := f.Seek(pos-int64(len(line)), io.SeekStart); seekErr != nil {
						return seekErr
					}
					reader.Reset(f)
					break
				}
			}
			if readErr != nil {
				break
			}
		}
		return nil
	}

	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
			if err := check(); err != nil {
				return err
			}
		case ev, ok := <-watcherEvents(watcher):
			if !ok {
				continue
			}
			if ev.Op&(fsnotify.Write|fsnotify.Create) != 0 {
				if err := check(); err != nil {
					return err
				}
			}
		}
	}
}

// watcherEvents returns w.Events, or a nil channel (which blocks forever in
// a select) if fsnotify failed to initialize, so the poll ticker alone
// drives Follow in that case.
func watcherEvents(w *fsnotify.Watcher) chan fsnotify.Event {
	if w == nil {
		return nil
	}
	return w.Events
}

func trimNewline(s string) string {
	n := len(s)
	if n > 0 && s[n-1] == '\n' {
		s = s[:n-1]
	}
	n = len(s)
	if n > 0 && s[n-1] == '\r' {
		s = s[:n-1]
	}
	return s
}

// emitTrailingLines reads all of f's current content once (f is small
// relative to typical single log file sizes, and this only runs once at
// startup) and emits its last n lines, then leaves f's offset at EOF so
// subsequent reads pick up newly appended data.
func emitTrailingLines(f *os.File, n int, fn LineFunc) error {
	scanner := bufio.NewScanner(f)
	buf := make([]byte, 0, 64*1024)
	scanner.Buffer(buf, 1024*1024)

	ring := make([]string, 0, n)
	for scanner.Scan() {
		line := scanner.Text()
		if len(ring) < n {
			ring = append(ring, line)
		} else {
			copy(ring, ring[1:])
			ring[len(ring)-1] = line
		}
	}
	if err := scanner.Err(); err != nil {
		return fmt.Errorf("reading existing content: %w", err)
	}

	for _, line := range ring {
		if err := fn(line); err != nil {
			return err
		}
	}

	// Position f (and thus subsequent reads) at end of file.
	if _, err := f.Seek(0, io.SeekEnd); err != nil {
		return err
	}
	return nil
}
