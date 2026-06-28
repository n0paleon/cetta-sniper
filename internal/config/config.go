package config

import (
	"fmt"
	"net/url"
	"path/filepath"
	"strings"
	"time"
)

const (
	DefaultRequests   = 100
	MaxRequests       = 100000
	DefaultConcurrency = 10
	DefaultTimeout    = 30 * time.Second
)

type Config struct {
	TargetURL    string
	TotalRequests int
	Concurrency  int
	RateLimit    float64
	Insecure     bool
	Headers      map[string]string
	OutputFile   string
	Timeout      time.Duration
	Verbose      bool
}

func New() *Config {
	return &Config{
		TotalRequests: DefaultRequests,
		Concurrency:  DefaultConcurrency,
		Timeout:      DefaultTimeout,
		Headers:      make(map[string]string),
	}
}

func (c *Config) Validate() error {
	if c.TargetURL == "" {
		return fmt.Errorf("Error: --url is required")
	}

	u, err := url.Parse(c.TargetURL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return fmt.Errorf("Error: invalid URL %q: must start with http:// or https://", c.TargetURL)
	}

	if c.TotalRequests <= 0 {
		return fmt.Errorf("Error: --number must be greater than 0")
	}

	if c.TotalRequests > MaxRequests {
		return fmt.Errorf("Error: --number must be 100,000 or fewer")
	}

	if c.Concurrency <= 0 {
		return fmt.Errorf("Error: --concurrent must be greater than 0")
	}

	if c.RateLimit < 0 {
		return fmt.Errorf("Error: --rate must be 0 or greater")
	}

	if c.Timeout <= 0 {
		return fmt.Errorf("Error: --timeout must be a positive duration (e.g., 10s, 500ms)")
	}

	if c.OutputFile != "" {
		ext := strings.ToLower(filepath.Ext(c.OutputFile))
		if ext != ".json" && ext != ".csv" {
			return fmt.Errorf("Error: output file must end in .json or .csv")
		}
	}

	for key := range c.Headers {
		if strings.TrimSpace(key) == "" {
			return fmt.Errorf("Error: invalid header: key must not be empty")
		}
	}

	if c.Concurrency > c.TotalRequests {
		c.Concurrency = c.TotalRequests
	}

	return nil
}

func ParseHeaders(rawHeaders []string) (map[string]string, error) {
	headers := make(map[string]string)
	for _, h := range rawHeaders {
		idx := strings.Index(h, ":")
		if idx <= 0 {
			return nil, fmt.Errorf("Error: invalid header %q; expected \"Key: Value\"", h)
		}
		key := strings.TrimSpace(h[:idx])
		value := strings.TrimSpace(h[idx+1:])
		if key == "" {
			return nil, fmt.Errorf("Error: invalid header %q; key must not be empty", h)
		}
		headers[key] = value
	}
	return headers, nil
}
