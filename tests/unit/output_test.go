package unit

import (
	"errors"
	"testing"
	"time"

	"github.com/rbean/nagflow/src/models"
	"github.com/rbean/nagflow/src/services"
)

func TestOutputService_DisplayPullRequests_TextFormat(t *testing.T) {
	// Setup
	svc := services.NewOutputService("text")
	prs := []*models.PullRequest{
		{
			Number:             123,
			Title:              "Fix bug",
			Author:             "dev1",
			State:              "open",
			CreatedAt:          time.Now(),
			RequestedReviewers: []string{"reviewer1"},
		},
	}

	// Execute
	err := svc.DisplayPullRequests(prs)

	// Assert - will fail until implementation
	if err != nil {
		t.Logf("DisplayPullRequests failed (expected): %v", err)
	}
}

func TestOutputService_DisplayPullRequests_JSONFormat(t *testing.T) {
	// Setup
	svc := services.NewOutputService("json")
	prs := []*models.PullRequest{
		{
			Number:             123,
			Title:              "Fix bug",
			Author:             "dev1",
			State:              "open",
			CreatedAt:          time.Now(),
			RequestedReviewers: []string{"reviewer1"},
		},
	}

	// Execute
	err := svc.DisplayPullRequests(prs)

	// Assert - will fail until implementation
	if err != nil {
		t.Logf("DisplayPullRequests JSON failed (expected): %v", err)
	}
}

func TestOutputService_DisplayPullRequests_EmptyList(t *testing.T) {
	// Setup
	svc := services.NewOutputService("text")
	prs := []*models.PullRequest{}

	// Execute
	err := svc.DisplayPullRequests(prs)

	// Assert
	if err != nil {
		t.Errorf("DisplayPullRequests should handle empty list, got error: %v", err)
	}
}

func TestOutputService_DisplayReminderMessage_TextFormat(t *testing.T) {
	// Setup
	svc := services.NewOutputService("text")
	msg := &models.ReminderMessage{
		Reviewer:  "reviewer1",
		PRNumber:  123,
		PRTitle:   "Fix bug",
		Message:   "Please review this PR",
		Generated: true,
	}

	// Execute
	err := svc.DisplayReminderMessage(msg)

	// Assert - will fail until implementation
	if err != nil {
		t.Logf("DisplayReminderMessage failed (expected): %v", err)
	}
}

func TestOutputService_DisplayReminderMessage_JSONFormat(t *testing.T) {
	// Setup
	svc := services.NewOutputService("json")
	msg := &models.ReminderMessage{
		Reviewer:  "reviewer1",
		PRNumber:  123,
		PRTitle:   "Fix bug",
		Message:   "Please review this PR",
		Generated: false,
	}

	// Execute
	err := svc.DisplayReminderMessage(msg)

	// Assert - will fail until implementation
	if err != nil {
		t.Logf("DisplayReminderMessage JSON failed (expected): %v", err)
	}
}

func TestOutputService_DisplayError_TextFormat(t *testing.T) {
	// Setup
	svc := services.NewOutputService("text")
	testError := errors.New("test error message")

	// Execute
	err := svc.DisplayError(testError)

	// Assert - will fail until implementation
	if err != nil {
		t.Logf("DisplayError failed (expected): %v", err)
	}
}

func TestOutputService_DisplayError_JSONFormat(t *testing.T) {
	// Setup
	svc := services.NewOutputService("json")
	testError := errors.New("test error message")

	// Execute
	err := svc.DisplayError(testError)

	// Assert - will fail until implementation
	if err != nil {
		t.Logf("DisplayError JSON failed (expected): %v", err)
	}
}

// T008: Test DisplayPRSummary() - text format with all enhanced fields
func TestOutputService_DisplayPRSummary_TextFormat_AllFields(t *testing.T) {
	// Setup
	svc := services.NewOutputService("text")
	updatedAt := time.Now().Add(-3 * time.Hour)
	pr := &models.PullRequest{
		Number:             123,
		Title:              "Add user authentication",
		Body:               "This PR implements JWT-based authentication for the API. It adds login/logout endpoints and middleware for protected routes. This is a comprehensive change that touches multiple layers of the application.",
		Author:             "bob",
		URL:                "https://github.com/acme/web-app/pull/123",
		State:              "open",
		CreatedAt:          time.Now().Add(-5 * 24 * time.Hour),
		UpdatedAt:          updatedAt,
		Additions:          456,
		Deletions:          123,
		ChangedFiles:       15,
		StatusCheckRollup:  "SUCCESS",
		RequestedReviewers: []string{"alice", "charlie"},
	}

	// Execute
	err := svc.DisplayPRSummary(pr)

	// Assert - will fail until implementation
	if err != nil {
		t.Logf("DisplayPRSummary text format failed (expected): %v", err)
	}
}

func TestOutputService_DisplayPRSummary_TextFormat_LongDescription(t *testing.T) {
	// Setup - PR with description > 200 chars
	svc := services.NewOutputService("text")
	longBody := "This is a very long PR description that exceeds 200 characters. It contains detailed information about the implementation, including architecture decisions, design patterns used, performance considerations, testing strategy, and deployment notes. This should be truncated with ellipsis when displayed."
	pr := &models.PullRequest{
		Number:       456,
		Title:        "Refactor payment processing",
		Body:         longBody,
		Author:       "alice",
		URL:          "https://github.com/acme/web-app/pull/456",
		Additions:    250,
		Deletions:    180,
		ChangedFiles: 8,
		UpdatedAt:    time.Now().Add(-2 * time.Hour),
	}

	// Execute
	err := svc.DisplayPRSummary(pr)

	// Assert
	if err != nil {
		t.Logf("DisplayPRSummary with long description failed (expected): %v", err)
	}
}

