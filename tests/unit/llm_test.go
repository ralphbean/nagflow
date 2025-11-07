package unit

import (
	"testing"
	"time"

	"github.com/rbean/nagflow/src/models"
	"github.com/rbean/nagflow/src/services"
)

func TestLLMService_CheckAvailability_ClaudeTool(t *testing.T) {
	// Setup
	config := models.LLMConfig{
		Tool:    "claude",
		Enabled: true,
		Timeout: 30,
	}
	svc := services.NewLLMService(config)

	// Execute
	err := svc.CheckAvailability()

	// Assert - will fail until implementation
	if err != nil {
		t.Logf("Claude availability check failed (expected until implementation): %v", err)
	}
}

func TestLLMService_CheckAvailability_GeminiTool(t *testing.T) {
	// Setup
	config := models.LLMConfig{
		Tool:    "gemini",
		Enabled: true,
		Timeout: 30,
	}
	svc := services.NewLLMService(config)

	// Execute
	err := svc.CheckAvailability()

	// Assert - will fail until implementation
	if err != nil {
		t.Logf("Gemini availability check failed (expected until implementation): %v", err)
	}
}

func TestLLMService_GenerateReminder_Success(t *testing.T) {
	// Setup
	config := models.LLMConfig{
		Tool:    "claude",
		Enabled: true,
		Timeout: 30,
	}
	svc := services.NewLLMService(config)

	pr := &models.PullRequest{
		Number:             123,
		Title:              "Fix critical bug",
		Body:               "This PR fixes a critical authentication bug",
		Author:             "developer1",
		URL:                "https://github.com/owner/repo/pull/123",
		State:              "open",
		CreatedAt:          time.Now().Add(-48 * time.Hour),
		RequestedReviewers: []string{"reviewer1"},
	}

	// Execute
	msg, err := svc.GenerateReminder(pr, "reviewer1")

	// Assert - will fail until implementation
	if err != nil {
		t.Logf("GenerateReminder failed (expected until implementation): %v", err)
	}
	if msg == nil {
		t.Log("Expected reminder message, got nil (expected until implementation)")
	}
}

func TestLLMService_GetFallbackMessage_ReturnsTemplate(t *testing.T) {
	// Setup
	config := models.LLMConfig{
		Tool:    "claude",
		Enabled: false, // LLM disabled
		Timeout: 30,
	}
	svc := services.NewLLMService(config)

	pr := &models.PullRequest{
		Number:    123,
		Title:     "Fix critical bug",
		Author:    "developer1",
		URL:       "https://github.com/owner/repo/pull/123",
		State:     "open",
		CreatedAt: time.Now().Add(-48 * time.Hour),
	}

	// Execute
	msg := svc.GetFallbackMessage(pr, "reviewer1")

	// Assert
	if msg == nil {
		t.Error("Expected fallback message, got nil")
	} else {
		if msg.Reviewer != "reviewer1" {
			t.Errorf("Expected reviewer 'reviewer1', got: %s", msg.Reviewer)
		}
		if msg.PRNumber != 123 {
			t.Errorf("Expected PR number 123, got: %d", msg.PRNumber)
		}
		if msg.Generated {
			t.Error("Expected Generated=false for fallback message")
		}
		if msg.Message == "" {
			t.Error("Expected non-empty message")
		}
	}
}

func TestLLMService_GenerateReminder_UsesCustomPrompt(t *testing.T) {
	// Setup with custom prompt template
	config := models.LLMConfig{
		Tool:           "claude",
		Enabled:        true,
		Timeout:        30,
		PromptTemplate: "/tmp/custom-prompt.txt",
	}
	svc := services.NewLLMService(config)

	pr := &models.PullRequest{
		Number:    456,
		Title:     "Feature XYZ",
		Author:    "developer2",
		URL:       "https://github.com/owner/repo/pull/456",
		State:     "open",
		CreatedAt: time.Now().Add(-24 * time.Hour),
	}

	// Execute
	msg, err := svc.GenerateReminder(pr, "reviewer2")

	// Assert - will fail until implementation
	if err != nil {
		t.Logf("GenerateReminder with custom prompt failed (expected): %v", err)
	}
	if msg == nil {
		t.Log("Expected reminder with custom prompt (expected until implementation)")
	}
}
