# Quickstart Validation Guide: Global Rate Limiting

**Feature**: 001-global-rate-limiting  
**Date**: 2026-06-28

## Prerequisites

- Go 1.26+ installed
- Repository cloned and dependencies available

## Validation Scenarios

### Scenario 1: Global Rate Enforcement (P1)

**What it proves**: Rate limit applies globally across all workers, not per-worker.

```bash
go test ./internal/engine/ -run TestGlobalRateLimiterEnforcement -v -timeout 30s
```

**Expected**: Test starts 5 workers with rate=2 req/sec and 10 total requests. Total duration must be ≥ 4 seconds (10 requests / 2 per second = 5s minimum). Test passes if timing constraint is met.

---

### Scenario 2: Rate Independence from Concurrency (P1)

**What it proves**: Changing concurrency does not change total throughput when rate is fixed.

```bash
go test ./internal/engine/ -run TestGlobalRateConcurrencyIndependence -v -timeout 30s
```

**Expected**: Two runs with same rate (2 req/sec) but different concurrency (1 vs 5) produce approximately equal total durations (within 30% of each other).

---

### Scenario 3: No Rate Limit Backward Compatibility (P3)

**What it proves**: Omitting `--rate` produces no artificial delay.

```bash
go test ./internal/engine/ -run TestNoRateLimitNoDelay -v -timeout 10s
```

**Expected**: 20 requests with concurrency 5 complete in < 2 seconds (no rate limiting applied).

---

### Scenario 4: Context Cancellation (P1)

**What it proves**: Cancelling context mid-run cleans up goroutines without leak or hang.

```bash
go test ./internal/engine/ -run TestGlobalRateContextCancellation -v -timeout 10s
```

**Expected**: Context cancelled after 500ms. Test completes within 2 seconds (no goroutine leak, no hang). At least 1 request was sent before cancellation.

---

### Scenario 5: Single Worker Rate Limit (P2)

**What it proves**: Rate limit works correctly with concurrency=1 (backward compat).

```bash
go test ./internal/engine/ -run TestGlobalRateSingleWorker -v -timeout 15s
```

**Expected**: 6 requests at rate=3 req/sec with concurrency=1. Total duration ≥ 1.5 seconds (6/3 = 2s minimum).

---

### Scenario 6: Full Test Suite

**What it proves**: All existing tests still pass (no regression).

```bash
go test ./... -v -timeout 60s
```

**Expected**: All tests pass. Zero failures.

---

## Manual Validation (Optional)

Build and run against a local HTTP server:

```bash
go build -o cettasniper .

# Terminal 1: start a simple HTTP server
python3 -m http.server 8080

# Terminal 2: run with rate limit
./cettasniper --url http://localhost:8080 --number 10 --rate 2 --concurrent 5
```

**Expected**: Requests dispatched at ~2/second regardless of 5 concurrent workers. Total time ≈ 5 seconds.
