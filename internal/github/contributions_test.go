// internal/github/contributions_test.go
package github

import (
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
		{"medium", 10},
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
