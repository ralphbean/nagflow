package services

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/rbean/nagflow/src/lib"
	"github.com/rbean/nagflow/src/models"
)

// CommentTracker provides PR comment detection and tracking
type CommentTracker struct {
	stateDir string
	store    models.CommentStateStore
}

// NewCommentTracker creates a new comment tracker
func NewCommentTracker(stateDir string, store models.CommentStateStore) *CommentTracker {
	return &CommentTracker{
		stateDir: stateDir,
		store:    store,
	}
}

// PR represents a minimal PR structure for tracking
type PR struct {
	Number     int    `json:"number"`
	Repository string `json:"-"` // Set by caller
}

// GetMyPRs fetches PRs authored by the current user
// T017 [P] [US1] Implement GetMyPRs()
func (ct *CommentTracker) GetMyPRs() ([]PR, error) {
	args := []string{
		"search", "prs",
		"--author", "@me",
		"--state", "open",
		"--json", "number,repository",
	}

	result := lib.RunCommand("gh", args, 30*time.Second)
	if result.Error != nil {
		return nil, fmt.Errorf("gh search prs failed: %w (stderr: %s)", result.Error, result.Stderr)
	}

	var ghResponse []struct {
		Number     int `json:"number"`
		Repository struct {
			Owner struct {
				Login string `json:"login"`
			} `json:"owner"`
			Name string `json:"name"`
		} `json:"repository"`
	}

	if err := json.Unmarshal([]byte(result.Stdout), &ghResponse); err != nil {
		return nil, fmt.Errorf("failed to parse gh response: %w", err)
	}

	prs := make([]PR, len(ghResponse))
	for i, ghPR := range ghResponse {
		prs[i] = PR{
			Number:     ghPR.Number,
			Repository: fmt.Sprintf("%s/%s", ghPR.Repository.Owner.Login, ghPR.Repository.Name),
		}
	}

	return prs, nil
}

// GetReviewRequestedPRs fetches PRs where the current user is a requested reviewer
// T024 [US2] Implement GetReviewRequestedPRs()
func (ct *CommentTracker) GetReviewRequestedPRs() ([]PR, error) {
	args := []string{
		"search", "prs",
		"--review-requested", "@me",
		"--state", "open",
		"--json", "number,repository",
	}

	result := lib.RunCommand("gh", args, 30*time.Second)
	if result.Error != nil {
		return nil, fmt.Errorf("gh search prs failed: %w (stderr: %s)", result.Error, result.Stderr)
	}

	var ghResponse []struct {
		Number     int `json:"number"`
		Repository struct {
			Owner struct {
				Login string `json:"login"`
			} `json:"owner"`
			Name string `json:"name"`
		} `json:"repository"`
	}

	if err := json.Unmarshal([]byte(result.Stdout), &ghResponse); err != nil {
		return nil, fmt.Errorf("failed to parse gh response: %w", err)
	}

	prs := make([]PR, len(ghResponse))
	for i, ghPR := range ghResponse {
		prs[i] = PR{
			Number:     ghPR.Number,
			Repository: fmt.Sprintf("%s/%s", ghPR.Repository.Owner.Login, ghPR.Repository.Name),
		}
	}

	return prs, nil
}

// GetPRComments fetches all comments for a specific PR
// T018 [P] [US1] Implement GetPRComments()
func (ct *CommentTracker) GetPRComments(repo string, prNumber int) ([]models.Comment, error) {
	args := []string{
		"pr", "view", fmt.Sprintf("%d", prNumber),
		"--repo", repo,
		"--json", "comments",
	}

	result := lib.RunCommand("gh", args, 30*time.Second)
	if result.Error != nil {
		return nil, fmt.Errorf("gh pr view failed: %w (stderr: %s)", result.Error, result.Stderr)
	}

	var ghResponse struct {
		Comments []struct {
			ID        string        `json:"id"`
			Author    models.Author `json:"author"`
			Body      string        `json:"body"`
			CreatedAt time.Time     `json:"createdAt"`
			UpdatedAt time.Time     `json:"updatedAt"`
			URL       string        `json:"url"`
		} `json:"comments"`
	}

	if err := json.Unmarshal([]byte(result.Stdout), &ghResponse); err != nil {
		return nil, fmt.Errorf("failed to parse gh response: %w", err)
	}

	comments := make([]models.Comment, len(ghResponse.Comments))
	for i, ghComment := range ghResponse.Comments {
		comments[i] = models.Comment{
			ID:         ghComment.ID,
			Author:     ghComment.Author,
			Body:       ghComment.Body,
			CreatedAt:  ghComment.CreatedAt,
			UpdatedAt:  ghComment.UpdatedAt,
			HTMLURL:    ghComment.URL,
			PRNumber:   prNumber,
			Repository: repo,
		}
	}

	return comments, nil
}

