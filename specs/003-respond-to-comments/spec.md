# Feature Specification: My PRs - Comment Response Workflow

**Feature Branch**: `003-respond-to-comments`
**Created**: 2025-11-07
**Status**: Draft
**Input**: User description: "My PRs - Comment Response Workflow - Interactive workflow to review comments on my PRs and choose to respond with text or update code"

## Overview

This feature provides an interactive workflow for PR authors to efficiently process reviewer comments on their open pull requests. It presents unprocessed comments one at a time, allowing the author to either respond with text directly or make code changes to address the feedback.

This builds on Feature 002 (Comment Tracking) by providing the user interface and workflow to act on detected unprocessed comments.

## User Scenarios & Testing

### User Story 1 - Review Unprocessed Comments (Priority: P1)

As a PR author, I want to see all unprocessed comments on my open PRs in a organized list, so I can systematically work through reviewer feedback.

**Why this priority**: Core value proposition - without being able to see and navigate unprocessed comments, the workflow cannot function.

**Independent Test**: Can be fully tested by creating a test PR with multiple unprocessed comments and verifying they are displayed in an organized, actionable format. Delivers immediate value by showing exactly what needs my attention.

**Acceptance Scenarios**:

1. **Given** I have 3 PRs with unprocessed comments, **When** I start the workflow, **Then** I see a summary showing each PR with its unprocessed comment count
2. **Given** a PR has 5 unprocessed comments, **When** I select that PR, **Then** the comments are displayed in chronological order with full context (file, line, comment text)
3. **Given** no unprocessed comments exist, **When** I run the workflow, **Then** I see a confirmation message that all comments have been addressed

---

### User Story 2 - Respond to Comments with Text (Priority: P1)

As a PR author, I want to reply to reviewer comments directly through the workflow, so I can provide clarifications or acknowledgments without switching to the browser.

**Why this priority**: Most common action for comment responses - text replies are faster than code changes and handle many feedback types.

**Independent Test**: Can be tested by responding to a comment with text and verifying the response is posted to GitHub and the comment is marked as processed. Delivers standalone value for communication workflow.

**Acceptance Scenarios**:

1. **Given** an unprocessed comment asking a question, **When** I type my answer and approve it, **Then** my response is posted to the comment thread on GitHub
2. **Given** I type a response, **When** reviewing the preview, **Then** I can edit, approve, or cancel before posting
3. **Given** I approve a response, **When** the response is posted successfully, **Then** the comment is automatically marked as processed

---

### User Story 3 - Update Code to Address Comments (Priority: P1)

As a PR author, I want to mark a comment as "will fix in code" and be reminded to make the change, so I can batch code updates instead of context-switching for each comment.

**Why this priority**: Critical for developer workflow - many comments require code changes which are more efficient to batch together.

**Independent Test**: Can be tested by marking a comment as "needs code fix", making the change, and verifying the workflow tracks this appropriately. Enables efficient batching of code changes.

**Acceptance Scenarios**:

1. **Given** a comment requesting a code change, **When** I select "update code to fix", **Then** the system marks the comment as "fix pending" and adds it to my todo list
2. **Given** I have marked 3 comments as "fix pending", **When** I push a new commit, **Then** the system prompts me to review which comments the commit addresses
3. **Given** I address a comment in code, **When** I mark it as resolved, **Then** the comment is marked as processed and the reviewer is notified

---

### User Story 4 - Skip or Defer Comments (Priority: P2)

As a PR author, I want to skip certain comments temporarily without marking them as processed, so I can focus on high-priority feedback first.

**Why this priority**: Nice-to-have for workflow optimization but not essential for MVP.

**Independent Test**: Can be tested by skipping a comment and verifying it remains unprocessed and appears in the next workflow run.

**Acceptance Scenarios**:

1. **Given** a low-priority comment, **When** I select "skip for now", **Then** the comment remains unprocessed and appears in subsequent runs
2. **Given** I skip a comment, **When** I complete the current batch, **Then** the system shows how many comments were skipped
3. **Given** a skipped comment ages beyond a threshold, **When** I run the workflow, **Then** it's highlighted as requiring attention

---

### Edge Cases

- What happens when a reviewer edits their comment while I'm responding? (System should detect the edit and show updated content before submitting response)
- What happens when I submit a response but GitHub API fails? (System should save my draft response and retry on next run)
- How does the system handle long comment threads with multiple participants? (Show full thread context but only flag unprocessed comments requiring my response)
- What happens when a comment is on code that I've since changed? (Show both original context and current code state)
- What happens when I want to respond to multiple related comments with the same answer? (Allow bulk response selection)

## Requirements

### Functional Requirements

- **FR-001**: System MUST display all unprocessed comments from Feature 002's comment detection
- **FR-002**: System MUST show comment context including: PR number, file path, line number, comment author, timestamp, and comment text
- **FR-003**: System MUST provide interactive prompt for each comment with options: respond with text, update code, skip, mark processed
- **FR-004**: System MUST allow user to type and edit text responses for comment threads
- **FR-005**: System MUST display response preview and require explicit user approval before posting
- **FR-006**: System MUST post approved text responses to GitHub via authenticated API
- **FR-007**: System MUST mark comments as "processed" after successful response posting
- **FR-008**: System MUST support marking comments as "fix pending" for code updates
- **FR-009**: System MUST maintain a list of "fix pending" comments for later review
- **FR-010**: System MUST allow skipping comments without marking them as processed
- **FR-011**: System MUST show statistics (total comments, responded, skipped, pending fixes)
- **FR-012**: System MUST handle API failures gracefully and preserve user input for retry
- **FR-013**: System MUST support navigating forward/backward through comment list

### Key Entities

- **Comment Response**: User's text response to a comment, with attributes: comment id, response text, timestamp, post status (draft/posted/failed)
- **Fix Pending List**: Collection of comments marked for code fixes, with attributes: comment id, description, priority, resolution status
- **Workflow Session**: Temporary state during an interactive session, tracking: current comment index, skipped comments, responses posted, session statistics

## Success Criteria

### Measurable Outcomes

- **SC-001**: Users can process 20 comments in under 10 minutes (30 seconds average per comment)
- **SC-002**: 95% of text responses post successfully on first attempt
- **SC-003**: Users complete comment processing sessions 80% of the time without abandoning mid-workflow
- **SC-004**: Time spent context-switching to browser/GitHub UI reduced by 70%
- **SC-005**: Comment response rate (responses posted vs comments received) increases by 50%

## Assumptions

- Feature 002 (Comment Tracking) is implemented and provides accurate unprocessed comment lists
- Users prefer terminal/CLI workflow over browser-based comment responses
- Text responses are more common than code fixes (60/40 split)
- Average comment requires 30 seconds to read and respond
- Most PR authors work through comments in batches, not continuously
- Default behavior: Comments are processed in chronological order (oldest first)

## Dependencies

- Feature 002 (PR Comment Detection & Tracking): Provides comment detection and processing state
- Feature 001 (PR Review Nagger): Provides GitHub API integration
- GitHub CLI (`gh`): Required for posting comment responses
- Terminal with interactive input support

## Out of Scope

- AI-generated suggested responses (could be future enhancement)
- Rich text formatting in responses (markdown only)
- Comment editing after posting
- Direct code editing within the tool (user edits externally and commits)
- Reviewer notification customization
- Multi-comment batch operations beyond skip/respond
