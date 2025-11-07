# Tasks: PR Review Nagger - Cross-Repository Scope & Enhanced Display

**Input**: Design documents from `/specs/001-pr-review-nagger/`
**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/

**Organization**: Tasks organized by user story following TDD approach per constitution. This task list updates the existing MVP implementation to support cross-repository queries and enhanced PR display.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- **[US1]**: User Story 1 - View Pending PRs and Reviewers
- **[US2]**: User Story 2 - Generate AI-Powered Reminder Messages
- **[US3]**: User Story 3 - Configure GitHub Queries and LLM Preferences
- Include exact file paths in descriptions

## Path Conventions

Single project structure (already established):
- Source: `src/models/`, `src/services/`, `src/cli/`, `src/lib/`
- Tests: `tests/unit/`, `tests/integration/`, `tests/contract/`

---

## Phase 1: Cross-Repository Query Migration (Priority: P0 - Blocking)

**Goal**: Update existing MVP from single-repository (`gh pr list --repo`) to cross-repository queries (`gh search prs --author @me`). This is a breaking change that affects all user stories.

**Context**: Existing MVP uses `gh pr list` with repository from config. New scope queries all user-authored PRs across all repos using `gh search prs`.

**Independent Test**: Run `go test ./tests/integration/github_integration_test.go` and verify cross-repo PR query returns results from multiple repositories with Repository field populated.

### Tests for Cross-Repository Query (TDD - Write First, Ensure FAIL) 🔴

**Test Category**: Unit Tests for GitHub Service

- [ ] T001 [P] Update unit test in `tests/unit/github_test.go` - test `QueryAllUserPRs()` method validates `gh search prs` command construction with `--author @me` flag
- [ ] T002 [P] Update unit test in `tests/unit/github_test.go` - test JSON parsing extracts `repository.nameWithOwner` field correctly
- [ ] T003 [P] Write unit test in `tests/unit/github_test.go` - test PR sorting by UpdatedAt ascending (oldest first)
- [ ] T004 [P] Write unit test in `tests/unit/github_test.go` - test draft PR filtering when `IncludeDrafts=false` (default)
- [ ] T005 [P] Write unit test in `tests/unit/github_test.go` - test draft PRs included when `IncludeDrafts=true`
- [ ] T006 [P] Write unit test in `tests/unit/github_test.go` - test performance warning triggered when PR count > 100

**Test Category**: Integration Tests for Cross-Repo Query

- [ ] T007 Update integration test in `tests/integration/github_integration_test.go` - test end-to-end `gh search prs --author @me` subprocess execution and JSON parsing
- [ ] T008 Write integration test in `tests/integration/github_integration_test.go` - test cross-repo query returns PRs from multiple repositories

**Checkpoint**: All tests written and FAILING (red phase). Verify with `go test ./tests/unit/github_test.go ./tests/integration/github_integration_test.go` 🔴

---

### Implementation for Cross-Repository Query (Make Tests PASS) 🟢

**Implementation Category**: Data Model Updates

- [ ] T009 Update `PullRequest` struct in `src/models/pullrequest.go` - add `Repository string` field with json tag `repository`
- [ ] T010 [P] Update `PullRequest` struct in `src/models/pullrequest.go` - add `IsDraft bool` field with json tag `is_draft`

**Implementation Category**: Configuration Updates

- [ ] T011 Update `GitHubConfig` struct in `src/models/config.go` - remove `Repository` field (no longer needed)
- [ ] T012 [P] Update `QueryConfig` struct in `src/models/config.go` - add `IncludeDrafts bool` field with yaml tag `include_drafts` and default false

**Implementation Category**: GitHub Service Refactoring

- [ ] T013 Rename `QueryPRs()` to `QueryAllUserPRs()` in `src/services/github.go` - update method signature to remove repository parameter
- [ ] T014 Update `QueryAllUserPRs()` in `src/services/github.go` - change subprocess command from `gh pr list --repo` to `gh search prs --author @me --state open`
- [ ] T015 Update `QueryAllUserPRs()` in `src/services/github.go` - extend `--json` fields to include: `repository,number,title,body,author,url,state,createdAt,updatedAt,additions,deletions,files,statusCheckRollup,isDraft,reviewRequests,reviews`
- [ ] T016 Update `QueryAllUserPRs()` in `src/services/github.go` - parse `repository.nameWithOwner` from JSON response into `Repository` field
- [ ] T017 Update `QueryAllUserPRs()` in `src/services/github.go` - implement application-level sorting by `UpdatedAt` ascending (oldest first)
- [ ] T018 Update `QueryAllUserPRs()` in `src/services/github.go` - implement draft PR filtering based on `IncludeDrafts` config
- [ ] T019 Update `QueryAllUserPRs()` in `src/services/github.go` - add performance warning to stderr if PR count > 100

