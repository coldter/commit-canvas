// internal/preview/ascii.go
package preview

import (
	"fmt"
	"strings"
	"time"

	"github.com/user/github-activity/internal/grid"
)

// Intensity characters from empty to full, using double-width for better resolution.
var intensityChars = [5]string{"  ", "░░", "▒▒", "▓▓", "██"}

// Single-width characters for compact view.
var intensityCharsSingle = [5]string{" ", "░", "▒", "▓", "█"}

// RenderASCII renders a grid as an ASCII art string for terminal display.
func RenderASCII(g grid.Grid) string {
	var sb strings.Builder
	for row := 0; row < grid.GridRows(); row++ {
		for col := 0; col < grid.GridColumns(); col++ {
			if g[row][col] {
				sb.WriteString(intensityCharsSingle[4])
			} else {
				sb.WriteString(intensityCharsSingle[0])
			}
		}
		sb.WriteString("\n")
	}
	return sb.String()
}

// RenderASCIIWithHeader renders the grid with a header showing the message.
func RenderASCIIWithHeader(g grid.Grid, message string, year int) string {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("\n  Preview: %q on %d contribution graph\n\n", message, year))
	sb.WriteString(RenderASCII(g))
	sb.WriteString("\n")
	return sb.String()
}

// RenderIntensity renders an IntensityGrid with 4 shade levels + month headers.
func RenderIntensity(g grid.IntensityGrid, startDate time.Time) string {
	var sb strings.Builder

	// Month header row
	sb.WriteString("      ")
	currentMonth := time.Month(0)
	for col := 0; col < grid.GridColumns(); col++ {
		date := startDate.AddDate(0, 0, col*7)
		if date.Month() != currentMonth {
			currentMonth = date.Month()
			name := date.Format("Jan")
			sb.WriteString(name)
			// Pad to align with double-width columns
			remaining := 2 - len(name)%2
			if remaining > 0 && remaining < 2 {
				sb.WriteString(" ")
			}
		} else {
			sb.WriteString("  ")
		}
	}
	sb.WriteString("\n")

	// Day labels for rows
	dayLabels := [7]string{"Sun ", "Mon ", "Tue ", "Wed ", "Thu ", "Fri ", "Sat "}

	for row := 0; row < grid.GridRows(); row++ {
		// Only show Mon, Wed, Fri labels (like GitHub)
		if row == 1 || row == 3 || row == 5 {
			sb.WriteString(dayLabels[row])
		} else {
			sb.WriteString("    ")
		}

		for col := 0; col < grid.GridColumns(); col++ {
			level := g[row][col]
			if level < 0 {
				level = 0
			}
			if level > 4 {
				level = 4
			}
			sb.WriteString(intensityChars[level])
		}
		sb.WriteString("\n")
	}

	// Legend
	sb.WriteString("\n      Less ")
	for i := 0; i <= 4; i++ {
		sb.WriteString(intensityChars[i])
	}
	sb.WriteString(" More\n")

	return sb.String()
}

// RenderIntensityWithHeader renders an intensity grid with a descriptive header.
func RenderIntensityWithHeader(g grid.IntensityGrid, startDate time.Time, title string, totalContribs int) string {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("\n  %s\n\n", title))
	if totalContribs > 0 {
		sb.WriteString(fmt.Sprintf("  %d contributions\n\n", totalContribs))
	}
	sb.WriteString(RenderIntensity(g, startDate))
	sb.WriteString("\n")
	return sb.String()
}

// OverlayMessageOnGrid combines an existing IntensityGrid (user's activity) with
// a message Grid (the text to write). Message pixels are set to max intensity (4).
// Returns the combined grid showing what the profile will look like after commits.
func OverlayMessageOnGrid(base grid.IntensityGrid, message grid.Grid) grid.IntensityGrid {
	result := base
	for row := 0; row < grid.GridRows(); row++ {
		for col := 0; col < grid.GridColumns(); col++ {
			if message[row][col] {
				result[row][col] = 4
			}
		}
	}
	return result
}

// RenderOverlayPreview shows a side-by-side or stacked before/after comparison.
func RenderOverlayPreview(before, after grid.IntensityGrid, startDate time.Time, message string, conflicts int) string {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("\n  Message: %q\n\n", message))

	sb.WriteString("  Current activity:\n")
	sb.WriteString(RenderIntensity(before, startDate))

	sb.WriteString("\n  After adding message:\n")
	sb.WriteString(RenderIntensity(after, startDate))

	if conflicts > 0 {
		sb.WriteString(fmt.Sprintf("\n  Note: %d message pixels overlap with existing activity\n", conflicts))
	}
	sb.WriteString("\n")
	return sb.String()
}
