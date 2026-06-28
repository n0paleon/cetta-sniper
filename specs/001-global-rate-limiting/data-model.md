# Data Model: Global Rate Limiting

**Feature**: 001-global-rate-limiting  
**Date**: 2026-06-28

## Entities

### RateLimiter (replaces existing `rateLimiter`)

Controls the global dispatch rate across all workers.

| Field | Type | Description |
|-------|------|-------------|
| `ticker` | `*time.Ticker` | Fires at the configured interval; shared by all workers |
| `interval` | `time.Duration` | Computed as `1s / rateLimit`; determines tick frequency |

**Lifecycle**:
1. Created by `newGlobalRateLimiter(rateLimit float64)` when `rateLimit > 0`
2. Passed to all worker goroutines as a shared pointer
3. Workers receive from `ticker.C` before each dispatch
4. Stopped via `defer ticker.Stop()` in the parent `Run()` function

**Invariants**:
- Only one `RateLimiter` instance exists per `Run()` invocation
- All workers share the same instance (pointer pass-by-reference)
- `ticker.C` delivers at most one value per interval (Go runtime guarantee)

### Worker (unchanged)

Independent execution unit processing requests from the job queue.

| Field | Type | Description |
|-------|------|-------------|
| ID | `int` | Goroutine index (0 to concurrency-1) |

**Relationship to RateLimiter**: Each worker receives from the shared `ticker.C` channel before dispatching. Multiple workers competing on the same channel naturally serialize — only one worker receives each tick.

### Request, RequestResult, RunSummary (unchanged)

No modifications to existing data structures.

## State Transitions

```
[No Rate Limit]                    [Rate Limit Active]
  rateLimit <= 0                     rateLimit > 0
       │                                  │
       ▼                                  ▼
  No limiter created              newGlobalRateLimiter()
       │                                  │
       ▼                                  ▼
  Workers dispatch freely         Workers block on ticker.C
       │                                  │
       ▼                                  ▼
  Max throughput                  1 request per interval
```

## Validation Rules

- `rateLimit <= 0` → no limiter created (backward compatible)
- `rateLimit > 0` → limiter created; interval = `time.Second / rateLimit`
- No upper bound on rate limit (limited only by system capacity)
- Fractional rates (e.g., 0.5) produce intervals > 1 second (valid)
