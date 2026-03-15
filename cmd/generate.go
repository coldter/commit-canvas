// cmd/generate.go
package cmd

import (
	"fmt"
	"os"
	"time"

	"github.com/spf13/cobra"
	gitpkg "github.com/user/github-activity/internal/git"
	"github.com/user/github-activity/internal/github"
	"github.com/user/github-activity/internal/grid"
	"github.com/user/github-activity/internal/preview"
)

var generateCmd = &cobra.Command{
	Use:   "generate [message]",
	Short: "Generate backdated commits to render a message on the contribution graph",
	Long: `Create a local git repo filled with backdated commits that spell out your
message on GitHub's contribution graph.

Requires --name and --email for commit authorship. Use --username to
auto-calibrate commit intensity based on your existing GitHub activity.

Tip: Run "github-activity" with no arguments for an interactive guided mode
that walks you through all options step by step.

Examples:
  github-activity generate "HELLO" --name "User" --email "u@example.com"
  github-activity generate "HI" --name "User" --email "u@example.com" --username myname --align center
  github-activity generate "GO" --name "User" --email "u@example.com" --year 2024 --push --remote git@github.com:user/repo.git`,
	Args: cobra.ExactArgs(1),
	RunE: RunGenerate,
}

func init() {
	rootCmd.AddCommand(generateCmd)
}

