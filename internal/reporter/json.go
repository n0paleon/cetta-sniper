package reporter

import (
	"encoding/json"
	"os"

	"cetta-sniper/internal/engine"
)

type jsonOutput struct {
	Summary jsonSummary     `json:"summary"`
	Results []jsonResult    `json:"results"`
}

type jsonSummary struct {
	TotalSent       int   `json:"total_sent"`
	Successful      int   `json:"successful"`
	Failed          int   `json:"failed"`
	AvgResponseTime int64 `json:"avg_response_time_ms"`
	Duration        int64 `json:"duration_ms"`
}

type jsonResult struct {
	Index        int    `json:"index"`
	URL          string `json:"url"`
	Method       string `json:"method"`
	StatusCode   int    `json:"status_code"`
	ResponseTime int64  `json:"response_time_ms"`
	Success      bool   `json:"success"`
	Error        string `json:"error,omitempty"`
	UserAgent    string `json:"user_agent"`
	Timestamp    string `json:"timestamp"`
}

func ExportJSON(path string, summary engine.RunSummary) error {
	out := jsonOutput{
		Summary: jsonSummary{
			TotalSent:       summary.TotalSent,
			Successful:      summary.Successful,
			Failed:          summary.Failed,
			AvgResponseTime: summary.AvgResponseTime.Milliseconds(),
			Duration:        summary.Duration.Milliseconds(),
		},
		Results: make([]jsonResult, len(summary.Results)),
	}

	for i, r := range summary.Results {
		out.Results[i] = jsonResult{
			Index:        r.Index,
			URL:          r.URL,
			Method:       r.Method,
			StatusCode:   r.StatusCode,
			ResponseTime: r.ResponseTime.Milliseconds(),
			Success:      r.Success,
			Error:        r.Error,
			UserAgent:    r.UserAgent,
			Timestamp:    r.Timestamp.UTC().Format("2006-01-02T15:04:05Z"),
		}
	}

	data, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(path, data, 0644)
}
