package models

import "time"

// FixPendingItem represents a comment marked for code fix
type FixPendingItem struct {
	CommentID   string    `yaml:"commentID"`
	Description string    `yaml:"description"`
	Priority    string    `yaml:"priority"` // "high", "normal", "low"
	AddedAt     time.Time `yaml:"addedAt"`
}

// FixPendingList is the collection of pending fixes for a PR
type FixPendingList struct {
	PRNumber     int               `yaml:"prNumber"`
	Repository   string            `yaml:"repository"`
	PendingFixes []FixPendingItem  `yaml:"pendingFixes"`
}
