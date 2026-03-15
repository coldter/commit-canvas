// cmd/preview.go
package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/user/github-activity/internal/github"
	"github.com/user/github-activity/internal/grid"
	"github.com/user/github-activity/internal/preview"
)

var previewCmd = &cobra.Command{
	Use:   "preview [message]",
	Short: "Preview how a message will look on the contribution graph",
	Long: `Preview how a message will look on the contribution graph without generating commits.

Use --username to see how the message will look overlaid on your existing activity.`,
	Args: cobra.ExactArgs(1),
	RunE: runPreview,
}

func init() {
	rootCmd.AddCommand(previewCmd)
}

func runPreview(cmd *cobra.Command, args []string) error {
	message := args[0]
	year, _ := cmd.Flags().GetInt("year")
	alignStr, _ := cmd.Flags().GetString("align")
	padding, _ := cmd.Flags().GetInt("padding")
	overflowStr, _ := cmd.Flags().GetString("overflow")
	username, _ := cmd.Flags().GetString("username")

	align, err := grid.ParseAlignment(alignStr)
	if err != nil {
		return err
	}
	overflow, err := grid.ParseOverflow(overflowStr)
	if err != nil {
		return err
	}

	g, err := grid.RenderMessage(message, grid.RenderOptions{
		Align:    align,
		Padding:  padding,
		Overflow: overflow,
	})
	if err != nil {
		return fmt.Errorf("rendering message: %w", err)
	}

	// If username provided, show overlay on existing activity
	if username != "" {
		fmt.Printf("Fetching contribution data for %s...\n", username)
		data, fetchErr := github.FetchContributions(username, year)
		if fetchErr != nil {
			fmt.Fprintf(os.Stderr, "Warning: could not fetch contributions: %v\nShowing plain preview.\n", fetchErr)
			fmt.Print(preview.RenderASCIIWithHeader(g, message, year))
			return nil
		}

		levels := github.ParseContributionLevels(data)
		yearStart := grid.YearStartDate(year)

		// Build intensity grid from existing activity
		var base grid.IntensityGrid
		for col := 0; col < grid.GridColumns(); col++ {
			for row := 0; row < grid.GridRows(); row++ {
				date := grid.CellToDate(yearStart, col, row)
				dateStr := date.Format("2006-01-02")
				if level, ok := levels[dateStr]; ok {
					base[row][col] = level
				}
			}
		}

		// Count conflicts
		conflicts := 0
		for row := 0; row < grid.GridRows(); row++ {
			for col := 0; col < grid.GridColumns(); col++ {
				if g[row][col] && base[row][col] > 0 {
					conflicts++
				}
			}
		}

		after := preview.OverlayMessageOnGrid(base, g)
		fmt.Print(preview.RenderOverlayPreview(base, after, yearStart, message, conflicts))
		return nil
	}

	fmt.Print(preview.RenderASCIIWithHeader(g, message, year))
	return nil
}
