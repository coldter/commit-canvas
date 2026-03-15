// internal/github/contributions.go
package github

import (
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// FetchDefaultContributions fetches the default "last year" rolling window contribution graph.
// This matches what GitHub shows on the profile page by default.
func FetchDefaultContributions(username string) ([]byte, error) {
	return fetchURL(fmt.Sprintf("https://github.com/users/%s/contributions", username))
}

// FetchContributions fetches the contribution graph HTML for a GitHub user and year.
func FetchContributions(username string, year int) ([]byte, error) {
	return fetchURL(fmt.Sprintf("https://github.com/users/%s/contributions?from=%d-01-01&to=%d-12-31", username, year, year))
}

func fetchURL(url string) ([]byte, error) {
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("fetching contributions: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GitHub returned status %d (profile may be private)", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading response: %w", err)
	}
	return body, nil
}

// levelRe matches data-date and data-level from GitHub's contribution calendar cells.
var levelRe = regexp.MustCompile(
	`data-date="(\d{4}-\d{2}-\d{2})"[^>]*data-level="(\d+)"`,
)

// tooltipRe matches contribution counts from GitHub's tooltip elements.
// Format: "6 contributions on January 4th." or "1 contribution on January 4th."
// Also handles "No contributions on ..."
var tooltipRe = regexp.MustCompile(
	`(?:for="contribution-day-component-[^"]*"[^>]*>)(\d+) contributions? on ([A-Z][a-z]+ \d+)`,
)

// dateFromTooltip maps month names and parses "January 4" style dates within a given year.
var months = map[string]time.Month{
	"January": time.January, "February": time.February, "March": time.March,
	"April": time.April, "May": time.May, "June": time.June,
	"July": time.July, "August": time.August, "September": time.September,
	"October": time.October, "November": time.November, "December": time.December,
}

// ParseContributionData extracts date->count pairs from GitHub's contribution HTML.
// It uses two strategies:
//  1. Tooltip text for exact counts (preferred)
//  2. data-level attributes as fallback (maps level 1-4 to estimated counts)
func ParseContributionData(data []byte) (map[string]int, error) {
	contributions := make(map[string]int)

	// Strategy 1: Parse tooltip text for exact counts
	// Tooltips look like: >6 contributions on January 4th.</tool-tip>
	tooltipMatches := tooltipRe.FindAllSubmatch(data, -1)
	if len(tooltipMatches) > 0 {
		// Detect year from data-date attributes
		yearMatches := levelRe.FindSubmatch(data)
		year := 0
		if yearMatches != nil {
			dateStr := string(yearMatches[1])
			if t, err := time.Parse("2006-01-02", dateStr); err == nil {
				year = t.Year()
			}
		}

		for _, m := range tooltipMatches {
			count, err := strconv.Atoi(string(m[1]))
			if err != nil || count == 0 {
				continue
			}
			dateText := string(m[2]) // e.g. "January 4"
			parts := strings.SplitN(dateText, " ", 2)
			if len(parts) != 2 {
				continue
			}
			month, ok := months[parts[0]]
			if !ok {
				continue
			}
			day, err := strconv.Atoi(strings.TrimRight(parts[1], "stndrdth"))
			if err != nil {
				continue
			}
			if year > 0 {
				date := time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
				contributions[date.Format("2006-01-02")] = count
			}
		}
		if len(contributions) > 0 {
			return contributions, nil
		}
	}

	// Strategy 2: Fallback to data-level attributes
	levelMatches := levelRe.FindAllSubmatch(data, -1)
	for _, m := range levelMatches {
		date := string(m[1])
		level, err := strconv.Atoi(string(m[2]))
		if err != nil || level == 0 {
			continue
		}
		// Map levels to estimated counts
		estimated := map[int]int{1: 2, 2: 5, 3: 10, 4: 20}
		if count, ok := estimated[level]; ok {
			contributions[date] = count
		}
	}
	return contributions, nil
}

// ParseContributionLevels extracts date->level (0-4) pairs from GitHub's HTML.
// This preserves the exact intensity levels GitHub uses for display.
func ParseContributionLevels(data []byte) map[string]int {
	levels := make(map[string]int)
	matches := levelRe.FindAllSubmatch(data, -1)
	for _, m := range matches {
		date := string(m[1])
		level, err := strconv.Atoi(string(m[2]))
		if err != nil {
			continue
		}
		levels[date] = level
	}
	return levels
}
