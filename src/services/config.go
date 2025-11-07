package services

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/rbean/nagflow/src/lib"
	"github.com/rbean/nagflow/src/models"
	"gopkg.in/yaml.v3"
)

// ConfigService handles configuration loading and validation
type ConfigService struct {
	configPath string
}

// NewConfigService creates a new ConfigService instance
func NewConfigService(configPath string) *ConfigService {
	return &ConfigService{
		configPath: configPath,
	}
}

// Load reads and parses the configuration file
// T021: Apply defaults for all optional fields
func (s *ConfigService) Load() (*models.Configuration, error) {
	data, err := os.ReadFile(s.configPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var config models.Configuration
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	// Apply defaults
	if config.GitHub.Query.State == "" {
		config.GitHub.Query.State = "open"
	}
	// IncludeDrafts defaults to false (Go's zero value)
	// Other fields are optional with sensible zero values

	return &config, nil
}

// Validate checks if the configuration is valid
// T021: Repository validation removed - no longer needed for cross-repo queries
func (s *ConfigService) Validate(config *models.Configuration) error {
	// Validate PR state if specified
	if config.GitHub.Query.State != "" {
		if err := lib.ValidatePRState(config.GitHub.Query.State); err != nil {
			return fmt.Errorf("invalid query state: %w", err)
		}
	}

	// Validate output format if specified
	if config.Output.Format != "" {
		if err := lib.ValidateOutputFormat(config.Output.Format); err != nil {
			return fmt.Errorf("invalid output format: %w", err)
		}
	}

	// Validate LLM tool if specified
	if config.LLM.Tool != "" {
		if err := lib.ValidateLLMTool(config.LLM.Tool); err != nil {
			return fmt.Errorf("invalid LLM tool: %w", err)
		}
	}

	return nil
}

// GetDefaultConfigPath returns the default configuration file path
func GetDefaultConfigPath() string {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return ""
	}

	// Try ~/.config/nagflow/config.yml first
	configPath := filepath.Join(homeDir, ".config", "nagflow", "config.yml")
	if _, err := os.Stat(configPath); err == nil {
		return configPath
	}

	// Fall back to ~/.nagflow/config.yml
	configPath = filepath.Join(homeDir, ".nagflow", "config.yml")
	if _, err := os.Stat(configPath); err == nil {
		return configPath
	}

	// Return the preferred path even if it doesn't exist
	return filepath.Join(homeDir, ".config", "nagflow", "config.yml")
}
