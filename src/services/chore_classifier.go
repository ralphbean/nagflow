package services

import (
	"strings"
)

// ChoreClassifier identifies low-risk "chore" PRs
type ChoreClassifier struct{}

// NewChoreClassifier creates a new chore classifier
func NewChoreClassifier() *ChoreClassifier {
	return &ChoreClassifier{}
}

// IsChore determines if a PR appears to be a low-risk chore
func (cc *ChoreClassifier) IsChore(title string, files []string) bool {
	// Chore keywords in title
	choreTitleKeywords := []string{
		"chore:",
		"deps:",
		"build:",
		"ci:",
		"docs:",
		"style:",
		"refactor:",
		"test:",
		"bump",
		"update dependencies",
	}

	titleLower := strings.ToLower(title)
	for _, keyword := range choreTitleKeywords {
		if strings.Contains(titleLower, keyword) {
			return true
		}
	}

	// Check files for chore patterns
	if cc.hasOnlyChoreFiles(files) {
		return true
	}

	return false
}

// hasOnlyChoreFiles checks if all changed files are chore-like
func (cc *ChoreClassifier) hasOnlyChoreFiles(files []string) bool {
	if len(files) == 0 {
		return false
	}

	choreFilePatterns := []string{
		".md",
		".txt",
		"go.mod",
		"go.sum",
		"package.json",
		"package-lock.json",
		"yarn.lock",
		".gitignore",
		"Makefile",
		"Dockerfile",
		".github/",
		".gitlab/",
		"docs/",
		"README",
		"LICENSE",
		"CHANGELOG",
	}

	for _, file := range files {
		isChoreFile := false
		for _, pattern := range choreFilePatterns {
			if strings.Contains(file, pattern) {
				isChoreFile = true
				break
			}
		}
		if !isChoreFile {
			return false // Found a non-chore file
		}
	}

	return true // All files are chore files
}

// GetChoreCategory returns a category for the chore
func (cc *ChoreClassifier) GetChoreCategory(title string) string {
	titleLower := strings.ToLower(title)

	if strings.Contains(titleLower, "deps:") || strings.Contains(titleLower, "bump") {
		return "Dependency Update"
	}
	if strings.Contains(titleLower, "docs:") {
		return "Documentation"
	}
	if strings.Contains(titleLower, "ci:") || strings.Contains(titleLower, "build:") {
		return "Build/CI"
	}
	if strings.Contains(titleLower, "style:") || strings.Contains(titleLower, "format") {
		return "Code Style"
	}
	if strings.Contains(titleLower, "test:") {
		return "Tests"
	}

	return "General Chore"
}
