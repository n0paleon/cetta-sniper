package reporter

import (
	"encoding/csv"
	"fmt"
	"os"

	"cetta-sniper/internal/engine"
)

func ExportCSV(path string, summary engine.RunSummary) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()

	w := csv.NewWriter(f)
	defer w.Flush()

	header := []string{"index", "url", "method", "status_code", "response_time_ms", "success", "error", "user_agent", "timestamp"}
	if err := w.Write(header); err != nil {
		return err
	}

	for _, r := range summary.Results {
		row := []string{
			fmt.Sprintf("%d", r.Index),
			r.URL,
			r.Method,
			fmt.Sprintf("%d", r.StatusCode),
			fmt.Sprintf("%d", r.ResponseTime.Milliseconds()),
			fmt.Sprintf("%v", r.Success),
			r.Error,
			r.UserAgent,
			r.Timestamp.UTC().Format("2006-01-02T15:04:05Z"),
		}
		if err := w.Write(row); err != nil {
			return err
		}
	}

	return nil
}
