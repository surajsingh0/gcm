package output

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/fatih/color"
	"github.com/suraj/gcm/internal/ai"
	"github.com/suraj/gcm/internal/processor"
)

var (
	typeColor    = color.New(color.FgCyan, color.Bold)
	scopeColor   = color.New(color.FgYellow)
	subjectColor = color.New(color.FgWhite)
	bodyColor    = color.New(color.FgHiBlack)
	successColor = color.New(color.FgGreen, color.Bold)
	errorColor   = color.New(color.FgRed, color.Bold)
	promptColor  = color.New(color.FgMagenta)
)

// PrintCommitMessage prints a formatted commit message
func PrintCommitMessage(msg *ai.CommitMessage) {
	fmt.Println()

	// Type with optional scope
	typeColor.Print(msg.Type)
	if msg.Scope != "" {
		fmt.Print("(")
		scopeColor.Print(msg.Scope)
		fmt.Print(")")
	}
	fmt.Print(": ")
	subjectColor.Println(msg.Subject)

	// Body if present
	if msg.Body != "" {
		fmt.Println()
		bodyColor.Println(msg.Body)
	}

	fmt.Println()
}

// PrintPlainMessage prints the message without colors
func PrintPlainMessage(msg *ai.CommitMessage) {
	fmt.Println(msg.String())
}

// PrintOptions prints multiple commit message options
func PrintOptions(messages []ai.CommitMessage) {
	fmt.Println()
	for i, msg := range messages {
		promptColor.Printf("[%d] ", i+1)
		typeColor.Print(msg.Type)
		if msg.Scope != "" {
			fmt.Print("(")
			scopeColor.Print(msg.Scope)
			fmt.Print(")")
		}
		fmt.Print(": ")
		subjectColor.Println(msg.Subject)
	}
	fmt.Println()
}

// PromptSelection prompts the user to select from multiple options
func PromptSelection(messages []ai.CommitMessage) (*ai.CommitMessage, error) {
	PrintOptions(messages)

	reader := bufio.NewReader(os.Stdin)
	for {
		promptColor.Print("Select option (1-")
		fmt.Printf("%d", len(messages))
		promptColor.Print(") or 'q' to quit: ")

		input, err := reader.ReadString('\n')
		if err != nil {
			return nil, err
		}

		input = strings.TrimSpace(input)

		if input == "q" || input == "Q" {
			return nil, fmt.Errorf("selection cancelled")
		}

		num, err := strconv.Atoi(input)
		if err != nil || num < 1 || num > len(messages) {
			errorColor.Println("Invalid selection. Please try again.")
			continue
		}

		return &messages[num-1], nil
	}
}

// PrintSuccess prints a success message
func PrintSuccess(message string) {
	successColor.Println("✓ " + message)
}

// PrintError prints an error message
func PrintError(err error) {
	errorColor.Println("✗ Error: " + err.Error())
}

// PrintInfo prints an info message
func PrintInfo(message string) {
	fmt.Println(message)
}

// PrintStats prints diff statistics
func PrintStats(files int, insertions int, deletions int) {
	fmt.Printf("📊 %d file(s) changed, ", files)
	color.New(color.FgGreen).Printf("+%d", insertions)
	fmt.Print(" / ")
	color.New(color.FgRed).Printf("-%d", deletions)
	fmt.Println()
}

// PrintChanges prints a detailed breakdown of changed files
func PrintChanges(modifiedFiles []string, untrackedFiles []string, insertions int, deletions int) {
	totalFiles := len(modifiedFiles) + len(untrackedFiles)

	if totalFiles == 0 {
		fmt.Println("📊 No changes detected")
		return
	}

	// Header
	fmt.Println()
	fmt.Printf("📊 ")
	color.New(color.FgWhite, color.Bold).Printf("%d", totalFiles)
	fmt.Print(" file(s)")

	// Show diff stats only if there are actual changes
	if insertions > 0 || deletions > 0 {
		fmt.Print(" | ")
		color.New(color.FgGreen).Printf("+%d", insertions)
		fmt.Print(" ")
		color.New(color.FgRed).Printf("-%d", deletions)
	}
	// Show new files count
	if len(untrackedFiles) > 0 {
		fmt.Print(" | ")
		color.New(color.FgCyan).Printf("%d new", len(untrackedFiles))
	}
	fmt.Println()
	fmt.Println()

	// Modified files
	if len(modifiedFiles) > 0 {
		color.New(color.FgYellow).Println("Modified:")
		for _, f := range modifiedFiles {
			fmt.Printf("  • %s\n", f)
		}
	}

	// New/Untracked files
	if len(untrackedFiles) > 0 {
		color.New(color.FgGreen).Println("New files:")
		for _, f := range untrackedFiles {
			fmt.Printf("  + %s\n", f)
		}
	}

	fmt.Println()
}

// PrintFileStatsDetailed prints files with per-file line counts
func PrintFileStatsDetailed(fileStats []processor.FileStats, totalInsertions int, totalDeletions int) {
	if len(fileStats) == 0 {
		fmt.Println("📊 No changes detected")
		return
	}

	// Count new vs modified
	var newFiles, modifiedFiles []processor.FileStats
	for _, fs := range fileStats {
		if fs.IsNew {
			newFiles = append(newFiles, fs)
		} else {
			modifiedFiles = append(modifiedFiles, fs)
		}
	}

	// Header
	fmt.Println()
	fmt.Printf("📊 ")
	color.New(color.FgWhite, color.Bold).Printf("%d", len(fileStats))
	fmt.Print(" file(s)")

	if totalInsertions > 0 || totalDeletions > 0 {
		fmt.Print(" | ")
		color.New(color.FgGreen).Printf("+%d", totalInsertions)
		fmt.Print(" ")
		color.New(color.FgRed).Printf("-%d", totalDeletions)
	}
	if len(newFiles) > 0 {
		fmt.Print(" | ")
		color.New(color.FgCyan).Printf("%d new", len(newFiles))
	}
	fmt.Println()
	fmt.Println()

	// Modified files with stats
	if len(modifiedFiles) > 0 {
		color.New(color.FgYellow).Println("Modified:")
		for _, fs := range modifiedFiles {
			fmt.Print("  ")
			color.New(color.FgGreen).Printf("+%-4d", fs.Insertions)
			color.New(color.FgRed).Printf("-%-4d", fs.Deletions)
			fmt.Printf(" %s\n", fs.Path)
		}
	}

	// New files
	if len(newFiles) > 0 {
		color.New(color.FgGreen).Println("New files:")
		for _, fs := range newFiles {
			fmt.Printf("  + %s\n", fs.Path)
		}
	}

	fmt.Println()
}

// CopyToClipboard copies text to clipboard (platform-specific)
func CopyToClipboard(text string) error {
	// For Windows, we can use clip command
	// This is a simplified version - could use golang.design/x/clipboard for cross-platform
	return fmt.Errorf("clipboard functionality not yet implemented - copy the message above")
}

// Confirm prompts for yes/no confirmation
func Confirm(prompt string) bool {
	reader := bufio.NewReader(os.Stdin)
	promptColor.Print(prompt + " [y/N]: ")

	input, err := reader.ReadString('\n')
	if err != nil {
		return false
	}

	input = strings.TrimSpace(strings.ToLower(input))
	return input == "y" || input == "yes"
}
