// internal/grid/calendar.go
package grid

import "time"

const (
	gridColumns = 53
	gridRows    = 7
)

// GridColumns returns the number of columns (weeks) in the contribution graph.
func GridColumns() int { return gridColumns }

// GridRows returns the number of rows (days per week) in the contribution graph.
func GridRows() int { return gridRows }

// YearStartDate returns the Sunday on or before January 1 of the given year.
// This is the first day shown on GitHub's contribution graph for that year.
func YearStartDate(year int) time.Time {
	jan1 := time.Date(year, 1, 1, 0, 0, 0, 0, time.UTC)
	offset := int(jan1.Weekday()) // Sunday=0
	return jan1.AddDate(0, 0, -offset)
}

// CellToDate converts a grid cell (col=week, row=day) to a calendar date.
func CellToDate(yearStart time.Time, col, row int) time.Time {
	return yearStart.AddDate(0, 0, col*7+row)
}

// DateInYear checks whether a date falls within the given calendar year.
func DateInYear(d time.Time, year int) bool {
	return d.Year() == year
}
