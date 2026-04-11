// Example 03: Data Cleaning & Transformation Pipeline
//
// This example demonstrates the clean/ and pipeline/ packages — the data
// engineering backbone of godytuesday. It shows how to handle messy real-world
// data: missing values, outliers, normalization, and how to chain operations
// into reproducible pipelines.
//
// KEY DESIGN DECISIONS:
//   - clean/ functions return new DataFrames — they never mutate in place.
//     This is a deliberate choice mirroring Go's value semantics and making
//     pipelines safe for concurrent fork execution.
//   - Normalize() returns BOTH the transformed DataFrame AND a Scaler object.
//     The Scaler stores the parameters (min, max, mean, std) so you can apply
//     the same normalization to new data (e.g., a test set) and inverse-transform
//     predictions back to original scale. This is critical for ML workflows.
//   - The pipeline/ package wraps clean/ functions as Step objects with a fluent
//     Then() API. Each step is independently testable, and the pipeline records
//     execution timing per step for profiling.
//   - FillStrategy is an enum, not a string — compile-time checking prevents
//     typos like "meann" that would silently fail at runtime.
//
// Run:
//
//	go run ./examples/03_clean_and_transform
package main

import (
	"context"
	"fmt"
	"math"
	"os"
	"time"

	"github.com/go-gota/gota/dataframe"
	"github.com/go-gota/gota/series"

	"github.com/sstoltzman-rclco/godytuesday"
	"github.com/sstoltzman-rclco/godytuesday/clean"
	"github.com/sstoltzman-rclco/godytuesday/pipeline"
	"github.com/sstoltzman-rclco/godytuesday/table"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	// Load a dataset with real missing values
	fmt.Println("Loading NHL data...")
	dfs, err := godytuesday.Load(ctx, "2024-01-09")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	df := dfs["nhl_rosters"]
	if df == nil {
		fmt.Fprintln(os.Stderr, "nhl_rosters not found")
		os.Exit(1)
	}
	fmt.Printf("Raw data: %d rows × %d cols\n\n", df.Nrow(), df.Ncol())

	// ============================================================
	// 1. MISSING VALUE ANALYSIS
	// ============================================================
	// MissingReport returns a DataFrame — you can print it, filter it,
	// or pipe it into further analysis. Everything is DataFrames.
	fmt.Println("=== Missing Value Report ===")
	missing := clean.MissingReport(df)
	table.Print(missing, table.WithTitle("Missing Values"))

	// ============================================================
	// 2. DROP VS FILL: TWO APPROACHES TO MISSING DATA
	// ============================================================
	fmt.Println("\n=== Approach 1: Drop rows with ANY missing values ===")
	dropped := clean.DropNA(df)
	fmt.Printf("  Before: %d rows → After: %d rows (lost %d)\n",
		df.Nrow(), dropped.Nrow(), df.Nrow()-dropped.Nrow())

	// Scoped dropping — only consider specific columns
	fmt.Println("\n=== Approach 2: Drop only if height/weight are missing ===")
	scopedDrop := clean.DropNA(df, clean.WithColumns("height_in_inches", "weight_in_pounds"))
	fmt.Printf("  Before: %d rows → After: %d rows (lost %d)\n",
		df.Nrow(), scopedDrop.Nrow(), df.Nrow()-scopedDrop.Nrow())

	// Fill missing numeric values with the column mean
	fmt.Println("\n=== Approach 3: Fill missing with column mean ===")
	filled, err := clean.FillNA(df, clean.FillMean,
		clean.WithColumns("sweater_number", "height_in_inches", "weight_in_pounds"),
	)
	if err != nil {
		fmt.Fprintf(os.Stderr, "FillNA error: %v\n", err)
	} else {
		filledMissing := clean.MissingReport(filled)
		table.Print(filledMissing,
			table.WithTitle("After Fill (Mean)"),
			table.WithMaxRows(8),
		)
	}

	// ============================================================
	// 3. OUTLIER DETECTION & HANDLING
	// ============================================================
	// Three methods: IQR (robust), Z-Score (parametric), Modified Z-Score (robust+sensitive)
	fmt.Println("\n=== Outlier Detection (IQR method) ===")
	noOutliers, err := clean.RemoveOutliers(scopedDrop, "weight_in_pounds", clean.OutlierIQR)
	if err == nil {
		fmt.Printf("  Before: %d rows → After: %d rows (removed %d outliers)\n",
			scopedDrop.Nrow(), noOutliers.Nrow(), scopedDrop.Nrow()-noOutliers.Nrow())
	}

	// ClipOutliers keeps all rows but caps extreme values at the detection bounds
	fmt.Println("\n=== Outlier Clipping (Z-Score, threshold=3.0) ===")
	clipped, err := clean.ClipOutliers(scopedDrop, "weight_in_pounds", clean.OutlierZScore,
		clean.WithThreshold(3.0), // 3 standard deviations
	)
	if err == nil {
		fmt.Printf("  Rows preserved: %d (values clipped, not removed)\n", clipped.Nrow())
	}

	// ============================================================
	// 4. NORMALIZATION WITH REUSABLE SCALER
	// ============================================================
	// This is where the API really shines for ML workflows.
	// Normalize() returns a Scaler that captures the transformation parameters.
	// You MUST use the same Scaler on your test set to prevent data leakage.
	fmt.Println("\n=== Normalization (Min-Max) ===")

	// Work with a clean numeric subset
	numericDF := createNumericSubset(scopedDrop)
	normalized, scaler, err := clean.Normalize(numericDF, clean.NormMinMax)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Normalize error: %v\n", err)
	} else {
		fmt.Println("  Scaler parameters (saved for test set):")
		for col, params := range scaler.Params {
			fmt.Printf("    %s: min=%.2f, max=%.2f\n", col, params.Min, params.Max)
		}
		fmt.Printf("  Sample normalized values (first 5 rows):\n")
		sub := normalized.Subset([]int{0, 1, 2, 3, 4})
		table.Print(&sub)

		// Inverse transform — recover original scale
		recovered, _ := scaler.InverseTransform(normalized)
		fmt.Printf("\n  Inverse transform (first row):\n")
		recSub := recovered.Subset([]int{0})
		table.Print(&recSub)
	}

	// ============================================================
	// 5. DEDUPLICATION
	// ============================================================
	fmt.Println("\n=== Deduplication ===")
	deduped := clean.Deduplicate(df)
	fmt.Printf("  Before: %d rows → After: %d rows (removed %d duplicates)\n",
		df.Nrow(), deduped.Nrow(), df.Nrow()-deduped.Nrow())

	// ============================================================
	// 6. DATA PIPELINE — COMPOSABLE STEP CHAINS
	// ============================================================
	// The pipeline/ package lets you chain operations with a fluent API.
	// Each step is independently testable and produces timing metrics.
	fmt.Println("\n=== Data Pipeline ===")
	result, err := pipeline.New("nhl-etl").
		Then(pipeline.DropNAStep("height_in_inches", "weight_in_pounds")).
		Then(pipeline.SelectColumnsStep("height_in_inches", "weight_in_pounds", "sweater_number")).
		Then(pipeline.NormalizeStep(clean.NormZScore, "height_in_inches", "weight_in_pounds")).
		Then(pipeline.SortStep("height_in_inches", true)).
		Run(ctx, df)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Pipeline error: %v\n", err)
	} else {
		fmt.Printf("  Pipeline completed in %v\n", result.Duration)
		fmt.Printf("  Step timings:\n")
		for step, dur := range result.StepTimings {
			fmt.Printf("    %-30s %v\n", step, dur)
		}
		fmt.Printf("  Result: %d rows × %d cols\n", result.Final.Nrow(), result.Final.Ncol())
		sub := result.Final.Subset([]int{0, 1, 2, 3, 4})
		table.Print(&sub, table.WithTitle("Pipeline Output (first 5)"))
	}

	// ============================================================
	// 7. CUSTOM PIPELINE STEPS
	// ============================================================
	// ThenFunc lets you inject arbitrary transformations into a pipeline
	// without implementing the Step interface.
	fmt.Println("\n=== Pipeline with Custom Step ===")
	result2, err := pipeline.New("custom-etl").
		Then(pipeline.DropNAStep()).
		Then(pipeline.SelectColumnsStep("height_in_inches", "weight_in_pounds")).
		ThenFunc("compute-bmi", func(_ context.Context, df *dataframe.DataFrame) (*dataframe.DataFrame, error) {
			// Custom step: compute BMI from height and weight
			heights := df.Col("height_in_inches").Float()
			weights := df.Col("weight_in_pounds").Float()
			bmis := make([]float64, len(heights))
			for i := range heights {
				heightM := heights[i] * 0.0254    // inches to meters
				weightKg := weights[i] * 0.453592 // lbs to kg
				if heightM > 0 {
					bmis[i] = weightKg / (heightM * heightM)
				} else {
					bmis[i] = math.NaN()
				}
			}
			result := df.Mutate(series.New(bmis, series.Float, "bmi"))
			return &result, nil
		}).
		Run(ctx, df)

	if err == nil {
		fmt.Printf("  Result: %d rows × %d cols (added BMI column)\n",
			result2.Final.Nrow(), result2.Final.Ncol())
		sub := result2.Final.Subset([]int{0, 1, 2, 3, 4})
		table.Print(&sub, table.WithTitle("With BMI"))
	}

	fmt.Println("\nDone!")
}

func createNumericSubset(df *dataframe.DataFrame) *dataframe.DataFrame {
	sub := df.Select([]string{"height_in_inches", "weight_in_pounds"})
	return &sub
}
