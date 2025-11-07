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

// NudgeService handles reviewer nudging with cooldown tracking
type NudgeService struct {
	cooldownStore *storage.CooldownStore
	config        NudgeConfig
}

// NudgeConfig holds configuration for nudging behavior
type NudgeConfig struct {
	StaleDuration    time.Duration // How long before PR is considered stale
	CooldownDuration time.Duration // How long between nudges to same reviewer
}

// DefaultNudgeConfig returns sensible defaults
func DefaultNudgeConfig() NudgeConfig {
	return NudgeConfig{
		StaleDuration:    48 * time.Hour,  // 48 hours
		CooldownDuration: 24 * time.Hour,  // 24 hours between nudges
	}
}

// NewNudgeService creates a new nudge service
func NewNudgeService(cooldownStore *storage.CooldownStore, config NudgeConfig) *NudgeService {
	return &NudgeService{
		cooldownStore: cooldownStore,
		config:        config,
	}
}

// ReviewRequest represents a pending review request
type ReviewRequest struct {
	Login      string    `json:"login"`
	RequestedAt time.Time `json:"requestedAt"`
}

// PRWithReviewers represents a PR with its pending review requests
type PRWithReviewers struct {
	Number            int             `json:"number"`
	Repository        string          `json:"repository"`
	Title             string          `json:"title"`
	UpdatedAt         time.Time       `json:"updatedAt"`
	ReviewRequests    []ReviewRequest `json:"reviewRequests"`
	IsStale           bool
	ReviewersToNudge  []string
}

// GetStalePRsWithReviewers retrieves user's PRs that need reviewer nudging
func (ns *NudgeService) GetStalePRsWithReviewers() ([]PRWithReviewers, error) {
	// Step 1: Get user's open PRs (basic info only - gh search prs has limited fields)
	args := []string{
		"search", "prs",
		"--author", "@me",
		"--state", "open",
		"--json", "number,repository,title,updatedAt",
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
		Title     string    `json:"title"`
		UpdatedAt time.Time `json:"updatedAt"`
	}

	if err := json.Unmarshal([]byte(result.Stdout), &prs); err != nil {
		return nil, fmt.Errorf("failed to parse PR list: %w", err)
	}

	var stalePRs []PRWithReviewers
	now := time.Now()

	for _, pr := range prs {
		// Check if stale (no update in StaleDuration)
		timeSinceUpdate := now.Sub(pr.UpdatedAt)
		if timeSinceUpdate < ns.config.StaleDuration {
			continue // Not stale yet
		}

		// Step 2: Get detailed PR info including review requests
		// Use gh pr view since gh search prs doesn't support reviewRequests field
		detailArgs := []string{
			"pr", "view",
			fmt.Sprintf("%d", pr.Number),
			"--repo", pr.Repository.NameWithOwner,
			"--json", "reviewRequests",
		}

		detailResult := lib.RunCommand("gh", detailArgs, 10*time.Second)
		if detailResult.ExitCode != 0 {
			// Skip this PR if we can't get details
			continue
		}

		var prDetails struct {
			ReviewRequests []struct {
				Login string `json:"login"`
			} `json:"reviewRequests"`
		}

		if err := json.Unmarshal([]byte(detailResult.Stdout), &prDetails); err != nil {
			// Skip this PR if we can't parse details
			continue
		}

		prData := PRWithReviewers{
			Number:            pr.Number,
			Repository:        pr.Repository.NameWithOwner,
			Title:             pr.Title,
			UpdatedAt:         pr.UpdatedAt,
			ReviewRequests:    make([]ReviewRequest, 0),
			IsStale:           true,
			ReviewersToNudge:  make([]string, 0),
		}

		// Convert review requests
		for _, rr := range prDetails.ReviewRequests {
			prData.ReviewRequests = append(prData.ReviewRequests, ReviewRequest{
				Login:      rr.Login,
				RequestedAt: pr.UpdatedAt, // Approximation
			})
		}

		// Load cooldown state
		cooldownList, err := ns.cooldownStore.Load(pr.Repository.NameWithOwner, pr.Number)
		if err != nil {
			return nil, fmt.Errorf("failed to load cooldown state: %w", err)
		}

		// Check which reviewers can be nudged (not in cooldown)
		for _, reviewer := range prData.ReviewRequests {
			if ns.canNudgeReviewer(cooldownList, reviewer.Login, now) {
				prData.ReviewersToNudge = append(prData.ReviewersToNudge, reviewer.Login)
			}
		}

		// Only include PRs with reviewers that can be nudged
		if len(prData.ReviewersToNudge) > 0 {
			stalePRs = append(stalePRs, prData)
		}
	}

	return stalePRs, nil
}

