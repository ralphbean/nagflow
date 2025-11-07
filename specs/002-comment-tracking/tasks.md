# Tasks: PR Comment Detection & Tracking

**Input**: Design documents from `/specs/002-comment-tracking/`
**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/

**Tests**: Included (TDD approach per constitution requirement)

**Organization**: Tasks are grouped by user story to enable independent implementation and testing of each story.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- **[Story]**: Which user story this task belongs to (e.g., US1, US2, US3, US4)
- Include exact file paths in descriptions

## Path Conventions

Single project structure (from plan.md):
- `src/` - source code
- `tests/` - all tests

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Project initialization and basic structure

- [ ] T001 Add gopkg.in/yaml.v3 dependency to go.mod
- [ ] T002 [P] Create src/models/ directory structure
- [ ] T003 [P] Create src/storage/ directory structure
- [ ] T004 [P] Create src/lib/comment/ directory structure
- [ ] T005 [P] Create tests/unit/ directory structure
- [ ] T006 [P] Create tests/contract/ directory structure
- [ ] T007 [P] Create tests/integration/ directory structure

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Core data structures and interfaces that ALL user stories depend on

**⚠️ CRITICAL**: No user story work can begin until this phase is complete

- [ ] T008 Create Comment and Author structs in src/models/comment.go
- [ ] T009 Create PRActivityState struct in src/models/comment_state.go
- [ ] T010 Define CommentStateStore interface in src/models/comment_state.go
- [ ] T011 Implement YAMLStore in src/storage/yaml_store.go (implements CommentStateStore)
- [ ] T012 Add helper functions for safe repository name conversion in src/storage/yaml_store.go

**Checkpoint**: Foundation ready - user story implementation can now begin in parallel

---

## Phase 3: User Story 1 - Detect New Comments on My PRs (Priority: P1) 🎯 MVP

**Goal**: Detect unprocessed comments on PRs authored by the user

**Independent Test**: Create test PR with comments, verify detection returns all unprocessed comments

### Tests for User Story 1 (TDD - Write First)

> **NOTE: Write these tests FIRST, ensure they FAIL before implementation**

- [ ] T013 [P] [US1] Write unit test for GetMyPRs() in tests/unit/github_client_test.go
- [ ] T014 [P] [US1] Write unit test for GetPRComments() in tests/unit/github_client_test.go
- [ ] T015 [P] [US1] Write unit test for IsUnprocessed() in tests/unit/comment_state_test.go
- [ ] T016 [P] [US1] Write integration test for detecting new comments on author's PRs in tests/integration/comment_tracking_integration_test.go

### Implementation for User Story 1

- [ ] T017 [P] [US1] Implement GetMyPRs() in src/services/github_client.go (queries gh pr list --author @me)
- [ ] T018 [P] [US1] Implement GetPRComments() in src/services/github_client.go (queries gh pr view --json comments)
- [ ] T019 [US1] Implement PRActivityState.IsUnprocessed() method in src/models/comment_state.go
- [ ] T020 [US1] Implement CommentTracker.GetUnprocessedComments() in src/services/comment_tracker.go
- [ ] T021 [US1] Verify all User Story 1 tests pass

**Checkpoint**: At this point, detecting comments on author's PRs should be fully functional and testable independently

---

## Phase 4: User Story 2 - Detect My Comments on Review PRs (Priority: P1)

**Goal**: Detect unprocessed comments on PRs where user is a reviewer

**Independent Test**: Create test PR where user is reviewer, verify detection returns unresponded comments

### Tests for User Story 2 (TDD - Write First)

- [ ] T022 [P] [US2] Write unit test for GetReviewRequestedPRs() in tests/unit/github_client_test.go
- [ ] T023 [P] [US2] Write integration test for detecting comments on review PRs in tests/integration/comment_tracking_integration_test.go

### Implementation for User Story 2

- [ ] T024 [US2] Implement GetReviewRequestedPRs() in src/services/github_client.go (queries gh search prs --review-requested @me)
- [ ] T025 [US2] Implement CommentTracker.GetUnprocessedCommentsForUser() in src/services/comment_tracker.go (combines author + reviewer PRs)
- [ ] T026 [US2] Verify all User Story 2 tests pass

