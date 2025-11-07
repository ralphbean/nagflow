package models

import "time"

// PRActivityState represents the tracking state for a single PR
// This is persisted to disk between runs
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

// IsProcessed returns true if the given comment has been marked as processed
func (s *PRActivityState) IsProcessed(commentID string) bool {
	for _, id := range s.ProcessedCommentIDs {
		if id == commentID {
			return true
		}
	}
	return false
}

// IsUnprocessed returns true if the given comment is unprocessed
// A comment is unprocessed if it was created after LastSeenAt AND
// is not in the ProcessedCommentIDs list
func (s *PRActivityState) IsUnprocessed(c Comment) bool {
	// Zero time means never seen, so all comments are unprocessed
	if s.LastSeenAt.IsZero() {
		return true
	}

	// Comment created after last seen AND not explicitly processed
	return c.CreatedAt.After(s.LastSeenAt) && !s.IsProcessed(c.ID)
}

// CommentStateStore is an interface for persisting and retrieving PRActivityState
type CommentStateStore interface {
	// Load retrieves the state for a specific PR
	// Returns empty state (not error) if file doesn't exist (first run)
	Load(repo string, prNumber int) (*PRActivityState, error)

	// Save persists the state for a specific PR
	Save(state *PRActivityState) error

	// Delete removes the state for a specific PR
	// Returns nil if file doesn't exist (idempotent)
	Delete(repo string, prNumber int) error

	// List returns all tracked PRs
	List() ([]*PRActivityState, error)
}
