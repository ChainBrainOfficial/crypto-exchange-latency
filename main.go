package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"
)

func main() {
	iterations := flag.Int("iterations", 20, "Requests per endpoint")
	timeout := flag.Duration("timeout", 10*time.Second, "Per-request timeout")
	output := flag.String("output", "table", "Output format: json or table")
	exchangeFilter := flag.String("exchanges", "all", "Comma-separated exchange list or \"all\"")
	merge := flag.String("merge", "", "Glob pattern for JSON files to merge into comparison table")
	flag.Parse()

	// Merge mode
	if *merge != "" {
		if err := mergeAndPrint(*merge); err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}
		return
	}

	// Filter endpoints
	endpoints := filterEndpoints(defaultEndpoints, *exchangeFilter)
	if len(endpoints) == 0 {
		fmt.Fprintf(os.Stderr, "error: no endpoints matched filter %q\n", *exchangeFilter)
		os.Exit(1)
	}

	ctx := context.Background()
	hostname, _ := os.Hostname()

	report := ProbeReport{
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Hostname:  hostname,
	}

	for _, ep := range endpoints {
		if *output == "table" {
			fmt.Fprintf(os.Stderr, "Probing %s (%s) — %d iterations...\n", ep.Exchange, ep.Name, *iterations)
		}
		result := ProbeExchange(ctx, ep, *iterations, *timeout)
		report.Results = append(report.Results, result)
	}

	switch *output {
	case "json":
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		enc.Encode(report)
	default:
		printTable(report)
	}
}

func filterEndpoints(endpoints []ExchangeEndpoint, filter string) []ExchangeEndpoint {
	if filter == "all" || filter == "" {
		return endpoints
	}
	allowed := make(map[string]bool)
	for _, name := range strings.Split(filter, ",") {
		allowed[strings.TrimSpace(strings.ToLower(name))] = true
	}
	var filtered []ExchangeEndpoint
	for _, ep := range endpoints {
		if allowed[ep.Exchange] {
			filtered = append(filtered, ep)
		}
	}
	return filtered
}

func printTable(report ProbeReport) {
	fmt.Printf("\nLatency Probe — %s (%s)\n\n", report.Hostname, report.Timestamp)
	fmt.Printf("%-12s %-34s %8s %8s %8s %8s %9s\n",
		"Exchange", "Endpoint", "Avg", "P50", "P95", "P99", "Samples")
	fmt.Println(strings.Repeat("-", 91))

	for _, r := range report.Results {
		fmt.Printf("%-12s %-34s %7.1fms %7.1fms %7.1fms %7.1fms %5d/%d\n",
			r.Exchange, r.Endpoint,
			r.AvgMs, r.P50Ms, r.P95Ms, r.P99Ms,
			r.Samples, r.Iterations)
	}
	fmt.Println()
}
