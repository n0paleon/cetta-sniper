package reporter

import (
	"encoding/json"
	"os"
	"testing"
	"time"

	"cetta-sniper/internal/engine"
)

func TestExportJSON(t *testing.T) {
	summary := engine.RunSummary{
		TotalSent:       2,
		Successful:      1,
		Failed:          1,
		AvgResponseTime: 100 * time.Millisecond,
		Duration:        200 * time.Millisecond,
		Results: []engine.RequestResult{
			{Index: 1, URL: "https://example.com", Method: "GET", StatusCode: 200, ResponseTime: 100 * time.Millisecond, Success: true, UserAgent: "Test/1.0", Timestamp: time.Now()},
			{Index: 2, URL: "https://example.com", Method: "GET", StatusCode: 0, ResponseTime: 0, Success: false, Error: "timeout", UserAgent: "Test/1.0", Timestamp: time.Now()},
		},
	}

	path := "/tmp/test_results.json"
	defer os.Remove(path)

	err := ExportJSON(path, summary)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("failed to read file: %v", err)
	}

	var parsed jsonOutput
	if err := json.Unmarshal(data, &parsed); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}

	if parsed.Summary.TotalSent != 2 {
		t.Errorf("expected 2 total, got %d", parsed.Summary.TotalSent)
	}
	if len(parsed.Results) != 2 {
		t.Errorf("expected 2 results, got %d", len(parsed.Results))
	}
}

func TestExportCSV(t *testing.T) {
	summary := engine.RunSummary{
		TotalSent:  1,
		Successful: 1,
		Results: []engine.RequestResult{
			{Index: 1, URL: "https://example.com", Method: "GET", StatusCode: 200, ResponseTime: 100 * time.Millisecond, Success: true, UserAgent: "Test/1.0", Timestamp: time.Now()},
		},
	}

	path := "/tmp/test_results.csv"
	defer os.Remove(path)

	err := ExportCSV(path, summary)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("failed to read file: %v", err)
	}

	content := string(data)
	if len(content) == 0 {
		t.Fatal("expected non-empty CSV")
	}
}
