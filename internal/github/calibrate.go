// internal/github/calibrate.go
package github

import "sort"

// maxCommitsPerDay is a safety cap to prevent extremely long generation times.
// 50 commits/day is more than enough for level 4 on any profile.
const maxCommitsPerDay = 50

// CalibrateCommitsPerDay calculates how many commits per active day
// are needed to ensure message pixels show as the darkest shade (level 4).
//
// GitHub uses quartiles of non-zero contribution days to set level thresholds.
// Level 4 = top quartile (75th+ percentile). To guarantee level 4, we need to
// exceed the user's typical high-activity days, NOT their absolute max (which
// may be an outlier).
//
// When contribution data is available (via --username), it uses the 75th
// percentile of non-zero days. Without data, it uses safe defaults.
func CalibrateCommitsPerDay(contributions map[string]int, contrast string) int {
	if len(contributions) == 0 {
		// No data — use defaults that work for most active users.
		switch contrast {
		case "high":
			return 30
		case "medium":
			return 15
		default:
			return 8
		}
	}

	// Collect non-zero daily counts and sort them.
	var counts []int
	for _, count := range contributions {
		if count > 0 {
			counts = append(counts, count)
		}
	}
	if len(counts) == 0 {
		return 30
	}
	sort.Ints(counts)

	// GitHub level 4 threshold ≈ 75th percentile of non-zero days.
	// We target above that to guarantee darkest shade.
	p75 := percentile(counts, 75)
	p90 := percentile(counts, 90)

	var target int
	switch contrast {
	case "high":
		// Well above 90th percentile — guarantees level 4.
		target = p90*2 + 1
	case "medium":
		// Above 75th percentile — should be level 4 for most days.
		target = p75*2 + 1
	default: // low
		// Around the 75th percentile — visible but blends more.
		target = p75 + 1
	}

	// Enforce minimum so commits are always visible.
	if target < 5 {
		target = 5
	}
	// Cap to prevent extremely slow generation.
	if target > maxCommitsPerDay {
		target = maxCommitsPerDay
	}

	return target
}

// percentile returns the p-th percentile value from a sorted slice.
func percentile(sorted []int, p int) int {
	if len(sorted) == 0 {
		return 0
	}
	idx := len(sorted) * p / 100
	if idx >= len(sorted) {
		idx = len(sorted) - 1
	}
	return sorted[idx]
}

// DetectConflicts checks which message cells overlap with existing contributions.
func DetectConflicts(contributions map[string]int, activeDates []string) []string {
	var conflicts []string
	for _, date := range activeDates {
		if count, ok := contributions[date]; ok && count > 0 {
			conflicts = append(conflicts, date)
		}
	}
	return conflicts
}
