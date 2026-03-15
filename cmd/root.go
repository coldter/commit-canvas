// cmd/root.go
package cmd

import (
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "github-activity",
	Short: "Write messages on your GitHub contribution graph",
	Long: `github-activity renders custom messages as pixel art on GitHub's contribution
graph by generating strategically backdated git commits.

By default, everything targets the rolling "last year" window — the same
view GitHub shows on your profile page. Use --year to target a specific
calendar year instead.

Quick start:
  github-activity preview "HELLO"                     Preview on rolling window
  github-activity preview "HI" --username myname      Preview overlaid on your activity
  github-activity preview "HI" --year 2025            Preview on a specific year
  github-activity generate "HI" --name "Me" --email "me@example.com"
  github-activity profile myname                      View anyone's contribution graph

The tool creates a local git repo with backdated commits. Push it to GitHub
and the contribution graph on your profile will display your message.`,
}

// Execute runs the root command.
func Execute() error {
	return rootCmd.Execute()
}

func init() {
	pf := rootCmd.PersistentFlags()

	// Target
	pf.Int("year", 0, "Target calendar year (0 = rolling last-year window, same as GitHub default)")
	pf.String("username", "", "GitHub username — enables auto-calibration and overlay preview")

	// Output
	pf.String("output", "./github-activity-repo", "Directory path for the generated git repo")
	pf.Bool("push", false, "Push to GitHub after generating (requires --remote)")
	pf.Bool("force", false, "Allow destructive operations like force-push")
	pf.String("remote", "", "GitHub remote URL (e.g. git@github.com:user/repo.git)")

	// Message rendering
	pf.String("align", "left", "Message alignment: left, center, right")
	pf.Int("padding", 1, "Column spacing between characters")
	pf.String("overflow", "truncate", "Long message handling: truncate, error, multi-year")
	pf.Int("start-week", 0, "Start column for the message (0 = auto from alignment)")

	// Commit control
	pf.String("name", "", "Git author name (required for generate)")
	pf.String("email", "", "Git author email (required for generate)")
	pf.String("contrast", "high", "Commit intensity relative to existing activity: high, medium, low")
	pf.Int("commits-per-day", 0, "Exact commits per active day (0 = auto-calibrate)")

	// Display
	pf.Bool("preview", true, "Show ASCII preview before generating commits")
}
