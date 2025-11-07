# Feature Specification: PR Review Nagger

**Feature Branch**: `001-pr-review-nagger`
**Created**: 2025-10-24
**Status**: Draft
**Input**: User description: "I'd like a manual workflow loop where I can start up nagflow as a CLI tool and it will present me with a list of manual todo items. It should make some queries to the github API to retrieve a list of pull requests in a certain state and for each one it should indicate to me which people I should nag and provide LLM-generated text using either claude or gemini cli to ask them to provide a review on the pull request in question. It should be config-file-driven, so that the github query is stored in the config file and the choice of LLM tool can be stored in the config file."

## Clarifications

### Session 2025-10-24

- Q: Where should the configuration file be located? → A: User home config directory (`~/.config/nagflow/config.yml` or `~/.nagflow/config.yml`)
- Q: How should GitHub authentication be handled? → A: GitHub CLI credentials (reuse authentication from `gh` CLI tool if available)
- Q: How should users interact with the PR list to generate messages? → A: Automatic iteration (tool automatically prompts for each PR in sequence without explicit selection)
- Q: What should the default PR filter behavior be if not configured? → A: Query all user-authored open PRs (no configuration required; filters are optional to narrow scope)
- Q: How should PRs with no assigned reviewers be handled? → A: Prompt for manual action (ask the user if they want to assign reviewers or skip)
- Q: What level of detail should be shown for PR description/body? → A: Truncated preview (first 200 characters with "..." if longer)
- Q: How should PR size be categorized for display purposes? → A: By lines changed, standard thresholds (Small: ≤300 lines, Medium: ≤1000 lines, Large: >1000 lines)
- Q: How should CI/check status be displayed when showing PR information? → A: Simple indicator (✓ All checks passing, ✗ Some checks failing, ○ Checks pending, - No checks)
- Q: How should the "last activity" timestamp be formatted for display? → A: Both absolute and relative (e.g., "2025-10-24 (3 hours ago)")
- Q: How should PR URLs be formatted for terminal display to enable clicking? → A: OSC 8 hyperlink escape codes (clickable in modern terminals, degrades to plain URL)
- Q: Should the tool query PRs from a specific repository or all user-authored PRs across all repositories? → A: All user-authored PRs (no repository filtering; query all open PRs where the authenticated user is the author)
- Q: Should the tool include draft PRs or only ready-for-review PRs? → A: Configurable (allow user to set draft inclusion in config file with default to exclude drafts)
- Q: How should PRs be sorted when displayed from multiple repositories? → A: By last activity (oldest updated first to prioritize PRs needing attention)
- Q: Should the repository name be displayed for each PR in multi-repo queries? → A: Yes, display repository in "owner/repo" format for each PR
- Q: Should the tool limit or paginate results if there are many PRs? → A: No limit, load all PRs (display performance warning if count exceeds 100)

## User Scenarios & Testing *(mandatory)*

### User Story 1 - View Pending PRs and Reviewers (Priority: P1)

As a developer, I want to see a list of all my open pull requests awaiting review across all GitHub repositories along with which team members need to be reminded, so I can quickly identify where review bottlenecks exist.

**Why this priority**: This is the core value proposition - surfacing PRs that need attention. Without this, the tool provides no value. This story delivers immediate utility even without AI-generated messages.

**Independent Test**: Can be fully tested by running the CLI and verifying that it displays all user-authored open PRs across all repositories along with their assigned reviewers who haven't yet approved.

**Acceptance Scenarios**:

1. **Given** I have authenticated with GitHub CLI, **When** I run the nagflow CLI, **Then** I see a list of all my open PRs across all repositories sorted by last activity (oldest updated first) and the tool begins iterating through them
2. **Given** PRs have assigned reviewers, **When** the tool displays each PR, **Then** it shows which reviewers have not yet provided approval
3. **Given** a PR has multiple reviewers with mixed approval states, **When** the tool displays that PR, **Then** only non-approving reviewers are flagged for nagging
4. **Given** a PR has no assigned reviewers, **When** the tool encounters it during iteration, **Then** it prompts me to either skip to the next PR or take action
5. **Given** there are no PRs matching my query, **When** I run the CLI, **Then** I see a message indicating no pending reviews and the tool exits successfully
6. **Given** I have more than 100 open PRs, **When** I run the CLI, **Then** the tool displays a performance warning but loads all PRs without pagination
7. **Given** the tool displays a PR, **When** the PR has a description, **Then** it shows the first 200 characters with "..." if the description is longer
8. **Given** the tool displays a PR, **When** showing PR information, **Then** it includes repository name in "owner/repo" format, size category (Small/Medium/Large based on lines changed), CI status indicator (✓/✗/○/-), and last activity timestamp in both absolute and relative format
9. **Given** the tool displays a PR URL, **When** running in a modern terminal, **Then** the URL is clickable using OSC 8 hyperlinks; in unsupported terminals it displays as plain text

