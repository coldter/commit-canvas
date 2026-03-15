// internal/github/contributions_test.go
package github

import (
	"fmt"
	"testing"
)

func TestParseContributionData_Tooltips(t *testing.T) {
	// Matches GitHub's actual HTML format with data-level on cells and tooltip text
	html := `
<td data-date="2025-01-05" id="contribution-day-component-0-0" data-level="0" class="ContributionCalendar-day"></td>
<td data-date="2025-01-06" id="contribution-day-component-1-1" data-level="2" class="ContributionCalendar-day"></td>
<td data-date="2025-01-07" id="contribution-day-component-2-2" data-level="4" class="ContributionCalendar-day"></td>
<tool-tip for="contribution-day-component-1-1" popover="manual">5 contributions on January 6th.</tool-tip>
<tool-tip for="contribution-day-component-2-2" popover="manual">12 contributions on January 7th.</tool-tip>
`
	contributions, err := ParseContributionData([]byte(html))
	if err != nil {
		t.Fatalf("ParseContributionData: %v", err)
	}
	if contributions["2025-01-06"] != 5 {
		t.Errorf("expected count 5 for 2025-01-06, got %d", contributions["2025-01-06"])
	}
	if contributions["2025-01-07"] != 12 {
		t.Errorf("expected count 12 for 2025-01-07, got %d", contributions["2025-01-07"])
	}
}

func TestParseContributionData_LevelFallback(t *testing.T) {
	// When no tooltips are present, fall back to data-level
	html := `
<td data-date="2025-03-10" id="c-0" data-level="0" class="ContributionCalendar-day"></td>
<td data-date="2025-03-11" id="c-1" data-level="1" class="ContributionCalendar-day"></td>
<td data-date="2025-03-12" id="c-2" data-level="3" class="ContributionCalendar-day"></td>
`
	contributions, err := ParseContributionData([]byte(html))
	if err != nil {
		t.Fatalf("ParseContributionData: %v", err)
	}
	if _, ok := contributions["2025-03-10"]; ok {
		t.Error("expected level 0 to be excluded")
	}
	if contributions["2025-03-11"] != 2 {
		t.Errorf("expected level 1 -> count 2, got %d", contributions["2025-03-11"])
	}
	if contributions["2025-03-12"] != 10 {
		t.Errorf("expected level 3 -> count 10, got %d", contributions["2025-03-12"])
	}
}

func TestParseContributionData_CrossYear(t *testing.T) {
	// Rolling window spans 2025 and 2026 — tooltip dates must get correct year from data-date
	html := `
<td data-date="2025-12-30" id="contribution-day-component-40-2" data-level="1" class="ContributionCalendar-day"></td>
<td data-date="2026-01-06" id="contribution-day-component-41-2" data-level="2" class="ContributionCalendar-day"></td>
<tool-tip for="contribution-day-component-40-2" popover="manual">3 contributions on December 30th.</tool-tip>
<tool-tip for="contribution-day-component-41-2" popover="manual">7 contributions on January 6th.</tool-tip>
`
	contributions, err := ParseContributionData([]byte(html))
	if err != nil {
		t.Fatalf("ParseContributionData: %v", err)
	}
	if contributions["2025-12-30"] != 3 {
		t.Errorf("expected 3 for 2025-12-30, got %d", contributions["2025-12-30"])
	}
	if contributions["2026-01-06"] != 7 {
		t.Errorf("expected 7 for 2026-01-06, got %d", contributions["2026-01-06"])
	}
}

func TestParseContributionLevels(t *testing.T) {
	html := `
<td data-date="2025-01-05" id="c-0" data-level="0" class="ContributionCalendar-day"></td>
<td data-date="2025-01-06" id="c-1" data-level="2" class="ContributionCalendar-day"></td>
<td data-date="2025-01-07" id="c-2" data-level="4" class="ContributionCalendar-day"></td>
`
	levels := ParseContributionLevels([]byte(html))
	if levels["2025-01-05"] != 0 {
		t.Errorf("expected level 0, got %d", levels["2025-01-05"])
	}
	if levels["2025-01-06"] != 2 {
		t.Errorf("expected level 2, got %d", levels["2025-01-06"])
	}
	if levels["2025-01-07"] != 4 {
		t.Errorf("expected level 4, got %d", levels["2025-01-07"])
	}
}

func TestCalibrateCommitsPerDay(t *testing.T) {
	contributions := map[string]int{
		"2025-01-05": 0,
		"2025-01-06": 5,
		"2025-01-07": 12,
	}
	tests := []struct {
		contrast string
		wantMin  int
	}{
		{"high", 13},
		{"medium", 5},
		{"low", 5},
	}
	for _, tt := range tests {
		got := CalibrateCommitsPerDay(contributions, tt.contrast)
		if got < tt.wantMin {
			t.Errorf("contrast=%s: got %d, want >= %d", tt.contrast, got, tt.wantMin)
		}
	}
}

func TestCalibrateCommitsPerDay_Empty(t *testing.T) {
	got := CalibrateCommitsPerDay(nil, "high")
	if got < 1 {
		t.Errorf("expected at least 1 commit for empty contributions, got %d", got)
	}
}

func TestCalibrateCommitsPerDay_Capped(t *testing.T) {
	// Simulate a user with an outlier day (80 commits)
	// Old calibration: 200% of 80 = 161. New should be capped at 50.
	contributions := make(map[string]int)
	for i := 0; i < 300; i++ {
		contributions[fmt.Sprintf("2025-%02d-%02d", (i/28)+1, (i%28)+1)] = 3 // typical days
	}
	contributions["2025-06-15"] = 80 // outlier day

	got := CalibrateCommitsPerDay(contributions, "high")
	if got > maxCommitsPerDay {
		t.Errorf("expected capped at %d, got %d", maxCommitsPerDay, got)
	}
	if got < 5 {
		t.Errorf("expected at least 5, got %d", got)
	}
}

func TestCalibrateCommitsPerDay_PercentileBased(t *testing.T) {
	// User with varied activity: most days 1-5, some 10-15, rare 50+
	contributions := map[string]int{}
	// 200 days with 1-5 commits
	for i := 0; i < 200; i++ {
		contributions[fmt.Sprintf("a-%d", i)] = (i % 5) + 1
	}
	// 50 days with 10-15
	for i := 0; i < 50; i++ {
		contributions[fmt.Sprintf("b-%d", i)] = 10 + (i % 6)
	}
	// 5 days with 50+
	for i := 0; i < 5; i++ {
		contributions[fmt.Sprintf("c-%d", i)] = 50 + i*10
	}

	high := CalibrateCommitsPerDay(contributions, "high")
	medium := CalibrateCommitsPerDay(contributions, "medium")
	low := CalibrateCommitsPerDay(contributions, "low")

	// High should be significantly more than medium
	if high <= medium {
		t.Errorf("high (%d) should exceed medium (%d)", high, medium)
	}
	if medium <= low {
		t.Errorf("medium (%d) should exceed low (%d)", medium, low)
	}
	// All should be capped
	if high > maxCommitsPerDay {
		t.Errorf("high (%d) exceeds cap (%d)", high, maxCommitsPerDay)
	}
}
