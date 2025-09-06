package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var (
	version = "dev"
	commit  = "none"
	date    = "unknown"
)

var rootCmd = &cobra.Command{
	Use:   "gh-neat [pr-number | branch-spec]",
	Short: "Clean diff viewer for GitHub PRs and git branches",
	Long: `gh-neat provides a unified interface for viewing diffs while automatically
excluding noise files like package-lock.json, yarn.lock, and other configurable patterns.

Examples:
  # View current PR without lock files (auto-detect)
  gh neat

  # View specific PR
  gh neat pr 1234
  gh neat pr https://github.com/org/repo/pull/1234

  # Compare branches
  gh neat branch main..feature
  gh neat branch main  # compares with current branch

  # With options
  gh neat --exclude="*.min.js,dist/*"
  gh neat pr 1234 --include-lock-files
  gh neat pr 1234 --only="*.ts,*.tsx"`,
	Version: fmt.Sprintf("%s (commit: %s, built: %s)", version, commit, date),
	RunE: runRoot,
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.CompletionOptions.DisableDefaultCmd = true
	rootCmd.SetVersionTemplate("gh-neat version {{.Version}}\n")
}