---

### User Story 2 - Generate AI-Powered Reminder Messages (Priority: P2)

As a developer, I want the tool to generate personalized reminder messages for each reviewer using AI, so I can copy-paste well-crafted review requests without writing them myself.

**Why this priority**: This adds significant value on top of the basic list (P1) by saving time and improving message quality, but the tool is still useful without it.

**Independent Test**: Can be tested by running the tool and letting it iterate through PRs, verifying that it automatically generates contextual reminder messages that include PR details (title, description, link) and reviewer name.

**Acceptance Scenarios**:

1. **Given** the tool is iterating through PRs, **When** it prompts me for a PR with pending reviewers, **Then** it generates reminder text that includes the PR title, description summary, and reviewer's name
2. **Given** I have configured a preferred LLM tool, **When** reminder generation is triggered, **Then** the configured LLM is used to generate the message
3. **Given** the LLM tool is unavailable or fails, **When** reminder generation is attempted, **Then** I receive a clear error message and can choose to skip to the next PR
4. **Given** a generated message is displayed, **When** I review it, **Then** I can proceed to the next PR in the sequence or exit the workflow

---

### User Story 3 - Configure GitHub Queries and LLM Preferences (Priority: P3)

As a developer, I want to configure PR filters and which LLM tool to use via a configuration file, so I can customize the tool's behavior without changing code.

**Why this priority**: Configuration enables filtering flexibility and LLM choice, but the tool can function with minimal defaults. This is valuable for long-term usability.

**Independent Test**: Can be tested by creating/modifying a config file with different PR filter parameters (state, labels, age) and LLM tool choices, then verifying the tool respects these settings.

**Acceptance Scenarios**:

1. **Given** I create a config file with PR query filters (state, labels, age), **When** I run nagflow, **Then** it queries all my PRs matching the specified filters across all repositories
2. **Given** I specify an LLM tool preference in the config, **When** reminder generation occurs, **Then** the specified tool is invoked
3. **Given** no config file exists, **When** I run nagflow, **Then** the tool operates with default behavior (all user-authored open ready-for-review PRs, default LLM if available)
4. **Given** I configure `include_drafts: true`, **When** I run nagflow, **Then** draft PRs are included in the query results along with ready-for-review PRs
5. **Given** my config file has syntax errors, **When** I run nagflow, **Then** I receive a clear error message pointing to the problematic configuration

---

### Edge Cases

