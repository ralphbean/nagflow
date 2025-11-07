# Feature Specification: Review PRs - Author Nudging

**Feature Branch**: `007-author-nudging`
**Created**: 2025-11-07
**Status**: Draft
**Input**: User description: "Review PRs - Author Nudging - Nudge PR authors when they haven't responded to my review comments"

## Overview

This feature identifies PRs where the user has left review comments but the author hasn't responded within a threshold period, and generates polite nudge messages to remind authors to address feedback. Similar to Feature 004 (Reviewer Nudging) but from the reviewer's perspective.

Builds on Feature 002 (Comment Tracking) to detect unresponded comments.

## User Scenarios & Testing

### User Story 1 - Detect Unresponded Review Comments (Priority: P1)

As a PR reviewer, I want the system to identify PRs where I left comments but the author hasn't responded for over 3 days, so I know which feedback is being ignored.

**Why this priority**: Core detection - must identify stale reviews before nudging.

**Independent Test**: Can be tested with PRs containing user's unresponded comments.

**Acceptance Scenarios**:

1. **Given** I left review comments 4 days ago, **When** author hasn't responded, **Then** PR appears in stale review list
2. **Given** author responded to some comments but not others, **When** checking, **Then** only unresponded comments are flagged
3. **Given** configurable threshold (default 3 days), **When** user sets 5 days, **Then** only comments older than 5 days trigger nudge

---

### User Story 2 - Generate Author Nudges (Priority: P1)

As a reviewer, I want to generate polite nudges for authors who haven't addressed my feedback, so reviews don't stall.

**Why this priority**: Primary value - getting authors to respond.

**Independent Test**: Can be tested by generating and verifying nudge content.

**Acceptance Scenarios**:

1. **Given** unresponded comments, **When** generating nudge, **Then** message includes PR title and polite reminder
2. **Given** multiple unresponded comments, **When** nudging, **Then** message summarizes all pending feedback
3. **Given** author is responsive on other PRs, **When** nudging, **Then** tone remains professional

---

### User Story 3 - Respect Cooldown Periods (Priority: P1)

As a reviewer, I don't want to nag authors excessively, so the system prevents sending nudges more than once every N days.

**Why this priority**: Maintains professional relationships.

**Independent Test**: Can be tested by attempting duplicate nudges within cooldown.

**Acceptance Scenarios**:

1. **Given** I nudged author 2 days ago, **When** cooldown is 3 days, **Then** system blocks another nudge
2. **Given** cooldown expired, **When** comments still unresponded, **Then** nudge is allowed
3. **Given** author responded after nudge, **When** checking, **Then** nudge no longer needed

---

## Requirements

### Functional Requirements

- **FR-001**: System MUST detect PRs where user left review comments
- **FR-002**: System MUST identify which comments remain unresponded by author for longer than threshold (default: 3 days)
- **FR-003**: System MUST generate personalized nudge messages for PR authors
- **FR-004**: System MUST track when each author was last nudged for each PR
- **FR-005**: System MUST enforce cooldown period (default: 3 days) between nudges
- **FR-006**: System MUST allow user to preview and approve nudges before sending
- **FR-007**: System MUST post nudges via GitHub comments
- **FR-008**: System MUST update nudge history after successful send

### Key Entities

- **Reviewer Nudge Record**: History of nudges to authors, with: PR number, author, timestamp, cooldown expires at
- **Stale Review**: PR with unresponded reviewer comments, with: PR number, days since comment, pending response count

## Success Criteria

- **SC-001**: 85% of nudged authors respond within 2 days
- **SC-002**: Review completion time improves by 30% with nudging
- **SC-003**: Zero complaints about excessive nagging (cooldown effective)
- **SC-004**: User can identify and nudge stale reviews in under 2 minutes

## Assumptions

- Default threshold: 3 days without author response
- Default cooldown: 3 days between nudges
- Nudges posted as GitHub comments
- Feature 002 provides comment tracking
- Similar workflow to Feature 004 (Reviewer Nudging)

## Dependencies

- Feature 002 (Comment Tracking): Detects unresponded comments
- Feature 001: GitHub API integration
- GitHub CLI: For posting nudges

## Out of Scope

- Email or Slack notifications
- Escalation to PR author's manager
- Automatic closing of unresponsive PRs
- Distinguishing blocking vs non-blocking feedback urgency
