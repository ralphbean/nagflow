package unit

import (
	"testing"
	"time"

	"github.com/rbean/nagflow/src/models"
)

func TestPullRequest_HasPendingReviewers_NoPending(t *testing.T) {
	// Setup - all requested reviewers have approved
	pr := &models.PullRequest{
		Number:             123,
		RequestedReviewers: []string{"reviewer1", "reviewer2"},
		Reviews: []models.Review{
			{Author: "reviewer1", State: "APPROVED", SubmittedAt: time.Now()},
			{Author: "reviewer2", State: "APPROVED", SubmittedAt: time.Now()},
		},
	}

	// Execute
	result := pr.HasPendingReviewers()

	// Assert
	if result {
		t.Error("Expected HasPendingReviewers to return false when all reviewers approved")
	}
}

func TestPullRequest_HasPendingReviewers_SomePending(t *testing.T) {
	// Setup - one reviewer hasn't approved
	pr := &models.PullRequest{
		Number:             123,
		RequestedReviewers: []string{"reviewer1", "reviewer2"},
		Reviews: []models.Review{
			{Author: "reviewer1", State: "APPROVED", SubmittedAt: time.Now()},
		},
	}

	// Execute
	result := pr.HasPendingReviewers()

	// Assert
	if !result {
		t.Error("Expected HasPendingReviewers to return true when some reviewers haven't approved")
	}
}

func TestPullRequest_HasPendingReviewers_AllPending(t *testing.T) {
	// Setup - no reviews yet
	pr := &models.PullRequest{
		Number:             123,
		RequestedReviewers: []string{"reviewer1", "reviewer2"},
		Reviews:            []models.Review{},
	}

	// Execute
	result := pr.HasPendingReviewers()

	// Assert
	if !result {
		t.Error("Expected HasPendingReviewers to return true when no reviews exist")
	}
}

func TestPullRequest_GetPendingReviewers_NoPending(t *testing.T) {
	// Setup
	pr := &models.PullRequest{
		Number:             123,
		RequestedReviewers: []string{"reviewer1", "reviewer2"},
		Reviews: []models.Review{
			{Author: "reviewer1", State: "APPROVED", SubmittedAt: time.Now()},
			{Author: "reviewer2", State: "APPROVED", SubmittedAt: time.Now()},
		},
	}

	// Execute
	pending := pr.GetPendingReviewers()

	// Assert
	if len(pending) != 0 {
		t.Errorf("Expected 0 pending reviewers, got: %d", len(pending))
	}
}

func TestPullRequest_GetPendingReviewers_SomePending(t *testing.T) {
	// Setup
	pr := &models.PullRequest{
		Number:             123,
		RequestedReviewers: []string{"reviewer1", "reviewer2", "reviewer3"},
		Reviews: []models.Review{
			{Author: "reviewer1", State: "APPROVED", SubmittedAt: time.Now()},
			{Author: "reviewer2", State: "CHANGES_REQUESTED", SubmittedAt: time.Now()},
		},
	}

	// Execute
	pending := pr.GetPendingReviewers()

	// Assert
	if len(pending) != 2 {
		t.Errorf("Expected 2 pending reviewers, got: %d (%v)", len(pending), pending)
	}
	// Should contain reviewer2 (changes requested) and reviewer3 (no review)
	hasPending2 := false
	hasPending3 := false
	for _, r := range pending {
		if r == "reviewer2" {
			hasPending2 = true
		}
		if r == "reviewer3" {
			hasPending3 = true
		}
	}
	if !hasPending2 || !hasPending3 {
		t.Errorf("Expected pending reviewers to include reviewer2 and reviewer3, got: %v", pending)
	}
}

func TestPullRequest_GetPendingReviewers_MultipleReviewsFromSameReviewer(t *testing.T) {
	// Setup - reviewer1 first requested changes, then approved
	pr := &models.PullRequest{
		Number:             123,
		RequestedReviewers: []string{"reviewer1", "reviewer2"},
		Reviews: []models.Review{
			{Author: "reviewer1", State: "CHANGES_REQUESTED", SubmittedAt: time.Now().Add(-1 * time.Hour)},
			{Author: "reviewer1", State: "APPROVED", SubmittedAt: time.Now()},
		},
	}

	// Execute
	pending := pr.GetPendingReviewers()

	// Assert
	// reviewer1 should NOT be pending (has approved)
	// reviewer2 should be pending (no review)
	if len(pending) != 1 {
		t.Errorf("Expected 1 pending reviewer, got: %d (%v)", len(pending), pending)
	}
	if len(pending) > 0 && pending[0] != "reviewer2" {
		t.Errorf("Expected only reviewer2 to be pending, got: %v", pending)
	}
}

