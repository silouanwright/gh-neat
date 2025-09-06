package diff

import (
	"path/filepath"
	"strings"

	"github.com/silouan-wright/gh-neat/internal/config"
)

// Filter handles filtering of diff content
type Filter struct {
	config *config.Config
	stats  *Stats
}

// Stats tracks filtering statistics
type Stats struct {
	FilesShown    int
	FilesExcluded int
	ExcludedFiles []string
}

// NewFilter creates a new diff filter
func NewFilter(cfg *config.Config) *Filter {
	return &Filter{
		config: cfg,
		stats: &Stats{
			ExcludedFiles: []string{},
		},
	}
}

// ShouldInclude checks if a file should be included in the diff
func (f *Filter) ShouldInclude(path string) bool {
	// Check only patterns first
	if len(f.config.OnlyPatterns) > 0 {
		matched := false
		for _, pattern := range f.config.OnlyPatterns {
			if match, _ := filepath.Match(pattern, filepath.Base(path)); match {
				matched = true
				break
			}
		}
		if !matched {
			f.stats.FilesExcluded++
			f.stats.ExcludedFiles = append(f.stats.ExcludedFiles, path)
			return false
		}
	}

	// Check exclude patterns
	for _, pattern := range f.config.GetAllExcludes() {
		// Check exact match
		if filepath.Base(path) == pattern {
			f.stats.FilesExcluded++
			f.stats.ExcludedFiles = append(f.stats.ExcludedFiles, path)
			return false
		}
		// Check glob pattern
		if match, _ := filepath.Match(pattern, filepath.Base(path)); match {
			f.stats.FilesExcluded++
			f.stats.ExcludedFiles = append(f.stats.ExcludedFiles, path)
			return false
		}
		// Check if path contains pattern (for directory exclusions)
		if strings.Contains(path, pattern) {
			f.stats.FilesExcluded++
			f.stats.ExcludedFiles = append(f.stats.ExcludedFiles, path)
			return false
		}
	}

	f.stats.FilesShown++
	return true
}

// FilterDiffContent filters a diff string
func (f *Filter) FilterDiffContent(content string) (string, *Stats) {
	lines := strings.Split(content, "\n")
	var result []string
	var currentFile string
	var currentChunk []string
	includeCurrentChunk := true

	for _, line := range lines {
		// Check for new file header
		if strings.HasPrefix(line, "diff --git") {
			// Process previous chunk
			if includeCurrentChunk && len(currentChunk) > 0 {
				result = append(result, currentChunk...)
			}
			
			// Extract file path
			parts := strings.Fields(line)
			if len(parts) >= 3 {
				currentFile = strings.TrimPrefix(parts[2], "a/")
				includeCurrentChunk = f.ShouldInclude(currentFile)
			}
			
			// Start new chunk
			currentChunk = []string{line}
		} else {
			currentChunk = append(currentChunk, line)
		}
	}

	// Process last chunk
	if includeCurrentChunk && len(currentChunk) > 0 {
		result = append(result, currentChunk...)
	}

	return strings.Join(result, "\n"), f.stats
}

// GetStats returns the filtering statistics
func (f *Filter) GetStats() *Stats {
	return f.stats
}

// GetConfig returns the filter's configuration
func (f *Filter) GetConfig() *config.Config {
	return f.config
}