**Checkpoint**: At this point, both User Stories 1 AND 2 should work independently

---

## Phase 5: User Story 3 - Mark Comments as Processed (Priority: P2)

**Goal**: Allow marking comments as processed to prevent re-detection

**Independent Test**: Mark comment as processed, verify it doesn't appear in subsequent unprocessed list

### Tests for User Story 3 (TDD - Write First)

- [ ] T027 [P] [US3] Write unit test for YAMLStore.Save() in tests/unit/yaml_store_test.go
- [ ] T028 [P] [US3] Write unit test for YAMLStore.Load() in tests/unit/yaml_store_test.go
- [ ] T029 [P] [US3] Write unit test for MarkProcessed() in tests/unit/comment_tracker_test.go
- [ ] T030 [P] [US3] Write integration test for mark-process-reload cycle in tests/integration/comment_tracking_integration_test.go

### Implementation for User Story 3

- [ ] T031 [US3] Implement YAMLStore.Save() with atomic file writes in src/storage/yaml_store.go
- [ ] T032 [US3] Implement YAMLStore.Load() with error handling in src/storage/yaml_store.go
- [ ] T033 [US3] Implement CommentTracker.MarkProcessed() in src/services/comment_tracker.go
- [ ] T034 [US3] Verify all User Story 3 tests pass

**Checkpoint**: All P1 and P2 user stories should now be independently functional

---

## Phase 6: User Story 4 - Track Comment Timestamps (Priority: P2)

**Goal**: Update last-seen timestamp for PRs to track activity

**Independent Test**: Update timestamp, verify subsequent comments created before timestamp are not flagged as new

### Tests for User Story 4 (TDD - Write First)

- [ ] T035 [P] [US4] Write unit test for UpdateLastSeen() in tests/unit/comment_tracker_test.go
- [ ] T036 [P] [US4] Write integration test for timestamp-based filtering in tests/integration/comment_tracking_integration_test.go

### Implementation for User Story 4

- [ ] T037 [US4] Implement CommentTracker.UpdateLastSeen() in src/services/comment_tracker.go
- [ ] T038 [US4] Implement CommentTracker.GetActivityState() in src/services/comment_tracker.go
- [ ] T039 [US4] Verify all User Story 4 tests pass

**Checkpoint**: All user stories should now be independently functional

---

## Phase 7: Public API Contract (Library Interface)

**Purpose**: Provide stable API for Features 003-007

- [ ] T040 Create public Tracker interface in src/lib/comment/tracker.go (based on contracts/comment-tracker-api.go)
- [ ] T041 Implement NewTracker() constructor in src/lib/comment/tracker.go
- [ ] T042 Wire internal CommentTracker to public Tracker interface in src/lib/comment/tracker.go
- [ ] T043 [P] Write contract tests in tests/contract/comment_tracker_contract_test.go (verify API matches contract)
- [ ] T044 Verify all contract tests pass

**Checkpoint**: Library API ready for use by Features 003-007

---

## Phase 8: Polish & Cross-Cutting Concerns

**Purpose**: Improvements that affect multiple user stories

- [ ] T045 [P] Add error logging to all GitHub API calls in src/services/github_client.go
- [ ] T046 [P] Add state file corruption detection in src/storage/yaml_store.go
- [ ] T047 [P] Add comment ID deduplication in src/models/comment_state.go
- [ ] T048 Code cleanup and refactoring across all files
- [ ] T049 [P] Add comprehensive godoc comments to public API in src/lib/comment/tracker.go
- [ ] T050 Run go fmt and go vet on all source files
- [ ] T051 Validate quickstart.md examples work as documented
- [ ] T052 Run full test suite (unit + integration + contract)

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: No dependencies - can start immediately
- **Foundational (Phase 2)**: Depends on Setup completion - BLOCKS all user stories
- **User Stories (Phase 3-6)**: All depend on Foundational phase completion
  - User stories can then proceed in parallel (if staffed)
  - Or sequentially in priority order (P1 → P1 → P2 → P2)
- **Public API (Phase 7)**: Depends on all user stories being complete
- **Polish (Phase 8)**: Depends on Public API phase completion

### User Story Dependencies

