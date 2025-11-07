package storage

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/rbean/nagflow/src/models"
	"gopkg.in/yaml.v3"
)

// CooldownStore implements nudge cooldown tracking using YAML files
type CooldownStore struct {
	baseDir string // e.g., ~/.config/nagflow/nudge-cooldowns/
}

// NewCooldownStore creates a new YAML-based cooldown store
func NewCooldownStore(baseDir string) (*CooldownStore, error) {
	// Create directory if it doesn't exist
	if err := os.MkdirAll(baseDir, 0700); err != nil {
		return nil, fmt.Errorf("failed to create cooldown directory: %w", err)
	}

	return &CooldownStore{baseDir: baseDir}, nil
}

// Load retrieves the cooldown list for a specific PR
func (s *CooldownStore) Load(repo string, prNumber int) (*models.CooldownList, error) {
	path := s.filePath(repo, prNumber)

	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		// First run: return empty list
		return &models.CooldownList{
			PRNumber:   prNumber,
			Repository: repo,
			Nudges:     []models.NudgeRecord{},
		}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to read cooldown file: %w", err)
	}

	var list models.CooldownList
	if err := yaml.Unmarshal(data, &list); err != nil {
		return nil, fmt.Errorf("failed to parse cooldown file: %w", err)
	}

	// Ensure slices are initialized (not nil)
	if list.Nudges == nil {
		list.Nudges = []models.NudgeRecord{}
	}

	return &list, nil
}

// Save persists the cooldown list for a specific PR
func (s *CooldownStore) Save(list *models.CooldownList) error {
	path := s.filePath(list.Repository, list.PRNumber)

	data, err := yaml.Marshal(list)
	if err != nil {
		return fmt.Errorf("failed to marshal cooldown list: %w", err)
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

// Delete removes the cooldown list for a specific PR
func (s *CooldownStore) Delete(repo string, prNumber int) error {
	path := s.filePath(repo, prNumber)

	err := os.Remove(path)
	if os.IsNotExist(err) {
		return nil // Idempotent: already deleted
	}
	if err != nil {
		return fmt.Errorf("failed to delete cooldown file: %w", err)
	}

	return nil
}

// List returns all tracked cooldown lists
func (s *CooldownStore) List() ([]*models.CooldownList, error) {
	entries, err := os.ReadDir(s.baseDir)
	if err != nil {
		if os.IsNotExist(err) {
			return []*models.CooldownList{}, nil
		}
		return nil, fmt.Errorf("failed to list cooldown directory: %w", err)
	}

	var lists []*models.CooldownList
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".yml") {
			continue
		}

		// Read and parse each cooldown file
		data, err := os.ReadFile(filepath.Join(s.baseDir, entry.Name()))
		if err != nil {
			// Skip files that can't be read
			continue
		}

		var list models.CooldownList
		if err := yaml.Unmarshal(data, &list); err != nil {
			// Skip files that can't be parsed
			continue
		}

		lists = append(lists, &list)
	}

	return lists, nil
}

// filePath generates the file path for a PR's cooldown list
// Format: {baseDir}/{owner}-{repo}-{pr}.yml
func (s *CooldownStore) filePath(repo string, prNumber int) string {
	// Convert owner/repo to owner-repo for filename safety
	safeName := safeRepoName(repo)
	filename := fmt.Sprintf("%s-%d.yml", safeName, prNumber)
	return filepath.Join(s.baseDir, filename)
}
