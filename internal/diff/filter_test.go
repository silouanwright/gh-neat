package diff

import (
	"strings"
	"testing"

	"github.com/silouan-wright/gh-neat/internal/config"
)

func TestFilter_ShouldInclude(t *testing.T) {
	tests := []struct {
		name     string
		config   *config.Config
		path     string
		expected bool
	}{
		{
			name:     "exclude lock file by default",
			config:   config.DefaultConfig(),
			path:     "package-lock.json",
			expected: false,
		},
		{
			name:     "include regular file",
			config:   config.DefaultConfig(),
			path:     "src/index.js",
			expected: true,
		},
		{
			name: "include lock file when configured",
			config: &config.Config{
				DefaultExcludes:  []string{},
				IncludeLockFiles: true,
			},
			path:     "package-lock.json",
			expected: true,
		},
		{
			name: "exclude by pattern",
			config: &config.Config{
				DefaultExcludes: []string{},
				ExcludePatterns: []string{"*.min.js"},
			},
			path:     "bundle.min.js",
			expected: false,
		},
		{
			name: "only pattern match",
			config: &config.Config{
				DefaultExcludes: []string{},
				OnlyPatterns:    []string{"*.ts", "*.tsx"},
			},
			path:     "component.tsx",
			expected: true,
		},
		{
			name: "only pattern no match",
			config: &config.Config{
				DefaultExcludes: []string{},
				OnlyPatterns:    []string{"*.ts", "*.tsx"},
			},
			path:     "styles.css",
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			filter := NewFilter(tt.config)
			got := filter.ShouldInclude(tt.path)
			if got != tt.expected {
				t.Errorf("ShouldInclude(%q) = %v, want %v", tt.path, got, tt.expected)
			}
		})
	}
}

func TestFilter_FilterDiffContent(t *testing.T) {
	diffContent := `diff --git a/package-lock.json b/package-lock.json
index 1234567..8901234 100644
--- a/package-lock.json
+++ b/package-lock.json
@@ -1,3 +1,3 @@
-old lock content
+new lock content
diff --git a/src/index.js b/src/index.js
index 2345678..9012345 100644
--- a/src/index.js
+++ b/src/index.js
@@ -1,3 +1,3 @@
-console.log('old');
+console.log('new');`

	tests := []struct {
		name            string
		config          *config.Config
		expectedFiles   int
		expectedExclude int
		containsLock    bool
		containsIndex   bool
	}{
		{
			name:            "exclude lock file by default",
			config:          config.DefaultConfig(),
			expectedFiles:   1,
			expectedExclude: 1,
			containsLock:    false,
			containsIndex:   true,
		},
		{
			name: "include all files",
			config: &config.Config{
				DefaultExcludes:  []string{},
				IncludeLockFiles: true,
			},
			expectedFiles:   2,
			expectedExclude: 0,
			containsLock:    true,
			containsIndex:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			filter := NewFilter(tt.config)
			filtered, stats := filter.FilterDiffContent(diffContent)

			if stats.FilesShown != tt.expectedFiles {
				t.Errorf("FilesShown = %d, want %d", stats.FilesShown, tt.expectedFiles)
			}
			if stats.FilesExcluded != tt.expectedExclude {
				t.Errorf("FilesExcluded = %d, want %d", stats.FilesExcluded, tt.expectedExclude)
			}

			hasLock := strings.Contains(filtered, "package-lock.json")
			if hasLock != tt.containsLock {
				t.Errorf("contains package-lock.json = %v, want %v", hasLock, tt.containsLock)
			}

			hasIndex := strings.Contains(filtered, "src/index.js")
			if hasIndex != tt.containsIndex {
				t.Errorf("contains src/index.js = %v, want %v", hasIndex, tt.containsIndex)
			}
		})
	}
}