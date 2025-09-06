# gh-neat

A GitHub CLI extension that provides clean diffs by automatically excluding noise files like `package-lock.json`, `yarn.lock`, and other configurable patterns.

## Features

- 🎯 **Auto-detect context**: Automatically detects if you're in a PR branch or regular branch
- 🚫 **Smart filtering**: Excludes lock files and other noise by default
- ⚙️ **Configurable**: Customize exclusion patterns via flags or config files
- 🔄 **PR & branch diffs**: Unified interface for both PR diffs and git branch diffs
- 🎨 **Color support**: Preserves diff colors with configurable output

## Installation

```bash
gh extension install silouan-wright/gh-neat
```

## Usage

### Basic Commands

```bash
# Auto-detect context (PR or branch)
gh neat

# View specific PR
gh neat pr 1234
gh neat pr https://github.com/org/repo/pull/1234

# Compare branches
gh neat branch main..feature
gh neat branch main  # compares with current branch
```

### With Options

```bash
# Exclude additional patterns
gh neat --exclude="*.min.js,dist/*"

# Include lock files (override default)
gh neat pr 1234 --include-lock-files

# Only show specific file types
gh neat pr 1234 --only="*.ts,*.tsx"

# Show only file names
gh neat --name-only

# Show verbose output with statistics
gh neat --verbose
```

## Default Exclusions

By default, gh-neat excludes the following files:

- `package-lock.json`
- `yarn.lock`
- `pnpm-lock.yaml`
- `composer.lock`
- `Gemfile.lock`
- `poetry.lock`
- `Cargo.lock`
- `go.sum`
- `*.min.js`
- `*.min.css`

Use `--include-lock-files` to include lock files, or `--no-default-excludes` to disable all default exclusions.

## Configuration

Create a `.gh-neat.yml` file in your project or home directory:

```yaml
# .gh-neat.yml
exclude:
  - "*.generated.ts"
  - "dist/*"
  - "build/*"
  - "vendor/*"

include_lock_files: false
default_base_branch: develop  # instead of main
color_mode: auto  # auto, always, or never
```

Configuration file locations (searched in order):
1. `.gh-neat.yml` or `.gh-neat.yaml` in current directory
2. `.github/neat.yml` or `.github/neat.yaml` in project root
3. `~/.gh-neat.yml` or `~/.gh-neat.yaml` in home directory

## Examples

### Development Workflow

```bash
# Working on a feature branch
git checkout -b feature/new-component

# Make changes...

# View clean diff against main
gh neat branch main

# Create PR
gh pr create

# View PR diff without noise
gh neat
```

### Code Review

```bash
# Review a specific PR
gh neat pr 1234 --verbose

# Focus on TypeScript changes only
gh neat pr 1234 --only="*.ts,*.tsx"

# Exclude test files
gh neat pr 1234 --exclude="*.test.js,*.spec.ts"
```

### Large Diffs

```bash
# Save diff to file
gh neat pr 1234 --output diffs/

# Show statistics only
gh neat pr 1234 --stat

# List changed files only
gh neat pr 1234 --name-only
```

## Flags

| Flag | Short | Description |
|------|-------|-------------|
| `--exclude` | `-e` | Additional patterns to exclude (comma-separated) |
| `--include-lock-files` | `-i` | Don't exclude lock files |
| `--only` | | Only show files matching these patterns |
| `--name-only` | | Only show file names |
| `--stat` | | Show diff statistics |
| `--no-default-excludes` | | Don't use any default exclusions |
| `--color` | | Control color output (auto\|always\|never) |
| `--verbose` | `-v` | Show verbose output including excluded files |
| `--output` | `-o` | Output directory for diff files |
| `--config` | `-c` | Path to config file |
| `--dry-run` | | Show what would be done without executing |

## License

MIT

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.