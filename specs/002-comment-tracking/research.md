# Research: PR Comment Detection & Tracking

**Feature**: 002-comment-tracking
**Date**: 2025-11-07
**Status**: Complete

## Research Questions

### 1. How to query PR comments via `gh` CLI?

**Decision**: Use `gh pr view <number> --json comments --repo <owner>/<repo>`

**Rationale**:
- Returns all comments in a single API call
- JSON output easy to parse with Go's `encoding/json`
- Includes comment metadata: id, author, body, createdAt, updatedAt
- Already validated in Feature 001 implementation

**Alternatives Considered**:
- `gh api` with GraphQL: More flexible but requires complex query construction
- REST API directly: Requires authentication handling (gh handles this)

**Implementation Pattern** (from Feature 001):
```go
type Comment struct {
    ID        string    `json:"id"`
    Author    Author    `json:"author"`
    Body      string    `json:"body"`
    CreatedAt time.Time `json:"createdAt"`
}

func GetPRComments(repo, prNumber string) ([]Comment, error) {
    cmd := exec.Command("gh", "pr", "view", prNumber,
        "--json", "comments", "--repo", repo)
    output, err := cmd.Output()
    // ... parse JSON
}
```

### 2. How to identify which comments are "new" (unprocessed)?

**Decision**: Persist last-seen timestamp per PR in YAML state file

**Rationale**:
- Simple: Compare comment.CreatedAt > lastSeenTimestamp
- Idempotent: Safe to run multiple times
- Human-readable: YAML state files can be inspected/debugged
- Stateless: No background process needed

**Alternatives Considered**:
- SQLite database: Overkill for simple key-value storage
- Track individual comment IDs: Requires more storage, complex sync logic
- In-memory only: Loses state between runs (unacceptable)

**State File Format**:
```yaml
# ~/.config/nagflow/comment-state/owner-repo-123.yml
prNumber: 123
repository: owner/repo
lastSeenAt: "2025-11-07T10:30:00Z"
processedCommentIDs:
  - "IC_kwDOAbc123"
  - "IC_kwDOAbc456"
lastProcessedBy: "user@example.com"
```

### 3. How to distinguish "my PRs" vs "PRs I'm reviewing"?

**Decision**: Use `gh pr list --author @me` and `gh search prs --review-requested @me`

**Rationale**:
- `--author @me`: Returns PRs created by authenticated user
- `--review-requested @me`: Returns PRs where user is requested reviewer
- Cross-repository support: Both commands support `--repo` or work globally
- Already used in Feature 001

**Alternatives Considered**:
- Single query with complex filters: Less clear, harder to test
- Parse PR metadata to determine: Requires extra API calls

**Implementation**:
```go
func GetMyPRs() ([]PR, error) {
    return runGHCommand("pr", "list", "--author", "@me", "--json", "number,repository")
}

func GetReviewRequestedPRs() ([]PR, error) {
    return runGHCommand("search", "prs", "--review-requested", "@me", "--json", "number,repository")
}
```

### 4. Best practices for YAML state file storage in Go?

**Decision**: Use `gopkg.in/yaml.v3` with atomic file writes

**Rationale**:
- `gopkg.in/yaml.v3`: Most popular Go YAML library, well-maintained
- Atomic writes: Write to temp file, then rename (prevents corruption)
- XDG Base Directory: Use `~/.config/nagflow/` for state (standard on Linux/macOS)
- One file per PR: Easier to debug, avoid lock contention

**Alternatives Considered**:
- `gopkg.in/yaml.v2`: Older version, v3 has better error messages
- JSON instead of YAML: Less human-readable
- Single state file: Would need locking, harder to debug

**Implementation Pattern**:
```go
import "gopkg.in/yaml.v3"

type PRState struct {
    PRNumber    int       `yaml:"prNumber"`
    Repository  string    `yaml:"repository"`
    LastSeenAt  time.Time `yaml:"lastSeenAt"`
    ProcessedIDs []string `yaml:"processedCommentIDs"`
}

func SaveState(state *PRState, path string) error {
    data, err := yaml.Marshal(state)
    if err != nil {
        return err
    }

    // Atomic write: write to temp, then rename
    tempPath := path + ".tmp"
    if err := os.WriteFile(tempPath, data, 0600); err != nil {
        return err
    }
    return os.Rename(tempPath, path)
}
```

### 5. How to handle comment edits and deletions?

**Decision**: Track processed comment IDs, ignore edits for MVP

**Rationale**:
- Track both lastSeenAt (timestamp) AND processedCommentIDs (list)
- Unprocessed = (createdAt > lastSeenAt) AND (id NOT IN processedCommentIDs)
- Comment edits: Don't re-process (author can manually re-mark if needed)
- Comment deletions: Ignore (GitHub retains deleted comment IDs)

**Alternatives Considered**:
- Re-process edited comments: Complex, could cause duplicate responses
- Track updatedAt timestamp: Would flag every edit as "new"

**Edge Cases Handled**:
- User runs tool twice: processedCommentIDs prevents duplicates
- Comment edited after processing: Remains in processedCommentIDs, not re-flagged
- Comment deleted: ID stays in processedCommentIDs, no impact

### 6. Testing strategy for GitHub CLI integration?

**Decision**: Mock `gh` CLI responses, use table-driven tests

**Rationale**:
- Unit tests: Mock exec.Command to return canned JSON responses
- Integration tests: Use real `gh` with test repository (optional, slower)
- Table-driven: Test multiple scenarios (0 comments, new comments, all processed)
- Contract tests: Verify API used by Features 003-007 doesn't break

**Alternatives Considered**:
- Only integration tests: Too slow, requires network access
- Only unit tests: Miss real `gh` CLI output format changes

**Test Structure**:
```go
func TestDetectNewComments(t *testing.T) {
    tests := []struct {
        name           string
        existingState  *PRState
        ghOutput       string // mocked gh response
        wantNewComments []Comment
    }{
        {
            name: "first run - all comments are new",
            existingState: nil,
            ghOutput: `{"comments":[{"id":"IC_1","createdAt":"2025-11-07T10:00:00Z"}]}`,
            wantNewComments: []Comment{{ID: "IC_1"}},
        },
        // ... more cases
    }
}
```

## Technology Choices Summary

| Component | Technology | Rationale |
|-----------|-----------|-----------|
| Language | Go 1.24.9 | Already in use, excellent CLI tooling |
| GitHub API | `gh` CLI | Handles auth, caching, cross-repo queries |
| State Storage | YAML files | Human-readable, simple, no DB overhead |
| YAML Library | gopkg.in/yaml.v3 | Most popular, well-maintained |
| State Location | `~/.config/nagflow/comment-state/` | XDG Base Directory standard |
| Testing | Go test + table-driven | Fast, comprehensive, mockable |

## Dependencies

- **Feature 001**: Reuses `src/services/github_client.go` for `gh` CLI integration
- **External**: `gopkg.in/yaml.v3` (add to go.mod)

## Open Questions

None - all research complete.
