package processor

import (
	"fmt"
	"regexp"
	"strings"
)

// FileStats holds per-file change information
type FileStats struct {
	Path       string
	Insertions int
	Deletions  int
	IsNew      bool // True if untracked/new file
}

// ProcessedDiff contains the processed diff information
type ProcessedDiff struct {
	Content        string      // The processed diff content
	FileCount      int         // Number of files changed
	Insertions     int         // Total lines added
	Deletions      int         // Total lines deleted
	TruncatedFiles []string    // Files that were summarized due to size
	Files          []string    // List of changed file paths (deprecated, use FileStats)
	UntrackedFiles []string    // List of new/untracked file paths (deprecated, use FileStats)
	FileStatsList  []FileStats // Per-file statistics
}

// Processor handles diff processing and truncation
type Processor struct {
	maxTokens int
}

// NewProcessor creates a new diff processor
func NewProcessor(maxTokens int) *Processor {
	return &Processor{maxTokens: maxTokens}
}

// Process processes the raw diff and returns a structured result
func (p *Processor) Process(rawDiff string) *ProcessedDiff {
	result := &ProcessedDiff{}

	if strings.TrimSpace(rawDiff) == "" {
		return result
	}

	// Check for untracked files section and extract them
	untrackedMarker := "--- Untracked (new) files ---"
	if idx := strings.Index(rawDiff, untrackedMarker); idx != -1 {
		untrackedSection := rawDiff[idx:]
		rawDiff = rawDiff[:idx] // Remove untracked section from diff

		// Parse untracked files
		for _, line := range strings.Split(untrackedSection, "\n") {
			if strings.HasPrefix(line, "+ new file: ") {
				fileName := strings.TrimPrefix(line, "+ new file: ")
				result.UntrackedFiles = append(result.UntrackedFiles, strings.TrimSpace(fileName))
			}
		}
	}

	// Parse diff into file chunks
	files := p.splitByFile(rawDiff)
	result.FileCount = len(files) + len(result.UntrackedFiles)

	var processedChunks []string
	totalChars := 0
	maxCharsPerFile := p.maxTokens * 4 / max(len(files), 1) // Rough chars per file

	for _, file := range files {
		fileName := p.extractFileName(file)
		if fileName != "unknown" {
			result.Files = append(result.Files, fileName)
		}

		// Count insertions/deletions for this file
		ins, del := p.countChanges(file)
		result.Insertions += ins
		result.Deletions += del

		// Add to FileStatsList
		if fileName != "unknown" {
			result.FileStatsList = append(result.FileStatsList, FileStats{
				Path:       fileName,
				Insertions: ins,
				Deletions:  del,
				IsNew:      false,
			})
		}

		// Check if file needs truncation
		if len(file) > maxCharsPerFile {
			// Summarize large files
			summary := p.summarizeFile(fileName, ins, del, file)
			processedChunks = append(processedChunks, summary)
			result.TruncatedFiles = append(result.TruncatedFiles, fileName)
			totalChars += len(summary)
		} else {
			processedChunks = append(processedChunks, file)
			totalChars += len(file)
		}

		// Stop if we've exceeded total limit
		if totalChars > p.maxTokens*4 {
			remaining := len(files) - len(processedChunks)
			if remaining > 0 {
				processedChunks = append(processedChunks,
					fmt.Sprintf("\n... and %d more files (truncated for size)", remaining))
			}
			break
		}
	}

	// Add untracked files info to content and FileStatsList
	if len(result.UntrackedFiles) > 0 {
		processedChunks = append(processedChunks, "\n--- New files (untracked) ---")
		for _, f := range result.UntrackedFiles {
			processedChunks = append(processedChunks, "+ new file: "+f)
			// Add to FileStatsList as new file (lines unknown, marked with -1)
			result.FileStatsList = append(result.FileStatsList, FileStats{
				Path:       f,
				Insertions: -1, // -1 indicates unknown/new file
				Deletions:  0,
				IsNew:      true,
			})
		}
	}

	result.Content = strings.Join(processedChunks, "\n")
	return result
}

// splitByFile splits the diff into individual file chunks
func (p *Processor) splitByFile(diff string) []string {
	// Split by "diff --git" markers
	parts := strings.Split(diff, "diff --git")
	var files []string

	for i, part := range parts {
		if strings.TrimSpace(part) == "" {
			continue
		}
		if i > 0 {
			part = "diff --git" + part
		}
		files = append(files, part)
	}

	return files
}

// extractFileName extracts the file name from a diff chunk
func (p *Processor) extractFileName(chunk string) string {
	// Look for +++ b/filename pattern
	re := regexp.MustCompile(`\+\+\+ b/(.+)`)
	matches := re.FindStringSubmatch(chunk)
	if len(matches) > 1 {
		return matches[1]
	}

	// Fallback: look for diff --git a/file b/file
	re = regexp.MustCompile(`diff --git a/(.+) b/`)
	matches = re.FindStringSubmatch(chunk)
	if len(matches) > 1 {
		return matches[1]
	}

	return "unknown"
}

// countChanges counts insertions and deletions in a diff chunk
func (p *Processor) countChanges(chunk string) (insertions, deletions int) {
	lines := strings.Split(chunk, "\n")
	inHunk := false

	for _, line := range lines {
		if strings.HasPrefix(line, "@@") {
			inHunk = true
			continue
		}
		if !inHunk {
			continue
		}
		if strings.HasPrefix(line, "+") && !strings.HasPrefix(line, "+++") {
			insertions++
		} else if strings.HasPrefix(line, "-") && !strings.HasPrefix(line, "---") {
			deletions++
		}
	}

	return
}

// summarizeFile creates a summary for a large file
func (p *Processor) summarizeFile(fileName string, insertions, deletions int, chunk string) string {
	// Extract the header and first few hunks
	lines := strings.Split(chunk, "\n")
	var summary strings.Builder

	hunkCount := 0
	linesWritten := 0
	maxLines := 30 // Keep first 30 lines of context

	for _, line := range lines {
		if strings.HasPrefix(line, "@@") {
			hunkCount++
			if hunkCount > 2 { // Only keep first 2 hunks
				break
			}
		}
		summary.WriteString(line)
		summary.WriteString("\n")
		linesWritten++

		if linesWritten >= maxLines {
			break
		}
	}

	summary.WriteString(fmt.Sprintf("\n... [%s: +%d/-%d lines, truncated for size]\n",
		fileName, insertions, deletions))

	return summary.String()
}

// FormatStats returns a human-readable stats summary
func (p *ProcessedDiff) FormatStats() string {
	if p.FileCount == 0 {
		return "No changes"
	}

	return fmt.Sprintf("%d file(s) changed, +%d insertions, -%d deletions",
		p.FileCount, p.Insertions, p.Deletions)
}

// max returns the larger of two integers
func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
