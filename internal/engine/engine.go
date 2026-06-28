package engine

import (
	"context"
	"sync"
	"sync/atomic"
	"time"

	"github.com/rs/zerolog"
	"cetta-sniper/internal/config"
	"cetta-sniper/internal/generator"
	"cetta-sniper/pkg/httpclient"
)

type RequestResult struct {
	Index        int           `json:"index"`
	URL          string        `json:"url"`
	Method       string        `json:"method"`
	StatusCode   int           `json:"status_code"`
	ResponseTime time.Duration `json:"response_time_ms"`
	Success      bool          `json:"success"`
	Error        string        `json:"error,omitempty"`
	UserAgent    string        `json:"user_agent"`
	Timestamp    time.Time     `json:"timestamp"`
}

type RunSummary struct {
	TotalSent       int              `json:"total_sent"`
	Successful      int              `json:"successful"`
	Failed          int              `json:"failed"`
	AvgResponseTime time.Duration    `json:"avg_response_time_ms"`
	Duration        time.Duration    `json:"duration_ms"`
	Results         []RequestResult  `json:"results"`
}

type Engine struct {
	cfg      *config.Config
	client   *httpclient.Client
	logger   zerolog.Logger
}

func New(cfg *config.Config, logger zerolog.Logger) *Engine {
	client := httpclient.New(cfg.Timeout, cfg.Insecure)
	return &Engine{
		cfg:    cfg,
		client: client,
		logger: logger,
	}
}

type ProgressFunc func(completed, total int, rate float64)

func (e *Engine) Run(ctx context.Context, onProgress ProgressFunc) RunSummary {
	start := time.Now()
	results := make([]RequestResult, 0, e.cfg.TotalRequests)
	var mu sync.Mutex
	var completed int64

	rateLimiter := newGlobalRateLimiter(e.cfg.RateLimit)
	if rateLimiter != nil {
		defer rateLimiter.Stop()
	}
	concurrency := e.cfg.Concurrency
	if concurrency > e.cfg.TotalRequests {
		concurrency = e.cfg.TotalRequests
	}

	jobs := make(chan int, e.cfg.TotalRequests)
	var wg sync.WaitGroup

	for i := 0; i < concurrency; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for idx := range jobs {
				select {
				case <-ctx.Done():
					return
				default:
				}

				if rateLimiter != nil {
					if err := rateLimiter.Wait(ctx); err != nil {
						return
					}
				}

				ua := generator.RandomUserAgent()
				headers := make(map[string]string)
				for k, v := range e.cfg.Headers {
					headers[k] = v
				}
				headers["User-Agent"] = ua

				statusCode, respTime, err := e.client.Get(e.cfg.TargetURL, headers)

				result := RequestResult{
					Index:        idx + 1,
					URL:          e.cfg.TargetURL,
					Method:       "GET",
					StatusCode:   statusCode,
					ResponseTime: respTime,
					Success:      err == nil,
					UserAgent:    ua,
					Timestamp:    time.Now(),
				}
				if err != nil {
					result.Error = err.Error()
					e.logger.Warn().Err(err).Int("index", idx+1).Msg("request failed")
				}

				mu.Lock()
				results = append(results, result)
				mu.Unlock()

				c := atomic.AddInt64(&completed, 1)
				elapsed := time.Since(start).Seconds()
				rate := float64(c) / elapsed
				if onProgress != nil {
					onProgress(int(c), e.cfg.TotalRequests, rate)
				}
			}
		}()
	}

	for i := 0; i < e.cfg.TotalRequests; i++ {
		jobs <- i
	}
	close(jobs)
	wg.Wait()

	elapsed := time.Since(start)
	var successful, failed int
	var totalRespTime time.Duration
	for _, r := range results {
		if r.Success {
			successful++
			totalRespTime += r.ResponseTime
		} else {
			failed++
		}
	}

	var avgRespTime time.Duration
	if successful > 0 {
		avgRespTime = totalRespTime / time.Duration(successful)
	}

	summary := RunSummary{
		TotalSent:       len(results),
		Successful:      successful,
		Failed:          failed,
		AvgResponseTime: avgRespTime,
		Duration:        elapsed,
		Results:         results,
	}

	return summary
}

func (e *Engine) Close() {
	if err := e.client.Close(); err != nil {
		e.logger.Warn().Err(err).Msg("failed to close HTTP client")
	}
}

func newGlobalRateLimiter(rateLimit float64) *globalRateLimiter {
	if rateLimit <= 0 {
		return nil
	}
	interval := time.Duration(float64(time.Second) / rateLimit)
	return &globalRateLimiter{
		ticker:   time.NewTicker(interval),
		interval: interval,
	}
}

type globalRateLimiter struct {
	ticker   *time.Ticker
	interval time.Duration
}

func (g *globalRateLimiter) Wait(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-g.ticker.C:
		return nil
	}
}

func (g *globalRateLimiter) Stop() {
	g.ticker.Stop()
}
