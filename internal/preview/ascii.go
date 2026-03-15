// internal/preview/ascii.go
package preview

import (
	"fmt"
	"strings"
	"time"

	"github.com/user/github-activity/internal/grid"
)

const (
	colWidth   = 2  // each grid column is 2 characters wide
	labelWidth = 4  // "Mon " day label width
)

// Intensity characters: level 0 uses a dot to maintain grid shape.
var intensityChars = [5]string{"··", "░░", "▒▒", "▓▓", "██"}

// RenderASCII renders a boolean grid for message previews.
func RenderASCII(g grid.Grid) string {
	var sb strings.Builder
	for row := 0; row < grid.GridRows(); row++ {
		for col := 0; col < grid.GridColumns(); col++ {
			if g[row][col] {
				sb.WriteString("█")
			} else {
				sb.WriteString(" ")
			}
		}
		sb.WriteString("\n")
	}
	return sb.String()
}

// RenderASCIIWithHeader renders a boolean grid with a header.
func RenderASCIIWithHeader(g grid.Grid, message string, year int) string {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("\n  Preview: %q on %d contribution graph\n\n", message, year))
	sb.WriteString(RenderASCII(g))
	sb.WriteString("\n")
	return sb.String()
}

// buildMonthHeader creates a fixed-width month header aligned to grid columns.
func buildMonthHeader(startDate time.Time) string {
	totalWidth := grid.GridColumns() * colWidth
	header := make([]byte, totalWidth)
	for i := range header {
		header[i] = ' '
	}

	// For each column, check if a new month's 1st falls within that week.
	// This ensures labels appear at the column where the month actually starts.
	lastLabelEnd := 0
	for col := 0; col < grid.GridColumns(); col++ {
		weekStart := startDate.AddDate(0, 0, col*7)
		weekEnd := startDate.AddDate(0, 0, col*7+6)

		// Find if the 1st of any month falls within this week
		var monthToLabel time.Month
		for d := weekStart; !d.After(weekEnd); d = d.AddDate(0, 0, 1) {
			if d.Day() == 1 {
				monthToLabel = d.Month()
				break
			}
		}
		// Special case: first column always gets a label
		if col == 0 && monthToLabel == 0 {
			monthToLabel = weekStart.Month()
		}
		if monthToLabel == 0 {
			continue
		}

		name := time.Date(2000, monthToLabel, 1, 0, 0, 0, 0, time.UTC).Format("Jan")
		pos := col * colWidth
		if pos < lastLabelEnd {
			continue
		}
		// Only place label if the full name fits
		if pos+len(name) > totalWidth {
			continue
		}
		for i := 0; i < len(name) && pos+i < totalWidth; i++ {
			header[pos+i] = name[i]
		}
		lastLabelEnd = pos + len(name) + 1
	}
	return strings.TrimRight(string(header), " ")
}

// RenderIntensity renders an IntensityGrid with 4 shade levels, month headers,
// day labels, and a legend.
func RenderIntensity(g grid.IntensityGrid, startDate time.Time) string {
	var sb strings.Builder

	// Month header — placed at exact character positions
	sb.WriteString(strings.Repeat(" ", labelWidth))
	sb.WriteString(buildMonthHeader(startDate))
	sb.WriteString("\n")

	dayLabels := [7]string{"Sun ", "Mon ", "Tue ", "Wed ", "Thu ", "Fri ", "Sat "}

	for row := 0; row < grid.GridRows(); row++ {
		// Show Mon, Wed, Fri labels (like GitHub)
		if row == 1 || row == 3 || row == 5 {
			sb.WriteString(dayLabels[row])
		} else {
			sb.WriteString(strings.Repeat(" ", labelWidth))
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
	sb.WriteString("\n")
	sb.WriteString(strings.Repeat(" ", labelWidth))
	sb.WriteString("Less ")
	for i := 0; i <= 4; i++ {
		sb.WriteString(intensityChars[i])
		sb.WriteString(" ")
	}
	sb.WriteString("More\n")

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

// RenderMessagePreview renders a boolean message Grid as an intensity grid with
// month headers and timeline context, showing where the message falls in time.
func RenderMessagePreview(g grid.Grid, startDate time.Time, message string) string {
	// Convert boolean grid to intensity grid (active = level 4)
	var ig grid.IntensityGrid
	today := time.Now().UTC().Truncate(24 * time.Hour)
	for row := 0; row < grid.GridRows(); row++ {
		for col := 0; col < grid.GridColumns(); col++ {
			date := grid.CellToDate(startDate, col, row)
			if date.After(today) {
				// Future dates: leave as 0 (dots)
				continue
			}
			if g[row][col] {
				ig[row][col] = 4
			}
		}
	}

	endDate := startDate.AddDate(0, 0, 52*7+6)
	if endDate.After(today) {
		endDate = today
	}
	title := fmt.Sprintf("Preview: %q (%s to %s)",
		message, startDate.Format("Jan 2, 2006"), endDate.Format("Jan 2, 2006"))

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("\n  %s\n\n", title))
	sb.WriteString(RenderIntensity(ig, startDate))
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
