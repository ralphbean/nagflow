package services

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/manifoldco/promptui"
	"github.com/rbean/nagflow/src/lib"
)

// BatchReviewService handles batch approval of chore PRs
type BatchReviewService struct {
	classifier *ChoreClassifier
}

// NewBatchReviewService creates a new batch review service
func NewBatchReviewService(classifier *ChoreClassifier) *BatchReviewService {
	return &BatchReviewService{
		classifier: classifier,
	}
}

// ChorePR represents a PR identified as a chore
type ChorePR struct {
	Number     int      `json:"number"`
	Repository string   `json:"repository"`
	Title      string   `json:"title"`
	Author     string   `json:"author"`
	Category   string   `json:"category"`
	Files      []string `json:"files"`
	HTMLURL    string   `json:"htmlUrl"`
}

// GetChorePRsAsReviewer retrieves chore PRs where user is requested reviewer
func (brs *BatchReviewService) GetChorePRsAsReviewer() ([]ChorePR, error) {
	// Step 1: Get basic PR list (gh search prs doesn't support all fields)
	args := []string{
		"search", "prs",
		"--state", "open",
		"--json", "number,repository,title,author,url",
		"--limit", "100",
	}

	result := lib.RunCommand("gh", args, 60*time.Second)
	if result.ExitCode != 0 {
		return nil, fmt.Errorf("gh command failed: %s", result.Stderr)
	}

	var prs []struct {
		Number     int    `json:"number"`
		Repository struct {
			NameWithOwner string `json:"nameWithOwner"`
		} `json:"repository"`
		Title  string `json:"title"`
		Author struct {
			Login string `json:"login"`
		} `json:"author"`
		URL string `json:"url"`
	}

	if err := json.Unmarshal([]byte(result.Stdout), &prs); err != nil {
		return nil, fmt.Errorf("failed to parse PR list: %w", err)
	}

	// Get current user to filter
	currentUserArgs := []string{"api", "user", "--jq", ".login"}
	currentUserResult := lib.RunCommand("gh", currentUserArgs, 10*time.Second)
	if currentUserResult.ExitCode != 0 {
		return nil, fmt.Errorf("failed to get current user: %s", currentUserResult.Stderr)
	}
	currentUser := string(currentUserResult.Stdout[:len(currentUserResult.Stdout)-1])

	var chorePRs []ChorePR

	for _, pr := range prs {
		// Step 2: Get detailed info including files and review requests
		detailArgs := []string{
			"pr", "view",
			fmt.Sprintf("%d", pr.Number),
			"--repo", pr.Repository.NameWithOwner,
			"--json", "files,reviewRequests",
		}

		detailResult := lib.RunCommand("gh", detailArgs, 10*time.Second)
		if detailResult.ExitCode != 0 {
			continue // Skip if can't get details
		}

		var prDetails struct {
			Files []struct {
				Path string `json:"path"`
			} `json:"files"`
			ReviewRequests []struct {
				Login string `json:"login"`
			} `json:"reviewRequests"`
		}

		if err := json.Unmarshal([]byte(detailResult.Stdout), &prDetails); err != nil {
			continue // Skip if can't parse
		}

		// Check if current user is requested reviewer
		isRequestedReviewer := false
		for _, rr := range prDetails.ReviewRequests {
			if rr.Login == currentUser {
				isRequestedReviewer = true
				break
			}
		}

		if !isRequestedReviewer {
			continue // Skip if not requested reviewer
		}

		// Extract file paths
		filePaths := make([]string, len(prDetails.Files))
		for i, f := range prDetails.Files {
			filePaths[i] = f.Path
		}

		// Check if it's a chore
		if brs.classifier.IsChore(pr.Title, filePaths) {
			chorePR := ChorePR{
				Number:     pr.Number,
				Repository: pr.Repository.NameWithOwner,
				Title:      pr.Title,
				Author:     pr.Author.Login,
				Category:   brs.classifier.GetChoreCategory(pr.Title),
				Files:      filePaths,
				HTMLURL:    pr.URL,
			}
			chorePRs = append(chorePRs, chorePR)
		}
	}

	return chorePRs, nil
}

