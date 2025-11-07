package lib

import (
	"fmt"
	"regexp"
)

// ValidateRepository checks if the repository string is in "owner/repo" format
func ValidateRepository(repo string) error {
	if repo == "" {
		return fmt.Errorf("repository cannot be empty")
	}

	pattern := regexp.MustCompile(`^[a-zA-Z0-9_.-]+/[a-zA-Z0-9_.-]+$`)
	if !pattern.MatchString(repo) {
		return fmt.Errorf("repository must be in 'owner/repo' format, got: %s", repo)
	}

	return nil
}

// ValidatePRState checks if the PR state is valid
func ValidatePRState(state string) error {
	validStates := map[string]bool{
		"open":   true,
		"closed": true,
		"merged": true,
		"all":    true,
	}

	if !validStates[state] {
		return fmt.Errorf("invalid PR state: %s (must be: open, closed, merged, or all)", state)
	}

	return nil
}

// ValidateOutputFormat checks if the output format is valid
func ValidateOutputFormat(format string) error {
	validFormats := map[string]bool{
		"text": true,
		"json": true,
	}

	if !validFormats[format] {
		return fmt.Errorf("invalid output format: %s (must be: text or json)", format)
	}

	return nil
}

// ValidateLLMTool checks if the LLM tool is valid
func ValidateLLMTool(tool string) error {
	validTools := map[string]bool{
		"claude": true,
		"gemini": true,
	}

	if !validTools[tool] {
		return fmt.Errorf("invalid LLM tool: %s (must be: claude or gemini)", tool)
	}

	return nil
}
