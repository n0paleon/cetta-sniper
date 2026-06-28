package cmd

import (
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "cettasniper",
	Short: "High-volume HTTP traffic generator for authorized testing",
	Long: `CettaSniper v0.1.0 — Authorized Testing Only

A CLI tool for generating high-volume HTTP GET traffic to authorized
targets for security testing and resilience evaluation.

DISCLAIMER: This tool is built for authorized testing and security
research only. Users are responsible for ensuring they have permission
to test any target systems.`,
}

func Execute() error {
	return rootCmd.Execute()
}
