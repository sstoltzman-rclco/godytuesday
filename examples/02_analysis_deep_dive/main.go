// Example 02: Deep Statistical Analysis
//
// This example demonstrates the analysis/ package in depth — summary statistics,
// correlation matrices, hypothesis testing, and how they compose together.
//
// KEY DESIGN DECISIONS:
//   - The analysis package works with *dataframe.DataFrame as its lingua franca.
//     Every function accepts a DataFrame and returns structured results.
//   - AnalysisOption uses the functional options pattern — same pattern as the
//     root package's Option. This gives zero-config defaults with opt-in control.
//   - WithColumns() lets you scope any operation to specific columns without
//     filtering the DataFrame first — less mutation, cleaner pipelines.
//   - CorrelationMatrix wraps gonum's mat.Dense but exposes a Get(col1, col2)
//     method so you never have to remember column index positions.
//   - Hypothesis tests return TestResult with a .Significant boolean computed
//     at the configured alpha level — you don't have to compare p-values manually.
//
// Run:
//
//	go run ./examples/02_analysis_deep_dive
package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/sstoltzman-rclco/godytuesday"
	"github.com/sstoltzman-rclco/godytuesday/analysis"
	"github.com/sstoltzman-rclco/godytuesday/table"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	fmt.Println("Loading NHL rosters dataset...")
	dfs, err := godytuesday.Load(ctx, "2024-01-09")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	// Use the NHL rosters dataset — it's large and has interesting numerics
	df, ok := dfs["nhl_rosters"]
	if !ok {
		// Fall back to whatever's available
		for _, v := range dfs {
			df = v
			break
		}
	}

	fmt.Printf("Dataset: %d rows × %d cols\n\n", df.Nrow(), df.Ncol())

	// ============================================================
	// 1. SUMMARY STATISTICS
	// ============================================================
	// Summary() returns []SummaryStats — one per numeric column.
	// Non-numeric columns (strings, bools) are automatically skipped.
	fmt.Println("=== Summary Statistics ===")
	stats, err := analysis.Summary(df)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Summary error: %v\n", err)
		os.Exit(1)
	}
	for _, s := range stats {
		fmt.Printf("  %-25s  mean=%-12.2f  std=%-12.2f  min=%-10.0f  max=%-10.0f  skew=%.3f\n",
			s.Column, s.Mean, s.Std, s.Min, s.Max, s.Skewness)
	}

	// ============================================================
	// 2. DESCRIBE (pandas-style)
	// ============================================================
	// Describe() returns a *dataframe.DataFrame so you can pipe it into
	// table.Print or further analysis — it's DataFrames all the way down.
	fmt.Println("\n=== Describe (pandas-style) ===")
	described, err := analysis.Describe(df)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Describe error: %v\n", err)
	} else {
		table.Print(described, table.WithTitle("describe()"))
	}

	// ============================================================
	// 3. SCOPED ANALYSIS WITH WithColumns()
	// ============================================================
	// Instead of subsetting the DataFrame, pass WithColumns() to limit
	// which columns are analyzed. This avoids mutation.
	fmt.Println("\n=== Scoped Analysis (height + weight only) ===")
	bodyStats, err := analysis.Summary(df,
		analysis.WithColumns("height_in_inches", "weight_in_pounds"),
	)
	if err == nil {
		for _, s := range bodyStats {
			fmt.Printf("  %s: Q1=%.1f, Median=%.1f, Q3=%.1f, IQR=%.1f\n",
				s.Column, s.Q1, s.Median, s.Q3, s.IQR)
		}
	}

	// ============================================================
	// 4. CORRELATION MATRIX
	// ============================================================
	// Supports Pearson, Spearman, and Kendall methods.
	// Returns a CorrelationMatrix with a .Get(col1, col2) accessor
	// so you never need to track column indices.
	fmt.Println("\n=== Correlation Matrix (Pearson) ===")
	corr, err := analysis.Correlation(df, analysis.Pearson,
		analysis.WithColumns("height_in_inches", "weight_in_pounds", "sweater_number"),
	)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Correlation error: %v\n", err)
	} else {
		// Print the matrix
		fmt.Printf("  %-20s", "")
		for _, col := range corr.Columns {
			fmt.Printf("%-22s", col)
		}
		fmt.Println()
		for i, col := range corr.Columns {
			fmt.Printf("  %-20s", col)
			for j := range corr.Columns {
				fmt.Printf("%-22.4f", corr.Matrix.At(i, j))
			}
			fmt.Println()
		}

		// Named lookups are cleaner than index-based access
		r, _ := corr.Get("height_in_inches", "weight_in_pounds")
		fmt.Printf("\n  Height-Weight correlation: r = %.4f\n", r)
	}

	// ============================================================
	// 5. SPEARMAN RANK CORRELATION
	// ============================================================
	// For non-linear monotonic relationships, Spearman is more robust.
	// Same API, just swap the method constant.
	fmt.Println("\n=== Spearman Rank Correlation ===")
	spCorr, err := analysis.Correlation(df, analysis.Spearman,
		analysis.WithColumns("height_in_inches", "weight_in_pounds"),
	)
	if err == nil {
		r, _ := spCorr.Get("height_in_inches", "weight_in_pounds")
		fmt.Printf("  Spearman(height, weight) = %.4f\n", r)
	}

	// ============================================================
	// 6. VALUE COUNTS
	// ============================================================
	// Returns a DataFrame with "value" and "count" columns, sorted by
	// frequency descending. Useful for categorical exploration.
	fmt.Println("\n=== Value Counts: position_type ===")
	vc, err := analysis.ValueCounts(df, "position_type")
	if err == nil {
		table.Print(vc)
	}

	// ============================================================
	// 7. HYPOTHESIS TESTING
	// ============================================================
	// All tests return TestResult with .Significant computed at alpha.
	// Default alpha = 0.05; override with WithAlpha().

	// T-Test: compare heights of forwards vs defensemen
	fmt.Println("\n=== T-Test: Height by Position ===")
	// We'd need to filter the DataFrame for a proper t-test by group,
	// but we can compare two numeric columns directly:
	result, err := analysis.TTest(df, "height_in_inches", "weight_in_pounds",
		analysis.WithAlpha(0.01), // Stricter significance level
	)
	if err == nil {
		fmt.Printf("  Test:       %s\n", result.TestName)
		fmt.Printf("  Statistic:  %.4f\n", result.Statistic)
		fmt.Printf("  P-Value:    %.6f\n", result.PValue)
		fmt.Printf("  DF:         %.1f\n", result.DegreesOfFreedom)
		fmt.Printf("  Significant at α=%.2f: %v\n", result.Alpha, result.Significant)
	}

	// One-Sample T-Test: is average height 72 inches?
	fmt.Println("\n=== One-Sample T-Test: Mean Height = 72? ===")
	result1, err := analysis.OneSampleTTest(df, "height_in_inches", 72.0)
	if err == nil {
		fmt.Printf("  t = %.4f, p = %.6f, significant = %v\n",
			result1.Statistic, result1.PValue, result1.Significant)
	}

	fmt.Println("\nDone!")
}
