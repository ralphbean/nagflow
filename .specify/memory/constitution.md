<!--
═══════════════════════════════════════════════════════════════════════════════
SYNC IMPACT REPORT
═══════════════════════════════════════════════════════════════════════════════
Version Change: [NEW] → 1.0.0
Change Type: MAJOR (initial ratification)

Modified Principles:
- [NEW] I. Test-First Development (TDD)
- [NEW] II. CLI-First Interface
- [NEW] III. Simplicity & YAGNI
- [NEW] IV. Text I/O Protocol
- [NEW] V. Integration Testing

Added Sections:
- Core Principles (5 principles)
- Quality Standards
- Development Workflow
- Governance

Templates Requiring Updates:
✅ plan-template.md - Constitution Check section validated
✅ spec-template.md - Requirements alignment validated
✅ tasks-template.md - Task categorization validated
✅ checklist-template.md - Quality gates validated

Follow-up TODOs: None

Generated: 2025-10-24
═══════════════════════════════════════════════════════════════════════════════
-->

# NagFlow Constitution

## Core Principles

### I. Test-First Development (TDD) — NON-NEGOTIABLE

All code changes MUST follow test-driven development:

- Tests are written BEFORE implementation
- Tests MUST fail initially (red phase)
- Implementation makes tests pass (green phase)
- Refactoring follows passing tests
- No code committed without corresponding tests

**Rationale**: TDD ensures code correctness, prevents regressions, and serves as living documentation. The discipline of writing tests first forces clear thinking about requirements and interface design before implementation details.

### II. CLI-First Interface

Every feature MUST be accessible via command-line interface:

- Text in/out protocol: stdin/arguments → stdout, errors → stderr
- Support both JSON and human-readable formats
- Exit codes follow POSIX conventions (0=success, non-zero=error)
- Commands are composable via pipes and shell redirection
- No GUI-only features

**Rationale**: CLI interfaces enable automation, scripting, and integration with existing Unix toolchains. This aligns with NagFlow's purpose as workflow automation tooling and ensures features are programmatically accessible.

### III. Simplicity & YAGNI

Implementation MUST prioritize simplicity over premature optimization:

- Start with the simplest solution that works
- YAGNI (You Aren't Gonna Need It) — avoid speculative features
- Complexity requires explicit justification in design documents
- Prefer standard library over external dependencies
- Remove unused code aggressively

**Rationale**: Simple code is easier to understand, maintain, and debug. Premature complexity creates technical debt and increases maintenance burden. Simplicity enables faster iteration and reduces cognitive load.

### IV. Text I/O Protocol

All components MUST use text-based input/output:

- Human-readable formats preferred (plain text, JSON, YAML)
- Structured logging to stderr for debugging
- No binary-only protocols without text alternatives
- Format versioning for backward compatibility
- Clear documentation of I/O contracts

**Rationale**: Text I/O ensures debuggability, transparency, and composability. Users can inspect data flows, debug issues with standard tools (grep, jq, etc.), and understand system behavior without specialized tools.

### V. Integration Testing

Features requiring cross-component interaction MUST have integration tests:

- New library contract tests for public interfaces
- Contract change tests when modifying existing APIs
- Inter-service communication tests for distributed components
- Shared schema validation tests
- End-to-end workflow tests for critical paths

**Rationale**: Unit tests alone cannot catch integration issues. Integration tests validate that components work together correctly and catch contract violations, ensuring system-level correctness.

## Quality Standards

### Testing Requirements

- Minimum 80% code coverage for new features
- All public APIs MUST have contract tests
- Critical workflows MUST have end-to-end tests
- Test failures block merges (no exceptions)
- Flaky tests treated as bugs and fixed immediately

### Code Review

- All changes require peer review before merge
- Reviewers MUST verify constitution compliance
- At least one approval required from project maintainer
- CI/CD gates MUST pass (tests, linting, formatting)
- Breaking changes require migration plan documentation

### Documentation

- Public APIs MUST be documented (docstrings, examples)
- Breaking changes MUST update CHANGELOG
- New features MUST include quickstart documentation
- Complex algorithms MUST include inline rationale comments
- Architecture decisions recorded in ADRs (Architecture Decision Records)

## Development Workflow

### Branching Strategy

- Feature branches named: `###-feature-name`
- Branch from main for new work
- Merge to main only after review approval
- No direct commits to main
- Delete feature branches after merge

### Commit Standards

- Commits MUST be signed with GPG (`-S` flag)
- Commits MUST include sign-off (`-s` flag) per user configuration
- Conventional Commits format: `type(scope): description`
- Types: feat, fix, docs, refactor, test, chore
- Each commit represents atomic, buildable change

### Pre-Merge Gates

1. All tests pass locally and in CI
2. Linters pass (no style violations)
3. Code review approved
4. Documentation updated
5. CHANGELOG updated for user-facing changes

## Governance

### Amendment Procedure

1. Propose amendment via pull request to constitution.md
2. Include rationale and impact analysis
3. Update dependent templates (plan, spec, tasks, checklist)
4. Increment version per semantic versioning rules:
   - MAJOR: Backward incompatible governance changes
   - MINOR: New principles or material expansions
   - PATCH: Clarifications, wording fixes
5. Require majority maintainer approval
6. Document migration plan for existing code

### Compliance Review

- All pull requests MUST verify compliance with constitution
- Quarterly audits to identify drift from principles
- Complexity violations require explicit justification
- Constitution supersedes all other practices and guidelines
- Violations result in PR rejection or required remediation

### Version Control

- Constitution is versioned using semantic versioning
- Changes tracked in git with clear commit messages
- Breaking changes require communication to all contributors
- Ratification and amendment dates maintained in metadata

**Version**: 1.0.0 | **Ratified**: 2025-10-24 | **Last Amended**: 2025-10-24
