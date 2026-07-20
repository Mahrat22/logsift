package filter

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Mahrat22/logsift/internal/parser"
)

func mustTime(t *testing.T, s string) time.Time {
	t.Helper()
	tm, err := time.Parse(time.RFC3339, s)
	require.NoError(t, err)
	return tm
}

func TestNew_InvalidLevelReturnsError(t *testing.T) {
	_, err := New([]string{"nope"}, nil, nil, "")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "invalid log level")
}

func TestNew_InvalidRegexReturnsError(t *testing.T) {
	_, err := New(nil, nil, nil, "(unclosed")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "invalid regular expression")
}

func TestOptions_ZeroValueMatchesEverything(t *testing.T) {
	var opts Options
	assert.True(t, opts.IsZero())
	assert.True(t, opts.Match(parser.Entry{Level: parser.LevelError, Message: "anything"}))
}

func TestMatch_LevelFiltering(t *testing.T) {
	opts, err := New([]string{"error", "warn"}, nil, nil, "")
	require.NoError(t, err)

	assert.True(t, opts.Match(parser.Entry{Level: parser.LevelError}))
	assert.True(t, opts.Match(parser.Entry{Level: parser.LevelWarn}))
	assert.False(t, opts.Match(parser.Entry{Level: parser.LevelInfo}))
	assert.False(t, opts.Match(parser.Entry{Level: parser.LevelUnknown}))
}

func TestMatch_LevelFilteringIsCaseInsensitiveAtConstruction(t *testing.T) {
	opts, err := New([]string{"ERROR"}, nil, nil, "")
	require.NoError(t, err)
	assert.True(t, opts.Match(parser.Entry{Level: parser.LevelError}))
}

func TestMatch_TimeRangeFiltering(t *testing.T) {
	since := mustTime(t, "2024-03-15T09:00:00Z")
	until := mustTime(t, "2024-03-15T10:00:00Z")
	opts, err := New(nil, &since, &until, "")
	require.NoError(t, err)

	inRange := parser.Entry{HasTimestamp: true, Timestamp: mustTime(t, "2024-03-15T09:30:00Z")}
	beforeRange := parser.Entry{HasTimestamp: true, Timestamp: mustTime(t, "2024-03-15T08:59:59Z")}
	afterRange := parser.Entry{HasTimestamp: true, Timestamp: mustTime(t, "2024-03-15T10:00:01Z")}
	onSinceBoundary := parser.Entry{HasTimestamp: true, Timestamp: since}
	onUntilBoundary := parser.Entry{HasTimestamp: true, Timestamp: until}
	noTimestamp := parser.Entry{HasTimestamp: false}

	assert.True(t, opts.Match(inRange))
	assert.False(t, opts.Match(beforeRange))
	assert.False(t, opts.Match(afterRange))
	assert.True(t, opts.Match(onSinceBoundary), "since boundary should be inclusive")
	assert.True(t, opts.Match(onUntilBoundary), "until boundary should be inclusive")
	assert.False(t, opts.Match(noTimestamp), "entries with no timestamp can't be verified in-range")
}

func TestMatch_RegexFiltering(t *testing.T) {
	opts, err := New(nil, nil, nil, `timeout after \d+ms`)
	require.NoError(t, err)

	assert.True(t, opts.Match(parser.Entry{Message: "request failed: timeout after 5000ms"}))
	assert.False(t, opts.Match(parser.Entry{Message: "request completed in 42ms"}))
}

func TestMatch_RegexFallsBackToRawWhenNoMessage(t *testing.T) {
	opts, err := New(nil, nil, nil, "unstructured")
	require.NoError(t, err)

	assert.True(t, opts.Match(parser.Entry{Raw: "some unstructured line", Message: ""}))
}

func TestMatch_CombinesAllCriteria(t *testing.T) {
	since := mustTime(t, "2024-03-15T09:00:00Z")
	opts, err := New([]string{"error"}, &since, nil, "timeout")
	require.NoError(t, err)

	match := parser.Entry{
		Level:        parser.LevelError,
		HasTimestamp: true,
		Timestamp:    mustTime(t, "2024-03-15T09:05:00Z"),
		Message:      "connection timeout",
	}
	assert.True(t, opts.Match(match))

	wrongLevel := match
	wrongLevel.Level = parser.LevelWarn
	assert.False(t, opts.Match(wrongLevel))

	tooEarly := match
	tooEarly.Timestamp = mustTime(t, "2024-03-15T08:00:00Z")
	assert.False(t, opts.Match(tooEarly))

	noPatternMatch := match
	noPatternMatch.Message = "connection refused"
	assert.False(t, opts.Match(noPatternMatch))
}
