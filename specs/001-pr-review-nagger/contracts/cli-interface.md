# CLI Interface Contract

**Tool**: nagflow
**Version**: 1.0.0
**Date**: 2025-10-24

## Command Structure

```
nagflow [flags]
```

## Flags

| Flag | Short | Type | Default | Description |
|------|-------|------|---------|-------------|
| `--config` | `-c` | string | `~/.config/nagflow/config.yml` | Path to configuration file |
| `--output` | `-o` | string | `text` | Output format (`text` or `json`) |
| `--help` | `-h` | - | - | Display help information |
| `--version` | `-v` | - | - | Display version information |

## Exit Codes

| Code | Meaning |
|------|---------|
| 0 | Success - all PRs processed successfully |
| 1 | General error (config invalid, gh not installed, etc.) |
| 2 | GitHub authentication error (gh not authenticated) |
| 3 | No PRs found matching query |
| 130 | User interrupted workflow (Ctrl+C) |

## Input/Output Protocol

### Input
- **Configuration file**: YAML file at `~/.config/nagflow/config.yml` or `~/.nagflow/config.yml`
- **User interaction**: Interactive prompts during PR iteration (stdin)

### Output

#### Text Format (default, stdout)
```
Querying GitHub for PRs in owner/repo...
Found 3 PRs needing review.

=== PR #123: Add new feature ===
Description: This PR adds a new feature to improve user experience by...
Size: Medium (28 files, +523/-412 lines)
CI Status: ✓ All checks passing
Last Updated: 2025-10-23 (1 day ago)
URL: https://github.com/owner/repo/pull/123 (clickable in supported terminals)
Author: bob
Pending Reviewers: alice, charlie

What would you like to do?
> Generate reminder for each reviewer

  Generating reminder for alice...
  ✓ Generated reminder message:

  Hi Alice! Just a friendly reminder to review PR #123: Add new feature.
  Your feedback would be greatly appreciated! https://github.com/owner/repo/pull/123

  Continue?
  > Next reviewer

  Generating reminder for charlie...
  ✓ Generated reminder message:

  Hey Charlie, when you get a chance, could you review PR #123: Add new feature?
  Thanks! https://github.com/owner/repo/pull/123

  Continue?
  > Next reviewer

---

=== PR #124: Fix bug in parser ===
Description: Fixes the parser to handle edge cases correctly. This resolves issue #456 where the parser would crash on...
Size: Small (3 files, +45/-23 lines)
CI Status: ○ Checks pending
Last Updated: 2025-10-24 (3 hours ago)
URL: https://github.com/owner/repo/pull/124
Author: alice
Pending Reviewers: bob

What would you like to do?
> Generate reminder for each reviewer

  Generating reminder for bob...
  ✓ Generated reminder message:

  Hi Bob, friendly reminder to review PR #124: Fix bug in parser.
  https://github.com/owner/repo/pull/124

  Continue?
  > Exit

Workflow complete. Processed 2/3 PRs.
```

**Note**: PR descriptions are truncated to 200 characters with "..." if longer. URLs are displayed using OSC 8 hyperlink escape codes (clickable in iTerm2, GNOME Terminal, Windows Terminal, etc.) and degrade to plain text in unsupported terminals.

#### JSON Format (`--output json`, stdout)
```json
{
  "summary": {
    "total_prs": 3,
    "processed_prs": 2,
    "skipped_prs": 1,
    "total_reviewers": 3,
    "total_messages": 3
  },
  "prs": [
    {
      "number": 123,
      "title": "Add new feature",
      "body": "This PR adds a new feature to improve user experience by...",
      "author": "bob",
      "url": "https://github.com/owner/repo/pull/123",
      "state": "open",
      "created_at": "2025-10-20T10:00:00Z",
      "updated_at": "2025-10-23T14:30:00Z",
      "additions": 523,
      "deletions": 412,
      "changed_files": 28,
      "status_check_rollup": "SUCCESS",
      "reviewers": ["alice", "charlie"],
      "messages": [
        {
          "reviewer": "alice",
          "message_text": "Hi Alice! Just a friendly reminder to review PR #123...",
          "generated_by": "claude",
          "generated_at": "2025-10-24T14:30:00Z"
        },
        {
          "reviewer": "charlie",
          "message_text": "Hey Charlie, when you get a chance...",
          "generated_by": "claude",
          "generated_at": "2025-10-24T14:30:15Z"
        }
      ]
    },
    {
      "number": 124,
      "title": "Fix bug in parser",
      "body": "Fixes the parser to handle edge cases correctly. This resolves issue #456 where the parser would crash on...",
      "author": "alice",
      "url": "https://github.com/owner/repo/pull/124",
      "state": "open",
      "created_at": "2025-10-24T08:00:00Z",
      "updated_at": "2025-10-24T11:30:00Z",
      "additions": 45,
      "deletions": 23,
      "changed_files": 3,
      "status_check_rollup": "PENDING",
      "reviewers": ["bob"],
      "messages": [
        {
          "reviewer": "bob",
          "message_text": "Hi Bob, friendly reminder to review PR #124...",
          "generated_by": "claude",
          "generated_at": "2025-10-24T14:30:30Z"
        }
      ]
    }
  ]
}
```

