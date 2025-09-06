package cmd

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/cli/go-gh/v2/pkg/repository"
	"github.com/silouan-wright/gh-neat/internal/config"
	"github.com/silouan-wright/gh-neat/internal/diff"
	"github.com/silouan-wright/gh-neat/internal/github"
	"github.com/spf13/cobra"
)

var (
	excludePatterns     []string
	includeLockFiles    bool
	onlyPatterns        []string
	nameOnly            bool
	stat                bool
	noDefaultExcludes   bool
	colorMode           string
	verbose             bool
	outputDir           string
	configFile          string
	dryRun              bool
)

// runRoot handles the main command when called without subcommands
func runRoot(cmd *cobra.Command, args []string) error {
	return runNeat(cmd, args)
}

var prCmd = &cobra.Command{
	Use:   "pr [number|url]",
	Short: "View PR diff with automatic filtering",
	Args:  cobra.ExactArgs(1),
	RunE:  runPRDiff,
}

var branchCmd = &cobra.Command{
	Use:   "branch [base]..[head] | [base]",
	Short: "View branch diff with automatic filtering",
	Args:  cobra.RangeArgs(0, 1),
	RunE:  runBranchDiff,
}

func init() {
	rootCmd.AddCommand(prCmd)
	rootCmd.AddCommand(branchCmd)

	// Add flags to all diff commands
	for _, cmd := range []*cobra.Command{rootCmd, prCmd, branchCmd} {
		cmd.Flags().StringSliceVarP(&excludePatterns, "exclude", "e", []string{}, "Additional patterns to exclude (comma-separated)")
		cmd.Flags().BoolVarP(&includeLockFiles, "include-lock-files", "i", false, "Don't exclude lock files")
		cmd.Flags().StringSliceVar(&onlyPatterns, "only", []string{}, "Only show files matching these patterns")
		cmd.Flags().BoolVar(&nameOnly, "name-only", false, "Only show file names")
		cmd.Flags().BoolVar(&stat, "stat", false, "Show diff statistics")
		cmd.Flags().BoolVar(&noDefaultExcludes, "no-default-excludes", false, "Don't use any default exclusions")
		cmd.Flags().StringVar(&colorMode, "color", "auto", "Control color output (auto|always|never)")
		cmd.Flags().BoolVarP(&verbose, "verbose", "v", false, "Show verbose output including excluded files")
		cmd.Flags().StringVarP(&outputDir, "output", "o", "", "Output directory for diff files")
		cmd.Flags().StringVarP(&configFile, "config", "c", "", "Path to config file")
		cmd.Flags().BoolVar(&dryRun, "dry-run", false, "Show what would be done without executing")
	}
}

func runNeat(cmd *cobra.Command, args []string) error {
	ctx := context.Background()

	// If arguments provided, parse them
	if len(args) > 0 {
		if args[0] == "pr" && len(args) > 1 {
			return runPRDiff(cmd, args[1:])
		}
		if args[0] == "branch" {
			return runBranchDiff(cmd, args[1:])
		}
		// If it's not a subcommand, treat it as a branch spec
		return executeBranchDiff(ctx, args[0])
	}

	// Auto-detect context
	detector := diff.NewDetector()
	diffType, target, err := detector.Detect(ctx)
	if err != nil {
		// If auto-detection fails, show unstaged changes
		return executeUnstagedDiff(ctx)
	}

	switch diffType {
	case diff.TypePR:
		return executePRDiff(ctx, target)
	case diff.TypeBranch:
		return executeBranchDiff(ctx, target)
	case diff.TypeUnstaged:
		return executeUnstagedDiff(ctx)
	default:
		// Default to showing unstaged changes
		return executeUnstagedDiff(ctx)
	}
}

func runPRDiff(cmd *cobra.Command, args []string) error {
	if len(args) != 1 {
		return fmt.Errorf("pr command requires exactly one argument (PR number or URL)")
	}
	
	ctx := context.Background()
	return executePRDiff(ctx, args[0])
}

func runBranchDiff(cmd *cobra.Command, args []string) error {
	ctx := context.Background()
	
	var branchSpec string
	if len(args) == 0 {
		// Auto-detect current branch and compare with main/master
		branchSpec = ""
	} else {
		branchSpec = args[0]
	}
	
	return executeBranchDiff(ctx, branchSpec)
}

func executePRDiff(ctx context.Context, prTarget string) error {
	// Load configuration
	cfg, err := loadConfig()
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	// Parse PR number or URL
	prNumber, repo, err := parsePRTarget(prTarget)
	if err != nil {
		return err
	}

	if verbose {
		fmt.Fprintf(os.Stderr, "Fetching PR #%s from %s/%s...\n", prNumber, repo.Owner, repo.Name)
	}

	// Create GitHub client
	ghClient, err := github.NewClient()
	if err != nil {
		return fmt.Errorf("failed to create GitHub client: %w", err)
	}

	// Create diff filter
	filter := diff.NewFilter(cfg)
	
	// Get and filter PR diff
	diffContent, stats, err := ghClient.GetPRDiff(ctx, repo.Owner, repo.Name, prNumber, filter)
	if err != nil {
		return fmt.Errorf("failed to get PR diff: %w", err)
	}

	// Output results
	return outputDiff(diffContent, stats)
}

