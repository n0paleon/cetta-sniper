# Tasks: Terminal Output Only

**Input**: Design documents from `/specs/002-terminal-output-only/`

**Prerequisites**: plan.md (required), spec.md (required for user stories)

**Organization**: Tasks are grouped by user story to enable independent implementation and testing of each story.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- **[Story]**: Which user story this task belongs to (e.g., US1, US2, US3, US4)
- Include exact file paths in descriptions

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Remove file export infrastructure that blocks all user stories

- [x] T001 Remove `OutputFile` field from Config struct in `internal/config/config.go`
- [x] T002 Remove output file validation block in `internal/config/config.go` (the `.json`/`.csv` extension check)
- [x] T003 Remove `TestValidateInvalidOutputExtension` test in `internal/config/config_test.go`

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Remove CLI flag and dispatch logic that blocks user story implementation

**CRITICAL**: No user story work can begin until this phase is complete

- [x] T004 Remove `outputFile` variable and `--output`/`-o` flag definition in `cmd/fire.go`
- [x] T005 Remove JSON/CSV dispatch switch block in `cmd/fire.go` (the `switch ext` that calls `ExportJSON`/`ExportCSV`)
- [x] T006 Remove `reporter` import for `ExportJSON`/`ExportCSV` if no longer needed in `cmd/fire.go`

**Checkpoint**: Foundation ready — `--output` flag and file export are fully removed

---

## Phase 3: User Story 1 — Run Scan with Terminal Output Only (Priority: P1) MVP

**Goal**: Scan results display directly in terminal with real-time progress bar; no file-based output

**Independent Test**: Run a scan without `--output` flag; verify progress bar appears and results print to terminal

### Implementation for User Story 1

- [x] T007 [P] [US1] Delete `internal/reporter/json.go` (ExportJSON and JSON types)
- [x] T008 [P] [US1] Delete `internal/reporter/csv.go` (ExportCSV)
- [x] T009 [US1] Update `internal/reporter/reporter.go` — remove any references to file export if present; ensure `PrintBanner`, `UpdateProgress`, `PrintSummary` remain intact

**Checkpoint**: File export code fully removed; terminal-only output is the only path

---

## Phase 4: User Story 2 — Remove File Export Flags (Priority: P1) MVP

**Goal**: `--output`/`-o` flag rejected by CLI with clear error; does not appear in `--help`

**Independent Test**: Run with `--output results.json`; verify CLI returns unknown flag error; run `--help`; verify flag absent

### Implementation for User Story 2

- [x] T010 [US2] Verify `--output` flag is rejected by running `go build && ./cetta-sniper fire --output test.json` — expect Cobra error
- [x] T011 [US2] Verify `--help` output does not contain `--output` or `-o`
- [x] T012 [US2] Verify `go vet ./...` passes with no unused imports or variables

**Checkpoint**: CLI flag removal verified; no broken references remain

---

## Phase 5: User Story 3 — Terminal Output Formatting (Priority: P2)

**Goal**: Post-scan summary is comprehensive enough to replace JSON/CSV; clearly formatted with labeled fields

**Independent Test**: Run a scan; verify terminal summary shows total sent, successes, failures, avg response time, duration

### Implementation for User Story 3

- [x] T013 [US3] Review `Reporter.PrintSummary` in `internal/reporter/reporter.go` — confirm it already prints all required fields (total sent, successful, failed, avg response time, duration)
- [x] T014 [US3] If any fields are missing from `PrintSummary`, add them to `internal/reporter/reporter.go`
- [x] T015 [US3] Review `Reporter.PrintBanner` in `internal/reporter/reporter.go` — confirm it prints target, total requests, concurrency, and rate limit at scan start

**Checkpoint**: Terminal summary is comprehensive and clearly formatted

---

## Phase 6: User Story 4 — Non-TTY Output (Priority: P3)

**Goal**: Piped output degrades gracefully; no control characters in non-TTY mode

**Independent Test**: Pipe output to `cat`; verify clean text lines without `\r` or bar characters

### Implementation for User Story 4

- [x] T016 [US4] Review existing TTY detection in `Reporter` constructor (`internal/reporter/reporter.go`) — confirm `isTTY` is set correctly via `os.Stdout.Stat()`
- [x] T017 [US4] Review `UpdateProgress` in `internal/reporter/reporter.go` — confirm non-TTY branch prints one line per update without `\r`
- [x] T018 [US4] Test by piping: `go run . fire --url https://example.com --number 5 | cat` — verify no control characters

**Checkpoint**: Non-TTY output is clean and scriptable

---

## Phase 7: Polish & Cross-Cutting Concerns

**Purpose**: Tests, validation, and cleanup

- [x] T019 Rewrite `internal/reporter/reporter_test.go` — replace JSON/CSV export tests with tests for `PrintSummary` output correctness
- [x] T020 Add test for `UpdateProgress` TTY vs non-TTY behavior in `internal/reporter/reporter_test.go`
- [x] T021 Run `go test ./...` — verify all tests pass
- [x] T022 Run `go vet ./...` and `golangci-lint` — verify no lint issues
- [x] T023 Run quickstart validation from `specs/002-terminal-output-only/quickstart.md` if it exists

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: No dependencies — can start immediately
- **Foundational (Phase 2)**: Depends on Phase 1 (Config must be clean before CLI flag removal)
- **US1 (Phase 3)**: Depends on Phase 2 — file export must be removed from CLI before deleting export code
- **US2 (Phase 4)**: Depends on Phase 2 — flag must be removed before verification
- **US3 (Phase 5)**: Independent of US1/US2; can run in parallel after Phase 2
- **US4 (Phase 6)**: Independent of US1/US2/US3; can run in parallel after Phase 2
- **Polish (Phase 7)**: Depends on all user stories being complete

### User Story Dependencies

- **US1 (P1)**: Depends on Phases 1–2. No dependencies on other stories.
- **US2 (P1)**: Depends on Phases 1–2. No dependencies on other stories.
- **US3 (P2)**: Depends on Phase 2. Can run in parallel with US1/US2.
- **US4 (P3)**: Depends on Phase 2. Can run in parallel with US1/US2/US3.

### Parallel Opportunities

- T007 and T008 can run in parallel (different files: `json.go` and `csv.go`)
- US1, US2, US3, US4 can all run in parallel after Phase 2 completes
- T019 and T020 can run in parallel (different test cases in same file)

---

## Parallel Example: User Story 1

```bash
# Delete export files in parallel:
Task: "Delete internal/reporter/json.go"
Task: "Delete internal/reporter/csv.go"

# Then update reporter:
Task: "Update internal/reporter/reporter.go to remove file export references"
```

---

## Implementation Strategy

### MVP First (User Stories 1 + 2)

1. Complete Phase 1: Setup (Config cleanup)
2. Complete Phase 2: Foundational (CLI flag removal)
3. Complete Phase 3: US1 (Delete export code)
4. Complete Phase 4: US2 (Verify flag rejection)
5. **STOP and VALIDATE**: Run scan, verify terminal-only output, verify `--output` rejected
6. Deploy/demo if ready

### Incremental Delivery

1. Phases 1–2 → Config and CLI clean
2. Phases 3–4 → File export fully removed (MVP!)
3. Phase 5 → Summary formatting verified
4. Phase 6 → Non-TTY output verified
5. Phase 7 → Tests pass, lint clean

---

## Notes

- [P] tasks = different files, no dependencies
- [Story] label maps task to specific user story for traceability
- Each user story should be independently completable and testable
- Commit after each task or logical group
- Stop at any checkpoint to validate story independently
