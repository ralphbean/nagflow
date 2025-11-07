package services

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"time"

	"github.com/rbean/nagflow/src/lib"
	"github.com/rbean/nagflow/src/models"
)

// GitHubService handles GitHub API interactions via gh CLI
type GitHubService struct {
	repository string
	query      models.QueryConfig
}

// NewGitHubService creates a new GitHubService instance
func NewGitHubService(repository string, query models.QueryConfig) *GitHubService {
	return &GitHubService{
		repository: repository,
		query:      query,
	}
}

// FetchPullRequests retrieves pull requests matching the query criteria
func (s *GitHubService) FetchPullRequests() ([]*models.PullRequest, error) {
	// Build gh CLI command arguments
	args := []string{
		"pr", "list",
		"--repo", s.repository,
		"--state", s.query.State,
		"--json", "number,title,body,author,url,state,createdAt,reviewDecision,reviews",
	}

	// Add label filters if specified
	for _, label := range s.query.Labels {
		args = append(args, "--label", label)
	}

	// Execute gh command
	result := lib.RunCommand("gh", args, 30*time.Second)
	if result.Error != nil {
		return nil, fmt.Errorf("gh command failed: %w (stderr: %s)", result.Error, result.Stderr)
	}

	// Parse JSON response
	var ghPRs []struct {
		Number int    `json:"number"`
		Title  string `json:"title"`
		Body   string `json:"body"`
		Author struct {
			Login string `json:"login"`
		} `json:"author"`
		URL            string    `json:"url"`
		State          string    `json:"state"`
		CreatedAt      time.Time `json:"createdAt"`
		ReviewDecision string    `json:"reviewDecision"`
		Reviews        []struct {
			Author struct {
				Login string `json:"login"`
			} `json:"author"`
			State       string    `json:"state"`
			SubmittedAt time.Time `json:"submittedAt"`
		} `json:"reviews"`
	}

	if err := json.Unmarshal([]byte(result.Stdout), &ghPRs); err != nil {
		return nil, fmt.Errorf("failed to parse gh response: %w", err)
	}

	// Convert to our model and apply filters
	var prs []*models.PullRequest
	for _, ghPR := range ghPRs {
		// Apply age filter
		if s.query.AgeDays > 0 {
			age := time.Since(ghPR.CreatedAt)
			if age < time.Duration(s.query.AgeDays)*24*time.Hour {
				continue
			}
		}

		// Get requested reviewers (need separate API call)
		requestedReviewers, err := s.getRequestedReviewers(ghPR.Number)
		if err != nil {
			// Log but continue - this is not critical
			requestedReviewers = []string{}
		}

		// Convert reviews
		reviews := make([]models.Review, len(ghPR.Reviews))
		for i, ghReview := range ghPR.Reviews {
			reviews[i] = models.Review{
				Author:      ghReview.Author.Login,
				State:       ghReview.State,
				SubmittedAt: ghReview.SubmittedAt,
			}
		}

		pr := &models.PullRequest{
			Number:             ghPR.Number,
			Title:              ghPR.Title,
			Body:               ghPR.Body,
			Author:             ghPR.Author.Login,
			URL:                ghPR.URL,
			State:              ghPR.State,
			CreatedAt:          ghPR.CreatedAt,
			ReviewDecision:     ghPR.ReviewDecision,
			RequestedReviewers: requestedReviewers,
			Reviews:            reviews,
		}

		prs = append(prs, pr)
	}

	return prs, nil
}

// detailedPRInfo holds additional PR information not available in search results
type detailedPRInfo struct {
	ReviewDecision     string
	RequestedReviewers []string
	Reviews            []models.Review
	Additions          int
	Deletions          int
	ChangedFiles       int
	StatusCheckRollup  string
}

