package unit

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/rbean/nagflow/src/services"
)

func TestConfigService_Load_ValidConfig(t *testing.T) {
	// Setup: Create temporary config file (repository field removed in v2)
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.yml")
	configContent := `github:
  query:
    state: open
    include_drafts: false
llm:
  tool: claude
  enabled: true
  timeout: 30
output:
  format: text
`
	if err := os.WriteFile(configPath, []byte(configContent), 0644); err != nil {
		t.Fatalf("Failed to create test config: %v", err)
	}

	// Execute
	svc := services.NewConfigService(configPath)
	config, err := svc.Load()

	// Assert
	if err != nil {
		t.Errorf("Expected no error, got: %v", err)
	}
	if config == nil {
		t.Fatal("Expected config to be loaded, got nil")
	}
	if config.GitHub.Query.State != "open" {
		t.Errorf("Expected state 'open', got: %s", config.GitHub.Query.State)
	}
	if config.GitHub.Query.IncludeDrafts != false {
		t.Errorf("Expected include_drafts false, got: %v", config.GitHub.Query.IncludeDrafts)
	}
	if config.LLM.Tool != "claude" {
		t.Errorf("Expected LLM tool 'claude', got: %s", config.LLM.Tool)
	}
}

func TestConfigService_Load_MissingFile(t *testing.T) {
	// Execute
	svc := services.NewConfigService("/nonexistent/config.yml")
	config, err := svc.Load()

	// Assert
	if err == nil {
		t.Error("Expected error for missing config file, got nil")
	}
	if config != nil {
		t.Error("Expected nil config for missing file")
	}
}

func TestConfigService_Load_InvalidYAML(t *testing.T) {
	// Setup: Create invalid YAML file
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.yml")
	invalidContent := `github:
  repository: "owner/repo"
  invalid yaml here: [[[
`
	if err := os.WriteFile(configPath, []byte(invalidContent), 0644); err != nil {
		t.Fatalf("Failed to create test config: %v", err)
	}

	// Execute
	svc := services.NewConfigService(configPath)
	config, err := svc.Load()

	// Assert
	if err == nil {
		t.Error("Expected error for invalid YAML, got nil")
	}
	if config != nil {
		t.Error("Expected nil config for invalid YAML")
	}
}

func TestConfigService_Validate_ValidConfig(t *testing.T) {
	// Setup
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.yml")
	configContent := `github:
  repository: "owner/repo"
  query:
    state: open
`
	if err := os.WriteFile(configPath, []byte(configContent), 0644); err != nil {
		t.Fatalf("Failed to create test config: %v", err)
	}

	svc := services.NewConfigService(configPath)
	config, _ := svc.Load()

	// Execute
	err := svc.Validate(config)

	// Assert
	if err != nil {
		t.Errorf("Expected no error for valid config, got: %v", err)
	}
}

func TestConfigService_Validate_InvalidState(t *testing.T) {
	// Setup
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.yml")
	configContent := `github:
  repository: "owner/repo"
  query:
    state: invalid
`
	if err := os.WriteFile(configPath, []byte(configContent), 0644); err != nil {
		t.Fatalf("Failed to create test config: %v", err)
	}

	svc := services.NewConfigService(configPath)
	config, _ := svc.Load()

	// Execute
	err := svc.Validate(config)

	// Assert
	if err == nil {
		t.Error("Expected error for invalid state, got nil")
	}
}

func TestGetDefaultConfigPath(t *testing.T) {
	// Execute
	path := services.GetDefaultConfigPath()

	// Assert
	if path == "" {
		t.Error("Expected non-empty default config path")
	}
	// Should contain either .config/nagflow or .nagflow
	if !contains(path, ".config/nagflow") && !contains(path, ".nagflow") {
		t.Errorf("Expected path to contain .config/nagflow or .nagflow, got: %s", path)
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > len(substr) && (s[:len(substr)] == substr || s[len(s)-len(substr):] == substr || containsMiddle(s, substr)))
}

func containsMiddle(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
