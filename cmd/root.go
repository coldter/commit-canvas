// cmd/root.go
package cmd

import (
	"fmt"
	"os"

	"github.com/coldter/commit-canvas/internal/tui"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "commit-canvas",
	Short: "Write messages on your GitHub contribution graph",
	Long: `commit-canvas renders custom messages as pixel art on GitHub's contribution
graph by generating strategically backdated git commits.

By default, everything targets the rolling "last year" window — the same
view GitHub shows on your profile page. Use --year to target a specific
calendar year instead.

Quick start:
  commit-canvas                                     Launch interactive mode
  commit-canvas preview "HELLO"                     Preview on rolling window
  commit-canvas preview "HI" --username myname      Preview overlaid on your activity
  commit-canvas generate "HI" --name "Me" --email "me@example.com"
  commit-canvas profile myname                      View anyone's contribution graph

Run with no arguments to start the interactive TUI mode.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		config, err := tui.Run()
		if err != nil {
			return err
		}
		if !config.Confirmed {
			return nil
		}

		// Set flags from TUI config so RunGenerate picks them up.
		// These flags are defined by us, so Set cannot fail.
		_ = cmd.Flags().Set("name", config.AuthorName)
		_ = cmd.Flags().Set("email", config.AuthorEmail)
		_ = cmd.Flags().Set("year", fmt.Sprintf("%d", config.Year))
		_ = cmd.Flags().Set("align", config.Align)
		_ = cmd.Flags().Set("padding", fmt.Sprintf("%d", config.Padding))
		_ = cmd.Flags().Set("overflow", config.Overflow)
		_ = cmd.Flags().Set("output", config.Output)
		_ = cmd.Flags().Set("contrast", config.Contrast)
		_ = cmd.Flags().Set("preview", "false") // already previewed in TUI
		if config.Username != "" {
			_ = cmd.Flags().Set("username", config.Username)
		}

		fmt.Fprintf(os.Stderr, "\nGenerating commits...\n")
		return RunGenerate(cmd, []string{config.Message})
	},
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
	pf.String("output", "./commit-canvas-repo", "Directory path for the generated git repo")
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
