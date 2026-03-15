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

// RollingStartDate returns the start date for GitHub's default "last year"
// rolling window. This is the Sunday approximately 52 weeks before today,
// matching what GitHub shows on the profile page by default.
func RollingStartDate() time.Time {
	return RollingStartDateFrom(time.Now().UTC())
}

// RollingStartDateFrom calculates the rolling start date relative to a given date.
func RollingStartDateFrom(today time.Time) time.Time {
	// Go back ~52 weeks from today, then align to Sunday
	start := today.AddDate(0, 0, -364)
	offset := int(start.Weekday())
	return start.AddDate(0, 0, -offset)
}

// CellToDate converts a grid cell (col=week, row=day) to a calendar date.
func CellToDate(startDate time.Time, col, row int) time.Time {
	return startDate.AddDate(0, 0, col*7+row)
}

// DateInYear checks whether a date falls within the given calendar year.
func DateInYear(d time.Time, year int) bool {
	return d.Year() == year
}
