# Data Model: PR Review Nagger

**Date**: 2025-10-24
**Language**: Go 1.21+

## Entities

### 1. PullRequest

Represents a GitHub pull request with review information and enhanced display metadata.

**Fields**:
- `Repository` (string): **[ADDED 2025-10-24]** Repository in "owner/repo" format (e.g., "acme/web-app")
- `Number` (int): PR number
- `Title` (string): PR title
- `Body` (string): PR description/body text
- `Author` (string): GitHub username of PR author
- `URL` (string): Full URL to the PR on GitHub
- `State` (string): PR state (open, closed, merged)
- `CreatedAt` (time.Time): When the PR was created
- `UpdatedAt` (time.Time): **[ADDED]** When the PR was last updated
- `ReviewDecision` (string): Overall review decision (APPROVED, CHANGES_REQUESTED, REVIEW_REQUIRED, null)
- `RequestedReviewers` ([]string): List of GitHub usernames who have been requested to review but haven't responded
- `Reviews` ([]Review): All reviews submitted on this PR
- `Additions` (int): **[ADDED]** Number of lines added in the PR
- `Deletions` (int): **[ADDED]** Number of lines deleted in the PR
- `ChangedFiles` (int): **[ADDED]** Number of files changed in the PR
- `StatusCheckRollup` (string): **[ADDED]** Overall CI/check status (SUCCESS, FAILURE, PENDING, null)
- `IsDraft` (bool): **[ADDED 2025-10-24]** Whether the PR is a draft (true) or ready for review (false)

**Relationships**:
- Has many `Review` objects
- Has many requested reviewers (string slice)

**Validation Rules**:
- Repository must not be empty and must match "owner/repo" format
- Number must be > 0
- URL must be valid GitHub PR URL format
- State must be one of: open, closed, merged
- ReviewDecision must be one of: APPROVED, CHANGES_REQUESTED, REVIEW_REQUIRED, or empty/null
- StatusCheckRollup must be one of: SUCCESS, FAILURE, PENDING, or empty/null
- Additions, Deletions, ChangedFiles must be >= 0
- IsDraft must be boolean (true/false)

**State Transitions**: N/A (read-only from GitHub API)

**Helper Methods**:
- `GetSizeCategory() string`: Returns "Small", "Medium", or "Large" based on total lines changed (additions + deletions). Thresholds: Small (≤300), Medium (≤1000), Large (>1000)
- `GetCIStatus() string`: Returns formatted CI status indicator: "✓ All checks passing" (SUCCESS), "✗ Some checks failing" (FAILURE), "○ Checks pending" (PENDING), "- No checks configured" (null)
- `GetTimeSinceUpdate() string`: Returns formatted timestamp with both absolute and relative time, e.g., "2025-10-24 (3 hours ago)"
- `GetPendingReviewers() []string`: Returns list of reviewers who haven't approved (existing method)
- `HasPendingReviewers() bool`: Returns true if there are reviewers who haven't approved (existing method)

**Go Type Definition**:
```go
type PullRequest struct {
    Repository         string    `json:"repository"`           // [ADDED 2025-10-24]
    Number             int       `json:"number"`
    Title              string    `json:"title"`
    Body               string    `json:"body"`
    Author             string    `json:"author"`
    URL                string    `json:"url"`
    State              string    `json:"state"`
    CreatedAt          time.Time `json:"created_at"`
    UpdatedAt          time.Time `json:"updated_at"`           // [ADDED]
    ReviewDecision     string    `json:"review_decision"`
    RequestedReviewers []string  `json:"requested_reviewers"`
    Reviews            []Review  `json:"reviews"`
    Additions          int       `json:"additions"`            // [ADDED]
    Deletions          int       `json:"deletions"`            // [ADDED]
    ChangedFiles       int       `json:"changed_files"`        // [ADDED]
    StatusCheckRollup  string    `json:"status_check_rollup"` // [ADDED]
    IsDraft            bool      `json:"is_draft"`             // [ADDED 2025-10-24]
}

// Helper method signatures
func (pr *PullRequest) GetSizeCategory() string
func (pr *PullRequest) GetCIStatus() string
func (pr *PullRequest) GetTimeSinceUpdate() string
func (pr *PullRequest) GetPendingReviewers() []string
func (pr *PullRequest) HasPendingReviewers() bool
```

### 2. Review

Represents a single review submission on a pull request.

**Fields**:
- `Author` (string): GitHub username of the reviewer
- `State` (string): Review state (APPROVED, CHANGES_REQUESTED, COMMENTED, DISMISSED)
- `SubmittedAt` (time.Time): When the review was submitted

**Relationships**:
- Belongs to one `PullRequest`

**Validation Rules**:
- Author must not be empty
- State must be one of: APPROVED, CHANGES_REQUESTED, COMMENTED, DISMISSED
- SubmittedAt must be valid timestamp

**Go Type Definition**:
```go
type Review struct {
    Author      string    `json:"author"`
    State       string    `json:"state"`
    SubmittedAt time.Time `json:"submitted_at"`
}
```

### 3. Configuration

Represents user preferences loaded from config file.

**Fields**:
- `GitHub` (GitHubConfig): GitHub-related configuration
- `LLM` (LLMConfig): LLM tool configuration
- `Output` (OutputConfig): Output format preferences

**Relationships**:
- Contains one `GitHubConfig`
- Contains one `LLMConfig`
- Contains one `OutputConfig`

