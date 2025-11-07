package cli

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/rbean/nagflow/src/services"
	"github.com/rbean/nagflow/src/storage"
	"github.com/spf13/cobra"
)

// NewNudgeReviewersCmd creates the nudge-reviewers command
func NewNudgeReviewersCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "nudge-reviewers",
		Short: "Nudge reviewers on stale PRs",
		Long: `Interactive workflow to nudge reviewers on your stale PRs.

This command:
- Identifies your PRs with no activity for 48+ hours
- Shows pending review requests
- Enforces 24-hour cooldown between nudges to same reviewer
- Lets you preview and approve messages before posting
- Tracks nudge history automatically

Example:
  nagflow nudge-reviewers`,
		RunE: runNudgeReviewers,
	}
}

func runNudgeReviewers(cmd *cobra.Command, args []string) error {
	// Initialize cooldown store
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("failed to get home directory: %w", err)
	}

	cooldownDir := filepath.Join(homeDir, ".config", "nagflow", "nudge-cooldowns")
	cooldownStore, err := storage.NewCooldownStore(cooldownDir)
	if err != nil {
		return fmt.Errorf("failed to initialize cooldown store: %w", err)
	}

	// Create nudge service with default config
	config := services.DefaultNudgeConfig()
	nudgeService := services.NewNudgeService(cooldownStore, config)

	// Run the nudging workflow
	return nudgeService.NudgeReviewers()
}
