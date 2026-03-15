// cmd/clear.go
package cmd

import (
	"fmt"
	"os"
	"time"

	gitpkg "github.com/coldter/commit-canvas/internal/git"
	"github.com/spf13/cobra"
)

var clearCmd = &cobra.Command{
	Use:   "clear",
	Short: "Delete the generated repo and optionally wipe the remote",
	Long: `Remove the local commit-canvas repo. Use --push --force --remote to also
force-push an empty repo to the remote, clearing the contribution graph.

Examples:
  commit-canvas clear
  commit-canvas clear --push --force --remote git@github.com:user/repo.git`,
	RunE: runClear,
}

func init() {
	rootCmd.AddCommand(clearCmd)
}

func runClear(cmd *cobra.Command, args []string) error {
	output, _ := cmd.Flags().GetString("output")
	force, _ := cmd.Flags().GetBool("force")
	push, _ := cmd.Flags().GetBool("push")
	remote, _ := cmd.Flags().GetString("remote")

	if err := validateOutputPath(output); err != nil {
		return err
	}
	if !gitpkg.HasState(output) {
		return fmt.Errorf("no commit-canvas repo found at %q", output)
	}

	state, err := gitpkg.LoadState(output)
	if err != nil {
		return fmt.Errorf("reading state: %w", err)
	}
	fmt.Printf("Clearing message: %q (year %d)\n", state.Message, state.Year)

	if err := os.RemoveAll(output); err != nil {
		return fmt.Errorf("removing repo: %w", err)
	}
	fmt.Printf("Removed %s\n", output)

	if push && force {
		if remote == "" {
			return fmt.Errorf("--remote is required when using --push")
		}
		fmt.Println("Creating empty repo and force-pushing to clear remote...")
		if err := gitpkg.InitRepo(output); err != nil {
			return fmt.Errorf("creating empty repo: %w", err)
		}
		if err := gitpkg.AddRemote(output, remote); err != nil {
			return fmt.Errorf("adding remote: %w", err)
		}
		commitDate := state.CreatedAt
		if commitDate.IsZero() {
			commitDate = time.Now().UTC()
		}
		if err := gitpkg.CreateBackdatedCommit(output,
			commitDate, "commit-canvas", "noreply@github.com", "clear"); err != nil {
			return fmt.Errorf("creating empty commit: %w", err)
		}
		if err := gitpkg.RenameBranch(output, "main"); err != nil {
			return fmt.Errorf("renaming branch to main: %w", err)
		}
		if err := gitpkg.Push(output, true); err != nil {
			return fmt.Errorf("force-pushing: %w", err)
		}
		fmt.Println("Remote cleared via force-push!")
	} else if push && !force {
		return fmt.Errorf("--force is required to clear the remote")
	}

	return nil
}
