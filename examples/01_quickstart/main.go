// Example 01: Quickstart — Load, Explore, Report
//
// This example demonstrates the simplest path from zero to insight:
// load a real TidyTuesday dataset, run automated exploratory data analysis,
// and generate a professional HTML report — all in under 20 lines of code.
//
// KEY DESIGN DECISIONS:
//   - context.Context is the first parameter on every network call — this lets
//     you set timeouts, cancel long-running operations, and integrate with
//     servers or CLI signal handlers.
//   - Load() returns map[string]*dataframe.DataFrame because many TidyTuesday
//     weeks ship multiple CSV files. The map key is the filename without extension.
//   - AutoEDA is a single function that orchestrates analysis/, clean/, and table/
//     internally — you don't need to learn every sub-package to get value.
//
// Run:
//
//	go run ./examples/01_quickstart
package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/sstoltzman-rclco/godytuesday"
	"github.com/sstoltzman-rclco/godytuesday/report"
	"github.com/sstoltzman-rclco/godytuesday/table"
)

func main() {
	// Every network call uses context.Context for timeout/cancellation control.
	// This is a deliberate Go convention — if you're building a web server,
	// you'd pass the request context here instead.
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	// --- Step 1: Load a TidyTuesday dataset ---
	// Dates must be Tuesdays in YYYY-MM-DD format (validated at call time).
	// The library auto-caches to ~/.godytuesday/cache/ so repeat calls are instant.
	fmt.Println("Loading Canadian births dataset (2024-01-09)...")
	dfs, err := godytuesday.Load(ctx, "2024-01-09")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	// --- Step 2: Explore what we got ---
	// Load returns a map because TidyTuesday weeks often have multiple files.
	// Each value is a *dataframe.DataFrame from the gota library.
	fmt.Printf("\nLoaded %d dataset(s):\n", len(dfs))
	for name, df := range dfs {
		fmt.Printf("  %s: %d rows × %d cols\n", name, df.Nrow(), df.Ncol())

		// table.Print is the fastest way to see data in the terminal.
		// It supports Unicode box-drawing, ASCII, and Markdown styles.
		table.Print(df,
			table.WithTitle(name),
			table.WithMaxRows(5), // Truncate large datasets
		)
		fmt.Println()
	}

	// --- Step 3: Generate an auto-EDA report ---
	// AutoEDA orchestrates the analysis/, clean/, and table/ packages internally.
	// One call → a complete HTML report with summary stats, correlations,
	// distributions, and missing value analysis.
	for name, df := range dfs {
		rpt, err := report.AutoEDA(ctx, df, fmt.Sprintf("TidyTuesday: %s", name))
		if err != nil {
			fmt.Fprintf(os.Stderr, "AutoEDA error for %s: %v\n", name, err)
			continue
		}

		outPath := fmt.Sprintf("/tmp/%s_report.html", name)
		if err := report.SaveHTML(rpt, outPath); err != nil {
			fmt.Fprintf(os.Stderr, "SaveHTML error: %v\n", err)
			continue
		}
		fmt.Printf("Report saved: %s\n", outPath)
	}

	fmt.Println("\nDone! Open the HTML reports in a browser for full interactive analysis.")
}
