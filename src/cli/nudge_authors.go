package cli

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/rbean/nagflow/src/services"
	"github.com/rbean/nagflow/src/storage"
	"github.com/spf13/cobra"
)

// NewNudgeAuthorsCmd creates the nudge-authors command
func NewNudgeAuthorsCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "nudge-authors",
		Short: "Nudge PR authors to address your review comments",
		Long: `Interactive workflow to nudge PR authors on stale PRs where you are a reviewer.

This command:
- Identifies PRs where you are requested reviewer with 48+ hours no activity
- Shows the PR author for each stale PR
- Enforces 24-hour cooldown between nudges to same author
- Lets you preview and approve messages before posting
- Tracks nudge history automatically

Example:
  nagflow nudge-authors`,
		RunE: runNudgeAuthors,
	}
}

func runNudgeAuthors(cmd *cobra.Command, args []string) error {
	// Initialize cooldown store (reuses same store as reviewer nudging)
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("failed to get home directory: %w", err)
	}

	cooldownDir := filepath.Join(homeDir, ".config", "nagflow", "nudge-cooldowns")
	cooldownStore, err := storage.NewCooldownStore(cooldownDir)
	if err != nil {
		return fmt.Errorf("failed to initialize cooldown store: %w", err)
	}

	// Create author nudge service with default config
	config := services.DefaultNudgeConfig()
	authorNudgeService := services.NewAuthorNudgeService(cooldownStore, config)

	// Run the nudging workflow
	return authorNudgeService.NudgeAuthors()
}
