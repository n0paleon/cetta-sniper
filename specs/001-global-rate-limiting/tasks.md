---

description: "Task list for global rate limiting implementation"
---

# Tasks: Global Rate Limiting

**Input**: Design documents from `/specs/001-global-rate-limiting/`

**Prerequisites**: plan.md, spec.md, research.md, data-model.md, quickstart.md

**Tests**: Included — constitution Principle III requires unit test coverage for critical logic (request engine).

**Organization**: Tasks are grouped by user story. All stories modify the same two files (`internal/engine/engine.go` and `internal/engine/engine_test.go`) and must execute sequentially within phases. Tests follow TDD: written first, verified to fail, then implementation follows.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- **[Story]**: Which user story this task belongs to (e.g., US1, US2, US3)
- Include exact file paths in descriptions

## Phase 1: Setup

**Purpose**: Verify baseline — existing tests pass before any changes

- [x] T001 Run existing test suite to verify clean baseline with `go test ./internal/engine/ -v -timeout 60s`

---

## Phase 2: User Story 1 - Global Rate Limit Enforcement (Priority: P1) 🎯 MVP

**Goal**: Replace per-goroutine `rateLimiter` with a shared ticker-based global limiter so total throughput never exceeds configured rate regardless of concurrency

**Independent Test**: `go test ./internal/engine/ -run TestGlobalRate -v -timeout 30s`

### Tests for User Story 1 (TDD — write FIRST, verify they FAIL)

> **NOTE: Write these tests FIRST, ensure they FAIL before implementation**

- [x] T002 [US1] Add `TestGlobalRateLimiterEnforcement` test in `internal/engine/engine_test.go` — rate=2, concurrency=5, 10 requests; verify total duration ≥ 4s
- [x] T003 [US1] Add `TestGlobalRateConcurrencyIndependence` test in `internal/engine/engine_test.go` — same rate at concurrency=1 vs concurrency=5; verify durations within 30%
- [x] T004 [US1] Add `TestGlobalRateContextCancellation` test in `internal/engine/engine_test.go` — low rate, cancel context after 500ms; verify clean exit within 2s

### Implementation for User Story 1

- [x] T005 [US1] Replace `rateLimiter` struct with shared ticker-based global limiter in `internal/engine/engine.go` — new struct with `*time.Ticker` field, `newGlobalRateLimiter()` constructor, `Wait()` using `select` on `ticker.C` and `ctx.Done()`; add `Stop()` method
- [x] T006 [US1] Update `Engine.Run()` in `internal/engine/engine.go` — create shared limiter via `newGlobalRateLimiter()`, pass pointer to all worker goroutines, add `defer limiter.Stop()` in Run

**Checkpoint**: T002–T004 tests should now PASS. Global rate enforcement verified.

---

## Phase 3: User Story 2 - Single Worker Rate Limit (Priority: P2)

**Goal**: Ensure rate limit works correctly with concurrency=1 (backward compatibility)

**Independent Test**: `go test ./internal/engine/ -run TestGlobalRateSingleWorker -v -timeout 15s`

### Tests for User Story 2

- [x] T007 [US2] Add `TestGlobalRateSingleWorker` test in `internal/engine/engine_test.go` — rate=3, concurrency=1, 6 requests; verify total duration ≥ 1.5s

### Implementation for User Story 2

- [x] T008 [US2] Verify single-worker backward compatibility — run T007 test and confirm existing `TestEngineBasicRun` still passes

**Checkpoint**: T007 test passes. Single-worker mode confirmed working with global limiter.

---

## Phase 4: User Story 3 - Rate Limit Disabled (Priority: P3)

**Goal**: Confirm no artificial delay when `--rate` is omitted

**Independent Test**: `go test ./internal/engine/ -run TestNoRateLimit -v -timeout 10s`

### Tests for User Story 3

- [x] T009 [US3] Add `TestNoRateLimitNoDelay` test in `internal/engine/engine_test.go` — rate=0, concurrency=5, 20 requests; verify completion < 2s (no rate limiting)

### Implementation for User Story 3

- [x] T010 [US3] Verify no-rate-limit backward compatibility — run T009 test and confirm no artificial delay is introduced

**Checkpoint**: T009 test passes. Default behavior (no rate limit) preserved.

---

## Phase 5: Polish & Cross-Cutting Concerns

**Purpose**: Full validation and edge-case coverage

- [x] T011 Run full test suite with `go test ./... -v -timeout 60s` — verify zero regressions across all packages
- [x] T012 Run quickstart.md validation scenarios — execute all 6 scenarios from `specs/001-global-rate-limiting/quickstart.md`
- [x] T013 Run `go vet ./...` and verify no lint warnings

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: No dependencies — starts immediately
- **US1 (Phase 2)**: Depends on Phase 1 completion — core fix, blocks all other stories
- **US2 (Phase 3)**: Depends on Phase 2 completion — tests shared limiter with single worker
- **US3 (Phase 4)**: Depends on Phase 2 completion — tests no-rate-limit path
- **Polish (Phase 5)**: Depends on all user stories complete

### User Story Dependencies

- **US1 (P1)**: No dependencies on other stories — implements core global limiter
- **US2 (P2)**: Depends on US1 implementation — validates single-worker case on new limiter
- **US3 (P3)**: Depends on US1 implementation — validates disabled-rate path on new limiter

### Within Each User Story

- Tests MUST be written and verified to FAIL before implementation
- Implementation follows after all tests for the story are written
- All tasks within a story modify the same files — execute sequentially

### Parallel Opportunities

- **None within phases** — all tasks modify the same two files (`engine.go`, `engine_test.go`)
- **US2 and US3 tests can be written in parallel** (different test functions, same file but non-conflicting additions) — only if implementation allows appending

---

## Parallel Example: User Story 1

```bash
# All US1 tests are sequential (same file), but could be batched:
# T002: TestGlobalRateLimiterEnforcement
# T003: TestGlobalRateConcurrencyIndependence
# T004: TestGlobalRateContextCancellation
# Then implementation:
# T005: Replace rateLimiter struct
# T006: Update Engine.Run()
```

---

## Implementation Strategy

### MVP First (User Story 1 Only)

1. Complete Phase 1: Setup (verify baseline)
2. Complete Phase 2: US1 tests + implementation
3. **STOP and VALIDATE**: `go test ./internal/engine/ -run TestGlobalRate -v`
4. Core feature working — deploy/demo if ready

### Incremental Delivery

1. Setup → Baseline clean
2. US1 → Global rate enforcement working (MVP!)
3. US2 → Single-worker backward compatibility confirmed
4. US3 → No-rate-limit default behavior confirmed
5. Polish → Full suite green, all scenarios validated

---

## Notes

- All tasks modify exactly 2 files: `internal/engine/engine.go` and `internal/engine/engine_test.go`
- No new files, packages, or dependencies created (plan.md constraint)
- Rate limiter is a private type within the `engine` package
- Shared `time.Ticker` approach per research.md (Option A)
- Constitution gates: III (unit tests) and V (concurrency safety) both addressed
