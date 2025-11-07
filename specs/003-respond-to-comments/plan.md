# Implementation Plan: My PRs - Comment Response Workflow

**Branch**: `003-respond-to-comments` | **Date**: 2025-11-07 | **Spec**: [spec.md](./spec.md)

## Summary

Feature 003 provides an interactive CLI workflow for PR authors to efficiently process reviewer comments. It presents unprocessed comments from Feature 002's tracking, allows text responses with preview/edit/approve workflow (per Constitution Principle VI), and supports marking comments for code fixes. This is the first user-facing feature that consumes the comment tracking library.

## Technical Context

**Language/Version**: Go 1.24.9 (already in use)
**Primary Dependencies**:
- Feature 002 (Comment Tracking library): `src/lib/comment`
- `github.com/manifoldco/promptui`: Interactive prompts (already in use from Feature 001)
- `github.com/spf13/cobra`: CLI framework (already in use from Feature 001)
- GitHub CLI (`gh`): For posting responses

**Storage**: Extends Feature 002 state files + new "fix pending" tracking file
**Testing**: Go testing with table-driven tests, integration tests with mock gh responses
**Target Platform**: Linux/macOS/Windows CLI
**Project Type**: Single project (CLI command)
**Performance Goals**: Process 20 comments in <10 minutes (30s average per comment)
**Constraints**:
- User approval required before posting (Constitution Principle VI)
- Idempotent: safe to run multiple times, resume sessions
- Graceful handling of GitHub API failures (save drafts)

**Scale/Scope**:
- Support 50+ open PRs
- Handle 100+ comments in single session
- Session state persists across interruptions

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

### I. Test-First Development (TDD) — NON-NEGOTIABLE

✅ **PASS**: Implementation will follow TDD:
- Unit tests for interactive prompt logic
- Unit tests for response posting with approval
- Integration tests with mock gh CLI
- End-to-end test: display → respond → approve → post → mark processed

### II. CLI-First Interface

✅ **PASS**:
- Primary interface: `nagflow respond` command
- Text input/output: stdin for responses, stdout for display
- JSON output mode: `--json` flag for scripting
- Exit codes: 0=success, 1=error, 2=no comments to process

### III. Simplicity & YAGNI

✅ **PASS**:
- Reuses Feature 002 library (no duplication)
- Simple YAML file for "fix pending" list
- Standard promptui for interactive prompts (already used in Feature 001)
- No AI-generated responses (that's Feature 006)

### IV. Text I/O Protocol

✅ **PASS**:
- Comments displayed as markdown text
- Responses typed as plain text
- Preview shows formatted response before posting
- YAML "fix pending" file (human-readable)

### V. Integration Testing

✅ **PASS**:
- Contract test: Feature 002 library integration
- Integration test: Full workflow with mocked gh CLI
- End-to-end test: display comments → respond → verify posted

### VI. User Approval Required — NON-NEGOTIABLE

✅ **PASS** (FR-005 explicitly requires approval):
- FR-004: User types and edits response
- FR-005: Display preview and require explicit approval before posting
- FR-006: Post only after approval
- User can cancel at any step

**Gate Status**: ✅ ALL GATES PASS - Proceed to Phase 0

## Project Structure

### Documentation (this feature)

```text
specs/003-respond-to-comments/
├── plan.md              # This file
├── research.md          # Phase 0 output
├── data-model.md        # Phase 1 output
├── quickstart.md        # Phase 1 output
└── tasks.md             # Phase 2 output (/speckit.tasks command)
```

### Source Code (repository root)

```text
src/
├── cli/
│   └── respond.go           # NEW: `nagflow respond` command
├── models/
│   └── fix_pending.go       # NEW: FixPendingList entity
├── services/
│   └── response_workflow.go # NEW: Interactive response logic
└── storage/
    └── fix_pending_store.go # NEW: YAML persistence for fix pending list

tests/
├── unit/
│   ├── response_workflow_test.go    # NEW: Unit tests for workflow
│   └── fix_pending_store_test.go    # NEW: Unit tests for storage
└── integration/
    └── respond_command_integration_test.go  # NEW: End-to-end CLI test
```

**Structure Decision**: Extends existing single-project structure. Feature 003 adds:
- `src/cli/respond.go` for the `nagflow respond` command
- `src/models/fix_pending.go` for the "fix pending" list entity
- `src/services/response_workflow.go` for interactive workflow logic
- `src/storage/fix_pending_store.go` for persisting fix pending list

Reuses:
- Feature 002: `src/lib/comment` for comment tracking
- Feature 001: `github.com/manifoldco/promptui` for interactive prompts
- Feature 001: `src/services/github.go` patterns for gh CLI integration

## Complexity Tracking

No constitution violations requiring justification.