**Implementation Category**: CLI Integration

- [ ] T020 Update `main()` or root command in `src/cli/root.go` - remove repository validation (no longer required)
- [ ] T021 Update config loading in `src/services/config.go` - make all config fields optional, apply defaults

**Checkpoint**: Run `go test ./tests/unit/github_test.go ./tests/integration/github_integration_test.go` - all tests should PASS 🟢

---

## Phase 2: Enhanced PR Summary Display for User Story 1 (Priority: P1)

**Goal**: Enhance the interactive PR display with repository name, description preview, size categorization, CI status indicators, last activity timestamps, and clickable terminal URLs.

**Context**: User Story 1 MVP is already implemented with basic PR listing. This phase adds enhancement features per acceptance scenarios 6-9 from the updated spec.

**Independent Test**: Run nagflow CLI and verify that displayed PRs show:
- Repository name in "owner/repo" format
- Description preview (first 200 chars with "...")
- Size category (Small/Medium/Large)
- CI status indicators (✓/✗/○/-)
- Last activity timestamp (absolute + relative)
- Clickable URLs in supported terminals

### Tests for Enhanced Display (TDD - Write First, Ensure FAIL) 🔴

**Test Category**: Unit Tests for Model Helper Methods

- [ ] T022 [P] [US1] Write unit test for `GetSizeCategory()` method in `tests/unit/pullrequest_test.go` - test Small/Medium/Large thresholds (≤300, ≤1000, >1000 lines)
- [ ] T023 [P] [US1] Write unit test for `GetCIStatus()` method in `tests/unit/pullrequest_test.go` - test SUCCESS/FAILURE/PENDING/null mapping to indicators
- [ ] T024 [P] [US1] Write unit test for `GetTimeSinceUpdate()` method in `tests/unit/pullrequest_test.go` - test absolute and relative time formatting

**Test Category**: Unit Tests for Formatting Library

- [ ] T025 [P] [US1] Write unit test for `FormatHyperlink()` function in `tests/unit/format_test.go` - test OSC 8 escape code generation
- [ ] T026 [P] [US1] Write unit test for `FormatTimestamp()` function in `tests/unit/format_test.go` - test combined absolute/relative format
- [ ] T027 [P] [US1] Write unit test for `HumanizeTime()` function in `tests/unit/format_test.go` - test minute/hour/day formatting
- [ ] T028 [P] [US1] Write unit test for `TruncateString()` function in `tests/unit/format_test.go` - test 200 char truncation with "..."

**Test Category**: Unit Tests for Display Logic

- [ ] T029 [P] [US1] Write unit test for `DisplayPRSummary()` in `tests/unit/output_test.go` - test text format with all enhanced fields including repository name
- [ ] T030 [P] [US1] Write unit test for `DisplayPRSummary()` in `tests/unit/output_test.go` - test JSON format includes new fields (repository, additions, deletions, changedFiles, statusCheckRollup, updatedAt, isDraft)

**Test Category**: Integration Tests

- [ ] T031 [US1] Write integration test in `tests/integration/workflow_integration_test.go` - test end-to-end enhanced PR display in interactive workflow with repository names

**Checkpoint**: All tests written and FAILING (red phase). Verify with `go test ./tests/...` 🔴

---

### Implementation for Enhanced Display (Make Tests PASS) 🟢

**Implementation Category**: Data Model Extensions (Already partially done in Phase 1, complete here)

- [ ] T032 [US1] Verify `PullRequest` struct in `src/models/pullrequest.go` has all required fields: `Repository`, `UpdatedAt`, `Additions`, `Deletions`, `ChangedFiles`, `StatusCheckRollup`, `IsDraft`
- [ ] T033 [P] [US1] Implement `GetSizeCategory()` method in `src/models/pullrequest.go` - return "Small"/"Medium"/"Large" based on additions+deletions
- [ ] T034 [P] [US1] Implement `GetCIStatus()` method in `src/models/pullrequest.go` - map StatusCheckRollup to indicators (✓/✗/○/-)
- [ ] T035 [P] [US1] Implement `GetTimeSinceUpdate()` method in `src/models/pullrequest.go` - return "YYYY-MM-DD (X time ago)" format

**Implementation Category**: Formatting Library

- [ ] T036 Create new file `src/lib/format.go` with package declaration and imports
- [ ] T037 [P] [US1] Implement `FormatHyperlink(url, text string) string` in `src/lib/format.go` - generate OSC 8 escape codes
- [ ] T038 [P] [US1] Implement `FormatTimestamp(t time.Time) string` in `src/lib/format.go` - combine absolute and relative time
- [ ] T039 [P] [US1] Implement `HumanizeTime(d time.Duration) string` in `src/lib/format.go` - convert duration to "X minutes/hours/days ago"
- [ ] T040 [P] [US1] Implement `TruncateString(s string, maxLen int) string` in `src/lib/format.go` - truncate with "..." if longer

