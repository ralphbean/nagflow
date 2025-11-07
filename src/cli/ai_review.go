package cli

import (
	"github.com/rbean/nagflow/src/services"
	"github.com/spf13/cobra"
)

// NewAIReviewCmd creates the ai-review command
func NewAIReviewCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "ai-review",
		Short: "AI-assisted code review for PRs",
		Long: `Interactive workflow for AI-assisted code review of PRs where you are requested reviewer.

This command:
- Identifies PRs where you are requested reviewer
- Shows PR details and changed files
- Provides manual review workflow (approve/request changes/comment)
- Future: AI-powered suggestions via Claude API (set ANTHROPIC_API_KEY)

Example:
  nagflow ai-review

  # With AI assistance (requires Claude API key):
  export ANTHROPIC_API_KEY=sk-ant-...
  nagflow ai-review`,
		RunE: runAIReview,
	}
}

func runAIReview(cmd *cobra.Command, args []string) error {
	// Get Claude API key from environment (optional)
	apiKey := services.GetClaudeAPIKey()

	// Create AI review service
	aiReviewService := services.NewAIReviewService(apiKey)

	// Run the AI review workflow
	return aiReviewService.AIReview()
}
