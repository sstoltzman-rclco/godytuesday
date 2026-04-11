// Package examples contains integration tests with real TidyTuesday data.
package examples

import (
	"context"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/sstoltzman-rclco/godytuesday"
	"github.com/sstoltzman-rclco/godytuesday/analysis"
	"github.com/sstoltzman-rclco/godytuesday/clean"
	"github.com/sstoltzman-rclco/godytuesday/table"
)

// TestRealDataPipeline loads a real dataset and runs analysis + cleaning on it.
// Skip if no network or GITHUB_TOKEN not set (for CI).
func TestRealDataPipeline(t *testing.T) {
	if os.Getenv("GODYTUESDAY_INTEGRATION") == "" && os.Getenv("GITHUB_TOKEN") == "" {
		t.Skip("set GITHUB_TOKEN or GODYTUESDAY_INTEGRATION=1 for real data tests")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Load Canadian births dataset (2024-01-09) — clean numeric data
	dfs, err := godytuesday.Load(ctx, "2024-01-09")
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	for name, df := range dfs {
		fmt.Printf("\n=== Dataset: %s (%d rows x %d cols) ===\n", name, df.Nrow(), df.Ncol())

		// Summary statistics
		stats, err := analysis.Summary(df)
		if err != nil {
			t.Logf("Summary() skipped for %s: %v", name, err)
			continue
		}
		fmt.Printf("  Numeric columns: %d\n", len(stats))
		for _, s := range stats {
			fmt.Printf("  %s: mean=%.2f, std=%.2f, min=%.2f, max=%.2f\n",
				s.Column, s.Mean, s.Std, s.Min, s.Max)
		}

		// Describe
		described, err := analysis.Describe(df)
		if err == nil {
			fmt.Println("\n  Describe:")
			var buf strings.Builder
			table.New(described).SetStyle(table.StyleUnicode).MaxRows(10).Render(&buf)
			fmt.Print(buf.String())
		}

		// Missing value report
		missing := clean.MissingReport(df)
		fmt.Println("\n  Missing values:")
		var buf2 strings.Builder
		table.New(missing).SetStyle(table.StyleUnicode).Render(&buf2)
		fmt.Print(buf2.String())

		// Correlation
		corr, err := analysis.Correlation(df, analysis.Pearson)
		if err == nil {
			fmt.Printf("\n  Correlation matrix (%d x %d):\n", len(corr.Columns), len(corr.Columns))
			for i, col := range corr.Columns {
				fmt.Printf("    %s: ", col)
				for j := range corr.Columns {
					fmt.Printf("%.3f ", corr.Matrix.At(i, j))
				}
				fmt.Println()
			}
		}

		// Clean: drop NA, remove outliers
		cleaned := clean.DropNA(df)
		fmt.Printf("\n  After DropNA: %d rows (removed %d)\n", cleaned.Nrow(), df.Nrow()-cleaned.Nrow())
	}
}
