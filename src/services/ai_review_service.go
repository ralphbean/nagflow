package services

import (
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/manifoldco/promptui"
	"github.com/rbean/nagflow/src/lib"
)

// AIReviewService handles AI-assisted code review
type AIReviewService struct {
	claudeAPIKey string
}

// NewAIReviewService creates a new AI review service
func NewAIReviewService(apiKey string) *AIReviewService {
	return &AIReviewService{
		claudeAPIKey: apiKey,
	}
}

// PRForReview represents a PR that needs review
type PRForReview struct {
	Number     int      `json:"number"`
	Repository string   `json:"repository"`
	Title      string   `json:"title"`
	Author     string   `json:"author"`
	Body       string   `json:"body"`
	Files      []string `json:"files"`
	HTMLURL    string   `json:"htmlUrl"`
}

// ReviewSuggestion represents an AI-generated review suggestion
type ReviewSuggestion struct {
	File    string
	Line    int
	Comment string
}

// GetPRsForReview retrieves PRs where user is requested reviewer
func (ars *AIReviewService) GetPRsForReview() ([]PRForReview, error) {
	// Get PRs where user is requested as reviewer
	args := []string{
		"search", "prs",
		"--review-requested", "@me",
		"--state", "open",
		"--json", "number,repository,title,author,body,files,url",
	}

	result := lib.RunCommand("gh", args, 30*time.Second)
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
		Body  string `json:"body"`
		Files []struct {
			Path string `json:"path"`
		} `json:"files"`
		URL string `json:"url"`
	}

	if err := json.Unmarshal([]byte(result.Stdout), &prs); err != nil {
		return nil, fmt.Errorf("failed to parse PR list: %w", err)
	}

	var reviewPRs []PRForReview

	for _, pr := range prs {
		// Extract file paths
		filePaths := make([]string, len(pr.Files))
		for i, f := range pr.Files {
			filePaths[i] = f.Path
		}

		reviewPR := PRForReview{
			Number:     pr.Number,
			Repository: pr.Repository.NameWithOwner,
			Title:      pr.Title,
			Author:     pr.Author.Login,
			Body:       pr.Body,
			Files:      filePaths,
			HTMLURL:    pr.URL,
		}
		reviewPRs = append(reviewPRs, reviewPR)
	}

	return reviewPRs, nil
}

// AIReview runs the AI-assisted review workflow
func (ars *AIReviewService) AIReview() error {
	prs, err := ars.GetPRsForReview()
	if err != nil {
		return fmt.Errorf("failed to get PRs for review: %w", err)
	}

	if len(prs) == 0 {
		fmt.Println("✓ No PRs found for AI-assisted review")
		return nil
	}

	fmt.Printf("\nFound %d PR(s) for AI-assisted review:\n\n", len(prs))

	// Process each PR
	for _, pr := range prs {
		if err := ars.processPR(pr); err != nil {
			fmt.Printf("⚠ Error processing PR #%d: %v\n", pr.Number, err)
			continue
		}
	}

	fmt.Println("\n✓ AI-assisted review complete")
	return nil
}

// processPR handles AI review for a single PR
func (ars *AIReviewService) processPR(pr PRForReview) error {
	fmt.Printf("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n")
	fmt.Printf("PR #%d: %s\n", pr.Number, pr.Title)
	fmt.Printf("Repository: %s\n", pr.Repository)
	fmt.Printf("Author: @%s\n", pr.Author)
	fmt.Printf("Files changed: %d\n\n", len(pr.Files))

	// Ask if user wants AI assistance
	prompt := promptui.Select{
		Label: "Action",
		Items: []string{
			"Get AI review suggestions",
			"Skip this PR",
			"Cancel all",
		},
	}

	_, action, err := prompt.Run()
	if err != nil {
		return err
	}

	switch action {
	case "Get AI review suggestions":
		return ars.generateAIReview(pr)

	case "Skip this PR":
		fmt.Printf("⊘ Skipped PR #%d\n\n", pr.Number)
		return nil

	case "Cancel all":
		return fmt.Errorf("AI review cancelled by user")
	}

	return nil
}

