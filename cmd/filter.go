package cmd

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/Mahrat22/logsift/internal/colorize"
	"github.com/Mahrat22/logsift/internal/filter"
	"github.com/Mahrat22/logsift/internal/parser"
)

type filterFlags struct {
	levels []string
	since  string
	until  string
	match  string
	format string
	invert bool
	count  bool
}

var filterFlagValues filterFlags

var filterCmd = &cobra.Command{
	Use:   "filter [file...]",
	Short: "Filter log lines by level, time range, and/or message pattern",
	Long: `Filter reads one or more log files (or stdin, if no files are given) and
prints only the lines matching the requested criteria.

Both plain-text and JSON-lines logs are supported; the format is
auto-detected per line unless --format forces one.`,
	Example: `  # Only errors and warnings
  logsift filter --level error,warn app.log

  # Errors mentioning "timeout" in the last hour
  logsift filter --level error --match timeout --since "$(date -d '1 hour ago' +%F' '%T)" app.log

  # Compose with pipes
  cat app.log | logsift filter --level error --no-color`,
	RunE: runFilter,
}

func init() {
	filterCmd.Flags().StringSliceVarP(&filterFlagValues.levels, "level", "l", nil,
		"only show these levels, comma-separated (debug,info,warn,error,fatal)")
	filterCmd.Flags().StringVar(&filterFlagValues.since, "since", "",
		`only show entries at or after this time (e.g. "2024-01-02 15:04:05")`)
	filterCmd.Flags().StringVar(&filterFlagValues.until, "until", "",
		`only show entries at or before this time (e.g. "2024-01-02 15:04:05")`)
	filterCmd.Flags().StringVarP(&filterFlagValues.match, "match", "m", "",
		"only show entries whose message matches this regular expression")
	filterCmd.Flags().StringVarP(&filterFlagValues.format, "format", "f", formatAuto,
		"input format: auto, plain, or json")
	filterCmd.Flags().BoolVarP(&filterFlagValues.invert, "invert", "v", false,
		"show entries that do NOT match (like grep -v)")
	filterCmd.Flags().BoolVarP(&filterFlagValues.count, "count", "c", false,
		"print only the number of matching lines")

	rootCmd.AddCommand(filterCmd)
}

func runFilter(cmd *cobra.Command, args []string) error {
	opts, format, err := buildFilterOptions(filterFlagValues)
	if err != nil {
		return err
	}

	in, err := openInputs(args)
	if err != nil {
		return err
	}
	defer func() { _ = in.Close() }()

	color := newColorizer()
	out := bufio.NewWriter(colorize.Writer(os.Stdout))

	matched := 0
	err = parser.EachAs(in, format, func(_ int, e parser.Entry) error {
		isMatch := opts.Match(e)
		if filterFlagValues.invert {
			isMatch = !isMatch
		}
		if !isMatch {
			return nil
		}
		matched++
		if !filterFlagValues.count {
			if _, err := fmt.Fprintln(out, formatEntry(e, color)); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("reading input: %w", err)
	}

	if filterFlagValues.count {
		if _, err := fmt.Fprintln(out, matched); err != nil {
			return err
		}
	}

	return out.Flush()
}

// buildFilterOptions validates and converts the raw filter flags into
// filter.Options plus the requested parser.Format, returning a clear error
// for any invalid input.
func buildFilterOptions(f filterFlags) (filter.Options, parser.Format, error) {
	var levels []string
	for _, raw := range f.levels {
		for _, l := range strings.Split(raw, ",") {
			l = strings.TrimSpace(l)
			if l != "" {
				levels = append(levels, l)
			}
		}
	}

	var sincePtr, untilPtr *time.Time
	if f.since != "" {
		t, err := parseTimeFlag("since", f.since)
		if err != nil {
			return filter.Options{}, "", err
		}
		sincePtr = &t
	}
	if f.until != "" {
		t, err := parseTimeFlag("until", f.until)
		if err != nil {
			return filter.Options{}, "", err
		}
		untilPtr = &t
	}

	format, err := parseFormatFlag(f.format)
	if err != nil {
		return filter.Options{}, "", err
	}

	opts, err := filter.New(levels, sincePtr, untilPtr, f.match)
	if err != nil {
		return filter.Options{}, "", err
	}

	return opts, format, nil
}
