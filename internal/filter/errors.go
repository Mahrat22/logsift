package filter

import "fmt"

// InvalidLevelError is returned by New when a requested level name doesn't
// map to a known severity.
type InvalidLevelError struct {
	Level string
}

func (e *InvalidLevelError) Error() string {
	return fmt.Sprintf("invalid log level %q (expected one of: debug, info, warn, error, fatal)", e.Level)
}

// InvalidPatternError is returned by New when the requested match pattern
// fails to compile as a regular expression.
type InvalidPatternError struct {
	Pattern string
	Err     error
}

func (e *InvalidPatternError) Error() string {
	return fmt.Sprintf("invalid regular expression %q: %s", e.Pattern, e.Err)
}

func (e *InvalidPatternError) Unwrap() error {
	return e.Err
}
