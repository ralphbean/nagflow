package models

// Configuration represents the application configuration
type Configuration struct {
	GitHub GitHubConfig `yaml:"github"`
	LLM    LLMConfig    `yaml:"llm"`
	Output OutputConfig `yaml:"output"`
}

// GitHubConfig holds GitHub-related configuration
type GitHubConfig struct {
	// T011: Repository field removed - no longer needed for cross-repo queries
	Query QueryConfig `yaml:"query"` // Optional: PR filters (all fields have defaults)
}

// QueryConfig holds PR query filters
type QueryConfig struct {
	State         string   `yaml:"state"`          // open|closed|merged|all (default: "open")
	Labels        []string `yaml:"labels"`         // Optional label filters
	AgeDays       int      `yaml:"age_days"`       // Optional: only PRs older than N days
	IncludeDrafts bool     `yaml:"include_drafts"` // T012: Include draft PRs (default: false)
}

// LLMConfig holds LLM-related configuration
type LLMConfig struct {
	Tool           string `yaml:"tool"`            // claude|gemini
	Model          string `yaml:"model"`           // Optional model override
	Timeout        int    `yaml:"timeout"`         // Timeout in seconds
	Enabled        bool   `yaml:"enabled"`         // Enable/disable LLM features
	PromptTemplate string `yaml:"prompt_template"` // Optional custom prompt template path
}

// OutputConfig holds output format configuration
type OutputConfig struct {
	Format string `yaml:"format"` // text|json
}
