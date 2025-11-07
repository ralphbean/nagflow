# Research: My PRs - Comment Response Workflow

**Feature**: 003-respond-to-comments
**Date**: 2025-11-07
**Status**: Complete

## Research Questions

### 1. How to post comment responses via `gh` CLI?

**Decision**: Use `gh pr comment <number> --body <text> --repo <owner>/<repo>`

**Rationale**:
- Simple, direct posting of comment responses
- Handles authentication automatically
- Returns immediately with success/failure
- Thread-aware: responses appear in comment thread

**Alternatives Considered**:
- `gh api` with REST endpoints: More complex, requires JSON formatting
- Direct GitHub API: Requires auth token management

**Implementation Pattern**:
```go
func PostComment(repo string, prNumber int, body string) error {
    args := []string{
        "pr", "comment", fmt.Sprintf("%d", prNumber),
        "--body", body,
        "--repo", repo,
    }
    result := lib.RunCommand("gh", args, 30*time.Second)
    return result.Error
}
```

### 2. How to implement preview/edit/approve workflow per Constitution Principle VI?

**Decision**: Three-step workflow using `promptui.Select` and `promptui.Prompt`

**Rationale**:
- Step 1: User types response using `promptui.Prompt`
- Step 2: Display preview with formatted response
- Step 3: Prompt "Approve/Edit/Cancel" using `promptui.Select`
  - Approve → post to GitHub
  - Edit → return to Step 1 with existing text
  - Cancel → skip comment
- Already used in Feature 001, familiar pattern

**Alternatives Considered**:
- External editor (vim/nano): Complex, platform-dependent
- Web preview: Requires browser, breaks CLI-first principle

**Implementation Pattern**:
```go
func GetUserResponse(comment models.Comment) (string, bool, error) {
    // Step 1: Type response
    prompt := promptui.Prompt{
        Label: "Your response",
        Default: "",
    }
    response, err := prompt.Run()
    if err != nil {
        return "", false, err
    }

    for {
        // Step 2: Preview
        fmt.Printf("\n--- Preview ---\n%s\n---------------\n\n", response)

        // Step 3: Approve/Edit/Cancel
        select := promptui.Select{
            Label: "Action",
            Items: []string{"Approve and post", "Edit response", "Cancel"},
        }
        _, choice, _ := select.Run()

        switch choice {
        case "Approve and post":
            return response, true, nil // approved=true
        case "Edit response":
            // Return to Step 1 with existing text
            prompt.Default = response
            response, err = prompt.Run()
            if err != nil {
                return "", false, err
            }
            continue
        case "Cancel":
            return "", false, nil // approved=false
        }
    }
}
```

### 3. How to track "fix pending" comments?

**Decision**: YAML file per PR: `~/.config/nagflow/fix-pending/{owner}-{repo}-{pr}.yml`

**Rationale**:
- Similar pattern to Feature 002 state files
- One file per PR: easy to debug, no locking
- YAML format: human-readable
- Can include priority/description per comment

**Alternatives Considered**:
- Single global file: Would need locking, harder to debug
- JSON format: Less readable
- Extend Feature 002 state: Violates separation of concerns

**File Format**:
```yaml
prNumber: 123
repository: "owner/repo"
pendingFixes:
  - commentID: "IC_001"
    description: "Fix null pointer in handler"
    priority: "high"
    addedAt: "2025-11-07T10:00:00Z"
  - commentID: "IC_002"
    description: "Update test coverage"
    priority: "normal"
    addedAt: "2025-11-07T10:05:00Z"
```

### 4. How to handle session resumption if user Ctrl-C mid-workflow?

**Decision**: Stateless design - rely on Feature 002's processed list

**Rationale**:
- No session state needed: Feature 002 tracks processed comments
- User can Ctrl-C anytime, re-run `nagflow respond`
- Unprocessed comments reappear automatically
- "Fix pending" list persists independently

**Alternatives Considered**:
- Session file with current progress: Added complexity, not needed
- Auto-save drafts: Complex, violates simplicity principle

**Behavior**:
- User starts: Sees all unprocessed comments
- User responds to 3/10 comments, Ctrl-C
- User re-runs: Sees remaining 7 comments
- Responses already posted are marked processed in Feature 002

### 5. How to handle GitHub API failures during posting?

**Decision**: Show error, don't mark as processed, save draft to file

**Rationale**:
- User sees immediate feedback: "Failed to post: [error]"
- Comment remains unprocessed → reappears next run
- Optional: Save draft response to `~/.config/nagflow/drafts/`
- User can retry posting without re-typing

**Alternatives Considered**:
- Mark as processed anyway: Loses user's work
- Auto-retry: Could spam GitHub API
- Queue for later: Added complexity

**Implementation**:
```go
func PostCommentWithRetry(repo string, prNumber int, commentID, body string) error {
    err := PostComment(repo, prNumber, body)
    if err != nil {
        // Save draft
        SaveDraft(repo, prNumber, commentID, body)
        return fmt.Errorf("failed to post (draft saved): %w", err)
    }
    // Mark processed only on success
    tracker.MarkProcessed(repo, prNumber, commentID)
    return nil
}
```

### 6. Testing strategy for interactive prompts?

**Decision**: Mock `promptui` with test harness, use table-driven tests

**Rationale**:
- Unit tests: Mock user input as []string responses
- Integration tests: Full workflow with scripted inputs
- Avoid: Actual terminal interaction (too slow/complex)

**Test Structure**:
```go
func TestResponseWorkflow(t *testing.T) {
    tests := []struct {
        name          string
        comments      []models.Comment
        userInputs    []string  // Mock responses
        wantPosted    int       // Expected posts
        wantPending   int       // Expected "fix pending"
    }{
        {
            name: "respond to 2, skip 1",
            comments: []models.Comment{...},
            userInputs: []string{
                "response 1", "Approve",
                "response 2", "Approve",
                "Cancel", // Skip third
            },
            wantPosted: 2,
            wantPending: 0,
        },
    }
}
```

## Technology Choices Summary

| Component | Technology | Rationale |
|-----------|-----------|-----------|
| CLI Framework | github.com/spf13/cobra | Already in use, consistent with Feature 001 |
| Interactive Prompts | github.com/manifoldco/promptui | Already in use, supports preview/edit/approve |
| Comment Posting | `gh pr comment` | Simple, handles auth, thread-aware |
| Fix Pending Storage | YAML files per PR | Consistent with Feature 002, human-readable |
| Draft Storage | YAML files per comment | Optional, graceful degradation on API failure |
| Session State | Stateless (use Feature 002) | Simple, resumable |

## Dependencies

- **Feature 002**: Comment tracking library (`src/lib/comment`)
- **Feature 001**: CLI patterns and promptui usage
- **External**: `gh` CLI for posting comments

## Open Questions

None - all research complete.