**Implementation Category**: Output Service Enhancement

- [ ] T041 [US1] Implement `DisplayPRSummary(pr *models.PullRequest)` method in `src/services/output.go` - display repository name, description preview, size, CI status, last activity, clickable URL for text format
- [ ] T042 [US1] Update `DisplayPullRequests()` in `src/services/output.go` - ensure JSON output includes all new PR fields

**Implementation Category**: CLI Integration

- [ ] T043 [US1] Update `interactiveWorkflow()` in `src/cli/root.go` - call `DisplayPRSummary(pr)` before action prompt for each PR

**Checkpoint**: Run `go test ./tests/...` - all tests should PASS 🟢

---

### Verification & Polish for Phase 1 & 2

- [ ] T044 [P] Run `go build -o nagflow` - verify project builds without errors
- [ ] T045 Run full test suite `go test ./... -v` - verify all tests pass including existing MVP tests
- [ ] T046 Manual integration test - run `./nagflow` with test config and verify cross-repo PR query displays PRs from multiple repositories
- [ ] T047 [P] Manual integration test - run `./nagflow` without config file and verify it queries all user PRs with defaults
- [ ] T048 [P] Manual integration test - run `./nagflow --output json` and verify JSON includes repository and all new fields
- [ ] T049 [P] Manual integration test - verify enhanced PR display shows repository names, descriptions, size, CI status, timestamps
- [ ] T050 [P] Manual integration test - verify clickable URLs work in iTerm2/GNOME Terminal/Windows Terminal
- [ ] T051 [P] Manual integration test - verify graceful degradation - URLs display as plain text in terminals without OSC 8 support
- [ ] T052 [P] Manual integration test - verify PRs sorted by last activity (oldest first)
- [ ] T053 [P] Manual integration test - verify draft PRs excluded by default
- [ ] T054 [P] Manual integration test - verify performance warning displayed when PR count > 100

**Final Checkpoint**: Cross-repository scope + Enhanced User Story 1 complete, all tests pass, features work in real environment ✅

---

## Phase 3: User Story 2 - Generate AI-Powered Reminder Messages (Priority: P2)

**Goal**: Enable LLM-generated personalized reminder messages for reviewers using claude or gemini CLI tools.

**Context**: User Story 2 was part of original MVP. Verify it still works with cross-repo changes (repository field should be included in message context).

**Independent Test**: Run nagflow and verify that reminder messages are generated with PR context including repository name.

### Verification Tasks for User Story 2

- [ ] T055 [P] [US2] Update tests in `tests/unit/llm_test.go` - verify LLM prompt includes repository field in PR context
- [ ] T056 [US2] Update `GenerateReminder()` in `src/services/llm.go` - ensure prompt template includes repository name
- [ ] T057 [US2] Run integration test `tests/integration/workflow_integration_test.go` - verify end-to-end message generation includes repository context
- [ ] T058 [P] [US2] Manual test - run `./nagflow` and verify generated messages reference correct repository

**Checkpoint**: User Story 2 works with cross-repo scope ✅

---

## Phase 4: User Story 3 - Configure GitHub Queries and LLM Preferences (Priority: P3)

**Goal**: Support optional configuration file with PR filters (labels, age, include_drafts) and LLM preferences. All fields optional.

**Context**: Configuration was updated in Phase 1 to remove required repository field. This phase verifies and documents the new config schema.

**Independent Test**: Create config files with different filter combinations and verify tool respects settings.

### Verification Tasks for User Story 3

- [ ] T059 [P] [US3] Update tests in `tests/unit/config_test.go` - test config loading with no file (uses defaults)
- [ ] T060 [P] [US3] Update tests in `tests/unit/config_test.go` - test config with only `include_drafts: true` field
- [ ] T061 [P] [US3] Update tests in `tests/unit/config_test.go` - test config with labels filter
- [ ] T062 [P] [US3] Update tests in `tests/unit/config_test.go` - test config with age_days filter
- [ ] T063 [US3] Update `Load()` in `src/services/config.go` - ensure validation allows empty/missing config file
- [ ] T064 [US3] Update `Load()` in `src/services/config.go` - apply defaults: state="open", include_drafts=false
- [ ] T065 [P] [US3] Manual test - run `./nagflow` with config containing `include_drafts: true` and verify draft PRs included
- [ ] T066 [P] [US3] Manual test - run `./nagflow` with config containing `labels: ["needs-review"]` and verify filtering works

**Checkpoint**: User Story 3 config flexibility works with cross-repo scope ✅

---

## Phase 5: Polish & Cross-Cutting Concerns

**Goal**: Final polish, documentation updates, error handling improvements.

### Documentation Updates