**Validation Rules** (Updated 2025-10-24 for multi-repo scope):
- All configuration fields are optional (no required fields)
- LLM.Tool must be either "claude" or "gemini" if LLM.Enabled is true
- LLM.Timeout must be > 0 if specified
- Output.Format must be either "text" or "json"
- QueryConfig.IncludeDrafts defaults to false if not specified
- QueryConfig.State defaults to "open" if not specified

**State Transitions**: N/A (loaded once at startup)

**Go Type Definition**:
```go
type Configuration struct {
    GitHub GitHubConfig `yaml:"github"`
    LLM    LLMConfig    `yaml:"llm"`
    Output OutputConfig `yaml:"output"`
}

type GitHubConfig struct {
    Query QueryConfig `yaml:"query"` // Optional: PR filters (defaults applied if omitted)
}

type QueryConfig struct {
    State          string   `yaml:"state"`           // PR state filter (default: "open")
    Labels         []string `yaml:"labels"`          // Optional: filter by labels
    AgeDays        int      `yaml:"age_days"`        // Optional: filter PRs older than N days
    IncludeDrafts  bool     `yaml:"include_drafts"`  // Optional: include draft PRs (default: false)
}

type LLMConfig struct {
    Tool           string `yaml:"tool"`            // "claude" or "gemini"
    Model          string `yaml:"model"`           // Optional: override default model
    Timeout        int    `yaml:"timeout"`         // Timeout in seconds (default: 30)
    Enabled        bool   `yaml:"enabled"`         // Enable/disable LLM (default: true)
    PromptTemplate string `yaml:"prompt_template"` // Optional: custom prompt template path
}

type OutputConfig struct {
    Format string `yaml:"format"` // "text" or "json" (default: "text")
}
```

### 4. ReminderMessage

Represents a generated reminder message for a reviewer.

**Fields**:
- `Reviewer` (string): GitHub username of the reviewer to be reminded
- `PRNumber` (int): PR number this reminder is for
- `PRTitle` (string): PR title for context
- `PRUrl` (string): PR URL to include in message
- `MessageText` (string): Generated reminder message content
- `GeneratedBy` (string): LLM tool used ("claude", "gemini", or "template" for fallback)
- `GeneratedAt` (time.Time): When the message was generated

**Relationships**:
- References one `PullRequest` (via PRNumber)

**Validation Rules**:
- Reviewer must not be empty
- PRNumber must be > 0
- MessageText must not be empty
- GeneratedBy must be one of: "claude", "gemini", "template"

**Go Type Definition**:
```go
type ReminderMessage struct {
    Reviewer    string    `json:"reviewer"`
    PRNumber    int       `json:"pr_number"`
    PRTitle     string    `json:"pr_title"`
    PRUrl       string    `json:"pr_url"`
    MessageText string    `json:"message_text"`
    GeneratedBy string    `json:"generated_by"`
    GeneratedAt time.Time `json:"generated_at"`
}
```

## Data Flow

1. **Configuration Loading**:
   ```
   Config File (~/.config/nagflow/config.yml)
   → ConfigService.Load()
   → Configuration struct
   → Validation
   ```

2. **PR Query** (Updated 2025-10-24 for multi-repo scope):
   ```
   Configuration.GitHub.Query (optional filters)
   → GitHubService.QueryAllUserPRs(filters)
   → gh search prs --author @me --state open --json <fields>
   → Parse JSON (includes repository.nameWithOwner field)
   → Sort by UpdatedAt ascending (oldest first)
   → Filter drafts unless IncludeDrafts=true
   → Optional: apply labels, age filters
   → Result: []PullRequest with Repository field populated
   ```

3. **Reviewer Identification**:
   ```
   PullRequest.RequestedReviewers (pending reviewers)
   + PullRequest.Reviews (filter out APPROVED)
   → List of reviewers needing reminders
   ```

4. **Message Generation**:
   ```
   PullRequest + Reviewer
   → LLMService.GenerateReminder(pr, reviewer)
   → LLM CLI subprocess (claude/gemini)
   → Parse response into ReminderMessage
   → Fallback to template if LLM fails
   ```

5. **Output**:
   ```
   ReminderMessage
   → OutputService.Format(message, format)
   → stdout (text or JSON)
   ```

## Persistence

- **Configuration**: File-based (YAML) at `~/.config/nagflow/config.yml` or `~/.nagflow/config.yml`
- **Pull Requests**: In-memory only (queried fresh each run, no caching)
- **Reviews**: In-memory only (part of PullRequest data)
- **Reminder Messages**: In-memory only (not persisted, output to stdout)

**No database required** - all data is either config files or transient runtime data.

## JSON Serialization

All structs use Go's `json` tags for JSON marshaling/unmarshaling to support:
- JSON output mode (`--output json`)
- Parsing GitHub CLI JSON responses
- Parsing LLM CLI JSON responses (claude)

Example JSON output for ReminderMessage:
```json
{
  "reviewer": "alice",
  "pr_number": 123,
  "pr_title": "Add new feature",
  "pr_url": "https://github.com/owner/repo/pull/123",
  "message_text": "Hi Alice, friendly reminder to review PR #123: Add new feature. https://github.com/owner/repo/pull/123",
  "generated_by": "claude",
  "generated_at": "2025-10-24T14:30:00Z"
}
```

## Error Handling

All service methods that interact with external systems (GitHub CLI, LLM CLIs, filesystem) return `(result, error)` tuples following Go conventions:

```go
func (s *GitHubService) QueryPRs(repo string, filters QueryConfig) ([]PullRequest, error)
func (s *LLMService) GenerateReminder(pr PullRequest, reviewer string) (ReminderMessage, error)
func (s *ConfigService) Load() (Configuration, error)
```

Errors are propagated up to the CLI layer where they are formatted and written to stderr with helpful context.