// BatchReview runs the interactive batch review workflow
func (brs *BatchReviewService) BatchReview() error {
	chorePRs, err := brs.GetChorePRsAsReviewer()
	if err != nil {
		return fmt.Errorf("failed to get chore PRs: %w", err)
	}

	if len(chorePRs) == 0 {
		fmt.Println("✓ No chore PRs found for batch review")
		return nil
	}

	fmt.Printf("\nFound %d chore PR(s) for batch review:\n\n", len(chorePRs))

	// Group by category
	categorized := make(map[string][]ChorePR)
	for _, pr := range chorePRs {
		categorized[pr.Category] = append(categorized[pr.Category], pr)
	}

	// Process each category
	for category, prs := range categorized {
		if err := brs.processCategory(category, prs); err != nil {
			return err
		}
	}

	fmt.Println("\n✓ Batch review complete")
	return nil
}

// processCategory handles batch review for a category of chore PRs
func (brs *BatchReviewService) processCategory(category string, prs []ChorePR) error {
	fmt.Printf("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n")
	fmt.Printf("Category: %s (%d PRs)\n\n", category, len(prs))

	for _, pr := range prs {
		fmt.Printf("  #%d: %s (@%s)\n", pr.Number, pr.Title, pr.Author)
	}

	// Ask if user wants to batch approve this category
	approvePrompt := promptui.Select{
		Label: fmt.Sprintf("Approve all %d PRs in this category?", len(prs)),
		Items: []string{"Yes, approve all with LGTM", "Review individually", "Skip category"},
	}

	_, action, err := approvePrompt.Run()
	if err != nil {
		return err
	}

	switch action {
	case "Yes, approve all with LGTM":
		// Batch approve all PRs in category
		for _, pr := range prs {
			if err := brs.approvePR(pr, "LGTM"); err != nil {
				fmt.Printf("⚠ Failed to approve #%d: %v\n", pr.Number, err)
				continue
			}
			fmt.Printf("✓ Approved #%d\n", pr.Number)
		}

	case "Review individually":
		// Process each PR individually
		for _, pr := range prs {
			if err := brs.reviewPRIndividually(pr); err != nil {
				return err
			}
		}

	case "Skip category":
		fmt.Printf("⊘ Skipped %s category\n\n", category)
		return nil
	}

	return nil
}

// reviewPRIndividually handles individual review for a single PR
func (brs *BatchReviewService) reviewPRIndividually(pr ChorePR) error {
	fmt.Printf("\n━━━ PR #%d ━━━\n", pr.Number)
	fmt.Printf("Title: %s\n", pr.Title)
	fmt.Printf("Author: @%s\n", pr.Author)
	fmt.Printf("Files: %v\n\n", pr.Files)

	reviewPrompt := promptui.Select{
		Label: "Action",
		Items: []string{"Approve with LGTM", "Approve with custom message", "Skip"},
	}

	_, action, err := reviewPrompt.Run()
	if err != nil {
		return err
	}

	switch action {
	case "Approve with LGTM":
		if err := brs.approvePR(pr, "LGTM"); err != nil {
			return err
		}
		fmt.Printf("✓ Approved #%d\n", pr.Number)

	case "Approve with custom message":
		msgPrompt := promptui.Prompt{
			Label:   "Approval message",
			Default: "LGTM",
		}
		msg, err := msgPrompt.Run()
		if err != nil {
			return err
		}

		if err := brs.approvePR(pr, msg); err != nil {
			return err
		}
		fmt.Printf("✓ Approved #%d with custom message\n", pr.Number)

	case "Skip":
		fmt.Printf("⊘ Skipped #%d\n", pr.Number)
	}

	return nil
}

// approvePR approves a PR with a review comment
func (brs *BatchReviewService) approvePR(pr ChorePR, message string) error {
	args := []string{
		"pr", "review",
		fmt.Sprintf("%d", pr.Number),
		"--repo", pr.Repository,
		"--approve",
		"--body", message,
	}

	result := lib.RunCommand("gh", args, 10*time.Second)
	if result.ExitCode != 0 {
		return fmt.Errorf("gh command failed: %s", result.Stderr)
	}

	return nil
}
