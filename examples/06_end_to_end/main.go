// Example 06: End-to-End Analysis — From Raw Data to Insights
//
// This is the capstone example. It demonstrates how all packages compose
// together for a complete data analysis workflow:
//
//   Load → Clean → Analyze → Visualize → Report
//
// KEY DESIGN DECISIONS DEMONSTRATED:
//   - COMPOSABILITY: Every package produces DataFrames or structured results
//     that feed naturally into the next package. There's no impedance mismatch.
//   - IMMUTABILITY: Each transformation returns a new DataFrame. The original
//     data is never modified. This makes it safe to branch pipelines.
//   - OPTIONS EVERYWHERE: Every function has sensible defaults but accepts
//     options for customization. Zero-config works; full-config is available.
//   - SEPARATION OF CONCERNS: Loading (godytuesday), cleaning (clean),
//     analysis (analysis), visualization (viz), and reporting (report) are
//     independent packages. You use only what you need.
//   - REPRODUCIBILITY: WithSeed() on splits, caching on loads, and immutable
//     transforms mean re-running produces identical results.
//
// Run:
//
//	go run ./examples/06_end_to_end
package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/go-gota/gota/dataframe"
	"gonum.org/v1/gonum/mat"

	"github.com/sstoltzman-rclco/godytuesday"
	"github.com/sstoltzman-rclco/godytuesday/analysis"
	"github.com/sstoltzman-rclco/godytuesday/clean"
	"github.com/sstoltzman-rclco/godytuesday/ml"
	"github.com/sstoltzman-rclco/godytuesday/pipeline"
	"github.com/sstoltzman-rclco/godytuesday/report"
	"github.com/sstoltzman-rclco/godytuesday/table"
	"github.com/sstoltzman-rclco/godytuesday/viz"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()

	outDir := "/tmp/godytuesday_e2e"
	os.MkdirAll(outDir, 0o755)

	// ============================================================
	// PHASE 1: DISCOVERY — What data is available?
	// ============================================================
	fmt.Println("╔══════════════════════════════════════════╗")
	fmt.Println("║  PHASE 1: Discovery                      ║")
	fmt.Println("╚══════════════════════════════════════════╝")

	datasets, err := godytuesday.Datasets(ctx, 2024)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error listing datasets: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("Found %d datasets for 2024\n", len(datasets))
	for i, d := range datasets[:5] {
		fmt.Printf("  %d. %s\n", i+1, d.Date)
	}
	fmt.Println("  ...")

	// ============================================================
	// PHASE 2: LOAD — Fetch the data
	// ============================================================
	fmt.Println("\n╔══════════════════════════════════════════╗")
	fmt.Println("║  PHASE 2: Load & Inspect                 ║")
	fmt.Println("╚══════════════════════════════════════════╝")

	dfs, err := godytuesday.Load(ctx, "2024-01-09",
		godytuesday.WithCache(true), // Default, but explicit for clarity
	)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Load error: %v\n", err)
		os.Exit(1)
	}

	for name, df := range dfs {
		fmt.Printf("\n  %s: %d rows × %d cols\n", name, df.Nrow(), df.Ncol())
		table.Print(df, table.WithMaxRows(3), table.WithTitle(name))
	}

	// Focus on the richest dataset
	df := dfs["nhl_rosters"]
	if df == nil {
		for _, v := range dfs {
			df = v
			break
		}
	}

	// ============================================================
	// PHASE 3: CLEAN — Handle data quality issues
	// ============================================================
	fmt.Println("\n╔══════════════════════════════════════════╗")
	fmt.Println("║  PHASE 3: Clean & Transform              ║")
	fmt.Println("╚══════════════════════════════════════════╝")

	// Step 3a: Assess data quality
	missing := clean.MissingReport(df)
	fmt.Println("\n  Missing values:")
	table.Print(missing)

	// Step 3b: Build a reproducible cleaning pipeline
	pipeResult, err := pipeline.New("nhl-cleaning").
		Then(pipeline.DropNAStep("height_in_inches", "weight_in_pounds")).
		Then(pipeline.SelectColumnsStep(
			"position_type", "height_in_inches", "weight_in_pounds",
			"height_in_centimeters", "weight_in_kilograms",
		)).
		Run(ctx, df)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Pipeline error: %v\n", err)
		os.Exit(1)
	}

	cleaned := pipeResult.Final
	fmt.Printf("\n  Cleaned: %d rows × %d cols (pipeline took %v)\n",
		cleaned.Nrow(), cleaned.Ncol(), pipeResult.Duration)

	// Step 3c: Remove outliers
	noOutliers, err := clean.RemoveOutliers(cleaned, "weight_in_pounds", clean.OutlierIQR)
	if err == nil {
		fmt.Printf("  After outlier removal: %d rows (removed %d)\n",
			noOutliers.Nrow(), cleaned.Nrow()-noOutliers.Nrow())
		cleaned = noOutliers
	}

	// ============================================================
	// PHASE 4: ANALYZE — Extract insights
	// ============================================================
	fmt.Println("\n╔══════════════════════════════════════════╗")
	fmt.Println("║  PHASE 4: Statistical Analysis           ║")
	fmt.Println("╚══════════════════════════════════════════╝")

	// Summary statistics
	described, err := analysis.Describe(cleaned)
	if err == nil {
		fmt.Println("\n  Summary Statistics:")
		table.Print(described)
	}

	// Correlation analysis
	corr, err := analysis.Correlation(cleaned, analysis.Pearson)
	if err == nil {
		fmt.Println("\n  Correlation Matrix (Pearson):")
		fmt.Printf("  %-25s", "")
		for _, c := range corr.Columns {
			fmt.Printf("%-15s", c[:min(14, len(c))])
		}
		fmt.Println()
		for i, c := range corr.Columns {
			fmt.Printf("  %-25s", c[:min(24, len(c))])
			for j := range corr.Columns {
				fmt.Printf("%-15.3f", corr.Matrix.At(i, j))
			}
			fmt.Println()
		}
	}

	// Hypothesis test: are forwards and defensemen different heights?
	fmt.Println("\n  Hypothesis: Height differs by position type?")
	anovaResult, err := analysis.ANOVA(cleaned, "height_in_inches", "position_type")
	if err == nil {
		fmt.Printf("    ANOVA F-statistic: %.4f\n", anovaResult.Statistic)
		fmt.Printf("    P-value:           %.6f\n", anovaResult.PValue)
		fmt.Printf("    Significant:       %v (α=%.2f)\n", anovaResult.Significant, anovaResult.Alpha)
	}

	// ============================================================
	// PHASE 5: VISUALIZE — Create charts
	// ============================================================
	fmt.Println("\n╔══════════════════════════════════════════╗")
	fmt.Println("║  PHASE 5: Visualization                  ║")
	fmt.Println("╚══════════════════════════════════════════╝")

	charts := []struct {
		name string
		fn   func() error
	}{
		{"Scatter: Height vs Weight", func() error {
			return viz.SaveScatterHTML(outDir+"/scatter.html", cleaned,
				"height_in_inches", "weight_in_pounds",
				viz.ChartOption{Title: "Height vs Weight", XLabel: "Height (in)", YLabel: "Weight (lbs)"})
		}},
		{"Histogram: Weight Distribution", func() error {
			return viz.SaveHistogramHTML(outDir+"/histogram.html", cleaned,
				"weight_in_pounds", 25,
				viz.ChartOption{Title: "Weight Distribution"})
		}},
		{"Box Plot: Weight by Position", func() error {
			return viz.SaveBoxPlotHTML(outDir+"/boxplot.html", cleaned,
				"position_type", "weight_in_pounds",
				viz.ChartOption{Title: "Weight by Position Type"})
		}},
		{"Bar: Position Counts", func() error {
			vc, err := analysis.ValueCounts(cleaned, "position_type")
			if err != nil {
				return err
			}
			return viz.SaveBarHTML(outDir+"/bar.html", vc, "value", "count",
				viz.ChartOption{Title: "Players by Position"})
		}},
	}

	for _, c := range charts {
		if err := c.fn(); err != nil {
			fmt.Printf("  ✗ %s: %v\n", c.name, err)
		} else {
			fmt.Printf("  ✓ %s\n", c.name)
		}
	}

	// ============================================================
	// PHASE 6: MODEL — Predict weight from height
	// ============================================================
	fmt.Println("\n╔══════════════════════════════════════════╗")
	fmt.Println("║  PHASE 6: Machine Learning               ║")
	fmt.Println("╚══════════════════════════════════════════╝")

	split, err := ml.TrainTestSplit(*cleaned,
		[]string{"height_in_inches"}, "weight_in_pounds",
		ml.WithTestSize(0.2), ml.WithSeed(42),
	)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Split error: %v\n", err)
	} else {
		model := ml.NewLinearRegression()
		yTrainMat := mat.NewDense(len(split.YTrain), 1, split.YTrain)
		model.Fit(split.XTrain, yTrainMat)

		preds, _ := model.Predict(split.XTest)
		coefs, _ := ml.Coefficients(model)

		fmt.Printf("  Linear Regression:\n")
		fmt.Printf("    Each inch of height ≈ %.1f lbs\n", coefs.Coefficients[0])
		fmt.Printf("    R² = %.4f\n", coefs.RSquared)

		// Cross-validate
		meanAcc, stdAcc, _ := ml.CrossValidate(ml.NewLinearRegression(), split.XTrain, split.YTrain, 5)
		fmt.Printf("    5-Fold CV: %.4f ± %.4f\n", meanAcc, stdAcc)

		// Clustering
		clusterData := createMatrix(cleaned)
		if clusterData != nil {
			kmeans := ml.NewKMeans(3, ml.WithKMeansSeed(42))
			cResult, err := kmeans.Fit(clusterData)
			if err == nil {
				fmt.Printf("  K-Means (k=3): inertia=%.0f\n", cResult.Inertia)
			}
		}
		_ = preds
	}

	// ============================================================
	// PHASE 7: REPORT — Generate comprehensive output
	// ============================================================
	fmt.Println("\n╔══════════════════════════════════════════╗")
	fmt.Println("║  PHASE 7: Report Generation              ║")
	fmt.Println("╚══════════════════════════════════════════╝")

	// Auto-EDA — the one-liner that does it all
	rpt, err := report.AutoEDA(ctx, cleaned, "NHL Player Analysis — End-to-End")
	if err != nil {
		fmt.Fprintf(os.Stderr, "AutoEDA error: %v\n", err)
	} else {
		reportPath := outDir + "/full_report.html"
		if err := report.SaveHTML(rpt, reportPath); err != nil {
			fmt.Fprintf(os.Stderr, "SaveHTML error: %v\n", err)
		} else {
			fmt.Printf("  Full report: %s\n", reportPath)
		}
	}

	// Custom report with ReportBuilder
	customRpt, err := report.NewReportBuilder("Custom NHL Analysis",
		report.WithMaxTableRows(20),
	).
		AddOverview(cleaned).
		AddSummaryStats(cleaned).
		AddCorrelations(cleaned).
		AddMissingValues(cleaned).
		AddTable("Position Counts", func() *dataframe.DataFrame {
			vc, _ := analysis.ValueCounts(cleaned, "position_type")
			return vc
		}()).
		Build(ctx)

	if err == nil {
		customPath := outDir + "/custom_report.html"
		report.SaveHTML(customRpt, customPath)
		fmt.Printf("  Custom report: %s\n", customPath)
	}

	// ============================================================
	// DONE
	// ============================================================
	fmt.Printf("\n╔══════════════════════════════════════════╗\n")
	fmt.Printf("║  Complete! Output: %-21s ║\n", outDir)
	fmt.Println("╚══════════════════════════════════════════╝")
	fmt.Println("\nOpen .html files in a browser for interactive exploration.")
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func createMatrix(df *dataframe.DataFrame) *mat.Dense {
	sub := df.Select([]string{"height_in_inches", "weight_in_pounds"})
	m, err := ml.DataFrameToMat(sub)
	if err != nil {
		return nil
	}
	return m
}

// Ensure imports are used
var _ dataframe.DataFrame
var _ *mat.Dense