- **User Story 1 (P1)**: Can start after Foundational - No dependencies on other stories
- **User Story 2 (P1)**: Can start after Foundational - No dependencies on other stories (can run parallel with US1)
- **User Story 3 (P2)**: Can start after Foundational - No dependencies on US1/US2 (state persistence is independent)
- **User Story 4 (P2)**: Can start after Foundational - Uses US3 persistence but can be developed in parallel

### Within Each User Story

- Tests MUST be written and FAIL before implementation
- Models before services
- Services before integration
- Story complete before moving to next priority

### Parallel Opportunities

#### Setup Phase (Phase 1)
All directory creation tasks (T002-T007) can run in parallel

#### Foundational Phase (Phase 2)
- T008 (Comment structs) in parallel with T010 (interface definition)
- T009 (PRActivityState) in parallel with T010 (interface)
- T011 (YAMLStore impl) depends on T010 (interface) but can run parallel with T008-T009

#### User Story 1 Tests (Phase 3)
All test tasks (T013-T016) can run in parallel

#### User Story 1 Implementation (Phase 3)
- T017 (GetMyPRs) and T018 (GetPRComments) can run in parallel
- T019 (IsUnprocessed) can run parallel with T017-T018

#### User Story 2 (Phase 4)
- T022-T023 tests can run in parallel
- T024 can run in parallel with other user stories if team capacity allows

#### User Story 3 (Phase 5)
- T027-T030 tests can run in parallel

#### User Story 4 (Phase 6)
- T035-T036 tests can run in parallel

---

## Parallel Example: User Story 1

```bash
# Launch all tests for User Story 1 together (TDD - write failing tests first):
Task: "Write unit test for GetMyPRs() in tests/unit/github_client_test.go"
Task: "Write unit test for GetPRComments() in tests/unit/github_client_test.go"
Task: "Write unit test for IsUnprocessed() in tests/unit/comment_state_test.go"
Task: "Write integration test for detecting new comments on author's PRs"

# Verify tests fail (RED phase)

# Launch parallelizable implementations:
Task: "Implement GetMyPRs() in src/services/github_client.go"
Task: "Implement GetPRComments() in src/services/github_client.go"
Task: "Implement IsUnprocessed() in src/models/comment_state.go"

# Then sequential implementation:
Task: "Implement GetUnprocessedComments() in src/services/comment_tracker.go"

# Verify tests pass (GREEN phase)
```

---

## Implementation Strategy

### MVP First (User Stories 1 + 2 Only - Both P1)

1. Complete Phase 1: Setup
2. Complete Phase 2: Foundational (CRITICAL - blocks all stories)
3. Complete Phase 3: User Story 1 (Detect comments on my PRs)
4. Complete Phase 4: User Story 2 (Detect comments on review PRs)
5. **STOP and VALIDATE**: Test US1 + US2 independently
6. This provides core comment detection for Features 003-007

### Incremental Delivery

1. Complete Setup + Foundational → Foundation ready
2. Add User Story 1 → Test independently → Core detection works
3. Add User Story 2 → Test independently → Full detection works (MVP!)
4. Add User Story 3 → Test independently → Persistence works
5. Add User Story 4 → Test independently → Full state tracking works
6. Add Public API (Phase 7) → Contract tested → Ready for Features 003-007
7. Polish (Phase 8) → Production ready

### Parallel Team Strategy

With multiple developers:

1. Team completes Setup + Foundational together
2. Once Foundational is done:
   - Developer A: User Story 1 (tests + implementation)
   - Developer B: User Story 2 (tests + implementation)
   - Developer C: User Story 3 (tests + implementation)
   - Developer D: User Story 4 (tests + implementation)
3. Once all stories complete:
   - Developer A: Public API (Phase 7)
   - Developer B-D: Polish tasks (Phase 8) in parallel

---

## Notes

- [P] tasks = different files, no dependencies
- [Story] label maps task to specific user story for traceability
- Each user story should be independently completable and testable
- TDD: Verify tests FAIL (RED) before implementing, then PASS (GREEN) after
- Commit after each task or logical group
- Stop at any checkpoint to validate story independently
- User Stories 1+2 (both P1) provide MVP for downstream features
- User Stories 3+4 (both P2) add persistence and state management
