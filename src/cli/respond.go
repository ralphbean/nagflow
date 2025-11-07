package cli

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/rbean/nagflow/src/lib/comment"
	"github.com/rbean/nagflow/src/services"
	"github.com/rbean/nagflow/src/storage"
	"github.com/spf13/cobra"
)

// NewRespondCmd creates the respond command
func NewRespondCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "respond",
		Short: "Respond to PR comments interactively",
		Long: `Interactive workflow to respond to reviewer comments on your PRs.

This command:
- Shows all unprocessed comments from your PRs
- Lets you respond with text (with preview/approve workflow)
- Lets you mark comments for code fixes
- Tracks processing state automatically`,
		RunE: runRespond,
	}
}

func runRespond(cmd *cobra.Command, args []string) error {
	// Setup state directories
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("failed to get home directory: %w", err)
	}

	commentStateDir := filepath.Join(homeDir, ".config", "nagflow", "comment-state")
	fixPendingDir := filepath.Join(homeDir, ".config", "nagflow", "fix-pending")

	// Create comment tracker
	tracker, err := comment.NewTracker(commentStateDir)
	if err != nil {
		return fmt.Errorf("failed to create tracker: %w", err)
	}

	// Create fix-pending store
	fixPendingStore, err := storage.NewFixPendingStore(fixPendingDir)
	if err != nil {
		return fmt.Errorf("failed to create fix-pending store: %w", err)
	}

	// Create response service
	responseService := services.NewResponseService(tracker, fixPendingStore)

	// Run interactive workflow
	return responseService.ProcessComments()
}
