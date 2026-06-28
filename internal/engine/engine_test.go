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
