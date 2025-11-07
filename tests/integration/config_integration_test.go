package integration

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/rbean/nagflow/src/services"
)

func TestConfigService_LoadAndValidate_Integration(t *testing.T) {
	// Setup: Create a complete valid configuration (repository field removed in v2)
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.yml")
	configContent := `github:
  query:
    state: open
    labels: ["needs-review"]
    age_days: 2
    include_drafts: false
llm:
  tool: claude
  enabled: true
  timeout: 30
  model: claude-sonnet-4-5@20250929
output:
  format: json
`
	if err := os.WriteFile(configPath, []byte(configContent), 0644); err != nil {
		t.Fatalf("Failed to create test config: %v", err)
	}

	// Execute: Load and validate configuration
	svc := services.NewConfigService(configPath)
	config, err := svc.Load()
	if err != nil {
		t.Fatalf("Failed to load config: %v", err)
	}

	err = svc.Validate(config)
	if err != nil {
		t.Fatalf("Failed to validate config: %v", err)
	}

	// Assert: Verify all fields were loaded correctly
	if config.GitHub.Query.State != "open" {
		t.Errorf("Expected state 'open', got: %s", config.GitHub.Query.State)
	}
	if len(config.GitHub.Query.Labels) != 1 || config.GitHub.Query.Labels[0] != "needs-review" {
		t.Errorf("Expected labels ['needs-review'], got: %v", config.GitHub.Query.Labels)
	}
	if config.GitHub.Query.AgeDays != 2 {
		t.Errorf("Expected age_days 2, got: %d", config.GitHub.Query.AgeDays)
	}
	if config.GitHub.Query.IncludeDrafts != false {
		t.Errorf("Expected include_drafts false, got: %v", config.GitHub.Query.IncludeDrafts)
	}
	if config.LLM.Tool != "claude" {
		t.Errorf("Expected LLM tool 'claude', got: %s", config.LLM.Tool)
	}
	if config.LLM.Timeout != 30 {
		t.Errorf("Expected timeout 30, got: %d", config.LLM.Timeout)
	}
	if config.Output.Format != "json" {
		t.Errorf("Expected format 'json', got: %s", config.Output.Format)
	}
}

func TestConfigService_InvalidConfigRejectsValidation_Integration(t *testing.T) {
	// Setup: Create config with invalid state (repository no longer validated)
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.yml")
	configContent := `github:
  query:
    state: invalid_state
`
	if err := os.WriteFile(configPath, []byte(configContent), 0644); err != nil {
		t.Fatalf("Failed to create test config: %v", err)
	}

	// Execute
	svc := services.NewConfigService(configPath)
	config, err := svc.Load()
	if err != nil {
		t.Fatalf("Failed to load config: %v", err)
	}

	err = svc.Validate(config)

	// Assert: Validation should fail for invalid state
	if err == nil {
		t.Error("Expected validation to fail for invalid state")
	}
}