- [ ] T067 [P] Update README.md - document cross-repository query scope (queries all user PRs by default)
- [ ] T068 [P] Update README.md - document new config schema (all fields optional, repository field removed)
- [ ] T069 [P] Update README.md - add example showing multi-repo output with repository names

### Error Handling & Edge Cases

- [ ] T070 [P] Update error messages in `src/services/github.go` - clarify that tool queries all user PRs (not single repo)
- [ ] T071 [P] Add validation in `src/models/pullrequest.go` - ensure Repository field not empty
- [ ] T072 [P] Update help text in `src/cli/root.go` - document that repository config is no longer needed

### Performance & Observability

- [ ] T073 [P] Add logging in `src/services/github.go` - log PR count and repository count statistics
- [ ] T074 [P] Add metrics collection in `src/services/github.go` - track query time for large PR counts

### Final Validation

- [ ] T075 Run linters - `go fmt ./...` and `go vet ./...` - ensure code style compliance
- [ ] T076 Run full test suite with coverage - `go test ./... -cover` - verify >80% coverage per constitution
- [ ] T077 Manual end-to-end test - run full workflow with real GitHub account having PRs in multiple repos
- [ ] T078 [P] Manual test - verify graceful handling when user has 0 open PRs
- [ ] T079 [P] Manual test - verify error handling when `gh` CLI not authenticated

**Final Checkpoint**: All polish tasks complete, project ready for use ✅

---

## Implementation Strategy

**Approach**: Test-Driven Development (TDD) - Red-Green-Refactor

1. **Phase 1 (Blocking)**: Cross-repository query migration (T001-T021)
   - Red Phase: Write tests for new `gh search prs` integration
   - Green Phase: Refactor GitHub service to use cross-repo queries
   - **MUST COMPLETE** before Phases 2-4 (breaking change)

2. **Phase 2 (P1)**: Enhanced PR display (T022-T054)
   - Red Phase: Write tests for display enhancements
   - Green Phase: Implement formatting and display improvements
   - Can run in parallel with Phase 2 tasks marked [P]

3. **Phases 3-4 (P2-P3)**: Verify existing features work with new scope (T055-T066)
   - Update existing tests for cross-repo context
   - Minimal implementation changes needed

4. **Phase 5**: Polish and finalize (T067-T079)

**Parallel Execution Opportunities**:
- Phase 1 tests T001-T006 can run in parallel (different test methods)
- Phase 1 implementation T010, T012 can run in parallel (different files)
- Phase 2 tests T022-T030 (excluding T031) can run in parallel
- Phase 2 implementation T033-T035, T037-T040 can run in parallel
- Phase 5 tasks T067-T074, T078-T079 can run in parallel

**Dependencies**:
- T009-T021 depend on T001-T008 (tests must fail first)
- T022-T031 depend on T009-T021 (need data model changes)
- T032-T043 depend on T022-T031 (tests must fail first)
- T055-T058 depend on T020 (need cross-repo query working)
- T059-T066 depend on T011-T012 (need config schema updated)
- T067-T079 depend on all previous phases

**MVP Scope**: Phases 1-2 (T001-T054) represent the core enhancement to existing MVP
- Cross-repository query migration (Phase 1) - BREAKING CHANGE
- Enhanced PR display (Phase 2) - USER-FACING IMPROVEMENT

**Incremental Delivery**:
- Milestone 1: Phase 1 complete - cross-repo queries working
- Milestone 2: Phase 2 complete - enhanced display with repository names
- Milestone 3: Phases 3-4 complete - config and LLM verified
- Milestone 4: Phase 5 complete - polish and documentation

---

## Task Summary

**Total Tasks**: 79
**Phase 1 (Blocking)**: 21 tasks (T001-T021)
**Phase 2 (P1 Enhancement)**: 33 tasks (T022-T054)
**Phase 3 (P2 Verification)**: 4 tasks (T055-T058)
**Phase 4 (P3 Verification)**: 8 tasks (T059-T066)
**Phase 5 (Polish)**: 13 tasks (T067-T079)

**Parallel Opportunities**: 44 tasks marked [P] can run in parallel within their phase

**Estimated Effort**:
- Phase 1 (Cross-repo migration): ~4-6 hours
- Phase 2 (Enhanced display): ~6-8 hours
- Phases 3-4 (Verification): ~2-3 hours
- Phase 5 (Polish): ~2-3 hours
- **Total**: ~14-20 hours

**Constitution Compliance**:
- ✅ Test-First Development: All implementation follows TDD (tests written before code)
- ✅ CLI-First Interface: All features accessible via terminal
- ✅ Simplicity & YAGNI: Minimal dependencies, uses existing `gh` CLI
- ✅ Text I/O Protocol: All output text-based (text and JSON formats)
- ✅ Integration Testing: End-to-end workflow tests in each phase
