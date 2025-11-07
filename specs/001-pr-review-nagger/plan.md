# Implementation Plan: PR Review Nagger

**Branch**: `001-pr-review-nagger` | **Date**: 2025-10-24 | **Spec**: [spec.md](./spec.md)
**Input**: Feature specification from `/specs/001-pr-review-nagger/spec.md`

**Note**: This template is filled in by the `/speckit.plan` command. See `.specify/templates/commands/plan.md` for the execution workflow.

## Summary

NagFlow is a CLI tool for managing PR review nagging across all user-authored pull requests in GitHub. The tool queries all open PRs authored by the authenticated user across all repositories (not limited to a single repo), identifies pending reviewers, and generates AI-powered reminder messages using LLM CLI tools (claude or gemini). The scope has been updated from single-repository queries to **all user-authored PRs across all GitHub repositories**, with optional filtering by state, labels, age, and draft status. PRs are displayed sorted by last activity (oldest updated first) to prioritize review bottlenecks.

## Technical Context

**Language/Version**: Go 1.21+ (already in use: Go 1.24.9)
**Primary Dependencies**:
- github.com/spf13/cobra (CLI framework)
- github.com/manifoldco/promptui (interactive prompts)
- gopkg.in/yaml.v3 (YAML config parsing)

**Storage**: N/A (stateless, no persistence required)
**Testing**: Built-in Go testing framework (go test)
**Target Platform**: Linux, macOS, Windows (cross-platform CLI)
**Project Type**: Single project (CLI tool)
**Performance Goals**: Query and display up to 100 PRs in <10 seconds
**Constraints**:
- GitHub API rate limits (5,000 req/hour authenticated)
- LLM CLI tool timeouts (configurable, default 30s)
- Terminal compatibility for OSC 8 hyperlinks

**Scale/Scope**:
- Support 100+ open user-authored PRs across all repositories
- Display performance warning if PR count exceeds 100
- No pagination or hard limits on PR count

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

### Principle I: Test-First Development (TDD) — NON-NEGOTIABLE
**Status**: ✅ PASS

**Evidence**: Implementation plan explicitly requires TDD approach. Tests will be written first for:
- GitHub CLI subprocess integration (querying all user-authored PRs across repos)
- Multi-repository PR data parsing and sorting
- Repository name display formatting
- Draft PR filtering logic
- Performance warning for large PR counts
- All existing components (model methods, services, display logic)

All additions follow red-green-refactor cycle per constitution.

###Principle II: CLI-First Interface
**Status**: ✅ PASS

**Evidence**:
- Tool is exclusively CLI-based (nagflow command)
- Text in/out protocol: stdin for prompts, stdout for output, stderr for errors
- Exit codes follow POSIX (0=success, non-zero=error per FR-014)
- JSON and human-readable text formats supported (FR-013, FR-015)
- No GUI components

### Principle III: Simplicity & YAGNI
**Status**: ✅ PASS

**Evidence**:
- Uses existing GitHub CLI (`gh`) for authentication and API access (no custom auth)
- Minimal dependencies (cobra for CLI, promptui for interaction, yaml.v3 for config)
- No database (stateless, queries fresh data each run)
- Config file is entirely optional (FR-008a)
- Cross-repo query uses standard `gh` search syntax (no custom implementation)

### Principle IV: Text I/O Protocol
**Status**: ✅ PASS

**Evidence**:
- Human-readable text output to stdout (FR-013)
- JSON output mode available (FR-015)
- Errors to stderr (FR-014)
- YAML configuration format (common, text-based)
- Clear I/O contracts documented in contracts/cli-interface.md

### Principle V: Integration Testing
**Status**: ✅ PASS

**Evidence**:
- GitHub CLI integration tests verify cross-repo PR querying
- End-to-end workflow tests validate multi-repo display and iteration
- LLM CLI integration tests (with mocking for offline testing)
- Config file loading and validation tests
- Repository name display and PR sorting integration tests

## Project Structure

### Documentation (this feature)

```text
specs/001-pr-review-nagger/
├── spec.md              # Feature specification (updated with multi-repo scope)
├── plan.md              # This file (/speckit.plan command output)
├── research.md          # Phase 0 output (/speckit.plan command)
├── data-model.md        # Phase 1 output (/speckit.plan command)
├── quickstart.md        # Phase 1 output (/speckit.plan command)
├── contracts/           # Phase 1 output (/speckit.plan command)
│   └── cli-interface.md
└── tasks.md             # Phase 2 output (/speckit.tasks command - NOT created by /speckit.plan)
```

### Source Code (repository root)

```text
src/
├── models/
│   ├── pullrequest.go    # PullRequest entity (add Repository field)
│   ├── review.go         # Review entity
│   ├── config.go         # Configuration entity (remove required repository field)
│   └── message.go        # ReminderMessage entity
├── services/
│   ├── github.go         # GitHub CLI integration (UPDATE: query all user-authored PRs)
│   ├── llm.go            # LLM CLI integration
│   ├── config.go         # Config file loading
│   └── output.go         # Output formatting (UPDATE: display repository name)
├── cli/
│   └── root.go           # CLI commands and workflow
└── lib/
    ├── subprocess.go     # Subprocess execution helper
    ├── validation.go     # Input validation
    └── format.go         # Formatting utilities (OSC 8, timestamps, etc.)

tests/
├── contract/            # CLI contract tests
├── integration/         # End-to-end tests (UPDATE: multi-repo scenarios)
│   ├── config_integration_test.go
│   ├── github_integration_test.go  # UPDATE: test cross-repo queries
│   └── workflow_integration_test.go
└── unit/                # Unit tests for models and services
    ├── config_test.go
    ├── github_test.go   # UPDATE: test repository field parsing
    ├── llm_test.go
    ├── output_test.go   # UPDATE: test repository name display
    ├── pullrequest_test.go
    ├── validation_test.go
    ├── subprocess_test.go
    └── format_test.go
```

**Structure Decision**: Single project structure is appropriate. This is a standalone CLI tool with no frontend/backend separation. All source code lives under `src/` with clear separation by responsibility (models, services, CLI, lib). Tests are organized by type (contract, integration, unit) to support TDD workflow and constitution compliance.

## Complexity Tracking

> **Fill ONLY if Constitution Check has violations that must be justified**

No violations requiring justification. All constitution principles are satisfied.
