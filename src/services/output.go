package services

import (
	"encoding/json"
	"fmt"

	"github.com/rbean/nagflow/src/lib"
	"github.com/rbean/nagflow/src/models"
)

// OutputService handles formatting and displaying output
type OutputService struct {
	format string // "text" or "json"
}

// NewOutputService creates a new OutputService instance
func NewOutputService(format string) *OutputService {
	return &OutputService{
		format: format,
	}
}

// DisplayPullRequests outputs the list of pull requests
func (s *OutputService) DisplayPullRequests(prs []*models.PullRequest) error {
	if len(prs) == 0 {
		if s.format == "json" {
			fmt.Println("[]")
		} else {
			fmt.Println("No pull requests found.")
		}
		return nil
	}

	if s.format == "json" {
		data, err := json.MarshalIndent(prs, "", "  ")
		if err != nil {
			return fmt.Errorf("failed to marshal PRs to JSON: %w", err)
		}
		fmt.Println(string(data))
	} else {
		fmt.Printf("Found %d pull request(s):\n\n", len(prs))
		for _, pr := range prs {
			fmt.Printf("#%d: %s\n", pr.Number, pr.Title)
			fmt.Printf("  Author: %s\n", pr.Author)
			fmt.Printf("  State: %s\n", pr.State)
			fmt.Printf("  URL: %s\n", pr.URL)

			if len(pr.RequestedReviewers) > 0 {
				fmt.Printf("  Requested Reviewers: ")
				for i, reviewer := range pr.RequestedReviewers {
					if i > 0 {
						fmt.Printf(", ")
					}
					fmt.Printf("%s", reviewer)
				}
				fmt.Println()
			}

			pending := pr.GetPendingReviewers()
			if len(pending) > 0 {
				fmt.Printf("  Pending Reviewers: ")
				for i, reviewer := range pending {
					if i > 0 {
						fmt.Printf(", ")
					}
					fmt.Printf("%s", reviewer)
				}
				fmt.Println()
			}

			fmt.Println()
		}
	}

	return nil
}

// DisplayPRSummary displays enhanced PR summary with repository, description, size, CI status, and timestamps
// T041: Enhanced display for interactive workflow
func (s *OutputService) DisplayPRSummary(pr *models.PullRequest) error {
	if s.format == "json" {
		// JSON output - delegate to DisplayPullRequests for consistency
		return s.DisplayPullRequests([]*models.PullRequest{pr})
	}

	// Text format with enhanced fields
	fmt.Printf("=== %s PR #%d: %s ===\n", pr.Repository, pr.Number, pr.Title)
	fmt.Printf("Repository: %s\n", pr.Repository)

	// Description preview (first 200 chars)
	if pr.Body != "" {
		description := lib.TruncateString(pr.Body, 200)
		fmt.Printf("Description: %s\n", description)
	}

	// Size category with details
	if pr.Additions > 0 || pr.Deletions > 0 || pr.ChangedFiles > 0 {
		fmt.Printf("Size: %s (%d files, +%d/-%d lines)\n",
			pr.GetSizeCategory(), pr.ChangedFiles, pr.Additions, pr.Deletions)
	}

	// CI status
	fmt.Printf("CI Status: %s\n", pr.GetCIStatus())

	// Last activity with absolute and relative time
	fmt.Printf("Last Updated: %s\n", pr.GetTimeSinceUpdate())

	// Clickable URL using OSC 8 hyperlinks
	fmt.Printf("URL: %s\n", lib.FormatHyperlink(pr.URL, pr.URL))

	// Author
	fmt.Printf("Author: %s\n", pr.Author)

	// Pending reviewers
	pending := pr.GetPendingReviewers()
	if len(pending) > 0 {
		fmt.Printf("Pending Reviewers: ")
		for i, reviewer := range pending {
			if i > 0 {
				fmt.Printf(", ")
			}
			fmt.Printf("%s", reviewer)
		}
		fmt.Println()
	}

	fmt.Println()
	return nil
}

// DisplayReminderMessage outputs a reminder message
func (s *OutputService) DisplayReminderMessage(msg *models.ReminderMessage) error {
	if s.format == "json" {
		data, err := json.MarshalIndent(msg, "", "  ")
		if err != nil {
			return fmt.Errorf("failed to marshal message to JSON: %w", err)
		}
		fmt.Println(string(data))
	} else {
		fmt.Printf("Reminder for %s (PR #%d: %s)\n", msg.Reviewer, msg.PRNumber, msg.PRTitle)
		fmt.Printf("Generated: %v\n\n", msg.Generated)
		fmt.Println(msg.Message)
		fmt.Println()
	}

	return nil
}

// DisplayError outputs an error message
func (s *OutputService) DisplayError(err error) error {
	if s.format == "json" {
		errObj := struct {
			Error string `json:"error"`
		}{
			Error: err.Error(),
		}
		data, _ := json.MarshalIndent(errObj, "", "  ")
		fmt.Println(string(data))
	} else {
		fmt.Printf("Error: %v\n", err)
	}

	return nil
}
