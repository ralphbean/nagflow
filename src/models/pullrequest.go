package models

import (
	"fmt"
	"time"
)

// PullRequest represents a GitHub pull request with review information
type PullRequest struct {
	Repository         string    `json:"repository"` // T009: Repository in "owner/repo" format
	Number             int       `json:"number"`
	Title              string    `json:"title"`
	Body               string    `json:"body"`
	Author             string    `json:"author"`
	URL                string    `json:"url"`
	State              string    `json:"state"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"` // For sorting by last activity
	ReviewDecision     string    `json:"review_decision"`
	RequestedReviewers []string  `json:"requested_reviewers"`
	Reviews            []Review  `json:"reviews"`
	Additions          int       `json:"additions"`           // Lines added
	Deletions          int       `json:"deletions"`           // Lines deleted
	ChangedFiles       int       `json:"changed_files"`       // Number of files changed
	StatusCheckRollup  string    `json:"status_check_rollup"` // CI status
	IsDraft            bool      `json:"is_draft"`            // T010: Whether PR is a draft
}

// HasPendingReviewers returns true if there are reviewers who haven't approved
func (pr *PullRequest) HasPendingReviewers() bool {
	return len(pr.GetPendingReviewers()) > 0
}

// GetPendingReviewers returns list of reviewers who haven't approved
func (pr *PullRequest) GetPendingReviewers() []string {
	approvedReviewers := make(map[string]bool)

	// Mark reviewers who have approved
	for _, review := range pr.Reviews {
		if review.State == "APPROVED" {
			approvedReviewers[review.Author] = true
		}
	}

	// Find requested reviewers who haven't approved
	pending := []string{}
	for _, reviewer := range pr.RequestedReviewers {
		if !approvedReviewers[reviewer] {
			pending = append(pending, reviewer)
		}
	}

	return pending
}

// GetSizeCategory returns "Small", "Medium", or "Large" based on total lines changed
// T033: Thresholds: Small (≤300), Medium (≤1000), Large (>1000)
func (pr *PullRequest) GetSizeCategory() string {
	totalLines := pr.Additions + pr.Deletions
	if totalLines <= 300 {
		return "Small"
	} else if totalLines <= 1000 {
		return "Medium"
	}
	return "Large"
}

// GetCIStatus returns formatted CI status indicator
// T034: Maps StatusCheckRollup to indicators (✓/✗/○/-)
func (pr *PullRequest) GetCIStatus() string {
	switch pr.StatusCheckRollup {
	case "SUCCESS":
		return "✓ All checks passing"
	case "FAILURE":
		return "✗ Some checks failing"
	case "PENDING":
		return "○ Checks pending"
	default:
		return "- No checks configured"
	}
}

// GetTimeSinceUpdate returns formatted timestamp with both absolute and relative time
// T035: Format: "YYYY-MM-DD (X time ago)"
func (pr *PullRequest) GetTimeSinceUpdate() string {
	absolute := pr.UpdatedAt.Format("2006-01-02")
	relative := humanizeTime(time.Since(pr.UpdatedAt))
	return absolute + " (" + relative + ")"
}

// humanizeTime converts duration to human-readable format
func humanizeTime(d time.Duration) string {
	if d < time.Minute {
		return "just now"
	} else if d < time.Hour {
		mins := int(d.Minutes())
		if mins == 1 {
			return "1 minute ago"
		}
		return fmt.Sprintf("%d minutes ago", mins)
	} else if d < 24*time.Hour {
		hours := int(d.Hours())
		if hours == 1 {
			return "1 hour ago"
		}
		return fmt.Sprintf("%d hours ago", hours)
	} else {
		days := int(d.Hours() / 24)
		if days == 1 {
			return "1 day ago"
		}
		return fmt.Sprintf("%d days ago", days)
	}
}
