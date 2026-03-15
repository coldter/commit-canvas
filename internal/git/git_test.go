// internal/git/git_test.go
package git

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestInitRepo(t *testing.T) {
	dir := t.TempDir()
	repoPath := filepath.Join(dir, "test-repo")
	err := InitRepo(repoPath)
	if err != nil {
		t.Fatalf("InitRepo: %v", err)
	}
	info, err := os.Stat(filepath.Join(repoPath, ".git"))
	if err != nil {
		t.Fatalf("expected .git dir: %v", err)
	}
	if !info.IsDir() {
		t.Fatal("expected .git to be a directory")
	}
}

func TestCreateBackdatedCommit(t *testing.T) {
	dir := t.TempDir()
	repoPath := filepath.Join(dir, "test-repo")
	if err := InitRepo(repoPath); err != nil {
		t.Fatal(err)
	}
	date := time.Date(2025, 6, 15, 12, 0, 0, 0, time.UTC)
	err := CreateBackdatedCommit(repoPath, date, "Test User", "test@example.com", "commit msg")
	if err != nil {
		t.Fatalf("CreateBackdatedCommit: %v", err)
	}
}

func TestSaveAndLoadState(t *testing.T) {
	dir := t.TempDir()
	state := State{
		Message:       "HELLO",
		Year:          2025,
		CommitsPerDay: 10,
		Align:         "center",
		Version:       "1.0.0",
	}
	err := SaveState(dir, state)
	if err != nil {
		t.Fatalf("SaveState: %v", err)
	}
	loaded, err := LoadState(dir)
	if err != nil {
		t.Fatalf("LoadState: %v", err)
	}
	if loaded.Message != state.Message {
		t.Errorf("message: got %q, want %q", loaded.Message, state.Message)
	}
	if loaded.Year != state.Year {
		t.Errorf("year: got %d, want %d", loaded.Year, state.Year)
	}
}

func TestHasState(t *testing.T) {
	dir := t.TempDir()
	if HasState(dir) {
		t.Error("expected no state in empty dir")
	}
	state := State{Message: "X", Year: 2025, Version: "1.0.0"}
	if err := SaveState(dir, state); err != nil {
		t.Fatal(err)
	}
	if !HasState(dir) {
		t.Error("expected state to exist after saving")
	}
}
