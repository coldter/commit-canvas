// internal/github/contributions.go
package github

import (
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"time"
)

const maxResponseSize = 2 << 20 // 2MB

var httpClient = &http.Client{Timeout: 10 * time.Second}

// FetchDefaultContributions fetches the default "last year" rolling window contribution graph.
func FetchDefaultContributions(username string) ([]byte, error) {
	return fetchURL(fmt.Sprintf("https://github.com/users/%s/contributions", username))
}

// FetchContributions fetches the contribution graph HTML for a GitHub user and year.
func FetchContributions(username string, year int) ([]byte, error) {
	return fetchURL(fmt.Sprintf("https://github.com/users/%s/contributions?from=%d-01-01&to=%d-12-31", username, year, year))
}

func fetchURL(url string) ([]byte, error) {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}
	req.Header.Set("User-Agent", "commit-canvas/1.0")

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetching contributions: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GitHub returned status %d (profile may be private)", resp.StatusCode)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseSize))
	if err != nil {
		return nil, fmt.Errorf("reading response: %w", err)
	}
	return body, nil
}

// levelRe matches data-date and data-level from GitHub's contribution calendar cells.
var levelRe = regexp.MustCompile(
	`data-date="(\d{4}-\d{2}-\d{2})"[^>]*data-level="(\d+)"`,
)

// cellIDRe matches data-date and id from calendar cells to correlate with tooltips.
var cellIDRe = regexp.MustCompile(
	`data-date="(\d{4}-\d{2}-\d{2})"[^>]*id="(contribution-day-component-[^"]*)"`,
)

// tooltipRe matches tooltip for= ID and contribution count.
var tooltipRe = regexp.MustCompile(
	`for="(contribution-day-component-[^"]*)"[^>]*>(\d+) contributions?`,
)

// ParseContributionData extracts date->count pairs from GitHub's contribution HTML.
// Strategy 1: Correlate tooltip counts with cell data-date via shared element IDs.
// Strategy 2: Fall back to data-level attributes with estimated counts.
func ParseContributionData(data []byte) (map[string]int, error) {
	contributions := make(map[string]int)

	// Build ID -> date lookup from calendar cells
	idToDate := make(map[string]string)
	cellMatches := cellIDRe.FindAllSubmatch(data, -1)
	for _, m := range cellMatches {
		date := string(m[1])
		id := string(m[2])
		idToDate[id] = date
	}

	// Parse tooltips and correlate with dates via ID
	tooltipMatches := tooltipRe.FindAllSubmatch(data, -1)
	for _, m := range tooltipMatches {
		id := string(m[1])
		count, err := strconv.Atoi(string(m[2]))
		if err != nil || count == 0 {
			continue
		}
		if date, ok := idToDate[id]; ok {
			contributions[date] = count
		}
	}
	if len(contributions) > 0 {
		return contributions, nil
	}

	// Fallback: data-level attributes with estimated counts
	estimated := map[int]int{1: 2, 2: 5, 3: 10, 4: 20}
	levelMatches := levelRe.FindAllSubmatch(data, -1)
	for _, m := range levelMatches {
		date := string(m[1])
		level, err := strconv.Atoi(string(m[2]))
		if err != nil || level == 0 {
			continue
		}
		if count, ok := estimated[level]; ok {
			contributions[date] = count
		}
	}
	return contributions, nil
}

// ParseContributionLevels extracts date->level (0-4) pairs from GitHub's HTML.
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