### Error Output (stderr)

All errors are written to stderr with clear, actionable messages:

```
Error: GitHub CLI (gh) is not installed
Install from: https://cli.github.com

Error: Not authenticated with GitHub
Run: gh auth login

Error: Configuration file not found
Expected locations:
  - ~/.config/nagflow/config.yml
  - ~/.nagflow/config.yml

Create a config file with:
github:
  repository: "owner/repo"
  query:
    state: open

Error: LLM tool 'claude' not found in PATH
Install from: https://claude.com/cli
Or disable LLM in config: llm.enabled = false

Error: Invalid repository format in config
Expected: "owner/repo"
Got: "invalid-format"
```

## Configuration File Contract

**Location**: `~/.config/nagflow/config.yml` or `~/.nagflow/config.yml`
**Format**: YAML

### Required Fields
```yaml
github:
  repository: "owner/repo"  # REQUIRED: GitHub repository in "owner/repo" format
  query:                    # REQUIRED: PR query filters
    state: open             # REQUIRED: PR state filter
```

### Optional Fields
```yaml
github:
  query:
    labels: ["needs-review", "bug"]  # Optional: filter by labels
    age_days: 7                       # Optional: only PRs older than N days

llm:
  tool: claude                        # Optional: "claude" or "gemini" (default: claude)
  model: claude-sonnet-4-5@20250929   # Optional: override default model
  timeout: 30                         # Optional: timeout in seconds (default: 30)
  enabled: true                       # Optional: enable LLM (default: true)
  prompt_template: ~/custom.txt       # Optional: custom prompt template

output:
  format: text                        # Optional: "text" or "json" (default: text)
```

### Validation Errors
- Missing `github.repository` → Exit code 1, message: "Error: Missing required config: github.repository"
- Missing `github.query` → Exit code 1, message: "Error: Missing required config: github.query"
- Invalid `llm.tool` → Exit code 1, message: "Error: Invalid LLM tool. Must be 'claude' or 'gemini'"
- Invalid repository format → Exit code 1, message: "Error: Invalid repository format. Expected 'owner/repo'"

## Interactive Prompts

During PR iteration, the tool prompts for user input:

### After generating message for a reviewer
```
[c]ontinue to next reviewer, [s]kip this PR, [q]uit?
```
- `c` or `Enter`: Continue to next reviewer for this PR
- `s`: Skip remaining reviewers for this PR and move to next PR
- `q` or `Ctrl+C`: Quit workflow immediately

### After finishing all reviewers for a PR
```
[c]ontinue to next PR, [q]uit?
```
- `c` or `Enter`: Move to next PR
- `q` or `Ctrl+C`: Quit workflow

### When PR has no assigned reviewers
```
PR #125 has no assigned reviewers.
[a]ssign reviewers on GitHub, [s]kip this PR, [q]uit?
```
- `a`: Open PR in browser for manual reviewer assignment
- `s`: Skip this PR
- `q`: Quit workflow

### When LLM generation fails
```
Error generating message with claude: timeout exceeded
[r]etry, [t]use template fallback, [s]kip reviewer, [q]uit?
```
- `r`: Retry LLM generation
- `t`: Use simple template message
- `s`: Skip this reviewer
- `q`: Quit workflow

## Environment Variables

None required. All configuration via config file.

## Dependencies

### Required
- `gh` (GitHub CLI) - must be installed and authenticated
  - Check: `gh auth status`
  - Install: https://cli.github.com

### Optional
- `claude` CLI - for AI-generated messages
  - Install: https://claude.com/cli
- `gemini` CLI - alternative LLM backend
  - Install: https://gemini.com/cli (hypothetical)

## Testing Contract

### Contract Tests (tests/contract/)
Verify the CLI interface behaves correctly:
- ✅ Help flag displays usage
- ✅ Version flag displays version
- ✅ Invalid flag shows error and usage
- ✅ Missing config file shows helpful error
- ✅ Invalid config format shows clear error
- ✅ Valid config with no PRs exits cleanly with code 3
- ✅ Exit codes match documented values
- ✅ JSON output is valid JSON
- ✅ Text output is human-readable
- ✅ Errors always go to stderr, data to stdout

### Integration Tests (tests/integration/)
Verify interactions with external systems:
- ✅ GitHub CLI integration (requires `gh` installed)
- ✅ LLM CLI integration (requires `claude`/`gemini` installed, can mock)
- ✅ Config file loading and validation
- ✅ End-to-end workflow with mocked PRs

## Backwards Compatibility

**Version 1.0.0**: Initial release, no compatibility concerns

**Future versions**:
- Config file format changes will be documented in CHANGELOG
- Breaking CLI flag changes will increment major version
- New optional flags are backwards compatible
