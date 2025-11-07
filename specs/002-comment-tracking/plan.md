# Implementation Plan: PR Comment Detection & Tracking

**Branch**: `002-comment-tracking` | **Date**: 2025-11-07 | **Spec**: [spec.md](./spec.md)
**Input**: Feature specification from `/specs/002-comment-tracking/spec.md`

**Note**: This template is filled in by the `/speckit.plan` command. See `.specify/templates/commands/plan.md` for the execution workflow.

## Summary

Feature 002 provides foundational comment tracking capabilities for all downstream features (003-007). It detects new comments on the user's PRs and PRs where they are a reviewer, tracks processing state, and persists timestamps to identify unprocessed comments across runs. This is a pure data layer feature with no user-facing CLI commands - it provides libraries and APIs used by other features.

## Technical Context

**Language/Version**: Go 1.24.9 (already in use)
**Primary Dependencies**:
- GitHub CLI (`gh`) for PR/comment queries
- `gopkg.in/yaml.v3` for state file serialization
- Standard library: encoding/json, time, os, path/filepath

**Storage**: YAML state files in `~/.config/nagflow/comment-state/` (one file per PR)
**Testing**: Go testing (`go test`), table-driven tests for comment detection logic
**Target Platform**: Linux/macOS/Windows CLI (same as Feature 001)
**Project Type**: Single project (CLI tool with library components)
**Performance Goals**: Process 100 PRs with 1000 total comments in <5 seconds
**Constraints**:
- Stateless operation (no background processes)
- Idempotent: safe to run multiple times
- Minimal GitHub API calls (use `gh` caching)

**Scale/Scope**:
- Support 50+ open PRs per user
- Track 10,000+ comments across all PRs
- Handle cross-repository PR tracking

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

### I. Test-First Development (TDD) — NON-NEGOTIABLE

✅ **PASS**: Implementation will follow TDD:
- Unit tests for comment detection logic (write first)
- Unit tests for state persistence (write first)
- Integration tests with mock `gh` responses (write first)
- Contract tests for library API used by Features 003-007

### II. CLI-First Interface

✅ **PASS**: Library-only feature, but:
- All functions callable from CLI via Features 003-007
- Text I/O: YAML state files (human-readable)
- Exit codes follow POSIX conventions when called
- No GUI dependencies

### III. Simplicity & YAGNI

✅ **PASS**:
- Simple YAML file storage (no database)
- Standard library for most operations
- Minimal external dependencies (only `gh` CLI)
- No premature optimization (linear scan acceptable for 50 PRs)

### IV. Text I/O Protocol

✅ **PASS**:
- YAML state files (human-readable, inspectable)
- `gh` JSON output parsed to structs
- Structured logging to stderr
- Clear file format versioning

### V. Integration Testing

✅ **PASS**:
- Contract tests for public API used by Features 003-007
- Integration tests with `gh` CLI (mocked responses)
- End-to-end test: detect → persist → reload → verify state

### VI. User Approval Required — NON-NEGOTIABLE

✅ **PASS**: Feature 002 is read-only (detection and tracking only). No external communication, so approval not applicable.

**Gate Status**: ✅ ALL GATES PASS - Proceed to Phase 0

## Project Structure

### Documentation (this feature)

```text
specs/002-comment-tracking/
├── plan.md              # This file (/speckit.plan command output)
├── research.md          # Phase 0 output (/speckit.plan command)
├── data-model.md        # Phase 1 output (/speckit.plan command)
├── quickstart.md        # Phase 1 output (/speckit.plan command)
├── contracts/           # Phase 1 output (/speckit.plan command)
│   └── comment-tracker-api.go  # Library API contract
└── tasks.md             # Phase 2 output (/speckit.tasks command - NOT created by /speckit.plan)
```

### Source Code (repository root)

```text
src/
├── models/
│   ├── comment.go           # Comment, PRActivityState entities
│   └── comment_state.go     # CommentStateStore interface
├── services/
│   ├── github_client.go     # Wrapper for `gh` CLI calls (from Feature 001)
│   └── comment_tracker.go   # NEW: Comment detection and tracking logic
├── storage/
│   └── yaml_store.go        # NEW: YAML-based CommentStateStore implementation
└── lib/
    └── comment/
        └── tracker.go       # NEW: Public API for Features 003-007

tests/
├── contract/
│   └── comment_tracker_contract_test.go  # NEW: API contract tests
├── integration/
│   └── comment_tracking_integration_test.go  # NEW: Integration with gh CLI
└── unit/
    ├── comment_tracker_test.go  # NEW: Comment detection logic tests
    └── yaml_store_test.go       # NEW: State persistence tests
```

**Structure Decision**: Using existing single-project structure from Feature 001. Feature 002 adds:
- `src/models/comment.go` and `src/models/comment_state.go` for data entities
- `src/services/comment_tracker.go` for core tracking logic
- `src/storage/yaml_store.go` for state persistence
- `src/lib/comment/tracker.go` as public API for downstream features

Reuses existing `src/services/github_client.go` from Feature 001 for `gh` CLI integration.

## Complexity Tracking

No constitution violations requiring justification.
