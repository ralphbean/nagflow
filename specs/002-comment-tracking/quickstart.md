# Quickstart: PR Comment Detection & Tracking

**Feature**: 002-comment-tracking
**Date**: 2025-11-07

## Overview

Feature 002 provides a library for detecting and tracking PR comments across GitHub repositories. It's designed to be used by Features 003-007, not as a standalone CLI command.

**Key Capabilities**:
- Detect new comments on PRs (author's PRs or review requests)
- Track which comments have been processed
- Persist state between runs (YAML files)
- Idempotent: safe to call multiple times

## Prerequisites

1. **Go 1.21+** installed
2. **GitHub CLI (`gh`)** installed and authenticated
3. **Access to GitHub repositories** you want to track

## Installation

Feature 002 is a library, not a standalone tool. It will be imported by Features 003-007.

```bash
# Add dependency (if not already present)
go get gopkg.in/yaml.v3
```

## Basic Usage (for Feature Developers)

### 1. Create a Tracker

```go
import (
    "log"
    "nagflow/src/lib/comment"
    "os"
    "path/filepath"
)

func main() {
    // Get state directory
    homeDir, _ := os.UserHomeDir()
    stateDir := filepath.Join(homeDir, ".config", "nagflow", "comment-state")

    // Create tracker
    tracker, err := comment.NewTracker(stateDir)
    if err != nil {
        log.Fatalf("Failed to create tracker: %v", err)
    }

    // ... use tracker
}
```

### 2. Get Unprocessed Comments for a Specific PR

```go
repo := "owner/repo"
prNumber := 123

comments, err := tracker.GetUnprocessedComments(repo, prNumber)
if err != nil {
    log.Fatalf("Failed to get comments: %v", err)
}

fmt.Printf("Found %d unprocessed comments\n", len(comments))
for _, c := range comments {
    fmt.Printf("  - [%s] %s: %s\n", c.ID, c.Author.Login, c.Body)
}
```

### 3. Get Unprocessed Comments for All Your PRs

```go
allComments, err := tracker.GetUnprocessedCommentsForUser()
if err != nil {
    log.Fatalf("Failed to get user comments: %v", err)
}

for prID, comments := range allComments {
    fmt.Printf("\n%s: %d unprocessed comments\n", prID, len(comments))
    for _, c := range comments {
        fmt.Printf("  - [%s] %s\n", c.Author.Login, c.Body)
    }
}
```

### 4. Mark Comments as Processed

```go
repo := "owner/repo"
prNumber := 123
commentID := "IC_kwDOAbc123"

// Process the comment...
// (e.g., user responds, or decides to fix in code)

// Mark as processed
if err := tracker.MarkProcessed(repo, prNumber, commentID); err != nil {
    log.Fatalf("Failed to mark processed: %v", err)
}

fmt.Println("Comment marked as processed")
```

### 5. Update Last Seen Timestamp

```go
repo := "owner/repo"
prNumber := 123

// Update last seen (e.g., after displaying comments to user)
if err := tracker.UpdateLastSeen(repo, prNumber); err != nil {
    log.Fatalf("Failed to update last seen: %v", err)
}

fmt.Println("Last seen timestamp updated")
```

### 6. Get Activity State (for debugging)

```go
repo := "owner/repo"
prNumber := 123

state, err := tracker.GetActivityState(repo, prNumber)
if err != nil {
    log.Fatalf("Failed to get state: %v", err)
}

fmt.Printf("PR: %s#%d\n", state.Repository, state.PRNumber)
fmt.Printf("Last Seen: %s\n", state.LastSeenAt)
fmt.Printf("Processed Comments: %d\n", len(state.ProcessedCommentIDs))
```

## State Files

State is persisted to `~/.config/nagflow/comment-state/` as YAML files:

**File naming**: `{owner}-{repo}-{pr}.yml`

**Example**: `~/.config/nagflow/comment-state/golang-go-12345.yml`

```yaml
prNumber: 12345
repository: "golang/go"
lastSeenAt: "2025-11-07T10:30:00Z"
processedCommentIDs:
  - "IC_kwDOAbc123"
  - "IC_kwDOAbc456"
```

### Inspecting State

```bash
# View state for a specific PR
cat ~/.config/nagflow/comment-state/owner-repo-123.yml

# List all tracked PRs
ls ~/.config/nagflow/comment-state/

# Delete state for a PR (reset tracking)
rm ~/.config/nagflow/comment-state/owner-repo-123.yml
```

## Common Patterns

### Pattern 1: Interactive Comment Processing (Feature 003)

```go
// Get unprocessed comments
comments, _ := tracker.GetUnprocessedComments(repo, prNumber)

// Present to user interactively
for _, c := range comments {
    fmt.Printf("\nComment from %s:\n%s\n\n", c.Author.Login, c.Body)
    fmt.Print("Action (respond/skip/code): ")

    var action string
    fmt.Scanln(&action)

    switch action {
    case "respond":
        // User types response, post to GitHub
        // ...
        tracker.MarkProcessed(repo, prNumber, c.ID)
    case "code":
        // User will fix in code later
        // Mark as processed but add to "fix pending" list
        tracker.MarkProcessed(repo, prNumber, c.ID)
    case "skip":
        // Don't mark as processed, will appear next time
        continue
    }
}

// Update last seen after session
tracker.UpdateLastSeen(repo, prNumber)
```

### Pattern 2: Batch Processing (Feature 005)

```go
// Get all unprocessed comments
allComments, _ := tracker.GetUnprocessedCommentsForUser()

// Filter for chore PRs
chorePRs := filterChorePRs(allComments)

// Batch approve
for prID, _ := range chorePRs {
    repo, prNumber := parsePRID(prID)
    // Approve PR...
    // Mark all comments as processed
    comments, _ := tracker.GetUnprocessedComments(repo, prNumber)
    for _, c := range comments {
        tracker.MarkProcessed(repo, prNumber, c.ID)
    }
}
```

### Pattern 3: Staleness Detection (Feature 004)

```go
// Get all PRs
allComments, _ := tracker.GetUnprocessedCommentsForUser()

// Find stale PRs (no activity for 3+ days)
stalePRs := []string{}
for prID, comments := range allComments {
    repo, prNumber := parsePRID(prID)
    state, _ := tracker.GetActivityState(repo, prNumber)

    daysSinceLastSeen := time.Since(state.LastSeenAt).Hours() / 24
    if daysSinceLastSeen > 3 {
        stalePRs = append(stalePRs, prID)
    }
}

// Generate nudges for stale PRs
for _, prID := range stalePRs {
    // Generate and send nudge...
}
```

## Testing

### Unit Tests

```go
func TestTracker_GetUnprocessedComments(t *testing.T) {
    // Create temporary state directory
    tmpDir := t.TempDir()

    // Create tracker
    tracker, err := comment.NewTracker(tmpDir)
    if err != nil {
        t.Fatalf("Failed to create tracker: %v", err)
    }

    // Mock GitHub responses (implementation detail)
    // ...

    // Test: First run - all comments are unprocessed
    comments, err := tracker.GetUnprocessedComments("owner/repo", 123)
    if err != nil {
        t.Fatalf("Failed to get comments: %v", err)
    }

    if len(comments) != 3 {
        t.Errorf("Expected 3 unprocessed comments, got %d", len(comments))
    }

    // Test: Mark one processed
    err = tracker.MarkProcessed("owner/repo", 123, comments[0].ID)
    if err != nil {
        t.Fatalf("Failed to mark processed: %v", err)
    }

    // Test: Only 2 remaining
    comments, _ = tracker.GetUnprocessedComments("owner/repo", 123)
    if len(comments) != 2 {
        t.Errorf("Expected 2 unprocessed comments, got %d", len(comments))
    }
}
```

### Integration Tests

```bash
# Run integration tests (requires real gh CLI access)
go test -tags=integration ./tests/integration/...
```

## Troubleshooting

### "Failed to create tracker: permission denied"

**Cause**: Cannot create state directory

**Solution**:
```bash
mkdir -p ~/.config/nagflow/comment-state
chmod 700 ~/.config/nagflow/comment-state
```

### "Failed to get comments: gh not found"

**Cause**: GitHub CLI not installed or not in PATH

**Solution**:
```bash
# Install gh
brew install gh  # macOS
# or: apt install gh  # Debian/Ubuntu

# Authenticate
gh auth login
```

### "Failed to load state: YAML parse error"

**Cause**: Corrupted state file

**Solution**:
```bash
# Delete corrupted file (will reset tracking for that PR)
rm ~/.config/nagflow/comment-state/{owner}-{repo}-{pr}.yml
```

### Comments appear as "processed" but shouldn't be

**Cause**: Comment ID already in processedCommentIDs list

**Solution**:
```bash
# Edit state file to remove comment ID
vi ~/.config/nagflow/comment-state/{owner}-{repo}-{pr}.yml
# Remove the comment ID from processedCommentIDs list
```

## API Reference

See [contracts/comment-tracker-api.go](./contracts/comment-tracker-api.go) for full API documentation.

## Next Steps

- **Feature 003**: Use tracker for interactive comment response workflow
- **Feature 004**: Use tracker to detect stale PRs needing reviewer nudges
- **Feature 005**: Use tracker for chore PR batch processing
- **Feature 006**: Use tracker with AI-assisted review
- **Feature 007**: Use tracker to detect unresponded author feedback
