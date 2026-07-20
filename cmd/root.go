// Package cmd wires the internal/parser, internal/filter, internal/stats,
// and internal/watch packages up to a Cobra-based CLI. It is intentionally
// thin: all business logic lives in the internal/ packages so it can be
// unit tested without going through Cobra or touching stdout at all.
package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

// version is set at build time via -ldflags "-X github.com/Mahrat22/logsift/cmd.version=...".
// It defaults to "dev" for local `go build`/`go run` invocations.
var version = "dev"

// global holds flags shared by every subcommand.
type globalFlags struct {
	noColor    bool
	forceColor bool
}

var flags globalFlags

// rootCmd is the entry point Cobra command; subcommands register themselves
// onto it via init() in their own files.
var rootCmd = &cobra.Command{
	Use:   "logsift",
	Short: "A fast command-line log analysis tool",
	Long: `logsift streams plain-text and JSON-lines log files (or stdin) and lets you
filter, search, and summarize them without loading the whole file into memory.

It auto-detects, per line, whether a log is plain text or JSON, so you can
point it at mixed or messy real-world log files.`,
	SilenceUsage:  true,
	SilenceErrors: true,
	Version:       version,
}

func init() {
	rootCmd.PersistentFlags().BoolVar(&flags.noColor, "no-color", false, "disable colorized output")
	rootCmd.PersistentFlags().BoolVar(&flags.forceColor, "color", false, "force colorized output even when stdout isn't a terminal")
}

// Execute runs the root command. It's called by main.main and returns the
// process exit code the caller should use.
func Execute() int {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "logsift: error:", err)
		return 1
	}
	return 0
}
