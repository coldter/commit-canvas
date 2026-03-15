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

// FetchContributions fetches the contribution graph HTML for a GitHub user and year.
func FetchContributions(username string, year int) ([]byte, error) {
	url := fmt.Sprintf("https://github.com/users/%s/contributions?from=%d-12-01&to=%d-12-31", username, year, year)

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

var contributionRe = regexp.MustCompile(
	`data-date="(\d{4}-\d{2}-\d{2})"[^>]*data-count="(\d+)"`,
)

// ParseContributionData extracts date->count pairs from GitHub's contribution HTML/SVG.
func ParseContributionData(data []byte) (map[string]int, error) {
	matches := contributionRe.FindAllSubmatch(data, -1)
	contributions := make(map[string]int, len(matches))
	for _, m := range matches {
		date := string(m[1])
		count, err := strconv.Atoi(string(m[2]))
		if err != nil {
			continue
		}
		contributions[date] = count
	}
	return contributions, nil
}
