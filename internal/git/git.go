// internal/git/git.go
package git

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"
)

// InitRepo creates a new git repository at the given path.
func InitRepo(repoPath string) error {
	if err := os.MkdirAll(repoPath, 0755); err != nil {
		return fmt.Errorf("creating repo directory: %w", err)
	}
	return runGit(repoPath, "init")
}

// CommitRequest describes a single backdated commit to create.
type CommitRequest struct {
	Date    time.Time
	Name    string
	Email   string
	Message string
}

// CreateCommitChain creates multiple commits using git plumbing commands.
// This is 10-20x faster than individual `git commit` calls because
// commit-tree skips index locking and hooks, and the ref is updated
// only once at the end.
//
// The onProgress callback (if non-nil) is called after each commit.
func CreateCommitChain(repoPath string, commits []CommitRequest, onProgress func(current, total int)) error {
	if len(commits) == 0 {
		return fmt.Errorf("no commits to create")
	}

	// Create an empty tree object.
	treeSHA, err := createEmptyTree(repoPath)
	if err != nil {
		return err
	}

	// Build the commit chain using commit-tree (plumbing).
	parentSHA := ""
	total := len(commits)
	for i, c := range commits {
		sha, err := createCommitTree(repoPath, treeSHA, parentSHA, c)
		if err != nil {
			return fmt.Errorf("creating commit %d/%d for %s: %w",
				i+1, total, c.Date.Format("2006-01-02"), err)
		}
		parentSHA = sha

		if onProgress != nil {
			onProgress(i+1, total)
		}
	}

	// Point refs/heads/main at the last commit.
	if err := runGit(repoPath, "update-ref", "refs/heads/main", parentSHA); err != nil {
		return fmt.Errorf("updating ref: %w", err)
	}
	// Ensure HEAD points to main.
	if err := runGit(repoPath, "symbolic-ref", "HEAD", "refs/heads/main"); err != nil {
		return fmt.Errorf("setting HEAD: %w", err)
	}

	return nil
}

// createEmptyTree creates a tree object with no entries.
func createEmptyTree(repoPath string) (string, error) {
	cmd := exec.Command("git", "mktree")
	cmd.Dir = repoPath
	cmd.Stdin = strings.NewReader("")
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("creating empty tree: %w", err)
	}
	return strings.TrimSpace(string(out)), nil
}

// createCommitTree creates a single commit using git commit-tree.
func createCommitTree(repoPath, treeSHA, parentSHA string, c CommitRequest) (string, error) {
	dateStr := c.Date.Format("2006-01-02T15:04:05")
	args := []string{"commit-tree", treeSHA, "-m", c.Message}
	if parentSHA != "" {
		args = append(args, "-p", parentSHA)
	}

	cmd := exec.Command("git", args...)
	cmd.Dir = repoPath
	cmd.Env = append(os.Environ(),
		"GIT_AUTHOR_DATE="+dateStr,
		"GIT_COMMITTER_DATE="+dateStr,
		"GIT_AUTHOR_NAME="+c.Name,
		"GIT_AUTHOR_EMAIL="+c.Email,
		"GIT_COMMITTER_NAME="+c.Name,
		"GIT_COMMITTER_EMAIL="+c.Email,
	)

	out, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

// CreateBackdatedCommit creates a single empty commit with a specific date.
// For bulk commits, use CreateCommitChain instead (much faster).
func CreateBackdatedCommit(repoPath string, date time.Time, name, email, message string) error {
	dateStr := date.Format("2006-01-02T15:04:05")
	cmd := exec.Command("git", "commit", "--allow-empty", "-m", message)
	cmd.Dir = repoPath
	cmd.Env = append(os.Environ(),
		"GIT_AUTHOR_DATE="+dateStr,
		"GIT_COMMITTER_DATE="+dateStr,
		"GIT_AUTHOR_NAME="+name,
		"GIT_AUTHOR_EMAIL="+email,
		"GIT_COMMITTER_NAME="+name,
		"GIT_COMMITTER_EMAIL="+email,
	)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("git commit: %w\n%s", err, string(out))
	}
	return nil
}

// IsInsideWorkTree checks whether the given path is inside a git repository.
func IsInsideWorkTree(path string) bool {
	cmd := exec.Command("git", "rev-parse", "--is-inside-work-tree")
	cmd.Dir = path
	out, err := cmd.Output()
	if err != nil {
		return false
	}
	return len(out) > 0 && out[0] == 't'
}

// HasExistingGitRepo checks whether a .git directory exists at the given path.
func HasExistingGitRepo(path string) bool {
	info, err := os.Stat(path + "/.git")
	return err == nil && info.IsDir()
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
