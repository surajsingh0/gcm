package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/suraj/gcm/internal/config"
	"github.com/suraj/gcm/internal/processor"
	"github.com/suraj/gcm/pkg/openrouter"
)

// CommitMessage represents a structured commit message
type CommitMessage struct {
	Type    string `json:"type"`
	Scope   string `json:"scope,omitempty"`
	Subject string `json:"subject"`
	Body    string `json:"body,omitempty"`
}

// String formats the commit message as a conventional commit
func (cm *CommitMessage) String() string {
	var sb strings.Builder

	sb.WriteString(cm.Type)
	if cm.Scope != "" {
		sb.WriteString("(")
		sb.WriteString(cm.Scope)
		sb.WriteString(")")
	}
	sb.WriteString(": ")
	sb.WriteString(cm.Subject)

	if cm.Body != "" {
		sb.WriteString("\n\n")
		sb.WriteString(cm.Body)
	}

	return sb.String()
}

// Client wraps the OpenRouter client for commit message generation
type Client struct {
	or  *openrouter.Client
	cfg *config.Config
}

// NewClient creates a new AI client
func NewClient(ctx context.Context, cfg *config.Config) (*Client, error) {
	or := openrouter.NewClient(
		cfg.APIKey,
		openrouter.WithAppInfo("GCM - Git Commit Message Generator", "https://github.com/surajsingh0/gcm"),
	)

	return &Client{
		or:  or,
		cfg: cfg,
	}, nil
}

// GenerateCommitMessage generates a commit message from the processed diff
func (c *Client) GenerateCommitMessage(ctx context.Context, diff *processor.ProcessedDiff, branch string) (*CommitMessage, error) {
	if diff.Content == "" {
		return nil, fmt.Errorf("no changes to commit")
	}

	userPrompt := fmt.Sprintf(UserPromptTemplate, branch, diff.FormatStats(), diff.Content)

	// Build the system prompt with JSON format instruction
	jsonSystemPrompt := SystemInstruction + `

IMPORTANT: Respond with ONLY a JSON object in this exact format, no other text:
{"type": "feat|fix|docs|style|refactor|perf|test|build|ci|chore", "scope": "optional-scope", "subject": "imperative description", "body": "optional body"}`

	resp, err := c.or.ChatCompletion(ctx, openrouter.ChatRequest{
		Model:       c.cfg.Model,
		Temperature: openrouter.Ptr(c.cfg.Temperature),
		MaxTokens:   openrouter.Ptr(500),
		Messages: []openrouter.Message{
			{Role: "system", Content: jsonSystemPrompt},
			{Role: "user", Content: userPrompt},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("failed to generate content: %w", err)
	}

	return parseCommitMessage(resp.GetContent())
}

// GenerateMultipleOptions generates multiple commit message options
func (c *Client) GenerateMultipleOptions(ctx context.Context, diff *processor.ProcessedDiff, branch string, count int) ([]CommitMessage, error) {
	if diff.Content == "" {
		return nil, fmt.Errorf("no changes to commit")
	}

	userPrompt := fmt.Sprintf(MultiplePromptTemplate, branch, diff.FormatStats(), diff.Content)

	jsonSystemPrompt := SystemInstruction + `

IMPORTANT: Respond with ONLY a JSON array of 3 different commit message options. Each with different perspectives. Format:
[{"type": "...", "scope": "...", "subject": "...", "body": "..."}, ...]`

	resp, err := c.or.ChatCompletion(ctx, openrouter.ChatRequest{
		Model:       c.cfg.Model,
		Temperature: openrouter.Ptr(float32(0.5)), // Higher for variety
		MaxTokens:   openrouter.Ptr(1000),
		Messages: []openrouter.Message{
			{Role: "system", Content: jsonSystemPrompt},
			{Role: "user", Content: userPrompt},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("failed to generate content: %w", err)
	}

	return parseMultipleCommitMessages(resp.GetContent())
}

// parseCommitMessage parses a single commit message from JSON content
func parseCommitMessage(content string) (*CommitMessage, error) {
	content = cleanJSONResponse(content)

	var msg CommitMessage
	if err := json.Unmarshal([]byte(content), &msg); err != nil {
		// If JSON parsing fails, try to extract a sensible message
		return &CommitMessage{
			Type:    "chore",
			Subject: strings.TrimSpace(content),
		}, nil
	}

	return &msg, nil
}

// parseMultipleCommitMessages parses multiple commit messages from JSON content
func parseMultipleCommitMessages(content string) ([]CommitMessage, error) {
	content = cleanJSONResponse(content)

	var messages []CommitMessage
	if err := json.Unmarshal([]byte(content), &messages); err != nil {
		// Try to find and parse just the JSON array portion
		startIdx := strings.Index(content, "[")
		endIdx := strings.LastIndex(content, "]")
		if startIdx != -1 && endIdx != -1 && endIdx > startIdx {
			jsonPart := content[startIdx : endIdx+1]
			if err2 := json.Unmarshal([]byte(jsonPart), &messages); err2 == nil {
				return messages, nil
			}
		}

		// Return a helpful error
		return nil, fmt.Errorf("model returned invalid response. Try a different model with 'set GCM_MODEL=google/gemini-3-flash-preview' or use non-interactive mode instead")
	}

	return messages, nil
}

// cleanJSONResponse removes markdown code blocks and trims whitespace
func cleanJSONResponse(content string) string {
	content = strings.TrimSpace(content)
	content = strings.TrimPrefix(content, "```json")
	content = strings.TrimPrefix(content, "```JSON")
	content = strings.TrimPrefix(content, "```")
	content = strings.TrimSuffix(content, "```")
	return strings.TrimSpace(content)
}

// Close closes the client (no-op for HTTP client)
func (c *Client) Close() {
	// HTTP client doesn't need explicit closing
}