// getDetailedPRInfo fetches detailed PR information via gh pr view
func (s *GitHubService) getDetailedPRInfo(repo string, prNumber int) (*detailedPRInfo, error) {
	args := []string{
		"pr", "view", fmt.Sprintf("%d", prNumber),
		"--repo", repo,
		"--json", "reviewDecision,reviewRequests,reviews,additions,deletions,files,statusCheckRollup",
	}

	result := lib.RunCommand("gh", args, 10*time.Second)
	if result.Error != nil {
		return nil, result.Error
	}

	var response struct {
		ReviewDecision string `json:"reviewDecision"`
		ReviewRequests []struct {
			Login string `json:"login"`
		} `json:"reviewRequests"`
		Reviews []struct {
			Author struct {
				Login string `json:"login"`
			} `json:"author"`
			State       string    `json:"state"`
			SubmittedAt time.Time `json:"submittedAt"`
		} `json:"reviews"`
		Additions int `json:"additions"`
		Deletions int `json:"deletions"`
		Files     []struct {
			// We only need the count, so we can use an empty struct
		} `json:"files"` // GitHub returns array of file objects, not count
		StatusCheckRollup json.RawMessage `json:"statusCheckRollup"` // Can be null, string, or array
	}

	if err := json.Unmarshal([]byte(result.Stdout), &response); err != nil {
		return nil, err
	}

	// Convert requested reviewers
	requestedReviewers := make([]string, len(response.ReviewRequests))
	for i, req := range response.ReviewRequests {
		requestedReviewers[i] = req.Login
	}

	// Convert reviews
	reviews := make([]models.Review, len(response.Reviews))
	for i, ghReview := range response.Reviews {
		reviews[i] = models.Review{
			Author:      ghReview.Author.Login,
			State:       ghReview.State,
			SubmittedAt: ghReview.SubmittedAt,
		}
	}

	// Handle StatusCheckRollup - can be null, string, or array
	statusCheck := ""
	if len(response.StatusCheckRollup) > 0 && string(response.StatusCheckRollup) != "null" {
		// Try to unmarshal as string first
		var statusStr string
		if err := json.Unmarshal(response.StatusCheckRollup, &statusStr); err == nil {
			statusCheck = statusStr
		} else {
			// It might be an array - try to extract the first element's conclusion
			var statusArray []struct {
				Conclusion string `json:"conclusion"`
			}
			if err := json.Unmarshal(response.StatusCheckRollup, &statusArray); err == nil && len(statusArray) > 0 {
				statusCheck = statusArray[0].Conclusion
			}
		}
	}

	return &detailedPRInfo{
		ReviewDecision:     response.ReviewDecision,
		RequestedReviewers: requestedReviewers,
		Reviews:            reviews,
		Additions:          response.Additions,
		Deletions:          response.Deletions,
		ChangedFiles:       len(response.Files), // Count the array length
		StatusCheckRollup:  statusCheck,
	}, nil
}

// getRequestedReviewers fetches the requested reviewers for a specific PR
func (s *GitHubService) getRequestedReviewers(prNumber int) ([]string, error) {
	args := []string{
		"pr", "view", fmt.Sprintf("%d", prNumber),
		"--repo", s.repository,
		"--json", "reviewRequests",
	}

	result := lib.RunCommand("gh", args, 10*time.Second)
	if result.Error != nil {
		return nil, result.Error
	}

	var response struct {
		ReviewRequests []struct {
			Login string `json:"login"`
		} `json:"reviewRequests"`
	}

	if err := json.Unmarshal([]byte(result.Stdout), &response); err != nil {
		return nil, err
	}

	reviewers := make([]string, len(response.ReviewRequests))
	for i, req := range response.ReviewRequests {
		reviewers[i] = req.Login
	}

	return reviewers, nil
}

// CheckAuthentication verifies gh CLI authentication status
func (s *GitHubService) CheckAuthentication() error {
	if !lib.CheckCommandExists("gh") {
		return fmt.Errorf("gh CLI not found in PATH")
	}

	result := lib.RunCommand("gh", []string{"auth", "status"}, 5*time.Second)
	if result.ExitCode != 0 {
		return fmt.Errorf("gh authentication failed: %s", result.Stderr)
	}

	return nil
}

