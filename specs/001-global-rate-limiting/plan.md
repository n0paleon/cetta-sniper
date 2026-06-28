# Implementation Plan: Global Rate Limiting

**Branch**: `001-global-rate-limiting` | **Date**: 2026-06-28 | **Spec**: [spec.md](./spec.md)

**Input**: Feature specification from `/specs/001-global-rate-limiting/spec.md`

## Summary

Replace the current per-goroutine rate limiter with a shared global rate limiter that enforces a strict fixed-interval ceiling across all concurrent workers. The existing `rateLimiter` struct uses an independent `time.After` timer per goroutine, which multiplies the effective rate by the concurrency factor. The fix introduces a single shared coordination mechanism (channel-based token bucket) that all workers must acquire from before dispatching.

## Technical Context

**Language/Version**: Go 1.26+

**Primary Dependencies**: Standard library (`time`, `sync`, `context`); existing `github.com/rs/zerolog` for logging; `cetta-sniper/internal/config` for configuration

**Storage**: N/A (no persistence required)

**Testing**: `go test ./...` (standard Go testing)

**Target Platform**: Cross-platform CLI tool (Linux, macOS, Windows)

**Project Type**: CLI tool (Cobra-based)

**Performance Goals**: Rate limiter adds negligible overhead (<1μs per acquisition); no throughput degradation when rate limit is disabled

**Constraints**: No new external dependencies (constitution: "Minimize external dependencies; prefer standard library where feasible"); must be concurrency-safe (constitution: Principle V); must have unit test coverage (constitution: Principle III)

**Scale/Scope**: Single file modification (`internal/engine/engine.go`); new test cases in `internal/engine/engine_test.go`

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Principle | Status | Notes |
|-----------|--------|-------|
| I. Cobra-First CLI | ✅ Pass | No CLI changes; `--rate` flag already exists |
| II. Input Validation | ✅ Pass | `config.Validate()` already handles `--rate` validation; no changes needed |
| III. Unit Test Coverage | ⚠️ Gate | New rate limiter logic requires unit tests (new test file or additions to `engine_test.go`) |
| IV. Security-Conscious Design | ✅ Pass | Rate limiting remains configurable and enabled by default; no new attack surface |
| V. Concurrency Safety | ⚠️ Gate | Shared rate limiter state must be safely coordinated across goroutines (channel-based approach satisfies this) |
| VI. Commit Message Discipline | ✅ Pass | Will follow Conventional Commits format |

**Gate Verdict**: PASS with conditions — new unit tests required (III), concurrency-safe design required (V). Both are achievable within scope.

## Project Structure

### Documentation (this feature)

```text
specs/001-global-rate-limiting/
├── plan.md              # This file
├── research.md          # Phase 0 output
├── data-model.md        # Phase 1 output
├── quickstart.md        # Phase 1 output
└── tasks.md             # Phase 2 output (created by /speckit.tasks)
```

### Source Code (repository root)

```text
internal/engine/
├── engine.go            # MODIFY: replace per-goroutine rateLimiter with global rate limiter
└── engine_test.go       # MODIFY: add global rate limiter tests

internal/config/
└── config.go            # NO CHANGE: --rate validation already correct
```

**Structure Decision**: Minimal change — modify existing engine package only. No new packages, files, or dependencies needed. The rate limiter lives within `engine.go` as a private type.

## Complexity Tracking

No constitution violations requiring justification. All changes are within existing packages and use standard library primitives.
