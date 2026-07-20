package cmd

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/spf13/cobra"

	"github.com/Mahrat22/logsift/internal/colorize"
	"github.com/Mahrat22/logsift/internal/parser"
	"github.com/Mahrat22/logsift/internal/watch"
)

type tailFlags struct {
	levels   []string
	match    string
	format   string
	lines    int
	interval time.Duration
	maxLines int
	forDur   time.Duration
}

var tailFlagValues tailFlags

var tailCmd = &cobra.Command{
	Use:   "tail <file>",
	Short: "Follow a log file like `tail -f`, applying filters live",
	Long: `Tail follows a single log file, printing new lines as they're appended,
the same way "tail -f" does, but with the same --level/--match filtering
available on "logsift filter".

It detects the file being truncated or replaced (as log rotation tools do)
and resumes reading from the start of the new content automatically.

Tail runs until interrupted (Ctrl+C), unless --for or --max-lines is given.`,
	Args: cobra.ExactArgs(1),
	Example: `  # Follow a file, only showing errors
  logsift tail --level error app.log

  # Follow for 30 seconds then exit (useful in scripts/demos)
  logsift tail --for 30s app.log

  # Stop automatically after 20 matching lines
  logsift tail --max-lines 20 app.log`,
	RunE: runTail,
}

func init() {
	tailCmd.Flags().StringSliceVarP(&tailFlagValues.levels, "level", "l", nil,
		"only show these levels, comma-separated (debug,info,warn,error,fatal)")
	tailCmd.Flags().StringVarP(&tailFlagValues.match, "match", "m", "",
		"only show entries whose message matches this regular expression")
	tailCmd.Flags().StringVarP(&tailFlagValues.format, "format", "f", formatAuto,
		"input format: auto, plain, or json")
	tailCmd.Flags().IntVarP(&tailFlagValues.lines, "lines", "n", 10,
		"number of existing trailing lines to show before following new ones (0 to start at end of file)")
	tailCmd.Flags().DurationVar(&tailFlagValues.interval, "interval", 500*time.Millisecond,
		"how often to poll the file for new content")
	tailCmd.Flags().IntVar(&tailFlagValues.maxLines, "max-lines", 0,
		"stop automatically after this many matching lines (0 = unlimited)")
	tailCmd.Flags().DurationVar(&tailFlagValues.forDur, "for", 0,
		`stop automatically after this duration (e.g. "30s"), 0 = unlimited`)

	rootCmd.AddCommand(tailCmd)
}

func runTail(cmd *cobra.Command, args []string) error {
	path := args[0]
	if _, err := os.Stat(path); err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("log file not found: %s", path)
		}
		return fmt.Errorf("cannot open %s: %w", path, err)
	}

	ff := filterFlags{
		levels: tailFlagValues.levels,
		match:  tailFlagValues.match,
		format: tailFlagValues.format,
	}
	opts, format, err := buildFilterOptions(ff)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Ctrl+C (and SIGTERM) should stop following cleanly rather than
	// leaving the terminal in a colored/partial state.
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(sigCh)
	go func() {
		select {
		case <-sigCh:
			cancel()
		case <-ctx.Done():
		}
	}()

	if tailFlagValues.forDur > 0 {
		var timerCancel context.CancelFunc
		ctx, timerCancel = context.WithTimeout(ctx, tailFlagValues.forDur)
		defer timerCancel()
	}

	color := newColorizer()
	out := bufio.NewWriter(colorize.Writer(os.Stdout))

	matched := 0
	stopErr := errors.New("max lines reached")

	err = watch.Follow(ctx, path, watch.Options{
		PollInterval: tailFlagValues.interval,
		InitialLines: tailFlagValues.lines,
	}, func(line string) error {
		e := parser.ParseLineAs(line, format)
		if !opts.Match(e) {
			return nil
		}
		if _, err := fmt.Fprintln(out, formatEntry(e, color)); err != nil {
			return err
		}
		if err := out.Flush(); err != nil {
			return err
		}
		matched++
		if tailFlagValues.maxLines > 0 && matched >= tailFlagValues.maxLines {
			return stopErr
		}
		return nil
	})

	if flushErr := out.Flush(); flushErr != nil && err == nil {
		err = flushErr
	}

	if err != nil && !errors.Is(err, stopErr) {
		return fmt.Errorf("tailing %s: %w", path, err)
	}
	return nil
}
