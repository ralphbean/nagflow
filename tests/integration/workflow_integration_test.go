package integration

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/rbean/nagflow/src/lib"
	"github.com/rbean/nagflow/src/services"
)

func TestEndToEnd_ConfigLoadToOutput_Integration(t *testing.T) {
	// Setup: Create complete configuration (repository field removed in v2)
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.yml")
	configContent := `github:
  query:
    state: open
llm:
  tool: claude
  enabled: false
output:
  format: text
`
	if err := os.WriteFile(configPath, []byte(configContent), 0644); err != nil {
		t.Fatalf("Failed to create test config: %v", err)
	}

	// Execute: Load config
	configSvc := services.NewConfigService(configPath)
	config, err := configSvc.Load()
	if err != nil {
		t.Fatalf("Failed to load config: %v", err)
	}

	// Validate config
	err = configSvc.Validate(config)
	if err != nil {
		t.Fatalf("Config validation failed: %v", err)
	}

	// Create GitHub service (no repository parameter needed for cross-repo query)
	githubSvc := services.NewGitHubService(
		"",
		config.GitHub.Query,
	)

	// Check if gh CLI is available
	if !lib.CheckCommandExists("gh") {
		t.Skip("gh CLI not available, skipping end-to-end test")
	}

	// Check authentication (will fail until implementation)
	err = githubSvc.CheckAuthentication()
	if err != nil {
		t.Logf("Auth check failed (expected): %v", err)
	}

	// Create output service
	outputSvc := services.NewOutputService(config.Output.Format)
	if outputSvc == nil {
		t.Fatal("Failed to create output service")
	}

	// Create LLM service
	llmSvc := services.NewLLMService(config.LLM)
	if llmSvc == nil {
		t.Fatal("Failed to create LLM service")
	}

	// Verify LLM availability when enabled
	if config.LLM.Enabled {
		err = llmSvc.CheckAvailability()
		if err != nil {
			t.Logf("LLM not available (expected): %v", err)
		}
	}

	t.Log("End-to-end workflow initialization successful")
}

func TestDefaultConfigPath_Integration(t *testing.T) {
	// Execute
	path := services.GetDefaultConfigPath()

	// Assert
	if path == "" {
		t.Error("GetDefaultConfigPath returned empty string")
	}

	// Verify path contains expected directory
	if !containsSubstring(path, ".config/nagflow") && !containsSubstring(path, ".nagflow") {
		t.Errorf("Expected path to contain config directory, got: %s", path)
	}

	t.Logf("Default config path: %s", path)
}

func containsSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
