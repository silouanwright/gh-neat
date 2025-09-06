package diff

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"strings"
)

// GitExecutor handles git command execution
type GitExecutor struct{}

// NewGitExecutor creates a new git executor
func NewGitExecutor() *GitExecutor {
	return &GitExecutor{}
}

// GetBranchDiff gets the diff between two branches
func (g *GitExecutor) GetBranchDiff(ctx context.Context, base, head string, filter *Filter) (string, *Stats, error) {
	// Build git diff command
	args := []string{"diff", fmt.Sprintf("%s...%s", base, head)}
	
	// Add color flag based on config
	if filter.config.ColorMode == "always" {
		args = append(args, "--color=always")
	} else if filter.config.ColorMode == "never" {
		args = append(args, "--color=never")
	} else {
		args = append(args, "--color=auto")
	}

	// Execute git diff
	cmd := exec.CommandContext(ctx, "git", args...)
	var out bytes.Buffer
	var errBuf bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errBuf

	if err := cmd.Run(); err != nil {
		return "", nil, fmt.Errorf("git diff failed: %s", errBuf.String())
	}

	// Filter the diff content
	content, stats := filter.FilterDiffContent(out.String())
	return content, stats, nil
}

// GetUnstagedDiff gets the diff of unstaged changes
func (g *GitExecutor) GetUnstagedDiff(ctx context.Context, filter *Filter) (string, *Stats, error) {
	args := []string{"diff"}
	
	// Add color flag
	if filter.config.ColorMode == "always" {
		args = append(args, "--color=always")
	} else if filter.config.ColorMode == "never" {
		args = append(args, "--color=never")
	} else {
		args = append(args, "--color=auto")
	}

	cmd := exec.CommandContext(ctx, "git", args...)
	var out bytes.Buffer
	var errBuf bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errBuf

	if err := cmd.Run(); err != nil {
		return "", nil, fmt.Errorf("git diff failed: %s", errBuf.String())
	}

	// Filter the diff content
	content, stats := filter.FilterDiffContent(out.String())
	return content, stats, nil
}

// GetStagedDiff gets the diff of staged changes
func (g *GitExecutor) GetStagedDiff(ctx context.Context, filter *Filter) (string, *Stats, error) {
	args := []string{"diff", "--cached"}
	
	// Add color flag
	if filter.config.ColorMode == "always" {
		args = append(args, "--color=always")
	} else if filter.config.ColorMode == "never" {
		args = append(args, "--color=never")
	} else {
		args = append(args, "--color=auto")
	}

	cmd := exec.CommandContext(ctx, "git", args...)
	var out bytes.Buffer
	var errBuf bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errBuf

	if err := cmd.Run(); err != nil {
		return "", nil, fmt.Errorf("git diff failed: %s", errBuf.String())
	}

	// Filter the diff content
	content, stats := filter.FilterDiffContent(out.String())
	return content, stats, nil
}

// IsInGitRepo checks if we're in a git repository
func (g *GitExecutor) IsInGitRepo(ctx context.Context) bool {
	cmd := exec.CommandContext(ctx, "git", "rev-parse", "--git-dir")
	return cmd.Run() == nil
}

// GetBranchList gets a list of all branches
func (g *GitExecutor) GetBranchList(ctx context.Context) ([]string, error) {
	cmd := exec.CommandContext(ctx, "git", "branch", "-a")
	var out bytes.Buffer
	cmd.Stdout = &out

	if err := cmd.Run(); err != nil {
		return nil, err
	}

	lines := strings.Split(out.String(), "\n")
	var branches []string
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line != "" && !strings.HasPrefix(line, "*") {
			branches = append(branches, line)
		}
	}

	return branches, nil
}