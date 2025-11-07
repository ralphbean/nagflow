# Data Model: PR Comment Detection & Tracking

**Feature**: 002-comment-tracking
**Date**: 2025-11-07

## Entities

### Comment

Represents a single comment on a PR (issue comment or review comment).

**Fields**:
- `ID` (string): GitHub comment ID (e.g., "IC_kwDOAbc123")
- `Author` (Author): Comment author information
- `Body` (string): Comment text content
- `CreatedAt` (time.Time): When comment was created
- `UpdatedAt` (time.Time, optional): When comment was last edited
- `HTMLURL` (string): URL to comment on GitHub
- `PRNumber` (int): PR number this comment belongs to
- `Repository` (string): Repository in "owner/repo" format

**Validation Rules**:
- `ID` must be non-empty
- `Author.Login` must be non-empty
- `CreatedAt` must be valid timestamp
- `PRNumber` must be > 0
- `Repository` must match "owner/repo" pattern

**Example**:
```go
type Comment struct {
    ID         string    `json:"id"`
    Author     Author    `json:"author"`
    Body       string    `json:"body"`
    CreatedAt  time.Time `json:"createdAt"`
    UpdatedAt  time.Time `json:"updatedAt,omitempty"`
    HTMLURL    string    `json:"url"`
    PRNumber   int       `json:"-"` // Set by caller, not from GitHub
    Repository string    `json:"-"` // Set by caller, not from GitHub
}

type Author struct {
    Login string `json:"login"`
}
```

### PRActivityState

Tracks the processing state for a single PR (persistent state).

**Fields**:
- `PRNumber` (int): PR number
- `Repository` (string): Repository in "owner/repo" format
- `LastSeenAt` (time.Time): Timestamp of last comment check
- `ProcessedCommentIDs` ([]string): List of comment IDs marked as processed
- `UnprocessedCount` (int, computed): Count of unprocessed comments (not persisted)

**Validation Rules**:
- `PRNumber` must be > 0
- `Repository` must match "owner/repo" pattern
- `LastSeenAt` must be valid timestamp
- `ProcessedCommentIDs` must not contain duplicates

**State Transitions**:
```
Initial State (new PR):
  LastSeenAt = zero time
  ProcessedCommentIDs = []

After First Check:
  LastSeenAt = current timestamp
  ProcessedCommentIDs = [] (no comments processed yet)

After Processing Comment:
  ProcessedCommentIDs = append(ProcessedCommentIDs, commentID)

After Auto-Mark on Response (FR-010):
  ProcessedCommentIDs = append(ProcessedCommentIDs, commentID)
  LastSeenAt unchanged (only updates on explicit check)
```

**Example**:
```go
type PRActivityState struct {
    PRNumber           int       `yaml:"prNumber"`
    Repository         string    `yaml:"repository"`
    LastSeenAt         time.Time `yaml:"lastSeenAt"`
    ProcessedCommentIDs []string `yaml:"processedCommentIDs"`
}

// Computed property (not persisted)
func (s *PRActivityState) UnprocessedCount(allComments []Comment) int {
    count := 0
    for _, c := range allComments {
        if s.IsUnprocessed(c) {
            count++
        }
    }
    return count
}

func (s *PRActivityState) IsUnprocessed(c Comment) bool {
    // Comment is unprocessed if:
    // 1. Created after last seen timestamp, AND
    // 2. Not in processed list
    if c.CreatedAt.After(s.LastSeenAt) && !contains(s.ProcessedCommentIDs, c.ID) {
        return true
    }
    return false
}
```

### CommentStateStore (Interface)

Abstraction for persisting and retrieving PRActivityState.

**Operations**:
- `Load(repo string, prNumber int) (*PRActivityState, error)`: Load state for a PR
- `Save(state *PRActivityState) error`: Persist state for a PR
- `Delete(repo string, prNumber int) error`: Remove state for a PR
- `List() ([]*PRActivityState, error)`: List all tracked PRs

**Implementations**:
- `YAMLStore`: File-based storage using `~/.config/nagflow/comment-state/`