func TestPullRequest_GetPendingReviewers_EmptyRequestedReviewers(t *testing.T) {
	// Setup
	pr := &models.PullRequest{
		Number:             123,
		RequestedReviewers: []string{},
		Reviews:            []models.Review{},
	}

	// Execute
	pending := pr.GetPendingReviewers()

	// Assert
	if len(pending) != 0 {
		t.Errorf("Expected 0 pending reviewers when none requested, got: %d", len(pending))
	}
}

func TestPullRequest_GetPendingReviewers_CommentedNotApproved(t *testing.T) {
	// Setup - reviewer commented but didn't approve
	pr := &models.PullRequest{
		Number:             123,
		RequestedReviewers: []string{"reviewer1"},
		Reviews: []models.Review{
			{Author: "reviewer1", State: "COMMENTED", SubmittedAt: time.Now()},
		},
	}

	// Execute
	pending := pr.GetPendingReviewers()

	// Assert
	// COMMENTED state means reviewer hasn't approved
	if len(pending) != 1 {
		t.Errorf("Expected 1 pending reviewer (COMMENTED != APPROVED), got: %d", len(pending))
	}
}

// T001: Test GetSizeCategory() method - Small/Medium/Large thresholds
func TestPullRequest_GetSizeCategory_Small(t *testing.T) {
	// Setup - PR with ≤300 lines changed
	pr := &models.PullRequest{
		Number:    123,
		Additions: 150,
		Deletions: 100, // Total: 250 lines
	}

	// Execute
	result := pr.GetSizeCategory()

	// Assert
	if result != "Small" {
		t.Errorf("Expected 'Small' for 250 total lines, got: %s", result)
	}
}

func TestPullRequest_GetSizeCategory_SmallBoundary(t *testing.T) {
	// Setup - PR with exactly 300 lines changed
	pr := &models.PullRequest{
		Number:    123,
		Additions: 200,
		Deletions: 100, // Total: 300 lines
	}

	// Execute
	result := pr.GetSizeCategory()

	// Assert
	if result != "Small" {
		t.Errorf("Expected 'Small' for 300 total lines (boundary), got: %s", result)
	}
}

func TestPullRequest_GetSizeCategory_Medium(t *testing.T) {
	// Setup - PR with >300 and ≤1000 lines changed
	pr := &models.PullRequest{
		Number:    123,
		Additions: 400,
		Deletions: 200, // Total: 600 lines
	}

	// Execute
	result := pr.GetSizeCategory()

	// Assert
	if result != "Medium" {
		t.Errorf("Expected 'Medium' for 600 total lines, got: %s", result)
	}
}

func TestPullRequest_GetSizeCategory_MediumBoundary(t *testing.T) {
	// Setup - PR with exactly 1000 lines changed
	pr := &models.PullRequest{
		Number:    123,
		Additions: 600,
		Deletions: 400, // Total: 1000 lines
	}

	// Execute
	result := pr.GetSizeCategory()

	// Assert
	if result != "Medium" {
		t.Errorf("Expected 'Medium' for 1000 total lines (boundary), got: %s", result)
	}
}

func TestPullRequest_GetSizeCategory_Large(t *testing.T) {
	// Setup - PR with >1000 lines changed
	pr := &models.PullRequest{
		Number:    123,
		Additions: 800,
		Deletions: 300, // Total: 1100 lines
	}

	// Execute
	result := pr.GetSizeCategory()

	// Assert
	if result != "Large" {
		t.Errorf("Expected 'Large' for 1100 total lines, got: %s", result)
	}
}

// T002: Test GetCIStatus() method - SUCCESS/FAILURE/PENDING/null mapping
func TestPullRequest_GetCIStatus_Success(t *testing.T) {
	// Setup - PR with all checks passing
	pr := &models.PullRequest{
		Number:            123,
		StatusCheckRollup: "SUCCESS",
	}

	// Execute
	result := pr.GetCIStatus()

	// Assert
	expected := "✓ All checks passing"
	if result != expected {
		t.Errorf("Expected '%s' for SUCCESS status, got: %s", expected, result)
	}
}