// QueryAllUserPRs retrieves all open PRs authored by the authenticated user across all repositories
// T013-T019: Cross-repository query implementation
func (s *GitHubService) QueryAllUserPRs() ([]*models.PullRequest, error) {
	// T014: Build gh search prs command arguments
	args := []string{
		"search", "prs",
		"--author", "@me",
		"--state", s.query.State,
		// T015: Use only fields available in gh search prs
		// Note: additions, deletions, files, statusCheckRollup, reviews, reviewRequests
		// are NOT available in search results - would need individual gh pr view calls
		"--json", "number,title,repository,body,author,url,state,createdAt,updatedAt,isDraft",
	}

	// Add label filters if specified
	for _, label := range s.query.Labels {
		args = append(args, "--label", label)
	}

	// Execute gh command
	result := lib.RunCommand("gh", args, 30*time.Second)
	if result.Error != nil {
		return nil, fmt.Errorf("gh search prs command failed: %w (stderr: %s)", result.Error, result.Stderr)
	}

	// Parse JSON response - only fields available in gh search prs
	var ghPRs []struct {
		Number     int    `json:"number"`
		Title      string `json:"title"`
		Repository struct {
			Name          string `json:"name"`
			NameWithOwner string `json:"nameWithOwner"` // T016: "owner/repo" format
		} `json:"repository"`
		Body   string `json:"body"`
		Author struct {
			Login string `json:"login"`
		} `json:"author"`
		URL       string    `json:"url"`
		State     string    `json:"state"`
		CreatedAt time.Time `json:"createdAt"`
		UpdatedAt time.Time `json:"updatedAt"`
		IsDraft   bool      `json:"isDraft"`
	}

	if err := json.Unmarshal([]byte(result.Stdout), &ghPRs); err != nil {
		return nil, fmt.Errorf("failed to parse gh search prs response: %w", err)
	}

	// Convert to our model and apply filters
	var prs []*models.PullRequest
	for _, ghPR := range ghPRs {
		// T018: Filter drafts unless IncludeDrafts is true
		if ghPR.IsDraft && !s.query.IncludeDrafts {
			continue
		}

		// Apply age filter
		if s.query.AgeDays > 0 {
			age := time.Since(ghPR.CreatedAt)
			if age < time.Duration(s.query.AgeDays)*24*time.Hour {
				continue
			}
		}

		// Get detailed PR information (reviews, size, CI status)
		// This requires a separate API call per PR
		detailedInfo, err := s.getDetailedPRInfo(ghPR.Repository.NameWithOwner, ghPR.Number)
		if err != nil {
			// Log but continue - use basic info only
			fmt.Fprintf(os.Stderr, "Warning: Could not fetch detailed info for %s PR #%d: %v\n",
				ghPR.Repository.NameWithOwner, ghPR.Number, err)
			detailedInfo = &detailedPRInfo{} // Empty struct with zero values
		}

		pr := &models.PullRequest{
			Repository:         ghPR.Repository.NameWithOwner, // T016: Extract "owner/repo"
			Number:             ghPR.Number,
			Title:              ghPR.Title,
			Body:               ghPR.Body,
			Author:             ghPR.Author.Login,
			URL:                ghPR.URL,
			State:              ghPR.State,
			CreatedAt:          ghPR.CreatedAt,
			UpdatedAt:          ghPR.UpdatedAt,
			ReviewDecision:     detailedInfo.ReviewDecision,
			RequestedReviewers: detailedInfo.RequestedReviewers,
			Reviews:            detailedInfo.Reviews,
			Additions:          detailedInfo.Additions,
			Deletions:          detailedInfo.Deletions,
			ChangedFiles:       detailedInfo.ChangedFiles,
			StatusCheckRollup:  detailedInfo.StatusCheckRollup,
			IsDraft:            ghPR.IsDraft,
		}

		prs = append(prs, pr)
	}

	// T017: Sort by UpdatedAt ascending (oldest first)
	sort.Slice(prs, func(i, j int) bool {
		return prs[i].UpdatedAt.Before(prs[j].UpdatedAt)
	})

	// T019: Display performance warning if PR count > 100
	if len(prs) > 100 {
		fmt.Fprintf(os.Stderr, "Warning: Found %d PRs. Processing large numbers of PRs may be slow.\n", len(prs))
	}

	return prs, nil
}
