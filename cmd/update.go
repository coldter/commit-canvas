// cmd/update.go
package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
	gitpkg "github.com/user/github-activity/internal/git"
)

var updateCmd = &cobra.Command{
	Use:   "update [message]",
	Short: "Replace the message in an existing github-activity repo",
	Long: `Regenerate the commit history with a new message, replacing the old one.
The existing repo at --output is deleted and rebuilt from scratch.

Use --push --force --remote to also update the remote repository.

Examples:
  github-activity update "WORLD" --name "User" --email "u@example.com"
  github-activity update "NEW" --push --force --remote git@github.com:user/repo.git`,
	Args: cobra.ExactArgs(1),
	RunE: runUpdate,
}

func init() {
	rootCmd.AddCommand(updateCmd)
}

func runUpdate(cmd *cobra.Command, args []string) error {
	output, _ := cmd.Flags().GetString("output")
	force, _ := cmd.Flags().GetBool("force")
	push, _ := cmd.Flags().GetBool("push")
	remote, _ := cmd.Flags().GetString("remote")

	if err := validateOutputPath(output); err != nil {
		return err
	}
	if !gitpkg.HasState(output) {
		return fmt.Errorf("no github-activity repo found at %q; use 'generate' first", output)
	}

	oldState, err := gitpkg.LoadState(output)
	if err != nil {
		return fmt.Errorf("reading state: %w", err)
	}
	fmt.Printf("Current message: %q (year %d)\n", oldState.Message, oldState.Year)

	if err := os.RemoveAll(output); err != nil {
		return fmt.Errorf("removing old repo: %w", err)
	}

	// Temporarily disable --push so RunGenerate only generates commits
	cmd.Flags().Set("push", "false")
	fmt.Println("Regenerating with new message...")
	if err := RunGenerate(cmd, args); err != nil {
		return err
	}

	if push && force {
		if remote == "" {
			return fmt.Errorf("--remote is required when using --push")
		}
		fmt.Printf("Force-pushing to %s...\n", remote)
		if err := gitpkg.AddRemote(output, remote); err != nil {
			return fmt.Errorf("adding remote: %w", err)
		}
		if err := gitpkg.Push(output, true); err != nil {
			return fmt.Errorf("force-pushing: %w", err)
		}
		fmt.Println("Force-pushed successfully!")
	} else if push && !force {
		return fmt.Errorf("--force is required to push an update (this will overwrite the remote)")
	}

	return nil
}

// validateOutputPath prevents dangerous RemoveAll on sensitive paths.
func validateOutputPath(output string) error {
	abs, err := filepath.Abs(output)
	if err != nil {
		return fmt.Errorf("resolving path: %w", err)
	}
	home := os.Getenv("HOME")
	if abs == "/" || abs == home || len(abs) < 4 {
		return fmt.Errorf("refusing to operate on dangerous path: %s", abs)
	}
	return nil
}
