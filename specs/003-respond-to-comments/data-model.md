# Data Model: My PRs - Comment Response Workflow

**Feature**: 003-respond-to-comments
**Date**: 2025-11-07

## Entities

### FixPendingItem

Represents a comment marked for code fix.

**Fields**:
- `CommentID` (string): GitHub comment ID
- `Description` (string): Brief description of fix needed
- `Priority` (string): "high", "normal", "low"
- `AddedAt` (time.Time): When marked as pending

### FixPendingList

Collection of pending fixes for a PR.

**Fields**:
- `PRNumber` (int): PR number
- `Repository` (string): "owner/repo"
- `PendingFixes` ([]FixPendingItem): List of fixes

### CommentResponse

User's draft or posted response.

**Fields**:
- `CommentID` (string): GitHub comment ID
- `Body` (string): Response text
- `Status` (string): "draft", "approved", "posted"
- `CreatedAt` (time.Time): When created

## File Format

### Fix Pending List

**Location**: `~/.config/nagflow/fix-pending/{owner}-{repo}-{pr}.yml`

```yaml
prNumber: 123
repository: "owner/repo"
pendingFixes:
  - commentID: "IC_001"
    description: "Fix null pointer"
    priority: "high"
    addedAt: "2025-11-07T10:00:00Z"
```

### Draft Response (Optional)

**Location**: `~/.config/nagflow/drafts/{owner}-{repo}-{pr}-{commentID}.yml`

```yaml
commentID: "IC_001"
prNumber: 123
repository: "owner/repo"
body: "Thanks for the feedback..."
createdAt: "2025-11-07T10:00:00Z"
```
