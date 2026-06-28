package reporter

import (
	"fmt"
	"os"

	"cetta-sniper/internal/engine"
)

type Reporter struct {
	isTTY bool
}

func New() *Reporter {
	return &Reporter{
		isTTY: isTerminal(),
	}
}

func isTerminal() bool {
	fi, err := os.Stdout.Stat()
	if err != nil {
		return false
	}
	return fi.Mode()&os.ModeCharDevice != 0
}

func (r *Reporter) PrintBanner(target string, total, concurrency int, rateLimit float64) {
	fmt.Println("CettaSniper v0.1.0 — Authorized Testing Only")
	fmt.Printf("Target: %s\n", target)
	rateStr := "unlimited"
	if rateLimit > 0 {
		rateStr = fmt.Sprintf("%.1f req/s", rateLimit)
	}
	fmt.Printf("Requests: %d | Concurrency: %d | Rate: %s\n", total, concurrency, rateStr)
	fmt.Println()
}

func (r *Reporter) UpdateProgress(completed, total int, rate float64) {
	pct := float64(completed) / float64(total) * 100
	if r.isTTY {
		barWidth := 30
		filled := int(float64(barWidth) * float64(completed) / float64(total))
		bar := ""
		for i := 0; i < barWidth; i++ {
			if i < filled {
				bar += "█"
			} else {
				bar += "░"
			}
		}
		fmt.Printf("\r[%s] %d/%d  %.1f%%  %.1f req/s", bar, completed, total, pct, rate)
	} else {
		fmt.Printf("[%d/%d] %.1f%%  %.1f req/s\n", completed, total, pct, rate)
	}
}

func (r *Reporter) PrintSummary(summary engine.RunSummary) {
	if r.isTTY {
		fmt.Println()
	}
	fmt.Println()
	fmt.Println("── Summary ──────────────────────")
	fmt.Printf("  Total:     %d\n", summary.TotalSent)
	fmt.Printf("  Success:   %d\n", summary.Successful)
	fmt.Printf("  Failed:    %d\n", summary.Failed)
	fmt.Printf("  Avg RT:    %v\n", summary.AvgResponseTime.Truncate(1e6))
	fmt.Printf("  Duration:  %v\n", summary.Duration.Truncate(1e6))
	fmt.Println("─────────────────────────────────")
}
