package stats

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Mahrat22/logsift/internal/parser"
)

func at(t *testing.T, s string) time.Time {
	t.Helper()
	tm, err := time.Parse(time.RFC3339, s)
	require.NoError(t, err)
	return tm
}

func TestAggregator_LevelCounts(t *testing.T) {
	agg := New(0)
	agg.Add(parser.Entry{Level: parser.LevelInfo})
	agg.Add(parser.Entry{Level: parser.LevelInfo})
	agg.Add(parser.Entry{Level: parser.LevelError})
	agg.Add(parser.Entry{Level: parser.LevelUnknown})

	res := agg.Result()
	assert.Equal(t, 4, res.TotalLines)
	assert.Equal(t, 2, res.LevelCounts[parser.LevelInfo])
	assert.Equal(t, 1, res.LevelCounts[parser.LevelError])
	assert.Equal(t, 1, res.LevelCounts[parser.LevelUnknown])
	assert.Equal(t, 0, res.LevelCounts[parser.LevelWarn])
}

func TestAggregator_TimeRangeAndRate(t *testing.T) {
	agg := New(0)
	agg.Add(parser.Entry{HasTimestamp: true, Timestamp: at(t, "2024-03-15T09:00:00Z")})
	agg.Add(parser.Entry{HasTimestamp: true, Timestamp: at(t, "2024-03-15T09:05:00Z")})
	agg.Add(parser.Entry{HasTimestamp: true, Timestamp: at(t, "2024-03-15T09:02:30Z")})
	agg.Add(parser.Entry{HasTimestamp: false})

	res := agg.Result()
	require.True(t, res.HasTimeRange)
	assert.Equal(t, at(t, "2024-03-15T09:00:00Z"), res.Earliest)
	assert.Equal(t, at(t, "2024-03-15T09:05:00Z"), res.Latest)
	assert.Equal(t, 3, res.ParsedTimestamps)
	assert.Equal(t, 4, res.TotalLines)
	// 4 lines total over a 5 minute span = 0.8 lines/minute.
	assert.InDelta(t, 0.8, res.LinesPerMinute, 0.0001)
}

func TestAggregator_NoTimestampsProducesNoTimeRange(t *testing.T) {
	agg := New(0)
	agg.Add(parser.Entry{Level: parser.LevelInfo, Message: "no timestamp here"})

	res := agg.Result()
	assert.False(t, res.HasTimeRange)
	assert.Equal(t, 0.0, res.LinesPerMinute)
}

func TestAggregator_TopMessagesGroupsBySignature(t *testing.T) {
	agg := New(2)
	agg.Add(parser.Entry{Message: "request 1001 failed: timeout after 5000ms"})
	agg.Add(parser.Entry{Message: "request 1002 failed: timeout after 5000ms"})
	agg.Add(parser.Entry{Message: "request 1003 failed: timeout after 5000ms"})
	agg.Add(parser.Entry{Message: "connection refused"})
	agg.Add(parser.Entry{Message: "connection refused"})
	agg.Add(parser.Entry{Message: "cache warmed"})

	res := agg.Result()
	require.Len(t, res.TopMessages, 2)
	assert.Equal(t, 3, res.TopMessages[0].Count)
	assert.Equal(t, "request # failed: timeout after #ms", res.TopMessages[0].Signature)
	assert.Equal(t, 2, res.TopMessages[1].Count)
	assert.Equal(t, "connection refused", res.TopMessages[1].Signature)
}

func TestAggregator_TopNZeroReportsNoMessages(t *testing.T) {
	agg := New(0)
	agg.Add(parser.Entry{Message: "hello"})
	res := agg.Result()
	assert.Empty(t, res.TopMessages)
}

func TestAggregator_EmptyMessageIsIgnoredForSignatures(t *testing.T) {
	agg := New(5)
	agg.Add(parser.Entry{Message: "", Raw: ""})
	res := agg.Result()
	assert.Empty(t, res.TopMessages)
}
