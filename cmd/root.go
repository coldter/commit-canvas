// cmd/root.go
package cmd

import (
	"time"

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

func init() {
	pf := rootCmd.PersistentFlags()
	pf.Int("year", time.Now().Year(), "Target year for the contribution graph")
	pf.String("output", "./github-activity-repo", "Path for the generated git repo")
	pf.Bool("push", false, "Auto-push to GitHub after generating")
	pf.Bool("force", false, "Allow force-push (for update/clear)")
	pf.String("remote", "", "GitHub remote URL")
	pf.String("overflow", "truncate", "Overflow mode: truncate, error, multi-year")
	pf.Bool("preview", true, "Show ASCII preview before generating")
	pf.String("email", "", "Commit author email")
	pf.String("name", "", "Commit author name")
	pf.String("username", "", "GitHub username for auto-calibration")
	pf.String("align", "left", "Message alignment: left, center, right")
	pf.Int("padding", 1, "Column spacing between characters")
	pf.Int("start-week", 0, "Manual start week column (0=auto)")
	pf.String("contrast", "high", "Commit intensity: high, medium, low")
	pf.Int("commits-per-day", 0, "Manual override for commits per active day (0=auto)")
}