// GetUnprocessedComments returns unprocessed comments for a specific PR
// T020 [US1] Implement CommentTracker.GetUnprocessedComments()
func (ct *CommentTracker) GetUnprocessedComments(repo string, prNumber int) ([]models.Comment, error) {
	// Load state
	state, err := ct.store.Load(repo, prNumber)
	if err != nil {
		return nil, fmt.Errorf("failed to load state: %w", err)
	}

	// Fetch comments from GitHub
	allComments, err := ct.GetPRComments(repo, prNumber)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch comments: %w", err)
	}

	// Filter unprocessed
	var unprocessed []models.Comment
	for _, comment := range allComments {
		if state.IsUnprocessed(comment) {
			unprocessed = append(unprocessed, comment)
		}
	}

	return unprocessed, nil
}

// GetUnprocessedCommentsForUser returns all unprocessed comments for the current user
// T025 [US2] Implement CommentTracker.GetUnprocessedCommentsForUser()
func (ct *CommentTracker) GetUnprocessedCommentsForUser() (map[string][]models.Comment, error) {
	result := make(map[string][]models.Comment)

	// Get PRs authored by user
	myPRs, err := ct.GetMyPRs()
	if err != nil {
		return nil, fmt.Errorf("failed to get my PRs: %w", err)
	}

	// Get PRs where user is reviewer
	reviewPRs, err := ct.GetReviewRequestedPRs()
	if err != nil {
		return nil, fmt.Errorf("failed to get review PRs: %w", err)
	}

	// Combine and deduplicate
	allPRs := append(myPRs, reviewPRs...)
	seen := make(map[string]bool)
	var uniquePRs []PR
	for _, pr := range allPRs {
		key := fmt.Sprintf("%s#%d", pr.Repository, pr.Number)
		if !seen[key] {
			seen[key] = true
			uniquePRs = append(uniquePRs, pr)
		}
	}

	// Get unprocessed comments for each PR
	for _, pr := range uniquePRs {
		comments, err := ct.GetUnprocessedComments(pr.Repository, pr.Number)
		if err != nil {
			// Log error but continue with other PRs
			continue
		}

		if len(comments) > 0 {
			key := fmt.Sprintf("%s#%d", pr.Repository, pr.Number)
			result[key] = comments
		}
	}

	return result, nil
}

// MarkProcessed marks a comment as processed
// T033 [US3] Implement CommentTracker.MarkProcessed()
func (ct *CommentTracker) MarkProcessed(repo string, prNumber int, commentID string) error {
	// Load state
	state, err := ct.store.Load(repo, prNumber)
	if err != nil {
		return fmt.Errorf("failed to load state: %w", err)
	}

	// Check if already processed (idempotent)
	if state.IsProcessed(commentID) {
		return nil
	}

	// Add to processed list
	state.ProcessedCommentIDs = append(state.ProcessedCommentIDs, commentID)

	// Save state
	if err := ct.store.Save(state); err != nil {
		return fmt.Errorf("failed to save state: %w", err)
	}

	return nil
}

// UpdateLastSeen updates the last seen timestamp for a PR
// T037 [US4] Implement CommentTracker.UpdateLastSeen()
func (ct *CommentTracker) UpdateLastSeen(repo string, prNumber int) error {
	// Load state
	state, err := ct.store.Load(repo, prNumber)
	if err != nil {
		return fmt.Errorf("failed to load state: %w", err)
	}

	// Update timestamp
	state.LastSeenAt = time.Now().UTC()

	// Save state
	if err := ct.store.Save(state); err != nil {
		return fmt.Errorf("failed to save state: %w", err)
	}

	return nil
}

// GetActivityState returns the current activity state for a PR
// T038 [US4] Implement CommentTracker.GetActivityState()
func (ct *CommentTracker) GetActivityState(repo string, prNumber int) (*models.PRActivityState, error) {
	return ct.store.Load(repo, prNumber)
}
