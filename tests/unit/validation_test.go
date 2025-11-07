package unit

import (
	"testing"

	"github.com/rbean/nagflow/src/lib"
)

func TestValidateRepository_ValidFormat(t *testing.T) {
	validRepos := []string{
		"owner/repo",
		"my-org/my-repo",
		"user_name/repo.name",
		"org123/repo-456",
	}

	for _, repo := range validRepos {
		err := lib.ValidateRepository(repo)
		if err != nil {
			t.Errorf("Expected '%s' to be valid, got error: %v", repo, err)
		}
	}
}

func TestValidateRepository_InvalidFormat(t *testing.T) {
	invalidRepos := []string{
		"",
		"just-a-name",
		"owner/",
		"/repo",
		"owner//repo",
		"owner/repo/extra",
	}

	for _, repo := range invalidRepos {
		err := lib.ValidateRepository(repo)
		if err == nil {
			t.Errorf("Expected '%s' to be invalid, got no error", repo)
		}
	}
}

func TestValidatePRState_ValidStates(t *testing.T) {
	validStates := []string{"open", "closed", "merged", "all"}

	for _, state := range validStates {
		err := lib.ValidatePRState(state)
		if err != nil {
			t.Errorf("Expected state '%s' to be valid, got error: %v", state, err)
		}
	}
}

func TestValidatePRState_InvalidStates(t *testing.T) {
	invalidStates := []string{"", "invalid", "pending", "OPEN", "Open"}

	for _, state := range invalidStates {
		err := lib.ValidatePRState(state)
		if err == nil {
			t.Errorf("Expected state '%s' to be invalid, got no error", state)
		}
	}
}

func TestValidateOutputFormat_ValidFormats(t *testing.T) {
	validFormats := []string{"text", "json"}

	for _, format := range validFormats {
		err := lib.ValidateOutputFormat(format)
		if err != nil {
			t.Errorf("Expected format '%s' to be valid, got error: %v", format, err)
		}
	}
}

func TestValidateOutputFormat_InvalidFormats(t *testing.T) {
	invalidFormats := []string{"", "xml", "yaml", "TEXT", "Json"}

	for _, format := range invalidFormats {
		err := lib.ValidateOutputFormat(format)
		if err == nil {
			t.Errorf("Expected format '%s' to be invalid, got no error", format)
		}
	}
}

func TestValidateLLMTool_ValidTools(t *testing.T) {
	validTools := []string{"claude", "gemini"}

	for _, tool := range validTools {
		err := lib.ValidateLLMTool(tool)
		if err != nil {
			t.Errorf("Expected tool '%s' to be valid, got error: %v", tool, err)
		}
	}
}

func TestValidateLLMTool_InvalidTools(t *testing.T) {
	invalidTools := []string{"", "gpt", "chatgpt", "CLAUDE", "Gemini"}

	for _, tool := range invalidTools {
		err := lib.ValidateLLMTool(tool)
		if err == nil {
			t.Errorf("Expected tool '%s' to be invalid, got no error", tool)
		}
	}
}
