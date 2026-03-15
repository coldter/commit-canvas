// internal/github/calibrate.go
package github

// CalibrateCommitsPerDay calculates how many commits per active day
// are needed to ensure message pixels show as the darkest shade.
func CalibrateCommitsPerDay(contributions map[string]int, contrast string) int {
	maxCount := 0
	for _, count := range contributions {
		if count > maxCount {
			maxCount = count
		}
	}

	if maxCount == 0 {
		switch contrast {
		case "high":
			return 10
		case "medium":
			return 5
		default:
			return 3
		}
	}

	switch contrast {
	case "high":
		return maxCount + maxCount/2 + 1 // 150% of max
	case "medium":
		return maxCount*4/5 + 1 // 80% of max
	default: // low
		return maxCount*2/5 + 1 // 40% of max
	}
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
