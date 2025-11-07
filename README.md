# NagFlow

A CLI tool for managing PR review reminders. Query **all your open pull requests across all GitHub repositories** and generate AI-powered reminder messages for pending reviewers.

## Features

- 🔍 **Cross-Repository Query** - Automatically finds all your open PRs across all GitHub repositories
- 📊 **Enhanced PR Display** - Shows repository name, description, size, CI status, and last activity
- 🤖 **AI-Powered Reminders** - Generate personalized review reminders using Claude or Gemini
- ⚙️ **Flexible Configuration** - All config fields optional, sensible defaults
- 🔄 **Interactive Workflow** - Iterate through PRs and reviewers with guided prompts
- 📤 **Multiple Output Formats** - Text (human-readable) and JSON (machine-readable)
- ⏱️ **Smart Sorting** - PRs sorted by last activity (oldest first) to prioritize stale reviews

## Prerequisites

- [GitHub CLI (`gh`)](https://cli.github.com) - Required for GitHub authentication
- [Claude CLI](https://claude.com/cli) or [Gemini CLI](https://gemini.com/cli) - Optional, for AI-generated messages

## Installation

```bash
# Clone the repository
git clone https://github.com/rbean/nagflow
cd nagflow

# Build the binary
go build -o nagflow

# Move to PATH (optional)
sudo mv nagflow /usr/local/bin/
```

## Configuration

**Configuration is entirely optional!** NagFlow works out-of-the-box by querying all your open PRs across all repositories.

Create a config file at `~/.config/nagflow/config.yml` to customize behavior:

```yaml
# All fields are optional - tool works with no config file
github:
  query:
    state: open                # Default: "open" (open|closed|merged|all)
    labels: []                 # Optional: filter by specific labels
    age_days: 0                # Optional: only PRs older than N days
    include_drafts: false      # Optional: include draft PRs (default: false)

llm:
  tool: claude                 # Optional: "claude" or "gemini"
  enabled: true                # Optional: disable to skip LLM generation
  timeout: 30                  # Optional: LLM timeout in seconds

output:
  format: text                 # Optional: "text" or "json"
```

**Key Changes from v1**:
- ✅ **No repository required** - queries all user-authored PRs across all repos
- ✅ **All fields optional** - sensible defaults for everything
- ✅ **Draft filtering** - new `include_drafts` option (default: false)

## Usage

```bash
# Run nagflow (queries all your open PRs across all repos)
nagflow

# Use custom config file
nagflow --config /path/to/config.yml

# Output JSON format
nagflow --output json
```

### Example Output

```
$ nagflow

Querying GitHub for all your open PRs...
Found 3 PRs needing review across 2 repositories.

=== acme/web-app PR #42: Add user authentication ===
Repository: acme/web-app
Description: This PR implements JWT-based authentication for the API. It adds login/logout endpoints and middleware for protected routes...
Size: Medium (15 files, +456/-123 lines)
CI Status: ✓ All checks passing
Last Updated: 2025-10-21 (3 days ago)
URL: https://github.com/acme/web-app/pull/42
Author: bob
Pending Reviewers: alice, charlie

What would you like to do?
> Generate reminder for each reviewer

=== acme/mobile-app PR #18: Update dependencies ===
Repository: acme/mobile-app
Description: Updates all dependencies to latest versions and fixes security vulnerabilities...
Size: Large (45 files, +1200/-850 lines)
CI Status: ○ Checks pending
Last Updated: 2025-10-19 (5 days ago)
URL: https://github.com/acme/mobile-app/pull/18
Author: carol
Pending Reviewers: bob
```

**Note**: URLs are clickable in terminals that support OSC 8 hyperlinks (iTerm2, GNOME Terminal, Windows Terminal, etc.)

## Development

### Project Structure

```
nagflow/
├── src/
│   ├── models/      # Data models
│   ├── services/    # Business logic
│   ├── cli/         # CLI interface
│   └── lib/         # Utilities
├── tests/
│   ├── contract/    # Contract tests
│   ├── integration/ # Integration tests
│   └── unit/        # Unit tests
└── main.go          # Entry point
```

### Testing

```bash
# Run all tests
go test ./...

# Run tests with coverage
go test -cover ./...

# Run specific test
go test ./tests/unit/...
```

### Building

```bash
# Build for current platform
go build -o nagflow

# Build for multiple platforms
GOOS=linux GOARCH=amd64 go build -o nagflow-linux-amd64
GOOS=darwin GOARCH=amd64 go build -o nagflow-darwin-amd64
GOOS=windows GOARCH=amd64 go build -o nagflow-windows-amd64.exe
```

## License

TBD

## Contributing

TBD
