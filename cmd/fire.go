package cmd

import (
	"context"
	"fmt"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/spf13/cobra"
	"cetta-sniper/internal/config"
	"cetta-sniper/internal/engine"
	"cetta-sniper/internal/reporter"
)

var (
	targetURL   string
	numRequests int
	concurrent  int
	rateLimit   float64
	headers     []string
	outputFile  string
	timeout     time.Duration
	insecure    bool
	verbose     bool
)

var fireCmd = &cobra.Command{
	Use:   "fire",
	Short: "Send traffic to target",
	Long:  "Generate HTTP GET traffic to the specified target URL.",
	RunE:  runFire,
}

func init() {
	fireCmd.Flags().StringVarP(&targetURL, "url", "u", "", "Target URL (required)")
	fireCmd.Flags().IntVarP(&numRequests, "number", "n", config.DefaultRequests, "Total number of requests")
	fireCmd.Flags().IntVarP(&concurrent, "concurrent", "c", config.DefaultConcurrency, "Max concurrent in-flight requests")
	fireCmd.Flags().Float64VarP(&rateLimit, "rate", "r", 0, "Rate limit in req/s (0 = unlimited)")
	fireCmd.Flags().StringArrayVarP(&headers, "header", "H", nil, "Custom header \"Key: Value\" (repeatable)")
	fireCmd.Flags().StringVarP(&outputFile, "output", "o", "", "Output file (.json or .csv)")
	fireCmd.Flags().DurationVarP(&timeout, "timeout", "t", config.DefaultTimeout, "Per-request timeout")
	fireCmd.Flags().BoolVarP(&insecure, "insecure", "k", false, "Skip TLS certificate verification")
	fireCmd.Flags().BoolVarP(&verbose, "verbose", "v", false, "Enable debug logging")

	_ = fireCmd.MarkFlagRequired("url")
	rootCmd.AddCommand(fireCmd)
}

func runFire(cmd *cobra.Command, args []string) error {
	cfg := config.New()
	cfg.TargetURL = targetURL
	cfg.TotalRequests = numRequests
	cfg.Concurrency = concurrent
	cfg.RateLimit = rateLimit
	cfg.OutputFile = outputFile
	cfg.Timeout = timeout
	cfg.Insecure = insecure
	cfg.Verbose = verbose

	if len(headers) > 0 {
		parsed, err := config.ParseHeaders(headers)
		if err != nil {
			return err
		}
		cfg.Headers = parsed
	}

	if err := cfg.Validate(); err != nil {
		return err
	}

	logger := config.SetupLogger(verbose)

	r := reporter.New()
	r.PrintBanner(cfg.TargetURL, cfg.TotalRequests, cfg.Concurrency, cfg.RateLimit)

	e := engine.New(cfg, logger)
	defer e.Close()

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	summary := e.Run(ctx, r.UpdateProgress)

	r.PrintSummary(summary)

	if outputFile != "" {
		ext := filepath.Ext(outputFile)
		switch ext {
		case ".json":
			if err := reporter.ExportJSON(outputFile, summary); err != nil {
				return fmt.Errorf("failed to export JSON: %w", err)
			}
			fmt.Printf("Results exported to %s\n", outputFile)
		case ".csv":
			if err := reporter.ExportCSV(outputFile, summary); err != nil {
				return fmt.Errorf("failed to export CSV: %w", err)
			}
			fmt.Printf("Results exported to %s\n", outputFile)
		}
	}

	return nil
}
