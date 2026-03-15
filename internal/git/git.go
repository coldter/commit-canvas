// internal/git/git.go
package git

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

// InitRepo creates a new git repository at the given path.
func InitRepo(repoPath string) error {
	if err := os.MkdirAll(repoPath, 0755); err != nil {
		return fmt.Errorf("creating repo directory: %w", err)
	}
	return runGit(repoPath, "init")
}

// CreateBackdatedCommit creates a commit with a specific date in the repo.
func CreateBackdatedCommit(repoPath string, date time.Time, name, email, message string) error {
	activityFile := filepath.Join(repoPath, "activity.txt")
	f, err := os.OpenFile(activityFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return fmt.Errorf("opening activity file: %w", err)
	}
	defer f.Close()
	if _, err := fmt.Fprintf(f, "%s\n", date.Format(time.RFC3339)); err != nil {
		return fmt.Errorf("writing to activity file: %w", err)
	}

	if err := runGit(repoPath, "add", "activity.txt"); err != nil {
		return fmt.Errorf("staging activity file: %w", err)
	}

	dateStr := date.Format("2006-01-02T15:04:05")
	cmd := exec.Command("git", "commit", "-m", message,
		"--allow-empty-message")
	cmd.Dir = repoPath
	cmd.Env = append(os.Environ(),
		fmt.Sprintf("GIT_AUTHOR_DATE=%s", dateStr),
		fmt.Sprintf("GIT_COMMITTER_DATE=%s", dateStr),
		fmt.Sprintf("GIT_AUTHOR_NAME=%s", name),
		fmt.Sprintf("GIT_AUTHOR_EMAIL=%s", email),
		fmt.Sprintf("GIT_COMMITTER_NAME=%s", name),
		fmt.Sprintf("GIT_COMMITTER_EMAIL=%s", email),
	)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("git commit: %w\n%s", err, string(out))
	}
	return nil
}

// AddRemote adds a remote origin to the repo.
func AddRemote(repoPath, remoteURL string) error {
	return runGit(repoPath, "remote", "add", "origin", remoteURL)
}

// Push pushes the repo to the remote.
func Push(repoPath string, force bool) error {
	args := []string{"push", "-u", "origin", "main"}
	if force {
		args = []string{"push", "-u", "origin", "main", "--force"}
	}
	return runGit(repoPath, args...)
}

// RenameBranch renames the current branch to the given name.
func RenameBranch(repoPath, name string) error {
	return runGit(repoPath, "branch", "-M", name)
}

func runGit(repoPath string, args ...string) error {
	cmd := exec.Command("git", args...)
	cmd.Dir = repoPath
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("git %v: %w\n%s", args, err, string(out))
	}
	return nil
}
