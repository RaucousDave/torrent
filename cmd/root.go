// Package cmd defines the command-line interface for go-load-test.
package cmd

import (
	"os"

	"github.com/spf13/cobra"
)

// rootCmd is the top-level command for the load-testing CLI.
var rootCmd = &cobra.Command{
	Use:   "torrent",
	Short: "Run concurrent HTTP load tests against an API endpoint",
	Long: `torrent is a small HTTP load-testing CLI. It sends concurrent
GET or POST requests, reports latency, time to first byte, response size,
and success/failure counts, and can write the results as JSON.`,
}

// Execute runs the root command and exits with a non-zero status when Cobra
// reports a command-line error.
func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	// Root-level flags are reserved for options shared by all subcommands.
}