func TestPullRequest_GetCIStatus_Failure(t *testing.T) {
	// Setup - PR with some checks failing
	pr := &models.PullRequest{
		Number:            123,
		StatusCheckRollup: "FAILURE",
	}

	// Execute
	result := pr.GetCIStatus()

	// Assert
	expected := "✗ Some checks failing"
	if result != expected {
		t.Errorf("Expected '%s' for FAILURE status, got: %s", expected, result)
	}
}

func TestPullRequest_GetCIStatus_Pending(t *testing.T) {
	// Setup - PR with checks still running
	pr := &models.PullRequest{
		Number:            123,
		StatusCheckRollup: "PENDING",
	}

	// Execute
	result := pr.GetCIStatus()

	// Assert
	expected := "○ Checks pending"
	if result != expected {
		t.Errorf("Expected '%s' for PENDING status, got: %s", expected, result)
	}
}

func TestPullRequest_GetCIStatus_NoChecks(t *testing.T) {
	// Setup - PR with no checks configured (null/empty)
	pr := &models.PullRequest{
		Number:            123,
		StatusCheckRollup: "",
	}

	// Execute
	result := pr.GetCIStatus()

	// Assert
	expected := "- No checks configured"
	if result != expected {
		t.Errorf("Expected '%s' for empty status, got: %s", expected, result)
	}
}

// T003: Test GetTimeSinceUpdate() method - absolute and relative time formatting
func TestPullRequest_GetTimeSinceUpdate_JustNow(t *testing.T) {
	// Setup - PR updated 30 seconds ago
	pr := &models.PullRequest{
		Number:    123,
		UpdatedAt: time.Now().Add(-30 * time.Second),
	}

	// Execute
	result := pr.GetTimeSinceUpdate()

	// Assert - should contain "just now"
	if !containsSubstring(result, "just now") {
		t.Errorf("Expected result to contain 'just now' for recent update, got: %s", result)
	}
}

func TestPullRequest_GetTimeSinceUpdate_Minutes(t *testing.T) {
	// Setup - PR updated 15 minutes ago
	pr := &models.PullRequest{
		Number:    123,
		UpdatedAt: time.Now().Add(-15 * time.Minute),
	}

	// Execute
	result := pr.GetTimeSinceUpdate()

	// Assert - should contain "minute(s) ago"
	if !containsSubstring(result, "minute") && !containsSubstring(result, "ago") {
		t.Errorf("Expected result to contain 'minute(s) ago' for 15 minutes, got: %s", result)
	}
}

func TestPullRequest_GetTimeSinceUpdate_Hours(t *testing.T) {
	// Setup - PR updated 3 hours ago
	pr := &models.PullRequest{
		Number:    123,
		UpdatedAt: time.Now().Add(-3 * time.Hour),
	}

	// Execute
	result := pr.GetTimeSinceUpdate()

	// Assert - should contain "hour(s) ago"
	if !containsSubstring(result, "hour") && !containsSubstring(result, "ago") {
		t.Errorf("Expected result to contain 'hour(s) ago' for 3 hours, got: %s", result)
	}
}

func TestPullRequest_GetTimeSinceUpdate_Days(t *testing.T) {
	// Setup - PR updated 5 days ago
	pr := &models.PullRequest{
		Number:    123,
		UpdatedAt: time.Now().Add(-5 * 24 * time.Hour),
	}

	// Execute
	result := pr.GetTimeSinceUpdate()

	// Assert - should contain "day(s) ago"
	if !containsSubstring(result, "day") && !containsSubstring(result, "ago") {
		t.Errorf("Expected result to contain 'day(s) ago' for 5 days, got: %s", result)
	}
}

func TestPullRequest_GetTimeSinceUpdate_ContainsAbsoluteDate(t *testing.T) {
	// Setup - PR updated at specific time
	updatedAt := time.Date(2025, 10, 20, 14, 30, 0, 0, time.UTC)
	pr := &models.PullRequest{
		Number:    123,
		UpdatedAt: updatedAt,
	}

	// Execute
	result := pr.GetTimeSinceUpdate()

	// Assert - should contain absolute date in YYYY-MM-DD format
	if !containsSubstring(result, "2025-10-20") {
		t.Errorf("Expected result to contain absolute date '2025-10-20', got: %s", result)
	}
}

// Helper function for string contains check
func containsSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
