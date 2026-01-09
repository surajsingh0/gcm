package main

import (
	"context"
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/suraj/gcm/internal/ai"
	"github.com/suraj/gcm/internal/config"
	"github.com/suraj/gcm/internal/git"
	"github.com/suraj/gcm/internal/output"
	"github.com/suraj/gcm/internal/processor"
)

var (
	version = "1.0.0"

	// Flags
	flagAll         bool
	flagInteractive bool
	flagCommit      bool
	flagCopy        bool
	flagType        string
	flagScope       string
	flagPlain       bool
)

func main() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

var rootCmd = &cobra.Command{
	Use:           "gcm",
	Short:         "AI-powered Git commit message generator",
	Long:          `gcm uses Gemini 3 Flash to analyze your git changes and generate precise, conventional commit messages.`,
	Version:       version,
	SilenceErrors: true,
	RunE:          run,
}

func init() {
	rootCmd.Flags().BoolVarP(&flagAll, "all", "a", false, "Include all changes (staged + unstaged)")
	rootCmd.Flags().BoolVarP(&flagInteractive, "interactive", "i", false, "Show multiple options and select interactively")
	rootCmd.Flags().BoolVarP(&flagCommit, "commit", "c", false, "Automatically commit with the generated message")
	rootCmd.Flags().BoolVar(&flagCopy, "copy", false, "Copy the generated message to clipboard")
	rootCmd.Flags().StringVarP(&flagType, "type", "t", "", "Force a specific commit type (feat, fix, docs, etc.)")
	rootCmd.Flags().StringVarP(&flagScope, "scope", "s", "", "Force a specific scope")
	rootCmd.Flags().BoolVar(&flagPlain, "plain", false, "Output plain text without colors")

	// Add config subcommands
	rootCmd.AddCommand(configCmd)
	configCmd.AddCommand(setKeyCmd)
	configCmd.AddCommand(showCmd)
}

// Config command
var configCmd = &cobra.Command{
	Use:   "config",
	Short: "Manage gcm configuration",
	Long:  "Manage gcm configuration including API key settings.",
}

// Set API key command
var setKeyCmd = &cobra.Command{
	Use:   "set-key [api-key]",
	Short: "Set your Google AI API key",
	Long:  "Save your Google AI API key to ~/.gcm/config for persistent use.",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		apiKey := args[0]

		if err := config.SaveAPIKey(apiKey); err != nil {
			output.PrintError(err)
			return err
		}

		output.PrintSuccess("API key saved to " + config.GetConfigPath())
		return nil
	},
}

// Show config command
var showCmd = &cobra.Command{
	Use:   "show",
	Short: "Show current configuration",
	RunE: func(cmd *cobra.Command, args []string) error {
		configPath := config.GetConfigPath()
		fmt.Println("📁 Config file:", configPath)

		cfg, err := config.Load()
		if err != nil {
			fmt.Println("⚠️  API key: not configured")
			return nil
		}

		// Mask the API key for security
		masked := cfg.APIKey[:8] + "..." + cfg.APIKey[len(cfg.APIKey)-4:]
		fmt.Println("🔑 API key:", masked)
		fmt.Println("🤖 Model:", cfg.Model)
		return nil
	},
}

func run(cmd *cobra.Command, args []string) error {
	ctx := context.Background()

	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		output.PrintError(err)
		return err
	}

	// Initialize git collector
	collector := git.NewCollector(".")

	// Check if we're in a git repository
	if !collector.IsGitRepository() {
		err := fmt.Errorf("not a git repository")
		output.PrintError(err)
		return err
	}

	// Get the diff based on flags
	var rawDiff string
	if flagAll {
		rawDiff, err = collector.GetFullDiff()
	} else {
		rawDiff, err = collector.GetStagedDiff()
	}
	if err != nil {
		output.PrintError(err)
		return err
	}

	// Check if there are changes
	if rawDiff == "" {
		if flagAll {
			err = fmt.Errorf("no changes to commit")
		} else {
			err = fmt.Errorf("no staged changes. Use 'git add' to stage changes or --all flag to include unstaged changes")
		}
		output.PrintError(err)
		return err
	}

	// Get branch name for context
	branch, err := collector.GetBranchName()
	if err != nil {
		branch = "unknown"
	}

	// Process the diff
	proc := processor.NewProcessor(cfg.MaxDiffTokens)
	processedDiff := proc.Process(rawDiff)

	// Print detailed file changes
	output.PrintFileStatsDetailed(processedDiff.FileStatsList, processedDiff.Insertions, processedDiff.Deletions)

	// Initialize AI client
	client, err := ai.NewClient(ctx, cfg)
	if err != nil {
		output.PrintError(err)
		return err
	}
	defer client.Close()

	var selectedMessage *ai.CommitMessage

	if flagInteractive {
		// Generate multiple options
		fmt.Println("🤖 Generating commit message options...")
		messages, err := client.GenerateMultipleOptions(ctx, processedDiff, branch, 3)
		if err != nil {
			output.PrintError(err)
			return err
		}

		// Let user select
		selectedMessage, err = output.PromptSelection(messages)
		if err != nil {
			output.PrintError(err)
			return err
		}
	} else {
		// Generate single message
		fmt.Println("🤖 Generating commit message...")
		selectedMessage, err = client.GenerateCommitMessage(ctx, processedDiff, branch)
		if err != nil {
			output.PrintError(err)
			return err
		}
	}

	// Override type/scope if specified
	if flagType != "" {
		selectedMessage.Type = flagType
	}
	if flagScope != "" {
		selectedMessage.Scope = flagScope
	}

	// Print the message
	fmt.Println("\n📝 Generated commit message:")
	if flagPlain {
		output.PrintPlainMessage(selectedMessage)
	} else {
		output.PrintCommitMessage(selectedMessage)
	}

	// Copy to clipboard if requested
	if flagCopy {
		if err := output.CopyToClipboard(selectedMessage.String()); err != nil {
			output.PrintError(err)
		} else {
			output.PrintSuccess("Copied to clipboard")
		}
	}

	// Auto-commit if requested
	if flagCommit {
		if output.Confirm("Commit with this message?") {
			if err := collector.Commit(selectedMessage.String()); err != nil {
				output.PrintError(err)
				return err
			}
			output.PrintSuccess("Committed successfully!")
		}
	}

	return nil
}
