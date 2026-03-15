// cmd/root.go
package cmd

import (
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "github-activity",
	Short: "Write messages on your GitHub contribution graph",
	Long:  "A CLI tool that generates backdated git commits to render custom messages as pixel art on GitHub's contribution graph.",
}

// Execute runs the root command.
func Execute() error {
	return rootCmd.Execute()
}
