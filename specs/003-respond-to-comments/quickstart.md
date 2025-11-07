# Quickstart: My PRs - Comment Response Workflow

**Feature**: 003-respond-to-comments
**Date**: 2025-11-07

## Overview

Interactive CLI workflow to respond to reviewer comments on your PRs.

## Prerequisites

- Feature 002 (Comment Tracking) installed
- `gh` CLI authenticated
- Pull requests with reviewer comments

## Basic Usage

### 1. Process Unprocessed Comments

```bash
# Start interactive workflow
nagflow respond

# The tool will:
# 1. Show you each unprocessed comment
# 2. Let you type a response
# 3. Preview your response
# 4. Ask for approval before posting
# 5. Post to GitHub and mark as processed
```

### 2. Mark Comment for Code Fix

```bash
# When viewing a comment, choose "Update code to fix"
# Comment is added to fix-pending list
# View pending fixes:
cat ~/.config/nagflow/fix-pending/owner-repo-123.yml
```

### 3. Resume After Interruption

```bash
# Safe to Ctrl-C anytime
# Re-run to continue where you left off
nagflow respond
```

## Example Session

```
$ nagflow respond

Found 3 unprocessed comments on owner/repo#123

━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
Comment from reviewer123 (2 hours ago)
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

Could you add error handling here? This could panic if
the input is nil.

━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

What would you like to do?
> Respond with text
  Update code to fix
  Skip for now

Your response: Good catch! I'll add nil checking in the next commit.

━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
Preview
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

Good catch! I'll add nil checking in the next commit.

━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

Action:
> Approve and post
  Edit response
  Cancel

✓ Posted response to owner/repo#123
✓ Marked comment as processed

[Continues with next comment...]
```

## Configuration

No configuration needed - uses Feature 002's state directory.

## Troubleshooting

### "No unprocessed comments found"

All comments have been responded to. Run again when new comments arrive.

### "Failed to post response"

GitHub API error. Draft saved to `~/.config/nagflow/drafts/`. Check network and gh auth.
