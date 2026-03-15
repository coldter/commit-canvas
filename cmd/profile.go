// cmd/profile.go
package cmd

import (
	"fmt"
	"sort"
	"time"

	"github.com/spf13/cobra"
	"github.com/user/github-activity/internal/github"
	"github.com/user/github-activity/internal/grid"
	"github.com/user/github-activity/internal/preview"
)

var profileCmd = &cobra.Command{
	Use:   "profile [username]",
	Short: "Fetch and display a GitHub user's current contribution graph",
	Long: `Fetch and display a GitHub user's current contribution graph.

By default, shows the "last year" rolling window (same as GitHub's profile page).
Use --year to show a specific calendar year instead.`,
	Args: cobra.ExactArgs(1),
	RunE: runProfile,
}

func init() {
	profileCmd.Flags().Bool("default", true, "Show the default rolling-window view (last 365 days)")
	rootCmd.AddCommand(profileCmd)
}

func runProfile(cmd *cobra.Command, args []string) error {
	username := args[0]
	yearFlag := cmd.Flags().Changed("year")
	useDefault, _ := cmd.Flags().GetBool("default")

	// If --year was explicitly set, use year mode instead of default
	if yearFlag {
		useDefault = false
	}

	var data []byte
	var err error

	if useDefault {
		fmt.Printf("Fetching contribution graph for %s (last year)...\n", username)
		data, err = github.FetchDefaultContributions(username)
	} else {
		year, _ := cmd.Flags().GetInt("year")
		fmt.Printf("Fetching contribution graph for %s (%d)...\n", username, year)
		data, err = github.FetchContributions(username, year)
	}
	if err != nil {
		return fmt.Errorf("fetching contributions: %w", err)
	}

	// Parse both levels (for display) and counts (for stats)
	levels := github.ParseContributionLevels(data)
	contributions, err := github.ParseContributionData(data)
	if err != nil {
		return fmt.Errorf("parsing contributions: %w", err)
	}

	// Find the date range from the parsed data
	var dates []string
	for date := range levels {
		dates = append(dates, date)
	}
	sort.Strings(dates)

	if len(dates) == 0 {
		return fmt.Errorf("no contribution data found for %s", username)
	}

	startDate, _ := time.Parse("2006-01-02", dates[0])
	// Align to Sunday (start of week)
	for startDate.Weekday() != time.Sunday {
		startDate = startDate.AddDate(0, 0, -1)
	}

	// Build intensity grid from levels
	var ig grid.IntensityGrid
	for col := 0; col < grid.GridColumns(); col++ {
		for row := 0; row < grid.GridRows(); row++ {
			date := startDate.AddDate(0, 0, col*7+row)
			dateStr := date.Format("2006-01-02")
			if level, ok := levels[dateStr]; ok {
				ig[row][col] = level
			}
		}
	}

	// Calculate stats
	totalDays := 0
	totalContribs := 0
	maxDay := 0
	for _, count := range contributions {
		if count > 0 {
			totalDays++
			totalContribs += count
		}
		if count > maxDay {
			maxDay = count
		}
	}

	endDate := startDate.AddDate(0, 0, 52*7+6)
	title := fmt.Sprintf("%s's contributions (%s to %s)",
		username, startDate.Format("Jan 2, 2006"), endDate.Format("Jan 2, 2006"))

	fmt.Print(preview.RenderIntensityWithHeader(ig, startDate, title, totalContribs))
	fmt.Printf("  Stats: %d active days, %d total contributions, max %d in a day\n\n", totalDays, totalContribs, maxDay)

	return nil
}
