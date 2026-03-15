// internal/git/state.go
package git

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

const stateFileName = ".github-activity.json"

// State tracks the generated repo's configuration.
type State struct {
	Message       string    `json:"message"`
	Year          int       `json:"year"`
	CommitsPerDay int       `json:"commits_per_day"`
	Align         string    `json:"align"`
	CreatedAt     time.Time `json:"created_at"`
	Version       string    `json:"version"`
}

// SaveState writes the state file to the given directory.
func SaveState(dir string, state State) error {
	if state.CreatedAt.IsZero() {
		state.CreatedAt = time.Now().UTC()
	}
	data, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return fmt.Errorf("marshaling state: %w", err)
	}
	path := filepath.Join(dir, stateFileName)
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0644); err != nil {
		return fmt.Errorf("writing state temp file: %w", err)
	}
	return os.Rename(tmp, path)
}

// LoadState reads the state file from the given directory.
func LoadState(dir string) (State, error) {
	path := filepath.Join(dir, stateFileName)
	data, err := os.ReadFile(path)
	if err != nil {
		return State{}, fmt.Errorf("reading state file: %w", err)
	}
	var state State
	if err := json.Unmarshal(data, &state); err != nil {
		return State{}, fmt.Errorf("parsing state file: %w", err)
	}
	return state, nil
}

// HasState checks whether a state file exists in the given directory.
func HasState(dir string) bool {
	path := filepath.Join(dir, stateFileName)
	_, err := os.Stat(path)
	return err == nil
}
