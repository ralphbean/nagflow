# Tasks: My PRs - Comment Response Workflow

**Feature**: 003-respond-to-comments
**User Stories**: 3 (US1-P1, US2-P1, US3-P1) from spec.md

## Phase 1: Setup

- [ ] T001 Create necessary directories for Feature 003

## Phase 2: Foundational

- [ ] T002 Implement FixPendingStore in src/storage/fix_pending_store.go
- [ ] T003 Implement ResponseService in src/services/response_service.go

## Phase 3: US1 - Review Unprocessed Comments (P1) 🎯 MVP

**Goal**: Display unprocessed comments in organized list

- [ ] T004 [US1] Implement comment display logic in src/services/response_service.go
- [ ] T005 [US1] Add formatComment() helper for display

## Phase 4: US2 - Respond with Text (P1)

**Goal**: Allow text responses with preview/edit/approve workflow

- [ ] T006 [US2] Implement GetUserResponse() with promptui in src/services/response_service.go
- [ ] T007 [US2] Implement PostComment() via gh CLI in src/services/response_service.go
- [ ] T008 [US2] Add preview/approve workflow per Constitution Principle VI

## Phase 5: US3 - Update Code to Address Comments (P1)

**Goal**: Mark comments for code fixes

- [ ] T009 [US3] Implement AddToFixPending() in src/services/response_service.go
- [ ] T010 [US3] Implement ListFixPending() command

## Phase 6: CLI Command

- [ ] T011 Create nagflow respond command in src/cli/respond.go
- [ ] T012 Wire all services together in respond command
- [ ] T013 Add --json output flag

## Phase 7: Polish

- [ ] T014 Run go fmt on all new files
- [ ] T015 Add error handling for all gh CLI calls
- [ ] T016 Test full workflow manually

**Total**: 16 tasks
**MVP**: US1 + US2 (T001-T008)
