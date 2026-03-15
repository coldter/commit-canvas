// cmd/profile.go
package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/user/github-activity/internal/github"
	"github.com/user/github-activity/internal/grid"
	"github.com/user/github-activity/internal/preview"
)

var profileCmd = &cobra.Command{
	Use:   "profile [username]",
	Short: "Fetch and display a GitHub user's current contribution graph",
	Args:  cobra.ExactArgs(1),
	RunE:  runProfile,
}

func init() {
	rootCmd.AddCommand(profileCmd)
}

func runProfile(cmd *cobra.Command, args []string) error {
	username := args[0]
	year, _ := cmd.Flags().GetInt("year")

	fmt.Printf("Fetching contribution graph for %s (%d)...\n", username, year)

	data, err := github.FetchContributions(username, year)
	if err != nil {
		return fmt.Errorf("fetching contributions: %w", err)
	}

	contributions, err := github.ParseContributionData(data)
	if err != nil {
		return fmt.Errorf("parsing contributions: %w", err)
	}

	yearStart := grid.YearStartDate(year)
	var g grid.Grid
	for col := 0; col < grid.GridColumns(); col++ {
		for row := 0; row < grid.GridRows(); row++ {
			date := grid.CellToDate(yearStart, col, row)
			dateStr := date.Format("2006-01-02")
			if count, ok := contributions[dateStr]; ok && count > 0 {
				g[row][col] = true
			}
		}
	}

	fmt.Print(preview.RenderASCIIWithHeader(g, fmt.Sprintf("%s's activity", username), year))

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
	fmt.Printf("Stats: %d active days, %d total contributions, max %d in a day\n",
		totalDays, totalContribs, maxDay)

	return nil
}
