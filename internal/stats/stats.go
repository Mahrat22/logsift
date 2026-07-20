// Package stats aggregates parsed log entries into a summary: counts by
// level, the time range covered, the most frequent message signatures, and
// an overall throughput rate. It streams: Aggregator.Add is called once per
// entry, so summarizing a multi-gigabyte log file never requires holding
// the whole file in memory.
package stats

import (
	"sort"
	"time"

	"github.com/Mahrat22/logsift/internal/parser"
)

// MessageCount pairs a normalized message signature with how many times it
// occurred.
type MessageCount struct {
	Signature string
	Example   string
	Count     int
}

// Result is the immutable summary produced by Aggregator.Result.
type Result struct {
	TotalLines       int
	ParsedTimestamps int
	LevelCounts      map[parser.Level]int
	Earliest         time.Time
	Latest           time.Time
	HasTimeRange     bool
	TopMessages      []MessageCount
	LinesPerMinute   float64
}

// Aggregator accumulates statistics over a stream of entries. The zero
// value is not usable; construct with New.
type Aggregator struct {
	topN             int
	total            int
	levelCounts      map[parser.Level]int
	earliest         time.Time
	latest           time.Time
	haveTimestamp    bool
	timestampedCount int
	sigCounts        map[string]*MessageCount
}

// New creates an Aggregator that will report the topN most frequent message
// signatures. A topN <= 0 means "report none".
func New(topN int) *Aggregator {
	return &Aggregator{
		topN:        topN,
		levelCounts: make(map[parser.Level]int),
		sigCounts:   make(map[string]*MessageCount),
	}
}

// Add folds one entry into the running aggregate.
func (a *Aggregator) Add(e parser.Entry) {
	a.total++
	a.levelCounts[e.Level]++

	if e.HasTimestamp {
		a.timestampedCount++
		if !a.haveTimestamp {
			a.earliest = e.Timestamp
			a.latest = e.Timestamp
			a.haveTimestamp = true
		} else {
			if e.Timestamp.Before(a.earliest) {
				a.earliest = e.Timestamp
			}
			if e.Timestamp.After(a.latest) {
				a.latest = e.Timestamp
			}
		}
	}

	text := e.MatchText()
	if text == "" {
		return
	}
	sig := Signature(text)
	if mc, ok := a.sigCounts[sig]; ok {
		mc.Count++
	} else {
		a.sigCounts[sig] = &MessageCount{Signature: sig, Example: text, Count: 1}
	}
}

// Result computes the final summary. It can be called at any point (e.g.
// periodically while tailing) without disturbing further Add calls.
func (a *Aggregator) Result() Result {
	res := Result{
		TotalLines:  a.total,
		LevelCounts: copyLevelCounts(a.levelCounts),
	}

	if a.haveTimestamp {
		res.HasTimeRange = true
		res.Earliest = a.earliest
		res.Latest = a.latest
		res.ParsedTimestamps = a.timestampedCount

		if d := a.latest.Sub(a.earliest); d > 0 {
			res.LinesPerMinute = float64(a.total) / d.Minutes()
		} else if a.total > 0 {
			// All entries share (or share within rounding of) a single
			// instant; report a rate rather than dividing by zero.
			res.LinesPerMinute = float64(a.total)
		}
	}

	if a.topN > 0 {
		res.TopMessages = a.topMessages(a.topN)
	}

	return res
}

func copyLevelCounts(m map[parser.Level]int) map[parser.Level]int {
	out := make(map[parser.Level]int, len(m))
	for k, v := range m {
		out[k] = v
	}
	return out
}

func (a *Aggregator) topMessages(n int) []MessageCount {
	all := make([]MessageCount, 0, len(a.sigCounts))
	for _, mc := range a.sigCounts {
		all = append(all, *mc)
	}
	sort.Slice(all, func(i, j int) bool {
		if all[i].Count != all[j].Count {
			return all[i].Count > all[j].Count
		}
		// Stable, deterministic tie-break so output doesn't jitter between
		// runs over the same input.
		return all[i].Signature < all[j].Signature
	})
	if len(all) > n {
		all = all[:n]
	}
	return all
}
