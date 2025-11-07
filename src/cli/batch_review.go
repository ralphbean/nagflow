package cli

import (
	"github.com/rbean/nagflow/src/services"
	"github.com/spf13/cobra"
)

// NewBatchReviewCmd creates the batch-review command
func NewBatchReviewCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "batch-review",
		Short: "Batch review and approve chore PRs",
		Long: `Interactive workflow to batch review and approve low-risk chore PRs.

This command:
- Identifies chore PRs where you are requested reviewer (deps, docs, CI, etc.)
- Groups PRs by category
- Allows batch approval by category or individual review
- Automatically approves with LGTM or custom message

Example:
  nagflow batch-review`,
		RunE: runBatchReview,
	}
}

func runBatchReview(cmd *cobra.Command, args []string) error {
	// Create classifier and batch review service
	classifier := services.NewChoreClassifier()
	batchReviewService := services.NewBatchReviewService(classifier)

	// Run the batch review workflow
	return batchReviewService.BatchReview()
}
