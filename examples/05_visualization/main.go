// Example 05: Visualization — Static & Interactive Charts
//
// This example demonstrates the viz/ package — creating publication-quality
// SVG charts and interactive HTML dashboards from DataFrames.
//
// KEY DESIGN DECISIONS:
//   - Two backends, one mental model. Static charts (SVG/PNG) use gonum/plot
//     under the hood; interactive charts (HTML) use go-echarts. You choose at
//     call time via the Format parameter or by calling ScatterHTML vs Scatter.
//   - ChartOption is a struct, not functional options. This is intentional —
//     chart configuration is shallow (title, size, labels) and doesn't benefit
//     from the extensibility of functional options. A struct literal is clearer:
//       ChartOption{Title: "My Chart", Width: 1200}
//   - The Save* convenience functions (SaveScatterSVG, SaveLineHTML, etc.)
//     handle file creation so you never deal with os.Create + defer Close.
//   - Charts write to io.Writer — this means you can render to bytes.Buffer
//     for embedding in reports, to os.Stdout for piping, or to http.ResponseWriter
//     for web servers.
//   - Themes are value types (Theme struct), not interfaces, so they compose
//     with simple struct embedding or field override.
//
// Run:
//
//	go run ./examples/05_visualization
//
// Then open the generated HTML files in a browser for interactive charts.
package main

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"time"

	"github.com/sstoltzman-rclco/godytuesday"
	"github.com/sstoltzman-rclco/godytuesday/analysis"
	"github.com/sstoltzman-rclco/godytuesday/clean"
	"github.com/sstoltzman-rclco/godytuesday/viz"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	fmt.Println("Loading data for visualization...")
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

	// Clean for better charts
	cleaned := clean.DropNA(df, clean.WithColumns("height_in_inches", "weight_in_pounds"))
	fmt.Printf("Working with %d rows\n\n", cleaned.Nrow())

	outDir := "/tmp/godytuesday_charts"
	os.MkdirAll(outDir, 0o755)

	// ============================================================
	// 1. SCATTER PLOT — Static SVG
	// ============================================================
	// The static backend (gonum/plot) produces publication-quality vector graphics.
	// SVG is perfect for papers, reports, and embedding in web pages.
	fmt.Println("=== Scatter Plot (SVG) ===")
	err = viz.SaveScatterSVG(
		outDir+"/scatter_height_weight.svg",
		cleaned, "height_in_inches", "weight_in_pounds",
		viz.ChartOption{
			Title:  "NHL Players: Height vs Weight",
			XLabel: "Height (inches)",
			YLabel: "Weight (pounds)",
			Width:  1000,
			Height: 600,
		},
	)
	if err != nil {
		fmt.Fprintf(os.Stderr, "  SVG error: %v\n", err)
	} else {
		fmt.Printf("  Saved: %s/scatter_height_weight.svg\n", outDir)
	}

	// ============================================================
	// 2. SCATTER PLOT — Interactive HTML
	// ============================================================
	// The HTML backend (go-echarts) creates interactive charts with
	// hover tooltips, zoom, pan, and data point inspection.
	fmt.Println("\n=== Scatter Plot (Interactive HTML) ===")
	err = viz.SaveScatterHTML(
		outDir+"/scatter_interactive.html",
		cleaned, "height_in_inches", "weight_in_pounds",
		viz.ChartOption{
			Title:  "NHL Players: Height vs Weight (Interactive)",
			XLabel: "Height",
			YLabel: "Weight",
		},
	)
	if err != nil {
		fmt.Fprintf(os.Stderr, "  HTML error: %v\n", err)
	} else {
		fmt.Printf("  Saved: %s/scatter_interactive.html (open in browser!)\n", outDir)
	}

	// ============================================================
	// 3. HISTOGRAM — Distribution Analysis
	// ============================================================
	fmt.Println("\n=== Histogram (SVG) ===")
	err = viz.SaveHistogramSVG(
		outDir+"/histogram_weight.svg",
		cleaned, "weight_in_pounds", 25,
		viz.ChartOption{
			Title:  "Weight Distribution of NHL Players",
			XLabel: "Weight (lbs)",
			YLabel: "Count",
		},
	)
	if err == nil {
		fmt.Printf("  Saved: %s/histogram_weight.svg\n", outDir)
	}

	// Interactive histogram
	err = viz.SaveHistogramHTML(
		outDir+"/histogram_interactive.html",
		cleaned, "weight_in_pounds", 20,
		viz.ChartOption{Title: "Weight Distribution (Interactive)"},
	)
	if err == nil {
		fmt.Printf("  Saved: %s/histogram_interactive.html\n", outDir)
	}

	// ============================================================
	// 4. LINE CHART — Trends Over Time
	// ============================================================
	fmt.Println("\n=== Line Chart (Interactive) ===")

	// Use births data for a time series
	if births, ok := dfs["canada_births_1991_2022"]; ok {
		err = viz.SaveLineHTML(
			outDir+"/line_births.html",
			births, "year", "births",
			viz.ChartOption{
				Title:  "Canadian Births Over Time",
				XLabel: "Year",
				YLabel: "Births",
			},
		)
		if err == nil {
			fmt.Printf("  Saved: %s/line_births.html\n", outDir)
		}

		// SVG version
		err = viz.SaveLineSVG(
			outDir+"/line_births.svg",
			births, "year", "births",
			viz.ChartOption{
				Title:  "Canadian Births Over Time",
				XLabel: "Year",
				YLabel: "Monthly Births",
				Width:  1200,
				Height: 500,
			},
		)
		if err == nil {
			fmt.Printf("  Saved: %s/line_births.svg\n", outDir)
		}
	}

	// ============================================================
	// 5. BAR CHART — Categorical Comparison
	// ============================================================
	fmt.Println("\n=== Bar Chart ===")
	// Use value counts for a bar chart
	vc, err := analysis.ValueCounts(cleaned, "position_type")
	if err == nil {
		err = viz.SaveBarHTML(
			outDir+"/bar_positions.html",
			vc, "value", "count",
			viz.ChartOption{
				Title:  "NHL Players by Position Type",
				XLabel: "Position",
				YLabel: "Count",
			},
		)
		if err == nil {
			fmt.Printf("  Saved: %s/bar_positions.html\n", outDir)
		}
	}

	// ============================================================
	// 6. BOX PLOT — Distribution by Group
	// ============================================================
	fmt.Println("\n=== Box Plot ===")
	err = viz.SaveBoxPlotHTML(
		outDir+"/boxplot_weight_by_position.html",
		cleaned, "position_type", "weight_in_pounds",
		viz.ChartOption{
			Title:  "Weight Distribution by Position",
			XLabel: "Position Type",
			YLabel: "Weight (lbs)",
		},
	)
	if err == nil {
		fmt.Printf("  Saved: %s/boxplot_weight_by_position.html\n", outDir)
	}

	// ============================================================
	// 7. RENDERING TO BUFFER (for embedding)
	// ============================================================
	// All chart functions write to io.Writer — you can render to a buffer
	// for embedding in HTML reports, emails, or API responses.
	fmt.Println("\n=== Render to Buffer ===")
	var buf bytes.Buffer
	err = viz.Scatter(cleaned, "height_in_inches", "weight_in_pounds",
		&buf, viz.SVG,
		viz.ChartOption{Title: "Embedded Chart"},
	)
	if err == nil {
		fmt.Printf("  SVG rendered to buffer: %d bytes\n", buf.Len())
		fmt.Printf("  (Could embed this in an HTML page or API response)\n")
	}

	fmt.Printf("\nAll charts saved to %s/\n", outDir)
	fmt.Println("Open the .html files in a browser for interactive charts!")
}
