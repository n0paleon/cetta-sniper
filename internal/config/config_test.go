package config

import (
	"testing"
	"time"
)

func TestNewConfig(t *testing.T) {
	cfg := New()
	if cfg.TotalRequests != DefaultRequests {
		t.Errorf("expected %d requests, got %d", DefaultRequests, cfg.TotalRequests)
	}
	if cfg.Concurrency != DefaultConcurrency {
		t.Errorf("expected %d concurrency, got %d", DefaultConcurrency, cfg.Concurrency)
	}
	if cfg.Timeout != DefaultTimeout {
		t.Errorf("expected %v timeout, got %v", DefaultTimeout, cfg.Timeout)
	}
}

func TestValidateMissingURL(t *testing.T) {
	cfg := New()
	err := cfg.Validate()
	if err == nil {
		t.Fatal("expected error for missing URL")
	}
	if err.Error() != "Error: --url is required" {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestValidateInvalidURL(t *testing.T) {
	cfg := New()
	cfg.TargetURL = "not-a-url"
	err := cfg.Validate()
	if err == nil {
		t.Fatal("expected error for invalid URL")
	}
}

func TestValidateValidURL(t *testing.T) {
	cfg := New()
	cfg.TargetURL = "https://example.com"
	if err := cfg.Validate(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestValidateZeroRequests(t *testing.T) {
	cfg := New()
	cfg.TargetURL = "https://example.com"
	cfg.TotalRequests = 0
	err := cfg.Validate()
	if err == nil {
		t.Fatal("expected error for zero requests")
	}
	if err.Error() != "Error: --number must be greater than 0" {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestValidateMaxRequests(t *testing.T) {
	cfg := New()
	cfg.TargetURL = "https://example.com"
	cfg.TotalRequests = MaxRequests + 1
	err := cfg.Validate()
	if err == nil {
		t.Fatal("expected error for exceeding max requests")
	}
	if err.Error() != "Error: --number must be 100,000 or fewer" {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestValidateInvalidConcurrency(t *testing.T) {
	cfg := New()
	cfg.TargetURL = "https://example.com"
	cfg.Concurrency = 0
	err := cfg.Validate()
	if err == nil {
		t.Fatal("expected error for zero concurrency")
	}
	if err.Error() != "Error: --concurrent must be greater than 0" {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestValidateNegativeRateLimit(t *testing.T) {
	cfg := New()
	cfg.TargetURL = "https://example.com"
	cfg.RateLimit = -1
	err := cfg.Validate()
	if err == nil {
		t.Fatal("expected error for negative rate limit")
	}
	if err.Error() != "Error: --rate must be 0 or greater" {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestValidateInvalidOutputExtension(t *testing.T) {
	cfg := New()
	cfg.TargetURL = "https://example.com"
	cfg.OutputFile = "results.txt"
	err := cfg.Validate()
	if err == nil {
		t.Fatal("expected error for invalid output extension")
	}
	if err.Error() != "Error: output file must end in .json or .csv" {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestValidateConcurrencyCap(t *testing.T) {
	cfg := New()
	cfg.TargetURL = "https://example.com"
	cfg.TotalRequests = 5
	cfg.Concurrency = 10
	err := cfg.Validate()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Concurrency != 5 {
		t.Errorf("expected concurrency capped at 5, got %d", cfg.Concurrency)
	}
}

func TestParseHeadersValid(t *testing.T) {
	headers, err := ParseHeaders([]string{"Authorization: Bearer token", "X-Custom: value"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if headers["Authorization"] != "Bearer token" {
		t.Errorf("expected Bearer token, got %s", headers["Authorization"])
	}
	if headers["X-Custom"] != "value" {
		t.Errorf("expected value, got %s", headers["X-Custom"])
	}
}

func TestParseHeadersMalformed(t *testing.T) {
	_, err := ParseHeaders([]string{"badformat"})
	if err == nil {
		t.Fatal("expected error for malformed header")
	}
}

func TestParseHeadersEmptyKey(t *testing.T) {
	_, err := ParseHeaders([]string{": value"})
	if err == nil {
		t.Fatal("expected error for empty key")
	}
}

func TestValidateTimeout(t *testing.T) {
	cfg := New()
	cfg.TargetURL = "https://example.com"
	cfg.Timeout = -1 * time.Second
	err := cfg.Validate()
	if err == nil {
		t.Fatal("expected error for negative timeout")
	}
}
