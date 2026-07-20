package cmd

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/spf13/cobra"

	"github.com/Mahrat22/logsift/internal/colorize"
	"github.com/Mahrat22/logsift/internal/parser"
	"github.com/Mahrat22/logsift/internal/stats"
)

type statsFlags struct {
	topN   int
	format string
	levels []string
	since  string
	until  string
	match  string
}

var statsFlagValues statsFlags

var statsCmd = &cobra.Command{
	Use:   "stats [file...]",
	Short: "Summarize a log file: level counts, time range, top messages, and rate",
	Long: `Stats reads one or more log files (or stdin, if no files are given) and
prints a summary: how many lines were seen at each severity, the time range
the log covers, the most frequent message signatures (with numbers, UUIDs,
and other volatile detail folded away so repeated errors group together),
and the overall lines-per-minute throughput.

The same --level/--since/--until/--match filters as "logsift filter" can be
used here to scope the summary to a subset of the log first.`,
	Example: `  # Full summary
  logsift stats app.log

  # Summary of just the errors in a time window
  logsift stats --level error --since "2024-01-02 00:00:00" app.log

  # Top 5 message signatures instead of the default 10
  logsift stats --top 5 app.log`,
	RunE: runStats,
}

func init() {
	statsCmd.Flags().IntVarP(&statsFlagValues.topN, "top", "n", 10,
		"how many top message signatures to show")
	statsCmd.Flags().StringVarP(&statsFlagValues.format, "format", "f", formatAuto,
		"input format: auto, plain, or json")
	statsCmd.Flags().StringSliceVarP(&statsFlagValues.levels, "level", "l", nil,
		"only summarize these levels, comma-separated (debug,info,warn,error,fatal)")
	statsCmd.Flags().StringVar(&statsFlagValues.since, "since", "",
		`only summarize entries at or after this time (e.g. "2024-01-02 15:04:05")`)
	statsCmd.Flags().StringVar(&statsFlagValues.until, "until", "",
		`only summarize entries at or before this time (e.g. "2024-01-02 15:04:05")`)
	statsCmd.Flags().StringVarP(&statsFlagValues.match, "match", "m", "",
		"only summarize entries whose message matches this regular expression")

	rootCmd.AddCommand(statsCmd)
}

func runStats(cmd *cobra.Command, args []string) error {
	ff := filterFlags{
		levels: statsFlagValues.levels,
		since:  statsFlagValues.since,
		until:  statsFlagValues.until,
		match:  statsFlagValues.match,
		format: statsFlagValues.format,
	}
	opts, format, err := buildFilterOptions(ff)
	if err != nil {
		return err
	}

	in, err := openInputs(args)
	if err != nil {
		return err
	}
	defer func() { _ = in.Close() }()

	agg := stats.New(statsFlagValues.topN)
	totalLines := 0
	err = parser.EachAs(in, format, func(_ int, e parser.Entry) error {
		totalLines++
		if opts.Match(e) {
			agg.Add(e)
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("reading input: %w", err)
	}

	result := agg.Result()
	color := newColorizer()
	out := bufio.NewWriter(colorize.Writer(os.Stdout))

	if err := printStats(out, result, totalLines, color); err != nil {
		return err
	}
	return out.Flush()
}

// errWriter accumulates the first write error encountered so a long run of
// Fprintf/Fprintln calls doesn't need an individual error check after each
// one; every write becomes a no-op once an error has occurred.
type errWriter struct {
	w   io.Writer
	err error
}

func (e *errWriter) printf(format string, args ...interface{}) {
	if e.err != nil {
		return
	}
	_, e.err = fmt.Fprintf(e.w, format, args...)
}

func (e *errWriter) println(args ...interface{}) {
	if e.err != nil {
		return
	}
	_, e.err = fmt.Fprintln(e.w, args...)
}

func printStats(out io.Writer, r stats.Result, totalLines int, c *colorize.Colorizer) error {
	ew := &errWriter{w: out}

	ew.println(c.Bold("Log summary"))
	ew.printf("  Lines read:      %d\n", totalLines)
	ew.printf("  Lines matched:   %d\n", r.TotalLines)

	ew.println()
	ew.println(c.Bold("Counts by level"))
	for _, lvl := range []parser.Level{
		parser.LevelFatal, parser.LevelError, parser.LevelWarn, parser.LevelInfo, parser.LevelDebug, parser.LevelUnknown,
	} {
		if n, ok := r.LevelCounts[lvl]; ok && n > 0 {
			tag := fmt.Sprintf("%-9s", string(lvl))
			ew.printf("  %s %d\n", c.Level(lvl, tag), n)
		}
	}

	ew.println()
	ew.println(c.Bold("Time range"))
	if r.HasTimeRange {
		ew.printf("  Earliest:        %s\n", r.Earliest.Format(time.RFC3339))
		ew.printf("  Latest:          %s\n", r.Latest.Format(time.RFC3339))
		ew.printf("  Span:            %s\n", r.Latest.Sub(r.Earliest))
		ew.printf("  Lines/minute:    %.2f\n", r.LinesPerMinute)
	} else {
		ew.println("  (no parsable timestamps found)")
	}

	if len(r.TopMessages) > 0 {
		ew.println()
		ew.println(c.Bold(fmt.Sprintf("Top %d message signatures", len(r.TopMessages))))
		for i, mc := range r.TopMessages {
			msg := mc.Example
			if len(msg) > 100 {
				msg = msg[:97] + "..."
			}
			ew.printf("  %2d. (%dx) %s\n", i+1, mc.Count, msg)
		}
	}

	return ew.err
}
