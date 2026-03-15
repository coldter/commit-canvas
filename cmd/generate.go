// cmd/generate.go
package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	gitpkg "github.com/coldter/commit-canvas/internal/git"
	"github.com/coldter/commit-canvas/internal/github"
	"github.com/coldter/commit-canvas/internal/grid"
	"github.com/coldter/commit-canvas/internal/preview"
	"github.com/spf13/cobra"
)

var generateCmd = &cobra.Command{
	Use:   "generate [message]",
	Short: "Generate backdated commits to render a message on the contribution graph",
	Long: `Create a local git repo filled with backdated commits that spell out your
message on GitHub's contribution graph.

Requires --name and --email for commit authorship. Use --username to
auto-calibrate commit intensity based on your existing GitHub activity.

Tip: Run "commit-canvas" with no arguments for an interactive guided mode
that walks you through all options step by step.

Examples:
  commit-canvas generate "HELLO" --name "User" --email "u@example.com"
  commit-canvas generate "HI" --name "User" --email "u@example.com" --username myname --align center
  commit-canvas generate "GO" --name "User" --email "u@example.com" --year 2024 --push --remote git@github.com:user/repo.git`,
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

	// Validate year on CLI path (TUI already validates 2000-2100)
	if year != 0 && (year < 2000 || year > 2100) {
		return fmt.Errorf("--year must be between 2000 and 2100 (got %d), or 0 for rolling window", year)
	}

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

	// Resolve output path and check safety
	absOutput, _ := filepath.Abs(output)
	if err := validateOutputPath(output); err != nil {
		return err
	}

	// Warn if running inside an existing git repo
	cwd, _ := os.Getwd()
	if gitpkg.IsInsideWorkTree(cwd) {
		fmt.Fprintf(os.Stderr, "Note: You are inside a git repo. Commits will be in a separate repo at %s\n", absOutput)
	}

	// Check output directory conflicts
	if gitpkg.HasExistingGitRepo(output) {
		return fmt.Errorf("output directory %q already contains a git repo; use a different path to avoid corruption", output)
	}
	if gitpkg.HasState(output) {
		return fmt.Errorf("output directory %q already has a commit-canvas repo; use 'update' command instead", output)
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

	// Build commit list — skip future dates and out-of-year dates
	activeCells := g.ActiveCells()
	var commits []gitpkg.CommitRequest
	skipped := 0
	for _, cell := range activeCells {
		col, row := cell[0], cell[1]
		date := grid.CellToDate(startDate, col, row)

		if date.After(today) {
			skipped++
			continue
		}
		if year > 0 && !grid.DateInYear(date, year) {
			continue
		}

		for i := 0; i < commitsPerDay; i++ {
			commitDate := date.Add(time.Duration(i) * time.Minute)
			commits = append(commits, gitpkg.CommitRequest{
				Date:    commitDate,
				Name:    authorName,
				Email:   authorEmail,
				Message: fmt.Sprintf("activity: %s (%d/%d)", date.Format("2006-01-02"), i+1, commitsPerDay),
			})
		}
	}

	if len(commits) == 0 {
		return fmt.Errorf("no commits to generate — all %d active cells fall after today's date; try --year with a past year or use --align to shift the message", len(activeCells))
	}

	fmt.Printf("Generating %d commits (%d cells × %d commits/day)...\n", len(commits), len(commits)/commitsPerDay, commitsPerDay)

	// Initialize repo
	if err := gitpkg.InitRepo(output); err != nil {
		return fmt.Errorf("initializing repo: %w", err)
	}

	// Create all commits using fast plumbing commands
	lastPercent := -1
	err = gitpkg.CreateCommitChain(output, commits, func(current, total int) {
		pct := current * 100 / total
		if pct/5 > lastPercent/5 {
			lastPercent = pct
			fmt.Printf("\r  Progress: %d/%d commits (%d%%)", current, total, pct)
		}
	})
	if err != nil {
		// Clean up on failure
		_ = os.RemoveAll(output)
		return fmt.Errorf("generating commits: %w", err)
	}
	fmt.Printf("\r  Progress: %d/%d commits (100%%)\n", len(commits), len(commits))

	// Save state and commit it into the repo
	if err := gitpkg.SaveState(output, gitpkg.State{
		Message:       message,
		Year:          year,
		CommitsPerDay: commitsPerDay,
		Align:         alignStr,
		Version:       "1.0.0",
	}); err != nil {
		fmt.Fprintf(os.Stderr, "Warning: could not save state: %v\n", err)
	}

	fmt.Printf("Done! Generated %d commits in %s\n", len(commits), output)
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
