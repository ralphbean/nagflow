// Package comment provides the public API for PR comment tracking.
// This is the interface used by Features 003-007.
package comment

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/rbean/nagflow/src/models"
	"github.com/rbean/nagflow/src/services"
	"github.com/rbean/nagflow/src/storage"
)

// Tracker provides PR comment detection and state tracking capabilities
type Tracker interface {
	// GetUnprocessedComments returns all comments on the specified PR that
	// have not been marked as processed
	GetUnprocessedComments(repo string, prNumber int) ([]models.Comment, error)

	// GetUnprocessedCommentsForUser returns all unprocessed comments across
	// all PRs where the user is involved
	GetUnprocessedCommentsForUser() (map[string][]models.Comment, error)

	// MarkProcessed marks a specific comment as processed
	MarkProcessed(repo string, prNumber int, commentID string) error

	// UpdateLastSeen updates the last seen timestamp for a PR
	UpdateLastSeen(repo string, prNumber int) error

	// GetActivityState returns the current activity state for a PR
	GetActivityState(repo string, prNumber int) (*models.PRActivityState, error)
}

// trackerImpl implements the Tracker interface
type trackerImpl struct {
	internal *services.CommentTracker
}

// NewTracker creates a new comment tracker instance
// T041 Implement NewTracker() constructor
func NewTracker(stateDir string) (Tracker, error) {
	// Expand home directory if needed
	if stateDir == "" {
		homeDir, err := os.UserHomeDir()
		if err != nil {
			return nil, fmt.Errorf("failed to get home directory: %w", err)
		}
		stateDir = filepath.Join(homeDir, ".config", "nagflow", "comment-state")
	}

	// Create YAML store
	store, err := storage.NewYAMLStore(stateDir)
	if err != nil {
		return nil, fmt.Errorf("failed to create state store: %w", err)
	}

	// Create comment tracker
	tracker := services.NewCommentTracker(stateDir, store)

	return &trackerImpl{
		internal: tracker,
	}, nil
}

// T042 Wire internal CommentTracker to public Tracker interface

func (t *trackerImpl) GetUnprocessedComments(repo string, prNumber int) ([]models.Comment, error) {
	return t.internal.GetUnprocessedComments(repo, prNumber)
}

func (t *trackerImpl) GetUnprocessedCommentsForUser() (map[string][]models.Comment, error) {
	return t.internal.GetUnprocessedCommentsForUser()
}

func (t *trackerImpl) MarkProcessed(repo string, prNumber int, commentID string) error {
	return t.internal.MarkProcessed(repo, prNumber, commentID)
}

func (t *trackerImpl) UpdateLastSeen(repo string, prNumber int) error {
	return t.internal.UpdateLastSeen(repo, prNumber)
}

func (t *trackerImpl) GetActivityState(repo string, prNumber int) (*models.PRActivityState, error) {
	return t.internal.GetActivityState(repo, prNumber)
}
