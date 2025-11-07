package storage

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/rbean/nagflow/src/models"
	"gopkg.in/yaml.v3"
)

// YAMLStore implements CommentStateStore using YAML files
type YAMLStore struct {
	baseDir string // e.g., ~/.config/nagflow/comment-state/
}

// NewYAMLStore creates a new YAML-based comment state store
func NewYAMLStore(baseDir string) (*YAMLStore, error) {
	// Create directory if it doesn't exist
	if err := os.MkdirAll(baseDir, 0700); err != nil {
		return nil, fmt.Errorf("failed to create state directory: %w", err)
	}

	return &YAMLStore{baseDir: baseDir}, nil
}

// Load retrieves the state for a specific PR
func (s *YAMLStore) Load(repo string, prNumber int) (*models.PRActivityState, error) {
	path := s.statePath(repo, prNumber)

	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		// First run: return empty state
		return &models.PRActivityState{
			PRNumber:            prNumber,
			Repository:          repo,
			LastSeenAt:          time.Time{}, // zero time
			ProcessedCommentIDs: []string{},
		}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to read state file: %w", err)
	}

	var state models.PRActivityState
	if err := yaml.Unmarshal(data, &state); err != nil {
		return nil, fmt.Errorf("failed to parse state file: %w", err)
	}

	// Ensure slices are initialized (not nil)
	if state.ProcessedCommentIDs == nil {
		state.ProcessedCommentIDs = []string{}
	}

	return &state, nil
}

// Save persists the state for a specific PR
func (s *YAMLStore) Save(state *models.PRActivityState) error {
	path := s.statePath(state.Repository, state.PRNumber)

	data, err := yaml.Marshal(state)
	if err != nil {
		return fmt.Errorf("failed to marshal state: %w", err)
	}

	// Atomic write: write to temp, then rename
	tempPath := path + ".tmp"
	if err := os.WriteFile(tempPath, data, 0600); err != nil {
		return fmt.Errorf("failed to write temp file: %w", err)
	}

	if err := os.Rename(tempPath, path); err != nil {
		// Clean up temp file on rename failure
		os.Remove(tempPath)
		return fmt.Errorf("failed to rename temp file: %w", err)
	}

	return nil
}

// Delete removes the state for a specific PR
func (s *YAMLStore) Delete(repo string, prNumber int) error {
	path := s.statePath(repo, prNumber)

	err := os.Remove(path)
	if os.IsNotExist(err) {
		return nil // Idempotent: already deleted
	}
	if err != nil {
		return fmt.Errorf("failed to delete state file: %w", err)
	}

	return nil
}

// List returns all tracked PRs
func (s *YAMLStore) List() ([]*models.PRActivityState, error) {
	entries, err := os.ReadDir(s.baseDir)
	if err != nil {
		if os.IsNotExist(err) {
			return []*models.PRActivityState{}, nil
		}
		return nil, fmt.Errorf("failed to list state directory: %w", err)
	}

	var states []*models.PRActivityState
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".yml") {
			continue
		}

		// Read and parse each state file
		data, err := os.ReadFile(filepath.Join(s.baseDir, entry.Name()))
		if err != nil {
			// Skip files that can't be read
			continue
		}

		var state models.PRActivityState
		if err := yaml.Unmarshal(data, &state); err != nil {
			// Skip files that can't be parsed
			continue
		}

		states = append(states, &state)
	}

	return states, nil
}

// statePath generates the file path for a PR's state
// Format: {baseDir}/{owner}-{repo}-{pr}.yml
func (s *YAMLStore) statePath(repo string, prNumber int) string {
	// Convert owner/repo to owner-repo for filename safety
	safeName := safeRepoName(repo)
	filename := fmt.Sprintf("%s-%d.yml", safeName, prNumber)
	return filepath.Join(s.baseDir, filename)
}

// safeRepoName converts "owner/repo" to "owner-repo" for safe filenames
func safeRepoName(repo string) string {
	return strings.ReplaceAll(repo, "/", "-")
}
