package config

import (
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// Config represents the configuration for gh-neat
type Config struct {
	DefaultExcludes  []string `yaml:"default_excludes,omitempty"`
	ExcludePatterns  []string `yaml:"exclude,omitempty"`
	OnlyPatterns     []string `yaml:"only,omitempty"`
	IncludeLockFiles bool     `yaml:"include_lock_files,omitempty"`
	DefaultBaseBranch string  `yaml:"default_base_branch,omitempty"`
	ColorMode        string   `yaml:"color_mode,omitempty"`
}

// DefaultConfig returns the default configuration
func DefaultConfig() *Config {
	return &Config{
		DefaultExcludes: []string{
			"package-lock.json",
			"yarn.lock",
			"pnpm-lock.yaml",
			"composer.lock",
			"Gemfile.lock",
			"poetry.lock",
			"Cargo.lock",
			"go.sum",
			"*.min.js",
			"*.min.css",
		},
		ExcludePatterns: []string{},
		OnlyPatterns:    []string{},
		IncludeLockFiles: false,
		DefaultBaseBranch: "main",
		ColorMode: "auto",
	}
}

// LoadFromFile loads configuration from a YAML file
func LoadFromFile(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}

// FindConfigFile searches for config files in standard locations
func FindConfigFile() (string, error) {
	locations := []string{
		".gh-neat.yml",
		".gh-neat.yaml",
		".github/neat.yml",
		".github/neat.yaml",
	}

	cwd, err := os.Getwd()
	if err != nil {
		return "", err
	}

	// Check current directory and parent directories
	for dir := cwd; dir != "/" && dir != ""; dir = filepath.Dir(dir) {
		for _, loc := range locations {
			path := filepath.Join(dir, loc)
			if _, err := os.Stat(path); err == nil {
				return path, nil
			}
		}
	}

	// Check home directory
	home, err := os.UserHomeDir()
	if err == nil {
		for _, loc := range []string{".gh-neat.yml", ".gh-neat.yaml"} {
			path := filepath.Join(home, loc)
			if _, err := os.Stat(path); err == nil {
				return path, nil
			}
		}
	}

	return "", os.ErrNotExist
}

// Merge merges another config into this one
func (c *Config) Merge(other *Config) {
	if other == nil {
		return
	}

	if len(other.DefaultExcludes) > 0 {
		c.DefaultExcludes = other.DefaultExcludes
	}
	if len(other.ExcludePatterns) > 0 {
		c.ExcludePatterns = append(c.ExcludePatterns, other.ExcludePatterns...)
	}
	if len(other.OnlyPatterns) > 0 {
		c.OnlyPatterns = other.OnlyPatterns
	}
	if other.IncludeLockFiles {
		c.IncludeLockFiles = other.IncludeLockFiles
	}
	if other.DefaultBaseBranch != "" {
		c.DefaultBaseBranch = other.DefaultBaseBranch
	}
	if other.ColorMode != "" {
		c.ColorMode = other.ColorMode
	}
}

// GetAllExcludes returns all exclude patterns (default + custom)
func (c *Config) GetAllExcludes() []string {
	if c.IncludeLockFiles {
		// Filter out lock files from default excludes
		filtered := []string{}
		lockFiles := map[string]bool{
			"package-lock.json": true,
			"yarn.lock":         true,
			"pnpm-lock.yaml":    true,
			"composer.lock":     true,
			"Gemfile.lock":      true,
			"poetry.lock":       true,
			"Cargo.lock":        true,
			"go.sum":            true,
		}
		for _, pattern := range c.DefaultExcludes {
			if !lockFiles[pattern] {
				filtered = append(filtered, pattern)
			}
		}
		return append(filtered, c.ExcludePatterns...)
	}
	return append(c.DefaultExcludes, c.ExcludePatterns...)
}