// RunGenerate is the main logic for the generate command.
// It is exported so that other commands (e.g. update) can call it directly.
func RunGenerate(cmd *cobra.Command, args []string) error {
	message := args[0]
	year, _ := cmd.Flags().GetInt("year")
	output, _ := cmd.Flags().GetString("output")
	alignStr, _ := cmd.Flags().GetString("align")
	padding, _ := cmd.Flags().GetInt("padding")
	overflowStr, _ := cmd.Flags().GetString("overflow")
	showPreview, _ := cmd.Flags().GetBool("preview")
	username, _ := cmd.Flags().GetString("username")
	contrastStr, _ := cmd.Flags().GetString("contrast")
	commitsPerDay, _ := cmd.Flags().GetInt("commits-per-day")
	authorName, _ := cmd.Flags().GetString("name")
	authorEmail, _ := cmd.Flags().GetString("email")
	push, _ := cmd.Flags().GetBool("push")
	remote, _ := cmd.Flags().GetString("remote")

	align, err := grid.ParseAlignment(alignStr)
	if err != nil {
		return err
	}
	overflow, err := grid.ParseOverflow(overflowStr)
	if err != nil {
		return err
	}

	// Determine start date: rolling window (default) or calendar year
	today := time.Now().UTC().Truncate(24 * time.Hour)
	var startDate time.Time
	if year == 0 {
		startDate = grid.RollingStartDate()
	} else {
		startDate = grid.YearStartDate(year)
	}

	// Check output directory
	if gitpkg.HasState(output) {
		return fmt.Errorf("output directory %q already has a github-activity repo; use 'update' command instead", output)
	}
	if info, err := os.Stat(output); err == nil && info.IsDir() {
		entries, _ := os.ReadDir(output)
		if len(entries) > 0 {
			return fmt.Errorf("output directory %q already exists and is not empty; use a different path or clear it first", output)
		}
	}

	// Render message to grid
	g, err := grid.RenderMessage(message, grid.RenderOptions{
		Align:    align,
		Padding:  padding,
		Overflow: overflow,
	})
	if err != nil {
		return fmt.Errorf("rendering message: %w", err)
	}

	// Fetch user's existing activity if username provided
	var fetchedData []byte
	if username != "" {
		fmt.Printf("Fetching contribution data for %s...\n", username)
		var fetchErr error
		if year == 0 {
			fetchedData, fetchErr = github.FetchDefaultContributions(username)
		} else {
			fetchedData, fetchErr = github.FetchContributions(username, year)
		}
		if fetchErr != nil {
			fmt.Fprintf(os.Stderr, "Warning: could not fetch contributions: %v\n", fetchErr)
			fetchedData = nil
		}
	}

	// Show preview
	if showPreview {
		if fetchedData != nil {
			levels := github.ParseContributionLevels(fetchedData)
			var base grid.IntensityGrid
			for col := 0; col < grid.GridColumns(); col++ {
				for row := 0; row < grid.GridRows(); row++ {
					date := grid.CellToDate(startDate, col, row)
					dateStr := date.Format("2006-01-02")
					if level, ok := levels[dateStr]; ok {
						base[row][col] = level
					}
				}
			}
			after := preview.OverlayMessageOnGrid(base, g)
			conflicts := 0
			for row := 0; row < grid.GridRows(); row++ {
				for col := 0; col < grid.GridColumns(); col++ {
					if g[row][col] && base[row][col] > 0 {
						conflicts++
					}
				}
			}
			fmt.Print(preview.RenderOverlayPreview(base, after, startDate, message, conflicts))
		} else {
			fmt.Print(preview.RenderMessagePreview(g, startDate, message))
		}
	}

	// Auto-calibrate commit intensity
	if commitsPerDay == 0 {
		if fetchedData != nil {
			contributions, parseErr := github.ParseContributionData(fetchedData)
			if parseErr != nil {
				fmt.Fprintf(os.Stderr, "Warning: could not parse contributions: %v\n", parseErr)
				commitsPerDay = github.CalibrateCommitsPerDay(nil, contrastStr)
			} else {
				commitsPerDay = github.CalibrateCommitsPerDay(contributions, contrastStr)
				fmt.Printf("Auto-calibrated: %d commits per active day (contrast: %s)\n", commitsPerDay, contrastStr)
			}
		} else {
			commitsPerDay = github.CalibrateCommitsPerDay(nil, contrastStr)
		}
	}

	// Resolve author info
	if authorName == "" || authorEmail == "" {
		return fmt.Errorf("--name and --email are required (or set git config user.name and user.email)")
	}

	// Initialize repo
	fmt.Printf("Creating repository at %s...\n", output)
	if err := gitpkg.InitRepo(output); err != nil {
		return fmt.Errorf("initializing repo: %w", err)
	}

	// Generate commits — skip future dates
	activeCells := g.ActiveCells()
	commitCount := 0
	skipped := 0
	for _, cell := range activeCells {
		col, row := cell[0], cell[1]
		date := grid.CellToDate(startDate, col, row)

		// Skip future dates
		if date.After(today) {
			skipped++
			continue
		}
		// In year mode, skip dates outside the target year
		if year > 0 && !grid.DateInYear(date, year) {
			continue
		}

		for i := 0; i < commitsPerDay; i++ {
			commitDate := date.Add(time.Duration(i) * time.Minute)
			msg := fmt.Sprintf("activity: %s (%d/%d)", date.Format("2006-01-02"), i+1, commitsPerDay)
			if err := gitpkg.CreateBackdatedCommit(output, commitDate, authorName, authorEmail, msg); err != nil {
				return fmt.Errorf("creating commit for %s: %w", date.Format("2006-01-02"), err)
			}
			commitCount++
		}
	}

	if commitCount == 0 {
		// Clean up the empty repo
		os.RemoveAll(output)
		return fmt.Errorf("no commits generated — all %d active cells fall after today's date; try --year with a past year or use --align to shift the message", len(activeCells))
	}

	// Rename branch to main after first commit
	if err := gitpkg.RenameBranch(output, "main"); err != nil {
		fmt.Fprintf(os.Stderr, "Warning: could not rename branch to main: %v\n", err)
	}

	// Save state
	if err := gitpkg.SaveState(output, gitpkg.State{
		Message:       message,
		Year:          year,
		CommitsPerDay: commitsPerDay,
		Align:         alignStr,
		Version:       "1.0.0",
	}); err != nil {
		fmt.Fprintf(os.Stderr, "Warning: could not save state: %v\n", err)
	}

	fmt.Printf("Done! Generated %d commits in %s\n", commitCount, output)
	if skipped > 0 {
		fmt.Printf("Skipped %d cells that fall after today's date\n", skipped)
	}

	// Push if requested
	if push {
		if remote == "" {
			return fmt.Errorf("--remote is required when using --push")
		}
		fmt.Printf("Pushing to %s...\n", remote)
		if err := gitpkg.AddRemote(output, remote); err != nil {
			return fmt.Errorf("adding remote: %w", err)
		}
		if err := gitpkg.Push(output, false); err != nil {
			return fmt.Errorf("pushing: %w", err)
		}
		fmt.Println("Pushed successfully!")
	}

	return nil
}
