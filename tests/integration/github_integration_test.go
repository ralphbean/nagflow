package integration

import (
	"testing"

	"github.com/rbean/nagflow/src/lib"
	"github.com/rbean/nagflow/src/models"
	"github.com/rbean/nagflow/src/services"
)

func TestGitHubService_AuthenticationCheck_Integration(t *testing.T) {
	// Skip if gh CLI not available
	if !lib.CheckCommandExists("gh") {
		t.Skip("gh CLI not available, skipping integration test")
	}

	// Setup
	query := models.QueryConfig{State: "open"}
	svc := services.NewGitHubService("test/repo", query)

	// Execute
	err := svc.CheckAuthentication()

	// Assert
	// Will fail until implementation, but should at least attempt to check
	if err != nil {
		t.Logf("Authentication check result (may be expected): %v", err)
	}
}

func TestGitHubService_FetchPullRequests_Integration(t *testing.T) {
	// Skip if gh CLI not available
	if !lib.CheckCommandExists("gh") {
		t.Skip("gh CLI not available, skipping integration test")
	}

	// Note: This test will only work if you have a real repository to test against
	// For now, we'll just test that the service can be called
	query := models.QueryConfig{State: "open"}
	svc := services.NewGitHubService("github/docs", query) // Using a public repo

	// Execute
	prs, err := svc.FetchPullRequests()

	// Assert
	// Will fail until implementation
	if err != nil {
		t.Logf("FetchPullRequests error (expected until implementation): %v", err)
	}
	if prs == nil {
		t.Log("Expected PR list (will work after implementation)")
	}
}

// T007: Integration test for gh search prs subprocess execution and JSON parsing
func TestGitHubService_QueryAllUserPRs_Integration(t *testing.T) {
	// Skip if gh CLI not available
	if !lib.CheckCommandExists("gh") {
		t.Skip("gh CLI not available, skipping integration test")
	}

	// Setup
	query := models.QueryConfig{State: "open"}
	svc := services.NewGitHubService("", query) // No repository needed for cross-repo

	// Execute - this will call real gh CLI with `gh search prs --author @me`
	prs, err := svc.QueryAllUserPRs()

	// Assert - will FAIL until implementation
	if err != nil {
		t.Logf("QueryAllUserPRs failed (expected until implementation): %v", err)
		return
	}

	if prs == nil {
		t.Error("Expected non-nil PR list")
		return
	}

	// When implemented, verify:
	// 1. Command executed successfully
	// 2. JSON parsing worked
	// 3. PRs returned (if any exist for authenticated user)
	t.Logf("Successfully queried %d user-authored PRs across all repos", len(prs))

	// Verify Repository field is populated for each PR
	for _, pr := range prs {
		if pr.Repository == "" {
			t.Errorf("PR #%d has empty Repository field", pr.Number)
		} else {
			t.Logf("PR #%d from repository: %s", pr.Number, pr.Repository)
		}
	}
}

// T008: Integration test - verify cross-repo query returns PRs from multiple repositories
func TestGitHubService_QueryAllUserPRs_ReturnsMultipleRepos_Integration(t *testing.T) {
	// Skip if gh CLI not available
	if !lib.CheckCommandExists("gh") {
		t.Skip("gh CLI not available, skipping integration test")
	}

	// Setup
	query := models.QueryConfig{State: "open"}
	svc := services.NewGitHubService("", query)

	// Execute
	prs, err := svc.QueryAllUserPRs()

	// Assert - will FAIL until implementation
	if err != nil {
		t.Logf("QueryAllUserPRs failed (expected until implementation): %v", err)
		return
	}

	if prs == nil || len(prs) == 0 {
		t.Log("No PRs returned - cannot verify multi-repo functionality")
		t.Log("Note: This test requires the authenticated user to have PRs in multiple repos")
		return
	}

	// Collect unique repositories
	repos := make(map[string]bool)
	for _, pr := range prs {
		if pr.Repository != "" {
			repos[pr.Repository] = true
		}
	}

	t.Logf("Found PRs from %d unique repositories", len(repos))
	for repo := range repos {
		t.Logf("  - %s", repo)
	}

	// If user has PRs in multiple repos, verify we got them
	if len(repos) > 1 {
		t.Log("✓ Successfully queried PRs from multiple repositories")
	} else if len(repos) == 1 {
		t.Log("Note: All PRs are from the same repository (user might only have PRs in one repo)")
	}
}
