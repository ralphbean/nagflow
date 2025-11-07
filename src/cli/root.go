package cli

import (
	"fmt"
	"os"

	"github.com/manifoldco/promptui"
	"github.com/rbean/nagflow/src/models"
	"github.com/rbean/nagflow/src/services"
	"github.com/spf13/cobra"
)

var (
	configFile   string
	outputFormat string
)

// rootCmd represents the base command
var rootCmd = &cobra.Command{
	Use:   "nagflow",
	Short: "A CLI tool for managing PR review reminders across all your repositories",
	Long: `NagFlow queries GitHub for all your open pull requests across all repositories
and generates AI-powered reminder messages for pending reviewers.

The tool automatically finds all PRs where you are the author, sorted by last
activity (oldest first) to help you prioritize review bottlenecks.

No configuration required - works out-of-the-box with gh CLI authentication.`,
	RunE: run,
}

// Execute runs the root command
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	// Define flags
	rootCmd.PersistentFlags().StringVar(&configFile, "config", "", "config file path (default: ~/.config/nagflow/config.yml)")
	rootCmd.PersistentFlags().StringVar(&outputFormat, "output", "text", "output format (text|json)")

	// Add subcommands
	rootCmd.AddCommand(NewRespondCmd())
	rootCmd.AddCommand(NewNudgeReviewersCmd())
	rootCmd.AddCommand(NewNudgeAuthorsCmd())
	rootCmd.AddCommand(NewBatchReviewCmd())
	rootCmd.AddCommand(NewAIReviewCmd())
}

func run(cmd *cobra.Command, args []string) error {
	// Load configuration
	configPath := configFile
	if configPath == "" {
		configPath = services.GetDefaultConfigPath()
	}

	configSvc := services.NewConfigService(configPath)
	config, err := configSvc.Load()
	if err != nil {
		return fmt.Errorf("failed to load configuration: %w", err)
	}

	// Validate configuration
	if err := configSvc.Validate(config); err != nil {
		return fmt.Errorf("invalid configuration: %w", err)
	}

	// Override output format from flag if specified
	if outputFormat != "text" {
		config.Output.Format = outputFormat
	}
	if config.Output.Format == "" {
		config.Output.Format = "text"
	}

	// Create services
	// T020: No repository parameter needed for cross-repo queries
	githubSvc := services.NewGitHubService("", config.GitHub.Query)
	outputSvc := services.NewOutputService(config.Output.Format)
	llmSvc := services.NewLLMService(config.LLM)

	// Check GitHub authentication
	if err := githubSvc.CheckAuthentication(); err != nil {
		return fmt.Errorf("GitHub authentication failed: %w", err)
	}

	// T020: Query all user-authored PRs across all repositories
	prs, err := githubSvc.QueryAllUserPRs()
	if err != nil {
		return fmt.Errorf("failed to query pull requests: %w", err)
	}

	// Filter to only PRs with pending reviewers
	prsWithPending := []*models.PullRequest{}
	for _, pr := range prs {
		if pr.HasPendingReviewers() {
			prsWithPending = append(prsWithPending, pr)
		}
	}

	// Display PRs
	if err := outputSvc.DisplayPullRequests(prsWithPending); err != nil {
		return err
	}

	// If no PRs found, exit early
	if len(prsWithPending) == 0 {
		return nil
	}

	// Interactive workflow: iterate through PRs
	if config.Output.Format == "text" {
		return interactiveWorkflow(prsWithPending, llmSvc, outputSvc)
	}

	return nil
}

func interactiveWorkflow(prs []*models.PullRequest, llmSvc *services.LLMService, outputSvc *services.OutputService) error {
	for _, pr := range prs {
		pending := pr.GetPendingReviewers()
		if len(pending) == 0 {
			continue
		}

		// T043: Display enhanced PR summary before action prompt
		fmt.Println()
		if err := outputSvc.DisplayPRSummary(pr); err != nil {
			return err
		}

		// Prompt user for action
		prompt := promptui.Select{
			Label: "What would you like to do?",
			Items: []string{
				"Generate reminder for each reviewer",
				"Skip this PR",
				"Exit",
			},
		}

		_, action, err := prompt.Run()
		if err != nil {
			return err
		}

		switch action {
		case "Generate reminder for each reviewer":
			for _, reviewer := range pending {
				msg, err := llmSvc.GenerateReminder(pr, reviewer)
				if err != nil {
					fmt.Printf("Error generating reminder for %s: %v\n", reviewer, err)
					continue
				}

				if err := outputSvc.DisplayReminderMessage(msg); err != nil {
					return err
				}

				// Prompt for next action
				nextPrompt := promptui.Select{
					Label: "Continue?",
					Items: []string{"Next reviewer", "Skip remaining reviewers", "Exit"},
				}

				_, nextAction, err := nextPrompt.Run()
				if err != nil {
					return err
				}

				if nextAction == "Exit" {
					return nil
				} else if nextAction == "Skip remaining reviewers" {
					break
				}
			}

		case "Exit":
			return nil
		}
	}

	fmt.Println("\nAll PRs processed!")
	return nil
}