// generateAIReview generates AI-powered review suggestions
func (ars *AIReviewService) generateAIReview(pr PRForReview) error {
	// Check if Claude API key is available
	if ars.claudeAPIKey == "" {
		fmt.Println("ℹ Claude API key not configured.")
		fmt.Println("To enable AI-assisted review, set the ANTHROPIC_API_KEY environment variable.")
		fmt.Println("\nFor now, showing manual review workflow:")
		return ars.manualReviewWorkflow(pr)
	}

	// TODO: Implement actual Claude API call here
	// For now, fall back to manual review
	fmt.Println("ℹ AI review not yet implemented. Using manual review workflow:")
	return ars.manualReviewWorkflow(pr)
}

// manualReviewWorkflow provides a manual review interface
func (ars *AIReviewService) manualReviewWorkflow(pr PRForReview) error {
	// Get PR diff using gh CLI
	diffArgs := []string{
		"pr", "diff",
		fmt.Sprintf("%d", pr.Number),
		"--repo", pr.Repository,
	}

	result := lib.RunCommand("gh", diffArgs, 10*time.Second)
	if result.ExitCode != 0 {
		return fmt.Errorf("failed to get diff: %s", result.Stderr)
	}

	fmt.Printf("\n━━━ Diff Preview ━━━\n%s\n━━━━━━━━━━━━━━━━━━\n\n", result.Stdout[:min(500, len(result.Stdout))])
	fmt.Println("(First 500 chars of diff shown)")

	// Ask for review decision
	reviewPrompt := promptui.Select{
		Label: "Review decision",
		Items: []string{
			"Approve",
			"Request changes",
			"Comment only",
			"Skip",
		},
	}

	_, decision, err := reviewPrompt.Run()
	if err != nil {
		return err
	}

	switch decision {
	case "Approve":
		return ars.submitReview(pr, "APPROVE", "LGTM")

	case "Request changes":
		msgPrompt := promptui.Prompt{
			Label:   "Change request message",
			Default: "Please address the following issues:",
		}
		msg, err := msgPrompt.Run()
		if err != nil {
			return err
		}
		return ars.submitReview(pr, "REQUEST_CHANGES", msg)

	case "Comment only":
		msgPrompt := promptui.Prompt{
			Label:   "Comment",
			Default: "Thanks for the PR!",
		}
		msg, err := msgPrompt.Run()
		if err != nil {
			return err
		}
		return ars.submitReview(pr, "COMMENT", msg)

	case "Skip":
		fmt.Printf("⊘ Skipped PR #%d\n", pr.Number)
		return nil
	}

	return nil
}

// submitReview submits a review to GitHub
func (ars *AIReviewService) submitReview(pr PRForReview, reviewType string, message string) error {
	var args []string

	switch reviewType {
	case "APPROVE":
		args = []string{
			"pr", "review",
			fmt.Sprintf("%d", pr.Number),
			"--repo", pr.Repository,
			"--approve",
			"--body", message,
		}
	case "REQUEST_CHANGES":
		args = []string{
			"pr", "review",
			fmt.Sprintf("%d", pr.Number),
			"--repo", pr.Repository,
			"--request-changes",
			"--body", message,
		}
	case "COMMENT":
		args = []string{
			"pr", "review",
			fmt.Sprintf("%d", pr.Number),
			"--repo", pr.Repository,
			"--comment",
			"--body", message,
		}
	default:
		return fmt.Errorf("unknown review type: %s", reviewType)
	}

	result := lib.RunCommand("gh", args, 10*time.Second)
	if result.ExitCode != 0 {
		return fmt.Errorf("failed to submit review: %s", result.Stderr)
	}

	fmt.Printf("✓ Review submitted for PR #%d\n\n", pr.Number)
	return nil
}

// GetClaudeAPIKey gets the Claude API key from environment
func GetClaudeAPIKey() string {
	return os.Getenv("ANTHROPIC_API_KEY")
}
