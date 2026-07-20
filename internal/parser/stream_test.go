package parser

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEach_ParsesEveryLineAndTracksLineNumbers(t *testing.T) {
	input := "2024-03-15T09:00:00Z [INFO] one\n2024-03-15T09:00:01Z [ERROR] two\n\n2024-03-15T09:00:02Z [WARN] three\n"

	var lineNumbers []int
	var levels []Level
	err := Each(strings.NewReader(input), func(lineNum int, e Entry) error {
		lineNumbers = append(lineNumbers, lineNum)
		levels = append(levels, e.Level)
		return nil
	})

	require.NoError(t, err)
	assert.Equal(t, []int{1, 2, 3, 4}, lineNumbers)
	assert.Equal(t, []Level{LevelInfo, LevelError, LevelUnknown, LevelWarn}, levels)
}

func TestEach_StopsEarlyWhenCallbackReturnsError(t *testing.T) {
	input := "line one\nline two\nline three\n"
	sentinel := assertError{}

	seen := 0
	err := Each(strings.NewReader(input), func(lineNum int, e Entry) error {
		seen++
		if lineNum == 2 {
			return sentinel
		}
		return nil
	})

	assert.Equal(t, sentinel, err)
	assert.Equal(t, 2, seen)
}

func TestEachAs_ForcesFormatForEveryLine(t *testing.T) {
	input := `{"level":"info","message":"a"}` + "\n" + `not json` + "\n"

	var formats []Format
	err := EachAs(strings.NewReader(input), FormatJSON, func(_ int, e Entry) error {
		formats = append(formats, e.Format)
		return nil
	})

	require.NoError(t, err)
	assert.Equal(t, []Format{FormatJSON, FormatJSON}, formats)
}

type assertError struct{}

func (assertError) Error() string { return "stop" }
