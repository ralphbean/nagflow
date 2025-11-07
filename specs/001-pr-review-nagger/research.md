# Research: PR Review Nagger

**Date**: 2025-10-24
**Purpose**: Resolve technical unknowns from implementation plan

## 1. Programming Language Choice

### Decision
**Go 1.21+**

### Rationale
Go offers the optimal balance for nagflow's requirements. It provides exceptional cross-platform compilation to single binaries with no runtime dependencies, excellent standard library support for YAML parsing, subprocess management, and file I/O, and fast performance that easily meets the <10s/100 PRs requirement. The language's simplicity aligns perfectly with the YAGNI principle, while its robust testing framework enables TDD. Unlike Python, Go eliminates distribution complexity, and unlike Rust, it offers significantly faster development velocity without the learning curve.

### Alternatives Considered
- **Python 3.11+**: Rejected due to complex distribution (requires bundling interpreter or dependencies), slower subprocess performance, and higher memory footprint (typically 30-80MB baseline vs Go's 5-15MB).
- **Rust 1.75+**: Rejected due to steep learning curve impacting development velocity, complex async ecosystem for subprocess management, and longer compile times that slow TDD iteration cycles.

### Recommended Libraries/Frameworks
- **gopkg.in/yaml.v3**: YAML configuration parsing (standard, minimal)
- **github.com/spf13/cobra**: CLI argument parsing and command structure (widely adopted, production-proven)
- **github.com/manifoldco/promptui**: Interactive terminal prompts for user iteration workflow
- **Standard library os/exec**: Subprocess management for gh/claude/gemini CLI invocation
- **Standard library encoding/json**: JSON output mode support

### Testing Framework
- **Built-in testing package**: Go's standard library testing
- **Table-driven tests**: Perfect for testing multiple LLM backends
- **Coverage**: `go test -cover` built-in

## 2. GitHub CLI Integration

### Decision
Use `gh` CLI as subprocess with JSON output

### Rationale
The GitHub CLI provides authentication reuse (existing `gh auth login` credentials), built-in JSON support with `--json` flag, comprehensive API coverage, clear error handling with exit codes, and automatic rate limit handling with authenticated requests.

### Key Commands

#### Check Installation and Authentication
```bash
# Check if gh is installed
command -v gh > /dev/null 2>&1  # Exit code 0 = installed

# Check authentication status
gh auth status  # Exit code 0 = authenticated, 4 = not authenticated
```

#### Query All User-Authored PRs Across All Repositories (NEW - Multi-Repo Scope)
```bash
# Search for all open PRs authored by authenticated user
gh search prs \
  --author @me \
  --state open \
  --json number,title,repository,body,author,url,state,createdAt,updatedAt,additions,deletions,files,statusCheckRollup,isDraft,reviewRequests,reviews \
  --jq 'sort_by(.updatedAt) | reverse'

# With optional filters
gh search prs \
  --author @me \
  --state open \
  --label "needs-review" \
  --json number,title,repository,body,author,url,state,createdAt,updatedAt,additions,deletions,files,statusCheckRollup,isDraft,reviewRequests,reviews
```

**Key differences from `gh pr list`**:
- `gh search prs` searches across ALL repositories (not limited to single repo)
- `--author @me` filters to PRs where authenticated user is the author
- `repository` field in JSON output contains {name, nameWithOwner} object
- Supports filtering by `--label`, `--created`, `--updated`, `--draft` flags
- Results are globally scoped (all repos visible to authenticated user)

**Query Optimizations**:
- Use `--limit` to cap results if needed (though spec says no hard limits)
- Request only needed fields to reduce payload size
- `--json` fields include repository metadata (nameWithOwner provides "owner/repo" format)

#### List Pull Requests in Single Repository (LEGACY - For Reference)
```bash
gh pr list \
  --repo OWNER/REPO \
  --state open \
  --json number,title,author,reviewDecision,reviewRequests,latestReviews \
  --jq '.'
```

**Note**: This command is retained for reference but the primary implementation will use `gh search prs` to support the multi-repo scope.

**Available JSON fields**:
- `number`, `title`, `body`, `state`, `author`
- `reviewDecision`: APPROVED, CHANGES_REQUESTED, REVIEW_REQUIRED, null
- `reviewRequests`: list of requested reviewers (pending reviews)
- `latestReviews`: most recent review from each reviewer with state

#### Get Detailed PR Information
```bash
gh pr view 123 \
  --repo OWNER/REPO \
  --json number,title,body,author,reviewDecision,reviewRequests,latestReviews \
  --jq '.'
```

**Review states**:
- `APPROVED`: Reviewer approved
- `CHANGES_REQUESTED`: Reviewer requested changes
- `COMMENTED`: Reviewer commented without approval/blocking
- `DISMISSED`: Review was dismissed

### Error Handling Strategy

**Exit codes**:
- 0: Success
- 1: General error
- 4: Authentication required
- 8: Checks pending

**Common error scenarios**:
- gh not installed: Check with `command -v gh`, exit code 127 from subprocess
- Not authenticated: Exit code 4, suggest `gh auth login`
- Invalid repository: Exit code 1, message contains "Could not resolve to a Repository"
- Rate limiting: Exit code 1, HTTP 403 in error message
- Network errors: Exit code 1, check stderr for connection errors

### Rate Limiting Considerations
- **Authenticated**: 5,000 requests/hour
- **Check limits**: `gh api rate_limit --jq '.resources.core'`
- **Optimization**: Request only needed fields with `--json field1,field2`, use `--limit` to cap results

### Alternatives Considered
- **Direct GitHub REST API**: Rejected - requires managing authentication tokens separately
- **PyGithub library**: Rejected - additional dependency, still requires token management
- **GitHub GraphQL API**: Rejected - steeper learning curve, token management required

**Conclusion**: `gh` CLI is best because it leverages existing authentication, has excellent JSON support, and is likely already installed.

## 3. LLM CLI Tool Invocation

### Decision
Use stdin-based invocation with `--print` mode for claude and `--prompt` for gemini

### Rationale
Both tools support stdin input enabling consistent prompt handling. Print/prompt modes provide non-interactive output suitable for automation. Claude's JSON output enables structured error handling. Exit codes enable reliable error detection. System prompts (claude) provide better control over response format.

### Invocation Patterns

#### Claude CLI
```bash
# Basic invocation with JSON output
echo "Your prompt" | claude --print --output-format json

# With system prompt for control
echo "Generate reminder for Alice" | claude --print \
  --system-prompt "You are a helpful assistant that generates brief, professional PR review reminders. Keep responses to 2-3 sentences max."
```

**Key flags**:
- `--print`: Non-interactive mode (required for automation)
- `--output-format json`: Returns structured JSON with `result`, `is_error`, `duration_ms` fields
- `--system-prompt`: Control response format/style

#### Gemini CLI
```bash
# Basic invocation
echo "Your prompt" | gemini --prompt

# With model selection
gemini --prompt "Your prompt" --model "gemini-2.0-flash-exp"
```

**Key flags**:
- `--prompt` or `-p`: Non-interactive mode
- `--model` or `-m`: Specify model

**Note**: Gemini CLI lacks JSON output mode and system prompt support

### Prompt Template

**Template structure**:
```text
You are a friendly team member helping with code reviews.

Generate a polite reminder message for {reviewer_name} to review the following PR:

PR Title: {pr_title}
PR Description: {pr_description}
PR URL: {pr_url}

The message should be:
- Friendly and professional
- Brief (2-3 sentences)
- Include the PR link
- Encourage timely review without being pushy

Generate only the message text, no additional formatting or explanation.
```

**System prompt (Claude-specific)**:
```text
You are a helpful assistant that generates brief, professional PR review reminders.
Keep responses to 2-3 sentences maximum. Include the PR link. Be friendly but concise.
Do not add any extra formatting, headers, or explanations - just the message text.
```

### Error Handling

#### 1. Missing LLM tool detection
Check if tool is in PATH before attempting invocation, provide install instructions

#### 2. LLM invocation failures
- Use `subprocess.run(timeout=30)` to prevent hanging
- Parse JSON output (claude) to detect errors
- Catch `subprocess.TimeoutExpired` and `subprocess.CalledProcessError`
- Display helpful error messages to stderr

#### 3. Graceful degradation
If LLM fails, offer options:
- Skip this PR
- Use basic template: `"Hi {reviewer}, friendly reminder to review PR #{number}: {title}. {url}"`
- Retry LLM generation
- Quit workflow

#### 4. Recommended timeout
30 seconds (configurable via config file)

### Configuration Structure

```yaml
llm:
  tool: claude              # Required: "claude" or "gemini"
  model: claude-sonnet-4-5@20250929  # Optional: override default model
  timeout: 30               # Optional: timeout in seconds (default: 30)
  enabled: true             # Optional: enable/disable LLM features (default: true)
  prompt_template: ~/.config/nagflow/prompt.txt  # Optional: custom prompt
```

### Security Considerations
- Use `subprocess.run()` with list arguments (NOT shell strings) to prevent command injection
- Always set timeouts to prevent hanging processes
- Let LLM CLIs handle their own authentication (claude/gemini manage API keys internally)

### Performance Recommendations
- Use faster models for simple prompts: `claude-3-5-haiku@20241022` or `gemini-2.0-flash-exp`
- Consider parallel generation for multiple reviewers (Go goroutines)
- Batch process all PRs before generating messages (better UX)

## 4. Enhanced PR Summary Display (Added 2025-10-24)

### OSC 8 Hyperlink Escape Codes

**Decision**: Use OSC 8 escape sequences with graceful degradation

**Rationale**:
OSC 8 is the standard for terminal hyperlinks (documented in [Hyperlinks in Terminal Emulators](https://gist.github.com/egmontkob/eb114294efbcd5adb1944c9f3cb5feda)). Supported by modern terminals: iTerm2, GNOME Terminal, Terminal.app (macOS 10.15+), Windows Terminal, Kitty, WezTerm. Gracefully degrades to plain text in unsupported terminals.

**Format**: `\x1b]8;;{URL}\x1b\\{visible text}\x1b]8;;\x1b\\`

**Implementation**:
```go
func FormatHyperlink(url, text string) string {
    return fmt.Sprintf("\x1b]8;;%s\x1b\\%s\x1b]8;;\x1b\\", url, text)
}
```

**Alternatives Considered**:
- Plain URLs only - Rejected: Requires manual copy-paste, poor UX
- Markdown-style links - Rejected: Not clickable in most terminals

### GitHub CLI Fields for Enhanced PR Data

**Decision**: Extend `gh pr list --json` query with additional fields

**Additional Fields**:
- `additions` - Lines added
- `deletions` - Lines deleted
- `files` - Number of files changed
- `statusCheckRollup` - Overall CI status (SUCCESS, FAILURE, PENDING, null)
- `updatedAt` - Last update timestamp (ISO 8601 format)

**Updated Command**:
```bash
gh pr list --repo owner/repo --state open \
  --json number,title,body,author,url,state,createdAt,reviewDecision,reviews,additions,deletions,files,statusCheckRollup,updatedAt
```

**Data Mapping**:
- Size category: `additions + deletions` → Small (≤300), Medium (≤1000), Large (>1000)
- CI status: `statusCheckRollup` → "SUCCESS" (✓), "FAILURE" (✗), "PENDING" (○), null (-)
- Last activity: `updatedAt` parsed as `time.Time`

### Time Formatting

**Decision**: Use Go stdlib with custom relative time logic

**Rationale**:
Go's `time.Time.Format()` handles absolute timestamps. Custom logic for relative time avoids external dependencies (aligns with constitution - prefer stdlib, simplicity). Simple relative time logic is ~20 lines of code.

**Implementation**:
```go
func FormatTimestamp(t time.Time) string {
    absolute := t.Format("2006-01-02")
    relative := humanizeTime(time.Since(t))
    return fmt.Sprintf("%s (%s)", absolute, relative)
}

func humanizeTime(d time.Duration) string {
    if d < time.Minute {
        return "just now"
    } else if d < time.Hour {
        mins := int(d.Minutes())
        return fmt.Sprintf("%d minute(s) ago", mins)
    } else if d < 24*time.Hour {
        hours := int(d.Hours())
        return fmt.Sprintf("%d hour(s) ago", hours)
    } else {
        days := int(d.Hours() / 24)
        return fmt.Sprintf("%d day(s) ago", days)
    }
}
```

**Alternatives Considered**:
- External library (go-humanize) - Rejected: Violates constitution (prefer stdlib)

### PR Size Categorization

**Decision**: Sum `additions + deletions` with fixed thresholds

**Thresholds** (from clarification session):
- Small: ≤300 lines
- Medium: ≤1000 lines
- Large: >1000 lines

**Implementation**:
```go
func (pr *PullRequest) GetSizeCategory() string {
    totalLines := pr.Additions + pr.Deletions
    if totalLines <= 300 {
        return "Small"
    } else if totalLines <= 1000 {
        return "Medium"
    }
    return "Large"
}
```

**Display Format Example**:
```
Size: Small (12 files, +145/-67 lines)
```

### CI Status Indicators

**Decision**: Direct mapping of `statusCheckRollup` to Unicode symbols

**Mapping**:
- "SUCCESS" → "✓ All checks passing"
- "FAILURE" → "✗ Some checks failing"
- "PENDING" → "○ Checks pending"
- null → "- No checks configured"

**Implementation**:
```go
func (pr *PullRequest) GetCIStatus() string {
    switch pr.StatusCheckRollup {
    case "SUCCESS":
        return "✓ All checks passing"
    case "FAILURE":
        return "✗ Some checks failing"
    case "PENDING":
        return "○ Checks pending"
    default:
        return "- No checks configured"
    }
}
```

**Alternatives Considered**:
- Detailed check list - Rejected: Too verbose for summary view
- Color coding - Rejected: Terminal color support varies, adds complexity

## 5. Cross-Repository Query Scope (Added 2025-10-24)

### Background

Original scope was single-repository queries via `gh pr list --repo owner/repo`. Updated scope requires querying **all open PRs authored by the authenticated user across all GitHub repositories**.

### Decision

Use `gh search prs` with `--author @me` flag instead of `gh pr list --repo`

### Rationale

The `gh search prs` command provides global search across all repositories accessible to the authenticated user. Using `--author @me` filters results to only PRs authored by the current user. This eliminates the need for repository configuration entirely, aligning with the updated requirement that configuration should be optional (FR-008a).

### Implementation Details

**Command Structure**:
```bash
gh search prs --author @me --state open --json <fields>
```

**JSON Output Structure**:
```json
[
  {
    "number": 123,
    "title": "Add feature X",
    "repository": {
      "name": "repo-name",
      "nameWithOwner": "owner/repo-name"
    },
    "body": "PR description...",
    "author": {"login": "username"},
    "url": "https://github.com/owner/repo/pull/123",
    "state": "OPEN",
    "createdAt": "2025-10-20T10:00:00Z",
    "updatedAt": "2025-10-23T14:30:00Z",
    "additions": 456,
    "deletions": 123,
    "files": 15,
    "statusCheckRollup": "SUCCESS",
    "isDraft": false,
    "reviewRequests": [...],
    "reviews": [...]
  }
]
```

**Key Repository Field**:
- `repository.nameWithOwner` provides "owner/repo" format directly
- No additional parsing needed for display

**Sorting**:
- GitHub CLI returns results in relevance order by default
- Application-level sorting required: sort by `updatedAt` ascending (oldest first)
- Go implementation: `sort.Slice(prs, func(i, j int) bool { return prs[i].UpdatedAt.Before(prs[j].UpdatedAt) })`

**Draft PR Filtering**:
- `isDraft` field in JSON response
- Filter out drafts by default: `if !pr.IsDraft || config.IncludeDrafts`
- Optional `--draft` flag for `gh search prs` can pre-filter, but application-level filtering provides more control

**Performance Considerations**:
- `gh search prs` has same rate limits as other GitHub API calls (5,000/hour authenticated)
- Single query returns all matching PRs (no pagination needed in gh command)
- Warning displayed if count > 100 (FR-002c)

### Alternatives Considered

**A. Iterate through known repositories**:
- Rejected: Requires maintaining repository list in config
- Rejected: Misses PRs in repositories not in config
- Rejected: More complex, more API calls

**B. Use GraphQL API directly**:
- Rejected: Requires managing authentication separately from `gh`
- Rejected: More complex query construction
- Rejected: Violates simplicity principle (constitution III)

**C. Use `gh api` with search endpoint**:
- Rejected: `gh search prs` provides higher-level abstraction
- Rejected: Would require manual JSON parsing of different schema
- Rejected: `gh search` is the idiomatic approach

### Migration Impact

**Configuration Changes**:
- Remove `github.repository` as required field (now optional, unused)
- Keep optional filters: `state`, `labels`, `age_days`, `include_drafts`
- Default behavior: query all user-authored open PRs (no config required)

**Data Model Changes**:
- Add `Repository string` field to `PullRequest` model (populated from `repository.nameWithOwner`)
- Existing MVP code using repository from config must be updated to use per-PR repository field

**Display Changes**:
- Include repository name in PR display: `Repository: owner/repo`
- Update quickstart examples to show multi-repo output

## Summary

All technical unknowns resolved:
1. ✅ **Language**: Go 1.21+ selected for simplicity, distribution, and TDD support
2. ✅ **GitHub Integration**: `gh` CLI with JSON output provides authentication reuse and robust error handling
3. ✅ **LLM Integration**: Stdin-based invocation with fallback templates ensures graceful degradation
4. ✅ **Enhanced Display**: OSC 8 hyperlinks, GitHub CLI extended fields, stdlib time formatting, simple size/CI logic
5. ✅ **Cross-Repository Scope**: `gh search prs --author @me` provides global PR query across all repos

**Next phase**: Update data-model.md, contracts/, and quickstart.md