**Error Handling**:
- `Load` returns empty state (not error) if file doesn't exist (first run)
- `Save` returns error if directory creation or file write fails
- `Delete` returns nil if file doesn't exist (idempotent)

**Example**:
```go
type CommentStateStore interface {
    Load(repo string, prNumber int) (*PRActivityState, error)
    Save(state *PRActivityState) error
    Delete(repo string, prNumber int) error
    List() ([]*PRActivityState, error)
}

type YAMLStore struct {
    baseDir string // e.g., ~/.config/nagflow/comment-state/
}

func (s *YAMLStore) Load(repo string, prNumber int) (*PRActivityState, error) {
    path := s.statePath(repo, prNumber)
    data, err := os.ReadFile(path)
    if os.IsNotExist(err) {
        // First run: return empty state
        return &PRActivityState{
            PRNumber:   prNumber,
            Repository: repo,
            LastSeenAt: time.Time{}, // zero time
            ProcessedCommentIDs: []string{},
        }, nil
    }
    // ... unmarshal YAML
}

func (s *YAMLStore) statePath(repo string, prNumber int) string {
    // Convert owner/repo to owner-repo for filename safety
    safeName := strings.ReplaceAll(repo, "/", "-")
    return filepath.Join(s.baseDir, fmt.Sprintf("%s-%d.yml", safeName, prNumber))
}
```

## Relationships

```
PR (external, from GitHub)
  ├─ has many Comments (external, from GitHub via `gh` CLI)
  └─ has one PRActivityState (internal, persisted to YAML)
       └─ tracks ProcessedCommentIDs (references Comment.ID)

CommentStateStore (interface)
  └─ implemented by YAMLStore
       └─ persists PRActivityState to filesystem
```

## Data Flow

```
1. Feature 003-007 calls CommentTracker API:
   tracker.GetUnprocessedComments(repo, prNumber)

2. CommentTracker loads state:
   state := store.Load(repo, prNumber)

3. CommentTracker fetches comments from GitHub:
   comments := githubClient.GetPRComments(repo, prNumber)

4. CommentTracker filters unprocessed:
   unprocessed := filter(comments, state.IsUnprocessed)

5. Return to caller:
   return unprocessed

6. Caller processes comments and marks as processed:
   tracker.MarkProcessed(repo, prNumber, commentID)

7. CommentTracker updates state:
   state.ProcessedCommentIDs = append(state.ProcessedCommentIDs, commentID)
   store.Save(state)
```

## File Format

### YAML State File

**Location**: `~/.config/nagflow/comment-state/{owner}-{repo}-{pr}.yml`

**Format**:
```yaml
prNumber: 123
repository: "owner/repo"
lastSeenAt: "2025-11-07T10:30:00Z"
processedCommentIDs:
  - "IC_kwDOAbc123"
  - "IC_kwDOAbc456"
  - "IC_kwDOAbc789"
```

**Versioning**: No version field for MVP (add in future if format changes)

**Size Estimates**:
- Average comment ID: 20 bytes
- 100 processed comments: ~2KB per PR
- 50 tracked PRs: ~100KB total state

## Constraints

- **Idempotency**: Safe to call GetUnprocessedComments multiple times (read-only)
- **Concurrency**: Not thread-safe (CLI tool, single-process assumption)
- **Performance**: Linear scan acceptable for 50 PRs with 1000 total comments
- **Backward Compatibility**: YAML format must remain compatible across versions

## Testing Scenarios

### Unit Tests (Data Layer)

1. **PRActivityState.IsUnprocessed**:
   - New comment (createdAt > lastSeenAt, not in processed list) → true
   - Old comment (createdAt < lastSeenAt) → false
   - Processed comment (in processed list) → false

2. **YAMLStore.Load**:
   - File exists → load state successfully
   - File missing → return empty state (not error)
   - Corrupted YAML → return error

3. **YAMLStore.Save**:
   - Valid state → write YAML file successfully
   - Directory missing → create directory, write file
   - Write failure → return error

### Integration Tests (With GitHub)

1. **End-to-end flow**:
   - Fresh PR (no state file) → all comments unprocessed
   - Mark one processed → only that one excluded on next run
   - Run twice → idempotent (same results)

## Open Questions

None - data model complete.