- PRs with no assigned reviewers: Tool prompts user to either skip or take action (assign reviewers)
- PRs with no CI checks configured: Display "-" indicator to show no checks rather than error
- Draft PRs: Excluded by default; included only if `include_drafts: true` is configured
- How does the system handle API rate limits from GitHub?
- What happens when a reviewer has been removed from the PR after the query?
- What happens when the configured LLM tool is not installed on the system?
- How does the tool handle network failures when querying GitHub?
- What happens when GitHub CLI (`gh`) is not installed or not authenticated?

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: System MUST present an interactive CLI interface that displays and iterates through pull requests
- **FR-002**: System MUST query GitHub for all open pull requests authored by the authenticated user across all repositories, optionally filtered by user-defined criteria (state, labels, age, draft status) specified in configuration
- **FR-002a**: System MUST exclude draft PRs by default unless explicitly configured to include them via `include_drafts` configuration option
- **FR-002b**: System MUST sort PRs by last activity timestamp in ascending order (oldest updated first) to prioritize PRs that have been waiting longest for review
- **FR-002c**: System MUST load all matching PRs without pagination or hard limits; if PR count exceeds 100, display a performance warning to the user
- **FR-003**: System MUST identify which assigned reviewers have not yet approved each PR
- **FR-003a**: System MUST prompt user for action when encountering a PR with no assigned reviewers (offer to skip or take manual action)
- **FR-004**: System MUST display PR metadata including repository (in "owner/repo" format), title, author, creation date, URL, and description preview (first 200 characters with "..." if truncated)
- **FR-004a**: System MUST display PR size category based on total lines changed (additions + deletions): Small (≤300 lines), Medium (≤1000 lines), Large (>1000 lines)
- **FR-004b**: System MUST display CI/check status using simple indicators: ✓ (all passing), ✗ (some failing), ○ (pending), - (no checks configured)
- **FR-004c**: System MUST display last activity timestamp in both absolute and relative format (e.g., "2025-10-24 (3 hours ago)")
- **FR-004d**: System MUST format PR URLs using OSC 8 hyperlink escape codes to enable clicking in modern terminals (with graceful degradation to plain URLs in unsupported terminals)
- **FR-005**: System MUST automatically iterate through the PR list, prompting for action on each PR in sequence
- **FR-006**: System MUST generate reminder message text by invoking a configured LLM command-line tool
- **FR-007**: System MUST support multiple LLM backends via configuration (initially supporting claude and gemini CLI tools)
- **FR-008**: System MUST read configuration from user home directory (`~/.config/nagflow/config.yml` or `~/.nagflow/config.yml`) specifying optional PR filter criteria (state, labels, age, include_drafts) and LLM tool choice
- **FR-008a**: System MUST allow operation with minimal or no configuration file (all fields optional); if config file is present but has syntax errors, error with helpful message
- **FR-009**: System MUST handle GitHub API authentication by reusing credentials from the GitHub CLI (`gh`) tool
- **FR-010**: System MUST display clear error messages when GitHub API calls fail
- **FR-011**: System MUST display clear error messages when LLM tool invocation fails
- **FR-012**: System MUST allow users to exit the automatic iteration workflow at any time (skip to next PR or quit entirely)
- **FR-013**: System MUST output all data in human-readable text format to stdout
- **FR-014**: System MUST output errors to stderr
- **FR-015**: System MUST support JSON output mode as an alternative to human-readable format

### Key Entities

- **Pull Request**: Represents a GitHub PR with attributes including repository (owner/repo format), number, title, description, author, state, created date, URL, assigned reviewers, lines added, lines deleted, changed files count, CI status rollup, and last updated timestamp. Size category (Small/Medium/Large) is calculated from total lines changed (additions + deletions). CI status is displayed as simple indicator: ✓ (all passing), ✗ (some failing), ○ (pending), - (no checks)
- **Reviewer**: Represents a person assigned to review a PR with attributes including username, approval status, and review state
- **Configuration**: Represents user preferences stored in `~/.config/nagflow/config.yml` or `~/.nagflow/config.yml` with all fields optional: PR filter criteria (state, labels, age, include_drafts with default false) and LLM tool choice
- **Reminder Message**: Represents generated text for nagging a reviewer, including recipient name, PR context, and personalized message content

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Users can identify all PRs needing review attention in under 10 seconds of running the tool
- **SC-002**: Users can generate a personalized reminder message in under 5 seconds after selecting a PR
- **SC-003**: The tool successfully handles up to 100 open user-authored PRs across all repositories without performance degradation; displays warning for counts exceeding 100 but continues to function
- **SC-004**: 90% of users can configure optional filters and LLM preferences without consulting documentation beyond the example config
- **SC-005**: Generated reminder messages include all relevant PR context (title, description, link) 100% of the time
- **SC-006**: The tool operates successfully with both online and offline LLM generation (offline meaning no message generation but list still works)

## Assumptions

- Users have GitHub CLI (`gh`) installed and authenticated
- Users have either claude or gemini CLI tools installed if they want AI-generated messages
- PRs use standard GitHub review request mechanisms (assigned reviewers)
- Users are comfortable with command-line tools and text-based workflows
- Configuration file format will be YAML or JSON (common, human-readable formats)
- GitHub API rate limits are sufficient for typical usage (querying all user-authored PRs periodically, typically <100 open PRs)
- Users will manually send the generated reminder messages via their preferred communication tool (Slack, email, GitHub comments, etc.)
