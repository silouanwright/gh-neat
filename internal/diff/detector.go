package diff

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"strings"
)

// DiffType represents the type of diff to perform
type DiffType int

const (
	TypeUnknown DiffType = iota
	TypePR
	TypeBranch
	TypeUnstaged
)

// Detector detects the appropriate diff context
type Detector struct{}

// NewDetector creates a new detector
func NewDetector() *Detector {
	return &Detector{}
}

// Detect determines the diff type and target
func (d *Detector) Detect(ctx context.Context) (DiffType, string, error) {
	// Check if we're in a PR branch
	prNumber, err := d.getPRNumber(ctx)
	if err == nil && prNumber != "" {
		return TypePR, prNumber, nil
	}

	// Check if we have unstaged changes
	hasChanges, err := d.hasUnstagedChanges(ctx)
	if err == nil && hasChanges {
		return TypeUnstaged, "", nil
	}

	// Check if we have an upstream branch
	upstream, err := d.getUpstreamBranch(ctx)
	if err == nil && upstream != "" {
		return TypeBranch, upstream, nil
	}

	// Default to comparing with main/master
	defaultBase, err := d.getDefaultBaseBranch(ctx)
	if err == nil && defaultBase != "" {
		return TypeBranch, defaultBase, nil
	}

	return TypeUnknown, "", fmt.Errorf("unable to detect diff context")
}

// hasUnstagedChanges checks if there are unstaged changes
func (d *Detector) hasUnstagedChanges(ctx context.Context) (bool, error) {
	cmd := exec.CommandContext(ctx, "git", "diff", "--quiet")
	err := cmd.Run()
	// git diff --quiet returns exit code 1 if there are changes
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok && exitErr.ExitCode() == 1 {
			return true, nil
		}
		return false, err
	}
	return false, nil
}

// getPRNumber checks if current branch is associated with a PR
func (d *Detector) getPRNumber(ctx context.Context) (string, error) {
	cmd := exec.CommandContext(ctx, "gh", "pr", "view", "--json", "number", "-q", ".number")
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = nil // Suppress stderr

	if err := cmd.Run(); err != nil {
		return "", err
	}

	prNumber := strings.TrimSpace(out.String())
	if prNumber == "" {
		return "", fmt.Errorf("no PR found")
	}

	return prNumber, nil
}

// getUpstreamBranch gets the upstream branch for the current branch
func (d *Detector) getUpstreamBranch(ctx context.Context) (string, error) {
	cmd := exec.CommandContext(ctx, "git", "rev-parse", "--abbrev-ref", "--symbolic-full-name", "@{u}")
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = nil

	if err := cmd.Run(); err != nil {
		return "", err
	}

	upstream := strings.TrimSpace(out.String())
	if upstream == "" {
		return "", fmt.Errorf("no upstream branch")
	}

	// Extract branch name from origin/branch format
	parts := strings.Split(upstream, "/")
	if len(parts) > 1 {
		return parts[len(parts)-1], nil
	}

	return upstream, nil
}

// getDefaultBaseBranch determines the default base branch (main or master)
func (d *Detector) getDefaultBaseBranch(ctx context.Context) (string, error) {
	// Try main first
	cmd := exec.CommandContext(ctx, "git", "rev-parse", "--verify", "main")
	if err := cmd.Run(); err == nil {
		return "main", nil
	}

	// Try master
	cmd = exec.CommandContext(ctx, "git", "rev-parse", "--verify", "master")
	if err := cmd.Run(); err == nil {
		return "master", nil
	}

	// Try to get from remote
	cmd = exec.CommandContext(ctx, "git", "symbolic-ref", "refs/remotes/origin/HEAD")
	var out bytes.Buffer
	cmd.Stdout = &out
	if err := cmd.Run(); err == nil {
		ref := strings.TrimSpace(out.String())
		parts := strings.Split(ref, "/")
		if len(parts) > 0 {
			return parts[len(parts)-1], nil
		}
	}

	return "", fmt.Errorf("no default branch found")
}

// GetCurrentBranch gets the current branch name
func (d *Detector) GetCurrentBranch() (string, error) {
	cmd := exec.Command("git", "rev-parse", "--abbrev-ref", "HEAD")
	var out bytes.Buffer
	cmd.Stdout = &out

	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("failed to get current branch: %w", err)
	}

	branch := strings.TrimSpace(out.String())
	if branch == "" || branch == "HEAD" {
		return "", fmt.Errorf("not on a branch")
	}

	return branch, nil
}

// GetDefaultBranchComparison returns the default base and current branch for comparison
func (d *Detector) GetDefaultBranchComparison() (string, string, error) {
	current, err := d.GetCurrentBranch()
	if err != nil {
		return "", "", err
	}

	base, err := d.getDefaultBaseBranch(context.Background())
	if err != nil {
		return "", "", err
	}

	return base, current, nil
}