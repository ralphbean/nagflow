# Feature Specification: My PRs - Reviewer Nudging

**Feature Branch**: `004-reviewer-nudging`
**Created**: 2025-11-07
**Status**: Draft
**Input**: User description: "My PRs - Reviewer Nudging - Identify stale PRs and send nudge messages to reviewers"

## Overview

This feature automatically identifies open PRs authored by the user that have become stale (no reviewer activity for a configured threshold) and generates polite nudge messages to remind reviewers. It respects cooldown periods to avoid over-nagging.

Builds on Feature 002 (Comment Tracking) to determine staleness and Feature 001 (PR Review Nagger) for existing nudge generation capabilities.

## User Scenarios & Testing

### User Story 1 - Identify Stale PRs (Priority: P1)

As a PR author, I want the system to automatically identify which of my PRs have had no reviewer activity for over 3 days, so I know which ones need attention.

**Why this priority**: Core detection capability - must identify stale PRs before nudging can occur.

**Independent Test**: Can be tested with PRs of various ages and verifying correct staleness detection based on threshold.

**Acceptance Scenarios**:

1. **Given** a PR with no comments for 4 days, **When** checking for stale PRs, **Then** it appears in the stale list
2. **Given** a PR with a comment from 2 days ago, **When** threshold is 3 days, **Then** it does not appear as stale
3. **Given** configurable staleness threshold (default 3 days), **When** user sets threshold to 5 days, **Then** only PRs older than 5 days appear as stale

---

###User Story 2 - Generate Reviewer Nudges (Priority: P1)

As a PR author, I want to generate polite, context-aware nudge messages for my stale PRs' reviewers, so I can remind them without being pushy.

**Why this priority**: Primary value - getting reviewers to respond.

**Independent Test**: Can be tested by generating nudges and verifying appropriate tone and content.

**Acceptance Scenarios**:

1. **Given** a stale PR, **When** generating a nudge, **Then** message includes PR title, age, and polite request for review
2. **Given** a reviewer who hasn't responded, **When** generating nudge, **Then** message is personalized with reviewer's name
3. **Given** multiple reviewers, **When** generating nudges, **Then** separate messages are created for each reviewer

---

### User Story 3 - Respect Cooldown Periods (Priority: P1)

As a PR author, I don't want to nag reviewers too frequently, so the system should prevent sending nudges more than once every N days to the same reviewer on the same PR.

**Why this priority**: Critical for maintaining professional relationships - over-nagging damages effectiveness.

**Independent Test**: Can be tested by attempting to nudge the same reviewer twice within cooldown period.

**Acceptance Scenarios**:

1. **Given** I nudged a reviewer 2 days ago, **When** cooldown is 3 days, **Then** system prevents sending another nudge
2. **Given** cooldown period has passed, **When** PR is still stale, **Then** nudge is allowed
3. **Given** reviewer responded after nudge, **When** checking nudge eligibility, **Then** nudge is no longer needed

---

### Edge Cases

- What happens when a reviewer is on vacation/out of office? (Configurable cooldown helps; future: detect out-of-office status)
- What happens when all reviewers have been nudged within cooldown? (Show status, wait for cooldown to expire)
- How to handle PRs with no requested reviewers? (Skip or prompt user to add reviewers)
- What happens when reviewer responds immediately after nudge? (Mark as resolved, don't nudge again)

## Requirements

### Functional Requirements

- **FR-001**: System MUST identify PRs with no reviewer activity for longer than configured threshold (default: 3 days)
- **FR-002**: System MUST exclude PRs that have unprocessed comments (not truly stale if discussion is ongoing)
- **FR-003**: System MUST generate personalized nudge messages per reviewer
- **FR-004**: System MUST track when each reviewer was last nudged for each PR
- **FR-005**: System MUST enforce cooldown period (default: 3 days) between nudges to same reviewer on same PR
- **FR-006**: System MUST allow user to review and approve nudge messages before sending
- **FR-007**: System MUST send nudges via GitHub comment or configured notification method
- **FR-008**: System MUST update nudge history after successful send
- **FR-009**: System MUST support dry-run mode to preview nudges without sending
- **FR-010**: System MUST allow configuring staleness threshold and cooldown period

### Key Entities

- **Nudge Record**: History of nudges sent, with attributes: PR number, reviewer, timestamp, cooldown expires at
- **Stale PR**: A PR meeting staleness criteria, with attributes: PR number, days since last activity, pending reviewers, last nudge date

## Success Criteria

- **SC-001**: 90% of nudged reviewers respond within 2 days of nudge
- **SC-002**: Review time for nudged PRs decreases by 40% compared to non-nudged
- **SC-003**: Zero complaints about excessive nagging (cooldown working effectively)
- **SC-004**: User can identify and nudge all stale PRs in under 2 minutes

## Assumptions

- Default staleness threshold: 3 days
- Default cooldown period: 3 days between nudges
- Nudges sent as GitHub PR comments (visible to all)
- Feature 002 provides accurate "last activity" timestamps
- Users run this check daily or every few days (not real-time)

## Dependencies

- Feature 002 (Comment Tracking): Provides last activity timestamps
- Feature 001 (PR Review Nagger): May reuse message generation logic
- GitHub CLI: For posting nudge comments

## Out of Scope

- Email or Slack notifications (GitHub comments only for MVP)
- AI-generated nudge personalization beyond basic templating
- Automatic nudging without user approval
- Detecting reviewer availability/vacation status
- Escalation paths for repeatedly ignored PRs
