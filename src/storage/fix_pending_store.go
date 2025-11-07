package storage

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/rbean/nagflow/src/models"
	"gopkg.in/yaml.v3"
)

// FixPendingStore manages fix-pending lists
type FixPendingStore struct {
	baseDir string
}

// NewFixPendingStore creates a new fix-pending store
func NewFixPendingStore(baseDir string) (*FixPendingStore, error) {
	if err := os.MkdirAll(baseDir, 0700); err != nil {
		return nil, fmt.Errorf("failed to create fix-pending directory: %w", err)
	}
	return &FixPendingStore{baseDir: baseDir}, nil
}

// Load retrieves the fix-pending list for a PR
func (s *FixPendingStore) Load(repo string, prNumber int) (*models.FixPendingList, error) {
	path := s.filePath(repo, prNumber)
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return &models.FixPendingList{
			PRNumber:     prNumber,
			Repository:   repo,
			PendingFixes: []models.FixPendingItem{},
		}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	var list models.FixPendingList
	if err := yaml.Unmarshal(data, &list); err != nil {
		return nil, fmt.Errorf("failed to parse file: %w", err)
	}

	if list.PendingFixes == nil {
		list.PendingFixes = []models.FixPendingItem{}
	}

	return &list, nil
}

// Save persists the fix-pending list
func (s *FixPendingStore) Save(list *models.FixPendingList) error {
	path := s.filePath(list.Repository, list.PRNumber)
	data, err := yaml.Marshal(list)
	if err != nil {
		return fmt.Errorf("failed to marshal: %w", err)
	}

	tempPath := path + ".tmp"
	if err := os.WriteFile(tempPath, data, 0600); err != nil {
		return fmt.Errorf("failed to write temp file: %w", err)
	}

	if err := os.Rename(tempPath, path); err != nil {
		os.Remove(tempPath)
		return fmt.Errorf("failed to rename: %w", err)
	}

	return nil
}

func (s *FixPendingStore) filePath(repo string, prNumber int) string {
	safeName := strings.ReplaceAll(repo, "/", "-")
	filename := fmt.Sprintf("%s-%d.yml", safeName, prNumber)
	return filepath.Join(s.baseDir, filename)
}
