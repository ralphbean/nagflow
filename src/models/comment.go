// Package models defines the core data structures for nagflow
package models

import "time"

// Comment represents a single comment on a PR (issue comment or review comment)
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

// Author represents the author of a comment
type Author struct {
	// Login is the GitHub username
	Login string `json:"login"`
}
