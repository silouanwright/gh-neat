package github

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"strings"

	"github.com/cli/go-gh/v2/pkg/api"
	"github.com/silouan-wright/gh-neat/internal/diff"
)

// Client interfaces with GitHub via gh CLI
type Client struct {
	ghClient *api.RESTClient
}

// NewClient creates a new GitHub client
func NewClient() (*Client, error) {
	ghClient, err := api.DefaultRESTClient()
	if err != nil {
		return nil, fmt.Errorf("failed to create GitHub client: %w", err)
	}

	return &Client{
		ghClient: ghClient,
	}, nil
}

// GetPRDiff gets the diff for a pull request
func (c *Client) GetPRDiff(ctx context.Context, owner, repo, prNumber string, filter *diff.Filter) (string, *diff.Stats, error) {
	// Use gh CLI to get PR diff
	args := []string{"pr", "diff", prNumber}
	
	// Add color flag
	if filter != nil && filter.GetConfig() != nil {
		switch filter.GetConfig().ColorMode {
		case "always":
			args = append(args, "--color", "always")
		case "never":
			args = append(args, "--color", "never")
		default:
			// auto is default
		}
	}

	// Add repo flag if specified
	if owner != "" && repo != "" {
		args = append(args, "-R", fmt.Sprintf("%s/%s", owner, repo))
	}

	cmd := exec.CommandContext(ctx, "gh", args...)
	var out bytes.Buffer
	var errBuf bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errBuf

	if err := cmd.Run(); err != nil {
		return "", nil, fmt.Errorf("failed to get PR diff: %s", errBuf.String())
	}

	// Filter the diff content
	if filter != nil {
		content, stats := filter.FilterDiffContent(out.String())
		return content, stats, nil
	}

	return out.String(), nil, nil
}

// GetPRInfo gets information about a pull request
func (c *Client) GetPRInfo(ctx context.Context, owner, repo, prNumber string) (map[string]interface{}, error) {
	endpoint := fmt.Sprintf("repos/%s/%s/pulls/%s", owner, repo, prNumber)
	
	var result map[string]interface{}
	err := c.ghClient.Get(endpoint, &result)
	if err != nil {
		return nil, fmt.Errorf("failed to get PR info: %w", err)
	}

	return result, nil
}

// ListPRFiles lists files changed in a pull request
func (c *Client) ListPRFiles(ctx context.Context, owner, repo, prNumber string) ([]string, error) {
	args := []string{"pr", "diff", prNumber, "--name-only"}
	
	// Add repo flag if specified
	if owner != "" && repo != "" {
		args = append(args, "-R", fmt.Sprintf("%s/%s", owner, repo))
	}

	cmd := exec.CommandContext(ctx, "gh", args...)
	var out bytes.Buffer
	var errBuf bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errBuf

	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("failed to list PR files: %s", errBuf.String())
	}

	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	var files []string
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line != "" {
			files = append(files, line)
		}
	}

	return files, nil
}

// GetCurrentPR gets the PR associated with the current branch
func (c *Client) GetCurrentPR(ctx context.Context) (string, error) {
	cmd := exec.CommandContext(ctx, "gh", "pr", "view", "--json", "number", "-q", ".number")
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = nil // Suppress stderr

	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("no PR associated with current branch")
	}

	prNumber := strings.TrimSpace(out.String())
	if prNumber == "" {
		return "", fmt.Errorf("no PR found")
	}

	return prNumber, nil
}