package integration

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/rbean/nagflow/src/lib"
	"github.com/rbean/nagflow/src/models"
	"github.com/rbean/nagflow/src/services"
	"github.com/rbean/nagflow/src/storage"
)

// TestNudgeService_GetStalePRsWithReviewers_Integration tests actual gh CLI integration
func TestNudgeService_GetStalePRsWithReviewers_Integration(t *testing.T) {
	// Skip if gh CLI not available
	if !lib.CheckCommandExists("gh") {
		t.Skip("gh CLI not available, skipping integration test")
	}

	// Setup
	tmpDir := t.TempDir()
	cooldownStore, err := storage.NewCooldownStore(tmpDir)
	if err != nil {
		t.Fatalf("Failed to create cooldown store: %v", err)
	}

	config := services.DefaultNudgeConfig()
	nudgeService := services.NewNudgeService(cooldownStore, config)

	// Execute - this will call real gh CLI with `gh search prs --author @me --state open --json ...`
	prs, err := nudgeService.GetStalePRsWithReviewers()

	// Assert
	if err != nil {
		t.Fatalf("GetStalePRsWithReviewers() failed: %v", err)
	}

	// Should return without error even if no stale PRs found
	t.Logf("Found %d stale PR(s) with reviewers to nudge", len(prs))

	// Verify structure if PRs returned
	for _, pr := range prs {
		if pr.Repository == "" {
			t.Errorf("PR #%d has empty Repository field", pr.Number)
		}
		if pr.Title == "" {
			t.Errorf("PR #%d has empty Title field", pr.Number)
		}
		t.Logf("PR #%d: %s (reviewers to nudge: %v)", pr.Number, pr.Title, pr.ReviewersToNudge)
	}
}

// TestAuthorNudgeService_GetStalePRsAsReviewer_Integration tests author nudging
func TestAuthorNudgeService_GetStalePRsAsReviewer_Integration(t *testing.T) {
	// Skip if gh CLI not available
	if !lib.CheckCommandExists("gh") {
		t.Skip("gh CLI not available, skipping integration test")
	}

	// Setup
	tmpDir := t.TempDir()
	cooldownStore, err := storage.NewCooldownStore(tmpDir)
	if err != nil {
		t.Fatalf("Failed to create cooldown store: %v", err)
	}

	config := services.DefaultNudgeConfig()
	authorNudgeService := services.NewAuthorNudgeService(cooldownStore, config)

	// Execute - this will call real gh CLI with `gh search prs --review-requested @me --state open --json ...`
	prs, err := authorNudgeService.GetStalePRsAsReviewer()

	// Assert
	if err != nil {
		t.Fatalf("GetStalePRsAsReviewer() failed: %v", err)
	}

	// Should return without error even if no stale PRs found
	t.Logf("Found %d stale PR(s) where user is reviewer", len(prs))

	// Verify structure if PRs returned
	for _, pr := range prs {
		if pr.Repository == "" {
			t.Errorf("PR #%d has empty Repository field", pr.Number)
		}
		if pr.Author == "" {
			t.Errorf("PR #%d has empty Author field", pr.Number)
		}
		t.Logf("PR #%d: %s by @%s", pr.Number, pr.Title, pr.Author)
	}
}

// TestBatchReviewService_GetChorePRsAsReviewer_Integration tests chore PR detection
func TestBatchReviewService_GetChorePRsAsReviewer_Integration(t *testing.T) {
	// Skip if gh CLI not available
	if !lib.CheckCommandExists("gh") {
		t.Skip("gh CLI not available, skipping integration test")
	}

	// Setup
	classifier := services.NewChoreClassifier()
	batchReviewService := services.NewBatchReviewService(classifier)

	// Execute - this will call real gh CLI with `gh search prs --review-requested @me --state open --json ...`
	prs, err := batchReviewService.GetChorePRsAsReviewer()

	// Assert
	if err != nil {
		t.Fatalf("GetChorePRsAsReviewer() failed: %v", err)
	}

	// Should return without error even if no chore PRs found
	t.Logf("Found %d chore PR(s) for batch review", len(prs))

	// Verify structure if PRs returned
	for _, pr := range prs {
		if pr.Repository == "" {
			t.Errorf("PR #%d has empty Repository field", pr.Number)
		}
		if pr.Category == "" {
			t.Errorf("PR #%d has empty Category field", pr.Number)
		}
		t.Logf("PR #%d: %s [%s]", pr.Number, pr.Title, pr.Category)
	}
}

// TestAIReviewService_GetPRsForReview_Integration tests AI review PR fetching
func TestAIReviewService_GetPRsForReview_Integration(t *testing.T) {
	// Skip if gh CLI not available
	if !lib.CheckCommandExists("gh") {
		t.Skip("gh CLI not available, skipping integration test")
	}

	// Setup
	apiKey := os.Getenv("ANTHROPIC_API_KEY") // Optional
	aiReviewService := services.NewAIReviewService(apiKey)

	// Execute - this will call real gh CLI with `gh search prs --review-requested @me --state open --json ...`
	prs, err := aiReviewService.GetPRsForReview()

	// Assert
	if err != nil {
		t.Fatalf("GetPRsForReview() failed: %v", err)
	}

	// Should return without error even if no PRs found
	t.Logf("Found %d PR(s) for AI review", len(prs))

	// Verify structure if PRs returned
	for _, pr := range prs {
		if pr.Repository == "" {
			t.Errorf("PR #%d has empty Repository field", pr.Number)
		}
		if pr.Author == "" {
			t.Errorf("PR #%d has empty Author field", pr.Number)
		}
		t.Logf("PR #%d: %s by @%s", pr.Number, pr.Title, pr.Author)
	}
}

// TestCooldownStore_Integration tests cooldown persistence
func TestCooldownStore_Integration(t *testing.T) {
	tmpDir := t.TempDir()

	store, err := storage.NewCooldownStore(tmpDir)
	if err != nil {
		t.Fatalf("Failed to create cooldown store: %v", err)
	}

	// Verify directory created
	if _, err := os.Stat(tmpDir); os.IsNotExist(err) {
		t.Errorf("Cooldown directory not created: %s", tmpDir)
	}

	// Test load non-existent (should return empty list)
	list, err := store.Load("owner/repo", 123)
	if err != nil {
		t.Errorf("Load() failed: %v", err)
	}
	if list.PRNumber != 123 || list.Repository != "owner/repo" {
		t.Errorf("Unexpected empty list structure: %+v", list)
	}

	// Test save and reload
	list.Nudges = append(list.Nudges, models.NudgeRecord{
		PRNumber:      123,
		Repository:    "owner/repo",
		ReviewerLogin: "reviewer1",
		LastNudgedAt:  time.Now(),
		CooldownUntil: time.Now().Add(24 * time.Hour),
	})

	if err := store.Save(list); err != nil {
		t.Errorf("Save() failed: %v", err)
	}

	// Verify file created
	expectedPath := filepath.Join(tmpDir, "owner-repo-123.yml")
	if _, err := os.Stat(expectedPath); os.IsNotExist(err) {
		t.Errorf("Cooldown file not created: %s", expectedPath)
	}

	// Reload and verify
	reloaded, err := store.Load("owner/repo", 123)
	if err != nil {
		t.Errorf("Load() after save failed: %v", err)
	}
	if len(reloaded.Nudges) != 1 {
		t.Errorf("Expected 1 nudge record, got %d", len(reloaded.Nudges))
	}
}
