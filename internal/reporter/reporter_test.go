package reporter

import (
	"bytes"
	"io"
	"os"
	"strings"
	"testing"
	"time"

	"cetta-sniper/internal/engine"
)

func TestPrintBanner(t *testing.T) {
	r := New()
	old := os.Stdout
	rPipe, wPipe, _ := os.Pipe()
	os.Stdout = wPipe

	r.PrintBanner("https://example.com", 100, 10, 5.0)

	_ = wPipe.Close()
	os.Stdout = old

	var buf bytes.Buffer
	_, _ = io.Copy(&buf, rPipe)
	output := buf.String()

	if !strings.Contains(output, "CettaSniper") {
		t.Error("expected banner to contain CettaSniper")
	}
	if !strings.Contains(output, "https://example.com") {
		t.Error("expected banner to contain target URL")
	}
	if !strings.Contains(output, "100") {
		t.Error("expected banner to contain request count")
	}
	if !strings.Contains(output, "10") {
		t.Error("expected banner to contain concurrency")
	}
	if !strings.Contains(output, "5.0 req/s") {
		t.Error("expected banner to contain rate limit")
	}
}

func TestPrintBannerUnlimitedRate(t *testing.T) {
	r := New()
	old := os.Stdout
	rPipe, wPipe, _ := os.Pipe()
	os.Stdout = wPipe

	r.PrintBanner("https://example.com", 50, 5, 0)

	_ = wPipe.Close()
	os.Stdout = old

	var buf bytes.Buffer
	_, _ = io.Copy(&buf, rPipe)
	output := buf.String()

	if !strings.Contains(output, "unlimited") {
		t.Error("expected banner to show unlimited rate")
	}
}

func TestPrintSummary(t *testing.T) {
	r := New()
	old := os.Stdout
	rPipe, wPipe, _ := os.Pipe()
	os.Stdout = wPipe

	summary := engine.RunSummary{
		TotalSent:       100,
		Successful:      95,
		Failed:          5,
		AvgResponseTime: 150 * time.Millisecond,
		Duration:        10 * time.Second,
	}
	r.PrintSummary(summary)

	_ = wPipe.Close()
	os.Stdout = old

	var buf bytes.Buffer
	_, _ = io.Copy(&buf, rPipe)
	output := buf.String()

	if !strings.Contains(output, "100") {
		t.Error("expected summary to contain total sent")
	}
	if !strings.Contains(output, "95") {
		t.Error("expected summary to contain successful count")
	}
	if !strings.Contains(output, "5") {
		t.Error("expected summary to contain failed count")
	}
	if !strings.Contains(output, "Summary") {
		t.Error("expected summary header")
	}
}

func TestUpdateProgressTTY(t *testing.T) {
	r := &Reporter{isTTY: true}
	old := os.Stdout
	rPipe, wPipe, _ := os.Pipe()
	os.Stdout = wPipe

	r.UpdateProgress(50, 100, 10.5)

	_ = wPipe.Close()
	os.Stdout = old

	var buf bytes.Buffer
	_, _ = io.Copy(&buf, rPipe)
	output := buf.String()

	if !strings.Contains(output, "\r") {
		t.Error("expected TTY progress to contain carriage return")
	}
	if !strings.Contains(output, "█") {
		t.Error("expected TTY progress to contain bar characters")
	}
	if !strings.Contains(output, "50/100") {
		t.Error("expected TTY progress to contain count")
	}
	if !strings.Contains(output, "50.0%") {
		t.Error("expected TTY progress to contain percentage")
	}
}

func TestUpdateProgressNonTTY(t *testing.T) {
	r := &Reporter{isTTY: false}
	old := os.Stdout
	rPipe, wPipe, _ := os.Pipe()
	os.Stdout = wPipe

	r.UpdateProgress(50, 100, 10.5)

	_ = wPipe.Close()
	os.Stdout = old

	var buf bytes.Buffer
	_, _ = io.Copy(&buf, rPipe)
	output := buf.String()

	if strings.Contains(output, "\r") {
		t.Error("expected non-TTY progress to NOT contain carriage return")
	}
	if strings.Contains(output, "█") {
		t.Error("expected non-TTY progress to NOT contain bar characters")
	}
	if !strings.Contains(output, "[50/100]") {
		t.Error("expected non-TTY progress to contain bracketed count")
	}
}

func TestIsTerminal(t *testing.T) {
	result := isTerminal()
	if result {
		t.Log("stdout is a TTY (expected in terminal)")
	} else {
		t.Log("stdout is not a TTY (expected in CI/pipe)")
	}
}
