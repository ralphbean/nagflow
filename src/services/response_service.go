package services

import (
	"fmt"
	"strings"
	"time"

	"github.com/manifoldco/promptui"
	"github.com/rbean/nagflow/src/lib"
	"github.com/rbean/nagflow/src/models"
	"github.com/rbean/nagflow/src/storage"
)

// TrackerInterface for comment tracking (subset needed by response workflow)
type TrackerInterface interface {
	GetUnprocessedCommentsForUser() (map[string][]models.Comment, error)
	MarkProcessed(repo string, prNumber int, commentID string) error
}

// ResponseService handles comment response workflow
type ResponseService struct {
	tracker         TrackerInterface
	fixPendingStore *storage.FixPendingStore
}

// NewResponseService creates a new response service
func NewResponseService(tracker TrackerInterface, fixPendingStore *storage.FixPendingStore) *ResponseService {
	return &ResponseService{
		tracker:         tracker,
		fixPendingStore: fixPendingStore,
	}
}

// ProcessComments runs the interactive workflow
func (s *ResponseService) ProcessComments() error {
	// Get all unprocessed comments
	allComments, err := s.tracker.GetUnprocessedCommentsForUser()
	if err != nil {
		return fmt.Errorf("failed to get comments: %w", err)
	}

	if len(allComments) == 0 {
		fmt.Println("✓ No unprocessed comments found")
		return nil
	}

	// Process each PR's comments
	for prID, comments := range allComments {
		fmt.Printf("\n━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n")
		fmt.Printf("PR: %s (%d unprocessed comments)\n", prID, len(comments))
		fmt.Printf("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n\n")

		for _, c := range comments {
			if err := s.processComment(c); err != nil {
				fmt.Printf("Error processing comment: %v\n", err)
			}
		}
	}

	return nil
}

func (s *ResponseService) processComment(c models.Comment) error {
	// Display comment
	s.displayComment(c)

	// Prompt for action
	prompt := promptui.Select{
		Label: "What would you like to do?",
		Items: []string{
			"Respond with text",
			"Update code to fix",
			"Skip for now",
		},
	}

	_, choice, err := prompt.Run()
	if err != nil {
		return err
	}

	switch choice {
	case "Respond with text":
		return s.handleTextResponse(c)
	case "Update code to fix":
		return s.handleFixPending(c)
	case "Skip for now":
		fmt.Println("⊘ Skipped")
		return nil
	}

	return nil
}

func (s *ResponseService) displayComment(c models.Comment) {
	age := time.Since(c.CreatedAt)
	ageStr := formatDuration(age)

	fmt.Printf("\n┌─ Comment from %s (%s ago)\n", c.Author.Login, ageStr)
	fmt.Printf("├─ %s\n", c.HTMLURL)
	fmt.Printf("│\n")

	lines := strings.Split(c.Body, "\n")
	for _, line := range lines {
		fmt.Printf("│  %s\n", line)
	}
	fmt.Printf("└─\n\n")
}

func (s *ResponseService) handleTextResponse(c models.Comment) error {
	// Get response text
	responsePrompt := promptui.Prompt{
		Label: "Your response",
	}

	response, err := responsePrompt.Run()
	if err != nil {
		return err
	}

	// Preview and approve loop
	for {
		fmt.Printf("\n━━━ Preview ━━━\n%s\n━━━━━━━━━━━━━━━\n\n", response)

		approvePrompt := promptui.Select{
			Label: "Action",
			Items: []string{
				"Approve and post",
				"Edit response",
				"Cancel",
			},
		}

		_, action, err := approvePrompt.Run()
		if err != nil {
			return err
		}

		switch action {
		case "Approve and post":
			// Post to GitHub
			if err := s.postComment(c.Repository, c.PRNumber, response); err != nil {
				return fmt.Errorf("failed to post: %w", err)
			}

			// Mark as processed
			if err := s.tracker.MarkProcessed(c.Repository, c.PRNumber, c.ID); err != nil {
				return fmt.Errorf("failed to mark processed: %w", err)
			}

			fmt.Println("✓ Posted and marked as processed")
			return nil

		case "Edit response":
			responsePrompt.Default = response
			response, err = responsePrompt.Run()
			if err != nil {
				return err
			}
			continue

		case "Cancel":
			fmt.Println("⊘ Cancelled")
			return nil
		}
	}
}

func (s *ResponseService) handleFixPending(c models.Comment) error {
	// Get description
	descPrompt := promptui.Prompt{
		Label:   "Fix description",
		Default: c.Body[:min(50, len(c.Body))],
	}

	desc, err := descPrompt.Run()
	if err != nil {
		return err
	}

	// Load fix-pending list
	list, err := s.fixPendingStore.Load(c.Repository, c.PRNumber)
	if err != nil {
		return err
	}

	// Add item
	list.PendingFixes = append(list.PendingFixes, models.FixPendingItem{
		CommentID:   c.ID,
		Description: desc,
		Priority:    "normal",
		AddedAt:     time.Now().UTC(),
	})

	// Save
	if err := s.fixPendingStore.Save(list); err != nil {
		return err
	}

	// Mark as processed
	if err := s.tracker.MarkProcessed(c.Repository, c.PRNumber, c.ID); err != nil {
		return err
	}

	fmt.Println("✓ Added to fix-pending list and marked as processed")
	return nil
}

func (s *ResponseService) postComment(repo string, prNumber int, body string) error {
	args := []string{
		"pr", "comment", fmt.Sprintf("%d", prNumber),
		"--body", body,
		"--repo", repo,
	}

	result := lib.RunCommand("gh", args, 30*time.Second)
	if result.Error != nil {
		return fmt.Errorf("gh command failed: %w (stderr: %s)", result.Error, result.Stderr)
	}

	return nil
}

func formatDuration(d time.Duration) string {
	hours := int(d.Hours())
	if hours < 1 {
		return fmt.Sprintf("%d minutes", int(d.Minutes()))
	} else if hours < 24 {
		return fmt.Sprintf("%d hours", hours)
	} else {
		return fmt.Sprintf("%d days", hours/24)
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
