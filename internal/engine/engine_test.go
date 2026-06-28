package engine

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/rs/zerolog"
	"cetta-sniper/internal/config"
)

func newTestConfig(serverURL string, n int) *config.Config {
	cfg := config.New()
	cfg.TargetURL = serverURL
	cfg.TotalRequests = n
	cfg.Concurrency = 1
	cfg.Timeout = 5 * time.Second
	return cfg
}

func TestEngineBasicRun(t *testing.T) {
	var count int64
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt64(&count, 1)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	cfg := newTestConfig(server.URL, 10)
	cfg.Concurrency = 2

	logger := zerolog.Nop()
	e := New(cfg, logger)
	defer e.Close()

	summary := e.Run(context.Background(), nil)

	if summary.TotalSent != 10 {
		t.Errorf("expected 10 total, got %d", summary.TotalSent)
	}
	if summary.Successful != 10 {
		t.Errorf("expected 10 successful, got %d", summary.Successful)
	}
	if summary.Failed != 0 {
		t.Errorf("expected 0 failed, got %d", summary.Failed)
	}
	if atomic.LoadInt64(&count) != 10 {
		t.Errorf("server received %d requests, expected 10", count)
	}
}

func TestEngineUserAgentHeader(t *testing.T) {
	var userAgents []string
	var mu = &sync.Mutex{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		userAgents = append(userAgents, r.Header.Get("User-Agent"))
		mu.Unlock()
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	cfg := newTestConfig(server.URL, 5)
	logger := zerolog.Nop()
	e := New(cfg, logger)
	defer e.Close()

	e.Run(context.Background(), nil)

	if len(userAgents) != 5 {
		t.Fatalf("expected 5 user agents, got %d", len(userAgents))
	}
	for _, ua := range userAgents {
		if ua == "" {
			t.Error("expected non-empty User-Agent header")
		}
	}
}

func TestEngineRequestCount(t *testing.T) {
	var count int64
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt64(&count, 1)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	cfg := newTestConfig(server.URL, 50)
	cfg.Concurrency = 5

	logger := zerolog.Nop()
	e := New(cfg, logger)
	defer e.Close()

	summary := e.Run(context.Background(), nil)

	if summary.TotalSent != 50 {
		t.Errorf("expected 50 total, got %d", summary.TotalSent)
	}
}

func TestEngineProgressCallback(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	cfg := newTestConfig(server.URL, 5)
	logger := zerolog.Nop()
	e := New(cfg, logger)
	defer e.Close()

	var progressCalls int
	e.Run(context.Background(), func(completed, total int, rate float64) {
		progressCalls++
		if completed > total {
			t.Errorf("completed %d > total %d", completed, total)
		}
	})

	if progressCalls != 5 {
		t.Errorf("expected 5 progress calls, got %d", progressCalls)
	}
}

func TestEngineFailedRequests(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	cfg := newTestConfig(server.URL, 5)
	logger := zerolog.Nop()
	e := New(cfg, logger)
	defer e.Close()

	summary := e.Run(context.Background(), nil)

	if summary.Successful != 5 {
		t.Errorf("expected 5 successful (any response = success), got %d", summary.Successful)
	}
}

func TestGlobalRateLimiterEnforcement(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	cfg := newTestConfig(server.URL, 10)
	cfg.Concurrency = 5
	cfg.RateLimit = 2

	logger := zerolog.Nop()
	e := New(cfg, logger)
	defer e.Close()

	start := time.Now()
	summary := e.Run(context.Background(), nil)
	elapsed := time.Since(start)

	if summary.TotalSent != 10 {
		t.Errorf("expected 10 total, got %d", summary.TotalSent)
	}

	minDuration := 4 * time.Second
	if elapsed < minDuration {
		t.Errorf("expected duration >= %v for global rate=2 with 10 requests, got %v", minDuration, elapsed)
	}
}

func TestGlobalRateConcurrencyIndependence(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	logger := zerolog.Nop()

	cfg1 := newTestConfig(server.URL, 6)
	cfg1.Concurrency = 1
	cfg1.RateLimit = 2
	e1 := New(cfg1, logger)
	start1 := time.Now()
	e1.Run(context.Background(), nil)
	elapsed1 := time.Since(start1)
	e1.Close()

	cfg5 := newTestConfig(server.URL, 6)
	cfg5.Concurrency = 5
	cfg5.RateLimit = 2
	e5 := New(cfg5, logger)
	start5 := time.Now()
	e5.Run(context.Background(), nil)
	elapsed5 := time.Since(start5)
	e5.Close()

	diff := elapsed1 - elapsed5
	if diff < 0 {
		diff = -diff
	}
	avg := (elapsed1 + elapsed5) / 2
	if avg == 0 {
		t.Fatal("both runs completed instantly — cannot compare")
	}
	pctDiff := float64(diff) / float64(avg) * 100
	if pctDiff > 30 {
		t.Errorf("duration variance too high: concurrency=1 took %v, concurrency=5 took %v (%.1f%% diff)", elapsed1, elapsed5, pctDiff)
	}
}

func TestGlobalRateContextCancellation(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	cfg := newTestConfig(server.URL, 100)
	cfg.Concurrency = 5
	cfg.RateLimit = 10

	logger := zerolog.Nop()
	e := New(cfg, logger)
	defer e.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()

	start := time.Now()
	summary := e.Run(ctx, nil)
	elapsed := time.Since(start)

	if elapsed > 2*time.Second {
		t.Errorf("expected clean exit within 2s after context cancel, took %v", elapsed)
	}
	if summary.TotalSent == 0 {
		t.Error("expected at least 1 request before cancellation")
	}
}

func TestGlobalRateSingleWorker(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	cfg := newTestConfig(server.URL, 6)
	cfg.Concurrency = 1
	cfg.RateLimit = 3

	logger := zerolog.Nop()
	e := New(cfg, logger)
	defer e.Close()

	start := time.Now()
	summary := e.Run(context.Background(), nil)
	elapsed := time.Since(start)

	if summary.TotalSent != 6 {
		t.Errorf("expected 6 total, got %d", summary.TotalSent)
	}

	minDuration := time.Duration(float64(time.Second) * (6.0/3.0) * 0.8)
	if elapsed < minDuration {
		t.Errorf("expected duration >= %v for rate=3 with 6 requests, got %v", minDuration, elapsed)
	}
}

func TestNoRateLimitNoDelay(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	cfg := newTestConfig(server.URL, 20)
	cfg.Concurrency = 5
	cfg.RateLimit = 0

	logger := zerolog.Nop()
	e := New(cfg, logger)
	defer e.Close()

	start := time.Now()
	summary := e.Run(context.Background(), nil)
	elapsed := time.Since(start)

	if summary.TotalSent != 20 {
		t.Errorf("expected 20 total, got %d", summary.TotalSent)
	}

	if elapsed > 2*time.Second {
		t.Errorf("expected completion < 2s without rate limit, got %v", elapsed)
	}
}

func TestEngineConcurrencyCap(t *testing.T) {
	cfg := newTestConfig("https://example.com", 3)
	cfg.Concurrency = 10

	if err := cfg.Validate(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Concurrency != 3 {
		t.Errorf("expected concurrency capped at 3, got %d", cfg.Concurrency)
	}
}
