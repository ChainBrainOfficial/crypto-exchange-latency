package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// mergeAndPrint reads JSON probe results matching the glob pattern and prints a comparison table.
func mergeAndPrint(pattern string) error {
	files, err := filepath.Glob(pattern)
	if err != nil {
		return fmt.Errorf("invalid glob pattern: %w", err)
	}
	if len(files) == 0 {
		return fmt.Errorf("no files matched pattern %q", pattern)
	}

	var reports []ProbeReport
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			fmt.Fprintf(os.Stderr, "warn: skipping %s: %v\n", f, err)
			continue
		}
		var report ProbeReport
		if err := json.Unmarshal(data, &report); err != nil {
			fmt.Fprintf(os.Stderr, "warn: skipping %s: %v\n", f, err)
			continue
		}
		reports = append(reports, report)
	}

	if len(reports) == 0 {
		return fmt.Errorf("no valid reports found")
	}

	// Collect all (exchange, region, result) tuples
	type row struct {
		exchange string
		region   string
		result   ProbeResult
	}
	var rows []row
	for _, r := range reports {
		for _, res := range r.Results {
			rows = append(rows, row{
				exchange: res.Exchange,
				region:   r.Hostname,
				result:   res,
			})
		}
	}

	// Sort by exchange, then by P50 (fastest region first)
	sort.Slice(rows, func(i, j int) bool {
		if rows[i].exchange != rows[j].exchange {
			return rows[i].exchange < rows[j].exchange
		}
		return rows[i].result.P50Ms < rows[j].result.P50Ms
	})

	// Print table
	fmt.Printf("%-12s %-24s %8s %8s %8s %8s\n",
		"Exchange", "Region", "Avg", "P50", "P95", "Samples")
	fmt.Println(strings.Repeat("-", 72))

	for _, r := range rows {
		fmt.Printf("%-12s %-24s %7.1fms %7.1fms %7.1fms %5d/%d\n",
			r.exchange, r.region,
			r.result.AvgMs, r.result.P50Ms, r.result.P95Ms,
			r.result.Samples, r.result.Iterations)
	}

	return nil
}