func executeBranchDiff(ctx context.Context, branchSpec string) error {
	// Load configuration
	cfg, err := loadConfig()
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	// Parse branch specification
	base, head, err := parseBranchSpec(branchSpec)
	if err != nil {
		return err
	}

	if verbose {
		fmt.Fprintf(os.Stderr, "Comparing %s...%s\n", base, head)
	}

	// Create diff filter
	filter := diff.NewFilter(cfg)
	
	// Get and filter branch diff
	executor := diff.NewGitExecutor()
	diffContent, stats, err := executor.GetBranchDiff(ctx, base, head, filter)
	if err != nil {
		return fmt.Errorf("failed to get branch diff: %w", err)
	}

	// Output results
	return outputDiff(diffContent, stats)
}

func loadConfig() (*config.Config, error) {
	cfg := config.DefaultConfig()
	
	// Override with flags
	if noDefaultExcludes {
		cfg.DefaultExcludes = []string{}
	}
	if includeLockFiles {
		cfg.IncludeLockFiles = true
	}
	if len(excludePatterns) > 0 {
		cfg.ExcludePatterns = append(cfg.ExcludePatterns, excludePatterns...)
	}
	if len(onlyPatterns) > 0 {
		cfg.OnlyPatterns = onlyPatterns
	}
	
	// Load from config file if specified
	if configFile != "" {
		fileCfg, err := config.LoadFromFile(configFile)
		if err != nil {
			return nil, fmt.Errorf("failed to load config file: %w", err)
		}
		cfg.Merge(fileCfg)
	}
	
	return cfg, nil
}

func parsePRTarget(target string) (string, repository.Repository, error) {
	// Check if it's a URL
	if strings.HasPrefix(target, "http") {
		// Parse GitHub PR URL
		parts := strings.Split(target, "/")
		if len(parts) < 7 || parts[5] != "pull" {
			return "", repository.Repository{}, fmt.Errorf("invalid PR URL format")
		}
		
		owner := parts[3]
		name := parts[4]
		prNumber := parts[6]
		
		repo := repository.Repository{Owner: owner, Name: name}
		return prNumber, repo, nil
	}
	
	// It's a PR number, get current repo
	repo, err := repository.Current()
	if err != nil {
		return "", repository.Repository{}, fmt.Errorf("failed to get current repository: %w", err)
	}
	
	return target, repo, nil
}

func parseBranchSpec(spec string) (string, string, error) {
	if spec == "" {
		// Auto-detect current branch and default base
		detector := diff.NewDetector()
		return detector.GetDefaultBranchComparison()
	}
	
	// Check for .. separator
	if strings.Contains(spec, "..") {
		parts := strings.Split(spec, "..")
		if len(parts) != 2 {
			return "", "", fmt.Errorf("invalid branch specification: %s", spec)
		}
		return parts[0], parts[1], nil
	}
	
	// Single branch specified, compare with current
	detector := diff.NewDetector()
	currentBranch, err := detector.GetCurrentBranch()
	if err != nil {
		return "", "", err
	}
	
	return spec, currentBranch, nil
}

func executeUnstagedDiff(ctx context.Context) error {
	// Load configuration
	cfg, err := loadConfig()
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	if verbose {
		fmt.Fprintf(os.Stderr, "Showing unstaged changes...\n")
	}

	// Create diff filter
	filter := diff.NewFilter(cfg)
	
	// Get and filter unstaged diff
	executor := diff.NewGitExecutor()
	diffContent, stats, err := executor.GetUnstagedDiff(ctx, filter)
	if err != nil {
		return fmt.Errorf("failed to get unstaged diff: %w", err)
	}

	// Output results
	return outputDiff(diffContent, stats)
}

func outputDiff(content string, stats *diff.Stats) error {
	// Output to file if specified
	if outputDir != "" {
		fileName := fmt.Sprintf("%s/diff-%d.patch", outputDir, os.Getpid())
		if err := os.MkdirAll(outputDir, 0755); err != nil {
			return fmt.Errorf("failed to create output directory: %w", err)
		}
		if err := os.WriteFile(fileName, []byte(content), 0644); err != nil {
			return fmt.Errorf("failed to write diff file: %w", err)
		}
		fmt.Fprintf(os.Stderr, "Diff written to %s\n", fileName)
	}
	
	// Show stats if requested
	if verbose && stats != nil {
		fmt.Fprintf(os.Stderr, "\n=== Diff Statistics ===\n")
		fmt.Fprintf(os.Stderr, "Files shown: %d\n", stats.FilesShown)
		fmt.Fprintf(os.Stderr, "Files excluded: %d\n", stats.FilesExcluded)
		if len(stats.ExcludedFiles) > 0 && verbose {
			fmt.Fprintf(os.Stderr, "Excluded files:\n")
			for _, f := range stats.ExcludedFiles {
				fmt.Fprintf(os.Stderr, "  - %s\n", f)
			}
		}
		fmt.Fprintf(os.Stderr, "======================\n\n")
	}
	
	// Output diff content
	if !nameOnly {
		fmt.Print(content)
	} else {
		// Extract and print only file names
		lines := strings.Split(content, "\n")
		for _, line := range lines {
			if strings.HasPrefix(line, "diff --git") {
				parts := strings.Fields(line)
				if len(parts) >= 3 {
					fileName := strings.TrimPrefix(parts[2], "a/")
					fmt.Println(fileName)
				}
			}
		}
	}
	
	return nil
}