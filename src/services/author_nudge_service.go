package services

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/manifoldco/promptui"
	"github.com/rbean/nagflow/src/lib"
	"github.com/rbean/nagflow/src/models"
	"github.com/rbean/nagflow/src/storage"
)

// AuthorNudgeService handles author nudging for PRs where user is reviewer
type AuthorNudgeService struct {
	cooldownStore *storage.CooldownStore
	config        NudgeConfig
}

// NewAuthorNudgeService creates a new author nudge service
func NewAuthorNudgeService(cooldownStore *storage.CooldownStore, config NudgeConfig) *AuthorNudgeService {
	return &AuthorNudgeService{
		cooldownStore: cooldownStore,
		config:        config,
	}
}

// PRWithAuthor represents a PR where user is requested as reviewer
type PRWithAuthor struct {
	Number     int       `json:"number"`
	Repository string    `json:"repository"`
	Title      string    `json:"title"`
	UpdatedAt  time.Time `json:"updatedAt"`
	Author     string    `json:"author"`
	IsStale    bool
	CanNudge   bool
}

// GetStalePRsAsReviewer retrieves PRs where user is reviewer and should nudge author
func (ans *AuthorNudgeService) GetStalePRsAsReviewer() ([]PRWithAuthor, error) {
	// Step 1: Get basic PR list (gh search prs doesn't support --review-requested flag)
	args := []string{
		"search", "prs",
		"--state", "open",
		"--json", "number,repository,title,updatedAt,author",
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
		Title     string    `json:"title"`
		UpdatedAt time.Time `json:"updatedAt"`
		Author    struct {
			Login string `json:"login"`
		} `json:"author"`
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

	var stalePRs []PRWithAuthor
	now := time.Now()

	for _, pr := range prs {
		// Check if stale (no update in StaleDuration)
		timeSinceUpdate := now.Sub(pr.UpdatedAt)
		if timeSinceUpdate < ans.config.StaleDuration {
			continue // Not stale yet
		}

		// Step 2: Get detailed info including review requests
		detailArgs := []string{
			"pr", "view",
			fmt.Sprintf("%d", pr.Number),
			"--repo", pr.Repository.NameWithOwner,
			"--json", "reviewRequests",
		}

		detailResult := lib.RunCommand("gh", detailArgs, 10*time.Second)
		if detailResult.ExitCode != 0 {
			continue // Skip if can't get details
		}

		var prDetails struct {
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

		prData := PRWithAuthor{
			Number:     pr.Number,
			Repository: pr.Repository.NameWithOwner,
			Title:      pr.Title,
			UpdatedAt:  pr.UpdatedAt,
			Author:     pr.Author.Login,
			IsStale:    true,
		}

		// Load cooldown state
		cooldownList, err := ans.cooldownStore.Load(pr.Repository.NameWithOwner, pr.Number)
		if err != nil {
			return nil, fmt.Errorf("failed to load cooldown state: %w", err)
		}

		// Check if author can be nudged (not in cooldown)
		prData.CanNudge = ans.canNudgeAuthor(cooldownList, pr.Author.Login, now)

		// Only include PRs where we can nudge the author
		if prData.CanNudge {
			stalePRs = append(stalePRs, prData)
		}
	}

	return stalePRs, nil
}

// canNudgeAuthor checks if an author can be nudged (not in cooldown)
func (ans *AuthorNudgeService) canNudgeAuthor(cooldownList *models.CooldownList, authorLogin string, now time.Time) bool {
	for _, nudge := range cooldownList.Nudges {
		if nudge.AuthorLogin == authorLogin {
			// Check if still in cooldown
			if now.Before(nudge.CooldownUntil) {
				return false
			}
		}
	}
	return true
}

// NudgeAuthors runs the interactive workflow to nudge authors
func (ans *AuthorNudgeService) NudgeAuthors() error {
	stalePRs, err := ans.GetStalePRsAsReviewer()
	if err != nil {
		return fmt.Errorf("failed to get stale PRs: %w", err)
	}

	if len(stalePRs) == 0 {
		fmt.Println("✓ No stale PRs where you are reviewer")
		return nil
	}

	fmt.Printf("\nFound %d stale PR(s) where you are requested reviewer:\n\n", len(stalePRs))

	// Process each PR
	for _, pr := range stalePRs {
		if err := ans.processPR(pr); err != nil {
			fmt.Printf("⚠ Error processing PR #%d: %v\n", pr.Number, err)
			continue
		}
	}

	fmt.Println("\n✓ Author nudging complete")
	return nil
}

// processPR handles nudging for a single PR
func (ans *AuthorNudgeService) processPR(pr PRWithAuthor) error {
	fmt.Printf("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n")
	fmt.Printf("PR #%d: %s\n", pr.Number, pr.Title)
	fmt.Printf("Repository: %s\n", pr.Repository)
	fmt.Printf("Author: @%s\n", pr.Author)
	fmt.Printf("Last updated: %s ago\n\n", time.Since(pr.UpdatedAt).Round(time.Hour))

	// Generate default message
	defaultMsg := fmt.Sprintf("@%s Could you please address the review comments? Thanks!", pr.Author)

	// Let user edit message
	editPrompt := promptui.Prompt{
		Label:   fmt.Sprintf("Message for @%s", pr.Author),
		Default: defaultMsg,
	}

	message, err := editPrompt.Run()
	if err != nil {
		return fmt.Errorf("failed to get message: %w", err)
	}

	// Preview and approve loop (Constitution Principle VI)
	for {
		fmt.Printf("\n━━━ Preview ━━━\n%s\n━━━━━━━━━━━━━━━\n\n", message)

		approvePrompt := promptui.Select{
			Label: "Action",
			Items: []string{"Approve and post", "Edit message", "Skip this PR", "Cancel all"},
		}

		_, action, err := approvePrompt.Run()
		if err != nil {
			return fmt.Errorf("approval prompt failed: %w", err)
		}

		switch action {
		case "Approve and post":
			// Post comment via gh CLI
			if err := ans.postComment(pr.Repository, pr.Number, message); err != nil {
				return fmt.Errorf("failed to post comment: %w", err)
			}

			// Record nudge in cooldown tracker
			if err := ans.recordNudge(pr.Repository, pr.Number, pr.Author); err != nil {
				return fmt.Errorf("failed to record nudge: %w", err)
			}

			fmt.Printf("✓ Posted nudge to @%s and recorded cooldown\n\n", pr.Author)
			return nil

		case "Edit message":
			editPrompt := promptui.Prompt{
				Label:   "Edit message",
				Default: message,
			}
			message, err = editPrompt.Run()
			if err != nil {
				return fmt.Errorf("failed to edit message: %w", err)
			}
			continue

		case "Skip this PR":
			fmt.Printf("⊘ Skipped PR #%d\n\n", pr.Number)
			return nil

		case "Cancel all":
			return fmt.Errorf("author nudging cancelled by user")
		}
	}
}

// postComment posts a comment to a PR
func (ans *AuthorNudgeService) postComment(repo string, prNumber int, message string) error {
	args := []string{
		"pr", "comment",
		fmt.Sprintf("%d", prNumber),
		"--repo", repo,
		"--body", message,
	}

	result := lib.RunCommand("gh", args, 10*time.Second)
	if result.ExitCode != 0 {
		return fmt.Errorf("gh command failed: %s", result.Stderr)
	}

	return nil
}

// recordNudge records a nudge in the cooldown tracker
func (ans *AuthorNudgeService) recordNudge(repo string, prNumber int, author string) error {
	cooldownList, err := ans.cooldownStore.Load(repo, prNumber)
	if err != nil {
		return err
	}

	now := time.Now()
	cooldownUntil := now.Add(ans.config.CooldownDuration)

	// Update or add nudge record
	found := false
	for i := range cooldownList.Nudges {
		if cooldownList.Nudges[i].AuthorLogin == author {
			cooldownList.Nudges[i].LastNudgedAt = now
			cooldownList.Nudges[i].CooldownUntil = cooldownUntil
			found = true
			break
		}
	}

	if !found {
		cooldownList.Nudges = append(cooldownList.Nudges, models.NudgeRecord{
			PRNumber:    prNumber,
			Repository:  repo,
			AuthorLogin: author,
			LastNudgedAt:  now,
			CooldownUntil: cooldownUntil,
		})
	}

	return ans.cooldownStore.Save(cooldownList)
}
