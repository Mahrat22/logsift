package parser

import (
	"bufio"
	"io"
)

// MaxLineSize is the largest single line the scanner returned by NewScanner
// will accept before returning bufio.ErrTooLong. 1 MiB comfortably covers
// pretty-printed JSON log lines while still bounding memory use per line.
const MaxLineSize = 1024 * 1024

// NewScanner returns a bufio.Scanner configured with a generous max token
// size so long log lines (large JSON payloads, stack traces on one line,
// etc.) don't cause a silent truncation or crash. Callers still process the
// input one line at a time rather than reading the whole file into memory,
// which is what keeps logsift's memory footprint flat regardless of file
// size.
func NewScanner(r io.Reader) *bufio.Scanner {
	s := bufio.NewScanner(r)
	buf := make([]byte, 0, 64*1024)
	s.Buffer(buf, MaxLineSize)
	return s
}

// Each reads r line by line, parses each line with ParseLine (auto-detecting
// format per line), and invokes fn with the resulting Entry and its 1-based
// line number. It stops and returns fn's error if fn returns a non-nil error
// (allowing early exit, e.g. once a --max-lines style limit is hit), and
// otherwise returns any scanning error (such as bufio.ErrTooLong).
func Each(r io.Reader, fn func(lineNum int, e Entry) error) error {
	return EachAs(r, "", fn)
}

// EachAs is like Each but parses every line with the given explicit format
// instead of auto-detecting it. Pass "" (or FormatUnknown) for the same
// auto-detect behavior as Each.
func EachAs(r io.Reader, format Format, fn func(lineNum int, e Entry) error) error {
	scanner := NewScanner(r)
	lineNum := 0
	for scanner.Scan() {
		lineNum++
		e := ParseLineAs(scanner.Text(), format)
		e.LineNumber = lineNum
		if err := fn(lineNum, e); err != nil {
			return err
		}
	}
	return scanner.Err()
}
