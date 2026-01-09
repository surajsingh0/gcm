package git

import (
	"bytes"
	"errors"
	"os/exec"
	"strings"
)

// FileChange represents a changed file in git status
type FileChange struct {
	Status   string // M, A, D, R, etc.
	Path     string
	OldPath  string // For renames
	IsStaged bool
}

// Collector gathers git information from the repository
type Collector struct {
	workDir string
}

// NewCollector creates a new git collector
func NewCollector(workDir string) *Collector {
	if workDir == "" {
		workDir = "."
	}
	return &Collector{workDir: workDir}
}

// execGit runs a git command and returns the output
func (c *Collector) execGit(args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = c.workDir

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	if err != nil {
		errMsg := strings.TrimSpace(stderr.String())
		if errMsg == "" {
			errMsg = err.Error()
		}
		return "", errors.New(errMsg)
	}

	return stdout.String(), nil
}

// GetStagedDiff returns the diff of staged changes
func (c *Collector) GetStagedDiff() (string, error) {
	return c.execGit("diff", "--staged")
}

// GetFullDiff returns the diff of all changes (staged + unstaged + untracked info)
// For repos with no commits yet, it combines staged diff with file listing
func (c *Collector) GetFullDiff() (string, error) {
	var result strings.Builder

	// Check if HEAD exists (has at least one commit)
	_, headErr := c.execGit("rev-parse", "HEAD")

	if headErr == nil {
		// Has commits - use git diff HEAD
		diff, err := c.execGit("diff", "HEAD")
		if err != nil {
			return "", err
		}
		result.WriteString(diff)
	} else {
		// No commits yet - combine staged diff with unstaged
		staged, _ := c.GetStagedDiff()
		unstaged, _ := c.GetUnstagedDiff()
		result.WriteString(staged)
		result.WriteString("\n")
		result.WriteString(unstaged)
	}

	// Also include untracked files list
	untrackedFiles := c.getUntrackedFiles()
	if len(untrackedFiles) > 0 {
		result.WriteString("\n\n--- Untracked (new) files ---\n")
		for _, f := range untrackedFiles {
			result.WriteString("+ new file: " + f + "\n")
		}
	}

	if strings.TrimSpace(result.String()) == "" {
		return "", nil
	}

	return result.String(), nil
}

// getUntrackedFiles returns a list of untracked file paths
func (c *Collector) getUntrackedFiles() []string {
	output, err := c.execGit("ls-files", "--others", "--exclude-standard")
	if err != nil {
		return nil
	}

	var files []string
	for _, line := range strings.Split(output, "\n") {
		line = strings.TrimSpace(line)
		if line != "" {
			files = append(files, line)
		}
	}
	return files
}

// GetUnstagedDiff returns the diff of unstaged changes only
func (c *Collector) GetUnstagedDiff() (string, error) {
	return c.execGit("diff")
}

// GetStatus returns the current git status in porcelain format
func (c *Collector) GetStatus() ([]FileChange, error) {
	output, err := c.execGit("status", "--porcelain", "-u")
	if err != nil {
		return nil, err
	}

	var changes []FileChange
	lines := strings.Split(output, "\n")

	for _, line := range lines {
		if len(line) < 3 {
			continue
		}

		staged := line[0]
		unstaged := line[1]
		path := strings.TrimSpace(line[3:])

		// Handle renames (R  old -> new)
		var oldPath string
		if strings.Contains(path, " -> ") {
			parts := strings.Split(path, " -> ")
			oldPath = parts[0]
			path = parts[1]
		}

		// Add staged change
		if staged != ' ' && staged != '?' {
			changes = append(changes, FileChange{
				Status:   string(staged),
				Path:     path,
				OldPath:  oldPath,
				IsStaged: true,
			})
		}

		// Add unstaged change
		if unstaged != ' ' && unstaged != '?' {
			changes = append(changes, FileChange{
				Status:   string(unstaged),
				Path:     path,
				OldPath:  oldPath,
				IsStaged: false,
			})
		}

		// Untracked files
		if staged == '?' {
			changes = append(changes, FileChange{
				Status:   "?",
				Path:     path,
				IsStaged: false,
			})
		}
	}

	return changes, nil
}

// GetBranchName returns the current branch name
func (c *Collector) GetBranchName() (string, error) {
	output, err := c.execGit("branch", "--show-current")
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(output), nil
}

// GetRecentCommits returns the last n commit messages
func (c *Collector) GetRecentCommits(n int) ([]string, error) {
	output, err := c.execGit("log", "--oneline", "-n", string(rune('0'+n)))
	if err != nil {
		return nil, err
	}

	var commits []string
	lines := strings.Split(strings.TrimSpace(output), "\n")
	for _, line := range lines {
		if line != "" {
			commits = append(commits, line)
		}
	}
	return commits, nil
}

// Commit creates a commit with the given message
func (c *Collector) Commit(message string) error {
	_, err := c.execGit("commit", "-m", message)
	return err
}

// HasStagedChanges checks if there are any staged changes
func (c *Collector) HasStagedChanges() (bool, error) {
	diff, err := c.GetStagedDiff()
	if err != nil {
		return false, err
	}
	return strings.TrimSpace(diff) != "", nil
}

// IsGitRepository checks if the current directory is a git repository
func (c *Collector) IsGitRepository() bool {
	_, err := c.execGit("rev-parse", "--git-dir")
	return err == nil
}
