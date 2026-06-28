# Research: Global Rate Limiting

**Feature**: 001-global-rate-limiting  
**Date**: 2026-06-28

## R1: Current Rate Limiter Bug Analysis

**Decision**: The existing `rateLimiter` struct uses per-goroutine `time.After` timers.

**Problem**: Each goroutine creates its own independent timer via `time.After(r.interval)`. With concurrency C=10 and rate R=1 req/sec:
- Each goroutine waits 1 second between requests
- All 10 goroutines dispatch independently
- Effective throughput: C × R = 10 req/sec (should be 1 req/sec)

**Root cause**: `newRateLimiter` returns a struct, and each goroutine calls `Wait` independently. There is no shared state between goroutines.

## R2: Global Rate Limiter Approaches

**Decision**: Use a shared `time.Ticker` channel.

**Rationale**: Three approaches evaluated for strict fixed-interval, dispatch-anchored, zero-dependency global rate limiting:

### Option A: Shared `time.Ticker` (Selected)

```go
ticker := time.NewTicker(interval)
defer ticker.Stop()
// Workers: <-ticker.C before dispatch
```

- **Pros**: Strict 1-per-interval enforcement, zero burst, naturally shared, stdlib only, simple
- **Cons**: Workers block until next tick even if idle (acceptable — no work to do)
- **Concurrency safety**: Channel receive is goroutine-safe; no mutex needed

### Option B: Mutex + Timestamp

```go
var mu sync.Mutex
var lastDispatch time.Time
// Workers: mu.Lock(); wait until interval since lastDispatch; mu.Unlock()
```

- **Pros**: No goroutine overhead for ticker
- **Cons**: Requires busy-wait or `time.Sleep` under mutex; mutex held during sleep blocks all workers; more complex

### Option C: Channel Token Bucket

```go
tokens := make(chan struct{}, 1)
go func() { for { tokens <- struct{}{}; time.Sleep(interval) } }()
// Workers: <-tokens before dispatch
```

- **Pros**: Async, non-blocking fill
- **Cons**: Allows burst (token accumulates if no worker is waiting); violates strict fixed-interval requirement

**Selected**: Option A — `time.Ticker` is the simplest correct solution for strict fixed-interval enforcement.

## R3: Context Cancellation Handling

**Decision**: Use `select` with both `ticker.C` and `ctx.Done()`.

**Pattern**:
```go
select {
case <-ctx.Done():
    return ctx.Err()
case <-ticker.C:
    // proceed to dispatch
}
```

When context is cancelled:
- Blocked workers wake up via `ctx.Done()` case
- `ticker.Stop()` called via `defer` prevents leak
- Workers return immediately, `wg.Done()` fires, `Run()` returns

## R4: Fractional Rate Handling

**Decision**: `time.Ticker` handles fractional rates natively.

- Rate 0.5 req/sec → `interval = 2s` → ticker fires every 2 seconds → 1 req per 2 seconds ✓
- Rate 0.01 req/sec → `interval = 100s` → ticker fires every 100 seconds ✓
- Rate 100 req/sec → `interval = 10ms` → ticker fires every 10ms ✓

No special handling needed. `time.Duration(float64(time.Second) / rateLimit)` already produces correct intervals.

## R5: Backward Compatibility

**Decision**: Existing `--rate` flag behavior is unchanged from user perspective.

- `--rate 0` or omitted → no rate limiter created (existing behavior preserved)
- `--rate R` (R > 0) → global rate limiter (behavior changes from per-worker to global)
- No flag changes, no config changes, no CLI changes
- The behavioral change (per-worker → global) is the intended fix per the spec

## R6: Testing Strategy

**Decision**: Add targeted unit tests to `engine_test.go`.

Test cases needed:
1. **Global rate enforcement**: Run with rate=2, concurrency=5, 10 requests. Verify total duration ≥ 4.5s (10 req / 2 req/sec = 5s, allow 10% tolerance)
2. **Rate independence from concurrency**: Run with rate=2 at concurrency=1 and concurrency=5. Verify durations are approximately equal (within 20%)
3. **No rate limit (backward compat)**: Run without --rate, verify no artificial delay
4. **Context cancellation**: Start run with low rate, cancel context mid-run, verify clean exit
5. **Single worker**: Run with rate=2, concurrency=1, verify 2 req/sec throughput

All tests use `httptest.NewServer` for deterministic, fast, dependency-free testing.
