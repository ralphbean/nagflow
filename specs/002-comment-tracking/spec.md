# Feature Specification: PR Comment Detection & Tracking

**Feature Branch**: `002-comment-tracking`
**Created**: 2025-11-07
**Status**: Draft
**Input**: User description: "PR Comment Detection & Tracking - Foundation feature for detecting new comments, tracking timestamps, and identifying unprocessed comments on PRs"

## Overview

This feature provides the foundational capability to detect, track, and manage the state of comments on GitHub pull requests. It enables the system to distinguish between "new" comments requiring attention and "processed" comments that have been addressed, forming the basis for intelligent PR workflow automation.

This is a **foundation feature** that other features (003-007) depend on for conditional logic around comment response workflows, reviewer nudging, and author nudging.

## User Scenarios & Testing

### User Story 1 - Detect New Comments on My PRs (Priority: P1)

As a PR author, I want the system to automatically detect when reviewers leave new comments on my open PRs, so I can respond promptly without manually checking each PR.

**Why this priority**: This is the most critical capability - without comment detection, all downstream workflows (responding to feedback, updating code) cannot function.

**Independent Test**: Can be fully tested by creating a test PR with comments and verifying the system correctly identifies which comments are "new" since the last check. Delivers immediate value by showing which PRs need my attention.

**Acceptance Scenarios**:

1. **Given** I have an open PR with existing comments from yesterday, **When** a reviewer adds a new comment today, **Then** the system detects this as a "new comment" requiring my attention
2. **Given** I have responded to all comments on a PR, **When** I run the detection again without new activity, **Then** the system reports zero new comments
3. **Given** multiple reviewers comment on the same PR, **When** I check for new comments, **Then** the system shows all new comments grouped by PR with timestamps

---

### User Story 2 - Detect My New Comments on Review PRs (Priority: P1)

As a PR reviewer, I want the system to track when I leave comments on PRs I'm reviewing, so it can later determine if authors have responded to my feedback.

**Why this priority**: Equal priority to US1 because it enables the "review workflow" side of the system - detecting if authors are responsive to my reviews.

**Independent Test**: Can be tested by leaving review comments on test PRs and verifying the system correctly records my comment timestamps. Enables tracking of review engagement.

**Acceptance Scenarios**:

1. **Given** I submit a review with 3 comments on a PR, **When** the system checks comment activity, **Then** it records all 3 comments with my username and timestamps
2. **Given** I left comments on a PR last week, **When** the author responds, **Then** the system can distinguish my comment timestamp from the author's response timestamp
3. **Given** I comment on multiple PRs, **When** checking my review activity, **Then** the system shows which PRs have my unresponded comments

---

### User Story 3 - Mark Comments as Processed (Priority: P2)

As a user, I want to mark comments as "processed" after I respond or address them, so the system doesn't keep flagging them as requiring attention.

**Why this priority**: Important for reducing noise, but the system can function with manual filtering initially.

**Independent Test**: Can be tested by responding to a comment and verifying it's no longer flagged as "new" on subsequent checks. Delivers value by preventing repeated notifications about the same comments.

**Acceptance Scenarios**:

1. **Given** a new comment on my PR, **When** I respond to it, **Then** the system automatically marks it as "processed"
2. **Given** multiple new comments, **When** I mark some as "processed" without responding, **Then** only unprocessed comments appear in subsequent checks
3. **Given** a comment thread with multiple replies, **When** I respond to the most recent comment, **Then** the entire thread is marked as "processed"

---

### User Story 4 - Track Last Activity Timestamps (Priority: P2)

As a user, I want the system to track when the last activity occurred on each PR (comments, updates, reviews), so conditional workflows can apply time-based thresholds.

**Why this priority**: Enables time-based nudging logic but not critical for basic comment detection.

**Independent Test**: Can be tested by checking PRs with various activity patterns and verifying accurate "last activity" timestamps. Enables features like "nag reviewers if no activity for 3 days".

