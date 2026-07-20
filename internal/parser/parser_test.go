package parser

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseLine_PlainWithBracketLevelAndRFC3339(t *testing.T) {
	e := ParseLine("2024-03-15T09:00:45Z [ERROR] request 1004 failed: timeout after 5000ms")

	require.True(t, e.HasTimestamp)
	assert.Equal(t, time.Date(2024, 3, 15, 9, 0, 45, 0, time.UTC), e.Timestamp.UTC())
	assert.Equal(t, LevelError, e.Level)
	assert.Equal(t, "request 1004 failed: timeout after 5000ms", e.Message)
	assert.Equal(t, FormatPlain, e.Format)
}

func TestParseLine_PlainWithColonLevelAndSpaceTimestamp(t *testing.T) {
	e := ParseLine("2024-03-15 09:01:10 ERROR: connection refused")

	require.True(t, e.HasTimestamp)
	assert.Equal(t, LevelError, e.Level)
	assert.Equal(t, "connection refused", e.Message)
}

func TestParseLine_PlainWithBareLevelWord(t *testing.T) {
	e := ParseLine("WARN disk usage above 90%")

	assert.False(t, e.HasTimestamp)
	assert.Equal(t, LevelWarn, e.Level)
	assert.Equal(t, "disk usage above 90%", e.Message)
}

func TestParseLine_PlainWithNoLevelIsUnstructuredButNotLost(t *testing.T) {
	e := ParseLine("worker-3 restarting after unhandled panic in job queue processor")

	assert.False(t, e.HasTimestamp)
	assert.Equal(t, LevelUnknown, e.Level)
	assert.Equal(t, "worker-3 restarting after unhandled panic in job queue processor", e.Message)
}

func TestParseLine_PlainDoesNotMistakeOrdinarySentenceForLevel(t *testing.T) {
	e := ParseLine("Note: this is just a regular sentence, not a log level")

	assert.Equal(t, LevelUnknown, e.Level)
	assert.Equal(t, "Note: this is just a regular sentence, not a log level", e.Message)
}

func TestParseLine_JSONStandardFields(t *testing.T) {
	e := ParseLine(`{"timestamp":"2024-03-15T09:00:47Z","level":"error","message":"GET /api/users failed"}`)

	require.Equal(t, FormatJSON, e.Format)
	require.True(t, e.HasTimestamp)
	assert.Equal(t, LevelError, e.Level)
	assert.Equal(t, "GET /api/users failed", e.Message)
	assert.Equal(t, "error", e.Fields["level"])
}

func TestParseLine_JSONAlternateFieldNames(t *testing.T) {
	e := ParseLine(`{"ts":"2024-03-15T09:00:47Z","severity":"warn","msg":"pool nearly full"}`)

	require.True(t, e.HasTimestamp)
	assert.Equal(t, LevelWarn, e.Level)
	assert.Equal(t, "pool nearly full", e.Message)
}

func TestParseLine_JSONUnixEpochSecondsTimestamp(t *testing.T) {
	e := ParseLine(`{"timestamp":1710489600,"level":"info","message":"epoch seconds"}`)

	require.True(t, e.HasTimestamp)
	assert.Equal(t, 2024, e.Timestamp.UTC().Year())
}

func TestParseLine_JSONUnixEpochMillisTimestamp(t *testing.T) {
	e := ParseLine(`{"timestamp":1710489600000,"level":"info","message":"epoch millis"}`)

	require.True(t, e.HasTimestamp)
	assert.Equal(t, 2024, e.Timestamp.UTC().Year())
}

func TestParseLine_MalformedJSONFallsBackToPlainText(t *testing.T) {
	e := ParseLine(`{"this is not`)

	assert.Equal(t, FormatPlain, e.Format)
	assert.Equal(t, LevelUnknown, e.Level)
	assert.Contains(t, e.Message, `{"this is not`)
}

func TestParseLine_JSONWithoutRecognizedMessageFieldKeepsRawAsMessage(t *testing.T) {
	e := ParseLine(`{"level":"info","detail":"something happened"}`)

	assert.Equal(t, FormatJSON, e.Format)
	assert.NotEmpty(t, e.Message)
}

func TestParseLine_EmptyAndWhitespaceLines(t *testing.T) {
	for _, line := range []string{"", "   ", "\t"} {
		e := ParseLine(line)
		assert.Equal(t, LevelUnknown, e.Level)
		assert.False(t, e.HasTimestamp)
	}
}

func TestParseLine_CRLFLineEndingHandledLikeLF(t *testing.T) {
	e := ParseLine("2024-03-15T09:00:45Z [INFO] hello\r")
	assert.Equal(t, "hello", e.Message)
	assert.Equal(t, LevelInfo, e.Level)
}

func TestParseLineAs_ForcedJSONOnInvalidJSONDoesNotPanic(t *testing.T) {
	e := ParseLineAs("plain text that is not json", FormatJSON)
	assert.Equal(t, FormatJSON, e.Format)
	assert.Equal(t, LevelUnknown, e.Level)
	assert.Equal(t, "plain text that is not json", e.Message)
}

func TestParseLineAs_ForcedPlainSkipsJSONDetection(t *testing.T) {
	e := ParseLineAs(`{"level":"error","message":"x"}`, FormatPlain)
	assert.Equal(t, FormatPlain, e.Format)
	// The whole JSON blob becomes the message since there's no timestamp or
	// level prefix recognized by the plain-text grammar.
	assert.Contains(t, e.Message, `"level":"error"`)
}

func TestMatchText_PrefersMessageOverRaw(t *testing.T) {
	e := Entry{Raw: "raw text", Message: "clean message"}
	assert.Equal(t, "clean message", e.MatchText())

	e2 := Entry{Raw: "raw only"}
	assert.Equal(t, "raw only", e2.MatchText())
}
