// internal/github/contributions_test.go
package github

import (
	"testing"
)

func TestParseContributionSVG(t *testing.T) {
	svg := `<svg>
<rect class="ContributionCalendar-day" data-date="2025-01-05" data-level="0" data-count="0"/>
<rect class="ContributionCalendar-day" data-date="2025-01-06" data-level="2" data-count="5"/>
<rect class="ContributionCalendar-day" data-date="2025-01-07" data-level="4" data-count="12"/>
</svg>`

	contributions, err := ParseContributionData([]byte(svg))
	if err != nil {
		t.Fatalf("ParseContributionData: %v", err)
	}
	if len(contributions) != 3 {
		t.Fatalf("expected 3 entries, got %d", len(contributions))
	}
	if contributions["2025-01-06"] != 5 {
		t.Errorf("expected count 5 for 2025-01-06, got %d", contributions["2025-01-06"])
	}
	if contributions["2025-01-07"] != 12 {
		t.Errorf("expected count 12 for 2025-01-07, got %d", contributions["2025-01-07"])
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
