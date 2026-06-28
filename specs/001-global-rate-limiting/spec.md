# Feature Specification: Global Rate Limiting

**Feature Branch**: `001-global-rate-limiting`

**Created**: 2026-06-28

**Status**: Draft

**Input**: User description: "The rate limit must apply globally, regardless of the level of concurrency. For example, if the concurrency is 10 and the rate limit is 1 request per second, then only one request may actually be sent within a one-second interval across the entire system."

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Global Rate Limit Enforcement (Priority: P1)

As a security researcher using CettaSniper, I want the rate limit I configure to apply across all concurrent workers so that the total number of requests sent to the target never exceeds my specified rate, regardless of how many concurrent workers are active.

**Why this priority**: This is the core behavior the user explicitly requested. Without global enforcement, the rate limit is misleading — the user sets a rate expecting it to cap total throughput, but concurrent workers each apply it independently, effectively multiplying the rate by the concurrency factor.

**Independent Test**: Can be fully tested by running CettaSniper with `--rate 1 --concurrent 10 --number 20` against a local HTTP server and verifying that no more than 1 request is received per second on average.

**Acceptance Scenarios**:

1. **Given** the user sets rate limit to 1 request/second and concurrency to 10, **When** 20 requests are sent, **Then** the total throughput must not exceed 1 request per second across all workers combined
2. **Given** the user sets rate limit to 5 requests/second and concurrency to 3, **When** 50 requests are sent, **Then** the total throughput must not exceed 5 requests per second across all workers combined
3. **Given** the user sets rate limit to 10 requests/second and concurrency to 1, **When** 30 requests are sent, **Then** the total throughput must not exceed 10 requests per second

---

### User Story 2 - Rate Limit with No Concurrency (Priority: P2)

As a user, I want the rate limit to work correctly even when concurrency is set to 1, ensuring backward compatibility with single-worker operation.

**Why this priority**: This ensures existing single-worker usage patterns continue to work without regression. It is the simplest case and validates the rate limiter in isolation.

**Independent Test**: Can be tested by running with `--rate 2 --concurrent 1 --number 10` and verifying exactly 2 requests per second throughput.

**Acceptance Scenarios**:

1. **Given** the user sets rate limit to 2 requests/second and concurrency to 1, **When** 10 requests are sent, **Then** the total throughput must be approximately 2 requests per second
2. **Given** the user sets concurrency to 1 and no rate limit, **When** requests are sent, **Then** requests should proceed as fast as possible without artificial delay

---

### User Story 3 - Rate Limit Disabled (Priority: P3)

As a user, I want to run without any rate limit when I do not specify the `--rate` flag, so that requests are sent at maximum speed.

**Why this priority**: Preserves the default behavior where no rate limiting is applied, which is important for users who want maximum throughput.

**Independent Test**: Can be tested by running without `--rate` flag and verifying requests proceed without throttle.

**Acceptance Scenarios**:

1. **Given** no rate limit is configured, **When** requests are sent with concurrency 10, **Then** all requests should proceed without artificial delay
2. **Given** rate limit is set to 0 (explicitly disabled), **When** requests are sent, **Then** behavior must be identical to not specifying `--rate`

---

### Edge Cases

- What happens when the rate limit is set extremely low (e.g., 0.001 requests/second) with high concurrency? The system must not deadlock or timeout waiting for the rate limiter.
- What happens when the rate limit interval exceeds the total test duration? The system must still send requests and not hang indefinitely.
- What happens when a worker is cancelled (context cancelled) while waiting on the rate limiter? The system must not leak goroutines.
- What happens when a request's response time exceeds the rate limit interval? The system must still dispatch the next request after the interval from the previous dispatch, regardless of whether the prior response has arrived.
- What happens when concurrency is set higher than total requests? The system must cap concurrency at total requests and still enforce the global rate limit.

## Clarifications

### Session 2026-06-28

- Q: Should the rate limiter enforce strict fixed intervals or allow short bursts? → A: Strict fixed interval — requests are evenly spaced at exactly 1/R seconds apart
- Q: Should the rate limit timer anchor to request dispatch time or request completion time? → A: Dispatch-anchored — timer starts when request is sent, next request waits 1/R seconds from dispatch regardless of response time
- Q: Should rate limit wait events be logged when verbose mode is enabled? → A: Silent — rate limit waits produce no log output even in verbose mode

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: System MUST enforce the configured rate limit globally across all concurrent workers using strict fixed-interval spacing, ensuring requests are evenly distributed at exactly 1/R seconds apart and total system throughput never exceeds the specified rate
- **FR-002**: Rate limiting MUST use a shared mechanism accessible by all workers, not per-worker timers
- **FR-003**: When rate limit is not specified (zero or negative), system MUST send requests at maximum speed without throttle
- **FR-004**: System MUST respect context cancellation while waiting on the rate limiter, returning immediately without leaking goroutines
- **FR-005**: System MUST correctly handle fractional rate values (e.g., 0.5 requests/second = 1 request every 2 seconds)
- **FR-006**: Global rate limit MUST produce identical total throughput regardless of the concurrency setting (within the bounds of total request count)
- **FR-007**: System MUST NOT introduce additional delay or log output beyond what the global rate limiter requires

### Key Entities

- **Rate Limiter**: A shared coordination mechanism that controls the total number of requests permitted across all workers within a given time window. It is consumed by all concurrent workers simultaneously and enforces a single global ceiling on request throughput.
- **Worker**: An independent execution unit that processes requests from a shared job queue. Each worker must acquire permission from the global rate limiter before sending a request.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: With rate limit set to R requests/second and any concurrency level C, consecutive requests must be spaced at least 1/R seconds apart, with no burst behavior permitted
- **SC-002**: The rate limit must be independent of concurrency — changing concurrency from 1 to 10 must not change total throughput when rate limit is fixed
- **SC-003**: System must handle rate limits as low as 0.01 requests/second without deadlocking or timing out
- **SC-004**: All goroutines must be properly cleaned up after test completion, with zero resource leaks

## Assumptions

- The rate limit parameter (`--rate`) represents requests per second as a floating-point value
- The existing concurrency model (goroutine pool with worker count) is preserved
- Rate limiting is applied at the request dispatch point, not at the HTTP client level
- The target system's response time does not affect rate limit enforcement (i.e., the limiter controls dispatch rate, not completion rate)
- Users expect the rate limit to represent the maximum allowed total system throughput, not per-worker throughput
