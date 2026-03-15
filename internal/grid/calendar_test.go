// internal/grid/calendar_test.go
package grid

import (
	"testing"
	"time"
)

func TestYearStartDate(t *testing.T) {
	tests := []struct {
		year     int
		wantDate time.Time
	}{
		{2025, time.Date(2024, 12, 29, 0, 0, 0, 0, time.UTC)}, // Jan 1 2025 = Wednesday
		{2023, time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)},   // Jan 1 2023 = Sunday
		{2024, time.Date(2023, 12, 31, 0, 0, 0, 0, time.UTC)}, // Jan 1 2024 = Monday
	}
	for _, tt := range tests {
		t.Run(string(rune('0'+tt.year%10)), func(t *testing.T) {
			got := YearStartDate(tt.year)
			if !got.Equal(tt.wantDate) {
				t.Errorf("YearStartDate(%d) = %v, want %v", tt.year, got, tt.wantDate)
			}
		})
	}
}

func TestCellToDate(t *testing.T) {
	start := YearStartDate(2025)
	tests := []struct {
		col, row int
		wantDate time.Time
	}{
		{0, 0, start},
		{0, 6, start.AddDate(0, 0, 6)},
		{1, 0, start.AddDate(0, 0, 7)},
		{52, 6, start.AddDate(0, 0, 52*7+6)},
	}
	for _, tt := range tests {
		got := CellToDate(start, tt.col, tt.row)
		if !got.Equal(tt.wantDate) {
			t.Errorf("CellToDate(start, %d, %d) = %v, want %v", tt.col, tt.row, got, tt.wantDate)
		}
	}
}

func TestDateInYear(t *testing.T) {
	start := YearStartDate(2025)
	if DateInYear(CellToDate(start, 0, 0), 2025) {
		t.Error("Dec 29 2024 should not be in year 2025")
	}
	if !DateInYear(CellToDate(start, 0, 3), 2025) {
		t.Error("Jan 1 2025 should be in year 2025")
	}
}

func TestRollingStartDateFrom(t *testing.T) {
	tests := []struct {
		name  string
		today time.Time
	}{
		{"Sunday", time.Date(2026, 3, 15, 0, 0, 0, 0, time.UTC)},
		{"Monday", time.Date(2026, 3, 16, 0, 0, 0, 0, time.UTC)},
		{"Saturday", time.Date(2026, 3, 14, 0, 0, 0, 0, time.UTC)},
		{"LeapYear", time.Date(2024, 3, 1, 0, 0, 0, 0, time.UTC)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			start := RollingStartDateFrom(tt.today)
			if start.Weekday() != time.Sunday {
				t.Errorf("expected Sunday, got %s", start.Weekday())
			}
			// Start should be roughly 52 weeks before today
			days := int(tt.today.Sub(start).Hours() / 24)
			if days < 360 || days > 371 {
				t.Errorf("expected ~364 days before today, got %d", days)
			}
		})
	}
}

func TestGridColumns(t *testing.T) {
	if GridColumns() != 53 {
		t.Errorf("expected 53 columns, got %d", GridColumns())
	}
}

func TestGridRows(t *testing.T) {
	if GridRows() != 7 {
		t.Errorf("expected 7 rows, got %d", GridRows())
	}
}
