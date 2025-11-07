// Package comment provides the public API for PR comment tracking.
// This contract defines the interface used by Features 003-007.
//
// Contract Version: 1.0.0
// Feature: 002-comment-tracking
// Date: 2025-11-07
package comment

import (
	"time"
)

// Tracker provides PR comment detection and state tracking capabilities.
// This is the primary interface for Features 003-007 to interact with
// comment tracking functionality.
type Tracker interface {
	// GetUnprocessedComments returns all comments on the specified PR that
	// have not been marked as processed.
	//
	// A comment is considered unprocessed if:
	// 1. It was created after the last seen timestamp for this PR, AND
	// 2. Its ID is not in the processed comments list
	//
	// Parameters:
	//   - repo: Repository in "owner/repo" format
	//   - prNumber: PR number
	//
	// Returns:
	//   - List of unprocessed comments (empty if all processed)
	//   - Error if GitHub API call fails or state cannot be loaded
	//
	// Contract guarantees:
	//   - Idempotent: calling multiple times returns same results
	//   - Returns empty list (not error) if PR has no comments
	//   - Comments ordered by CreatedAt (oldest first)
	GetUnprocessedComments(repo string, prNumber int) ([]Comment, error)

	// GetUnprocessedCommentsForUser returns all unprocessed comments across
	// all PRs where the user is involved (either as author or reviewer).
	//
	// This combines results from:
	//   - PRs authored by user (from `gh pr list --author @me`)
	//   - PRs where user is requested reviewer (from `gh search prs --review-requested @me`)
	//
	// Returns:
	//   - Map of PR identifier to list of unprocessed comments
	//   - Error if GitHub API calls fail
	//
	// Contract guarantees:
	//   - PR identifier format: "owner/repo#123"
	//   - Empty map (not error) if no unprocessed comments
	GetUnprocessedCommentsForUser() (map[string][]Comment, error)

	// MarkProcessed marks a specific comment as processed, preventing it from
	// appearing in future GetUnprocessedComments calls for this PR.
	//
	// Parameters:
	//   - repo: Repository in "owner/repo" format
	//   - prNumber: PR number
	//   - commentID: GitHub comment ID
	//
	// Returns:
	//   - Error if state cannot be loaded or saved
	//
	// Contract guarantees:
	//   - Idempotent: marking same comment twice is safe (no-op)
	//   - Persists state to disk immediately
	//   - Atomic: state update succeeds or fails completely
	MarkProcessed(repo string, prNumber int, commentID string) error

	// UpdateLastSeen updates the last seen timestamp for a PR to the current time.
	// This is typically called after displaying comments to the user, even if
	// they don't process them immediately.
	//
	// Parameters:
	//   - repo: Repository in "owner/repo" format
	//   - prNumber: PR number
	//
	// Returns:
	//   - Error if state cannot be loaded or saved
	//
	// Contract guarantees:
	//   - Sets lastSeenAt to current UTC time
	//   - Does not modify processedCommentIDs
	//   - Idempotent: safe to call multiple times
	UpdateLastSeen(repo string, prNumber int) error

	// GetActivityState returns the current activity state for a PR.
	// This is primarily for debugging and statistics display.
	//
	// Parameters:
	//   - repo: Repository in "owner/repo" format
	//   - prNumber: PR number
	//
	// Returns:
	//   - Current activity state (never nil)
	//   - Error if state cannot be loaded
	//
	// Contract guarantees:
	//   - Returns empty state (not error) for never-tracked PR
	//   - Read-only: does not modify state
	GetActivityState(repo string, prNumber int) (*PRActivityState, error)
}

// Comment represents a single comment on a PR.
type Comment struct {
	// ID is the GitHub comment ID (e.g., "IC_kwDOAbc123")
	ID string `json:"id"`

	// Author is the GitHub user who created the comment
	Author Author `json:"author"`

	// Body is the comment text content (markdown)
	Body string `json:"body"`

	// CreatedAt is when the comment was created
	CreatedAt time.Time `json:"createdAt"`

	// UpdatedAt is when the comment was last edited (optional)
	UpdatedAt time.Time `json:"updatedAt,omitempty"`

	// HTMLURL is the URL to view the comment on GitHub
	HTMLURL string `json:"url"`

	// PRNumber is the PR this comment belongs to (set by tracker, not from GitHub)
	PRNumber int `json:"-"`

	// Repository is the repo in "owner/repo" format (set by tracker, not from GitHub)
	Repository string `json:"-"`
}

// Author represents the author of a comment.
type Author struct {
	// Login is the GitHub username
	Login string `json:"login"`
}

// PRActivityState represents the tracking state for a single PR.
// This is persisted to disk between runs.
type PRActivityState struct {
	// PRNumber is the PR number
	PRNumber int `yaml:"prNumber"`

	// Repository is the repo in "owner/repo" format
	Repository string `yaml:"repository"`

	// LastSeenAt is the timestamp when comments were last checked
	LastSeenAt time.Time `yaml:"lastSeenAt"`

	// ProcessedCommentIDs is the list of comment IDs marked as processed
	ProcessedCommentIDs []string `yaml:"processedCommentIDs"`
}

// IsProcessed returns true if the given comment has been marked as processed.
func (s *PRActivityState) IsProcessed(commentID string) bool {
	for _, id := range s.ProcessedCommentIDs {
		if id == commentID {
			return true
		}
	}
	return false
}

// IsUnprocessed returns true if the given comment is unprocessed.
// A comment is unprocessed if it was created after LastSeenAt AND
// is not in the ProcessedCommentIDs list.
func (s *PRActivityState) IsUnprocessed(c Comment) bool {
	// Zero time means never seen, so all comments are unprocessed
	if s.LastSeenAt.IsZero() {
		return true
	}

	// Comment created after last seen AND not explicitly processed
	return c.CreatedAt.After(s.LastSeenAt) && !s.IsProcessed(c.ID)
}

// NewTracker creates a new comment tracker instance.
//
// Parameters:
//   - stateDir: Directory for storing state files (e.g., ~/.config/nagflow/comment-state)
//
// Returns:
//   - Tracker instance
//   - Error if stateDir cannot be created
//
// Contract guarantees:
//   - Creates stateDir if it doesn't exist
//   - Uses YAMLStore for persistence
//   - GitHub operations use `gh` CLI (must be installed and authenticated)
func NewTracker(stateDir string) (Tracker, error) {
	// Implementation in src/lib/comment/tracker.go
	panic("not implemented")
}

// Example Usage (for contract tests):
//
// tracker, err := comment.NewTracker("~/.config/nagflow/comment-state")
// if err != nil {
//     log.Fatal(err)
// }
//
// // Get unprocessed comments for a specific PR
// comments, err := tracker.GetUnprocessedComments("owner/repo", 123)
// if err != nil {
//     log.Fatal(err)
// }
//
// for _, c := range comments {
//     fmt.Printf("Unprocessed comment from %s: %s\n", c.Author.Login, c.Body)
//
//     // Process the comment...
//
//     // Mark as processed
//     if err := tracker.MarkProcessed("owner/repo", 123, c.ID); err != nil {
//         log.Fatal(err)
//     }
// }
