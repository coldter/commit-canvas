// internal/git/git_test.go
package git

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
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

func TestCreateCommitChain(t *testing.T) {
	dir := t.TempDir()
	repoPath := filepath.Join(dir, "chain-repo")
	if err := InitRepo(repoPath); err != nil {
		t.Fatal(err)
	}

	commits := []CommitRequest{
		{Date: time.Date(2025, 3, 1, 10, 0, 0, 0, time.UTC), Name: "Test", Email: "t@x.com", Message: "c1"},
		{Date: time.Date(2025, 3, 2, 10, 0, 0, 0, time.UTC), Name: "Test", Email: "t@x.com", Message: "c2"},
		{Date: time.Date(2025, 3, 3, 10, 0, 0, 0, time.UTC), Name: "Test", Email: "t@x.com", Message: "c3"},
	}

	progressCalls := 0
	err := CreateCommitChain(repoPath, commits, func(current, total int) {
		progressCalls++
	})
	if err != nil {
		t.Fatalf("CreateCommitChain: %v", err)
	}
	if progressCalls != 3 {
		t.Errorf("expected 3 progress calls, got %d", progressCalls)
	}

	// Verify commits exist
	cmd := exec.Command("git", "log", "--oneline")
	cmd.Dir = repoPath
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git log: %v", err)
	}
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	if len(lines) != 3 {
		t.Errorf("expected 3 commits, got %d: %s", len(lines), string(out))
	}

	// Verify the branch is main
	cmd = exec.Command("git", "branch", "--show-current")
	cmd.Dir = repoPath
	out, err = cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git branch: %v", err)
	}
	branch := strings.TrimSpace(string(out))
	if branch != "main" {
		t.Errorf("expected branch 'main', got %q", branch)
	}
}

func TestCreateCommitChain_Empty(t *testing.T) {
	dir := t.TempDir()
	repoPath := filepath.Join(dir, "empty-repo")
	if err := InitRepo(repoPath); err != nil {
		t.Fatal(err)
	}
	err := CreateCommitChain(repoPath, nil, nil)
	if err == nil {
		t.Fatal("expected error for empty commits")
	}
}

func TestIsInsideWorkTree(t *testing.T) {
	// A temp dir with a git repo should return true
	dir := t.TempDir()
	repoPath := filepath.Join(dir, "repo")
	if err := InitRepo(repoPath); err != nil {
		t.Fatal(err)
	}
	if !IsInsideWorkTree(repoPath) {
		t.Error("expected IsInsideWorkTree=true for git repo")
	}

	// A plain temp dir should return false
	plainDir := t.TempDir()
	if IsInsideWorkTree(plainDir) {
		t.Error("expected IsInsideWorkTree=false for non-git dir")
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
