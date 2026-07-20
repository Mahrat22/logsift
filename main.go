// Command logsift is a fast command-line log analysis tool: it filters,
// searches, and summarizes plain-text and JSON-lines log files.
package main

import (
	"os"

	"github.com/Mahrat22/logsift/cmd"
)

func main() {
	os.Exit(cmd.Execute())
}