// canNudgeReviewer checks if a reviewer can be nudged (not in cooldown)
func (ns *NudgeService) canNudgeReviewer(cooldownList *models.CooldownList, reviewerLogin string, now time.Time) bool {
	for _, nudge := range cooldownList.Nudges {
		if nudge.ReviewerLogin == reviewerLogin {
			// Check if still in cooldown
			if now.Before(nudge.CooldownUntil) {
				return false
			}
		}
	}
	return true
}

// NudgeReviewers runs the interactive workflow to nudge reviewers
func (ns *NudgeService) NudgeReviewers() error {
	stalePRs, err := ns.GetStalePRsWithReviewers()
	if err != nil {
		return fmt.Errorf("failed to get stale PRs: %w", err)
	}

	if len(stalePRs) == 0 {
		fmt.Println("✓ No stale PRs with reviewers to nudge")
		return nil
	}

	fmt.Printf("\nFound %d stale PR(s) with reviewers to nudge:\n\n", len(stalePRs))

	// Process each PR
	for _, pr := range stalePRs {
		if err := ns.processPR(pr); err != nil {
			fmt.Printf("⚠ Error processing PR #%d: %v\n", pr.Number, err)
			continue
		}
	}

	fmt.Println("\n✓ Nudging complete")
	return nil
}

// processPR handles nudging for a single PR
func (ns *NudgeService) processPR(pr PRWithReviewers) error {
	fmt.Printf("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n")
	fmt.Printf("PR #%d: %s\n", pr.Number, pr.Title)
	fmt.Printf("Repository: %s\n", pr.Repository)
	fmt.Printf("Last updated: %s ago\n", time.Since(pr.UpdatedAt).Round(time.Hour))
	fmt.Printf("Reviewers to nudge: %v\n\n", pr.ReviewersToNudge)

	// For each reviewer that can be nudged
	for _, reviewer := range pr.ReviewersToNudge {
		if err := ns.nudgeReviewer(pr, reviewer); err != nil {
			return err
		}
	}

	return nil
}

// nudgeReviewer handles nudging a single reviewer
func (ns *NudgeService) nudgeReviewer(pr PRWithReviewers, reviewer string) error {
	// Generate default message
	defaultMsg := fmt.Sprintf("@%s Gentle reminder to review this PR when you get a chance. Thanks!", reviewer)

	// Let user edit message
	editPrompt := promptui.Prompt{
		Label:   fmt.Sprintf("Message for @%s", reviewer),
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
			Items: []string{"Approve and post", "Edit message", "Skip this reviewer", "Cancel all"},
		}

		_, action, err := approvePrompt.Run()
		if err != nil {
			return fmt.Errorf("approval prompt failed: %w", err)
		}

		switch action {
		case "Approve and post":
			// Post comment via gh CLI
			if err := ns.postComment(pr.Repository, pr.Number, message); err != nil {
				return fmt.Errorf("failed to post comment: %w", err)
			}

			// Record nudge in cooldown tracker
			if err := ns.recordNudge(pr.Repository, pr.Number, reviewer); err != nil {
				return fmt.Errorf("failed to record nudge: %w", err)
			}

			fmt.Printf("✓ Posted nudge to @%s and recorded cooldown\n\n", reviewer)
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

		case "Skip this reviewer":
			fmt.Printf("⊘ Skipped @%s\n\n", reviewer)
			return nil

		case "Cancel all":
			return fmt.Errorf("nudging cancelled by user")
		}
	}
}

// postComment posts a comment to a PR
func (ns *NudgeService) postComment(repo string, prNumber int, message string) error {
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
func (ns *NudgeService) recordNudge(repo string, prNumber int, reviewer string) error {
	cooldownList, err := ns.cooldownStore.Load(repo, prNumber)
	if err != nil {
		return err
	}

	now := time.Now()
	cooldownUntil := now.Add(ns.config.CooldownDuration)

	// Update or add nudge record
	found := false
	for i := range cooldownList.Nudges {
		if cooldownList.Nudges[i].ReviewerLogin == reviewer {
			cooldownList.Nudges[i].LastNudgedAt = now
			cooldownList.Nudges[i].CooldownUntil = cooldownUntil
			found = true
			break
		}
	}

	if !found {
		cooldownList.Nudges = append(cooldownList.Nudges, models.NudgeRecord{
			PRNumber:      prNumber,
			Repository:    repo,
			ReviewerLogin: reviewer,
			LastNudgedAt:  now,
			CooldownUntil: cooldownUntil,
		})
	}

	return ns.cooldownStore.Save(cooldownList)
}