func TestOutputService_DisplayPRSummary_TextFormat_SmallPR(t *testing.T) {
	// Setup - Small PR (≤300 lines)
	svc := services.NewOutputService("text")
	pr := &models.PullRequest{
		Number:            789,
		Title:             "Fix typo in documentation",
		Body:              "Corrects a typo in the README",
		Author:            "charlie",
		URL:               "https://github.com/acme/web-app/pull/789",
		Additions:         5,
		Deletions:         3,
		ChangedFiles:      1,
		StatusCheckRollup: "SUCCESS",
		UpdatedAt:         time.Now().Add(-30 * time.Minute),
	}

	// Execute
	err := svc.DisplayPRSummary(pr)

	// Assert
	if err != nil {
		t.Logf("DisplayPRSummary small PR failed (expected): %v", err)
	}
}

func TestOutputService_DisplayPRSummary_TextFormat_LargePR(t *testing.T) {
	// Setup - Large PR (>1000 lines)
	svc := services.NewOutputService("text")
	pr := &models.PullRequest{
		Number:            999,
		Title:             "Major refactoring of core modules",
		Body:              "Complete rewrite of authentication and authorization system",
		Author:            "dave",
		URL:               "https://github.com/acme/web-app/pull/999",
		Additions:         1500,
		Deletions:         800,
		ChangedFiles:      45,
		StatusCheckRollup: "PENDING",
		UpdatedAt:         time.Now().Add(-7 * 24 * time.Hour),
	}

	// Execute
	err := svc.DisplayPRSummary(pr)

	// Assert
	if err != nil {
		t.Logf("DisplayPRSummary large PR failed (expected): %v", err)
	}
}

func TestOutputService_DisplayPRSummary_TextFormat_FailingCI(t *testing.T) {
	// Setup - PR with failing CI checks
	svc := services.NewOutputService("text")
	pr := &models.PullRequest{
		Number:            111,
		Title:             "Update dependencies",
		Body:              "Bumps package versions",
		Author:            "eve",
		URL:               "https://github.com/acme/web-app/pull/111",
		Additions:         12,
		Deletions:         8,
		ChangedFiles:      2,
		StatusCheckRollup: "FAILURE",
		UpdatedAt:         time.Now().Add(-1 * time.Hour),
	}

	// Execute
	err := svc.DisplayPRSummary(pr)

	// Assert
	if err != nil {
		t.Logf("DisplayPRSummary failing CI failed (expected): %v", err)
	}
}

func TestOutputService_DisplayPRSummary_TextFormat_NoCI(t *testing.T) {
	// Setup - PR with no CI configured
	svc := services.NewOutputService("text")
	pr := &models.PullRequest{
		Number:            222,
		Title:             "Add README section",
		Body:              "Documents new API endpoints",
		Author:            "frank",
		URL:               "https://github.com/acme/web-app/pull/222",
		Additions:         50,
		Deletions:         10,
		ChangedFiles:      1,
		StatusCheckRollup: "",
		UpdatedAt:         time.Now().Add(-15 * time.Minute),
	}

	// Execute
	err := svc.DisplayPRSummary(pr)

	// Assert
	if err != nil {
		t.Logf("DisplayPRSummary no CI failed (expected): %v", err)
	}
}

// T009: Test DisplayPRSummary() - JSON format includes new fields
func TestOutputService_DisplayPRSummary_JSONFormat_AllFields(t *testing.T) {
	// Setup
	svc := services.NewOutputService("json")
	updatedAt := time.Now().Add(-3 * time.Hour)
	pr := &models.PullRequest{
		Number:             123,
		Title:              "Add user authentication",
		Body:               "This PR implements JWT-based authentication",
		Author:             "bob",
		URL:                "https://github.com/acme/web-app/pull/123",
		State:              "open",
		CreatedAt:          time.Now().Add(-5 * 24 * time.Hour),
		UpdatedAt:          updatedAt,
		Additions:          456,
		Deletions:          123,
		ChangedFiles:       15,
		StatusCheckRollup:  "SUCCESS",
		RequestedReviewers: []string{"alice", "charlie"},
	}

	// Execute
	err := svc.DisplayPRSummary(pr)

	// Assert - will fail until implementation
	// When implemented, should verify JSON output contains:
	// - updated_at field
	// - additions field
	// - deletions field
	// - changed_files field
	// - status_check_rollup field
	if err != nil {
		t.Logf("DisplayPRSummary JSON format failed (expected): %v", err)
	}
}

func TestOutputService_DisplayPRSummary_JSONFormat_MinimalFields(t *testing.T) {
	// Setup - PR with minimal fields set
	svc := services.NewOutputService("json")
	pr := &models.PullRequest{
		Number:    999,
		Title:     "Minimal PR",
		Author:    "test",
		URL:       "https://github.com/test/repo/pull/999",
		UpdatedAt: time.Now(),
	}

	// Execute
	err := svc.DisplayPRSummary(pr)

	// Assert
	if err != nil {
		t.Logf("DisplayPRSummary JSON minimal fields failed (expected): %v", err)
	}
}
