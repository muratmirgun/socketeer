package commands

import (
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "socketeer",
	Short: "socketeer - API documentation and playground generator",
	Long:  `socketeer is a modern API documentation and playground generator for REST and WebSocket APIs in Go.`,
	Example: `  socketeer init
  socketeer generate --src ./api --out ./docs
  socketeer serve --port 8080
  socketeer validate --src ./api
  socketeer fmt --src ./api --write
  socketeer config --show
  socketeer version`,
}

func init() {
	// Add global error reporting flags
	AddGlobalErrorFlags(rootCmd)
}

// Execute runs the root command.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		reporter := NewErrorReporter()
		reporter.Error(err.Error())
		reporter.ExitIfErrors()
	}
}