**Acceptance Scenarios**:

1. **Given** a PR with no activity for 5 days, **When** I check the timestamp, **Then** the system shows "last activity: 5 days ago"
2. **Given** a PR with a new comment today, **When** I check the timestamp, **Then** it shows "last activity: today"
3. **Given** multiple types of activity (comment, review, code update), **When** checking timestamps, **Then** the system uses the most recent activity of any type

---

### Edge Cases

- What happens when a comment is deleted by the author? (System should handle gracefully, potentially marking as "processed" since it no longer requires attention)
- What happens when GitHub API rate limits are hit during comment fetching? (System should cache last-known state and retry with backoff)
- How does the system handle comment threads vs individual comments? (Should track thread-level resolution, not individual comment responses)
- What happens when a PR is closed/merged while unprocessed comments exist? (System should archive comment state but not flag for action)
- How does the system handle bot comments vs human comments? (Should distinguish and optionally filter bot comments based on configuration)

## Requirements

### Functional Requirements

- **FR-001**: System MUST detect new comments on all open PRs authored by the user
- **FR-002**: System MUST detect new comments made by the user on PRs where they are a reviewer
- **FR-003**: System MUST track timestamps for each comment (when it was created)
- **FR-004**: System MUST track "last activity" timestamp for each PR (most recent comment, review, or code update)
- **FR-005**: System MUST distinguish between "processed" and "unprocessed" comments based on user action or response
- **FR-006**: System MUST persist comment state between runs to maintain processing history
- **FR-007**: System MUST identify the comment author (to distinguish reviewer comments from author responses)
- **FR-008**: System MUST handle comment threads by tracking parent-child relationships
- **FR-009**: System MUST support marking individual comments as processed manually
- **FR-010**: System MUST support auto-marking comments as processed when a response is detected
- **FR-011**: System MUST query GitHub API for comment data using authenticated requests
- **FR-012**: System MUST handle API rate limiting gracefully with appropriate retry logic

### Key Entities

- **Comment**: A single comment on a PR, with attributes: id, author, timestamp, body text, PR number, parent comment id (for threads), processed status
- **PR Activity State**: Aggregated state for a PR including: PR number, last activity timestamp, list of comment ids, unprocessed comment count
- **Comment State Store**: Persistent storage of comment processing state between runs, tracking which comments have been seen and which have been processed

## Success Criteria

### Measurable Outcomes

- **SC-001**: System correctly identifies 100% of new comments within 1 minute of the comment being posted (validated via GitHub API)
- **SC-002**: System maintains processing state across runs with zero data loss (all previously processed comments remain marked as processed)
- **SC-003**: Comment detection completes for 50 PRs in under 5 seconds (excluding network latency)
- **SC-004**: System handles GitHub API rate limit responses without failing or losing data
- **SC-005**: Users can review their unprocessed comment list and identify which PRs need attention in under 30 seconds

## Assumptions

- GitHub CLI (`gh`) is installed and authenticated
- Users have read access to all PRs they authored or are reviewing
- Comment data is available via GitHub API (GraphQL or REST)
- Reasonable default for "processed": A comment is marked processed when the PR author responds in the same thread, or when explicitly marked by user
- Storage mechanism: Local file-based storage (JSON/YAML) for comment state, sufficient for MVP
- Refresh frequency: Default to on-demand checks, not continuous polling
- Bot comment handling: Include all comments initially, add filtering in future iteration

## Dependencies

- Feature 001 (PR Review Nagger): Provides existing GitHub API integration and PR querying infrastructure
- GitHub CLI (`gh`): Required for API access
- Local filesystem: For persisting comment state

## Out of Scope

- Real-time comment notifications (this is a batch/on-demand system)
- Comment sentiment analysis or content classification
- Integration with external notification systems (email, Slack)
- Comment editing or deletion via the tool
- Multi-user comment state sharing (each user maintains their own state)
