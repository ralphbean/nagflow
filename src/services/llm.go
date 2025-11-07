package services

import (
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/rbean/nagflow/src/lib"
	"github.com/rbean/nagflow/src/models"
)

// LLMService handles LLM interactions for generating reminder messages
type LLMService struct {
	config models.LLMConfig
}

// NewLLMService creates a new LLMService instance
func NewLLMService(config models.LLMConfig) *LLMService {
	return &LLMService{
		config: config,
	}
}

// GenerateReminder creates a personalized reminder message for a reviewer
func (s *LLMService) GenerateReminder(pr *models.PullRequest, reviewer string) (*models.ReminderMessage, error) {
	// Check if LLM is enabled
	if !s.config.Enabled {
		return s.GetFallbackMessage(pr, reviewer), nil
	}

	// Check availability
	if err := s.CheckAvailability(); err != nil {
		return s.GetFallbackMessage(pr, reviewer), nil
	}

	// Build prompt
	prompt := s.buildPrompt(pr, reviewer)

	// Execute LLM command
	var result *lib.CommandResult
	timeout := time.Duration(s.config.Timeout) * time.Second

	switch s.config.Tool {
	case "claude":
		args := []string{"--print", "--output-format", "json"}
		if s.config.Model != "" {
			args = append(args, "--model", s.config.Model)
		}
		result = lib.RunCommandWithStdin("claude", args, prompt, timeout)
	case "gemini":
		args := []string{}
		if s.config.Model != "" {
			args = append(args, "--model", s.config.Model)
		}
		result = lib.RunCommandWithStdin("gemini", args, prompt, timeout)
	default:
		return nil, fmt.Errorf("unsupported LLM tool: %s", s.config.Tool)
	}

	if result.Error != nil {
		// Fall back to template on error
		return s.GetFallbackMessage(pr, reviewer), nil
	}

	// Parse response
	message := s.extractMessage(result.Stdout)

	return &models.ReminderMessage{
		Reviewer:  reviewer,
		PRNumber:  pr.Number,
		PRTitle:   pr.Title,
		Message:   message,
		Generated: true,
	}, nil
}

// buildPrompt creates the prompt for the LLM
// T056: Include repository field in prompt context
func (s *LLMService) buildPrompt(pr *models.PullRequest, reviewer string) string {
	// Check for custom prompt template
	if s.config.PromptTemplate != "" {
		if content, err := os.ReadFile(s.config.PromptTemplate); err == nil {
			return string(content)
		}
	}

	// Default prompt template with repository context
	age := time.Since(pr.CreatedAt).Round(time.Hour)
	return fmt.Sprintf(`Write a friendly, concise reminder message for a code reviewer.

PR Details:
- Repository: %s
- Number: #%d
- Title: %s
- Author: %s
- Age: %s
- Reviewer: %s

Write a 1-2 sentence message encouraging the reviewer to look at this PR. Be friendly and professional.
Only return the message text, no explanation or formatting.`,
		pr.Repository, pr.Number, pr.Title, pr.Author, age, reviewer)
}

// extractMessage extracts the actual message from LLM output
func (s *LLMService) extractMessage(output string) string {
	// Try to parse as JSON first (for claude --output-format json)
	var jsonResp struct {
		Content []struct {
			Text string `json:"text"`
		} `json:"content"`
	}

	if err := json.Unmarshal([]byte(output), &jsonResp); err == nil {
		if len(jsonResp.Content) > 0 {
			return jsonResp.Content[0].Text
		}
	}

	// Fall back to raw output
	return output
}

// CheckAvailability verifies the configured LLM CLI tool is available
func (s *LLMService) CheckAvailability() error {
	if !lib.CheckCommandExists(s.config.Tool) {
		return fmt.Errorf("%s CLI not found in PATH", s.config.Tool)
	}
	return nil
}

// GetFallbackMessage returns a template-based message when LLM is unavailable
func (s *LLMService) GetFallbackMessage(pr *models.PullRequest, reviewer string) *models.ReminderMessage {
	age := time.Since(pr.CreatedAt).Round(time.Hour)
	message := fmt.Sprintf("Hi %s! PR #%d (%s) has been waiting for review for %s. Would you mind taking a look when you have a chance? Thanks!",
		reviewer, pr.Number, pr.Title, age)

	return &models.ReminderMessage{
		Reviewer:  reviewer,
		PRNumber:  pr.Number,
		PRTitle:   pr.Title,
		Message:   message,
		Generated: false,
	}
}
